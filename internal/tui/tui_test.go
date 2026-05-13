package tui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/model"
)

func TestSelectedOrFocusedSelectorDefaultsToFocusedService(t *testing.T) {
	services := testServices()
	state := viewState{cursor: 1, selected: map[string]bool{}}

	selector, ok := selectedOrFocusedSelector(state, services)
	if !ok {
		t.Fatal("expected a focused selector")
	}
	if selector.ServiceID != "svc-b" {
		t.Fatalf("expected focused service svc-b, got %q", selector.ServiceID)
	}
}

func TestSelectedOrFocusedSelectorPrefersSelectedServices(t *testing.T) {
	services := testServices()
	state := viewState{
		cursor:   1,
		selected: map[string]bool{"svc-c": true, "svc-a": true},
	}

	selector, ok := selectedOrFocusedSelector(state, services)
	if !ok {
		t.Fatal("expected selected selector")
	}
	got := strings.Join(selector.ServiceIDs, ",")
	if got != "svc-a,svc-c" {
		t.Fatalf("expected sorted selected ids, got %q", got)
	}
	if selector.ServiceID != "" {
		t.Fatalf("did not expect focused service id when selection exists, got %q", selector.ServiceID)
	}
}

func TestProjectSelectorDefaultsToFocusedProject(t *testing.T) {
	selector, ok := projectSelectorFromArgOrFocus("", testServices(), 1)
	if !ok {
		t.Fatal("expected focused project selector")
	}
	if selector.Project != "/work/api" {
		t.Fatalf("expected focused project root, got %q", selector.Project)
	}
}

func TestCursorMoveWrapsAndClamps(t *testing.T) {
	state := viewState{cursor: 0}
	state.move(-1, 3)
	if state.cursor != 2 {
		t.Fatalf("expected wrapped cursor 2, got %d", state.cursor)
	}
	state.cursor = 99
	state.clamp(3)
	if state.cursor != 2 {
		t.Fatalf("expected clamped cursor 2, got %d", state.cursor)
	}
	state.clamp(0)
	if state.cursor != 0 {
		t.Fatalf("expected empty cursor 0, got %d", state.cursor)
	}
}

func TestEnsureVisibleAdjustsViewport(t *testing.T) {
	state := viewState{cursor: 12, top: 0}
	state.ensureVisible(20, 5)
	if state.top != 8 {
		t.Fatalf("expected top 8, got %d", state.top)
	}
	state.cursor = 2
	state.ensureVisible(20, 5)
	if state.top != 2 {
		t.Fatalf("expected top 2, got %d", state.top)
	}
}

func TestListRangeAndScrollMarker(t *testing.T) {
	top, end := listWindow(20, 5, 10)
	if top != 5 || end != 15 {
		t.Fatalf("expected visible window 5..15, got %d..%d", top, end)
	}
	if got := listTitle(20, top, end); got != "SERVICES 6-15/20" {
		t.Fatalf("unexpected list title %q", got)
	}
	if got := scrollMarker(0, 10, 20, 5); got != "|" {
		t.Fatalf("expected row outside thumb marker, got %q", got)
	}
	if got := scrollMarker(2, 10, 20, 5); got != "#" {
		t.Fatalf("expected row inside thumb marker, got %q", got)
	}

	top, end = listWindow(3, 50, 10)
	if top != 0 || end != 3 {
		t.Fatalf("expected clamped full window 0..3, got %d..%d", top, end)
	}
	if got := scrollMarker(0, 10, 3, 0); got != " " {
		t.Fatalf("expected no marker when everything is visible, got %q", got)
	}
}

func TestRenderShowsCursorSelectionAndHiddenSelection(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  testServices(),
	}
	visible := snap.Services[:2]
	state := viewState{
		filter:   "api",
		cursor:   1,
		selected: map[string]bool{"svc-b": true, "svc-c": true},
		message:  "selection updated",
	}

	var buf bytes.Buffer
	render(&buf, config.Config{Roots: []string{"/work"}}, snap, visible, state)
	out := buf.String()
	for _, want := range []string{`filter: "api"`, "hidden selected: 1", "> 2    [x]", "selection updated"} {
		if !strings.Contains(out, want) {
			t.Fatalf("render output missing %q:\n%s", want, out)
		}
	}
}

func TestStyledFullScreenShowsDashboardRegions(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  testServices(),
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{cursor: 1, selected: map[string]bool{"svc-b": true}},
		mode:  modeList,
	}

	rendered := renderStyledFullScreen(app, snap.Services, terminalDimensions{width: 128, height: 28})
	out := stripANSI(rendered)
	for _, want := range []string{"devsvc --root /work --mode tui", "服务组", "SERVICES", "INSPECT", "SELECTION", "EVENTS", "KEYS", "risk: safe=0 review=1 blocked=0 unknown=0", "☑", "REVIEW", "api / go run / 8080", "devsvc>"} {
		if !strings.Contains(out, want) {
			t.Fatalf("full-screen output missing %q:\n%s", want, out)
		}
	}
	assertCellWidthAtMost(t, rendered, 128)
}

func TestStyledFullScreenNarrowUsesCompactColumns(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  testServices(),
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{cursor: 1, selected: map[string]bool{"svc-b": true}},
		mode:  modeList,
	}

	rendered := renderStyledFullScreen(app, snap.Services, terminalDimensions{width: 80, height: 22})
	out := stripANSI(rendered)
	for _, want := range []string{"选  信号", "REVIEW", "api / go run / 8080"} {
		if !strings.Contains(out, want) {
			t.Fatalf("narrow output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "INSPECT") {
		t.Fatalf("narrow output should stay compact without inspect region:\n%s", out)
	}
	assertCellWidthAtMost(t, rendered, 80)
}

func TestStyledFullScreenShowsVisibleRangeAndScrollReference(t *testing.T) {
	services := manyTestServices(20)
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  services,
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{cursor: 7, top: 5, selected: map[string]bool{}},
		mode:  modeList,
	}

	rendered := renderStyledFullScreen(app, services, terminalDimensions{width: 80, height: 18})
	out := stripANSI(rendered)
	if !strings.Contains(out, "SERVICES 6-15/20") {
		t.Fatalf("range title missing:\n%s", out)
	}
	var foundServiceLine bool
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "service-08") || !strings.Contains(line, "SAFE") {
			continue
		}
		foundServiceLine = true
		if !strings.Contains(line, "›") {
			t.Fatalf("expected focused row marker in %q", line)
		}
	}
	if !foundServiceLine {
		t.Fatalf("expected visible service line for current range:\n%s", out)
	}
	assertCellWidthAtMost(t, rendered, 80)
}

func TestDashboardViewModelSummarizesRuntimeContext(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Roots:     []string{"/work"},
		Services:  testServices(),
	}
	app := fullscreenApp{
		cfg:  config.Config{Roots: []string{"/work"}},
		snap: snap,
		state: viewState{
			filter:   "api",
			cursor:   1,
			selected: map[string]bool{"svc-b": true, "svc-c": true},
		},
		mode: modeList,
	}
	vm := buildDashboardVM(app, snap.Services[:2], terminalDimensions{width: 128, height: 32})
	if vm.RootLabel != "/work" || vm.FilterLabel != "api" || !vm.Wide {
		t.Fatalf("unexpected view model context: %#v", vm)
	}
	if got := metricValue(vm.Metrics, "服务组"); got != "02" {
		t.Fatalf("expected 2 visible service groups, got %q", got)
	}
	if got := metricValue(vm.Metrics, "已选择"); got != "02" {
		t.Fatalf("expected 2 selected services, got %q", got)
	}
	if vm.Inspect.Scope != "SELECTION" || vm.Inspect.Summary.Hidden != 1 {
		t.Fatalf("expected selection inspect with hidden count, got %#v", vm.Inspect)
	}
	if !vm.Rows[1].Focused || !vm.Rows[1].Selected || vm.Rows[1].Risk != riskReview {
		t.Fatalf("expected focused selected review row, got %#v", vm.Rows[1])
	}
}

func TestBubbleTeaModelKeyboardWorkflows(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  testServices(),
	}
	m := newTUIModel(config.Config{Roots: []string{"/work"}}, snap, terminalDimensions{width: 120, height: 32})

	updated, _ := m.Update(keyPress("j"))
	m = updated.(tuiModel)
	if m.app.state.cursor != 1 {
		t.Fatalf("expected cursor 1 after j, got %d", m.app.state.cursor)
	}

	updated, _ = m.Update(keyPress(" "))
	m = updated.(tuiModel)
	if !m.app.state.selected["svc-b"] {
		t.Fatalf("expected focused service selected, got %#v", m.app.state.selected)
	}

	updated, _ = m.Update(keyPress("/"))
	m = updated.(tuiModel)
	if m.app.mode != modeFilter || !m.filterInput.Focused() {
		t.Fatalf("expected filter mode, got %s focused=%v", m.app.mode, m.filterInput.Focused())
	}
	updated, _ = m.Update(keyPress("a"))
	m = updated.(tuiModel)
	if m.app.state.filter != "a" {
		t.Fatalf("expected live filter a, got %q", m.app.state.filter)
	}
	updated, _ = m.Update(keyCode(tea.KeyEnter))
	m = updated.(tuiModel)
	if m.app.mode != modeList || m.filterInput.Focused() {
		t.Fatalf("expected return to list mode, got %s focused=%v", m.app.mode, m.filterInput.Focused())
	}
}

func TestStyledRendererLayoutsAndMixedWidthText(t *testing.T) {
	services := append(testServices(), model.ServiceRecord{
		ID:             "svc-cn",
		Index:          4,
		Identity:       "项目服务 / pnpm dev / 5174 / 很长很长的服务名称",
		Classification: model.ClassificationDevelopment,
		Confidence:     88,
		StopEligible:   true,
		PrimaryPort:    5174,
		Ports:          []model.Port{{Bind: "127.0.0.1", Port: 5174}},
		Project:        &model.ProjectRef{Name: "项目-alpha", Root: "/work/项目-alpha/apps/web", RelativeCWD: "apps/web"},
		Process:        model.ProcessInfo{PID: 1234, PGID: 1230, Command: "pnpm dev"},
		Evidence:       []model.EvidenceItem{{Kind: model.EvidenceFact, Key: "cwd", Value: "/work/项目-alpha/apps/web"}},
	})
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  services,
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{cursor: 3, selected: map[string]bool{"svc-cn": true}},
		mode:  modeList,
	}

	wide := renderStyledFullScreen(app, services, terminalDimensions{width: 120, height: 38})
	for _, want := range []string{"devsvc --root /work --mode tui", "INSPECT", "EVENTS", "KEYS", "项目服务"} {
		if !strings.Contains(stripANSI(wide), want) {
			t.Fatalf("wide styled output missing %q:\n%s", want, stripANSI(wide))
		}
	}
	assertCellWidthAtMost(t, wide, 120)

	narrow := renderStyledFullScreen(app, services, terminalDimensions{width: 80, height: 20})
	out := stripANSI(narrow)
	if !strings.Contains(out, "SERVICES") || strings.Contains(out, "INSPECT") {
		t.Fatalf("expected compact narrow service layout:\n%s", out)
	}
	assertCellWidthAtMost(t, narrow, 80)
}

func TestSummarizeSelectionCountsRiskAndHidden(t *testing.T) {
	snap := model.InventorySnapshot{Services: testServices()}
	state := viewState{
		cursor:   0,
		selected: map[string]bool{"svc-b": true, "svc-c": true},
	}

	summary := summarizeSelection(snap, snap.Services[:2], state)
	if summary.Scope != "selection" {
		t.Fatalf("expected selection scope, got %q", summary.Scope)
	}
	if summary.Total != 2 || summary.Eligible != 1 || summary.Review != 1 || summary.Blocked != 1 || summary.Hidden != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	if got := strings.Join(summary.Projects, ","); got != "api" {
		t.Fatalf("expected api project, got %q", got)
	}
}

func metricValue(metrics []metricVM, label string) string {
	for _, metric := range metrics {
		if metric.Label == label {
			return metric.Value
		}
	}
	return ""
}

func keyPress(value string) tea.KeyPressMsg {
	runes := []rune(value)
	code := rune(0)
	if len(runes) > 0 {
		code = runes[0]
	}
	return tea.KeyPressMsg(tea.Key{Text: value, Code: code})
}

func keyCode(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func assertCellWidthAtMost(t *testing.T, value string, width int) {
	t.Helper()
	for _, line := range strings.Split(value, "\n") {
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("line exceeds %d cells (%d): %q\n%s", width, got, stripANSI(line), stripANSI(value))
		}
	}
}

func stripANSI(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == 0x1b {
			i++
			if i < len(value) && value[i] == '[' {
				i++
			}
			for i < len(value) && ((value[i] < '@') || (value[i] > '~')) {
				i++
			}
			continue
		}
		out.WriteByte(value[i])
	}
	return out.String()
}

func TestServiceRisk(t *testing.T) {
	services := testServices()
	if got := serviceRisk(services[0]); got != riskSafe {
		t.Fatalf("expected safe, got %q", got)
	}
	if got := serviceRisk(services[1]); got != riskReview {
		t.Fatalf("expected review, got %q", got)
	}
	if got := serviceRisk(services[2]); got != riskBlocked {
		t.Fatalf("expected blocked, got %q", got)
	}
}

func TestSelectVisibleEligibleSkipsProtectedServices(t *testing.T) {
	selected := map[string]bool{}
	count := selectVisibleEligible(selected, testServices())
	if count != 2 {
		t.Fatalf("expected 2 selected services, got %d", count)
	}
	if selected["svc-c"] {
		t.Fatal("protected service should not be selected by visible bulk selection")
	}
}

func testServices() []model.ServiceRecord {
	return []model.ServiceRecord{
		{
			ID:             "svc-a",
			Index:          1,
			Identity:       "web / npm dev / vite / 5173",
			Classification: model.ClassificationDevelopment,
			Confidence:     95,
			StopEligible:   true,
			PrimaryPort:    5173,
			Ports:          []model.Port{{Bind: "127.0.0.1", Port: 5173}},
			Project:        &model.ProjectRef{Name: "web", Root: "/work/web"},
			Process:        model.ProcessInfo{Elapsed: "00:10"},
		},
		{
			ID:             "svc-b",
			Index:          2,
			Identity:       "api / go run / 8080",
			Classification: model.ClassificationWarn,
			Confidence:     70,
			StopEligible:   true,
			PrimaryPort:    8080,
			Ports:          []model.Port{{Bind: "127.0.0.1", Port: 8080}},
			Project:        &model.ProjectRef{Name: "api", Root: "/work/api"},
			Process:        model.ProcessInfo{Elapsed: "00:20"},
			Warnings:       []string{"process group review"},
		},
		{
			ID:             "svc-c",
			Index:          3,
			Identity:       "desktop helper / 9999",
			Classification: model.ClassificationProtected,
			Confidence:     10,
			StopEligible:   false,
			PrimaryPort:    9999,
			Ports:          []model.Port{{Bind: "127.0.0.1", Port: 9999}},
			Process:        model.ProcessInfo{Elapsed: "01:00"},
		},
	}
}

func manyTestServices(count int) []model.ServiceRecord {
	services := make([]model.ServiceRecord, 0, count)
	for i := 1; i <= count; i++ {
		id := i
		services = append(services, model.ServiceRecord{
			ID:             fmt.Sprintf("svc-%02d", id),
			Index:          id,
			Identity:       fmt.Sprintf("service-%02d / npm dev / %d", id, 5000+id),
			Classification: model.ClassificationDevelopment,
			Confidence:     90,
			StopEligible:   true,
			PrimaryPort:    5000 + id,
			Ports:          []model.Port{{Bind: "127.0.0.1", Port: 5000 + id}},
			Project:        &model.ProjectRef{Name: fmt.Sprintf("proj-%02d", id), Root: fmt.Sprintf("/work/proj-%02d", id)},
			Process:        model.ProcessInfo{Elapsed: "00:10"},
		})
	}
	return services
}
