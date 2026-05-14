# tui-rendering-system Specification

## Purpose
TBD - created by archiving change upgrade-tui-renderer. Update Purpose after archive.
## Requirements
### Requirement: Component-Based Full-Screen Renderer
The system SHALL render the full-screen TUI through a component-based renderer with explicit regions for dashboard structure instead of manually composing the wide dashboard from ad hoc string formatting.

#### Scenario: Wide dashboard uses explicit regions
- **WHEN** the TUI runs in full-screen mode on a terminal wide enough for the dashboard layout
- **THEN** the rendered screen MUST contain distinct regions for command/status header, runtime metrics, policy/focus context, service list, inspect/evidence, events, keys, and bottom status.

#### Scenario: Renderer remains separate from domain logic
- **WHEN** dashboard components render runtime service data
- **THEN** they MUST consume presentation-ready view-model values rather than mutating inventory, project index, or stop-control domain models.

### Requirement: Styled Visual States
The system SHALL provide a shared TUI theme for borders, labels, muted text, selected rows, key hints, status messages, and risk states.

#### Scenario: Risk states are visually distinguishable
- **WHEN** services are shown in the full-screen dashboard
- **THEN** `safe`, `review`, `blocked`, and `unknown` risk states MUST be visually distinguishable without changing the shared classification or stop-planning contracts.

#### Scenario: Focus and selection are visually stable
- **WHEN** the user moves focus or toggles service selection
- **THEN** the focused row and selected rows MUST be visually identifiable without causing table columns or surrounding dashboard regions to shift.

### Requirement: Reference-Oriented Dashboard Layout
The system SHALL organize the primary full-screen TUI around a local development service console layout that is close to the provided reference design.

#### Scenario: Main screen communicates operational context
- **WHEN** the user opens the TUI in full-screen mode
- **THEN** the first viewport MUST show root/snapshot context, service counts, selected count, stoppable count, review/protected counts, and port count before destructive actions are available.

#### Scenario: Focused service has adjacent inspect context
- **WHEN** a service row is focused in the wide dashboard
- **THEN** the inspect region MUST show the focused service identity, risk, classification, project/process context, evidence, warnings, and recovery hints when available.

#### Scenario: Key guidance remains visible
- **WHEN** the user is on the primary dashboard
- **THEN** key guidance for navigation, filtering, selection, plan preview, stop actions, refresh, help, and quit MUST remain visible or directly reachable.

### Requirement: Responsive Terminal Behavior
The system SHALL adapt the TUI layout to terminal dimensions while preserving usability and avoiding overlapping text.

#### Scenario: Wide terminal uses dashboard layout
- **WHEN** terminal width meets the configured wide-layout threshold
- **THEN** the TUI MUST use a multi-region dashboard with service and inspect panes visible together.

#### Scenario: Narrow terminal uses compact layout
- **WHEN** terminal width is below the configured wide-layout threshold
- **THEN** the TUI MUST use a compact service-list layout that preserves focus, selection, risk, port, project, service identity, visible range, and scroll reference.

#### Scenario: Short terminal remains usable
- **WHEN** terminal height is limited
- **THEN** the TUI MUST reserve stable space for status and essential controls while reducing scrollable content rather than overlapping dashboard regions.

### Requirement: Cell-Aware Text Rendering
The system SHALL use terminal cell-aware measurement, truncation, and styling for full-screen dashboard output.

#### Scenario: Styled output preserves layout width
- **WHEN** text includes terminal styles, ANSI sequences, or colored risk labels
- **THEN** layout calculations MUST keep panel widths and table columns stable.

#### Scenario: Wide characters do not corrupt layout
- **WHEN** labels, service identities, project names, or status messages include CJK or other wide characters
- **THEN** the renderer MUST avoid broken column alignment or overlapping regions.

### Requirement: Existing TUI Workflows Preserved
The renderer upgrade SHALL preserve existing TUI workflows while changing the full-screen presentation implementation.

#### Scenario: Keyboard workflows still operate
- **WHEN** the user navigates the full-screen TUI
- **THEN** refresh, filter, focus movement, first/last movement, selection, clear selection, detail/inspect, stop-plan preview, graceful stop, force stop, project stop, all-dev plan, all-dev stop, help, and quit workflows MUST remain available.

#### Scenario: Destructive actions still use stop plans
- **WHEN** the user initiates graceful or force stop from the TUI
- **THEN** the action MUST continue to create and confirm a shared stop plan before execution.

#### Scenario: Line-mode fallback remains available
- **WHEN** stdin or stdout is not a suitable TTY for full-screen operation
- **THEN** the system MUST continue to use the line-mode fallback for scripted verification and non-interactive contexts.

### Requirement: Renderer Verification
The system SHALL verify the renderer through semantic, behavioral, and representative visual tests.

#### Scenario: View-model semantics are tested
- **WHEN** inventory snapshots and TUI state are adapted for rendering
- **THEN** tests MUST cover metrics, risk buckets, focus context, selection counts, filter labels, hidden selection counts, and inspect values.

#### Scenario: Keyboard behavior is tested independently
- **WHEN** key events are handled by the TUI state model
- **THEN** tests MUST verify the resulting mode, focus, selection, filter, stop-plan, and confirmation state without requiring a real terminal.

#### Scenario: Representative layouts are tested
- **WHEN** the renderer is tested at fixed terminal sizes
- **THEN** tests MUST cover narrow, wide, short, long-service-name, long-project-path, and mixed-width-text cases.

