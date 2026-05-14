package tui

import (
	"strings"
	"testing"
	"time"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/model"
)

func TestRefreshStateFormatting(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	now := scannedAt.Add(42 * time.Second)
	state := newRefreshState(model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt}, refreshModeHint, now)
	if got := formatSnapshotAge(now, scannedAt); got != "42s old" {
		t.Fatalf("unexpected age label %q", got)
	}
	if got := refreshStatusLabel(state); got != "old" {
		t.Fatalf("expected old status after threshold, got %q", got)
	}

	state.Status = refreshStatusStale
	state.Diff = refreshDiff{New: 2, Gone: 1, Changed: 3, Affected: 1}
	if got := refreshStatusText(state); !strings.Contains(got, "stale +2 -1 ~3 !1") || !strings.Contains(got, "r refresh") {
		t.Fatalf("unexpected stale status %q", got)
	}

	state.Status = refreshStatusRefreshing
	if got := refreshStatusText(state); got != "refreshing services..." {
		t.Fatalf("unexpected refreshing status %q", got)
	}

	state.Status = refreshStatusError
	state.Message = "refresh failed: boom"
	if got := refreshStatusText(state); got != "refresh failed: boom" {
		t.Fatalf("unexpected error status %q", got)
	}

	if got := formatRefreshResult(refreshDiff{}); got != "refreshed: no stale changes" {
		t.Fatalf("unexpected empty refresh result %q", got)
	}
	if got := formatRefreshResult(refreshDiff{New: 1, Changed: 1}); got != "refreshed: +1 -0 ~1" {
		t.Fatalf("unexpected changed refresh result %q", got)
	}
}

func TestProbeDiffCountsNewGoneChangedAndFocusedAffected(t *testing.T) {
	snap := model.InventorySnapshot{Services: []model.ServiceRecord{
		refreshTestService("svc-a", 5173, 100, "vite --host 127.0.0.1"),
		refreshTestService("svc-b", 8080, 200, "go run ./cmd/api"),
		refreshTestService("svc-c", 3000, 300, "node server.js"),
	}}
	visible := snap.Services
	probe := []probeRecord{
		refreshTestProbe(5173, 101, "vite --host 127.0.0.1"),
		refreshTestProbe(3000, 300, "node server.js"),
		refreshTestProbe(9229, 400, "node --inspect"),
	}

	diff := diffServicesWithProbe(snap, probe, visible, viewState{cursor: 0, selected: map[string]bool{}})
	if diff.New != 1 || diff.Gone != 1 || diff.Changed != 1 || diff.Affected != 1 {
		t.Fatalf("unexpected diff: %#v", diff)
	}
}

func TestProbeDiffCountsSelectedAffected(t *testing.T) {
	snap := model.InventorySnapshot{Services: []model.ServiceRecord{
		refreshTestService("svc-a", 5173, 100, "vite"),
		refreshTestService("svc-b", 8080, 200, "go run"),
	}}
	probe := []probeRecord{
		refreshTestProbe(5173, 100, "vite"),
	}

	diff := diffServicesWithProbe(snap, probe, snap.Services, viewState{cursor: 0, selected: map[string]bool{"svc-b": true}})
	if diff.Gone != 1 || diff.Affected != 1 {
		t.Fatalf("expected selected gone service affected, got %#v", diff)
	}
}

func TestProbeDiffIgnoresUnchangedListeners(t *testing.T) {
	snap := model.InventorySnapshot{Services: []model.ServiceRecord{
		refreshTestService("svc-a", 5173, 100, "vite"),
	}}
	probe := []probeRecord{refreshTestProbe(5173, 100, "vite")}
	diff := diffServicesWithProbe(snap, probe, snap.Services, viewState{cursor: 0, selected: map[string]bool{}})
	if diff != (refreshDiff{}) {
		t.Fatalf("expected no diff, got %#v", diff)
	}
}

func TestCanAutoRefreshSafetyGates(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{refreshTestService("svc-a", 5173, 100, "vite")}}
	app := fullscreenApp{
		cfg:     config.Config{Roots: []string{"/work"}, TUIAutoRefresh: true},
		snap:    snap,
		state:   viewState{cursor: 0, selected: map[string]bool{}},
		mode:    modeList,
		refresh: newRefreshState(snap, refreshModeAuto, scannedAt.Add(10*time.Second)),
	}
	app.refresh.Status = refreshStatusStale
	app.refresh.Diff = refreshDiff{New: 1}
	if ok, reason := app.canAutoRefresh(snap.Services); !ok || reason != "" {
		t.Fatalf("expected idle list auto-refresh allowed, ok=%v reason=%q", ok, reason)
	}

	app.state.selected = map[string]bool{"svc-a": true}
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "selection" {
		t.Fatalf("expected selection pause, ok=%v reason=%q", ok, reason)
	}

	app.state.selected = map[string]bool{}
	app.state.filter = "vite"
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "filtering" {
		t.Fatalf("expected filtering pause, ok=%v reason=%q", ok, reason)
	}

	app.state.filter = ""
	app.mode = modeDetail
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "detail" {
		t.Fatalf("expected detail pause, ok=%v reason=%q", ok, reason)
	}

	app.mode = modeList
	app.refresh.Diff = refreshDiff{Changed: 1, Affected: 1}
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "affected focus" {
		t.Fatalf("expected affected focus pause, ok=%v reason=%q", ok, reason)
	}

	app.refresh.Diff = refreshDiff{New: 1}
	app.mode = modePlan
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "plan" {
		t.Fatalf("expected plan pause, ok=%v reason=%q", ok, reason)
	}

	app.mode = modeConfirm
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "confirm" {
		t.Fatalf("expected confirm pause, ok=%v reason=%q", ok, reason)
	}

	app.mode = modeList
	app.refresh.RefreshInFlight = true
	if ok, reason := app.canAutoRefresh(snap.Services); ok || reason != "in-flight work" {
		t.Fatalf("expected in-flight pause, ok=%v reason=%q", ok, reason)
	}
}

func TestAgeTickPreservesDisplayedState(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: testServices()}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, snap, terminalDimensions{width: 120, height: 32})
	m.app.state.cursor = 1
	m.app.state.selected["svc-b"] = true
	m.app.state.filter = "api"

	updated, _ := m.Update(ageTickMsg(scannedAt.Add(5 * time.Second)))
	next := updated.(tuiModel)
	if next.app.snap.ID != "snap-a" || next.app.state.cursor != 1 || !next.app.state.selected["svc-b"] || next.app.state.filter != "api" {
		t.Fatalf("age tick disturbed state: %#v", next.app)
	}
	if got := formatSnapshotAge(next.app.refresh.Now, next.app.snap.ScannedAt); got != "5s old" {
		t.Fatalf("expected age update, got %q", got)
	}
}

func TestProbeResultMarksStaleWithoutReplacingSnapshot(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{refreshTestService("svc-a", 5173, 100, "vite")}}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, snap, terminalDimensions{width: 120, height: 32})

	updated, _ := m.Update(probeResultMsg{
		BaselineSnapshotID: "snap-a",
		BaselineScannedAt:  scannedAt,
		ProbedAt:           scannedAt.Add(5 * time.Second),
		Records: []probeRecord{
			refreshTestProbe(5173, 101, "vite"),
			refreshTestProbe(9229, 400, "node --inspect"),
		},
	})
	next := updated.(tuiModel)
	if next.app.snap.ID != "snap-a" {
		t.Fatalf("probe replaced snapshot unexpectedly: %#v", next.app.snap)
	}
	if next.app.refresh.Status != refreshStatusStale || next.app.refresh.Diff.New != 1 || next.app.refresh.Diff.Changed != 1 {
		t.Fatalf("expected stale diff, got %#v", next.app.refresh)
	}
}

func TestOutdatedProbeResultIsIgnored(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{refreshTestService("svc-a", 5173, 100, "vite")}}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, snap, terminalDimensions{width: 120, height: 32})

	updated, _ := m.Update(probeResultMsg{
		BaselineSnapshotID: "old-snap",
		BaselineScannedAt:  scannedAt.Add(-time.Minute),
		ProbedAt:           scannedAt.Add(5 * time.Second),
		Records:            []probeRecord{refreshTestProbe(9229, 400, "node --inspect")},
	})
	next := updated.(tuiModel)
	if next.app.refresh.Status != refreshStatusFresh || next.app.refresh.Diff.hasChanges() {
		t.Fatalf("outdated probe should be ignored, got %#v", next.app.refresh)
	}
}

func TestAutoProbeStartsRefreshWhenSafeAndPausesWhenSelected(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{refreshTestService("svc-a", 5173, 100, "vite")}}
	m := newTUIModel(config.Config{Roots: []string{"/work"}, TUIAutoRefresh: true}, snap, terminalDimensions{width: 120, height: 32})

	updated, cmd := m.Update(probeResultMsg{
		BaselineSnapshotID: "snap-a",
		BaselineScannedAt:  scannedAt,
		ProbedAt:           scannedAt.Add(5 * time.Second),
		Records: []probeRecord{
			refreshTestProbe(5173, 100, "vite"),
			refreshTestProbe(9229, 400, "node --inspect"),
		},
	})
	next := updated.(tuiModel)
	if cmd == nil || next.app.refresh.Status != refreshStatusRefreshing || !next.app.refresh.RefreshInFlight {
		t.Fatalf("expected safe auto-refresh command, status=%s inFlight=%v cmdNil=%v", next.app.refresh.Status, next.app.refresh.RefreshInFlight, cmd == nil)
	}

	m = newTUIModel(config.Config{Roots: []string{"/work"}, TUIAutoRefresh: true}, snap, terminalDimensions{width: 120, height: 32})
	m.app.state.selected["svc-a"] = true
	updated, _ = m.Update(probeResultMsg{
		BaselineSnapshotID: "snap-a",
		BaselineScannedAt:  scannedAt,
		ProbedAt:           scannedAt.Add(5 * time.Second),
		Records:            []probeRecord{refreshTestProbe(9229, 400, "node --inspect")},
	})
	next = updated.(tuiModel)
	if next.app.refresh.Status != refreshStatusStale || next.app.refresh.AutoPausedReason != "selection" {
		t.Fatalf("expected selection pause, got %#v", next.app.refresh)
	}
}

func TestRefreshResultReplacesSnapshotAndPrunesSelection(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	before := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{
		refreshTestService("svc-a", 5173, 100, "vite"),
		refreshTestService("svc-b", 8080, 200, "go run"),
	}}
	after := model.InventorySnapshot{ID: "snap-b", ScannedAt: scannedAt.Add(5 * time.Second), Services: []model.ServiceRecord{
		refreshTestService("svc-a", 5173, 101, "vite"),
		refreshTestService("svc-c", 9229, 400, "node --inspect"),
	}}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, before, terminalDimensions{width: 120, height: 32})
	m.app.state.selected["svc-b"] = true

	updated, _ := m.Update(refreshResultMsg{
		BaselineSnapshotID: "snap-a",
		BaselineScannedAt:  scannedAt,
		RefreshedAt:        scannedAt.Add(6 * time.Second),
		Snapshot:           after,
	})
	next := updated.(tuiModel)
	if next.app.snap.ID != "snap-b" || next.app.state.selected["svc-b"] {
		t.Fatalf("expected snapshot replaced and stale selection pruned: snap=%s selected=%#v", next.app.snap.ID, next.app.state.selected)
	}
	if !strings.Contains(next.app.state.message, "refreshed:") || !strings.Contains(next.app.state.message, "~1") {
		t.Fatalf("expected refresh summary, got %q", next.app.state.message)
	}
}

func TestRefreshResultFailurePreservesSnapshot(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	before := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: []model.ServiceRecord{refreshTestService("svc-a", 5173, 100, "vite")}}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, before, terminalDimensions{width: 120, height: 32})

	updated, _ := m.Update(refreshResultMsg{
		BaselineSnapshotID: "snap-a",
		BaselineScannedAt:  scannedAt,
		RefreshedAt:        scannedAt.Add(5 * time.Second),
		Err:                errRefreshTest("boom"),
	})
	next := updated.(tuiModel)
	if next.app.snap.ID != "snap-a" || next.app.refresh.Status != refreshStatusError || !strings.Contains(next.app.state.message, "boom") {
		t.Fatalf("expected failed refresh to preserve snapshot and show error: snap=%s refresh=%#v message=%q", next.app.snap.ID, next.app.refresh, next.app.state.message)
	}
}

func TestDashboardRendersRefreshAwarenessOutsideInspect(t *testing.T) {
	scannedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	snap := model.InventorySnapshot{ID: "snap-a", ScannedAt: scannedAt, Services: testServices()}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}, TUIAutoRefresh: true},
		snap:  snap,
		state: viewState{cursor: 1, selected: map[string]bool{"svc-b": true}},
		mode:  modeList,
		refresh: refreshState{
			Mode:             refreshModeAuto,
			Status:           refreshStatusStale,
			LastScanAt:       scannedAt,
			Now:              scannedAt.Add(45 * time.Second),
			Diff:             refreshDiff{New: 1, Changed: 1, Affected: 1},
			AutoPausedReason: "selection",
		},
	}

	rendered := stripANSI(renderStyledFullScreen(app, snap.Services, terminalDimensions{width: 128, height: 28}))
	for _, want := range []string{"45s old", "stale +1 -0 ~1 !1", "auto", "auto paused by selection"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("dashboard missing refresh awareness %q:\n%s", want, rendered)
		}
	}
	vm := buildDashboardVM(app, snap.Services, terminalDimensions{width: 128, height: 28})
	inspect := stripANSI(renderInspectPanel(vm, defaultTheme(), 40, 12))
	if strings.Contains(inspect, "stale +") || strings.Contains(inspect, "auto paused") {
		t.Fatalf("inspect should not contain global refresh state:\n%s", inspect)
	}
}

type errRefreshTest string

func (err errRefreshTest) Error() string {
	return string(err)
}

func refreshTestService(id string, port, pid int, command string) model.ServiceRecord {
	return model.ServiceRecord{
		ID:                 id,
		Index:              port,
		Identity:           id,
		Classification:     model.ClassificationDevelopment,
		Confidence:         90,
		StopEligible:       true,
		PrimaryPort:        port,
		Ports:              []model.Port{{Bind: "127.0.0.1", Port: port, Protocol: "tcp"}},
		Process:            model.ProcessInfo{PID: pid, Command: command},
		CommandFingerprint: commandFingerprint(command),
	}
}

func refreshTestProbe(port, pid int, command string) probeRecord {
	p := model.Port{Bind: "127.0.0.1", Port: port, Protocol: "tcp"}
	key, _ := portKeyFromPort(p)
	return probeRecord{
		Key:     key,
		Owner:   ownerKey{PID: pid, CommandFingerprint: commandFingerprint(command)},
		RawPort: p,
	}
}
