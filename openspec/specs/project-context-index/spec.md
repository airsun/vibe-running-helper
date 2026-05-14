# project-context-index Specification

## Purpose
TBD - created by archiving change define-runtime-project-console. Update Purpose after archive.
## Requirements
### Requirement: Project discovery
The system SHALL discover local coding projects from configured roots using repository markers, OpenSpec folders, and known agent metadata folders.

#### Scenario: Git project under workspace root
- **WHEN** a directory under a configured root contains `.git`
- **THEN** the project index includes that directory as a project.

#### Scenario: OpenSpec-only project
- **WHEN** a directory contains `openspec` but no readable `.git`
- **THEN** the project index includes that directory as a project with repository metadata marked unavailable.

### Requirement: Workspace grouping
The system SHALL group projects by their configured workspace root or nearest meaningful parent folder.

#### Scenario: Projects under vibe-tech
- **WHEN** multiple projects live under `/Users/gunegg/Works/vibe-tech`
- **THEN** the project index groups them under the `vibe-tech` workspace group.

### Requirement: Runtime attachment
The system SHALL attach discovered runtime services to project records when the service inventory resolves the same project root.

#### Scenario: Running service belongs to a project
- **WHEN** a service is associated with `/Users/gunegg/Works/vibe-me/dan-linkview`
- **THEN** the project record for `dan-linkview` lists that service in its runtime summary.

### Requirement: OpenSpec summary
The system SHALL summarize OpenSpec state for each project that contains an `openspec` folder, including active changes, specs, and archived changes when available.

#### Scenario: Project has active OpenSpec changes
- **WHEN** a project contains `openspec/changes` with active change folders
- **THEN** the project index reports those active change names.

#### Scenario: Project has no OpenSpec folder
- **WHEN** a project does not contain `openspec`
- **THEN** the project index marks OpenSpec state as unavailable.

### Requirement: Agent metadata summary
The system SHALL summarize available `.claude` and `.codex` metadata folders without assuming that they contain live session transcripts.

#### Scenario: Project has Claude and Codex folders
- **WHEN** a project contains `.claude` and `.codex`
- **THEN** the project index reports those metadata sources as available.

#### Scenario: Session source is unknown
- **WHEN** no supported live-session source is available for a project
- **THEN** the project index marks session state as unknown instead of inventing a status.

### Requirement: Project detail model
The system SHALL expose a project detail model containing identity, path, workspace group, repository state when available, runtime summary, OpenSpec summary, and metadata-source summary.

#### Scenario: Web console opens a project
- **WHEN** the Web console requests a project detail view
- **THEN** the system returns the project identity, path, runtime services, OpenSpec summary, and metadata-source summary from the shared project index.

