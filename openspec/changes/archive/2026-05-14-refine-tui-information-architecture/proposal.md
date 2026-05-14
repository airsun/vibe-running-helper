## Why

The component-rendered TUI is now functional, but its information hierarchy still treats process facts, safety policy, keyboard help, and actionable development services as peers. This makes the primary service list feel cramped, lets unrelated protected listeners compete for attention, and makes the next operation less obvious than the evidence needed to make a decision.

This change refines the TUI into a service-first local development console: actionable development services become the dominant workspace, inspect context supports the current focus or selection, non-target protected listeners are demoted but still traceable, and operation guidance is shown only where it helps the current decision.

## What Changes

- Rebalance the wide dashboard so the `SERVICES` region gets priority width and the `INSPECT` region becomes a focused supporting pane rather than an equal-width competitor.
- Split service presentation into primary actionable/relevant services and secondary excluded/protected listeners, so obviously unrelated system/root/app/self processes do not fill the default `SERVICES` list.
- Preserve traceability for excluded listeners through metrics, events, and a directly reachable blocked/protected review surface.
- Replace the always-visible policy strip with contextual guidance:
  - focus and project path context belongs in `INSPECT`
  - current operation target and next actions belong near the service list
  - static safety policy belongs in help, warnings, or stop-plan confirmation
- Merge ambiguous input feedback, key help, and bottom status text into clearer mode/status/action affordances.
- Make metrics more visually legible with stronger line framing and state emphasis, without stealing space from the service workspace.
- Reduce command-like chrome such as `devsvc --root ... --mode tui` and the unclear bottom line; root, snapshot, mode, and terminal context should be integrated into purpose-built dashboard regions.
- Keep existing keyboard workflows and stop-plan safety contracts intact while changing the visual organization and default filtering behavior.

## Capabilities

### New Capabilities

- `tui-information-architecture`: Defines the service-first TUI information architecture, including primary service workspace sizing, inspect/supporting context, excluded listener handling, contextual action guidance, metrics treatment, and dashboard chrome behavior.

### Modified Capabilities

None. There are no archived baseline specs yet; this change introduces a new capability spec for the refined TUI behavior.

## Impact

- Affected code: `internal/tui` view-model adaptation, component layout rendering, dashboard tests, and README usage guidance.
- Potentially affected shared behavior: presentation-level filtering of protected/non-target listeners may require additional view-model fields, but inventory classification and stop-control domain contracts should remain unchanged.
- Runtime behavior: TUI default view will show fewer irrelevant blocked services and make focus/selection actions more prominent; CLI and Web behavior are not expected to change.
- Verification impact: tests should cover service workspace width priority, excluded listener counts and review visibility, focus/selection action guidance, metrics framing, removal of duplicated context, and narrow/wide layout stability.
