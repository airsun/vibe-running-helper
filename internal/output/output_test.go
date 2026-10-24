package output

import (
	"bytes"
	"strings"
	"testing"

	"vibe-running-helper/internal/model"
)

func TestServiceDetailShowsExplanationBeforeRawEvidence(t *testing.T) {
	svc := model.ServiceRecord{
		ID:             "svc",
		Identity:       "ops-console / node / 4173",
		Classification: model.ClassificationDevelopment,
		Confidence:     90,
		StopEligible:   true,
		PrimaryPort:    4173,
		Runtime:        "node",
		Ports:          []model.Port{{Bind: "127.0.0.1", Port: 4173}},
		Project:        &model.ProjectRef{Name: "ops-console", Root: "/work/ops-console"},
		Process:        model.ProcessInfo{PID: 44, Command: "node"},
		Recovery:       &model.RecoveryHint{Available: false, Reason: "launch intent unavailable"},
		Evidence:       []model.EvidenceItem{{Kind: model.EvidenceFact, Key: "pid", Value: "44"}},
		Warnings:       []string{"process metadata partially unavailable"},
	}
	var out bytes.Buffer
	ServiceDetail(&out, svc)
	text := out.String()
	for _, want := range []string{"Explanation:", "WHY:", "ATTENTION:", "IMPACT:", "RECOVERY:", "ACTION:", "Evidence:"} {
		if !strings.Contains(text, want) {
			t.Fatalf("detail output missing %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "Explanation:") > strings.Index(text, "Evidence:") {
		t.Fatalf("explanation should appear before raw evidence:\n%s", text)
	}
}

func TestStopPlanShowsExplanationCues(t *testing.T) {
	target := model.StopTarget{
		Identity:      "ops-console / node / 4173",
		TargetKind:    "pid",
		PID:           44,
		Signal:        "SIGTERM",
		PortsExpected: []model.Port{{Bind: "127.0.0.1", Port: 4173}},
		Recovery:      &model.RecoveryHint{Available: false, Reason: "launch intent unavailable"},
	}
	target.Explanation = model.NewStopTargetExplanation(target)
	plan := model.StopPlan{ID: "plan", Signal: "SIGTERM", Targets: []model.StopTarget{target}}

	var out bytes.Buffer
	StopPlan(&out, plan)
	text := out.String()
	for _, want := range []string{"explain: stop plan targets pid", "impact:", "attention:", "PID-only stop boundary", "recovery:"} {
		if !strings.Contains(text, want) {
			t.Fatalf("stop plan output missing %q:\n%s", want, text)
		}
	}
}

func TestJSONIncludesExplanationAndRawEvidence(t *testing.T) {
	svc := model.ServiceRecord{
		ID:             "svc",
		Identity:       "api",
		Classification: model.ClassificationDevelopment,
		Evidence:       []model.EvidenceItem{{Kind: model.EvidenceFact, Key: "pid", Value: "1"}},
	}
	svc.Explanation = model.NewServiceExplanation(svc)
	var out bytes.Buffer
	if err := JSON(&out, svc); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, `"evidence"`) || !strings.Contains(text, `"explanation"`) {
		t.Fatalf("json should preserve raw and explained data:\n%s", text)
	}
}
