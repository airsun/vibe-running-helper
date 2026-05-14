## Context

The project starts from an empty implementation but a clear local operating problem: many coding projects run local services at the same time, and those services are launched through different command stacks such as direct Node CLIs, `npm run dev`, `pnpm`, `make`, `tsx`, `vite`, `python -m http.server`, Go servers, Java containers, and custom scripts.

The local machine already has many repositories under `/Users/gunegg/Works`, with OpenSpec folders, `.claude` metadata, and `.codex` metadata distributed across projects. This makes the tool useful in two time scales:

- TUI: immediate runtime control for listing, inspecting, selecting, and stopping current development services from a local executable.
- Web: a broader project console for browsing runtime state, OpenSpec state, and session-adjacent context over time.

The core design constraint is that a visible service is not always a single process. A port-listening child can belong to a command chain such as `make -> sh -> npm -> vite`, so the system must model service groups and stop plans instead of only exposing raw PIDs.

## Goals / Non-Goals

**Goals:**

- Build one shared runtime/project core used by both TUI and Web.
- Package the first-class local operator as an executable, with TUI and CLI commands using the same core.
- Detect listening local development services and group them by project, service, process group, and ports.
- Distinguish likely development services from protected system or desktop-app listeners.
- Present service identity as an evidence chain that helps the user decide what a process is, why it is running, what stopping it affects, and how it can be recovered.
- Support safe single-service and bulk stop actions with explicit stop plans and post-action verification.
- Provide a fast TUI for current process management.
- Provide a local Web console that can evolve into centralized browsing for projects, OpenSpec artifacts, and session-adjacent metadata.

**Non-Goals:**

- Replace a full system task manager.
- Kill arbitrary system processes by default.
- Manage remote hosts or containers as first-class targets in the first version.
- Infer complete coding-session transcripts before stable local sources are identified.
- Implement restart orchestration, dependency graphs, or project build workflows in the first version.

## Decisions

### Decision: Use Go as the executable-first implementation stack

The first implementation should use Go as the primary stack. The tool is fundamentally a local operator for process and project state, and the TUI should be easy to run as a normal executable without requiring a Node project context. Go also fits the later Web console because it can serve a local HTTP interface and embed static Web assets in the same binary when needed.

The stack direction is:

- Go core packages for runtime inventory, project indexing, evidence modeling, and stop planning.
- Go TUI for the primary interactive workflow.
- Go CLI subcommands for structured list/detail/plan/stop operations that share the TUI core contracts.
- Go local Web server for the later project console, with Web assets embedded or served locally.

Alternatives considered:

- TypeScript/Node: strong Web and ecosystem fit, but weaker as the default executable-first TUI tool and more dependent on runtime/package context.
- Rust: strong executable and TUI fit, but higher implementation friction for rapid iteration in this project.
- Split Go for TUI and TypeScript for Web: possible later, but premature before the core model stabilizes.

### Decision: Use a shared core with two presentation surfaces

The system will expose discovery, classification, project indexing, and stop planning through a shared core. The TUI and Web surfaces must call the same core contracts instead of duplicating process logic.

```text
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ TUI          │     │ CLI          │     │ Web Console  │
└──────┬───────┘     └──────┬───────┘     └──────┬───────┘
       │                    │                    │
       └────────────────────┴──────────┬─────────┘
                                        ▼
                              ┌───────────────────┐
                              │ Runtime Core       │
                              │ Project Index      │
                              │ Stop Planner       │
                              └─────────┬─────────┘
                                        ▼
                             ┌──────────────────────┐
                             │ OS and filesystem     │
                             │ lsof, ps, cwd, git    │
                             │ OpenSpec, metadata    │
                             └──────────────────────┘
```

Alternatives considered:

- TUI-only first: faster to ship, but it would hard-code a narrow model and make the later Web console a second product.
- Web-only first: better for browsing context, but weaker for immediate terminal-first process cleanup and creates self-management concerns earlier.
- Treat CLI as a third product surface: unnecessary. CLI should remain the executable's automation and debugging contract over the same core, while TUI remains the main human control surface.

### Decision: Grow TUI and CLI together before Web

The first apply milestone should reach a usable TUI quickly, while building CLI subcommands in parallel for verification, scripting, and structured output. This is acceptable because the safety risk is bounded to the local development environment, and both surfaces still route stop operations through the shared stop-plan contract.

Milestone shape:

1. Core read-only scanner, evidence model, and service identity.
2. CLI `list` and TUI read-only list/detail over the same snapshot.
3. CLI dry-run stop plan and TUI stop-plan preview.
4. CLI/TUI graceful stop execution with verification.
5. Web console read-only project dashboard.
6. Guarded Web stop actions.

The CLI should not bypass the TUI safety model. A CLI stop command must still create and confirm or explicitly accept a stop plan.

Alternatives considered:

- CLI first, then TUI: safer for debugging, but delays the user's primary workflow.
- TUI first with no CLI: faster visually, but harder to test, automate, and compare snapshots.

### Decision: Make the TUI a raw-key full-screen terminal app with line-mode fallback

The TUI should behave like a terminal application when stdin/stdout are attached to a real terminal: enter an alternate screen, use raw-key input, render a persistent service list, keep current detail/evidence visible, and show stop plans or confirmations as modal-like full-screen states. This changes the interaction model from command submission to continuous stateful operation.

The implementation should still fall back to line-mode when stdin/stdout are not a TTY. This preserves scriptability, verification through piped command streams, and debugging without requiring a terminal emulator.

The first full-screen layout should prioritize:

- A focused service cursor.
- Visible selection state.
- Live filtering.
- Visible list range and a lightweight scroll-position reference.
- Dashboard-level regions for root/snapshot state, runtime metrics, service list, focused inspect/evidence, recent scan facts, keys, and a persistent status line.
- A detail/evidence pane when terminal width allows.
- Stop-plan and confirmation modes.
- Safe restoration of terminal state on quit or error.

The TUI presentation layer may derive local risk buckets such as `safe`, `review`, `blocked`, and `unknown` from existing classification, confidence, warnings, and stop eligibility. These buckets are UI summaries only; they must not replace the shared inventory classification or bypass the stop planner. Their purpose is to help the user understand the focused service or selection before opening the full stop plan.

Alternatives considered:

- Keep the command-loop TUI: simpler and easier to test, but it does not provide the spatial judgment needed for process groups, evidence, and bulk operations.
- Adopt a full TUI framework immediately: attractive long-term, but unnecessary before the local state model and stop-control flows stabilize.

### Decision: Default project root is `/Users/gunegg/Works`

The first implementation should default project discovery to `/Users/gunegg/Works`, while keeping the root configurable. This matches the current local project layout and gives the scanner enough context to distinguish project development services from desktop and system listeners.

Alternatives considered:

- Scan the entire home directory: noisier and slower.
- Require manual project registration before scanning: too much friction for the intended local helper.

### Decision: Model services from evidence, not command names alone

The scanner will start from listening TCP sockets, then enrich each listener with process data, process group data, current working directory, command line, repository root, and known metadata folders. Classification will produce evidence and confidence instead of a simple boolean.

The first pass should favor conservative inclusion:

- High confidence: current user, listening TCP port, working directory under configured project roots, command patterns associated with dev servers, and a project root.
- Protected: system paths, `.app` desktop processes, root/system users, known desktop apps, and missing project evidence.
- Unknown: visible but not confidently classified; shown with lower prominence and excluded from bulk destructive defaults.

Alternatives considered:

- Maintain a hard-coded list of process names such as `node`, `go`, `java`: too noisy and likely to catch non-development tools.
- Scan all processes first: more expensive and less tied to the user's actual need, which is mainly local services.

### Decision: Build evidence-first service identity

Classification is not enough by itself. The system should compress raw process facts into an understandable service identity, while keeping the evidence visible enough for the user to judge the action.

The identity model should answer five questions:

- What is it?
- Which project does it belong to?
- Why is it running?
- What will stopping it affect?
- How can it be recovered?

Evidence should be typed by how directly it supports those questions:

- Fact: direct OS or filesystem observation such as PID, port, cwd, executable, command line, user, process group, or elapsed time.
- Correlated fact: two or more facts aligned, such as a cwd inside a Git root or a command path inside `node_modules/.bin`.
- Inference: a rule-based conclusion such as framework, runtime, project association, or recommended stop boundary.
- Hint: a weak signal such as a common dev port, HTTP title, or long runtime.
- Warning: evidence that increases user attention, such as a broad process group, unavailable cwd, protected app path, or stale stop plan.

This lets the UI show both a compact name and the chain behind it:

```text
notifier-channel-hub / ops-console / npm dev / vite / 4174
  fact: PID 99517 listens on 127.0.0.1:4174
  correlated_fact: cwd is under notifier-channel-hub/ops-console
  correlated_fact: command path is under node_modules/.bin/vite
  inference: parent command indicates npm run dev
  inference: stop target should be process group 99503
```

The scanner may use optional probes later, but active probes and environment-variable reads should not be required for first-pass identity. Environment variables are high-signal but can contain secrets, so they should be opt-in or restricted to a small sanitized allowlist.

Alternatives considered:

- Show only classification and confidence: too opaque for a tool that performs destructive actions.
- Show raw process data only: accurate but leaves too much interpretation work to the user.

### Decision: Treat process group as the default stop boundary

The stop planner will prefer a process group when the group is confidently tied to a development service. This handles command chains where the port holder is a child process. The plan will still show the actual PIDs, commands, ports, project root, and selected signal before execution.

Stop flow:

```text
select service(s)
      │
      ▼
build stop plan
      │
      ▼
validate safety boundaries
      │
      ▼
SIGTERM target process group or PID
      │
      ▼
rescan and verify ports released
      │
      ├─ released: done
      └─ still running: offer explicit force stop
```

Alternatives considered:

- Kill only the port-listening PID: leaves parent launchers behind and can produce stale trees.
- Always kill process groups: too risky without project and confidence checks.

### Decision: Make Web destructive actions local-only and token guarded

The Web console will expose browsing by default and gate destructive actions behind local-only protections:

- Bind to loopback by default.
- Generate a runtime token.
- Require the token on destructive requests.
- Validate request origin for browser calls.
- Refuse to target the Web console's own process group.
- Require stop plans for stop and force-stop operations.

Alternatives considered:

- Rely on localhost alone: insufficient because local browser contexts and other local tools can still issue requests.
- Disable Web stop actions entirely: safer but breaks parity with the TUI and weakens the console's runtime usefulness.

### Decision: Index projects independently of running services

The project index will discover repositories and OpenSpec-enabled folders even when no service is running. Runtime services will attach to projects when their cwd or command path resolves under a project root.

This lets the Web console become a project browser instead of only a process list.

Alternatives considered:

- Only show projects with running services: simpler, but loses the long-term value of browsing specs and sessions.
- Require manual project registration first: safer, but worse for the user's current local workspace shape.

## Risks / Trade-offs

- Misclassifying a desktop app as a development service -> Use confidence scoring, protected defaults, and exclude protected/unknown services from bulk stop unless explicitly selected.
- Killing too narrow a target leaves parent processes alive -> Prefer process-group stop when evidence is strong and verify by rescanning ports.
- Killing too broad a target affects unrelated commands in the same terminal group -> Show the full process group in the stop plan and require confirmation for broad groups.
- Web console can trigger destructive local actions -> Bind to loopback, require runtime token, validate origins, and share the same stop planner as the TUI.
- Project/session indexing can become noisy -> Start with filesystem facts and mark unknown or unavailable sources explicitly.
- Cross-platform behavior differs -> Define the first implementation around macOS/Darwin commands while keeping the core model portable enough for later Linux support.

## Migration Plan

There is no existing runtime-helper implementation to migrate.

Recommended rollout:

1. Create the Go executable structure and shared core boundaries.
2. Implement read-only service and project inventory.
3. Add CLI structured `list` and TUI read-only listing/detail inspection together.
4. Add CLI dry-run stop plans and TUI stop-plan preview together.
5. Add CLI/TUI graceful stop execution with verification.
6. Add Web read-only console.
7. Add guarded Web stop execution using the same planner.
8. Expand Web project pages with OpenSpec and session-adjacent browsing.

Rollback strategy: because this is a local-only tool, each destructive action must be planned and verified at runtime. Feature rollback is handled by disabling stop execution while retaining read-only inventory.

## Open Questions

- Should protected desktop applications be configurable by name, path, or both?
- What is the canonical source for live Codex/Claude session metadata beyond per-project `.codex` and `.claude` folders?
- Should the Web console persist history in a local database, or remain stateless until project browsing needs history?
- Should restart actions be part of this change or reserved for a later orchestration change?
