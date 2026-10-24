## ADDED Requirements

### Requirement: Surface Evidence Explanation Levels
CLI, TUI, and Web surfaces SHALL consume the shared explanation contract while choosing a level of detail appropriate to each surface.

#### Scenario: TUI shows concise operator cues
- **WHEN** the TUI displays a focused service in the primary dashboard
- **THEN** it shows concise supports, cautions, impact notes, recovery status, and next action hints rather than the full raw evidence list by default.

#### Scenario: CLI detail shows summary before raw evidence
- **WHEN** the CLI prints human-readable service detail
- **THEN** it can show explanation summary cues before raw evidence so the user gets a quick operational understanding first.

#### Scenario: Structured output preserves raw and explained data
- **WHEN** a surface emits structured JSON for services or details
- **THEN** it includes enough raw evidence and explanation data for downstream tools to choose their own presentation.

#### Scenario: Web can reuse explanations later
- **WHEN** the Web console presents project or runtime service detail
- **THEN** it can reuse the same explanation contract without depending on TUI-specific rendering behavior.
