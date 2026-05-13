package inventory

import (
	"testing"

	"vibe-running-helper/internal/model"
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
