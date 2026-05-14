## Why

The current TUI is still rendered as manually composed strings, which is enough for a functional process list but not enough for a stable dashboard close to the reference design. The next step needs a renderer that can express panels, borders, status colors, active rows, key badges, responsive regions, and cell-aware truncation without turning every visual improvement into fragile formatting code.

## What Changes

- Replace the wide full-screen TUI rendering approach with a component-based, style-aware renderer.
- Introduce a dashboard view model that separates runtime inventory/control data from visual layout concerns.
- Add a reusable theme layer for risk states, borders, labels, selected rows, muted text, and status emphasis.
- Rebuild the main TUI screen around explicit regions: top command/status bar, metric tiles, strategy/focus strip, service table, inspect/evidence panel, events panel, keys panel, and bottom status bar.
- Preserve existing TUI workflows for refresh, filter, focus movement, selection, detail inspection, stop-plan preview, graceful stop, force stop, and all-dev/project actions.
- Preserve the line-mode fallback for scripted verification and non-TTY execution.
- Add visual and behavioral verification for representative terminal sizes, including narrow fallback and wide dashboard layouts.
- No breaking changes are expected for CLI commands, shared inventory models, stop planning, or Web behavior.

## Capabilities

### New Capabilities

- `tui-rendering-system`: Defines the component-based, style-aware TUI rendering contract for dashboard layout, responsive terminal behavior, visual state representation, and verification expectations.

### Modified Capabilities

None.

## Impact

- Affected code: `internal/tui`, TUI tests, README usage guidance, and local verification scripts where visual smoke checks are useful.
- Expected dependencies: a Go TUI rendering stack or terminal UI libraries for component lifecycle, styling, layout, keyboard handling, and cell-aware text rendering.
- Runtime behavior: TUI presentation and interaction state management will change, while the shared inventory, project index, and stop-control contracts should remain stable.
- Verification impact: tests should cover view-model adaptation, keyboard workflows, terminal-size responsive behavior, line-mode fallback, and rendered wide-dashboard output.
