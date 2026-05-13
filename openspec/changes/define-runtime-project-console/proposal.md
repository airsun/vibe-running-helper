## Why

When many local coding projects are active at the same time, development servers accumulate across Node, Python, Go, Java, framework CLIs, and custom tooling. The user needs a fast local control surface to identify and stop these services now, and a broader project console that can later connect runtime state with OpenSpec artifacts and coding-session context.

## What Changes

- Introduce a shared runtime discovery core that detects local development services from listening ports, process metadata, working directories, process groups, and project roots.
- Introduce safe single-service and bulk stop controls based on explicit stop plans, process-group targeting, confirmation boundaries, and post-stop verification.
- Add an executable-first TUI surface optimized for immediate process management: refresh, filter, inspect, select, stop, and force-stop.
- Add CLI subcommands alongside the TUI for structured listing, dry-run stop plans, and automation/debug workflows over the same core.
- Add a local Web console surface that starts with runtime visibility and grows into centralized browsing for projects, OpenSpec changes/specs/tasks, and coding-session context.
- Add project indexing that maps runtime services to repository roots, workspace groups, OpenSpec folders, and available agent/tooling metadata.
- Establish local-only security expectations for destructive actions exposed by the Web console.

## Capabilities

### New Capabilities

- `runtime-service-inventory`: Discovers, classifies, and groups local development services from OS and filesystem evidence.
- `safe-service-control`: Plans, executes, and verifies single-service and bulk stop operations with conservative safety boundaries.
- `project-context-index`: Indexes local coding projects and connects runtime services with repository, OpenSpec, and session-adjacent metadata.
- `console-surfaces`: Provides TUI and Web surfaces over the shared runtime and project models.

### Modified Capabilities

None.

## Impact

- Affected systems: local process discovery, local filesystem project indexing, OpenSpec artifact indexing, TUI interactions, local Web API/UI, and stop/kill execution paths.
- Expected dependencies: OS process and socket inspection commands or APIs, a Go executable runtime, a terminal UI library, a local Web server/UI stack, and structured parsers for OpenSpec and project metadata.
- Security impact: the Web console will expose destructive local actions and must bind locally, authenticate requests, guard origins, protect its own process group, and require explicit stop plans.
