package tui

import (
	"fmt"
	"os"
	"strings"

	"vibe-running-helper/internal/model"
)

const wideLayoutWidth = 110

type dashboardVM struct {
	RootLabel        string
	TerminalLabel    string
	SnapshotLabel    string
	AutoRefreshLabel string
	RefreshLabel     string
	HeaderTitle      string
	HeaderContext    string
	Metrics          []metricVM
	FocusPath        string
	FilterLabel      string
	RangeTitle       string
	Rows             []serviceRowVM
	Excluded         excludedSummaryVM
	Inspect          inspectVM
	Events           []eventVM
	Keys             []keyHintVM
	Action           actionHintVM
	StatusText       string
	Mode             screenMode
	Message          string
	Wide             bool
	Size             terminalDimensions
}

type metricVM struct {
	Label string
	Value string
}

type excludedSummaryVM struct {
	Count   int
	Visible bool
	Label   string
	Hint    string
}

type serviceRowVM struct {
	Index          int
	ID             string
	Focused        bool
	Selected       bool
	Risk           riskLevel
	RiskLabel      string
	State          string
	Score          int
	Port           string
	PIDPG          string
	Project        string
	Service        string
	ServiceLabel   string
	Runtime        string
	ScrollMarker   string
	StopEligible   bool
	Classification model.Classification
}

type inspectVM struct {
	Scope             string
	Identity          string
	Explanation       string
	Risk              riskLevel
	State             string
	Score             int
	Project           string
	Process           string
	Ports             string
	Supports          []cueVM
	Cautions          []cueVM
	Impact            []cueVM
	Recovery          []cueVM
	Actions           []actionCueVM
	SelectionCautions []cueVM
	RawCount          int
	Summary           selectionSummary
	HasFocused        bool
}

type cueVM struct {
	Severity string
	Label    string
	Detail   string
}

type actionCueVM struct {
	ID       string
	Label    string
	Detail   string
	Severity string
}

type eventVM struct {
	Time    string
	Kind    string
	Message string
}

type keyHintVM struct {
	Key   string
	Label string
}

type actionHintVM struct {
	Target string
	Hints  []keyHintVM
}

func buildDashboardVM(app fullscreenApp, services []model.ServiceRecord, size terminalDimensions) dashboardVM {
	if size.width < 80 {
		size.width = 80
	}
	if size.height < 18 {
		size.height = 18
	}

	buckets := buildDisplayBuckets(services, app.state)
	displayServices := buckets.Rows
	refresh := displayRefreshState(app)
	stats := summarizeDashboard(displayServices, app.state)
	stats.Excluded = len(buckets.Excluded)
	focusPath := "none"
	if svc, ok := focusedService(displayServices, app.state.cursor); ok {
		focusPath = servicePath(svc)
	}
	filterLabel := "all"
	if app.state.filter != "" {
		filterLabel = app.state.filter
	}

	visibleRows := dashboardVisibleRows(size)
	top, end := listWindow(len(displayServices), app.state.top, visibleRows)
	vm := dashboardVM{
		RootLabel:        rootLabel(app),
		TerminalLabel:    terminalLabel(size),
		SnapshotLabel:    app.snap.ScannedAt.Format("15:04:05"),
		AutoRefreshLabel: string(refresh.Mode),
		RefreshLabel:     refreshHeaderLabel(refresh),
		HeaderTitle:      "devsvc 本机开发服务台",
		HeaderContext:    buildHeaderContext(app, size),
		Metrics: []metricVM{
			{Label: "服务", Value: fmt.Sprintf("%02d", stats.Services)},
			{Label: "已选择", Value: fmt.Sprintf("%02d", stats.Selected)},
			{Label: "可停止", Value: fmt.Sprintf("%02d", stats.Stoppable)},
			{Label: "需确认", Value: fmt.Sprintf("%02d", stats.Review+stats.Unknown)},
			{Label: "排除", Value: fmt.Sprintf("%02d", stats.Excluded)},
			{Label: "端口", Value: fmt.Sprintf("%02d", stats.Ports)},
		},
		FocusPath:   focusPath,
		FilterLabel: filterLabel,
		RangeTitle:  listTitle(len(displayServices), top, end),
		Excluded:    buildExcludedSummary(buckets, app.state),
		Inspect:     buildInspectVM(app.snap, displayServices, app.state),
		Events:      buildEventVMs(app, displayServices, len(buckets.Excluded)),
		Keys:        defaultKeyHints(),
		Action:      buildActionHint(app, displayServices, len(buckets.Excluded)),
		StatusText:  buildStatusText(app, displayServices, len(buckets.Excluded)),
		Mode:        app.mode,
		Message:     app.state.message,
		Wide:        size.width >= wideLayoutWidth,
		Size:        size,
	}
	for i := top; i < end; i++ {
		vm.Rows = append(vm.Rows, buildServiceRowVM(displayServices[i], app.state, i, i-top, visibleRows, len(displayServices), top))
	}
	return vm
}

func buildHeaderContext(app fullscreenApp, size terminalDimensions) string {
	refresh := displayRefreshState(app)
	return fmt.Sprintf("root %s · scan %s · %s · %s", rootLabel(app), app.snap.ScannedAt.Format("15:04:05"), refreshHeaderLabel(refresh), terminalLabel(size))
}

func buildExcludedSummary(buckets displayBuckets, state viewState) excludedSummaryVM {
	count := len(buckets.Excluded)
	summary := excludedSummaryVM{Count: count}
	if count == 0 {
		summary.Label = "no hidden protected listeners"
		return summary
	}
	summary.Visible = state.showExcluded || state.filter != ""
	if summary.Visible {
		summary.Label = fmt.Sprintf("%d protected listener(s) visible for review", count)
		summary.Hint = "b hide protected review"
	} else {
		summary.Label = fmt.Sprintf("%d hidden protected listener(s)", count)
		summary.Hint = "b review protected"
	}
	return summary
}

func dashboardVisibleRows(size terminalDimensions) int {
	if size.width >= wideLayoutWidth {
		rows := dashboardMainRows(size) - 3
		if rows < 1 {
			return 1
		}
		return rows
	}
	rows := size.height - 8
	if rows < 1 {
		return 1
	}
	return rows
}

func buildServiceRowVM(svc model.ServiceRecord, state viewState, absoluteIndex, row, visibleRows, total, top int) serviceRowVM {
	project := "-"
	if svc.Project != nil {
		project = svc.Project.Name
	}
	port := "-"
	if svc.PrimaryPort != 0 {
		port = fmt.Sprint(svc.PrimaryPort)
		if len(svc.Ports) > 1 {
			port += "+"
		}
	}
	pidpg := "-"
	if svc.Process.PID != 0 || svc.Process.PGID != 0 {
		pidpg = fmt.Sprintf("%d/%d", svc.Process.PID, svc.Process.PGID)
	}
	risk := serviceRisk(svc)
	return serviceRowVM{
		Index:          svc.Index,
		ID:             svc.ID,
		Focused:        absoluteIndex == state.cursor,
		Selected:       state.selected[svc.ID],
		Risk:           risk,
		RiskLabel:      riskDisplayLabel(risk),
		State:          shortClass(svc.Classification),
		Score:          svc.Confidence,
		Port:           port,
		PIDPG:          pidpg,
		Project:        project,
		Service:        svc.Identity,
		ServiceLabel:   conciseServiceLabel(svc),
		Runtime:        empty(svc.Runtime),
		ScrollMarker:   scrollMarker(row, visibleRows, total, top),
		StopEligible:   svc.StopEligible,
		Classification: svc.Classification,
	}
}

func conciseServiceLabel(svc model.ServiceRecord) string {
	parts := splitIdentityParts(svc.Identity)
	if len(parts) == 0 {
		return svc.Identity
	}
	if svc.PrimaryPort != 0 && len(parts) > 1 && parts[len(parts)-1] == fmt.Sprint(svc.PrimaryPort) {
		parts = parts[:len(parts)-1]
	}
	withoutPort := append([]string(nil), parts...)
	if svc.Project != nil && len(parts) > 1 && parts[0] == svc.Project.Name {
		parts = parts[1:]
	}
	if svc.Runtime != "" && len(parts) > 1 && parts[len(parts)-1] == svc.Runtime {
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 0 {
		return svc.Identity
	}
	if len(parts) == 1 && svc.Runtime != "" && parts[0] == svc.Runtime && len(withoutPort) > 1 {
		return strings.Join(withoutPort, " / ")
	}
	return strings.Join(parts, " / ")
}

func splitIdentityParts(identity string) []string {
	raw := strings.Split(identity, " / ")
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		part = strings.TrimSpace(part)
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func buildInspectVM(snap model.InventorySnapshot, services []model.ServiceRecord, state viewState) inspectVM {
	summary := summarizeSelection(snap, services, state)
	vm := inspectVM{
		Scope:             strings.ToUpper(summary.Scope),
		Summary:           summary,
		SelectionCautions: buildSelectionCautionVMs(snap, state),
	}
	svc, ok := focusedService(services, state.cursor)
	if !ok {
		return vm
	}
	explanation := serviceExplanation(svc)
	vm.HasFocused = true
	vm.Identity = svc.Identity
	vm.Explanation = explanation.Summary
	vm.Risk = serviceRisk(svc)
	vm.State = string(svc.Classification)
	vm.Score = svc.Confidence
	vm.Project = serviceProjectText(svc)
	vm.Process = serviceProcessText(svc)
	vm.Ports = portsText(svc.Ports)
	vm.Supports = cueVMs(explanation.Supports)
	vm.Cautions = cueVMs(explanation.Cautions)
	vm.Impact = cueVMs(explanation.Impact)
	vm.Recovery = cueVMs(explanation.Recovery)
	vm.Actions = actionCueVMs(explanation.Actions)
	vm.RawCount = explanation.RawCount
	return vm
}

func serviceExplanation(svc model.ServiceRecord) model.ServiceExplanation {
	if svc.Explanation != nil {
		return *svc.Explanation
	}
	return model.BuildServiceExplanation(svc)
}

func cueVMs(cues []model.EvidenceCue) []cueVM {
	out := make([]cueVM, 0, len(cues))
	for _, cue := range cues {
		out = append(out, cueVM{
			Severity: string(cue.Severity),
			Label:    cue.Label,
			Detail:   cue.Detail,
		})
	}
	return out
}

func actionCueVMs(actions []model.ActionCue) []actionCueVM {
	out := make([]actionCueVM, 0, len(actions))
	for _, action := range actions {
		out = append(out, actionCueVM{
			ID:       action.ID,
			Label:    action.Label,
			Detail:   action.Detail,
			Severity: string(action.Severity),
		})
	}
	return out
}

func buildSelectionCautionVMs(snap model.InventorySnapshot, state viewState) []cueVM {
	if len(state.selected) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []cueVM
	for _, svc := range snap.Services {
		if !state.selected[svc.ID] {
			continue
		}
		explanation := serviceExplanation(svc)
		for _, caution := range explanation.Cautions {
			key := caution.Label + "\x00" + caution.Detail
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, cueVM{Severity: string(caution.Severity), Label: caution.Label, Detail: caution.Detail})
			if len(out) >= 3 {
				return out
			}
		}
	}
	return out
}

func buildEventVMs(app fullscreenApp, services []model.ServiceRecord, excluded int) []eventVM {
	stats := summarizeDashboard(services, app.state)
	t := app.snap.ScannedAt.Format("15:04:05")
	events := []eventVM{
		{Time: t, Kind: "scan", Message: fmt.Sprintf("%d service group(s) from %d listening port(s)", stats.Services, stats.Ports)},
		{Time: t, Kind: "stop", Message: fmt.Sprintf("%d stoppable service group(s)", stats.Stoppable)},
		{Time: t, Kind: "review", Message: fmt.Sprintf("%d service group(s) need plan preview", stats.Review+stats.Unknown)},
		{Time: t, Kind: "hidden", Message: fmt.Sprintf("%d protected listener(s) outside default services", excluded)},
	}
	if app.state.message != "" {
		events = append(events, eventVM{Time: t, Kind: "status", Message: app.state.message})
	}
	return events
}

func buildActionHint(app fullscreenApp, services []model.ServiceRecord, excluded int) actionHintVM {
	hints := []keyHintVM{
		{Key: "r", Label: "刷新"},
		{Key: "x", Label: "选择"},
		{Key: "v", Label: "选可见"},
		{Key: "p", Label: "预览"},
		{Key: "s", Label: "停止"},
		{Key: "d", Label: "证据"},
		{Key: "/", Label: "过滤"},
	}
	if excluded > 0 {
		if app.state.showExcluded || app.state.filter != "" {
			hints = append(hints, keyHintVM{Key: "b", Label: "隐藏保护项"})
		} else {
			hints = append(hints, keyHintVM{Key: "b", Label: "查看保护项"})
		}
	}
	if len(app.state.selected) > 0 {
		return actionHintVM{
			Target: fmt.Sprintf("TARGET selection: %d service(s)", len(app.state.selected)),
			Hints:  hints,
		}
	}
	if svc, ok := focusedService(services, app.state.cursor); ok {
		target := "TARGET focus: " + svc.Identity
		if !svc.StopEligible {
			target += " (not stoppable)"
		}
		return actionHintVM{Target: target, Hints: hints}
	}
	return actionHintVM{Target: "TARGET none", Hints: []keyHintVM{{Key: "r", Label: "刷新"}, {Key: "/", Label: "过滤"}}}
}

func defaultKeyHints() []keyHintVM {
	return []keyHintVM{
		{Key: "j/k", Label: "移动焦点"},
		{Key: "space", Label: "选择服务组"},
		{Key: "/", Label: "过滤服务"},
		{Key: "d", Label: "查看证据"},
		{Key: "p", Label: "预览停止"},
		{Key: "s", Label: "停止"},
		{Key: "r", Label: "重新扫描"},
		{Key: "?", Label: "帮助"},
		{Key: "q", Label: "退出"},
	}
}

func buildStatusText(app fullscreenApp, services []model.ServiceRecord, excluded int) string {
	if app.mode != modeList {
		return footerLine(app)
	}
	refresh := displayRefreshState(app)
	refreshText := refreshStatusText(refresh)
	status := fmt.Sprintf("last scan: %d primary/review service(s), %d hidden protected listener(s)", len(services), excluded)
	if app.state.filter != "" {
		status += " · filter " + app.state.filter
	}
	if app.state.message != "" {
		if refresh.Status == refreshStatusStale {
			return app.state.message + " · " + refreshText
		}
		return app.state.message
	}
	switch refresh.Status {
	case refreshStatusStale, refreshStatusRefreshing, refreshStatusError:
		return refreshText
	default:
		if refresh.Message != "" {
			return refreshText
		}
		return status + " · " + refreshText
	}
}

func terminalLabel(size terminalDimensions) string {
	term := os.Getenv("TERM")
	if term == "" {
		term = "terminal"
	}
	return fmt.Sprintf("TERM=%s · %dx%d", term, size.width, size.height)
}
