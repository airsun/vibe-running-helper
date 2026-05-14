# console-surfaces Specification

## Purpose
TBD - created by archiving change define-runtime-project-console. Update Purpose after archive.
## Requirements
### Requirement: Shared surface model
The system SHALL provide TUI, CLI, and Web surfaces from the same service inventory, project index, and stop-control contracts.

#### Scenario: Service appears in both surfaces
- **WHEN** a development service is discovered by the shared inventory
- **THEN** the TUI, CLI, and Web console can display the same service identity, project, ports, and stop eligibility.

### Requirement: Surface independence
The TUI, CLI, and Web console SHALL depend on shared core contracts and SHALL NOT directly depend on each other for navigation, routing, control flow, or implementation details.

#### Scenario: TUI runs without Web console
- **WHEN** the user starts the TUI and the Web console is not running
- **THEN** the TUI provides its runtime management workflow without requiring Web routes, Web tokens, or Web server state.

#### Scenario: Web console changes route structure
- **WHEN** the Web console changes its internal routes
- **THEN** the TUI behavior remains unchanged because it does not reference Web routes.

### Requirement: Executable entrypoint
The system SHALL provide a local executable entrypoint for TUI and CLI workflows.

#### Scenario: User launches the default executable
- **WHEN** the user runs the runtime-helper executable without a Web-specific command
- **THEN** the system starts the TUI or prints command help according to the configured default mode.

#### Scenario: User requests structured CLI output
- **WHEN** the user runs a CLI list command with structured output enabled
- **THEN** the system returns the shared inventory snapshot without starting the TUI.

### Requirement: CLI runtime commands
The CLI SHALL expose structured commands for listing services, inspecting service evidence, previewing stop plans, and executing confirmed stop operations through the shared stop-control contract.

#### Scenario: CLI previews a stop plan
- **WHEN** the user requests a CLI dry-run stop for a service or project
- **THEN** the CLI prints the stop plan without sending a termination signal.

#### Scenario: CLI executes a confirmed stop
- **WHEN** the user executes a CLI stop command with explicit confirmation
- **THEN** the CLI delegates to the shared stop-control contract and reports verification results.

### Requirement: TUI service list
The TUI SHALL provide a keyboard-oriented service list with refresh, filter, detail inspection, selection, single stop, bulk stop, and force-stop entry points.

#### Scenario: User filters services by project
- **WHEN** the user enters a project-name filter in the TUI
- **THEN** the TUI displays matching services without changing the underlying inventory state.

#### Scenario: User selects multiple services
- **WHEN** the user selects multiple eligible services in the TUI and requests stop
- **THEN** the TUI displays a combined stop plan before execution.

### Requirement: Raw-key full-screen TUI
The TUI SHALL use a raw-key full-screen terminal mode when running with terminal-attached stdin/stdout, and SHALL fall back to line-mode when raw terminal mode is unavailable.

#### Scenario: User starts TUI in a terminal
- **WHEN** the user starts the TUI from an interactive terminal
- **THEN** the TUI enters an alternate-screen raw-key interface with a persistent service list, focused row, visible selection state, and contextual detail or stop-plan modes.

#### Scenario: TUI is driven by a script
- **WHEN** stdin or stdout is not a terminal
- **THEN** the TUI uses line-mode command input so scripted verification can drive refresh, filter, detail, selection, and stop-plan workflows.

### Requirement: TUI detail view
The TUI SHALL expose service details including evidence, command line, cwd, process group, child processes when available, ports, project association, and stop eligibility.

#### Scenario: User opens a service detail
- **WHEN** the user opens a selected service in the TUI
- **THEN** the TUI shows the evidence used to classify and group that service.

### Requirement: TUI risk summary
The TUI SHALL summarize visible operation risk for the focused service or current selection without changing the shared inventory classification or stop-control behavior.

#### Scenario: User focuses a service
- **WHEN** no services are selected and the user focuses a service
- **THEN** the TUI shows a focus summary including eligible target count, expected port count, risk bucket, project, and warnings when available.

#### Scenario: User selects several services
- **WHEN** the user selects multiple services
- **THEN** the TUI shows a selection summary with counts for `safe`, `review`, `blocked`, and `unknown` risk buckets before the user opens or confirms a stop plan.

### Requirement: Web project dashboard
The Web console SHALL provide a project-oriented dashboard showing project identity, running service count, OpenSpec summary, and metadata-source summary.

#### Scenario: Project has running services and OpenSpec changes
- **WHEN** a project has running services and active OpenSpec changes
- **THEN** the Web dashboard displays both runtime and OpenSpec summaries for that project.

### Requirement: Web runtime controls
The Web console SHALL expose stop actions only through authenticated local requests that use the shared stop-plan flow.

#### Scenario: Browser requests stop without token
- **WHEN** a Web request attempts a destructive action without the required runtime token
- **THEN** the Web console rejects the request and does not execute a stop action.

#### Scenario: Browser confirms a valid stop plan
- **WHEN** a Web request includes a valid token and confirms a current stop plan
- **THEN** the Web console delegates execution to the shared stop-control contract.

