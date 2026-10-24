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
	if target.Explanation == nil || !targetHasCue(target.Explanation.Impact, "Process group target") {
		t.Fatalf("missing process group explanation: %#v", target.Explanation)
	}
}

func TestCreatePlanExplainsPIDFallbackAndImpact(t *testing.T) {
	snap := model.InventorySnapshot{
		ID: "snap",
		Services: []model.ServiceRecord{
			{
				ID:                 "svc",
				Index:              1,
				Identity:           "demo / node / 5173",
				Classification:     model.ClassificationDevelopment,
				CommandFingerprint: "abc",
				StopEligible:       true,
				Process:            model.ProcessInfo{PID: 11},
				Ports:              []model.Port{{Bind: "127.0.0.1", Port: 5173}},
				Recovery:           &model.RecoveryHint{Available: false, Reason: "launch intent unavailable"},
			},
		},
	}
	plan := CreatePlan(snap, model.StopSelector{Index: 1})
	if len(plan.Targets) != 1 {
		t.Fatalf("targets = %d, want 1", len(plan.Targets))
	}
	target := plan.Targets[0]
	if target.TargetKind != "pid" || target.PID != 11 {
		t.Fatalf("target = %#v, want pid 11", target)
	}
	if target.Explanation == nil {
		t.Fatal("expected target explanation")
	}
	if !targetHasCue(target.Explanation.Cautions, "PID-only stop boundary") ||
		!targetHasCue(target.Explanation.Cautions, "Recovery unavailable") {
		t.Fatalf("missing caution explanations: %#v", target.Explanation.Cautions)
	}
	if !targetHasCue(target.Explanation.Impact, "Expected port release") {
		t.Fatalf("missing impact explanation: %#v", target.Explanation.Impact)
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

func targetHasCue(cues []model.EvidenceCue, label string) bool {
	for _, cue := range cues {
		if cue.Label == label {
			return true
		}
	}
	return false
}
