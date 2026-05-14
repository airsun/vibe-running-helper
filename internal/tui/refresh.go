package tui

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
	"vibe-running-helper/internal/scanner"
)

const (
	refreshAgeInterval     = time.Second
	refreshProbeInterval   = 5 * time.Second
	refreshOldAfter        = 30 * time.Second
	refreshFocusSettleTime = 2 * time.Second
)

type refreshMode string

const (
	refreshModeHint refreshMode = "hint"
	refreshModeAuto refreshMode = "auto"
)

type refreshStatus string

const (
	refreshStatusFresh      refreshStatus = "fresh"
	refreshStatusOld        refreshStatus = "old"
	refreshStatusProbing    refreshStatus = "probing"
	refreshStatusStale      refreshStatus = "stale"
	refreshStatusRefreshing refreshStatus = "refreshing"
	refreshStatusError      refreshStatus = "error"
)

type refreshDiff struct {
	New      int
	Gone     int
	Changed  int
	Affected int
}

type refreshState struct {
	Mode               refreshMode
	Status             refreshStatus
	LastScanAt         time.Time
	LastProbeAt        time.Time
	Now                time.Time
	BaselineSnapshotID string
	Diff               refreshDiff
	AutoPausedReason   string
	Message            string
	ProbeInFlight      bool
	RefreshInFlight    bool
	LastFocusMoveAt    time.Time
}

type portKey struct {
	Protocol string
	Bind     string
	Port     int
}

type ownerKey struct {
	PID                int
	CommandFingerprint string
}

type probeRecord struct {
	Key     portKey
	Owner   ownerKey
	RawPort model.Port
}

type ageTickMsg time.Time
type probeTickMsg time.Time

type probeResultMsg struct {
	BaselineSnapshotID string
	BaselineScannedAt  time.Time
	ProbedAt           time.Time
	Records            []probeRecord
	Err                error
}

type refreshResultMsg struct {
	BaselineSnapshotID string
	BaselineScannedAt  time.Time
	RefreshedAt        time.Time
	Snapshot           model.InventorySnapshot
	Err                error
}

func refreshModeForConfig(cfg config.Config) refreshMode {
	if cfg.TUIAutoRefresh {
		return refreshModeAuto
	}
	return refreshModeHint
}

func newRefreshState(snap model.InventorySnapshot, mode refreshMode, now time.Time) refreshState {
	if mode == "" {
		mode = refreshModeHint
	}
	if now.IsZero() {
		now = snap.ScannedAt
	}
	return refreshState{
		Mode:               mode,
		Status:             refreshStatusFresh,
		LastScanAt:         snap.ScannedAt,
		Now:                now,
		BaselineSnapshotID: snap.ID,
	}
}

func displayRefreshState(app fullscreenApp) refreshState {
	rs := app.refresh
	if rs.Mode == "" {
		rs.Mode = refreshModeForConfig(app.cfg)
	}
	if rs.Status == "" {
		rs.Status = refreshStatusFresh
	}
	if rs.LastScanAt.IsZero() {
		rs.LastScanAt = app.snap.ScannedAt
	}
	if rs.Now.IsZero() {
		rs.Now = rs.LastScanAt
	}
	if rs.BaselineSnapshotID == "" {
		rs.BaselineSnapshotID = app.snap.ID
	}
	return rs
}

func formatSnapshotAge(now, scannedAt time.Time) string {
	if scannedAt.IsZero() {
		return "age unknown"
	}
	if now.IsZero() {
		now = scannedAt
	}
	age := now.Sub(scannedAt)
	if age < 0 {
		age = 0
	}
	switch {
	case age < time.Minute:
		return fmt.Sprintf("%ds old", int(age.Seconds()))
	case age < time.Hour:
		return fmt.Sprintf("%dm old", int(age.Minutes()))
	default:
		return fmt.Sprintf("%dh old", int(age.Hours()))
	}
}

func (diff refreshDiff) hasChanges() bool {
	return diff.New > 0 || diff.Gone > 0 || diff.Changed > 0
}

func formatStaleDiff(diff refreshDiff) string {
	label := fmt.Sprintf("stale +%d -%d ~%d", diff.New, diff.Gone, diff.Changed)
	if diff.Affected > 0 {
		label += fmt.Sprintf(" !%d", diff.Affected)
	}
	return label
}

func formatRefreshResult(diff refreshDiff) string {
	if !diff.hasChanges() {
		return "refreshed: no stale changes"
	}
	return fmt.Sprintf("refreshed: +%d -%d ~%d", diff.New, diff.Gone, diff.Changed)
}

func refreshStatusLabel(rs refreshState) string {
	if rs.Status == refreshStatusFresh && !rs.LastScanAt.IsZero() && !rs.Now.IsZero() && rs.Now.Sub(rs.LastScanAt) >= refreshOldAfter {
		return string(refreshStatusOld)
	}
	if rs.Status == "" {
		return string(refreshStatusFresh)
	}
	if rs.Status == refreshStatusStale {
		return formatStaleDiff(rs.Diff)
	}
	return string(rs.Status)
}

func refreshHeaderLabel(rs refreshState) string {
	parts := []string{formatSnapshotAge(rs.Now, rs.LastScanAt), refreshStatusLabel(rs)}
	if rs.Mode == refreshModeAuto {
		parts = append(parts, "auto")
	}
	return strings.Join(parts, " · ")
}

func refreshStatusText(rs refreshState) string {
	switch rs.Status {
	case refreshStatusStale:
		text := formatStaleDiff(rs.Diff) + " · r refresh"
		if rs.AutoPausedReason != "" {
			text += " · auto paused by " + rs.AutoPausedReason
		}
		return text
	case refreshStatusRefreshing:
		return "refreshing services..."
	case refreshStatusError:
		if rs.Message != "" {
			return rs.Message
		}
		return "refresh error"
	default:
		if rs.Message != "" {
			return rs.Message
		}
		return refreshHeaderLabel(rs)
	}
}

func autoPauseReasonLabel(reason string) string {
	switch reason {
	case "selection":
		return "selection"
	case "filtering":
		return "filtering"
	case "detail", "plan", "confirm", "help":
		return reason
	case "affected focus":
		return "affected focus"
	case "in-flight":
		return "in-flight work"
	case "recent focus move":
		return "recent focus move"
	default:
		return reason
	}
}

func probeRecordsFromListeners(listeners []scanner.Listener) []probeRecord {
	var records []probeRecord
	for _, listener := range listeners {
		owner := ownerKey{PID: listener.PID, CommandFingerprint: commandFingerprint(listener.Command)}
		for _, port := range listener.Ports {
			key, ok := portKeyFromPort(port)
			if !ok {
				continue
			}
			records = append(records, probeRecord{Key: key, Owner: owner, RawPort: port})
		}
	}
	return records
}

func probeListeningTCP() ([]probeRecord, error) {
	listeners, err := scanner.ListenTCP()
	if err != nil {
		return nil, err
	}
	return probeRecordsFromListeners(listeners), nil
}

func probeRecordsFromServices(services []model.ServiceRecord) []probeRecord {
	var records []probeRecord
	for _, svc := range services {
		owner := ownerKeyFromService(svc)
		for _, port := range svc.Ports {
			key, ok := portKeyFromPort(port)
			if !ok {
				continue
			}
			records = append(records, probeRecord{Key: key, Owner: owner, RawPort: port})
		}
	}
	return records
}

func portKeyFromPort(port model.Port) (portKey, bool) {
	if port.Port == 0 {
		return portKey{}, false
	}
	protocol := port.Protocol
	if protocol == "" {
		protocol = "tcp"
	}
	return portKey{Protocol: strings.ToLower(protocol), Bind: port.Bind, Port: port.Port}, true
}

func ownerKeyFromService(svc model.ServiceRecord) ownerKey {
	fp := svc.CommandFingerprint
	if fp == "" {
		fp = commandFingerprint(svc.Process.Command)
	}
	return ownerKey{PID: svc.Process.PID, CommandFingerprint: fp}
}

func commandFingerprint(command string) string {
	sum := sha1.Sum([]byte(command))
	return hex.EncodeToString(sum[:])
}

func diffServicesWithProbe(snap model.InventorySnapshot, records []probeRecord, visible []model.ServiceRecord, state viewState) refreshDiff {
	return diffServicesWithProbeDetails(snap, records, visible, state)
}

func diffSnapshots(before, after model.InventorySnapshot, visible []model.ServiceRecord, state viewState) refreshDiff {
	return diffSnapshotsWithDetails(before, after, visible, state)
}

func diffProbeRecords(before, after []probeRecord) refreshDiff {
	oldOwners := map[portKey]ownerKey{}
	newOwners := map[portKey]ownerKey{}
	for _, record := range before {
		oldOwners[record.Key] = record.Owner
	}
	for _, record := range after {
		newOwners[record.Key] = record.Owner
	}
	var diff refreshDiff
	for key, owner := range newOwners {
		oldOwner, ok := oldOwners[key]
		if !ok {
			diff.New++
			continue
		}
		if oldOwner != owner {
			diff.Changed++
		}
	}
	for key := range oldOwners {
		if _, ok := newOwners[key]; !ok {
			diff.Gone++
		}
	}
	return diff
}

func affectedServicesForPortChanges(snap model.InventorySnapshot, visible []model.ServiceRecord, state viewState, affected map[portKey]bool, changed map[portKey]bool) int {
	if len(affected) == 0 && len(changed) == 0 {
		return 0
	}
	targets := map[string]model.ServiceRecord{}
	if len(state.selected) > 0 {
		for _, svc := range snap.Services {
			if state.selected[svc.ID] {
				targets[svc.ID] = svc
			}
		}
	} else if svc, ok := focusedService(visible, state.cursor); ok {
		targets[svc.ID] = svc
	}
	count := 0
	for _, svc := range targets {
		if serviceTouchesPortChanges(svc, affected, changed) {
			count++
		}
	}
	return count
}

func serviceTouchesPortChanges(svc model.ServiceRecord, gone map[portKey]bool, changed map[portKey]bool) bool {
	for _, port := range svc.Ports {
		key, ok := portKeyFromPort(port)
		if !ok {
			continue
		}
		if gone[key] || changed[key] {
			return true
		}
	}
	return false
}

func diffServicesWithProbeDetails(snap model.InventorySnapshot, records []probeRecord, visible []model.ServiceRecord, state viewState) refreshDiff {
	before := probeRecordsFromServices(snap.Services)
	oldOwners := map[portKey]ownerKey{}
	newOwners := map[portKey]ownerKey{}
	for _, record := range before {
		oldOwners[record.Key] = record.Owner
	}
	for _, record := range records {
		newOwners[record.Key] = record.Owner
	}
	var diff refreshDiff
	gone := map[portKey]bool{}
	changed := map[portKey]bool{}
	for key, owner := range newOwners {
		oldOwner, ok := oldOwners[key]
		if !ok {
			diff.New++
			continue
		}
		if oldOwner != owner {
			diff.Changed++
			changed[key] = true
		}
	}
	for key := range oldOwners {
		if _, ok := newOwners[key]; !ok {
			diff.Gone++
			gone[key] = true
		}
	}
	diff.Affected = affectedServicesForPortChanges(snap, visible, state, gone, changed)
	return diff
}

func diffSnapshotsWithDetails(before, after model.InventorySnapshot, visible []model.ServiceRecord, state viewState) refreshDiff {
	records := probeRecordsFromServices(after.Services)
	return diffServicesWithProbeDetails(before, records, visible, state)
}

func ageTickCmd() tea.Cmd {
	return tea.Tick(refreshAgeInterval, func(t time.Time) tea.Msg {
		return ageTickMsg(t)
	})
}

func probeTickCmd() tea.Cmd {
	return tea.Tick(refreshProbeInterval, func(t time.Time) tea.Msg {
		return probeTickMsg(t)
	})
}

func probeCmd(baselineID string, baselineScannedAt time.Time) tea.Cmd {
	return func() tea.Msg {
		records, err := probeListeningTCP()
		return probeResultMsg{
			BaselineSnapshotID: baselineID,
			BaselineScannedAt:  baselineScannedAt,
			ProbedAt:           time.Now(),
			Records:            records,
			Err:                err,
		}
	}
}

func refreshSnapshotCmd(cfg config.Config, baselineID string, baselineScannedAt time.Time) tea.Cmd {
	return func() tea.Msg {
		snap, err := inventory.Snapshot(cfg)
		return refreshResultMsg{
			BaselineSnapshotID: baselineID,
			BaselineScannedAt:  baselineScannedAt,
			RefreshedAt:        time.Now(),
			Snapshot:           snap,
			Err:                err,
		}
	}
}

func (app *fullscreenApp) ensureRefreshState(now time.Time) {
	if app.refresh.Mode == "" {
		app.refresh.Mode = refreshModeForConfig(app.cfg)
	}
	if app.refresh.Status == "" {
		app.refresh.Status = refreshStatusFresh
	}
	if app.refresh.LastScanAt.IsZero() {
		app.refresh.LastScanAt = app.snap.ScannedAt
	}
	if app.refresh.Now.IsZero() {
		if now.IsZero() {
			app.refresh.Now = app.refresh.LastScanAt
		} else {
			app.refresh.Now = now
		}
	}
	if app.refresh.BaselineSnapshotID == "" {
		app.refresh.BaselineSnapshotID = app.snap.ID
	}
}

func (app *fullscreenApp) baselineMatches(id string, scannedAt time.Time) bool {
	if id != "" && app.refresh.BaselineSnapshotID != "" {
		return id == app.refresh.BaselineSnapshotID
	}
	if !scannedAt.IsZero() && !app.snap.ScannedAt.IsZero() {
		return scannedAt.Equal(app.snap.ScannedAt)
	}
	return true
}

func (app *fullscreenApp) resetRefreshBaseline(now time.Time, message string) {
	mode := app.refresh.Mode
	lastFocusMove := app.refresh.LastFocusMoveAt
	app.refresh = newRefreshState(app.snap, mode, now)
	app.refresh.Message = message
	app.refresh.LastFocusMoveAt = lastFocusMove
}

func (app *fullscreenApp) canAutoRefresh(visible []model.ServiceRecord) (bool, string) {
	app.ensureRefreshState(time.Now())
	switch {
	case app.refresh.RefreshInFlight || app.refresh.ProbeInFlight:
		return false, autoPauseReasonLabel("in-flight")
	case app.mode != modeList:
		return false, autoPauseReasonLabel(strings.TrimPrefix(string(app.mode), "mode"))
	case len(app.state.selected) > 0:
		return false, autoPauseReasonLabel("selection")
	case app.state.filter != "" || app.filterDraft != "":
		return false, autoPauseReasonLabel("filtering")
	case app.plan != nil:
		return false, autoPauseReasonLabel("plan")
	case app.refresh.Diff.Affected > 0:
		return false, autoPauseReasonLabel("affected focus")
	case !app.refresh.LastFocusMoveAt.IsZero() && !app.refresh.Now.IsZero() && app.refresh.Now.Sub(app.refresh.LastFocusMoveAt) < refreshFocusSettleTime:
		return false, autoPauseReasonLabel("recent focus move")
	}
	_ = visible
	return true, ""
}
