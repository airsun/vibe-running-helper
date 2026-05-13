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
	Metrics          []metricVM
	PolicyText       string
	FocusPath        string
	FilterLabel      string
	RangeTitle       string
	Rows             []serviceRowVM
	Inspect          inspectVM
	Events           []eventVM
	Keys             []keyHintVM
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
	Runtime        string
	ScrollMarker   string
	StopEligible   bool
	Classification model.Classification
}

type inspectVM struct {
	Scope      string
	Identity   string
	Risk       riskLevel
	State      string
	Score      int
	Project    string
	Process    string
	Ports      string
	Evidence   []evidenceLineVM
	Warnings   []string
	Recovery   string
	Summary    selectionSummary
	HasFocused bool
}

type evidenceLineVM struct {
	Kind  string
	Key   string
	Value string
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

func buildDashboardVM(app fullscreenApp, services []model.ServiceRecord, size terminalDimensions) dashboardVM {
	if size.width < 80 {
		size.width = 80
	}
	if size.height < 18 {
		size.height = 18
	}

	stats := summarizeDashboard(services, app.state)
	focusPath := "none"
	if svc, ok := focusedService(services, app.state.cursor); ok {
		focusPath = servicePath(svc)
	}
	filterLabel := "all"
	if app.state.filter != "" {
		filterLabel = app.state.filter
	}

	visibleRows := dashboardVisibleRows(size)
	top, end := listWindow(len(services), app.state.top, visibleRows)
	vm := dashboardVM{
		RootLabel:        rootLabel(app),
		TerminalLabel:    terminalLabel(size),
		SnapshotLabel:    app.snap.ScannedAt.Format("15:04:05"),
		AutoRefreshLabel: "paused",
		Metrics: []metricVM{
			{Label: "服务组", Value: fmt.Sprintf("%02d", stats.Services)},
			{Label: "已选择", Value: fmt.Sprintf("%02d", stats.Selected)},
			{Label: "可停止", Value: fmt.Sprintf("%02d", stats.Stoppable)},
			{Label: "需确认", Value: fmt.Sprintf("%02d", stats.Review+stats.Unknown)},
			{Label: "受保护", Value: fmt.Sprintf("%02d", stats.Protected)},
			{Label: "端口", Value: fmt.Sprintf("%02d", stats.Ports)},
		},
		PolicyText:  "默认可批量停止 -> review 先看 stop plan -> blocked 禁止 destructive action",
		FocusPath:   focusPath,
		FilterLabel: filterLabel,
		RangeTitle:  listTitle(len(services), top, end),
		Inspect:     buildInspectVM(app.snap, services, app.state),
		Events:      buildEventVMs(app, services),
		Keys:        defaultKeyHints(),
		StatusText:  buildStatusText(app, services),
		Mode:        app.mode,
		Message:     app.state.message,
		Wide:        size.width >= wideLayoutWidth,
		Size:        size,
	}
	for i := top; i < end; i++ {
		vm.Rows = append(vm.Rows, buildServiceRowVM(services[i], app.state, i, i-top, visibleRows, len(services), top))
	}
	return vm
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
		RiskLabel:      strings.ToUpper(string(risk)),
		State:          shortClass(svc.Classification),
		Score:          svc.Confidence,
		Port:           port,
		PIDPG:          pidpg,
		Project:        project,
		Service:        svc.Identity,
		Runtime:        empty(svc.Runtime),
		ScrollMarker:   scrollMarker(row, visibleRows, total, top),
		StopEligible:   svc.StopEligible,
		Classification: svc.Classification,
	}
}

func buildInspectVM(snap model.InventorySnapshot, services []model.ServiceRecord, state viewState) inspectVM {
	summary := summarizeSelection(snap, services, state)
	vm := inspectVM{
		Scope:   strings.ToUpper(summary.Scope),
		Summary: summary,
	}
	svc, ok := focusedService(services, state.cursor)
	if !ok {
		return vm
	}
	vm.HasFocused = true
	vm.Identity = svc.Identity
	vm.Risk = serviceRisk(svc)
	vm.State = string(svc.Classification)
	vm.Score = svc.Confidence
	vm.Project = serviceProjectText(svc)
	vm.Process = serviceProcessText(svc)
	vm.Ports = portsText(svc.Ports)
	for _, ev := range svc.Evidence {
		vm.Evidence = append(vm.Evidence, evidenceLineVM{
			Kind:  evidenceLabel(ev.Kind),
			Key:   ev.Key,
			Value: ev.Value,
		})
	}
	vm.Warnings = append(vm.Warnings, svc.Warnings...)
	if svc.Recovery != nil && svc.Recovery.Available {
		vm.Recovery = "cd " + svc.Recovery.CWD + " && " + svc.Recovery.Command
	}
	return vm
}

func buildEventVMs(app fullscreenApp, services []model.ServiceRecord) []eventVM {
	stats := summarizeDashboard(services, app.state)
	t := app.snap.ScannedAt.Format("15:04:05")
	events := []eventVM{
		{Time: t, Kind: "scan", Message: fmt.Sprintf("%d service group(s) from %d listening port(s)", stats.Services, stats.Ports)},
		{Time: t, Kind: "stop", Message: fmt.Sprintf("%d stoppable service group(s)", stats.Stoppable)},
		{Time: t, Kind: "review", Message: fmt.Sprintf("%d service group(s) need plan preview", stats.Review+stats.Unknown)},
		{Time: t, Kind: "block", Message: fmt.Sprintf("%d protected/self service group(s)", stats.Protected)},
	}
	if app.state.message != "" {
		events = append(events, eventVM{Time: t, Kind: "status", Message: app.state.message})
	}
	return events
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

func buildStatusText(app fullscreenApp, services []model.ServiceRecord) string {
	if app.mode != modeList {
		return footerLine(app)
	}
	focus := "none"
	if svc, ok := focusedService(services, app.state.cursor); ok {
		focus = svc.Identity
	}
	status := fmt.Sprintf("devsvc> focus %s; %d selected; p preview stop plan; / filter", focus, len(app.state.selected))
	if app.state.message != "" {
		status += "; " + app.state.message
	}
	return status
}

func terminalLabel(size terminalDimensions) string {
	term := os.Getenv("TERM")
	if term == "" {
		term = "terminal"
	}
	return fmt.Sprintf("TERM=%s · %dx%d", term, size.width, size.height)
}
