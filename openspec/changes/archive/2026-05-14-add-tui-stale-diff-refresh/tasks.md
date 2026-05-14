## 1. Refresh State Foundation

- [x] 1.1 Add TUI-only refresh mode/status, diff summary, and refresh state types without changing domain `InventorySnapshot` semantics.
- [x] 1.2 Add formatting helpers for snapshot age, stale diff labels, refresh-result labels, and auto-refresh pause reasons.
- [x] 1.3 Add unit tests for refresh state formatting, including fresh, old, stale, refreshing, error, and auto-paused states.

## 2. Lightweight Probe And Diff

- [x] 2.1 Add lightweight listening TCP probe records derived from `scanner.ListenTCP` without running full project discovery or service classification.
- [x] 2.2 Add `PortKey` and owner fingerprint helpers for comparing displayed snapshot ports with probe records.
- [x] 2.3 Implement pure diff logic for new, gone, changed, and affected focus/selection counts.
- [x] 2.4 Add unit tests for new listener, gone listener, changed owner, unchanged listener, multi-port service, focused affected, and selected affected scenarios.

## 3. Bubble Tea Refresh Events

- [x] 3.1 Add age tick handling that updates the current time used by the dashboard without replacing `app.snap`.
- [x] 3.2 Add probe tick and probe result handling that updates refresh state while keeping the displayed snapshot stable.
- [x] 3.3 Prevent concurrent probes and ignore probe results that belong to an outdated baseline snapshot after manual refresh.
- [x] 3.4 Add update-level tests proving age/probe events do not disturb cursor, selection, filter, detail, plan, or confirmation state.

## 4. Manual Refresh Feedback

- [x] 4.1 Update the full-screen `r` refresh path to compare the previous displayed snapshot with the refreshed snapshot.
- [x] 4.2 Reset freshness baseline and prune invalid selections after successful refresh.
- [x] 4.3 Preserve the current displayed snapshot and show a global error message when refresh fails.
- [x] 4.4 Add tests for stale refresh summary, unchanged refresh summary, selection pruning, and refresh failure behavior.

## 5. Guarded Auto Refresh

- [x] 5.1 Add an explicit TUI auto-refresh mode configuration, defaulting to manual or hint-first behavior.
- [x] 5.2 Implement `canAutoRefresh` safety gates for list mode, empty selection, empty filter, no detail/plan/confirmation, no affected focus, and no in-flight refresh/probe.
- [x] 5.3 When auto-refresh is enabled and safe, run the full refresh path after stale detection.
- [x] 5.4 When auto-refresh is enabled but unsafe, keep the stale hint visible and show the pause reason.
- [x] 5.5 Add tests for allowed idle auto-refresh and pause cases for selection, filtering, detail, plan, confirmation, affected focus, and in-flight work.

## 6. Dashboard Rendering And Guidance

- [x] 6.1 Add refresh awareness fields to the dashboard view model and render snapshot age plus fresh/stale status in global header or status regions.
- [x] 6.2 Ensure refresh awareness indicators do not appear inside `INSPECT` service evidence.
- [x] 6.3 Keep `r` refresh visible in action/help guidance alongside stale hints.
- [x] 6.4 Update README TUI guidance for snapshot age, stale diff summaries, manual refresh feedback, and auto-refresh behavior.
- [x] 6.5 Add renderer tests for age display, stale summary display, auto-paused display, and refresh guidance placement.

## 7. Verification

- [x] 7.1 Run `openspec validate add-tui-stale-diff-refresh`.
- [x] 7.2 Run `go test ./...`.
- [x] 7.3 Run `bash scripts/verify-local.sh`.
- [x] 7.4 Run a manual full-screen TUI smoke test that verifies age display, stale hint visibility, `r` refresh feedback, and stable selection behavior during stale detection.
