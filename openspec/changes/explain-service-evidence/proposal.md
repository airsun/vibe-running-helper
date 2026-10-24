## Why

The tool now finds and controls local development services, but the evidence shown to users is still mostly raw material: facts, correlations, inferences, and warnings appear as a flat list. Users need fast, useful confidence for local development decisions, not a forensic evidence review.

This change turns raw service evidence into concise operator explanations: what the service likely is, why it appears in the service list, what needs attention before stopping it, and what action is suggested next.

## What Changes

- Add a shared service evidence explanation layer that translates raw evidence into lightweight decision cues.
- Keep raw evidence available for detail/debug workflows, but make the primary TUI inspect view summarize the most useful supports, cautions, impact, and recovery state.
- Separate "looks like a development service" from "safe to stop without review" so weak stop boundaries, generic commands, missing process metadata, and unavailable recovery are visible as attention cues.
- Make protected and excluded listeners easier to understand by exposing concise reasons such as known protected command, system path, root/system owner, application process, or self-protection.
- Favor a small number of high-signal cues over exhaustive evidence display: the default user experience should be quick, practical, and legible.
- Preserve existing stop-plan safety behavior; this change explains decisions and highlights cautions, but does not bypass plan preview or confirmation.

## Capabilities

### New Capabilities

- `service-evidence-explanations`: Shared decision-explanation model for turning raw service evidence into concise supports, cautions, impact notes, recovery notes, and action hints.

### Modified Capabilities

- `runtime-service-inventory`: Inventory SHALL provide enough structured explanation data to connect service identity, classification, protected status, missing evidence, and recovery availability to user-facing cues.
- `safe-service-control`: Stop planning SHALL surface stop-boundary, impact, recovery, and stale/missing-evidence cautions in a way that aligns with the shared explanation model.
- `tui-information-architecture`: `INSPECT` SHALL prioritize fast operator understanding over raw evidence dumps, while keeping raw evidence reachable through detail flows.
- `console-surfaces`: CLI/TUI/Web surfaces SHALL remain backed by the same shared evidence and explanation contracts, while allowing each surface to choose an appropriate level of detail.

## Impact

- Affected core model: service records, evidence representation, explanation summaries, classification/stop rationale.
- Affected inventory code: evidence collection, classification rationale, protected-listener rationale, missing-evidence notes, recovery explanation.
- Affected stop-control code: stop-plan warnings and impact explanations.
- Affected TUI code: inspect view model and rendering for supports/cautions/action cues.
- Affected CLI/Web output: structured JSON may include explanation fields; human-readable detail output may show summaries before raw evidence.
- No destructive behavior changes are intended. Stop actions continue to require existing stop-plan and confirmation flows.
