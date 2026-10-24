## Context

The current inventory model already records typed raw evidence (`fact`, `correlated_fact`, `inference`, `hint`, `warning`) and exposes classification, confidence, stop eligibility, process data, ports, project association, launch intent, warnings, and recovery hints. The TUI `INSPECT` panel currently turns that into a mostly linear evidence list.

That is technically honest, but it does not match the primary user need. The tool is a local development helper: users want a quick, practical understanding of "what is this?", "why is it here?", "what should I watch before stopping it?", and "what do I do next?". They should be able to drill into raw evidence, but the default surface should feel like an operator cue panel, not a forensic report.

The change crosses inventory, stop planning, TUI, CLI, and future Web surfaces, so the explanation contract belongs in shared core rather than inside TUI rendering.

```text
raw evidence + service facts
          │
          ▼
shared explanation summary
          │
   ┌──────┼─────────────┐
   ▼      ▼             ▼
  TUI    CLI        future Web
```

## Goals / Non-Goals

**Goals:**

- Add a shared explanation summary for services that is derived from existing service records and evidence.
- Present concise supports, cautions, impact notes, recovery notes, and action hints.
- Keep default explanations bounded and high-signal.
- Make missing or weak evidence visible, especially generic commands, unavailable process metadata, weak stop boundaries, protected rationale, and unavailable recovery.
- Let `INSPECT` lead with operator cues while preserving access to raw evidence through detail flows.
- Keep existing stop-plan preview and confirmation semantics authoritative for destructive actions.

**Non-Goals:**

- Do not build a forensic evidence analyzer.
- Do not require users to understand classifier scoring internals.
- Do not replace the raw evidence list.
- Do not change stop eligibility or execution safety as part of the first implementation.
- Do not introduce external dependencies.
- Do not make TUI-specific explanation types that Web or CLI cannot reuse.

## Decisions

### 1. Add a Shared Explanation Summary

Introduce an explanation summary in the core model, conceptually shaped like:

```go
type ServiceExplanation struct {
    Summary     string
    Supports    []EvidenceCue
    Cautions    []EvidenceCue
    Impact      []EvidenceCue
    Recovery    []EvidenceCue
    Actions     []ActionCue
    RawCount    int
}

type EvidenceCue struct {
    Kind       string // support, caution, impact, recovery
    Severity   string // info, review, blocked
    Label      string
    Detail     string
    SourceKeys []string
}
```

The exact field names can change during implementation, but the contract should stay surface-neutral: no ANSI, no keyboard labels as the only action identity, no TUI layout assumptions.

Rationale: surfaces should not individually reverse-engineer meaning from low-level evidence. A shared summary gives TUI, CLI, and future Web one consistent explanation layer.

Alternative considered: render better raw evidence directly in TUI. Rejected because it would make TUI smarter than CLI/Web and would not solve structured output or future reuse.

### 2. Derive First, Refactor Classifier Later

The first implementation should derive explanations from existing `ServiceRecord` fields, raw `EvidenceItem`s, warnings, recovery hints, and stop-plan target shape. It should not require rewriting `classify()` into a fully scored rationale engine.

Useful first-pass derivations:

- support: project root present
- support: listening port observed
- support: local bind address or known dev port
- support: runtime/framework/launch intent inferred
- caution: process metadata partially unavailable
- caution: PGID missing or stop plan targets PID only
- caution: command or launch intent is generic
- caution: recovery unavailable
- caution: protected/self/system/root/application rationale
- impact: expected released ports
- impact: target PID/PGID/process scope
- recovery: restart command or unavailable reason

Rationale: this keeps the first change small and useful. Once the UI proves the cue language, classifier scoring can later emit richer rationale if needed.

Alternative considered: redesign evidence and classification scoring first. Rejected for now because it risks overbuilding before the operator experience is proven.

### 3. Bound the Default Cue Set

Default surfaces should not show every possible cue. The explanation builder should rank and cap cues per category.

Initial guidance:

- supports: show up to 3
- cautions: show up to 3, prefer higher severity
- impact: show up to 2
- recovery: show 1 available/unavailable cue
- actions: show 1-3 next actions

Rationale: bounded output keeps `INSPECT` readable and honors the "quick local helper" nature of the tool.

Alternative considered: let each surface decide all ranking. Rejected because it would cause inconsistent meaning and repeated logic.

### 4. Separate Development Relevance From Stop Safety

Explanations should avoid implying that high development confidence means no stop risk. The summary should distinguish:

```text
looks relevant because...
needs attention because...
stop affects...
recovery is...
```

Example:

```text
REVIEW · likely dev service
supports: cwd inside project, listens on 127.0.0.1:4173, runtime node
cautions: process group unavailable, launch command is generic, recovery unavailable
action: preview stop plan
```

Rationale: this matches observed real-world cases where a service is clearly project-related but stop boundaries are weak due sandboxed or missing process metadata.

Alternative considered: fold stop safety into `Confidence`. Rejected because development identity and stop boundary are different questions.

### 5. Keep Raw Evidence As Detail, Not Primary Inspect

TUI `INSPECT` should use explanation categories as its default content. Raw evidence remains accessible via detail mode (`d`/enter) and structured JSON.

Proposed inspect shape:

```text
INSPECT · focus

ops-console / 4173
REVIEW · likely dev service

WHY
  + cwd inside notifier-channel-hub
  + listens on 127.0.0.1:4173
  + runtime node

ATTENTION
  ! process group unavailable
  ! recovery command unknown

IMPACT
  target pid 30833
  release 127.0.0.1:4173

ACTION
  p preview stop plan · d raw evidence
```

Rationale: this makes the right panel useful at a glance without hiding the deeper evidence path.

Alternative considered: add tabs inside `INSPECT` for raw evidence. Keep as a later option; first pass can simply make detail mode the raw evidence path.

### 6. Align Stop Plan Explanations

Stop plans should use the same cue language where possible. If a plan targets PID because PGID is unavailable, or recovery is unavailable, that limitation should appear as a caution in both inspect and plan contexts.

Rationale: users should not see one story in inspect and a different story in plan preview.

Alternative considered: leave stop plans as warning strings. Rejected because plan warnings are already action-critical and benefit from the same structure.

## Risks / Trade-offs

- [Risk] Explanation cues could become another layer of vague labels. → Mitigation: every cue should map to concrete service fields or evidence keys, and raw evidence remains available.
- [Risk] The model could drift into over-analysis. → Mitigation: cap default cues and keep the language operator-focused.
- [Risk] Surfaces may want different wording. → Mitigation: shared model stores cue semantics and concise default labels; each surface may format within those boundaries.
- [Risk] Existing JSON consumers may be surprised by additional fields. → Mitigation: add fields in a backward-compatible way and avoid removing raw evidence fields.
- [Risk] First-pass derivation may miss nuanced classifier rationale. → Mitigation: explicitly treat this as a derivation layer; later changes can enrich classifier internals without changing the surface contract.

## Migration Plan

1. Add explanation model types in shared model code.
2. Add an explanation builder that derives cues from existing `ServiceRecord` data and raw evidence.
3. Attach or compute explanations for inventory service records.
4. Extend stop-plan target or plan output with aligned explanation cues where useful.
5. Update TUI inspect view model and rendering to show explanation cues first.
6. Update CLI detail output to show explanation summary before raw evidence.
7. Preserve raw evidence in JSON and detail views.

Rollback is straightforward: surfaces can ignore the new explanation fields and continue rendering existing raw evidence and warning fields.

## Open Questions

- Should explanations be stored on `ServiceRecord`, computed lazily by surfaces from core helpers, or both?
- Should action hints be semantic only (`preview-stop`, `open-detail`) with each surface mapping to keys/buttons?
- How much wording belongs in the core model versus each surface?
- Should unavailable recovery be represented as a recovery cue even when no `RecoveryHint` exists, or should inventory always create an unavailable `RecoveryHint`?
