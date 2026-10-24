package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"vibe-running-helper/internal/model"
)

func renderStyledFullScreen(app fullscreenApp, services []model.ServiceRecord, size terminalDimensions) string {
	displayServices := displayServicesForState(services, app.state)
	vm := buildDashboardVM(app, services, size)
	theme := defaultTheme()
	var body string
	switch app.mode {
	case modeHelp:
		body = renderOverlay(vm, theme, "HELP", strings.Join(helpLines(), "\n"))
	case modeDetail:
		body = renderOverlay(vm, theme, "DETAIL", strings.Join(fullDetailLines(displayServices, app.state.cursor), "\n"))
	case modePlan, modeConfirm:
		body = renderOverlay(vm, theme, strings.ToUpper(string(app.mode)), strings.Join(planModeLines(app), "\n"))
	default:
		if vm.Wide {
			body = renderWideDashboard(vm, theme)
		} else {
			body = renderNarrowDashboard(vm, theme)
		}
	}
	return lipgloss.Place(vm.Size.width, vm.Size.height, lipgloss.Left, lipgloss.Top, body)
}

func renderWideDashboard(vm dashboardVM, theme tuiTheme) string {
	width := vm.Size.width
	top := renderHeaderBar(vm, theme, width)
	metrics := renderMetrics(vm, theme, width, 4)
	actionHeight := 3
	statusHeight := 1
	mainHeight := vm.Size.height - lipgloss.Height(top) - lipgloss.Height(metrics) - actionHeight - statusHeight
	if mainHeight < 8 {
		mainHeight = 8
	}

	gap := 1
	leftWidth, rightWidth := wideDashboardPaneWidths(width, gap)
	left := renderServicePanel(vm, theme, leftWidth, mainHeight)
	right := renderInspectPanel(vm, theme, rightWidth, mainHeight)
	main := lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", gap), right)

	action := renderActionStrip(vm, theme, width, actionHeight)
	status := renderStatusBar(vm, theme, width)
	return lipgloss.JoinVertical(lipgloss.Left, top, metrics, main, action, status)
}

func wideDashboardPaneWidths(width, gap int) (int, int) {
	leftWidth := width * 70 / 100
	if leftWidth < 78 {
		leftWidth = 78
	}
	if leftWidth > width-30 {
		leftWidth = width - 30
	}
	rightWidth := width - leftWidth - gap
	if rightWidth < 28 {
		rightWidth = 28
		leftWidth = width - rightWidth - gap
	}
	return leftWidth, rightWidth
}

func renderNarrowDashboard(vm dashboardVM, theme tuiTheme) string {
	width := vm.Size.width
	top := renderHeaderBar(vm, theme, width)
	status := renderStatusBar(vm, theme, width)
	action := renderActionStrip(vm, theme, width, 3)
	tableHeight := vm.Size.height - lipgloss.Height(top) - lipgloss.Height(action) - lipgloss.Height(status)
	if tableHeight < 8 {
		tableHeight = 8
	}
	table := renderServicePanel(vm, theme, width, tableHeight)
	return lipgloss.JoinVertical(lipgloss.Left, top, table, action, status)
}

func renderOverlay(vm dashboardVM, theme tuiTheme, title, content string) string {
	width := vm.Size.width
	height := vm.Size.height - 2
	if height < 6 {
		height = 6
	}
	top := renderHeaderBar(vm, theme, width)
	panel := renderPanel(theme, title, cellClampLines(content, width-4, height-3), width, height)
	status := renderStatusBar(vm, theme, width)
	return lipgloss.JoinVertical(lipgloss.Left, top, panel, status)
}

func renderHeaderBar(vm dashboardVM, theme tuiTheme, width int) string {
	left := vm.HeaderTitle
	right := vm.HeaderContext
	return theme.Status.Width(width).Render(cellLeftRight(left, right, width))
}

func renderMetrics(vm dashboardVM, theme tuiTheme, width, height int) string {
	if len(vm.Metrics) == 0 {
		return renderPanel(theme, "METRICS", "", width, height)
	}
	cellWidth := width / len(vm.Metrics)
	var cells []string
	for i, metric := range vm.Metrics {
		w := cellWidth
		if i == len(vm.Metrics)-1 {
			w = width - cellWidth*(len(vm.Metrics)-1)
		}
		label := theme.Muted.Render(cellFit(metric.Label, w-4))
		value := theme.Strong.Render(cellFit(metric.Value, w-4))
		cells = append(cells, theme.Panel.Width(w).Height(height).Render(label+"\n"+value))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func renderServicePanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	header := theme.Header.Render("SERVICES") + " " + theme.Muted.Render("服务组清单") + theme.Muted.Render("  filter: "+vm.FilterLabel+" · range "+vm.RangeTitle)
	if vm.Excluded.Count > 0 {
		header += theme.Muted.Render(" · " + vm.Excluded.Label)
	}
	layout := serviceTableLayout(width-4, vm.Wide)
	var lines []string
	lines = append(lines, renderServiceHeader(layout))
	maxRows := height - 4
	if maxRows < 1 {
		maxRows = 1
	}
	for _, row := range vm.Rows {
		line := renderServiceRow(row, theme, layout)
		lines = append(lines, line)
		if len(lines) >= maxRows {
			break
		}
	}
	for len(lines) < maxRows {
		lines = append(lines, "")
	}
	return renderPanel(theme, header, strings.Join(lines, "\n"), width, height)
}

type serviceTableColumns struct {
	Width      int
	Cursor     int
	Select     int
	Risk       int
	Service    int
	Ports      int
	Project    int
	Run        int
	PIDPG      int
	Scroll     int
	Wide       bool
	Separators int
}

func serviceTableLayout(width int, wide bool) serviceTableColumns {
	if width < 30 {
		width = 30
	}
	if !wide {
		layout := serviceTableColumns{
			Cursor: 1, Select: 2, Risk: 8, Ports: 8, Project: 14, Scroll: 1, Wide: false, Separators: 6,
		}
		fixed := layout.Cursor + layout.Select + layout.Risk + layout.Ports + layout.Project + layout.Scroll + layout.Separators
		layout.Service = max(10, width-fixed)
		layout.Width = fixed + layout.Service
		return layout
	}

	contentWidth := width
	if contentWidth > 132 {
		contentWidth = 132
	}
	layout := serviceTableColumns{
		Cursor: 1, Select: 2, Risk: 8, Ports: 7, Run: 8, PIDPG: 11, Scroll: 1, Wide: true, Separators: 8,
	}
	fixed := layout.Cursor + layout.Select + layout.Risk + layout.Ports + layout.Run + layout.PIDPG + layout.Scroll + layout.Separators
	remaining := contentWidth - fixed
	if remaining < 36 {
		remaining = 36
		contentWidth = fixed + remaining
		if contentWidth > width {
			contentWidth = width
		}
	}
	layout.Project = clampInt(remaining/3, 12, 24)
	layout.Service = remaining - layout.Project
	if layout.Service > 40 {
		layout.Service = 40
	}
	if layout.Service < 24 {
		layout.Service = 24
	}
	layout.Width = layout.Cursor + layout.Select + layout.Risk + layout.Service + layout.Ports + layout.Project + layout.Run + layout.PIDPG + layout.Scroll + layout.Separators
	if layout.Width > width {
		over := layout.Width - width
		if layout.Project-over >= 10 {
			layout.Project -= over
		} else {
			over -= max(0, layout.Project-10)
			layout.Project = min(layout.Project, 10)
			layout.Service = max(12, layout.Service-over)
		}
		layout.Width = layout.Cursor + layout.Select + layout.Risk + layout.Service + layout.Ports + layout.Project + layout.Run + layout.PIDPG + layout.Scroll + layout.Separators
	}
	return layout
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func renderServiceHeader(layout serviceTableColumns) string {
	if layout.Wide {
		return serviceTableLine(layout,
			"",
			"选",
			"判断",
			"SERVICE",
			"PORTS",
			"PROJECT",
			"RUN",
			"PID/PG",
			"",
		)
	}
	return serviceTableLine(layout,
		"",
		"选",
		"判断",
		"SERVICE",
		"PORTS",
		"PROJECT",
		"",
		"",
		"",
	)
}

func renderServiceRow(row serviceRowVM, theme tuiTheme, layout serviceTableColumns) string {
	selected := "□"
	if row.Selected {
		selected = "☑"
	}
	cursor := " "
	if row.Focused {
		cursor = "›"
	}
	risk := theme.risk(row.Risk).Render(cellFit(row.RiskLabel, 8))
	var line string
	if layout.Wide {
		line = serviceTableLine(layout,
			cursor,
			selected,
			risk,
			row.ServiceLabel,
			row.Port,
			row.Project,
			row.Runtime,
			row.PIDPG,
			row.ScrollMarker,
		)
	} else {
		line = serviceTableLine(layout,
			cursor,
			selected,
			risk,
			row.ServiceLabel,
			row.Port,
			row.Project,
			"",
			"",
			row.ScrollMarker,
		)
	}
	if row.Focused {
		return theme.ActiveRow.Width(layout.Width).Render(line)
	}
	if row.Selected {
		return theme.Selected.Width(layout.Width).Render(line)
	}
	return theme.Base.Width(layout.Width).Render(line)
}

func serviceTableLine(layout serviceTableColumns, cursor, selected, risk, service, ports, project, run, pidpg, scroll string) string {
	if layout.Wide {
		return strings.Join([]string{
			cellFit(cursor, layout.Cursor),
			cellFit(selected, layout.Select),
			cellFit(risk, layout.Risk),
			cellFit(service, layout.Service),
			cellFit(ports, layout.Ports),
			cellFit(project, layout.Project),
			cellFit(run, layout.Run),
			cellFit(pidpg, layout.PIDPG),
			cellFit(scroll, layout.Scroll),
		}, " ")
	}
	return strings.Join([]string{
		cellFit(cursor, layout.Cursor),
		cellFit(selected, layout.Select),
		cellFit(risk, layout.Risk),
		cellFit(ports, layout.Ports),
		cellFit(project, layout.Project),
		cellFit(service, layout.Service),
		cellFit(scroll, layout.Scroll),
	}, " ")
}

func renderActionStrip(vm dashboardVM, theme tuiTheme, width, height int) string {
	var parts []string
	parts = append(parts, theme.Strong.Render(cellFit(vm.Action.Target, max(20, width/2))))
	for _, hint := range vm.Action.Hints {
		parts = append(parts, theme.Key.Render(hint.Key)+" "+hint.Label)
	}
	body := cellFit(strings.Join(parts, "   "), width-4)
	return renderPanel(theme, "", body, width, height)
}

func renderInspectPanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	inspect := vm.Inspect
	title := theme.Header.Render("FOCUS") + " " + theme.Muted.Render("当前服务")
	var lines []string
	lines = append(lines,
		theme.Strong.Render(inspect.Scope),
		fmt.Sprintf("items: %d  eligible: %d  ports: %d", inspect.Summary.Total, inspect.Summary.Eligible, inspect.Summary.Ports),
		fmt.Sprintf("判断: 可停止=%d 需确认=%d 受保护=%d 未知=%d", inspect.Summary.Safe, inspect.Summary.Review, inspect.Summary.Blocked, inspect.Summary.Unknown),
		"",
	)
	if len(inspect.SelectionCautions) > 0 {
		lines = append(lines, theme.Warning.Render("ATTENTION selection"))
		for _, caution := range inspect.SelectionCautions {
			lines = append(lines, renderCueLine(caution, theme, width))
		}
		lines = append(lines, "")
	}
	if !inspect.HasFocused {
		lines = append(lines, "No focused service.")
		return renderPanel(theme, title, strings.Join(lines, "\n"), width, height)
	}
	lines = append(lines,
		theme.Strong.Render(cellFit(inspect.Identity, width-4)),
		fmt.Sprintf("判断: %s  %s  %s (%d)", theme.risk(inspect.Risk).Render(riskDisplayLabel(inspect.Risk)), riskDecisionText(inspect.Risk), inspect.Explanation, inspect.Score),
		"project: "+cellFit(inspect.Project, width-13),
		"process: "+cellFit(inspect.Process, width-13),
		"ports: "+cellFit(inspect.Ports, width-10),
		theme.Muted.Render(fmt.Sprintf("raw: d detail evidence (%d items)", inspect.RawCount)),
		"",
	)
	lines = appendCueSection(lines, theme, width, "WHY", inspect.Supports)
	lines = appendCueSection(lines, theme, width, "ATTENTION", inspect.Cautions)
	lines = appendCueSection(lines, theme, width, "IMPACT", inspect.Impact)
	lines = appendCueSection(lines, theme, width, "RECOVERY", inspect.Recovery)
	lines = appendActionSection(lines, theme, width, inspect.Actions)
	return renderPanel(theme, title, cellClampLines(strings.Join(lines, "\n"), width-4, height-3), width, height)
}

func appendCueSection(lines []string, theme tuiTheme, width int, title string, cues []cueVM) []string {
	if len(cues) == 0 {
		return lines
	}
	if len(lines) > 0 && lines[len(lines)-1] != "" {
		lines = append(lines, "")
	}
	header := theme.Header.Render(title)
	if title == "ATTENTION" {
		header = theme.Warning.Render(title)
	}
	lines = append(lines, header)
	for _, cue := range cues {
		lines = append(lines, renderCueLine(cue, theme, width))
	}
	return lines
}

func appendActionSection(lines []string, theme tuiTheme, width int, actions []actionCueVM) []string {
	if len(actions) == 0 {
		return lines
	}
	if len(lines) > 0 && lines[len(lines)-1] != "" {
		lines = append(lines, "")
	}
	lines = append(lines, theme.Header.Render("ACTION"))
	for _, action := range actions {
		lines = append(lines, cellFit("> "+actionDisplay(action), width-4))
	}
	return lines
}

func renderCueLine(cue cueVM, theme tuiTheme, width int) string {
	prefix := "+"
	if cue.Severity == string(model.CueSeverityReview) {
		prefix = "!"
	}
	if cue.Severity == string(model.CueSeverityBlocked) {
		prefix = "x"
	}
	text := prefix + " " + cue.Label
	if cue.Detail != "" {
		text += ": " + cue.Detail
	}
	if cue.Severity == string(model.CueSeverityReview) || cue.Severity == string(model.CueSeverityBlocked) {
		return theme.Warning.Render(cellFit(text, width-4))
	}
	return cellFit(text, width-4)
}

func actionDisplay(action actionCueVM) string {
	switch action.ID {
	case "preview-stop":
		return "p 预览停止计划"
	case "open-detail":
		return "d 查看证据"
	case "stop":
		return "s 预览后停止"
	case "review-only":
		return "仅查看，不默认停止"
	default:
		if action.Label != "" {
			return action.Label
		}
		return action.ID
	}
}

func renderEventsPanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	title := theme.Header.Render("EVENTS") + " " + theme.Muted.Render("最近运行变化")
	var lines []string
	for _, ev := range vm.Events {
		lines = append(lines, fmt.Sprintf("%s  %-7s %s", ev.Time, ev.Kind, ev.Message))
	}
	return renderPanel(theme, title, cellClampLines(strings.Join(lines, "\n"), width-4, height-3), width, height)
}

func renderKeysPanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	title := theme.Header.Render("KEYS") + " " + theme.Muted.Render("键盘操作面")
	var lines []string
	pair := []string{}
	for _, hint := range vm.Keys {
		pair = append(pair, theme.Key.Render(hint.Key)+" "+hint.Label)
		if len(pair) == 3 {
			lines = append(lines, strings.Join(pair, "   "))
			pair = nil
		}
	}
	if len(pair) > 0 {
		lines = append(lines, strings.Join(pair, "   "))
	}
	return renderPanel(theme, title, cellClampLines(strings.Join(lines, "\n"), width-4, height-3), width, height)
}

func renderStatusBar(vm dashboardVM, theme tuiTheme, width int) string {
	return theme.Status.Width(width).Render(cellLeftRight(vm.StatusText, strings.ToUpper(string(vm.Mode)), width))
}

func renderPanel(theme tuiTheme, title, body string, width, height int) string {
	if width < 4 {
		width = 4
	}
	if height < 3 {
		height = 3
	}
	lines := strings.Split(body, "\n")
	innerHeight := height - 2
	if title != "" {
		innerHeight--
	}
	var content []string
	if title != "" {
		content = append(content, cellFit(title, width-4))
	}
	for _, line := range lines {
		if len(content) >= innerHeight {
			break
		}
		content = append(content, cellFit(line, width-4))
	}
	for len(content) < innerHeight {
		content = append(content, "")
	}
	return theme.Panel.Width(width).Height(height).Render(strings.Join(content, "\n"))
}

func cellClampLines(value string, width, height int) string {
	if height < 1 {
		return ""
	}
	var lines []string
	for _, line := range strings.Split(value, "\n") {
		lines = append(lines, cellFit(line, width))
		if len(lines) >= height {
			break
		}
	}
	return strings.Join(lines, "\n")
}

func cellLeftRight(left, right string, width int) string {
	left = cellTrim(left, width)
	right = cellTrim(right, width)
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > width {
		availableRight := width - lipgloss.Width(left) - 1
		if availableRight >= 10 {
			right = cellTrim(right, availableRight)
		} else {
			return cellFit(left, width)
		}
	}
	return left + strings.Repeat(" ", width-lipgloss.Width(left)-lipgloss.Width(right)) + right
}

func cellTrim(value string, width int) string {
	return strings.TrimRight(cellFit(value, width), " ")
}

func cellFit(value string, width int) string {
	if width <= 0 {
		return ""
	}
	value = strings.ReplaceAll(value, "\n", " ")
	if lipgloss.Width(value) > width {
		runes := []rune(value)
		for len(runes) > 0 && lipgloss.Width(string(runes))+3 > width {
			runes = runes[:len(runes)-1]
		}
		if width <= 3 {
			value = string(runes)
		} else {
			value = string(runes) + "..."
		}
	}
	if pad := width - lipgloss.Width(value); pad > 0 {
		value += strings.Repeat(" ", pad)
	}
	return value
}
