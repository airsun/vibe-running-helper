## 1. Project and Core Setup

- [x] 1.1 Initialize a Go executable project structure for the shared core, CLI, TUI, and future Web console.
- [x] 1.2 Create the initial module boundaries for runtime inventory, project index, stop control, CLI, TUI, and Web console.
- [x] 1.3 Define shared data models for service candidates, service records, project records, typed evidence items, service identities, recovery hints, and stop plans.
- [x] 1.4 Add executable command entrypoints for TUI, CLI list/detail, CLI stop-plan dry-run, CLI stop, and Web startup placeholders.
- [x] 1.5 Configure `/Users/gunegg/Works` as the default project discovery root with an override path for later configuration.

## 2. Runtime Service Inventory

- [x] 2.1 Implement TCP listening service discovery for the target local platform.
- [x] 2.2 Enrich listeners with process metadata including PID, parent PID, process group ID, elapsed time, command line, and cwd.
- [x] 2.3 Resolve project roots from cwd and command paths.
- [x] 2.4 Implement development/protected/unknown classification with evidence and confidence.
- [x] 2.5 Correlate parent chains, process groups, and project manifests to infer launch intent.
- [x] 2.6 Generate human-readable service identities from project, relative cwd, launch intent, runtime/framework, and primary port.
- [x] 2.7 Generate recovery hints when restart commands can be safely inferred.
- [x] 2.8 Group service candidates into project-level service records.
- [x] 2.9 Add read-only inventory refresh output in table and structured formats.

## 3. Project Context Index

- [x] 3.1 Discover projects under configured workspace roots using `.git`, `openspec`, `.claude`, and `.codex` evidence.
- [x] 3.2 Group discovered projects by workspace root or meaningful parent folder.
- [x] 3.3 Attach runtime services to project records.
- [x] 3.4 Summarize OpenSpec changes, specs, and archived changes for each project.
- [x] 3.5 Summarize available Claude/Codex metadata sources without inventing live-session state.
- [x] 3.6 Expose project list and project detail models for both surfaces.

## 4. Safe Service Control

- [x] 4.1 Implement stop-plan generation for single-service, project-level, filter-based, and selected bulk stops.
- [x] 4.2 Add safety validation for protected services, unknown services, broad process groups, and self-protected process groups.
- [x] 4.3 Include impact evidence and recovery hints in stop plans.
- [x] 4.4 Validate stop-plan freshness against current PID, process group, project root, and command fingerprint before execution.
- [x] 4.5 Implement graceful stop execution against the planned PID or process group.
- [x] 4.6 Implement post-stop rescan and verification.
- [x] 4.7 Implement force-stop flow requiring explicit confirmation and a fresh stop plan.
- [x] 4.8 Add structured operation results for stopped, still-running, replaced, skipped, and failed targets.

## 5. CLI and TUI Surfaces

- [x] 5.1 Build CLI `list` and TUI read-only service list from the same inventory snapshot, including refresh, filter, sorting, and project grouping where applicable.
- [x] 5.2 Build CLI `detail` and TUI service detail views that show evidence, process group, child process summary, ports, cwd, command, and stop eligibility.
- [x] 5.3 Add CLI dry-run stop plan output and TUI combined stop-plan preview.
- [x] 5.4 Add graceful stop, bulk stop, and force-stop interactions through the shared stop-control contract for both CLI and TUI.
- [x] 5.5 Keep TUI independent from Web routes, tokens, and server state while sharing the same core contracts.
- [x] 5.6 Upgrade the TUI to raw-key full-screen mode with line-mode fallback for scripted verification.
- [x] 5.7 Add TUI risk buckets and focus/selection summaries before stop-plan confirmation.
- [x] 5.8 Add visible range and scroll-position references to TUI service lists.
- [x] 5.9 Reshape the wide TUI dashboard into header metrics, service/inspect panes, events, keys, and status regions.

## 6. Web Console Surface

- [x] 6.1 Build a local Web server that binds to loopback by default and generates a runtime token.
- [x] 6.2 Build a project dashboard showing runtime counts, OpenSpec summaries, and metadata-source summaries.
- [x] 6.3 Build project detail pages with runtime services, OpenSpec artifacts, and metadata-source sections.
- [x] 6.4 Add Web runtime controls that require token validation and the shared stop-plan flow.
- [x] 6.5 Add request-origin checks for destructive Web actions.
- [x] 6.6 Mark the Web console's own service as self-protected when it appears in inventory.

## 7. Verification

- [x] 7.1 Add fixture-based tests for parsing listener, process, cwd, and project evidence.
- [x] 7.2 Add classification tests covering development, protected, unknown, broad group, and self-protected cases.
- [x] 7.3 Add stop-plan tests for PID and process-group targets.
- [x] 7.4 Add integration checks with representative local services such as Vite, `npm run dev`, `tsx`, and `python -m http.server`.
- [x] 7.5 Verify CLI structured output and dry-run stop plans against the same fixtures used by the TUI.
- [x] 7.6 Verify the TUI against keyboard workflows for filtering, selection, stop preview, and detail inspection.
- [x] 7.7 Verify the Web console against local-only access, token enforcement, origin checks, and stop-plan confirmation.
