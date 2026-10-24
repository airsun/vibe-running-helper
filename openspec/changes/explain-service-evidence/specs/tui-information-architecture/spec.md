## MODIFIED Requirements

### Requirement: Inspect as Supporting Evidence
The TUI SHALL use the inspect region as a fast operator explanation for the current focus or selection rather than a raw evidence dump or a duplicate of context shown elsewhere.

#### Scenario: Focus path belongs to inspect
- **WHEN** a service is focused in the wide dashboard
- **THEN** project path, cwd, command/process context, concise evidence supports, cautions, impact, warnings, and recovery hints MUST be shown in or reachable from `INSPECT`
- **AND** focus path MUST NOT be duplicated in a separate policy strip.

#### Scenario: Selection summary supports action decisions
- **WHEN** selected services exist
- **THEN** `INSPECT` MUST summarize the selection's eligible count, risk distribution, ports, projects, warnings, hidden selected count, and notable cautions when applicable.

#### Scenario: Raw evidence stays reachable
- **WHEN** the focused service has raw evidence beyond the concise inspect explanation
- **THEN** `INSPECT` MUST provide a clear route to full detail or raw evidence without making the primary inspect region exhaustive.

#### Scenario: Inspect keeps local-development pace
- **WHEN** a focused service has many evidence items
- **THEN** `INSPECT` MUST prioritize a bounded number of high-signal supports, cautions, and next actions over forensic-style completeness.
