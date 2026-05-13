package control

import (
	"testing"

	"vibe-running-helper/internal/model"
)

func TestCreatePlanUsesProcessGroupForDevelopmentService(t *testing.T) {
	snap := model.InventorySnapshot{
		ID: "snap",
		Services: []model.ServiceRecord{
			{
				ID:                 "svc",
				Index:              1,
				Identity:           "demo / npm dev / vite / 5173",
				Classification:     model.ClassificationDevelopment,
				CommandFingerprint: "abc",
				Process:            model.ProcessInfo{PID: 11, PGID: 10},
				Ports:              []model.Port{{Bind: "127.0.0.1", Port: 5173}},
			},
		},
	}
	plan := CreatePlan(snap, model.StopSelector{Index: 1})
	if len(plan.Targets) != 1 {
		t.Fatalf("targets = %d, want 1", len(plan.Targets))
	}
	target := plan.Targets[0]
	if target.TargetKind != "process-group" || target.PGID != 10 {
		t.Fatalf("target = %#v, want process group 10", target)
	}
}

func TestCreatePlanSkipsProtectedService(t *testing.T) {
	snap := model.InventorySnapshot{
		ID: "snap",
		Services: []model.ServiceRecord{
			{ID: "svc", Index: 1, Identity: "ControlCenter", Classification: model.ClassificationProtected, Process: model.ProcessInfo{PID: 11}},
		},
	}
	plan := CreatePlan(snap, model.StopSelector{Index: 1})
	if len(plan.Targets) != 0 || len(plan.Skipped) != 1 {
		t.Fatalf("plan = %#v, want protected service skipped", plan)
	}
}
