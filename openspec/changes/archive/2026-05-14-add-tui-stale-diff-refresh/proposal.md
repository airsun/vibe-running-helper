## Why

The TUI currently shows a point-in-time services snapshot, but users cannot tell whether the visible list is still fresh after local development processes start, stop, or restart. This is especially important because process-management actions depend on the user's confidence that the row they are inspecting still represents the current local state.

## What Changes

- Add refresh awareness to the TUI so the dashboard can show snapshot age and whether the visible services may be stale.
- Add lightweight stale detection that compares the current snapshot against listening TCP evidence without immediately replacing the displayed service list.
- Add a compact diff summary for newly observed, gone, and changed listeners.
- Keep manual `r` refresh as the primary way to replace the displayed snapshot.
- Define safe auto-refresh behavior as an opt-in or guarded mode that only replaces the snapshot when it will not disrupt selection, filtering, detail, plan, or confirmation workflows.
- Show refresh and stale state in global dashboard regions such as the header or status line, not inside service-specific inspect evidence.
- Preserve stop-plan freshness validation and post-stop rescan behavior as the execution safety boundary.

## Capabilities

### New Capabilities

- `tui-refresh-awareness`: TUI snapshot freshness, stale/diff hints, manual refresh feedback, and guarded auto-refresh behavior.

### Modified Capabilities

- None.

## Impact

- Affects the full-screen TUI event loop, dashboard view model, header/status rendering, and keyboard feedback around `r` refresh.
- Adds lightweight probe and diff concepts near the scanner/inventory boundary while keeping full `inventory.Snapshot` as the authoritative refresh path.
- Requires tests for age display, stale diff summaries, affected focus/selection handling, refresh-result messages, and auto-refresh safety gates.
- Updates README guidance for refresh freshness, stale hints, and any auto-refresh mode exposed to users.
