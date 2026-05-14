## 1. Dashboard View Model Buckets

- [x] 1.1 Add presentation bucket types and summary fields for primary/review rows and excluded/protected listeners.
- [x] 1.2 Adapt `InventorySnapshot` services into dashboard buckets without changing domain classification or stop-control contracts.
- [x] 1.3 Keep explicit filters and blocked review mode able to reveal excluded listeners while preserving non-stop-eligible behavior.
- [x] 1.4 Add semantic tests for primary, review, excluded, hidden count, and explicit filter behavior.

## 2. Service-First Layout

- [x] 2.1 Rebalance wide dashboard widths so `SERVICES` receives dominant horizontal space and `INSPECT` is supporting context.
- [x] 2.2 Remove the permanent policy/focus/input strip from the primary dashboard.
- [x] 2.3 Keep narrow layout service-first with inspect reachable through existing detail mode.
- [x] 2.4 Add layout tests for wide service width priority and narrow service-first behavior.

## 3. Contextual Actions and Chrome

- [x] 3.1 Add contextual action guidance for focus and selection targets.
- [x] 3.2 Replace the large keys panel with dashboard action/status regions while keeping full help reachable.
- [x] 3.3 Replace command-like top chrome with a concise dashboard header containing root, scan, and terminal context.
- [x] 3.4 Replace the unclear bottom line with current mode and recent status.
- [x] 3.5 Make metric tiles visually framed and include primary, selected, stoppable, review, hidden, and ports counts.

## 4. Verification and Documentation

- [x] 4.1 Update component/view-model tests to cover excluded listener traceability and contextual action guidance.
- [x] 4.2 Update README TUI guidance and manual test steps for service-first layout, hidden protected listeners, and action strip.
- [x] 4.3 Run `openspec validate refine-tui-information-architecture`, `go test ./...`, and `bash scripts/verify-local.sh`.
