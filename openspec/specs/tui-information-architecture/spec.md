# tui-information-architecture Specification

## Purpose
TBD - created by archiving change refine-tui-information-architecture. Update Purpose after archive.
## Requirements
### Requirement: Service-First Dashboard Workspace
The TUI SHALL make the actionable and development-relevant service list the dominant workspace in the primary dashboard.

#### Scenario: Wide layout prioritizes service list width
- **WHEN** the TUI renders the primary dashboard on a wide terminal
- **THEN** the `SERVICES` region MUST receive more horizontal space than `INSPECT`
- **AND** service identity, selection state, risk, ports, and project context MUST remain visible in the service rows.

#### Scenario: Narrow layout keeps services first
- **WHEN** the TUI renders on a narrow terminal
- **THEN** the primary viewport MUST show the service list before inspect details
- **AND** detailed inspect content MUST remain reachable through the existing detail workflow.

### Requirement: Presentation Buckets for Services and Listeners
The TUI SHALL classify discovered records into presentation buckets before rendering the primary service list, without changing inventory domain classification or stop-control contracts.

#### Scenario: Development-relevant rows stay in services
- **WHEN** a discovered record is stop-eligible, project-associated, or has strong development evidence
- **THEN** it MUST remain eligible for the default `SERVICES` list.

#### Scenario: Unrelated protected listeners are excluded from default services
- **WHEN** a discovered record is protected, self-protected, system-owned, root-owned, application-owned, or otherwise lacks development/project relevance
- **THEN** it MUST NOT consume default `SERVICES` list height
- **AND** it MUST be counted as an excluded or hidden protected listener.

#### Scenario: Excluded listeners remain traceable
- **WHEN** one or more listeners are excluded from the default service list
- **THEN** the dashboard MUST expose their count
- **AND** the user MUST have a direct way to review them without making them stop-eligible.

### Requirement: Contextual Action Guidance
The TUI SHALL show operation guidance near the service workspace that is tied to the current focus or selection.

#### Scenario: Focus target is explicit
- **WHEN** no services are selected and a service row is focused
- **THEN** the primary dashboard MUST identify the operation target as the focused service
- **AND** show relevant next actions such as toggle selection, plan preview, stop, filter, or detail.

#### Scenario: Selection target is explicit
- **WHEN** one or more services are selected
- **THEN** the primary dashboard MUST identify the operation target as the selection
- **AND** show the selected count and relevant next actions for the selection.

#### Scenario: Static policy is not primary chrome
- **WHEN** the primary dashboard is shown
- **THEN** static safety policy text MUST NOT occupy a permanent full-width strip
- **AND** safety guidance MUST appear in contextual warnings, help, stop-plan preview, or confirmation flows.

### Requirement: Inspect as Supporting Evidence
The TUI SHALL use the inspect region as supporting evidence for the current focus or selection rather than duplicating context shown elsewhere.

#### Scenario: Focus path belongs to inspect
- **WHEN** a service is focused in the wide dashboard
- **THEN** project path, cwd, command/process context, evidence, warnings, and recovery hints MUST be shown in or reachable from `INSPECT`
- **AND** focus path MUST NOT be duplicated in a separate policy strip.

#### Scenario: Selection summary supports action decisions
- **WHEN** selected services exist
- **THEN** `INSPECT` MUST summarize the selection's eligible count, risk distribution, ports, projects, warnings, and hidden selected count when applicable.

### Requirement: Clear Metrics and Chrome
The TUI SHALL present metrics, header, and status chrome as concise dashboard context rather than command echoes or dense help text.

#### Scenario: Metrics are framed and legible
- **WHEN** the primary dashboard is rendered
- **THEN** metric tiles MUST be visually framed or separated
- **AND** include concise counts for primary services, selected services, stoppable services, review services, hidden or excluded listeners, and ports.

#### Scenario: Header is dashboard-oriented
- **WHEN** the primary dashboard is rendered
- **THEN** the header MUST identify the tool as a local services console with root and snapshot context
- **AND** MUST avoid a raw command-like line such as `devsvc --root ... --mode tui` as the dominant top chrome.

#### Scenario: Bottom status is mode and last state
- **WHEN** the primary dashboard is rendered
- **THEN** the bottom status region MUST communicate current mode and recent status
- **AND** MUST NOT mix long focus text with general keyboard help.

### Requirement: Existing Interaction Safety Preserved
The refined dashboard SHALL preserve existing TUI workflows and stop-plan safety behavior while changing information organization.

#### Scenario: Keyboard workflows remain available
- **WHEN** the user uses the refined dashboard
- **THEN** refresh, filtering, focus movement, selection, detail inspection, plan preview, graceful stop, force stop, project plan/stop, all-dev plan/stop, help, and quit workflows MUST remain available.

#### Scenario: Destructive actions still use stop plans
- **WHEN** the user initiates a stop operation from the refined dashboard
- **THEN** the operation MUST continue to use the shared stop-plan preview and confirmation behavior before execution.

