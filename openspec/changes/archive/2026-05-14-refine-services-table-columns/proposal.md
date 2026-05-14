## Why

The `SERVICES` table currently expands the `SERVICE` column across nearly all available horizontal space, pushing `PORTS`, `PROJECT`, `RUN`, and `PID/PG` far to the right on wide terminals. This makes each row hard to scan and causes column headers to drift away from the values they describe.

## What Changes

- Introduce an explicit service-table column layout shared by headers and rows.
- Cap the flexible service identity column so wide terminals preserve readable grouping instead of stretching columns apart.
- Keep ports, project, runtime, and PID/PG close enough to service identity for row-level scanning.
- Reduce duplicated information by rendering service identity without repeating values that already have dedicated columns.
- Preserve narrow-layout behavior with a compact service-first table.
- Add layout and renderer tests that verify column alignment, capped content width, and visible key service fields.

## Capabilities

### New Capabilities

- `services-table-columns`: SERVICES table column sizing, alignment, and service identity presentation.

### Modified Capabilities

- None.

## Impact

- Affects TUI service row view-model fields, SERVICES table rendering, and renderer tests.
- Does not affect inventory scanning, presentation buckets, stop planning, line-mode output, CLI, or Web behavior.
- Updates README guidance for interpreting the SERVICES columns.
