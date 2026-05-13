## Context

The current TUI has reached the limit of manual string rendering. It has a useful raw-key full-screen workflow, but the wide dashboard is still assembled from `fmt`, `strings.Repeat`, `fit`, `trunc`, and ad hoc line wrapping. That makes every visual change fragile: table rows, inspect text, status bars, scroll hints, Chinese labels, ANSI styles, and responsive regions all compete for the same byte-oriented formatting helpers.

The reference interface is closer to a terminal application dashboard than a text report. It needs stable panels, borders, colored risk states, selected-row emphasis, key badges, status tiles, tabs, and predictable truncation across terminal sizes. Those needs are better served by a component-based TUI architecture with a style system and a cell-aware renderer.

Current constraints:

- The executable-first Go stack should remain.
- The shared runtime inventory, project index, and stop-control packages should remain the source of truth.
- TUI must stay independent from Web and must not call CLI.
- Line-mode fallback must remain for scripted verification and non-TTY contexts.
- Destructive actions must continue to route through the shared stop-plan contract.

## Goals / Non-Goals

**Goals:**

- Replace manual wide-dashboard rendering with a component-based renderer.
- Make the main TUI visually converge on the reference dashboard: top command/status bar, metric tiles, policy/focus strip, service table, inspect/evidence panel, events panel, keys panel, and bottom status line.
- Introduce a dashboard view model that maps `InventorySnapshot` and TUI interaction state into presentation-ready values.
- Introduce a theme layer for borders, muted text, active rows, risk states, destructive-action warnings, and key badges.
- Preserve current keyboard workflows and stop-control behavior.
- Make terminal-size behavior explicit and testable.
- Keep line-mode fallback separate from the full-screen renderer.

**Non-Goals:**

- Rebuild runtime inventory, classification, project indexing, or stop planning.
- Add Web dependencies or make TUI depend on Web state.
- Add mouse-first workflows in this change.
- Implement restart orchestration, project dependency graphs, or session browsing.
- Perfect every future visual detail before the renderer architecture is in place.

## Decisions

### Decision: Use Bubble Tea v2 as the full-screen TUI application loop

The full-screen TUI should move from the current custom raw-terminal loop to a Bubble Tea model/update/view loop. Bubble Tea v2 provides a stateful application architecture, high-fidelity keyboard handling, alternate-screen support through declarative view fields, and a cell-based renderer. This matches the needs of a continuously rendered dashboard better than manual reads from raw stdin and manual screen clears.

The TUI model should own interaction state such as:

- current snapshot
- filtered services
- cursor and viewport position
- selection set
- filter draft
- active mode
- stop plan and confirmation state
- last refresh and status messages
- terminal width and height

The shared domain packages still produce facts and plans:

```text
inventory / project / control
          │
          ▼
   Dashboard ViewModel
          │
          ▼
 Bubble Tea model/update/view
          │
          ▼
 Lip Gloss components
```

Alternatives considered:

- Continue hand-written raw terminal rendering: lowest dependency impact, but it preserves the core cause of visual instability.
- Use `tview`/`tcell`: useful built-in widgets and grids, but less aligned with custom dashboard styling and the reference's bespoke visual language.
- Use raw `tcell` directly: maximum control, but too much low-level rendering work for this stage.

### Decision: Use Lip Gloss v2 for styling and layout primitives

The renderer should use a theme package built from Lip Gloss styles instead of embedding visual decisions in string formatting. The theme should define named styles for:

- screen background and base text
- strong labels
- muted labels
- borders and dividers
- active table row
- selected service state
- `safe`, `review`, `blocked`, and `unknown` risk states
- key badges
- destructive-action warnings
- status messages

The view code should compose styled panels and regions rather than manually counting separator characters. Width calculations should use Lip Gloss or ANSI/cell-aware helpers wherever possible.

Alternatives considered:

- ANSI escape strings in local helpers: works for a few colors, but quickly becomes hard to test and hard to keep cell-aware.
- No style layer until later: would repeat the current mistake in a new framework.

### Decision: Use Bubbles selectively, not as the entire UI

Bubbles should be used for components where it provides real behavior:

- `table` or a small custom table wrapper for service rows and cursor movement.
- `viewport` for scrollable inspect/evidence content when needed.
- `textinput` for filter mode.
- `help`/`key` for key binding definitions if it reduces custom logic.

The overall dashboard layout should remain custom, because the reference design is a domain-specific operations console, not a generic list app. Bubbles should support behavior; Lip Gloss should carry the visual composition.

Alternatives considered:

- Use Bubbles `list` for the main service list: convenient but likely too opinionated for service-specific columns, risk tags, scroll markers, and selected-row layout.
- Build every component by hand on top of Bubble Tea: possible, but table/filter/viewport behavior is common enough to reuse.

### Decision: Introduce a TUI dashboard view model

The rendering layer should not read raw `ServiceRecord` fields everywhere. It should receive a view model that is already shaped for the screen.

Suggested model:

```text
DashboardVM
  RootLabel
  SnapshotTime
  AutoRefreshState
  Metrics[]
  PolicyText
  FocusPath
  FilterLabel
  Services[] ServiceRowVM
  Inspect InspectVM
  Events[] EventVM
  Keys[] KeyHintVM
  StatusText
  Mode
```

This adapter lets tests verify presentation semantics without depending on exact terminal strings. It also keeps domain behavior stable while visual components change.

Alternatives considered:

- Render directly from `InventorySnapshot`: faster initially, but it spreads formatting decisions across components.
- Store presentation strings in domain models: pollutes core data with UI concerns and would affect CLI/Web unnecessarily.

### Decision: Keep line-mode fallback outside the Bubble Tea renderer

Line-mode exists for scripted verification and non-TTY execution. It should remain simple and should not depend on the full-screen component tree. The `Run` path can continue to decide between line-mode and full-screen mode based on TTY availability, but full-screen mode should be delegated to the Bubble Tea app.

This keeps a reliable fallback while allowing full-screen rendering to become richer.

Alternatives considered:

- Force Bubble Tea for all modes: weakens scriptability and makes tests harder.
- Keep two complete renderers with visual parity: unnecessary; line-mode is a fallback and debugging surface, not the primary dashboard.

### Decision: Verify the renderer at multiple layers

The old tests should not rely only on exact string fragments from one full-screen output. The new verification stack should include:

- view-model tests for metrics, risk buckets, focus, selection, filter labels, and hidden selected counts
- update tests for keyboard workflows
- component snapshot tests for stable layout at fixed terminal sizes
- line-mode smoke tests
- full-screen smoke checks in local verification where feasible

For visual confidence, representative terminal sizes should include:

- narrow fallback around 80 columns
- standard wide dashboard around 120x38
- short terminal height
- long service names and project paths
- mixed ASCII/CJK labels when labels are localized

Alternatives considered:

- Only use manual terminal inspection: necessary but not sufficient.
- Only assert exact full-screen strings: too brittle for styled output.

## Risks / Trade-offs

- New dependency surface -> Pin current major versions, keep renderer behind `internal/tui`, and avoid leaking framework types into core packages.
- Bubble Tea v2 API differences from older examples -> Use v2 import paths and patterns from the start rather than porting v1 code.
- Rewriting the TUI loop may regress keyboard workflows -> Preserve current keymap as a migration checklist and add update-level tests before removing old behavior.
- Styled output can become hard to test -> Separate semantic view-model tests from smaller component snapshot tests.
- Terminal rendering differs across emulators -> Keep theme restrained, support no-color/low-color terminals where possible, and retain line-mode fallback.
- Dashboard may become visually dense -> Define responsive breakpoints and allow narrow mode to stay compact instead of squeezing every region.

## Migration Plan

1. Add Bubble Tea v2, Lip Gloss v2, and selected Bubbles dependencies.
2. Introduce `internal/tui/viewmodel` or equivalent adapter code that maps snapshots and interaction state into dashboard-specific values.
3. Add theme definitions and small render components without changing stop-control behavior.
4. Implement the Bubble Tea full-screen app alongside the existing line-mode fallback.
5. Port keyboard workflows one group at a time: navigation, filtering, selection, detail/inspect, stop-plan preview, confirmation, refresh.
6. Replace the current manual full-screen renderer after parity tests pass.
7. Keep line-mode smoke tests and add full-screen/component tests for representative terminal sizes.

Rollback strategy:

- Keep the line-mode fallback intact.
- During migration, keep the old full-screen renderer behind a temporary internal path or feature switch until the new renderer passes parity checks.
- If the new renderer blocks release, route TTY mode back to the existing full-screen renderer while retaining completed view-model tests.

## Open Questions

- Should the first implementation use Bubbles `table`, or a custom service table built with Lip Gloss for tighter control over selected rows and risk badges?
- Should color output be automatically disabled for `TERM=dumb` and CI, or controlled by a `--no-color` option?
- Should filter mode remain a footer prompt, or become a dedicated text input region in the bottom status bar?
- Should inspect tabs be keyboard-addressable in this change, or visually present but limited to the current evidence view until later?
