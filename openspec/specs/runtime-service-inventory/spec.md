# runtime-service-inventory Specification

## Purpose
TBD - created by archiving change define-runtime-project-console. Update Purpose after archive.
## Requirements
### Requirement: Listening service discovery
The system SHALL discover local TCP listening services and expose their port, bind address, owning PID, command name, and owning user when available.

#### Scenario: Node service listens on a local port
- **WHEN** a Node process listens on `127.0.0.1:5173`
- **THEN** the inventory includes a service candidate with port `5173`, bind address `127.0.0.1`, and the owning PID.

#### Scenario: Process metadata is partially unavailable
- **WHEN** the scanner cannot read a metadata field for a listener
- **THEN** the inventory still includes the listener and marks the missing field as unavailable instead of fabricating a value.

### Requirement: Process enrichment
The system SHALL enrich each service candidate with process metadata including parent PID, process group ID, elapsed time, command line, and current working directory when available.

#### Scenario: Listener belongs to an npm child process
- **WHEN** a `vite` child process owns a listening port and belongs to an `npm run dev` process group
- **THEN** the inventory records both the listening PID and its process group ID.

### Requirement: Project association
The system SHALL associate service candidates with a project root when the candidate's working directory or command path is inside a discovered project.

#### Scenario: Service cwd is inside a repository
- **WHEN** a listening process has cwd `/Users/gunegg/Works/vibe-tech/example/web`
- **THEN** the inventory associates the service with the nearest project root under `/Users/gunegg/Works/vibe-tech/example`.

#### Scenario: No project root can be resolved
- **WHEN** a listener has no cwd or command path under a discovered project
- **THEN** the inventory marks the project association as unknown.

### Requirement: Development service classification
The system SHALL classify each service candidate as `development`, `protected`, or `unknown` with evidence and confidence.

#### Scenario: High-confidence development service
- **WHEN** a listener is owned by the current user, has cwd inside a project root, and matches development server command evidence
- **THEN** the inventory classifies it as `development` and records the matching evidence.

#### Scenario: Protected desktop application listener
- **WHEN** a listener is an application process under `/Applications` with no project-root evidence
- **THEN** the inventory classifies it as `protected` unless explicitly overridden by configuration.

### Requirement: Evidence model
The system SHALL expose typed evidence items that support service identity, classification, grouping, and stop decisions.

#### Scenario: Inventory reports evidence for a classified service
- **WHEN** the inventory classifies a service as `development`
- **THEN** the service record includes evidence items with kind, source, key, value, confidence, and explanation fields.

#### Scenario: Evidence distinguishes facts from inferences
- **WHEN** a service has an observed listening PID and an inferred framework
- **THEN** the listening PID is represented as a fact and the framework is represented as an inference.

### Requirement: Human-readable service identity
The system SHALL generate a human-readable service identity from project, relative working directory, launch intent, framework or runtime, and primary port when evidence is available.

#### Scenario: npm Vite service in a subproject
- **WHEN** a Vite service is launched by `npm run dev` inside a project subdirectory and listens on port `4174`
- **THEN** the service identity includes the project name, relative subdirectory, npm script intent, Vite framework, and port.

#### Scenario: Identity evidence is incomplete
- **WHEN** project or launch-intent evidence is unavailable
- **THEN** the service identity falls back to available facts such as command name, PID, and port without fabricating missing context.

### Requirement: Launch intent correlation
The system SHALL correlate process command lines, parent chains, process groups, and project manifests to infer launch intent when possible.

#### Scenario: npm script can be inferred
- **WHEN** a service process belongs to a parent command `npm run dev` and the project manifest contains a matching `dev` script
- **THEN** the inventory records the launch intent as the matching npm script.

#### Scenario: make target launches npm service
- **WHEN** a process group contains a `make` parent that launches an npm development server
- **THEN** the inventory records both the make target evidence and the npm child evidence when available.

### Requirement: Recovery hint
The system SHALL provide a recovery hint when it can infer a safe restart command from cwd, launch intent, and manifest evidence.

#### Scenario: Recovery command inferred from npm script
- **WHEN** a service was launched from a project directory with `npm run dev`
- **THEN** the inventory includes a recovery hint containing the working directory and the npm command.

#### Scenario: Recovery command cannot be inferred
- **WHEN** the scanner lacks enough launch-intent evidence to infer a restart command
- **THEN** the inventory marks the recovery hint as unavailable.

### Requirement: Service grouping
The system SHALL group related process candidates into service records using project root, process group, command evidence, and listening ports.

#### Scenario: One process group exposes one port
- **WHEN** a project process group contains a single port-listening child
- **THEN** the inventory presents one service record with the process group and port.

#### Scenario: One project has multiple services
- **WHEN** one project has separate API and Web process groups listening on different ports
- **THEN** the inventory presents separate service records under the same project.

### Requirement: Inventory refresh
The system SHALL provide an explicit refresh operation that rescans OS and filesystem evidence and returns a current snapshot.

#### Scenario: Service exits between scans
- **WHEN** a service is present in one snapshot and exits before the next refresh
- **THEN** the next snapshot no longer reports the service as running.

