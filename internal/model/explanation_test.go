package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestServiceExplanationJSONPreservesRawEvidenceAndCues(t *testing.T) {
	svc := ServiceRecord{
		ID:             "svc",
		Identity:       "web / npm dev / vite / 5173",
		Classification: ClassificationDevelopment,
		Confidence:     95,
		StopEligible:   true,
		PrimaryPort:    5173,
		Runtime:        "node",
		Framework:      "vite",
		Ports:          []Port{{Bind: "127.0.0.1", Port: 5173}},
		Project:        &ProjectRef{Name: "web", Root: "/work/web"},
		Process:        ProcessInfo{PID: 11, PGID: 10, Command: "npm run dev"},
		Recovery:       &RecoveryHint{Available: true, CWD: "/work/web", Command: "npm run dev"},
		Evidence:       []EvidenceItem{{Kind: EvidenceFact, Key: "pid", Value: "11"}},
	}
	svc.Explanation = NewServiceExplanation(svc)

	data, err := json.Marshal(svc)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{`"evidence"`, `"explanation"`, `"supports"`, `"impact"`, `"recovery"`, `"rawCount":1`} {
		if !strings.Contains(text, want) {
			t.Fatalf("json missing %s:\n%s", want, text)
		}
	}
}

func TestBuildServiceExplanationCuesAndBounds(t *testing.T) {
	svc := ServiceRecord{
		ID:             "svc",
		Identity:       "api / node / 4173",
		Classification: ClassificationDevelopment,
		Confidence:     90,
		StopEligible:   true,
		PrimaryPort:    4173,
		Runtime:        "node",
		Ports:          []Port{{Bind: "127.0.0.1", Port: 4173}},
		Project:        &ProjectRef{Name: "api", Root: "/work/api"},
		Process:        ProcessInfo{PID: 22, Command: "node"},
		Recovery:       &RecoveryHint{Available: false, Reason: "launch intent unavailable"},
		Evidence: []EvidenceItem{
			{Kind: EvidenceFact, Key: "pid", Value: "22"},
			{Kind: EvidenceFact, Key: "ports", Value: "127.0.0.1:4173"},
			{Kind: EvidenceFact, Key: "cwd", Value: "/work/api"},
			{Kind: EvidenceInference, Key: "runtime", Value: "node"},
		},
		Warnings: []string{"process metadata partially unavailable"},
	}
	explanation := BuildServiceExplanation(svc)
	if explanation.Summary != "likely dev service" {
		t.Fatalf("summary = %q", explanation.Summary)
	}
	if len(explanation.Supports) > maxSupportCues || len(explanation.Cautions) > maxCautionCues {
		t.Fatalf("cues were not bounded: %#v", explanation)
	}
	if !hasCue(explanation.Supports, "Project match") || !hasCue(explanation.Supports, "Listening port") {
		t.Fatalf("missing support cues: %#v", explanation.Supports)
	}
	for _, want := range []string{"Process metadata limited", "Process group unavailable", "Generic launch command"} {
		if !hasCue(explanation.Cautions, want) {
			t.Fatalf("missing caution %q: %#v", want, explanation.Cautions)
		}
	}
	if !hasCue(explanation.Impact, "PID target") {
		t.Fatalf("missing pid impact: %#v", explanation.Impact)
	}
	if !hasCue(explanation.Recovery, "Recovery unavailable") {
		t.Fatalf("missing recovery cue: %#v", explanation.Recovery)
	}
}

func TestBuildServiceExplanationProtectedCommand(t *testing.T) {
	svc := ServiceRecord{
		ID:             "protected",
		Identity:       "ControlCenter / 7000",
		Classification: ClassificationProtected,
		Process:        ProcessInfo{PID: 1, Command: "ControlCenter"},
		Evidence:       []EvidenceItem{{Kind: EvidenceWarning, Source: "classifier", Key: "protectedReason", Value: "known protected command"}},
	}
	explanation := BuildServiceExplanation(svc)
	if explanation.Summary != "protected listener" {
		t.Fatalf("summary = %q", explanation.Summary)
	}
	if !hasCue(explanation.Cautions, "Protected listener") {
		t.Fatalf("missing protected caution: %#v", explanation.Cautions)
	}
	if !strings.Contains(explanation.Cautions[0].Detail, "known protected command") {
		t.Fatalf("protected detail missing reason: %#v", explanation.Cautions[0])
	}
	if len(explanation.Actions) == 0 || explanation.Actions[0].ID != "review-only" {
		t.Fatalf("expected review-only action: %#v", explanation.Actions)
	}
}

func TestBuildStopTargetExplanation(t *testing.T) {
	target := StopTarget{
		Identity:      "api / 8080",
		TargetKind:    "pid",
		PID:           100,
		PortsExpected: []Port{{Bind: "127.0.0.1", Port: 8080}},
		Warnings:      []string{"process metadata partially unavailable"},
	}
	explanation := BuildStopTargetExplanation(target)
	if !hasCue(explanation.Impact, "PID target") || !hasCue(explanation.Impact, "Expected port release") {
		t.Fatalf("missing impact cues: %#v", explanation.Impact)
	}
	if !hasCue(explanation.Cautions, "PID-only stop boundary") || !hasCue(explanation.Cautions, "Recovery unavailable") {
		t.Fatalf("missing caution cues: %#v", explanation.Cautions)
	}
}

func hasCue(cues []EvidenceCue, label string) bool {
	for _, cue := range cues {
		if cue.Label == label {
			return true
		}
	}
	return false
}
