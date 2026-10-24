## ADDED Requirements

### Requirement: Operator Evidence Explanation
The system SHALL translate raw service evidence into concise operator-facing explanations that help a developer quickly understand what a service likely is, why it appears, what needs attention, and what action is suggested.

#### Scenario: Development service has quick explanation cues
- **WHEN** a local service has project, port, runtime, command, or launch-intent evidence
- **THEN** the system provides a small set of high-signal supports and cautions instead of requiring the user to inspect every raw evidence item.

#### Scenario: Explanation remains lightweight
- **WHEN** more raw evidence exists than can fit in a primary dashboard region
- **THEN** the explanation prioritizes the most useful cues for immediate understanding and keeps raw evidence reachable through detail or debug workflows.

### Requirement: Evidence Cue Categories
The system SHALL categorize explanation cues into supports, cautions, impact, recovery, and action hints.

#### Scenario: Supports explain why a service appears
- **WHEN** a service is associated with a project root, local listening port, runtime, framework, or launch intent
- **THEN** those facts or inferences can appear as support cues that explain why the service is likely relevant.

#### Scenario: Cautions explain why review is useful
- **WHEN** a service has generic command evidence, missing process metadata, unavailable process group boundaries, unavailable recovery, unknown classification, or protected/self-protected status
- **THEN** those conditions can appear as caution cues that explain why the user should review before acting.

#### Scenario: Impact explains what action affects
- **WHEN** the system can identify target processes, process groups, ports, or project scope
- **THEN** those values can appear as impact cues that summarize what a stop action is expected to affect.

#### Scenario: Action hints guide next step
- **WHEN** an explanation identifies the next useful operation
- **THEN** it can provide an action hint such as preview stop plan, open detail evidence, refresh snapshot, review protected listener, or avoid stopping.

### Requirement: Explanation Boundedness
The system SHALL bound default explanations so they remain useful in a fast local-development workflow rather than becoming a forensic report.

#### Scenario: Primary explanation is concise
- **WHEN** a service has many raw evidence items
- **THEN** the primary explanation shows only a limited number of high-signal cues per category.

#### Scenario: Raw evidence remains available
- **WHEN** the user needs more detail than the primary explanation shows
- **THEN** the user can access raw evidence without losing the concise default explanation.

### Requirement: Separate Development Confidence From Stop Safety
The system SHALL distinguish cues that explain development relevance from cues that explain stop safety.

#### Scenario: Service looks like development but has weak stop boundary
- **WHEN** a service has strong development evidence but lacks a process group, has a generic command, or has unavailable process metadata
- **THEN** the explanation reflects development relevance separately from stop-safety cautions.

#### Scenario: Stop plan remains authoritative
- **WHEN** explanation cues suggest that a service is likely safe or review-worthy
- **THEN** destructive operations still rely on the stop-plan and confirmation workflow before execution.
