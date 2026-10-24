## ADDED Requirements

### Requirement: Explanation-Ready Inventory Records
The inventory SHALL provide enough structured evidence context for higher-level explanations without forcing surfaces to infer user-facing meaning from raw evidence alone.

#### Scenario: Inventory includes explanation source material
- **WHEN** the inventory emits a service record
- **THEN** the record contains or can derive cues for service identity, development relevance, protected status, missing evidence, stop-boundary quality, and recovery availability.

#### Scenario: Missing evidence is explicit
- **WHEN** process metadata, process group, launch intent, project association, or recovery information cannot be determined
- **THEN** the inventory records the absence or limitation explicitly enough for a surface to present it as a caution cue.

### Requirement: Protected Listener Rationale
The inventory SHALL expose concise rationale for protected or excluded listeners.

#### Scenario: Listener matches known protected command
- **WHEN** a listener is classified as protected because its command matches a known protected command
- **THEN** the inventory records a reason that can be shown to the user without inspecting classifier internals.

#### Scenario: Listener is protected by ownership or path
- **WHEN** a listener is classified as protected because of system ownership, root ownership, application path, system path, or self-protection
- **THEN** the inventory records the reason as a user-facing caution or block cue.

### Requirement: Recovery Explanation Source
The inventory SHALL explain recovery availability as a concise cue source.

#### Scenario: Recovery command is inferred
- **WHEN** a safe restart command can be inferred from launch intent and working directory evidence
- **THEN** the inventory provides enough context to explain the recovery command and its source.

#### Scenario: Recovery command is unavailable
- **WHEN** a safe restart command cannot be inferred
- **THEN** the inventory records the reason so the user can understand the limitation without reading raw evidence.
