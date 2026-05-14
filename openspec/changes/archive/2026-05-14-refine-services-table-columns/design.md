## Context

The current SERVICES renderer calculates the wide service column with `width - 56`, so wide terminals stretch `SERVICE` across almost the whole pane. The remaining columns stay fixed but are pushed far away, and the header is a separate hard-coded string that does not share the row layout calculation.

This makes a row visually split into two distant groups:

```text
SERVICE text far left                                      PORTS PROJECT RUN PID/PG far right
```

The table needs a layout model that optimizes row scanning rather than terminal-width consumption.

## Goals / Non-Goals

**Goals:**

- Make SERVICES columns align through one shared layout calculation for header and rows.
- Cap the wide `SERVICE`/intent column so supporting columns stay visually connected.
- Keep service identity, ports, project, runtime, and PID/PG visible when there is enough width.
- Preserve narrow service-first behavior without introducing inspect dependencies.
- Reduce repeated values inside `SERVICE` when those values already have dedicated columns.

**Non-Goals:**

- Change inventory service identity or domain classification.
- Change line-mode output.
- Add horizontal scrolling.
- Add user-configurable column presets in this change.
- Rework Inspect or metrics layout.

## Decisions

### Decision: Add a `serviceTableLayout(width, wide)` helper

The SERVICES renderer should compute column widths once and pass the layout to header and row renderers.

Suggested wide columns:

```text
cursor select risk service ports project run pidpg scroll
```

The helper should enforce:

- fixed widths for cursor/select/risk/ports/run/pidpg/scroll,
- bounded flexible widths for service and project,
- a maximum content width for wide terminals so rows do not stretch across the whole pane,
- graceful degradation on narrower panes.

Alternatives considered:

- Continue ad hoc `fmt.Sprintf` widths: keeps the bug because header and row remain independent.
- Use a generic table package: more machinery than needed for this small renderer.

### Decision: Cap readable table content width

The table may sit in a large panel, but its content should not grow without limit. A cap around 120-140 cells keeps columns close enough to scan while leaving unused panel space blank.

```text
panel width: 190
content width: 132
```

Alternatives considered:

- Fill every available cell: causes the current wide gap.
- Always use a narrow fixed table: wastes useful width on standard 120-140 column terminals.

### Decision: Split display service text from raw identity

`ServiceRecord.Identity` can include project, launch intent, runtime, and port. The row already has dedicated `PORTS`, `PROJECT`, and `RUN` columns, so the `SERVICE` column should favor a cleaner service/intent label.

The view model can add a presentation field derived from existing service data, for example:

```text
project relative cwd or project name + launch intent command
fallback: identity with project/runtime/port suffixes trimmed conservatively
```

Alternatives considered:

- Change domain `Identity`: too broad and would affect CLI/Web output.
- Keep raw identity everywhere: repeats data and makes the table noisier.

## Risks / Trade-offs

- Trimming identity too aggressively could hide useful intent -> Keep fallback to existing identity and only remove obvious duplicated suffixes.
- Content width cap could leave empty panel space on very wide terminals -> Prefer scanability over filling every cell.
- Project names can still be long -> Give project a bounded flexible width and rely on Inspect/detail for full paths.
- Exact alignment tests can become brittle -> Test layout widths and important substrings, not full snapshots only.

## Migration Plan

1. Add service table layout helper and tests for wide, very-wide, and narrow widths.
2. Add row view-model fields for concise service label while preserving raw identity for Inspect/detail.
3. Update header and row renderers to share the layout.
4. Add renderer tests for column proximity, visible ports/project/run, and no excessive gaps.
5. Update README SERVICES column guidance.

Rollback strategy:

- Revert to existing `renderServiceRow` widths if the new table is less readable.
- Keep the concise service label isolated in the view model so domain data remains untouched.
