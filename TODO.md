# 剩余工作与恢复说明

## 检查快照

检查日期：2026-10-24（Asia/Shanghai）。本文是带源码绑定的 coordination snapshot，记录剩余工作，不替代 `openspec/specs/` 中的规范。

- 仓库：`git@github.com:airsun/vibe-running-helper.git`，分支：`main`。
- 检查起点：`b326035a14de3f42c764433515a7372b6a9fd242`，tree：`7c6bda4bb2eac6f1ffbe1ecdc3675770c80467d8`；本次已只读核对远端 `main` 当时也指向该提交。
- 本次保存范围：原有未提交的 `explain-service-evidence` 源码、测试、README、完整 OpenSpec change，以及此前被忽略的 `cmd/vibe-running-helper/main.go`、忽略规则修正和本文。
- 候选源码指纹：`45b4162f0634a19c5078ceaa77c0d36d461fa3f5a76848ede6cf33bbf0f2a2e9`。算法：按相对路径排序，对仓库内 30 个 `.go` 文件（排除 `.cache/`）及 `go.mod`、`go.sum`，拼接 `相对路径 + NUL + 文件内容 SHA256 十六进制值 + LF`，再取 SHA256。
- 保存后的精确 commit/tree 可用 `git log -1 --format='%H %T' -- TODO.md` 读取。源码变化后需要重新核对本文；清理前的推送状态须按文末命令现场确认。

## 已有能力与本次验证

当前已有 shared core、CLI、TUI 和早期 Web 控制台；包括 listener inventory、项目关联、stop plan、刷新提示，以及 explanation 初版。explanation 已接入 inventory、stop target、CLI detail/JSON 和 TUI `FOCUS`，原始 evidence 仍可访问。

唯一活动 change 为 `openspec/changes/explain-service-evidence/`，原任务清单为 **30/30 勾选**。这个计数保留历史记录，不表示下面的边界问题、真实终端验收和归档已经完成。

| 验证层 | 本次结果 | 边界 |
| --- | --- | --- |
| Go package tests | `bash scripts/verify-local.sh` 内的 `go test ./...` 通过 | 部分包命中 Go test cache；不等于所有规范场景都有测试 |
| 构建与恢复 | 当前工作目录构建通过；本次暂存区通过 `git checkout-index --all --prefix=...` 导出到新的临时目录，使用 `GOPROXY=off` 构建及 binary `help` 均通过 | 已确认入口源码随 Git 保存；复用了依赖缓存，未验证无缓存联网下载 |
| 只读 smoke | CLI `list`、`list --json`、`detail`、`plan-stop` 和 TUI line-mode 通过 | 不执行 stop；不覆盖真实 full-screen 终端交互 |
| 输出 readback | 本次 snapshot 的 16 条 service 均含 explanation 和 raw evidence；detail 中 Explanation 在 Evidence 之前 | 仅为本次本机采样，不是持续运行状态 |
| OpenSpec | `openspec validate --all --strict`：9 项通过 | 是格式/结构校验，不证明实现满足全部场景 |
| 真实终端人工验收 | 本次未执行 | 原 tasks 中人工 smoke 的勾选未在本次独立复验 |
| disposable stop | 本次未执行 | 需要单独运行明确的临时服务停止测试 |
| 发布与使用验收 | 本次未执行 | Git 提交、main 集成、推送、发布和人工验收分别确认 |

本次已修正 `.gitignore` 的 `vibe-running-helper` 模式：改成 `/vibe-running-helper`，只忽略仓库根目录的同名 binary，避免继续漏存 `cmd/vibe-running-helper/main.go`。

## P0：实际停止与扩大使用前先处理

以下来自源码与规范对照，未对真实服务执行破坏性复现。本次只记录，不扩大到 stop 行为修改。

- [ ] **P0-1 收紧 project 批量停止的默认目标。** `internal/control/stop.go` 的 `selectServices` 按项目匹配，`targetForService` 拒绝 protected/self，但未统一校验 `StopEligible`、也未默认排除 unknown；与 `openspec/specs/safe-service-control/spec.md` 的 Bulk stop guardrails 存在差异。完成标准：project 默认选择和显式单选的政策分别明确；unknown、protected、自身进程组不混入默认批量目标，并有对应回归测试。
- [ ] **P0-2 补齐执行前边界验证与停止后结果判定。** 同文件的 `ValidateFresh` 当前核对 ID、fingerprint、PID/PGID、project，未复核当前 protection/eligibility 和 process-group 成员变化；`Execute` 通过原 service ID 是否还在判断停止结果，且二次扫描失败时没有明确转成 unknown。完成标准：补齐 PID 复用、保护状态变化、组成员漂移和扫描失败测试；原进程消失但端口换 owner 时报告 replaced/当前 owner，不能只报 stopped。修改前重新核对当前实现，保留已有确认流程。

## P1：完成 evidence explanation 这一轮

- [ ] **P1-1 补齐 explanation 的排序与影响范围。** `internal/model/explanation.go` 的 `capCues` 当前按生成顺序截断；impact 上限 2 条时，PID/PGID 和 ports 会挤掉后面的 project scope；process-group explanation 也未解释成员范围和选择依据。完成标准：定义高信号 cue 的稳定优先级，覆盖宽 process group、多 warning、多端口场景；精简展示时仍能通过结构化数据/detail 找到完整影响边界。对照 change 的 Stop Boundary Explanation、Stop Impact Explanation Alignment 和任务 2.6/4.2。
- [ ] **P1-2 补齐 missing-evidence 与保护原因的场景覆盖。** `internal/inventory/inventory.go` 已记录 PGID、project、recovery 缺失，但 launch intent 缺失主要间接体现为 generic command/recovery；`internal/inventory/inventory_test.go` 新增的保护原因测试仅覆盖 known protected command。完成标准：明确 launch/project 缺失如何映射为 cue，并覆盖 self、system path、application path、root/system owner、unknown、部分 process metadata 不可读场景；raw evidence 和 explanation 仍同时保留。
- [ ] **P1-3 在常见终端尺寸验收 FOCUS 与 detail。** `internal/tui/components.go` 按面板高度截断内容，当前五类 cue 的完整展示测试使用较高面板。完成标准：在真实 TTY 的 `80×24`、`120×30` 和更高宽屏中检查中文宽度、filter/selection、protected review、detail/plan 返回、刷新和退出恢复；确认关键 caution、recovery、action 可见或有明确入口，记录实际尺寸与结果。参考 README 的手工步骤，不用停止现有服务来验证布局。
- [ ] **P1-4 独立完成 disposable stop 验证。** 运行 `bash scripts/smoke-stop-disposable.sh` 前确认端口空闲和计划只指向该脚本创建的临时服务；记录 graceful stop、端口释放、临时进程清理结果。force 与 still-running/replaced/unknown 场景另用受控临时进程验证。默认 `verify-local.sh` 不承担这些验收。
- [ ] **P1-5 对齐规范并归档当前 change。** 完成上面的差异处理后，再核对 30 条任务的真实完成状态；统一设计/规范里的 `INSPECT` 与实际界面的 `FOCUS` 叫法，补全 `design.md` 尚存的 Open Questions 结论。把 `service-evidence-explanations` 新规范及其他 delta 同步到 `openspec/specs/`，再验证和归档 `explain-service-evidence`。当前尚未同步、未归档，不应直接当作已收尾。

## P2：后续迭代，分别确定范围

这些是现有规范或设计中可追溯的后续项，不作为本次保存工作的完成条件。

- [ ] **P2-1 完善 Web 服务详情与操作界面。** `internal/web/web.go` 目前有项目页和 shared JSON API，HTML 尚未呈现 explanation，也未提供完整 plan/confirm/execute 交互。先确定产品范围，再复用 shared explanation；增加 snapshot/详情及破坏性 API 的契约测试，保留 token/origin 校验。
- [ ] **P2-2 支持 Git worktree 与更完整项目状态。** `internal/project/index.go` 当前只把 `.git` 目录视作 Git marker，缺少 `.git` 文件的 worktree 情况；`ProjectRecord` 主要是 marker/OpenSpec/metadata 摘要。补 worktree 识别测试；是否展示 branch/dirty 状态另定范围。session 只在找到支持的数据源后接入，当前不得从 `.claude`/`.codex` 目录存在推断会话运行状态。
- [ ] **P2-3 处理 age 批量停止的规范差异。** `openspec/specs/safe-service-control/spec.md` 包含按 age 批量停止场景，但 `StopSelector` 和 CLI 尚无对应过滤器。先确认保留此需求还是调整规范；若实现，沿用 P0 的默认排除规则和 plan/confirmation。
- [ ] **P2-4 补齐主规范 Purpose。** `openspec/specs/` 当前 8 份 spec 的 Purpose 仍为归档生成的 `TBD`。按实际能力补写中文目的，保持现有 requirement 标识与协议字段可追溯。
- [ ] **P2-5 明确平台与交付范围。** 当前扫描依赖 `lsof`/`ps`，full-screen 终端支持在 Darwin 实现；非 Darwin 回退逻辑不等于跨平台验收。先确认是否需要 Linux/full-screen 支持、安装方式和 CI，再另建 change；不要把本次 Git 推送视作 binary 发布。

建议恢复后先处理 P0，再完成 P1 的 explanation 收尾；P2 各项单独定范围。

## 清理与恢复

本次不删除本地目录。清理前先核对本地与真实远端：

```bash
git status --short
git rev-parse HEAD
git ls-remote --exit-code origin refs/heads/main
git status --short --ignored=matching
```

前一条 status 应为空，且 HEAD 与远端 `refs/heads/main` 必须相等；若不相等或查询失败，先保留本地目录。本次已从 Git 暂存区导出的干净副本确认 `cmd/vibe-running-helper/main.go` 存在并能构建；后续源码变化或重新恢复后需再验证，避免仅依赖旧工作目录中的文件。

`.cache/` 不进入 Git，里面是 Go build/module cache、binary 和本机 smoke 输出；清理后需要重新构建、重新验证。本次测试摘要已记录在本文，但完整本机 snapshot/日志不会通过 Git 恢复；需要保留这些历史原始输出时，应在清理前另行备份。`.DS_Store` 同样不入库。源码入口和 OpenSpec change 必须随本次提交保存。

恢复示例：

```bash
git clone git@github.com:airsun/vibe-running-helper.git
cd vibe-running-helper
git log -1 --format='%H %T' -- TODO.md
bash scripts/verify-local.sh
```

需要 Go（`go.mod` 声明 `1.25.0`；本次使用 `go1.26.3 darwin/arm64`）、`lsof`、`ps`；运行 disposable stop 脚本还需要 Python 3。默认 workspace root 是 `/Users/gunegg/Works`，换机器后用 `--root` 指定真实路径。旧 PID、端口、service index 和本机 snapshot 均不能直接作为恢复后的操作目标。
