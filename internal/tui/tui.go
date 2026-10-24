package tui

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/control"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
	"vibe-running-helper/internal/output"
)

type viewState struct {
	filter       string
	cursor       int
	top          int
	selected     map[string]bool
	message      string
	showExcluded bool
}

type keyEvent struct {
	name string
	ch   rune
}

type screenMode string

const (
	modeList    screenMode = "list"
	modeFilter  screenMode = "filter"
	modeDetail  screenMode = "detail"
	modePlan    screenMode = "plan"
	modeConfirm screenMode = "confirm"
	modeHelp    screenMode = "help"
)

type riskLevel string

const (
	riskSafe    riskLevel = "safe"
	riskReview  riskLevel = "review"
	riskBlocked riskLevel = "blocked"
	riskUnknown riskLevel = "unknown"
)

type selectionSummary struct {
	Scope        string
	Total        int
	Eligible     int
	Safe         int
	Review       int
	Blocked      int
	Unknown      int
	Ports        int
	Warnings     int
	Hidden       int
	Projects     []string
	ServiceNames []string
}

type dashboardStats struct {
	Services  int
	Selected  int
	Stoppable int
	Review    int
	Protected int
	Unknown   int
	Ports     int
	Excluded  int
}

type fullscreenApp struct {
	cfg          config.Config
	snap         model.InventorySnapshot
	state        viewState
	mode         screenMode
	filterDraft  string
	plan         *model.StopPlan
	confirmToken string
	confirmInput string
	lastRefresh  time.Time
	refresh      refreshState
}

func Run(cfg config.Config) error {
	if _, err := terminalSize(os.Stdout); err != nil {
		return runLineMode(cfg)
	}
	if !isCharacterDevice(os.Stdin) {
		return runLineMode(cfg)
	}
	return runFullScreen(cfg)
}

func runLineMode(cfg config.Config) error {
	reader := bufio.NewReader(os.Stdin)
	state := viewState{selected: map[string]bool{}}
	snap, err := inventory.Snapshot(cfg)
	if err != nil {
		return err
	}
	for {
		services := displayServicesForState(snap.Services, state)
		state.clamp(len(services))
		clear()
		render(os.Stdout, cfg, snap, services, state)
		fmt.Print("\n> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		state.message = ""
		if line == "" {
			continue
		}
		switch {
		case line == "q":
			return nil
		case line == "?", line == "h":
			showHelp(reader)
		case line == "r":
			snap, err = inventory.Snapshot(cfg)
			if err != nil {
				state.message = err.Error()
				break
			}
			state.selected = pruneSelection(state.selected, snap)
			state.message = fmt.Sprintf("refreshed %d service(s)", len(snap.Services))
		case line == "j" || line == "down" || line == "n":
			state.move(1, len(services))
		case line == "k" || line == "up":
			state.move(-1, len(services))
		case strings.HasPrefix(line, "/"):
			state.filter = strings.TrimSpace(strings.TrimPrefix(line, "/"))
			state.cursor = 0
			state.top = 0
		case line == "C":
			state.filter = ""
			state.cursor = 0
			state.top = 0
		case line == "b":
			state.showExcluded = !state.showExcluded
			state.cursor = 0
			state.top = 0
			if state.showExcluded {
				state.message = "showing excluded protected listeners"
			} else {
				state.message = "hidden protected listeners collapsed"
			}
		case line == "c":
			state.selected = map[string]bool{}
			state.message = "selection cleared"
		case line == "v":
			count := selectVisibleEligible(state.selected, services)
			state.message = fmt.Sprintf("selected %d visible eligible service(s)", count)
		case line == "u":
			count := unselectVisible(state.selected, services)
			state.message = fmt.Sprintf("unselected %d visible service(s)", count)
		case line == "x" || strings.HasPrefix(line, "x "):
			arg := strings.TrimSpace(strings.TrimPrefix(line, "x"))
			if toggleSelection(state.selected, snap, services, state.cursor, arg) {
				state.message = "selection updated"
			} else {
				state.message = "service not found"
			}
		case line == "d" || strings.HasPrefix(line, "d "):
			showDetail(reader, snap, services, state.cursor, strings.TrimSpace(strings.TrimPrefix(line, "d")))
		case line == "p":
			if selector, ok := selectedOrFocusedSelector(state, services); ok {
				showPlanSelector(reader, snap, selector)
			} else {
				state.message = "no focused or selected service"
			}
		case strings.HasPrefix(line, "p "):
			showPlan(reader, snap, strings.TrimSpace(strings.TrimPrefix(line, "p ")), false)
		case line == "s":
			if selector, ok := selectedOrFocusedSelector(state, services); ok {
				stopSelector(reader, cfg, snap, selector)
				state.selected = map[string]bool{}
				snap, _ = inventory.Snapshot(cfg)
			} else {
				state.message = "no focused or selected service"
			}
		case strings.HasPrefix(line, "s "):
			stopService(reader, cfg, snap, strings.TrimSpace(strings.TrimPrefix(line, "s ")), false)
			snap, _ = inventory.Snapshot(cfg)
		case line == "f":
			if selector, ok := selectedOrFocusedSelector(state, services); ok {
				selector.Force = true
				stopSelector(reader, cfg, snap, selector)
				state.selected = map[string]bool{}
				snap, _ = inventory.Snapshot(cfg)
			} else {
				state.message = "no focused or selected service"
			}
		case strings.HasPrefix(line, "f "):
			stopService(reader, cfg, snap, strings.TrimSpace(strings.TrimPrefix(line, "f ")), true)
			snap, _ = inventory.Snapshot(cfg)
		case line == "a":
			showPlanSelector(reader, snap, model.StopSelector{AllDev: true})
		case line == "A":
			stopSelector(reader, cfg, snap, model.StopSelector{AllDev: true})
			state.selected = map[string]bool{}
			snap, _ = inventory.Snapshot(cfg)
		case line == "P" || strings.HasPrefix(line, "P "):
			selector, ok := projectSelectorFromArgOrFocus(strings.TrimSpace(strings.TrimPrefix(line, "P")), services, state.cursor)
			if !ok {
				state.message = "focused service has no project"
				break
			}
			showPlanSelector(reader, snap, selector)
		case line == "S" || strings.HasPrefix(line, "S "):
			selector, ok := projectSelectorFromArgOrFocus(strings.TrimSpace(strings.TrimPrefix(line, "S")), services, state.cursor)
			if !ok {
				state.message = "focused service has no project"
				break
			}
			stopSelector(reader, cfg, snap, selector)
			state.selected = map[string]bool{}
			snap, _ = inventory.Snapshot(cfg)
		default:
			state.message = "unknown command"
		}
	}
}

func (app *fullscreenApp) handleKey(key keyEvent, services []model.ServiceRecord) (bool, error) {
	app.state.message = ""
	if key.name == "ctrl-c" {
		return true, nil
	}
	switch app.mode {
	case modeFilter:
		app.handleFilterKey(key)
		return false, nil
	case modeHelp, modeDetail, modePlan:
		if key.name == "esc" || key.name == "enter" || key.name == "q" || key.name == "d" || key.name == "p" || key.name == "?" {
			app.mode = modeList
			app.plan = nil
		}
		return false, nil
	case modeConfirm:
		return app.handleConfirmKey(key)
	default:
		return app.handleListKey(key, services)
	}
}

func (app *fullscreenApp) handleListKey(key keyEvent, services []model.ServiceRecord) (bool, error) {
	switch key.name {
	case "q":
		return true, nil
	case "up", "k":
		app.state.move(-1, len(services))
		app.refresh.LastFocusMoveAt = time.Now()
	case "down", "j", "n":
		app.state.move(1, len(services))
		app.refresh.LastFocusMoveAt = time.Now()
	case "pageup":
		app.state.move(-10, len(services))
		app.refresh.LastFocusMoveAt = time.Now()
	case "pagedown":
		app.state.move(10, len(services))
		app.refresh.LastFocusMoveAt = time.Now()
	case "g":
		app.state.cursor = 0
		app.state.top = 0
		app.refresh.LastFocusMoveAt = time.Now()
	case "G":
		app.state.cursor = len(services) - 1
		app.refresh.LastFocusMoveAt = time.Now()
	case "/":
		app.mode = modeFilter
		app.filterDraft = app.state.filter
	case "C":
		app.state.filter = ""
		app.state.cursor = 0
		app.state.top = 0
	case "b":
		app.state.showExcluded = !app.state.showExcluded
		app.state.cursor = 0
		app.state.top = 0
		if app.state.showExcluded {
			app.state.message = "showing excluded protected listeners"
		} else {
			app.state.message = "hidden protected listeners collapsed"
		}
	case "c":
		app.state.selected = map[string]bool{}
		app.state.message = "selection cleared"
	case "x", "space":
		if toggleSelection(app.state.selected, app.snap, services, app.state.cursor, "") {
			app.state.message = "selection updated"
		} else {
			app.state.message = "service not found"
		}
	case "v":
		count := selectVisibleEligible(app.state.selected, services)
		app.state.message = fmt.Sprintf("selected %d visible eligible service(s)", count)
	case "u":
		count := unselectVisible(app.state.selected, services)
		app.state.message = fmt.Sprintf("unselected %d visible service(s)", count)
	case "d", "enter":
		if _, ok := focusedService(services, app.state.cursor); ok {
			app.mode = modeDetail
		} else {
			app.state.message = "no focused service"
		}
	case "p":
		app.openPlan(services, false, model.StopSelector{})
	case "s":
		app.openConfirm(services, false, model.StopSelector{})
	case "f":
		app.openConfirm(services, true, model.StopSelector{})
	case "a":
		app.openPlan(services, false, model.StopSelector{AllDev: true})
	case "A":
		app.openConfirm(services, false, model.StopSelector{AllDev: true})
	case "P":
		selector, ok := projectSelectorFromArgOrFocus("", services, app.state.cursor)
		if !ok {
			app.state.message = "focused service has no project"
			break
		}
		app.openPlan(services, false, selector)
	case "S":
		selector, ok := projectSelectorFromArgOrFocus("", services, app.state.cursor)
		if !ok {
			app.state.message = "focused service has no project"
			break
		}
		app.openConfirm(services, false, selector)
	case "?":
		app.mode = modeHelp
	case "r":
		return false, app.refreshSnapshot()
	}
	return false, nil
}

func (app *fullscreenApp) handleFilterKey(key keyEvent) {
	switch key.name {
	case "esc":
		app.state.filter = app.filterDraft
		app.mode = modeList
	case "enter":
		app.state.filter = app.filterDraft
		app.mode = modeList
	case "backspace":
		if len(app.filterDraft) > 0 {
			app.filterDraft = app.filterDraft[:len(app.filterDraft)-1]
			app.state.filter = app.filterDraft
			app.state.cursor = 0
			app.state.top = 0
		}
	default:
		if key.ch >= 32 && key.ch != 127 {
			app.filterDraft += string(key.ch)
			app.state.filter = app.filterDraft
			app.state.cursor = 0
			app.state.top = 0
		}
	}
}

func (app *fullscreenApp) handleConfirmKey(key keyEvent) (bool, error) {
	switch key.name {
	case "esc", "q":
		app.mode = modeList
		app.plan = nil
		app.confirmInput = ""
		app.state.message = "cancelled"
	case "backspace":
		if len(app.confirmInput) > 0 {
			app.confirmInput = app.confirmInput[:len(app.confirmInput)-1]
		}
	case "enter":
		if app.confirmInput != app.confirmToken {
			app.state.message = fmt.Sprintf("confirmation must match %q", app.confirmToken)
			app.confirmInput = ""
			return false, nil
		}
		if app.plan == nil {
			app.mode = modeList
			return false, nil
		}
		result, err := control.Execute(*app.plan, app.cfg)
		if err != nil {
			app.state.message = err.Error()
			app.confirmInput = ""
			return false, nil
		}
		app.state.message = summarizeStopResult(result)
		app.state.selected = map[string]bool{}
		app.confirmInput = ""
		app.mode = modeList
		return false, app.refreshSnapshot()
	default:
		if key.ch >= 32 && key.ch != 127 {
			app.confirmInput += string(key.ch)
		}
	}
	return false, nil
}

func (app *fullscreenApp) openPlan(services []model.ServiceRecord, force bool, selector model.StopSelector) {
	if selectorIsEmpty(selector) {
		var ok bool
		selector, ok = selectedOrFocusedSelector(app.state, services)
		if !ok {
			app.state.message = "no focused or selected service"
			return
		}
	}
	selector.Force = force || selector.Force
	plan := control.CreatePlan(app.snap, selector)
	app.plan = &plan
	app.mode = modePlan
}

func (app *fullscreenApp) openConfirm(services []model.ServiceRecord, force bool, selector model.StopSelector) {
	if selectorIsEmpty(selector) {
		var ok bool
		selector, ok = selectedOrFocusedSelector(app.state, services)
		if !ok {
			app.state.message = "no focused or selected service"
			return
		}
	}
	selector.Force = force || selector.Force
	plan := control.CreatePlan(app.snap, selector)
	app.plan = &plan
	if len(plan.Targets) == 0 {
		app.mode = modePlan
		app.state.message = "nothing to stop"
		return
	}
	app.confirmToken = "yes"
	if plan.RequiresForce || plan.Signal == "SIGKILL" {
		app.confirmToken = "force"
	}
	app.confirmInput = ""
	app.mode = modeConfirm
}

func (app *fullscreenApp) refreshSnapshot() error {
	app.ensureRefreshState(time.Now())
	before := app.snap
	visible := displayServicesForState(before.Services, app.state)
	app.refresh.Status = refreshStatusRefreshing
	snap, err := inventory.Snapshot(app.cfg)
	if err != nil {
		app.refresh.Status = refreshStatusError
		app.refresh.Message = "refresh failed: " + err.Error()
		app.state.message = app.refresh.Message
		return err
	}
	diff := diffSnapshots(before, snap, visible, app.state)
	app.snap = snap
	app.state.selected = pruneSelection(app.state.selected, snap)
	app.lastRefresh = time.Now()
	app.resetRefreshBaseline(app.lastRefresh, formatRefreshResult(diff))
	app.state.message = app.refresh.Message
	return nil
}

func dashboardMainRows(size terminalDimensions) int {
	rows := size.height - 16
	if rows < 6 {
		return 6
	}
	return rows
}

func summarizeDashboard(services []model.ServiceRecord, state viewState) dashboardStats {
	stats := dashboardStats{
		Services: len(services),
		Selected: len(state.selected),
		Ports:    uniquePortCount(services),
	}
	for _, svc := range services {
		if svc.StopEligible {
			stats.Stoppable++
		}
		switch serviceRisk(svc) {
		case riskReview:
			stats.Review++
		case riskBlocked:
			stats.Protected++
		case riskUnknown:
			stats.Unknown++
		}
	}
	return stats
}

type displayBuckets struct {
	Rows     []model.ServiceRecord
	Excluded []model.ServiceRecord
}

func displayServicesForState(services []model.ServiceRecord, state viewState) []model.ServiceRecord {
	return buildDisplayBuckets(services, state).Rows
}

func buildDisplayBuckets(services []model.ServiceRecord, state viewState) displayBuckets {
	filtered := filterServices(services, state.filter)
	includeExcluded := state.showExcluded || state.filter != ""
	buckets := displayBuckets{}
	for _, svc := range filtered {
		if isExcludedListener(svc) {
			buckets.Excluded = append(buckets.Excluded, svc)
			if !includeExcluded {
				continue
			}
		}
		buckets.Rows = append(buckets.Rows, svc)
	}
	return buckets
}

func isExcludedListener(svc model.ServiceRecord) bool {
	if svc.StopEligible {
		return false
	}
	if svc.Project != nil {
		return false
	}
	if svc.Runtime != "" || svc.Framework != "" {
		return false
	}
	return true
}

func rootLabel(app fullscreenApp) string {
	if len(app.cfg.Roots) > 0 {
		return strings.Join(app.cfg.Roots, ",")
	}
	if len(app.snap.Roots) > 0 {
		return strings.Join(app.snap.Roots, ",")
	}
	return "-"
}

func servicePath(svc model.ServiceRecord) string {
	if svc.Project == nil {
		return svc.Identity
	}
	if svc.Project.RelativeCWD != "" {
		return svc.Project.Name + "/" + svc.Project.RelativeCWD
	}
	return svc.Project.Name
}

func footerLine(app fullscreenApp) string {
	switch app.mode {
	case modeFilter:
		return fmt.Sprintf("filter: %s_  enter apply | esc done | backspace delete", app.filterDraft)
	case modeHelp, modeDetail, modePlan:
		return "enter/esc/q return | ctrl-c quit"
	case modeConfirm:
		input := app.confirmInput
		if input == "" {
			input = "_"
		}
		return fmt.Sprintf("confirm %s: type %q then enter | current: %s | esc cancel", app.plan.Signal, app.confirmToken, input)
	default:
		return "j/k move | sp/x sel | / filter | d detail | p plan | s stop | r refresh | q"
	}
}

func fullDetailLines(services []model.ServiceRecord, cursor int) []string {
	svc, ok := focusedService(services, cursor)
	if !ok {
		return []string{"No focused service."}
	}
	var buf bytes.Buffer
	output.ServiceDetail(&buf, svc)
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func planModeLines(app fullscreenApp) []string {
	if app.plan == nil {
		return []string{"No stop plan."}
	}
	var lines []string
	if app.mode == modeConfirm {
		lines = append(lines, "CONFIRM STOP")
	} else {
		lines = append(lines, "STOP PLAN")
	}
	var buf bytes.Buffer
	output.StopPlan(&buf, *app.plan)
	lines = append(lines, strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")...)
	if app.mode == modeConfirm {
		lines = append(lines, "")
		lines = append(lines, fmt.Sprintf("Type %q then Enter to execute. Esc cancels.", app.confirmToken))
		if app.confirmInput != "" {
			lines = append(lines, "Current input: "+app.confirmInput)
		}
	}
	return lines
}

func helpLines() []string {
	return []string{
		"vibe-running-helper TUI commands",
		"",
		"Navigation",
		"  j/k or arrow keys    move focus",
		"  page up/down         move faster",
		"  g / G                first / last service",
		"  /                    live filter",
		"  b                    review hidden protected listeners",
		"  C                    clear filter",
		"  r                    refresh inventory snapshot",
		"  stale +N -N ~N       new / gone / changed listeners; press r to replace snapshot",
		"  --auto-refresh       replace stale snapshots only when selection/filter/overlays are safe",
		"",
		"Selection",
		"  space or x           toggle focused service",
		"  v                    select visible stop-eligible services",
		"  u                    unselect visible services",
		"  c                    clear selection",
		"",
		"Inspect and stop",
		"  d or enter           full detail view",
		"  p                    preview stop plan for selection or focus",
		"  s                    graceful stop selection or focus",
		"  f                    force stop selection or focus; requires typing force",
		"  P / S                preview or stop focused service's project",
		"  a / A                preview or stop all high-confidence development services",
		"",
		"q quits from the list. Esc/Enter returns from overlays.",
	}
}

func render(w io.Writer, cfg config.Config, snap model.InventorySnapshot, services []model.ServiceRecord, state viewState) {
	buckets := buildDisplayBuckets(snap.Services, state)
	fmt.Fprintln(w, "vibe-running-helper TUI")
	fmt.Fprintf(w, "root: %s | scanned: %s | services: %d/%d | excluded: %d | selected: %d",
		strings.Join(cfg.Roots, ", "),
		snap.ScannedAt.Format("15:04:05"),
		len(services),
		len(snap.Services),
		len(buckets.Excluded),
		len(state.selected),
	)
	if state.filter != "" {
		fmt.Fprintf(w, " | filter: %q", state.filter)
	}
	if hidden := hiddenSelectionCount(state.selected, services); hidden > 0 {
		fmt.Fprintf(w, " | hidden selected: %d", hidden)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "j/k move | x toggle | v select visible | u unselect visible | d detail | p plan | s stop | f force")
	fmt.Fprintln(w, "P plan project | S stop project | a plan all-dev | A stop all-dev | r refresh | /text filter | b review protected | C clear filter | c clear selected | ? help | q quit")
	if state.message != "" {
		fmt.Fprintf(w, "status: %s\n", state.message)
	}
	fmt.Fprintln(w)
	renderServices(w, services, state)
}

func renderServices(w io.Writer, services []model.ServiceRecord, state viewState) {
	if len(services) == 0 {
		fmt.Fprintln(w, "No services match the current filter.")
		return
	}
	fmt.Fprintf(w, "%s %-4s %-3s %-4s %-8s %-5s %-9s %-18s %-46s %s\n",
		"", "#", "sel", "判断", "state", "score", "port", "project", "service", "age")
	fmt.Fprintf(w, "%s\n", strings.Repeat("-", 116))
	for i, svc := range services {
		cursor := " "
		if i == state.cursor {
			cursor = ">"
		}
		selected := "[ ]"
		if state.selected[svc.ID] {
			selected = "[x]"
		}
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
		fmt.Fprintf(w, "%s %-4d %-3s %-4s %-8s %-5d %-9s %-18s %-46s %s\n",
			cursor,
			svc.Index,
			selected,
			shortRisk(serviceRisk(svc)),
			shortClass(svc.Classification),
			svc.Confidence,
			port,
			trunc(project, 18),
			trunc(svc.Identity, 46),
			empty(svc.Process.Elapsed),
		)
	}
}

func (state *viewState) clamp(total int) {
	if total <= 0 {
		state.cursor = 0
		state.top = 0
		return
	}
	if state.cursor < 0 {
		state.cursor = 0
	}
	if state.cursor >= total {
		state.cursor = total - 1
	}
}

func (state *viewState) move(delta, total int) {
	if total <= 0 {
		state.cursor = 0
		state.top = 0
		return
	}
	state.cursor = (state.cursor + delta + total) % total
}

func (state *viewState) ensureVisible(total, rows int) {
	if rows <= 0 {
		rows = 1
	}
	state.clamp(total)
	if state.cursor < state.top {
		state.top = state.cursor
	}
	if state.cursor >= state.top+rows {
		state.top = state.cursor - rows + 1
	}
	if state.top < 0 {
		state.top = 0
	}
	maxTop := total - rows
	if maxTop < 0 {
		maxTop = 0
	}
	if state.top > maxTop {
		state.top = maxTop
	}
}

func toggleSelection(selected map[string]bool, snap model.InventorySnapshot, services []model.ServiceRecord, cursor int, arg string) bool {
	svc, ok := serviceFromArgOrFocus(snap, services, cursor, arg)
	if !ok {
		return false
	}
	if selected[svc.ID] {
		delete(selected, svc.ID)
	} else {
		selected[svc.ID] = true
	}
	return true
}

func showDetail(reader *bufio.Reader, snap model.InventorySnapshot, services []model.ServiceRecord, cursor int, arg string) {
	svc, ok := serviceFromArgOrFocus(snap, services, cursor, arg)
	clear()
	if !ok {
		fmt.Println("service not found")
	} else {
		output.ServiceDetail(os.Stdout, svc)
	}
	pause(reader, "press enter")
}

func showPlan(reader *bufio.Reader, snap model.InventorySnapshot, arg string, force bool) {
	selector := selectorFromArg(arg)
	selector.Force = force
	showPlanSelector(reader, snap, selector)
}

func showPlanSelector(reader *bufio.Reader, snap model.InventorySnapshot, selector model.StopSelector) {
	plan := control.CreatePlan(snap, selector)
	clear()
	output.StopPlan(os.Stdout, plan)
	pause(reader, "press enter")
}

func stopService(reader *bufio.Reader, cfg config.Config, snap model.InventorySnapshot, arg string, force bool) {
	selector := selectorFromArg(arg)
	selector.Force = force
	stopSelector(reader, cfg, snap, selector)
}

func stopSelector(reader *bufio.Reader, cfg config.Config, snap model.InventorySnapshot, selector model.StopSelector) {
	plan := control.CreatePlan(snap, selector)
	clear()
	output.StopPlan(os.Stdout, plan)
	if len(plan.Targets) == 0 {
		pause(reader, "nothing to stop")
		return
	}
	token := "yes"
	if plan.RequiresForce || plan.Signal == "SIGKILL" {
		token = "force"
	}
	fmt.Printf("\nConfirm %s for %d target(s)? type %s: ", plan.Signal, len(plan.Targets), token)
	answer, _ := reader.ReadString('\n')
	if strings.TrimSpace(answer) != token {
		pause(reader, "cancelled")
		return
	}
	result, err := control.Execute(plan, cfg)
	if err != nil {
		pause(reader, err.Error())
		return
	}
	renderStopResult(os.Stdout, result)
	pause(reader, "press enter")
}

func renderStopResult(w io.Writer, result model.StopResult) {
	fmt.Fprintf(w, "\nStop result: %s\n", result.PlanID)
	for _, target := range result.Targets {
		if target.Message == "" {
			fmt.Fprintf(w, "  %-14s %s\n", target.Status, target.Identity)
		} else {
			fmt.Fprintf(w, "  %-14s %s (%s)\n", target.Status, target.Identity, target.Message)
		}
	}
}

func summarizeStopResult(result model.StopResult) string {
	counts := map[string]int{}
	for _, target := range result.Targets {
		counts[target.Status]++
	}
	var parts []string
	for _, status := range []string{"stopped", "still-running", "failed", "signaled"} {
		if counts[status] > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", status, counts[status]))
		}
	}
	if len(parts) == 0 {
		return "stop completed"
	}
	return "stop completed: " + strings.Join(parts, ", ")
}

func selectedIDs(selected map[string]bool) []string {
	var ids []string
	for id := range selected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func pruneSelection(selected map[string]bool, snap model.InventorySnapshot) map[string]bool {
	alive := map[string]bool{}
	for _, svc := range snap.Services {
		alive[svc.ID] = true
	}
	for id := range selected {
		if !alive[id] {
			delete(selected, id)
		}
	}
	return selected
}

func summarizeSelection(snap model.InventorySnapshot, visible []model.ServiceRecord, state viewState) selectionSummary {
	summary := selectionSummary{Scope: "focus"}
	var services []model.ServiceRecord
	if len(state.selected) > 0 {
		summary.Scope = "selection"
		for _, svc := range snap.Services {
			if state.selected[svc.ID] {
				services = append(services, svc)
			}
		}
		summary.Hidden = hiddenSelectionCount(state.selected, visible)
	} else if svc, ok := focusedService(visible, state.cursor); ok {
		services = append(services, svc)
	}

	projectSet := map[string]bool{}
	for _, svc := range services {
		summary.Total++
		if svc.StopEligible {
			summary.Eligible++
		}
		summary.Ports += len(svc.Ports)
		summary.Warnings += len(svc.Warnings)
		for _, ev := range svc.Evidence {
			if ev.Kind == model.EvidenceWarning {
				summary.Warnings++
			}
		}
		switch serviceRisk(svc) {
		case riskSafe:
			summary.Safe++
		case riskReview:
			summary.Review++
		case riskBlocked:
			summary.Blocked++
		default:
			summary.Unknown++
		}
		if svc.Project != nil && !projectSet[svc.Project.Name] {
			projectSet[svc.Project.Name] = true
			summary.Projects = append(summary.Projects, svc.Project.Name)
		}
		summary.ServiceNames = append(summary.ServiceNames, svc.Identity)
	}
	sort.Strings(summary.Projects)
	sort.Strings(summary.ServiceNames)
	return summary
}

func selectedOrFocusedSelector(state viewState, services []model.ServiceRecord) (model.StopSelector, bool) {
	if len(state.selected) > 0 {
		return model.StopSelector{ServiceIDs: selectedIDs(state.selected)}, true
	}
	svc, ok := focusedService(services, state.cursor)
	if !ok {
		return model.StopSelector{}, false
	}
	return model.StopSelector{ServiceID: svc.ID}, true
}

func selectorIsEmpty(selector model.StopSelector) bool {
	return selector.ServiceID == "" &&
		len(selector.ServiceIDs) == 0 &&
		selector.Index == 0 &&
		selector.Port == 0 &&
		selector.Project == "" &&
		!selector.AllDev &&
		!selector.Force
}

func projectSelectorFromArgOrFocus(arg string, services []model.ServiceRecord, cursor int) (model.StopSelector, bool) {
	arg = strings.TrimSpace(arg)
	if arg != "" {
		return model.StopSelector{Project: arg}, true
	}
	svc, ok := focusedService(services, cursor)
	if !ok || svc.Project == nil {
		return model.StopSelector{}, false
	}
	return model.StopSelector{Project: svc.Project.Root}, true
}

func serviceFromArgOrFocus(snap model.InventorySnapshot, services []model.ServiceRecord, cursor int, arg string) (model.ServiceRecord, bool) {
	arg = strings.TrimSpace(arg)
	if arg != "" {
		return inventory.FindService(snap, selectorFromArg(arg))
	}
	return focusedService(services, cursor)
}

func focusedService(services []model.ServiceRecord, cursor int) (model.ServiceRecord, bool) {
	if cursor < 0 || cursor >= len(services) {
		return model.ServiceRecord{}, false
	}
	return services[cursor], true
}

func selectVisibleEligible(selected map[string]bool, services []model.ServiceRecord) int {
	count := 0
	for _, svc := range services {
		if !svc.StopEligible {
			continue
		}
		if !selected[svc.ID] {
			count++
		}
		selected[svc.ID] = true
	}
	return count
}

func unselectVisible(selected map[string]bool, services []model.ServiceRecord) int {
	count := 0
	for _, svc := range services {
		if selected[svc.ID] {
			count++
			delete(selected, svc.ID)
		}
	}
	return count
}

func hiddenSelectionCount(selected map[string]bool, services []model.ServiceRecord) int {
	if len(selected) == 0 {
		return 0
	}
	visible := map[string]bool{}
	for _, svc := range services {
		visible[svc.ID] = true
	}
	hidden := 0
	for id := range selected {
		if !visible[id] {
			hidden++
		}
	}
	return hidden
}

func filterServices(services []model.ServiceRecord, filter string) []model.ServiceRecord {
	if filter == "" {
		return services
	}
	filter = strings.ToLower(filter)
	var out []model.ServiceRecord
	for _, svc := range services {
		if strings.Contains(serviceSearchText(svc), filter) {
			out = append(out, svc)
		}
	}
	return out
}

func serviceSearchText(svc model.ServiceRecord) string {
	parts := []string{
		svc.Identity,
		string(svc.Classification),
		svc.Runtime,
		svc.Framework,
		svc.Process.User,
		svc.Process.Command,
		svc.Process.CWD,
		fmt.Sprint(svc.PrimaryPort),
	}
	for _, port := range svc.Ports {
		parts = append(parts, port.Raw, port.Bind, fmt.Sprint(port.Port))
	}
	if svc.Project != nil {
		parts = append(parts, svc.Project.Name, svc.Project.Root, svc.Project.RelativeCWD)
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func shortClass(class model.Classification) string {
	switch class {
	case model.ClassificationDevelopment:
		return "dev"
	case model.ClassificationWarn:
		return "dev-warn"
	case model.ClassificationProtected:
		return "protect"
	case model.ClassificationSelf:
		return "self"
	default:
		return string(class)
	}
}

func serviceRisk(svc model.ServiceRecord) riskLevel {
	if !svc.StopEligible ||
		svc.Classification == model.ClassificationProtected ||
		svc.Classification == model.ClassificationSelf {
		return riskBlocked
	}
	if svc.Classification == model.ClassificationUnknown {
		return riskUnknown
	}
	if svc.Classification == model.ClassificationWarn ||
		len(svc.Warnings) > 0 ||
		svc.Confidence < 80 {
		return riskReview
	}
	if svc.Classification == model.ClassificationDevelopment {
		return riskSafe
	}
	return riskUnknown
}

func shortRisk(risk riskLevel) string {
	switch risk {
	case riskSafe:
		return "可停"
	case riskReview:
		return "确认"
	case riskBlocked:
		return "保护"
	default:
		return "未知"
	}
}

func riskDisplayLabel(risk riskLevel) string {
	switch risk {
	case riskSafe:
		return "可停止"
	case riskReview:
		return "需确认"
	case riskBlocked:
		return "受保护"
	default:
		return "未知"
	}
}

func riskDecisionText(risk riskLevel) string {
	switch risk {
	case riskSafe:
		return "可进入默认停止流程"
	case riskReview:
		return "先预览再决定"
	case riskBlocked:
		return "不进入默认停止流程"
	default:
		return "证据不足"
	}
}

func selectorFromArg(arg string) model.StopSelector {
	arg = strings.TrimSpace(arg)
	if strings.HasPrefix(arg, ":") {
		port, _ := strconv.Atoi(strings.TrimPrefix(arg, ":"))
		return model.StopSelector{Port: port}
	}
	if n, err := strconv.Atoi(arg); err == nil {
		return model.StopSelector{Index: n}
	}
	return model.StopSelector{ServiceID: arg}
}

func clear() {
	fmt.Print("\033[H\033[2J")
}

func pause(reader *bufio.Reader, message string) {
	fmt.Println()
	fmt.Println(message)
	_, _ = reader.ReadString('\n')
}

func showHelp(reader *bufio.Reader) {
	clear()
	for _, line := range helpLines() {
		fmt.Println(line)
	}
	fmt.Println()
	fmt.Println("Press enter to return.")
	_, _ = reader.ReadString('\n')
}

func listViewportHeight(size terminalDimensions) int {
	if size.width >= 110 {
		rows := dashboardMainRows(size) - 2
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

func uniquePortCount(services []model.ServiceRecord) int {
	seen := map[int]bool{}
	for _, svc := range services {
		for _, port := range svc.Ports {
			if port.Port != 0 {
				seen[port.Port] = true
			}
		}
	}
	return len(seen)
}

func serviceProjectText(svc model.ServiceRecord) string {
	if svc.Project == nil {
		return "-"
	}
	parts := []string{svc.Project.Root}
	if svc.Project.RelativeCWD != "" {
		parts = append(parts, "cwd "+svc.Project.RelativeCWD)
	}
	return strings.Join(parts, " | ")
}

func serviceProcessText(svc model.ServiceRecord) string {
	parts := []string{}
	if svc.Process.PID != 0 {
		parts = append(parts, fmt.Sprintf("pid %d", svc.Process.PID))
	}
	if svc.Process.PGID != 0 {
		parts = append(parts, fmt.Sprintf("pgid %d", svc.Process.PGID))
	}
	if svc.Runtime != "" {
		parts = append(parts, svc.Runtime)
	}
	if svc.LaunchIntent != nil && svc.LaunchIntent.Command != "" {
		parts = append(parts, svc.LaunchIntent.Command)
	} else if svc.Process.Command != "" {
		parts = append(parts, svc.Process.Command)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " -> ")
}

func evidenceLabel(kind model.EvidenceKind) string {
	switch kind {
	case model.EvidenceFact:
		return "fact"
	case model.EvidenceCorrelatedFact:
		return "correlate"
	case model.EvidenceInference:
		return "inference"
	case model.EvidenceHint:
		return "hint"
	case model.EvidenceWarning:
		return "warning"
	default:
		return string(kind)
	}
}

func listWindow(total, top, visibleRows int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visibleRows < 1 {
		visibleRows = 1
	}
	if top < 0 {
		top = 0
	}
	maxTop := total - visibleRows
	if maxTop < 0 {
		maxTop = 0
	}
	if top > maxTop {
		top = maxTop
	}
	end := top + visibleRows
	if end > total {
		end = total
	}
	return top, end
}

func listTitle(total, top, end int) string {
	if total <= 0 {
		return "SERVICES 0/0"
	}
	return fmt.Sprintf("SERVICES %d-%d/%d", top+1, end, total)
}

func scrollMarker(row, visibleRows, total, top int) string {
	if total <= visibleRows || visibleRows <= 0 {
		return " "
	}
	thumbSize := visibleRows * visibleRows / total
	if thumbSize < 1 {
		thumbSize = 1
	}
	if thumbSize > visibleRows {
		thumbSize = visibleRows
	}
	maxTop := total - visibleRows
	if maxTop < 1 {
		maxTop = 1
	}
	available := visibleRows - thumbSize
	start := top * available / maxTop
	if row >= start && row < start+thumbSize {
		return "#"
	}
	return "|"
}

func portsText(ports []model.Port) string {
	if len(ports) == 0 {
		return "-"
	}
	var parts []string
	for _, p := range ports {
		if p.Raw != "" {
			parts = append(parts, p.Raw)
		} else {
			parts = append(parts, fmt.Sprintf("%s:%d", p.Bind, p.Port))
		}
	}
	return strings.Join(parts, ", ")
}

func empty(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func trunc(value string, maxLen int) string {
	if len(value) <= maxLen {
		return value
	}
	if maxLen <= 1 {
		return value[:maxLen]
	}
	return value[:maxLen-3] + "..."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
