# safe-service-control Specification

## Purpose
TBD - created by archiving change define-runtime-project-console. Update Purpose after archive.
## Requirements
### Requirement: Stop plan generation
The system SHALL generate a stop plan before executing any stop action, showing target services, PIDs, process groups, commands, ports, project roots, signal, and safety warnings.

#### Scenario: User stops a Vite service
- **WHEN** the user requests to stop a Vite service
- **THEN** the system presents a stop plan that identifies the Vite PID, its process group, associated port, and project root before execution.

### Requirement: Stop impact evidence
The system SHALL include impact evidence in every stop plan, including expected released ports, target processes, process group scope, warnings, and recovery hints when available.

#### Scenario: Stop plan shows impact and recovery
- **WHEN** the user previews a stop plan for a development service with known launch intent
- **THEN** the plan shows the ports expected to release, the process group to terminate, the process tree summary, and the inferred recovery command.

#### Scenario: Stop plan lacks recovery evidence
- **WHEN** the system cannot infer a recovery command for a selected service
- **THEN** the stop plan explicitly marks recovery as unavailable.

### Requirement: Stop plan freshness validation
The system SHALL validate that a stop plan still matches current process evidence before execution.

#### Scenario: PID is reused before confirmation
- **WHEN** a stop plan is created for one service and the planned PID is later reused by a different command or project before confirmation
- **THEN** the system refuses to execute the stale plan and requires a fresh plan.

#### Scenario: Process evidence still matches
- **WHEN** the user confirms a stop plan and the current PID, process group, project root, and command fingerprint still match the plan
- **THEN** the system allows execution to proceed.

### Requirement: Default graceful stop
The system SHALL use a graceful termination signal before any forceful termination for eligible development services.

#### Scenario: Graceful stop releases the port
- **WHEN** the user confirms a stop plan for a development service
- **THEN** the system sends the graceful signal to the planned target and verifies that the service port is released.

### Requirement: Process-group stop boundary
The system SHALL target the process group by default when the selected service has a confident development classification and a process group tied to the service.

#### Scenario: npm parent launches port-owning child
- **WHEN** an `npm run dev` process group contains a child that owns the listening port
- **THEN** the stop plan targets the process group rather than only the child PID.

#### Scenario: Process group is too broad
- **WHEN** the selected service's process group contains unrelated or low-confidence processes
- **THEN** the stop plan flags the group as broad and requires explicit confirmation before execution.

### Requirement: Force stop confirmation
The system SHALL require explicit confirmation before sending a forceful termination signal.

#### Scenario: Graceful stop fails
- **WHEN** a graceful stop has completed and the target service is still running
- **THEN** the system offers a force stop option with a new stop plan.

### Requirement: Bulk stop guardrails
The system SHALL exclude protected services and self-protected process groups from default bulk stop operations.

#### Scenario: User stops all services in a project
- **WHEN** the user requests a project-level stop
- **THEN** the system includes development services associated with that project and excludes protected or unknown services unless explicitly selected.

#### Scenario: User stops all stale services
- **WHEN** the user requests a bulk stop by age
- **THEN** the system includes only eligible development services matching the age filter.

### Requirement: Self-protection
The system SHALL refuse to stop the runtime-helper tool's own process group through normal stop operations.

#### Scenario: Current Web console appears in inventory
- **WHEN** the Web console process itself appears as a listening service
- **THEN** the stop plan marks it as self-protected and refuses execution.

### Requirement: Post-stop verification
The system SHALL rescan after a stop operation and report whether each planned service stopped, remained running, or became unknown.

#### Scenario: Port remains occupied after stop
- **WHEN** a stop operation completes but the original port is still listening
- **THEN** the system reports the service as still running or replaced and shows the current owner evidence.

