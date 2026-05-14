# tui-refresh-awareness Specification

## Purpose
TBD - created by archiving change add-tui-stale-diff-refresh. Update Purpose after archive.
## Requirements
### Requirement: Snapshot Age Visibility
The TUI SHALL show the age of the currently displayed services snapshot in a global dashboard region.

#### Scenario: Freshly opened TUI shows recent snapshot age
- **WHEN** the full-screen TUI starts with a newly captured inventory snapshot
- **THEN** the dashboard shows the snapshot scan time and an age indicator for that displayed snapshot

#### Scenario: Snapshot age updates without replacing services
- **WHEN** time passes while the user remains in the TUI
- **THEN** the age indicator updates without changing the displayed services, cursor, selection, filter, detail, plan, or confirmation state

### Requirement: Lightweight Stale Detection
The TUI SHALL detect likely stale services by comparing the displayed snapshot with lightweight listening TCP evidence.

#### Scenario: New listener appears after snapshot
- **WHEN** a listening TCP port appears after the displayed snapshot was captured
- **THEN** the TUI marks the snapshot as stale and reports the listener in the new count

#### Scenario: Listener disappears after snapshot
- **WHEN** a listening TCP port from the displayed snapshot is no longer present in the lightweight probe
- **THEN** the TUI marks the snapshot as stale and reports the listener in the gone count

#### Scenario: Listener owner changes after snapshot
- **WHEN** a displayed listening TCP port is still present but its owning PID or command fingerprint changes
- **THEN** the TUI marks the snapshot as stale and reports the listener in the changed count

#### Scenario: Probe result does not replace snapshot
- **WHEN** lightweight stale detection finds changes
- **THEN** the TUI keeps rendering the current snapshot until a full refresh is explicitly requested or a guarded auto-refresh is allowed

### Requirement: Stale Diff Summary
The TUI SHALL summarize stale differences using compact new, gone, changed, and affected counts.

#### Scenario: Stale summary appears in global status
- **WHEN** stale detection reports any new, gone, or changed listener
- **THEN** the dashboard shows a compact stale summary in a global header or status region

#### Scenario: Focused service is affected
- **WHEN** the currently focused service has a port that is gone or changed in stale detection
- **THEN** the stale summary includes an affected signal for the focused service

#### Scenario: Selected service is affected
- **WHEN** any selected service has a port that is gone or changed in stale detection
- **THEN** the stale summary includes an affected signal for the current selection

### Requirement: Manual Refresh Feedback
The TUI SHALL keep `r` as the explicit full-refresh action and SHALL show feedback after the displayed snapshot is replaced.

#### Scenario: User refreshes stale snapshot
- **WHEN** the user presses `r` after stale differences were detected
- **THEN** the TUI runs a full inventory refresh, replaces the displayed snapshot, prunes invalid selections, and shows a refresh-result summary

#### Scenario: User refreshes unchanged snapshot
- **WHEN** the user presses `r` and the refreshed inventory matches the displayed snapshot at the stale-diff level
- **THEN** the TUI shows that the snapshot was refreshed without reporting stale changes

#### Scenario: Refresh fails
- **WHEN** a full inventory refresh fails
- **THEN** the TUI keeps the current displayed snapshot and shows the refresh error in a global status region

### Requirement: Guarded Auto Refresh
The TUI SHALL only replace the displayed snapshot automatically when auto-refresh is enabled and the current interaction state is safe for replacement.

#### Scenario: Auto refresh is allowed during idle list view
- **WHEN** auto-refresh is enabled, stale differences are detected, the TUI is in list mode, and there is no selection, filter, plan, detail, confirmation, affected focus, or in-flight refresh
- **THEN** the TUI may run a full refresh and replace the displayed snapshot

#### Scenario: Auto refresh pauses during selection
- **WHEN** auto-refresh is enabled and stale differences are detected while one or more services are selected
- **THEN** the TUI does not replace the displayed snapshot automatically and shows that auto-refresh is paused by selection

#### Scenario: Auto refresh pauses during filter entry
- **WHEN** auto-refresh is enabled and stale differences are detected while the user is entering or applying a filter
- **THEN** the TUI does not replace the displayed snapshot automatically and shows that auto-refresh is paused by filtering

#### Scenario: Auto refresh pauses during detail plan or confirmation
- **WHEN** auto-refresh is enabled and stale differences are detected while the TUI is showing detail, plan preview, or confirmation mode
- **THEN** the TUI does not replace the displayed snapshot automatically and keeps the stale hint visible

### Requirement: Refresh Awareness Placement
The TUI SHALL present snapshot freshness as global dashboard context rather than service-specific evidence.

#### Scenario: Freshness appears outside Inspect
- **WHEN** the TUI renders snapshot age, stale state, diff counts, or auto-refresh pause state
- **THEN** those indicators appear in header, status, or action regions rather than inside the focused service Inspect evidence

#### Scenario: Help documents refresh behavior
- **WHEN** the user opens TUI help or reads README usage guidance
- **THEN** refresh keys, snapshot age, stale hints, and any auto-refresh mode exposed to users are documented

