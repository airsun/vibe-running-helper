## ADDED Requirements

### Requirement: Stop Boundary Explanation
Stop planning SHALL expose concise explanation cues for the planned stop boundary and any uncertainty around it.

#### Scenario: Plan targets process group
- **WHEN** a stop plan targets a process group
- **THEN** the plan explanation identifies the process group, expected process scope, and why that boundary was selected.

#### Scenario: Plan falls back to PID
- **WHEN** a stop plan cannot confidently target a process group and falls back to a PID
- **THEN** the plan explanation includes a caution that the stop boundary is narrower or less complete than a process-group stop.

### Requirement: Stop Impact Explanation Alignment
Stop plans SHALL align impact, recovery, and warning output with the shared service evidence explanation categories.

#### Scenario: Stop plan has impact and recovery cues
- **WHEN** a user previews a stop plan
- **THEN** the plan exposes expected released ports, target process or group, project scope when available, recovery status, and warnings as structured explanation cues.

#### Scenario: Stop plan has missing or stale evidence
- **WHEN** a stop plan depends on missing process metadata, stale evidence, generic command fingerprints, or unavailable recovery
- **THEN** the plan surfaces those limitations as cautions before execution.
