## 1. Shared Explanation Model

- [x] 1.1 Add surface-neutral explanation model types for service summaries, evidence cues, action hints, and cue severity.
- [x] 1.2 Add JSON tags and backward-compatible defaults so existing service JSON keeps raw evidence while exposing explanations.
- [x] 1.3 Add unit tests for model serialization of supports, cautions, impact, recovery, actions, and raw evidence count.

## 2. Explanation Builder

- [x] 2.1 Implement a core explanation builder that derives cues from existing `ServiceRecord` fields and raw evidence.
- [x] 2.2 Derive support cues for project association, listening ports, local/dev ports, runtime/framework, and launch intent.
- [x] 2.3 Derive caution cues for missing process metadata, missing or weak process group boundary, generic commands, unavailable recovery, unknown classification, and protected/self status.
- [x] 2.4 Derive impact cues for target PID/PGID/process scope, expected released ports, and project scope when available.
- [x] 2.5 Derive recovery cues for available restart command and explicit unavailable-recovery reasons.
- [x] 2.6 Rank and cap default cues per category to preserve a lightweight operator view.
- [x] 2.7 Add builder unit tests covering high-confidence dev service, generic-node service, protected command, missing metadata, unavailable recovery, and many-evidence bounded output.

## 3. Inventory Integration

- [x] 3.1 Attach or compute service explanations during inventory snapshot construction.
- [x] 3.2 Record protected-listener rationale for known protected commands, system paths, application paths, root/system ownership, and self-protection.
- [x] 3.3 Record explicit missing-evidence context for unavailable process metadata, process group, launch intent, project association, and recovery.
- [x] 3.4 Update inventory tests to assert explanation cues alongside existing classification and raw evidence behavior.

## 4. Stop Plan Alignment

- [x] 4.1 Add explanation cues to stop-plan targets or stop-plan rendering data without changing stop execution behavior.
- [x] 4.2 Surface PID-only fallback, process-group targeting, expected released ports, project scope, warnings, and recovery state as plan-aligned cues.
- [x] 4.3 Update stop-control tests to assert stop-boundary and impact explanations for PID and process-group plans.

## 5. TUI Inspect Presentation

- [x] 5.1 Extend the TUI inspect view model to consume service explanations instead of flattening raw evidence as the primary content.
- [x] 5.2 Render bounded `WHY`, `ATTENTION`, `IMPACT`, `RECOVERY`, and `ACTION` sections in `INSPECT`.
- [x] 5.3 Keep raw evidence reachable through existing detail mode and avoid duplicating the full raw evidence list in primary inspect.
- [x] 5.4 Preserve selection summaries while adding notable cautions for selected services.
- [x] 5.5 Add renderer tests for concise operator cues, raw evidence route text, bounded cue counts, protected-listener rationale, and selection cautions.

## 6. CLI And Structured Output

- [x] 6.1 Update human-readable CLI detail output to show explanation summary before raw evidence.
- [x] 6.2 Preserve raw evidence in CLI detail output and structured JSON.
- [x] 6.3 Add output tests for explanation-first detail rendering and JSON compatibility.

## 7. Documentation And Verification

- [x] 7.1 Update README guidance for `INSPECT` so users understand operator cues versus raw evidence.
- [x] 7.2 Run `openspec validate explain-service-evidence`.
- [x] 7.3 Run `go test ./...`.
- [x] 7.4 Run `bash scripts/verify-local.sh`.
- [x] 7.5 Manually smoke the TUI on a real snapshot and verify `INSPECT` reads as quick assistance, not a raw evidence dump.
