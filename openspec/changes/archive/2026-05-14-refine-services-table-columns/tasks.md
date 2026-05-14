## 1. Table Layout Model

- [x] 1.1 Add a `serviceTableLayout` helper shared by SERVICES headers and rows.
- [x] 1.2 Cap wide table content width so very wide panes do not stretch row columns apart.
- [x] 1.3 Add unit tests for wide, very-wide, and narrow layout widths.

## 2. Service Label Presentation

- [x] 2.1 Add a concise service label field to the TUI service row view model.
- [x] 2.2 Derive the concise label from existing service/project/runtime/port data without changing domain `ServiceRecord.Identity`.
- [x] 2.3 Add tests for trimming duplicated project/runtime/port segments and falling back to raw identity.

## 3. Renderer Update

- [x] 3.1 Update SERVICES header rendering to use `serviceTableLayout`.
- [x] 3.2 Update SERVICES row rendering to use `serviceTableLayout` and the concise service label.
- [x] 3.3 Preserve narrow layout service-first rendering with compact columns.
- [x] 3.4 Add renderer tests for visible ports/project/run fields and reduced excessive column gaps.

## 4. Documentation And Verification

- [x] 4.1 Update README SERVICES column guidance.
- [x] 4.2 Run `openspec validate refine-services-table-columns`.
- [x] 4.3 Run `go test ./...`.
- [x] 4.4 Run `bash scripts/verify-local.sh`.
- [x] 4.5 Run a full-screen TUI smoke test to inspect SERVICES column proportions.
