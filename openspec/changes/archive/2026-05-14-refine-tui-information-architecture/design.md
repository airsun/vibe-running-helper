## Context

The current Bubble Tea/Lip Gloss renderer established a component-based TUI, but the first layout still mirrors the old mental model: every discovered service group is rendered in the main list, a policy strip takes a full row, focus path is repeated outside inspect, key help occupies a large bottom panel, and the top and bottom chrome look like terminal command/status leftovers.

Current wide layout shape:

```text
top command/status bar
metrics
policy / focus / input strip
services list  | inspect
events         | keys
bottom status
```

The user feedback points to an information architecture problem rather than a rendering-library problem. The TUI should center on development services the user can understand and act on. Inspect, metrics, safety policy, and key hints should support that center instead of competing with it.

Constraints:

- Keep TUI independent from CLI and Web.
- Keep shared inventory classification and stop-control contracts stable.
- Keep line-mode fallback useful for scripted verification.
- Preserve existing keyboard workflows unless a key becomes a better alias for the same workflow.
- This change refines presentation and TUI interaction structure; it should not rebuild process discovery.

## Goals / Non-Goals

**Goals:**

- Make `SERVICES` the dominant workspace in wide and narrow layouts.
- Demote obviously unrelated protected/self/system/root/app listeners from the default service list while preserving traceability.
- Place focus path and evidence in `INSPECT`, not in a generic policy strip.
- Replace static policy text with contextual action guidance tied to focus or selection.
- Make metrics visually clearer and semantically more useful.
- Replace command-like top/bottom chrome with compact dashboard header and status regions.
- Add tests that verify information architecture, not only string presence.

**Non-Goals:**

- Change core inventory classification semantics.
- Make protected listeners stop-eligible.
- Add restart orchestration or project dependency management.
- Add mouse-first workflows.
- Perfect the final visual design beyond the service-first layout contract.

## Decisions

### Decision: Use display buckets before rendering rows

The dashboard view model should split visible records into display buckets before row rendering:

```text
InventorySnapshot.Services
        │
        ▼
Display Buckets
  ├─ Primary services
  │    stop-eligible, project-associated, or strong dev evidence
  │
  ├─ Review services
  │    project/dev related but low confidence, warnings, or non-trivial stop plan
  │
  └─ Excluded listeners
       protected/self/system/root/app listeners with weak or no project relation
```

`Primary` and `Review` rows belong in the default `SERVICES` panel. `Excluded` rows should not consume default list height. They remain visible through counts, events, and a directly reachable review surface.

Rationale:

- The user is trying to manage local development services, not audit every protected listener.
- A red `BLOCKED` row inside the primary list implies “this might be part of my current work but blocked,” which is misleading for unrelated system processes.
- The stop planner still owns safety; display buckets only decide attention.

Alternatives considered:

- Keep all blocked rows in the list but visually mute them: still burns height and keeps unrelated noise in the primary workspace.
- Change inventory classification to hide system processes earlier: too broad; CLI/Web and diagnostics may still need complete facts.

### Decision: Keep excluded listeners traceable but secondary

The default dashboard should show an excluded/protected count near metrics or the service panel header, for example:

```text
hidden protected listeners: 7   press b to review
```

The review surface can be implemented as a mode, overlay, or filtered view. The first implementation should prefer the smallest interaction surface that fits existing TUI state:

- `b` toggles or opens excluded/protected listeners.
- explicit text filters may include excluded listeners when the filter matches strongly.
- stop actions remain unavailable for excluded rows.

Rationale:

- The user needs confidence that the tool did not lose data.
- Excluded listeners are evidence, but not primary work items.

### Decision: Rebalance wide layout around service width priority

The wide layout should allocate more horizontal space to `SERVICES` and keep `INSPECT` as a supporting pane.

Target shape:

```text
┌──────────────────────────────────────────────────────────────┐
│ devsvc  local services   root ~/Works   scan 23:43:43        │
├──────────┬──────────┬──────────┬──────────┬──────────┬──────┤
│ services │ selected │ stop     │ review   │ hidden   │ ports│
├─────────────────────────────────────────────┬────────────────┤
│ SERVICES                                    │ INSPECT        │
│ wide, scannable, selection-first rows       │ focused facts  │
│                                             │ evidence       │
├─────────────────────────────────────────────┴────────────────┤
│ target: focus ops-console/web   x select   p plan   s stop  │
├──────────────────────────────────────────────────────────────┤
│ last: scan ok, 8 primary, 7 hidden protected             LIST│
└──────────────────────────────────────────────────────────────┘
```

Implementation guidance:

- Remove the dedicated policy strip from the primary dashboard.
- Use a service width floor high enough to keep service identity and ports readable.
- Allow inspect to be narrower and vertically denser; long details remain available through `d`/detail overlay.
- For narrow terminals, keep the service list first and make inspect reachable through detail mode.

Alternatives considered:

- Equal-width services/inspect panes: looks balanced but hurts the core task.
- Hide inspect entirely on wide screens: loses useful evidence during selection and review.

### Decision: Move static policy into contextual places

Static safety policy should not occupy a permanent dashboard row. It should move to:

- help mode for general policy,
- warning lines when a focused service is review/blocked,
- stop-plan preview and confirmation for destructive action details,
- action strip when the current operation target is ambiguous.

Rationale:

- Policy is important, but not every frame needs the whole rule.
- The action moment is where policy needs the most attention.

### Decision: Introduce a contextual action strip

The main dashboard should show a compact action strip directly under the services/inspect region. It should answer:

- What is the current operation target?
- Is the target `focus`, `selection`, `project`, or `all-dev`?
- What are the next useful keys?
- Is any action disabled or needs preview first?

Example:

```text
TARGET selection: 3 services   x toggle   v select visible   p plan   s stop
```

Rationale:

- The user should not mentally map a bottom key panel back to the focused row.
- Operations become easier to trust when the target is explicit.

### Decision: Split bottom status from key help

The bottom line should be a status/mode line only. It should not repeat key help or long focus text.

Suggested content:

```text
last: scan ok, 8 primary, 7 hidden protected                  LIST
```

Keyboard help should be reduced to contextual action strip hints on the dashboard and full help in `?`.

### Decision: Make metrics stronger and less explanatory

Metrics should be visually framed and concise:

- `services`: primary visible service count
- `selected`: current selected count
- `stoppable`: eligible count
- `review`: needs plan/review count
- `hidden`: excluded/protected listener count
- `ports`: primary/relevant port count

The metrics row should not include long explanatory copy. Labels can stay short; detailed meaning belongs in help or README.

### Decision: Use view-model fields for information architecture

The TUI should avoid encoding these decisions only in renderer functions. Add presentation-level concepts to the dashboard view model, such as:

- `PrimaryRows`
- `ExcludedSummary`
- `ExcludedRows` or lazy review data
- `ActionHint`
- `Header`
- `Status`
- `MetricTiles`

Domain models remain unchanged. The view model decides display buckets and renders tests against semantic values before snapshot/string tests.

## Risks / Trade-offs

- Excluding protected listeners may make users worry a port disappeared -> show hidden counts and provide a review mode.
- Display bucket rules may be too aggressive -> keep rules presentation-only, test edge cases, and allow explicit filter/review access.
- Wider services pane may make inspect feel cramped -> keep inspect summary dense and preserve detail overlay for complete evidence.
- Reducing visible key help may hurt discoverability -> keep the action strip for common operations and `?` for full help.
- Metrics may become ambiguous if labels are too terse -> document labels in README and help.

## Migration Plan

1. Add display-bucket fields to the dashboard view model while keeping existing rendered layout mostly intact.
2. Add semantic tests for primary/review/excluded bucket behavior.
3. Rebalance wide and narrow layouts around the service-first structure.
4. Replace policy strip and bottom key panel with contextual action/status regions.
5. Add excluded/protected review access and tests.
6. Update README manual test guidance to explain primary services, hidden protected listeners, and action strip behavior.

Rollback strategy:

- Keep line-mode unchanged.
- If excluded-listener handling proves confusing, show excluded listeners by default behind a muted section before fully hiding them.
- If action strip discoverability is insufficient, keep a smaller keys panel until help/status behavior is validated.

## Open Questions

- Should `b` toggle excluded listeners inline, or open a separate blocked/protected review mode?
- Should explicit text filter include excluded listeners automatically, or require a blocked-review mode first?
- What exact evidence threshold separates “project-related but blocked/review” from “excluded protected listener”?
- Should metrics count only primary services, or show primary plus hidden counts side-by-side?
