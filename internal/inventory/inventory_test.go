package inventory

import (
	"testing"

	"vibe-running-helper/internal/model"
	"vibe-running-helper/internal/scanner"
)

func TestDetectFrameworkFromGroup(t *testing.T) {
	group := []model.ProcessInfo{
		{Command: "npm run dev"},
		{Command: "node ./node_modules/.bin/vite --host 127.0.0.1"},
	}
	if got := detectFramework("", group); got != "vite" {
		t.Fatalf("detectFramework = %q, want vite", got)
	}
}

func TestIdentityIncludesProjectIntentFrameworkAndPort(t *testing.T) {
	proj := &model.ProjectRef{Name: "notifier-channel-hub", RelativeCWD: "ops-console"}
	intent := &model.LaunchIntent{Kind: "npm-script", Command: "npm run dev -- --host 127.0.0.1"}
	proc := model.ProcessInfo{PID: 99517, Command: "node ./node_modules/.bin/vite"}
	got := identity(proj, proc, intent, "vite", "node", 4174)
	want := "notifier-channel-hub / ops-console / npm run dev / vite / 4174"
	if got != want {
		t.Fatalf("identity = %q, want %q", got, want)
	}
}

func TestScriptName(t *testing.T) {
	got, ok := scriptName("npm run dev --host 127.0.0.1")
	if !ok || got != "dev" {
		t.Fatalf("scriptName = %q %v, want dev true", got, ok)
	}
}

func TestClassifyDevelopmentProtectedUnknownBroadAndSelf(t *testing.T) {
	project := &model.ProjectRecord{Root: "/tmp/demo", HasGit: true, HasOpenSpec: true}
	devProc := model.ProcessInfo{PID: 10, PGID: 10, User: "gunegg", Command: "node /tmp/demo/node_modules/.bin/vite", CWD: "/tmp/demo"}
	score, class, warnings := classify(devProc, []model.ProcessInfo{
		devProc,
		{PID: 11, PGID: 10},
		{PID: 12, PGID: 10},
		{PID: 13, PGID: 10},
		{PID: 14, PGID: 10},
		{PID: 15, PGID: 10},
	}, project, []model.Port{{Bind: "127.0.0.1", Port: 5173}}, "vite", 0)
	if class != model.ClassificationDevelopment || score < 70 || len(warnings) == 0 {
		t.Fatalf("development classify = score %d class %s warnings %#v", score, class, warnings)
	}

	_, class, _ = classify(model.ProcessInfo{PID: 1, Command: "/Applications/DingTalk.app/Contents/MacOS/DingTalk"}, nil, nil, nil, "", 0)
	if class != model.ClassificationProtected {
		t.Fatalf("protected classify = %s", class)
	}

	_, class, _ = classify(model.ProcessInfo{PID: 2, Command: "mystery"}, nil, nil, nil, "", 0)
	if class != model.ClassificationUnknown {
		t.Fatalf("unknown classify = %s", class)
	}

	_, class, _ = classify(model.ProcessInfo{PID: 3, PGID: 99, Command: "node"}, nil, project, nil, "", 99)
	if class != model.ClassificationSelf {
		t.Fatalf("self classify = %s", class)
	}
}

func TestBuildServiceAttachesExplanationAndMissingContext(t *testing.T) {
	project := model.ProjectRecord{ID: "api", Name: "api", Root: "/tmp/api", HasGit: true, HasOpenSpec: true}
	listener := scanner.Listener{
		PID:   44,
		Ports: []model.Port{{Bind: "127.0.0.1", Port: 4173}},
	}
	proc := model.ProcessInfo{PID: 44, Command: "node", CWD: "/tmp/api"}
	svc := buildService(listener, proc, []model.ProcessInfo{proc}, []model.ProjectRecord{project}, 0)

	if svc.Explanation == nil {
		t.Fatal("expected explanation")
	}
	if !hasCueLabel(svc.Explanation.Supports, "Project match") {
		t.Fatalf("missing project support: %#v", svc.Explanation.Supports)
	}
	if !hasCueLabel(svc.Explanation.Cautions, "Process group unavailable") ||
		!hasCueLabel(svc.Explanation.Cautions, "Generic launch command") ||
		!hasCueLabel(svc.Explanation.Cautions, "Recovery unavailable") {
		t.Fatalf("missing caution cues: %#v", svc.Explanation.Cautions)
	}
	if !hasEvidenceKey(svc.Evidence, "pgid") || !hasEvidenceKey(svc.Evidence, "restart") {
		t.Fatalf("missing explicit missing-evidence context: %#v", svc.Evidence)
	}
}

func TestBuildServiceExplainsProtectedRationale(t *testing.T) {
	listener := scanner.Listener{
		PID:   70,
		Ports: []model.Port{{Bind: "127.0.0.1", Port: 7000}},
	}
	proc := model.ProcessInfo{PID: 70, Command: "ControlCenter"}
	svc := buildService(listener, proc, []model.ProcessInfo{proc}, nil, 0)

	if svc.Classification != model.ClassificationProtected {
		t.Fatalf("expected protected service, got %s", svc.Classification)
	}
	if !hasEvidenceKey(svc.Evidence, "protectedReason") {
		t.Fatalf("missing protected reason evidence: %#v", svc.Evidence)
	}
	if svc.Explanation == nil || !hasCueLabel(svc.Explanation.Cautions, "Protected listener") {
		t.Fatalf("missing protected explanation: %#v", svc.Explanation)
	}
}

func hasCueLabel(cues []model.EvidenceCue, label string) bool {
	for _, cue := range cues {
		if cue.Label == label {
			return true
		}
	}
	return false
}

func hasEvidenceKey(evidence []model.EvidenceItem, key string) bool {
	for _, ev := range evidence {
		if ev.Key == key {
			return true
		}
	}
	return false
}
