# services-table-columns Specification

## Purpose
TBD - created by archiving change refine-services-table-columns. Update Purpose after archive.
## Requirements
### Requirement: Shared Column Layout
The TUI SHALL render SERVICES table headers and rows from a shared column layout calculation.

#### Scenario: Header aligns with row columns
- **WHEN** the TUI renders the SERVICES panel
- **THEN** the header and each service row use the same computed widths for selection, risk, service, ports, project, runtime, and PID/PG columns

### Requirement: Bounded Wide Table Content
The TUI SHALL cap readable SERVICES table content width on very wide terminals so supporting columns stay close to service identity.

#### Scenario: Very wide terminal does not stretch service column indefinitely
- **WHEN** the SERVICES panel has far more width than the table needs
- **THEN** the `SERVICE` column does not consume all remaining space
- **AND** `PORTS`, `PROJECT`, `RUN`, and `PID/PG` remain visually close enough to scan as part of the same row

#### Scenario: Standard wide terminal still shows key fields
- **WHEN** the SERVICES panel renders on a standard wide terminal
- **THEN** service label, ports, project, runtime, and PID/PG fields remain visible when available

### Requirement: Concise Service Label
The TUI SHALL prefer a concise service label in the SERVICES table that avoids repeating values already shown in dedicated columns.

#### Scenario: Service identity contains duplicated port and runtime
- **WHEN** a service identity includes project, runtime, and primary port values already shown in other columns
- **THEN** the SERVICES row shows a shorter service label while keeping ports, project, and runtime in their dedicated columns

#### Scenario: Concise label cannot be inferred
- **WHEN** the TUI cannot safely derive a shorter service label
- **THEN** it falls back to the existing service identity

### Requirement: Narrow Layout Remains Service First
The TUI SHALL preserve compact service-first table behavior on narrow terminals.

#### Scenario: Narrow terminal renders compact columns
- **WHEN** the SERVICES panel renders on a narrow terminal
- **THEN** the row remains readable with selection, risk, ports, project, and service label visible according to available width

