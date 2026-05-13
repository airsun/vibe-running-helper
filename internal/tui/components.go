package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"vibe-running-helper/internal/model"
)

func renderStyledFullScreen(app fullscreenApp, services []model.ServiceRecord, size terminalDimensions) string {
	vm := buildDashboardVM(app, services, size)
	theme := defaultTheme()
	var body string
	switch app.mode {
	case modeHelp:
		body = renderOverlay(vm, theme, "HELP", strings.Join(helpLines(), "\n"))
	case modeDetail:
		body = renderOverlay(vm, theme, "DETAIL", strings.Join(fullDetailLines(services, app.state.cursor), "\n"))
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
	top := renderTopBar(vm, theme, width)
	metrics := renderMetrics(vm, theme, width, 3)
	policy := renderPolicyBar(vm, theme, width, 3)
	bottomHeight := 6
	statusHeight := 1
	mainHeight := vm.Size.height - lipgloss.Height(top) - lipgloss.Height(metrics) - lipgloss.Height(policy) - bottomHeight - statusHeight
	if mainHeight < 8 {
		mainHeight = 8
	}

	leftWidth := width * 58 / 100
	if leftWidth < 62 {
		leftWidth = 62
	}
	if leftWidth > 86 {
		leftWidth = 86
	}
	gap := 1
	rightWidth := width - leftWidth - gap
	if rightWidth < 28 {
		rightWidth = 28
		leftWidth = width - rightWidth - gap
	}
	left := renderServicePanel(vm, theme, leftWidth, mainHeight)
	right := renderInspectPanel(vm, theme, rightWidth, mainHeight)
	main := lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", gap), right)

	bottomLeftWidth := width * 52 / 100
	bottomRightWidth := width - bottomLeftWidth - gap
	events := renderEventsPanel(vm, theme, bottomLeftWidth, bottomHeight)
	keys := renderKeysPanel(vm, theme, bottomRightWidth, bottomHeight)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top, events, strings.Repeat(" ", gap), keys)

	status := renderStatusBar(vm, theme, width)
	return lipgloss.JoinVertical(lipgloss.Left, top, metrics, policy, main, bottom, status)
}

func renderNarrowDashboard(vm dashboardVM, theme tuiTheme) string {
	width := vm.Size.width
	top := renderTopBar(vm, theme, width)
	status := renderStatusBar(vm, theme, width)
	tableHeight := vm.Size.height - lipgloss.Height(top) - lipgloss.Height(status)
	if tableHeight < 8 {
		tableHeight = 8
	}
	table := renderServicePanel(vm, theme, width, tableHeight)
	return lipgloss.JoinVertical(lipgloss.Left, top, table, status)
}

func renderOverlay(vm dashboardVM, theme tuiTheme, title, content string) string {
	width := vm.Size.width
	height := vm.Size.height - 2
	if height < 6 {
		height = 6
	}
	top := renderTopBar(vm, theme, width)
	panel := renderPanel(theme, title, cellClampLines(content, width-4, height-3), width, height)
	status := renderStatusBar(vm, theme, width)
	return lipgloss.JoinVertical(lipgloss.Left, top, panel, status)
}

func renderTopBar(vm dashboardVM, theme tuiTheme, width int) string {
	left := fmt.Sprintf("devsvc --root %s --mode tui", vm.RootLabel)
	right := vm.TerminalLabel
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
		label := theme.Muted.Render(cellFit(metric.Label, w-2))
		value := theme.Strong.Render(cellFit(metric.Value, w-2))
		cells = append(cells, lipgloss.NewStyle().Width(w).Render(label+"\n"+value))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func renderPolicyBar(vm dashboardVM, theme tuiTheme, width, height int) string {
	left := theme.Strong.Render("当前策略") + " " + theme.Muted.Render(cellFit(vm.PolicyText, width/3-8))
	center := theme.Strong.Render("焦点路径") + " " + theme.Muted.Render(cellFit(vm.FocusPath, width/3-8))
	right := theme.Strong.Render("输入反馈") + " " + theme.Muted.Render(cellFit("按 p 预览 stop plan，按 / 过滤="+vm.FilterLabel, width/3-8))
	return renderPanel(theme, "", lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(width/3-2).Render(left),
		lipgloss.NewStyle().Width(width/3-2).Render(center),
		lipgloss.NewStyle().Width(width-width/3*2-2).Render(right),
	), width, height)
}

func renderServicePanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	header := theme.Header.Render("SERVICES") + " " + theme.Muted.Render("服务组清单") + theme.Muted.Render("  filter: "+vm.FilterLabel+" · range "+vm.RangeTitle)
	var lines []string
	if vm.Wide {
		lines = append(lines, cellFit("选  信号        SERVICE                    PORTS      PID/PG     RUN      COMMAND", width-4))
	} else {
		lines = append(lines, cellFit("选  信号        PORTS     PROJECT          SERVICE", width-4))
	}
	maxRows := height - 4
	if maxRows < 1 {
		maxRows = 1
	}
	for _, row := range vm.Rows {
		line := renderServiceRow(row, theme, width-4, vm.Wide)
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

func renderServiceRow(row serviceRowVM, theme tuiTheme, width int, wide bool) string {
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
	if wide {
		line = fmt.Sprintf("%s %s  %s  %-24s %-9s %-10s %-8s %s",
			cursor,
			selected,
			risk,
			cellFit(row.Service, 24),
			cellFit(row.Port, 9),
			cellFit(row.PIDPG, 10),
			cellFit(row.Runtime, 8),
			cellFit(row.Project, 14),
		)
	} else {
		line = fmt.Sprintf("%s %s  %s  %-8s %-14s %s",
			cursor,
			selected,
			risk,
			cellFit(row.Port, 8),
			cellFit(row.Project, 14),
			cellFit(row.Service, max(10, width-39)),
		)
	}
	line = cellFit(line, width-2) + " " + row.ScrollMarker
	if row.Focused {
		return theme.ActiveRow.Width(width).Render(line)
	}
	if row.Selected {
		return theme.Selected.Width(width).Render(line)
	}
	return theme.Base.Width(width).Render(line)
}

func renderInspectPanel(vm dashboardVM, theme tuiTheme, width, height int) string {
	inspect := vm.Inspect
	title := theme.Header.Render("INSPECT") + " " + theme.Muted.Render("焦点服务") + theme.Muted.Render("  mode: evidence")
	var lines []string
	lines = append(lines,
		theme.Strong.Render(inspect.Scope),
		fmt.Sprintf("items: %d  eligible: %d  ports: %d", inspect.Summary.Total, inspect.Summary.Eligible, inspect.Summary.Ports),
		fmt.Sprintf("risk: safe=%d review=%d blocked=%d unknown=%d", inspect.Summary.Safe, inspect.Summary.Review, inspect.Summary.Blocked, inspect.Summary.Unknown),
		"",
	)
	if !inspect.HasFocused {
		lines = append(lines, "No focused service.")
		return renderPanel(theme, title, strings.Join(lines, "\n"), width, height)
	}
	lines = append(lines,
		theme.Strong.Render(cellFit(inspect.Identity, width-4)),
		fmt.Sprintf("risk: %s  state: %s (%d)", theme.risk(inspect.Risk).Render(strings.ToUpper(string(inspect.Risk))), inspect.State, inspect.Score),
		"project: "+cellFit(inspect.Project, width-13),
		"process: "+cellFit(inspect.Process, width-13),
		"ports: "+cellFit(inspect.Ports, width-10),
		theme.Muted.Render("tabs: 1 evidence  |  2 stop plan  |  3 recovery"),
		"",
		theme.Header.Render("EVIDENCE"),
	)
	for _, ev := range inspect.Evidence {
		lines = append(lines, fmt.Sprintf("%-10s %s=%s", ev.Kind, ev.Key, ev.Value))
	}
	if len(inspect.Warnings) > 0 {
		lines = append(lines, "", theme.Warning.Render("WARNINGS"))
		lines = append(lines, inspect.Warnings...)
	}
	if inspect.Recovery != "" {
		lines = append(lines, "", theme.Header.Render("RECOVERY"), inspect.Recovery)
	}
	return renderPanel(theme, title, cellClampLines(strings.Join(lines, "\n"), width-4, height-3), width, height)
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
		content = append(content, title)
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
	left = cellFit(left, width)
	right = cellFit(right, width)
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > width {
		return cellFit(left, width)
	}
	return left + strings.Repeat(" ", width-lipgloss.Width(left)-lipgloss.Width(right)) + right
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
