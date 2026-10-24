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
	for _, want := range []string{"devsvc 本机开发服务台", "root /work", "服务", "排除", "SERVICES", "FOCUS", "SELECTION", "TARGET selection: 1 service(s)", "r  刷新", "hidden protected", "判断: 可停止=0 需确认=1", "☑", "需确认", "api / go run / 8080"} {
		if !strings.Contains(out, want) {
			t.Fatalf("full-screen output missing %q:\n%s", want, out)
		}
	}
	for _, notWant := range []string{"devsvc --root", "当前策略", "焦点路径", "mode: explain", "EVENTS", "KEYS"} {
		if strings.Contains(out, notWant) {
			t.Fatalf("full-screen output should not contain %q:\n%s", notWant, out)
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
	for _, want := range []string{"选 判断", "需确认", "go run"} {
		if !strings.Contains(out, want) {
			t.Fatalf("narrow output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "FOCUS") {
		t.Fatalf("narrow output should stay compact without focus region:\n%s", out)
	}
	assertCellWidthAtMost(t, rendered, 80)
}

func TestInspectRendersOperatorCuesInsteadOfRawEvidenceDump(t *testing.T) {
	services := []model.ServiceRecord{{
		ID:             "svc-explain",
		Index:          1,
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
		Evidence: []model.EvidenceItem{
			{Kind: model.EvidenceFact, Key: "pid", Value: "44"},
			{Kind: model.EvidenceFact, Key: "ports", Value: "127.0.0.1:4173"},
			{Kind: model.EvidenceFact, Key: "cwd", Value: "/work/ops-console"},
			{Kind: model.EvidenceInference, Key: "runtime", Value: "node"},
		},
		Warnings: []string{"process metadata partially unavailable"},
	}}
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  services,
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{selected: map[string]bool{}},
		mode:  modeList,
	}

	vm := buildDashboardVM(app, services, terminalDimensions{width: 180, height: 60})
	out := stripANSI(renderInspectPanel(vm, defaultTheme(), 80, 45))
	for _, want := range []string{"WHY", "ATTENTION", "IMPACT", "RECOVERY", "ACTION", "Project match", "Process group unavailable", "PID target", "d 查看证据"} {
		if !strings.Contains(out, want) {
			t.Fatalf("inspect output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\nEVIDENCE\n") || strings.Contains(out, "fact       pid") {
		t.Fatalf("inspect should not render raw evidence dump:\n%s", out)
	}
}

func TestInspectRendersSelectionAndProtectedCautions(t *testing.T) {
	protected := model.ServiceRecord{
		ID:             "svc-protected",
		Index:          1,
		Identity:       "ControlCenter / 7000",
		Classification: model.ClassificationProtected,
		PrimaryPort:    7000,
		Ports:          []model.Port{{Bind: "127.0.0.1", Port: 7000}},
		Process:        model.ProcessInfo{PID: 70, Command: "ControlCenter"},
		Evidence:       []model.EvidenceItem{{Kind: model.EvidenceWarning, Source: "classifier", Key: "protectedReason", Value: "known protected command"}},
	}
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  []model.ServiceRecord{protected},
	}
	app := fullscreenApp{
		cfg:  config.Config{Roots: []string{"/work"}},
		snap: snap,
		state: viewState{
			showExcluded: true,
			selected:     map[string]bool{"svc-protected": true},
		},
		mode: modeList,
	}

	vm := buildDashboardVM(app, snap.Services, terminalDimensions{width: 180, height: 60})
	out := stripANSI(renderInspectPanel(vm, defaultTheme(), 80, 45))
	for _, want := range []string{"ATTENTION selection", "Protected listener", "known protected command", "仅查看，不默认停止"} {
		if !strings.Contains(out, want) {
			t.Fatalf("protected inspect output missing %q:\n%s", want, out)
		}
	}
}

func TestWideLayoutPrioritizesServicesOverInspect(t *testing.T) {
	servicesWidth, inspectWidth := wideDashboardPaneWidths(120, 1)
	if servicesWidth <= inspectWidth {
		t.Fatalf("expected services pane to dominate inspect pane, got services=%d inspect=%d", servicesWidth, inspectWidth)
	}
	if servicesWidth < 78 {
		t.Fatalf("expected readable services width floor, got %d", servicesWidth)
	}
}

func TestServiceTableLayoutCapsVeryWideContent(t *testing.T) {
	wide := serviceTableLayout(190, true)
	if wide.Width > 132 {
		t.Fatalf("expected wide table content cap, got %d", wide.Width)
	}
	if wide.Service > 40 {
		t.Fatalf("expected capped service column, got %d", wide.Service)
	}
	if wide.Project < 12 || wide.Ports < 7 || wide.Run < 8 || wide.PIDPG < 10 {
		t.Fatalf("supporting columns collapsed unexpectedly: %#v", wide)
	}

	standard := serviceTableLayout(96, true)
	if standard.Width > 96 {
		t.Fatalf("standard layout exceeds available width: %#v", standard)
	}
	if standard.Service < 24 {
		t.Fatalf("service column too small for standard wide layout: %#v", standard)
	}

	narrow := serviceTableLayout(76, false)
	if narrow.Width > 76 || narrow.Service < 10 {
		t.Fatalf("bad narrow layout: %#v", narrow)
	}
}

func TestConciseServiceLabelTrimsDuplicatedColumns(t *testing.T) {
	svc := model.ServiceRecord{
		Identity:    "notifier-channel-hub / ops-console / npm run dev / vite / 4173",
		PrimaryPort: 4173,
		Runtime:     "node",
		Project:     &model.ProjectRef{Name: "notifier-channel-hub", Root: "/work/notifier-channel-hub"},
	}
	if got := conciseServiceLabel(svc); got != "ops-console / npm run dev / vite" {
		t.Fatalf("unexpected concise label %q", got)
	}

	fallback := model.ServiceRecord{Identity: "desktop helper"}
	if got := conciseServiceLabel(fallback); got != "desktop helper" {
		t.Fatalf("expected fallback identity, got %q", got)
	}

	runtimeOnly := model.ServiceRecord{
		Identity:    "agentic-techlab-bot / node / 3175",
		PrimaryPort: 3175,
		Runtime:     "node",
		Project:     &model.ProjectRef{Name: "agentic-techlab-bot", Root: "/work/agentic-techlab-bot"},
	}
	if got := conciseServiceLabel(runtimeOnly); got != "agentic-techlab-bot / node" {
		t.Fatalf("expected runtime-only label to keep project context, got %q", got)
	}
}

func TestServiceTableRowKeepsSupportingColumnsNearService(t *testing.T) {
	row := buildServiceRowVM(model.ServiceRecord{
		ID:             "svc-table",
		Index:          1,
		Identity:       "notifier-channel-hub / ops-console / npm run dev / vite / 4173",
		Classification: model.ClassificationDevelopment,
		Confidence:     90,
		StopEligible:   true,
		PrimaryPort:    4173,
		Ports:          []model.Port{{Bind: "127.0.0.1", Port: 4173}},
		Runtime:        "node",
		Project:        &model.ProjectRef{Name: "notifier-channel-hub", Root: "/work/notifier-channel-hub"},
		Process:        model.ProcessInfo{PID: 111, PGID: 100, Command: "node"},
	}, viewState{selected: map[string]bool{}}, 0, 0, 6, 1, 0)
	layout := serviceTableLayout(190, true)
	line := stripANSI(renderServiceRow(row, defaultTheme(), layout))
	if !strings.Contains(line, "4173") || !strings.Contains(line, "notifier-channel-hub") || !strings.Contains(line, "node") || !strings.Contains(line, "111/100") {
		t.Fatalf("row missing supporting columns:\n%s", line)
	}
	serviceEnd := strings.Index(line, "4173")
	if serviceEnd < 0 {
		t.Fatalf("ports are missing from service row:\n%s", line)
	}
	serviceEndWidth := lipgloss.Width(line[:serviceEnd])
	if serviceEndWidth > 59 {
		t.Fatalf("ports are too far from service label at cell %d:\n%s", serviceEndWidth, line)
	}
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
		if !strings.Contains(line, "service-08") || !strings.Contains(line, "可停止") {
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
			cursor:   0,
			selected: map[string]bool{"svc-b": true, "svc-c": true},
		},
		mode: modeList,
	}
	vm := buildDashboardVM(app, snap.Services[:2], terminalDimensions{width: 128, height: 32})
	if vm.RootLabel != "/work" || vm.FilterLabel != "api" || !vm.Wide {
		t.Fatalf("unexpected view model context: %#v", vm)
	}
	if got := metricValue(vm.Metrics, "服务"); got != "01" {
		t.Fatalf("expected 2 visible service groups, got %q", got)
	}
	if got := metricValue(vm.Metrics, "已选择"); got != "02" {
		t.Fatalf("expected 2 selected services, got %q", got)
	}
	if vm.Inspect.Scope != "SELECTION" || vm.Inspect.Summary.Hidden != 1 {
		t.Fatalf("expected selection inspect with hidden count, got %#v", vm.Inspect)
	}
	if len(vm.Rows) != 1 || !vm.Rows[0].Focused || !vm.Rows[0].Selected || vm.Rows[0].Risk != riskReview {
		t.Fatalf("expected focused selected review row, got %#v", vm.Rows)
	}
}

func TestDashboardViewModelBucketsExcludedListeners(t *testing.T) {
	snap := model.InventorySnapshot{
		ScannedAt: time.Date(2026, 5, 10, 9, 30, 0, 0, time.UTC),
		Services:  testServices(),
	}
	app := fullscreenApp{
		cfg:   config.Config{Roots: []string{"/work"}},
		snap:  snap,
		state: viewState{selected: map[string]bool{}},
		mode:  modeList,
	}
	vm := buildDashboardVM(app, snap.Services, terminalDimensions{width: 128, height: 32})
	if len(vm.Rows) != 2 || vm.Excluded.Count != 1 || vm.Excluded.Visible {
		t.Fatalf("expected 2 default rows and 1 hidden excluded listener, got rows=%d excluded=%#v", len(vm.Rows), vm.Excluded)
	}
	if got := metricValue(vm.Metrics, "排除"); got != "01" {
		t.Fatalf("expected excluded metric 01, got %q", got)
	}
	if strings.Contains(vm.Action.Target, "desktop helper") {
		t.Fatalf("excluded listener should not be the default action target: %#v", vm.Action)
	}
	if !actionHasHint(vm.Action, "r", "刷新") {
		t.Fatalf("expected refresh hint in default action strip, got %#v", vm.Action)
	}

	app.state.showExcluded = true
	vm = buildDashboardVM(app, snap.Services, terminalDimensions{width: 128, height: 32})
	if len(vm.Rows) != 3 || !vm.Excluded.Visible {
		t.Fatalf("expected excluded listener visible in review mode, got rows=%d excluded=%#v", len(vm.Rows), vm.Excluded)
	}
}

func TestExplicitFilterRevealsMatchingExcludedListeners(t *testing.T) {
	services := displayServicesForState(testServices(), viewState{filter: "desktop", selected: map[string]bool{}})
	if len(services) != 1 || services[0].ID != "svc-c" {
		t.Fatalf("expected explicit filter to reveal protected desktop helper, got %#v", services)
	}
	if services[0].StopEligible {
		t.Fatal("explicitly revealed excluded listener must remain non-stop-eligible")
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
		state: viewState{cursor: 2, selected: map[string]bool{"svc-cn": true}},
		mode:  modeList,
	}

	wide := renderStyledFullScreen(app, services, terminalDimensions{width: 120, height: 38})
	for _, want := range []string{"devsvc 本机开发服务台", "FOCUS", "TARGET selection", "项目服务"} {
		if !strings.Contains(stripANSI(wide), want) {
			t.Fatalf("wide styled output missing %q:\n%s", want, stripANSI(wide))
		}
	}
	for _, notWant := range []string{"EVENTS", "KEYS", "当前策略"} {
		if strings.Contains(stripANSI(wide), notWant) {
			t.Fatalf("wide styled output should not contain %q:\n%s", notWant, stripANSI(wide))
		}
	}
	assertCellWidthAtMost(t, wide, 120)

	narrow := renderStyledFullScreen(app, services, terminalDimensions{width: 80, height: 20})
	out := stripANSI(narrow)
	if !strings.Contains(out, "SERVICES") || strings.Contains(out, "FOCUS") {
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

func actionHasHint(action actionHintVM, key, label string) bool {
	for _, hint := range action.Hints {
		if hint.Key == key && hint.Label == label {
			return true
		}
	}
	return false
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
