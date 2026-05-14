## 1. Dependency and Architecture Setup

- [x] 1.1 Add Bubble Tea v2, Lip Gloss v2, and selected Bubbles dependencies to the Go module.
- [x] 1.2 Split the current TUI package boundaries so line-mode fallback remains separate from full-screen rendering.
- [x] 1.3 Introduce the Bubble Tea full-screen app entrypoint behind the existing TUI TTY decision path.
- [x] 1.4 Keep the existing manual full-screen renderer available temporarily until parity checks pass.

## 2. Dashboard View Model

- [x] 2.1 Define dashboard view-model types for root/snapshot state, metrics, service rows, inspect content, events, key hints, status, and mode.
- [x] 2.2 Implement snapshot and TUI-state adaptation into the dashboard view model without mutating domain models.
- [x] 2.3 Preserve risk bucket derivation for `safe`, `review`, `blocked`, and `unknown` as presentation-only values.
- [x] 2.4 Add view-model tests for metrics, focused service context, selection counts, hidden selection counts, filter labels, inspect values, and mixed project/service data.

## 3. Theme and Component Rendering

- [x] 3.1 Define a shared TUI theme for borders, labels, muted text, selected rows, risk states, key badges, warnings, and status messages.
- [x] 3.2 Build reusable panel and region helpers for bordered dashboard areas with stable width and height behavior.
- [x] 3.3 Build the top command/status bar, runtime metric tiles, policy/focus strip, and bottom status bar components.
- [x] 3.4 Build the service table component with focus row, selected rows, risk labels, visible range, and scroll reference.
- [x] 3.5 Build the inspect/evidence panel component with focused service identity, risk, classification, project/process context, evidence, warnings, and recovery hints.
- [x] 3.6 Build events and keys panel components that remain readable without causing surrounding layout shifts.

## 4. Bubble Tea Interaction Migration

- [x] 4.1 Port navigation keys for move, page move, first, and last service into the Bubble Tea update loop.
- [x] 4.2 Port filter mode using a text input component or equivalent state while preserving current live-filter behavior.
- [x] 4.3 Port service selection, visible selection, unselect visible, and clear selection workflows.
- [x] 4.4 Port detail/inspect, stop-plan preview, graceful stop, force stop, project plan/stop, all-dev plan/stop, help, quit, and refresh workflows.
- [x] 4.5 Preserve stop-plan confirmation tokens and shared stop-control execution behavior.
- [x] 4.6 Add update-level keyboard tests that do not require a real terminal.

## 5. Responsive and Compatibility Behavior

- [x] 5.1 Implement a wide-layout breakpoint that shows service and inspect panes together.
- [x] 5.2 Implement a compact narrow layout that preserves focus, selection, risk, port, project, service identity, visible range, and scroll reference.
- [x] 5.3 Handle short terminal heights by reducing scrollable content while preserving status and essential controls.
- [x] 5.4 Ensure styled, colored, ANSI-containing, and wide-character text does not corrupt panel widths or table columns.
- [x] 5.5 Add no-color or low-color behavior for unsuitable terminal environments if required by the renderer stack.

## 6. Verification, Documentation, and Cutover

- [x] 6.1 Add component or snapshot tests for narrow, wide, short, long-service-name, long-project-path, and mixed-width-text layouts.
- [x] 6.2 Update line-mode smoke coverage to confirm non-TTY fallback remains independent from full-screen rendering.
- [x] 6.3 Add a local full-screen smoke check or documented manual verification path for the wide dashboard.
- [x] 6.4 Replace the old manual full-screen renderer once Bubble Tea parity checks pass.
- [x] 6.5 Remove obsolete manual wide-dashboard helpers that are no longer used.
- [x] 6.6 Update README usage guidance to describe the component-rendered dashboard, responsive behavior, and verification tiers.
- [x] 6.7 Run `go test ./...`, `bash scripts/verify-local.sh`, and `openspec validate upgrade-tui-renderer`.
