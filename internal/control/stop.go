package control

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
)

func CreatePlan(snap model.InventorySnapshot, selector model.StopSelector) model.StopPlan {
	signal := "SIGTERM"
	if selector.Force {
		signal = "SIGKILL"
	}
	plan := model.StopPlan{
		ID:              planID(snap.ID, selector, signal),
		SnapshotID:      snap.ID,
		CreatedAt:       time.Now(),
		Signal:          signal,
		RequiresForce:   selector.Force,
		RequiresConfirm: true,
	}
	services := selectServices(snap, selector)
	for _, svc := range services {
		target, skip := targetForService(svc, signal, selector)
		if skip != nil {
			plan.Skipped = append(plan.Skipped, *skip)
			continue
		}
		plan.Targets = append(plan.Targets, target)
		plan.Warnings = append(plan.Warnings, target.Warnings...)
	}
	return plan
}

func ValidateFresh(plan model.StopPlan, current model.InventorySnapshot) error {
	byID := map[string]model.ServiceRecord{}
	for _, svc := range current.Services {
		byID[svc.ID] = svc
	}
	for _, target := range plan.Targets {
		svc, ok := byID[target.ServiceID]
		if !ok {
			return fmt.Errorf("service %s is no longer present", target.Identity)
		}
		if svc.CommandFingerprint != target.CommandFingerprint {
			return fmt.Errorf("service %s command changed", target.Identity)
		}
		if target.PGID != 0 && svc.Process.PGID != target.PGID {
			return fmt.Errorf("service %s process group changed", target.Identity)
		}
		if target.PID != 0 && svc.Process.PID != target.PID {
			return fmt.Errorf("service %s pid changed", target.Identity)
		}
		if target.ProjectRoot != "" && (svc.Project == nil || svc.Project.Root != target.ProjectRoot) {
			return fmt.Errorf("service %s project changed", target.Identity)
		}
	}
	return nil
}

func Execute(plan model.StopPlan, cfg config.Config) (model.StopResult, error) {
	if len(plan.Targets) == 0 {
		return model.StopResult{}, errors.New("stop plan has no targets")
	}
	current, err := inventory.Snapshot(cfg)
	if err != nil {
		return model.StopResult{}, err
	}
	if err := ValidateFresh(plan, current); err != nil {
		return model.StopResult{}, err
	}
	result := model.StopResult{
		PlanID:    plan.ID,
		StartedAt: time.Now(),
	}
	for _, target := range plan.Targets {
		status := model.TargetResult{ServiceID: target.ServiceID, Identity: target.Identity}
		if target.TargetKind == "process-group" && target.PGID != 0 {
			err = syscall.Kill(-target.PGID, signalNumber(target.Signal))
		} else if target.PID != 0 {
			err = syscall.Kill(target.PID, signalNumber(target.Signal))
		} else {
			err = errors.New("target has no pid or pgid")
		}
		if err != nil {
			status.Status = "failed"
			status.Message = err.Error()
		} else {
			status.Status = "signaled"
			status.Message = target.Signal
		}
		result.Targets = append(result.Targets, status)
	}
	time.Sleep(900 * time.Millisecond)
	after, err := inventory.Snapshot(cfg)
	if err == nil {
		for i := range result.Targets {
			if serviceStillPresent(after, result.Targets[i].ServiceID) {
				result.Targets[i].Status = "still-running"
			} else if result.Targets[i].Status == "signaled" {
				result.Targets[i].Status = "stopped"
			}
		}
	}
	result.FinishedAt = time.Now()
	return result, nil
}

func selectServices(snap model.InventorySnapshot, selector model.StopSelector) []model.ServiceRecord {
	var services []model.ServiceRecord
	if len(selector.ServiceIDs) > 0 {
		wanted := map[string]bool{}
		for _, id := range selector.ServiceIDs {
			wanted[id] = true
		}
		for _, svc := range snap.Services {
			if wanted[svc.ID] {
				services = append(services, svc)
			}
		}
		return services
	}
	if selector.AllDev {
		for _, svc := range snap.Services {
			if svc.Classification == model.ClassificationDevelopment {
				services = append(services, svc)
			}
		}
		return services
	}
	if selector.Project != "" {
		for _, svc := range snap.Services {
			if svc.Project == nil {
				continue
			}
			if svc.Project.Name == selector.Project || svc.Project.Root == selector.Project || strings.Contains(svc.Project.Root, selector.Project) {
				services = append(services, svc)
			}
		}
		return services
	}
	if svc, ok := inventory.FindService(snap, selector); ok {
		return []model.ServiceRecord{svc}
	}
	return nil
}

func targetForService(svc model.ServiceRecord, signal string, selector model.StopSelector) (model.StopTarget, *model.PlanSkip) {
	if svc.Classification == model.ClassificationProtected || svc.Classification == model.ClassificationSelf {
		return model.StopTarget{}, &model.PlanSkip{ServiceID: svc.ID, Identity: svc.Identity, Reason: string(svc.Classification)}
	}
	if selector.AllDev && svc.Classification != model.ClassificationDevelopment {
		return model.StopTarget{}, &model.PlanSkip{ServiceID: svc.ID, Identity: svc.Identity, Reason: "not a high-confidence development service"}
	}
	target := model.StopTarget{
		ServiceID:          svc.ID,
		Identity:           svc.Identity,
		Signal:             signal,
		CommandFingerprint: svc.CommandFingerprint,
		PortsExpected:      svc.Ports,
		Processes:          svc.Processes,
		Warnings:           append([]string{}, svc.Warnings...),
		Recovery:           svc.Recovery,
	}
	if svc.Project != nil {
		target.ProjectRoot = svc.Project.Root
	}
	if svc.Process.PGID != 0 && (svc.Classification == model.ClassificationDevelopment || svc.Classification == model.ClassificationWarn) {
		target.TargetKind = "process-group"
		target.PGID = svc.Process.PGID
		if len(svc.Processes) > 5 {
			target.Warnings = append(target.Warnings, fmt.Sprintf("broad process group: %d processes", len(svc.Processes)))
		}
	} else {
		target.TargetKind = "pid"
		target.PID = svc.Process.PID
	}
	target.Explanation = model.NewStopTargetExplanation(target)
	return target, nil
}

func signalNumber(signal string) syscall.Signal {
	if signal == "SIGKILL" {
		return syscall.SIGKILL
	}
	return syscall.SIGTERM
}

func serviceStillPresent(snap model.InventorySnapshot, id string) bool {
	for _, svc := range snap.Services {
		if svc.ID == id {
			return true
		}
	}
	return false
}

func planID(snapshotID string, selector model.StopSelector, signal string) string {
	parts := []string{
		snapshotID,
		signal,
		selector.ServiceID,
		strings.Join(selector.ServiceIDs, ","),
		fmt.Sprint(selector.Index),
		fmt.Sprint(selector.Port),
		selector.Project,
		fmt.Sprint(selector.AllDev),
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "|")))
	return "plan-" + hex.EncodeToString(sum[:])[:12]
}
