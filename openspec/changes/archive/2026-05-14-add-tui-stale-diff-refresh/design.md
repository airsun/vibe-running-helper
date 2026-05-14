## Context

The current TUI renders a single `InventorySnapshot` captured at startup or after an explicit `r` refresh. Filtering, selection, detail, plan preview, and protected-listener review all transform the displayed rows from that snapshot, but they do not tell the user whether local services have changed since the snapshot was captured.

Full refresh currently goes through `inventory.Snapshot(cfg)`, which discovers projects, scans listening TCP sockets, enriches process and process-group metadata, classifies services, sorts rows, and produces a new authoritative snapshot. That path is correct for replacing the displayed services, stop-plan creation, and post-stop verification, but it is heavier than needed for simply noticing that the world may have changed.

This change should introduce refresh awareness without making the TUI feel unstable. A process console must tell the user when the current view is stale, but it must not unexpectedly move rows while the user is selecting, inspecting, previewing, or confirming a stop.

```text
current displayed snapshot
          │
          ├── UI age tick: update "N seconds old"
          │
          └── lightweight probe: compare listening-port evidence
                         │
                         ▼
                   stale/diff hint
                         │
              ┌──────────┴──────────┐
              ▼                     ▼
        user presses r       guarded auto-refresh
              │                     │
              └──────────┬──────────┘
                         ▼
              full inventory.Snapshot
                         │
                         ▼
              replace displayed snapshot
```

## Goals / Non-Goals

**Goals:**

- Show snapshot age in the TUI so users can tell how old the visible services are.
- Detect likely stale service data using a lightweight listening TCP probe.
- Summarize diff evidence as new, gone, changed, and affected counts.
- Keep `r` as the primary explicit refresh action and show feedback after it replaces the snapshot.
- Define guarded auto-refresh behavior that can replace the snapshot only when doing so will not disrupt the current workflow.
- Keep refresh state in global dashboard regions such as header/status/action feedback.
- Preserve stop-plan freshness validation and post-stop rescan as the execution safety boundary.
- Keep line-mode behavior simple; full refresh remains explicit there.

**Non-Goals:**

- Replace the authoritative `inventory.Snapshot` pipeline.
- Build a full diff inspector or historical timeline in this change.
- Make auto-refresh the default destructive-action safety mechanism.
- Refresh while the user is confirming, previewing a plan, entering a filter, or managing a non-empty selection.
- Change CLI list/detail/stop semantics.
- Change Web refresh behavior.

## Decisions

### Decision: Split refresh awareness into probe and refresh paths

The TUI should use two separate paths:

- **Probe path:** lightweight, periodic, read-only detection that checks listening TCP ownership and updates refresh state.
- **Refresh path:** explicit or safely-triggered full `inventory.Snapshot(cfg)` that replaces `app.snap`.

This avoids turning a background freshness check into a full project/process classification cycle.

```text
scanner.ListenTCP()
       │
       ▼
ProbeSnapshot
       │ compare with current app.snap ports
       ▼
RefreshDiff
```

Alternatives considered:

- Run `inventory.Snapshot` every few seconds: simpler to reason about, but expensive and visually disruptive if it replaces rows.
- Only show elapsed time without stale detection: useful but insufficient; a 5-second-old snapshot may already be stale after a dev server restart.
- Depend on OS event streams: potentially efficient, but platform-specific and unnecessary for the first implementation.

### Decision: Diff by ports first, not service IDs

`ServiceRecord.ID` intentionally includes strict execution identity such as PID, process group, command, project root, and primary port. That is good for stop-plan freshness, but too strict for UI stale hints. If the same dev server restarts on the same port with a new PID, a service-ID diff would report one gone service and one new service, while the user needs to understand that the visible row likely changed owner.

The stale-diff layer should use a presentation-oriented key:

```text
PortKey = protocol + bind + port
OwnerKey = pid + command fingerprint
```

Diff classification:

- `new`: a probed `PortKey` does not exist in the displayed snapshot.
- `gone`: a displayed snapshot `PortKey` does not exist in the probe.
- `changed`: the same `PortKey` exists, but PID or command fingerprint changed.
- `affected`: current focus or selected services contain ports that are gone or changed.

The UI summary should prefer compact language such as:

```text
stale +2 -1 ~1
```

where `+` means new, `-` means gone, and `~` means changed owner.

Alternatives considered:

- Diff by `ServiceRecord.ID`: safe but produces noisy restarted-service output.
- Diff by project or launch intent first: closer to user intent, but requires heavier enrichment than a probe should do.
- Diff only by port number: too coarse when bind/protocol differ.

### Decision: Keep full snapshot replacement explicit by default

Manual `r` refresh should remain the default replacement mechanism. The background probe should only update refresh state and stale hints unless guarded auto-refresh is enabled and safe.

After manual refresh, the TUI should be able to show a short result summary:

```text
refreshed: +1 new, -0 gone, ~1 changed
```

The summary compares the previous displayed snapshot with the new authoritative snapshot, not just the last probe. This keeps user feedback aligned with the actual row replacement.

Alternatives considered:

- Automatically replace whenever probe detects a change: fast, but can move rows underneath the user's cursor.
- Add a second key for refresh-with-diff: unnecessary at this stage; `r` should stay the obvious action.

### Decision: Model refresh state explicitly in the TUI app

The full-screen TUI should gain a small refresh-state model rather than storing stale details in free-form status messages.

Suggested shape:

```text
RefreshState
  Mode: manual | hint | auto
  Status: fresh | old | probing | stale | refreshing | error
  LastScanAt
  LastProbeAt
  Diff: New, Gone, Changed, Affected
  AutoPausedReason
  Message
```

The dashboard view model should turn this into header/status/action strings. Domain models should remain unchanged unless a small internal probe type is needed.

Alternatives considered:

- Reuse `state.message`: too transient and not structured enough for age, stale, auto-pause, and refresh-result display.
- Add refresh fields directly to `InventorySnapshot`: freshness is TUI presentation state, not part of the authoritative snapshot.

### Decision: Use Bubble Tea commands for age ticks and probes

The full-screen Bubble Tea model should schedule recurring commands:

- age tick: frequent, cheap, updates "N seconds old" rendering.
- probe tick: less frequent, runs the lightweight probe and returns a diff result.

The probe command should not run concurrently with another probe or full refresh. Refreshing should suppress or ignore stale probe results from an older baseline snapshot.

```text
Init
 ├── request window size
 ├── age tick
 └── probe tick

Update(ageTickMsg)
 └── update current time, schedule next age tick

Update(probeTickMsg)
 └── if allowed, run probe command

Update(probeResultMsg)
 └── update RefreshState, schedule next probe tick

Update(refreshResultMsg)
 └── replace app.snap, prune selection, reset freshness baseline
```

Alternatives considered:

- Probe synchronously during rendering: rendering must stay pure and fast.
- Use goroutines outside Bubble Tea: harder to test and easier to race with model updates.

### Decision: Guard auto-refresh with workflow safety gates

Auto-refresh should be treated as an optional mode or future toggle. When enabled, it may replace the displayed snapshot only if the current UI state is safe:

```text
safe to auto-replace when:
  mode == list
  selection is empty
  filter is empty
  no plan or confirmation is active
  user has not just moved focus
  diff does not affect the focused row
  no refresh/probe is currently in flight
```

If these conditions are not met, the TUI should keep the stale hint visible:

```text
auto paused by selection · stale +1 -0 ~1 · r refresh
```

Alternatives considered:

- Disable auto-refresh entirely: safest, but does not define a path for users who want live dashboards.
- Auto-refresh on a timer regardless of state: simple, but violates the user's spatial and operational context.

### Decision: Place freshness in global dashboard chrome

Freshness describes the whole displayed snapshot, not the focused service. It should appear in the header or bottom status line, while Inspect remains focused on evidence for the current service or selection.

Examples:

```text
root /Works · scan 10:42:18 · 43s old · stale +2 -1 ~1
```

```text
changes detected · r refresh · auto paused by selection
```

Alternatives considered:

- Put stale state in Inspect: mixes global snapshot validity with service evidence.
- Put stale state only in help: too hidden for a trust signal.

## Risks / Trade-offs

- Lightweight probe may not capture project-level meaning -> Use it only for stale hints; full refresh remains authoritative.
- Port-based diff can over-report changes for multi-port services -> Aggregate affected counts per visible service where possible and keep first implementation compact.
- Background probe can add terminal latency if it blocks -> Run probe as a Bubble Tea command, avoid concurrent probes, and keep probe scope to listening TCP evidence.
- Auto-refresh can still surprise users -> Default to manual/hint behavior and require safety gates before any automatic replacement.
- Probe results can race with manual refresh -> Include baseline snapshot identity or scan time in probe results and ignore stale results after replacement.
- Extra header/status text can clutter the dashboard -> Keep labels compact and prefer `fresh`, `old`, `stale +N -N ~N`, and explicit `r refresh` prompts.

## Migration Plan

1. Add internal refresh-state and diff-summary types for the TUI.
2. Add probe snapshot/key helpers derived from listening TCP evidence.
3. Add pure diff functions and tests for new, gone, changed, and affected focus/selection cases.
4. Add Bubble Tea age tick and render snapshot age in the dashboard view model.
5. Add probe tick/result handling that updates stale hints without replacing `app.snap`.
6. Update manual `r` refresh to produce a refresh-result summary and reset freshness state.
7. Add guarded auto-refresh mode/state, but keep default behavior manual or hint-first.
8. Update README and verification tests for freshness display, stale hints, and refresh feedback.

Rollback strategy:

- Keep manual `r` refresh as the fallback behavior.
- If probing is noisy or slow, disable probe scheduling while retaining age display.
- If auto-refresh is confusing, leave the mode hidden or disabled without removing stale hints.

## Open Questions

- Should the first implementation expose auto-refresh through a CLI flag, a TUI key toggle, or keep it designed but disabled?
- What probe interval is the right default: 5 seconds, 10 seconds, or configurable?
- Should age display use exact seconds, coarse buckets, or both depending on terminal width?
- Should line-mode gain a stale concept later, or remain explicit-refresh only?
