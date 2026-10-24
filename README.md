# vibe-running-helper

本机开发服务清单和控制工具。它用于在同时推进很多 coding project 时，快速看清楚本机正在运行的前端、后端、框架 dev server、脚本服务，并通过 stop plan 安全地停止单个或批量服务。

当前重点是 TUI。CLI 用于脚本、调试和 JSON 输出；Web 是后续项目/spec/session 控制台的起点。

剩余工作、验证边界和清理本地目录后的恢复步骤见 [TODO.md](TODO.md)。

```text
shared core
  inventory / evidence / stop plan / project index
        ^
        |
  CLI   TUI   Web
```

TUI、CLI、Web 都直接使用 shared core。TUI 不调用 CLI，也不依赖 Web。

## Build

需要 Go。full-screen TUI 使用 Bubble Tea / Lip Gloss 渲染；当 stdin/stdout 不适合 full-screen TTY 时会自动退回 line-mode。

```bash
go test ./...
go build -o .cache/vibe-running-helper ./cmd/vibe-running-helper
```

也可以直接跑完整本地验证：

```bash
bash scripts/verify-local.sh
```

默认验证是非破坏性的 smoke test：它会运行 package tests、构建 binary、执行只读 CLI 命令，并用 pipe 驱动 TUI line-mode。输出会写到 `.cache/verify/`。

显式验证 stop flow 时再运行 disposable smoke：

```bash
bash scripts/smoke-stop-disposable.sh
```

这个脚本会启动一个独立 process group 的临时 `python3 -m http.server`，只对这个临时服务执行 stop。它不属于默认验证。

## Quick Start

默认扫描 `/Users/gunegg/Works` 下的项目。

```bash
.cache/vibe-running-helper list
.cache/vibe-running-helper tui
```

指定其他 workspace root：

```bash
.cache/vibe-running-helper tui --root /path/to/workspace
.cache/vibe-running-helper tui --root /path/to/workspace --auto-refresh
.cache/vibe-running-helper list --root /path/to/workspace
```

在真实终端里运行 TUI 会进入 Bubble Tea full-screen alternate screen。通过 pipe 或脚本驱动时会自动使用 line-mode，便于测试。

## TUI Keys

| Key | Action |
| --- | --- |
| `j/k`, arrow keys | 移动焦点 |
| `page up/down` | 快速移动 |
| `g/G` | 跳到首/尾 |
| `r` | 刷新 services snapshot |
| `/` | live filter |
| `b` | 查看/隐藏默认折叠的 protected listeners |
| `C` | 清空 filter |
| `space` or `x` | 选择/取消当前服务 |
| `v` | 选择当前可见的 stop-eligible 服务 |
| `u` | 取消选择当前可见服务 |
| `c` | 清空全部选择 |
| `d` or `enter` | 查看当前服务完整 detail/evidence |
| `p` | 预览当前选择或焦点服务的 stop plan |
| `s` | graceful stop 当前选择或焦点服务 |
| `f` | force stop 当前选择或焦点服务，需要输入 `force` |
| `P` | 预览当前焦点服务所在 project 的 stop plan |
| `S` | stop 当前焦点服务所在 project |
| `a` | 预览 all high-confidence development services |
| `A` | stop all high-confidence development services |
| `?` | help |
| `q` | quit |

## TUI 里该看什么

宽屏 TUI 现在按“服务优先”的本机开发服务台组织：顶部是 root、snapshot 和终端上下文，下面是带线框的全局指标，中间大区域优先给 `SERVICES`，右侧 `FOCUS` 只做当前 focus 或 selection 的证据辅助。`SERVICES` 下方的 action strip 会直接说明当前操作目标是 focus 还是 selection，并给出最相关的下一步动作。

顶部 header 会显示当前 snapshot 的扫描时间和 age，例如 `scan 10:42:18 · 12s old · fresh`。TUI 会用轻量 listening TCP probe 判断当前 snapshot 是否可能过期；如果检测到变化，会显示类似 `stale +2 -1 ~1` 的提示，其中 `+` 是新增 listener，`-` 是消失 listener，`~` 是端口 owner 变化。按 `r` 会执行完整 inventory refresh 并替换当前 snapshot，完成后会显示 refresh summary。

`--auto-refresh` 是显式模式：只有在 list mode、没有 selection、没有 filter、没有 detail/plan/confirm overlay、当前 focus 未受影响、且没有 probe/refresh in-flight 时，TUI 才会自动替换 stale snapshot。否则它只保留 stale hint，并显示类似 `auto paused by selection` 的原因。

默认 `SERVICES` 只放可判断、可操作或明显开发相关的服务。明显无关的 system/root/app/self/protected listeners 会被折叠到 `排除` 指标里，避免红色 blocked 项占据主列表高度。它们没有丢失：按 `b` 可以进入 protected review 视图，或用明确 filter 命中它们。被展开的 protected listener 仍然不会变成 stop-eligible。

列表标题会显示当前可见范围，例如 `SERVICES 6-15/20`，表示当前屏幕看到第 6 到第 15 个服务，总数 20。列表最右侧有一列轻量滚动参考：`#` 表示当前窗口在整体列表中的位置，`|` 表示还有更多内容可滚动。

`SERVICES` 表格使用固定列模型：即使终端很宽，`SERVICE` 列也不会无限拉伸，`PORTS`、`PROJECT`、`RUN`、`PID/PG` 会保持在同一行的近距离扫描范围内。`SERVICE` 列会优先显示更短的服务/启动意图标签，端口、项目和运行时放在各自专门列里，避免一行里重复展示同一信息。

列表里重点看这些列：

- `判断`: TUI 表现层的操作判断，可能是 `可停止`、`需确认`、`受保护`、`未知`
- `SERVICE`: 精简后的服务/启动意图标签
- `PORTS`: 主要端口，`+` 表示该服务有多个监听端口
- `PROJECT`: 推断出的项目
- `RUN`: 推断出的运行时，例如 `node`、`go`、`java`
- `PID/PG`: 进程 PID 和 process group，完整证据仍在 `FOCUS` / detail 中

`判断` 不是进程自身状态，而是工具对“是否进入默认开发服务管理流”的判断：

- `可停止`: 证据足够像本地研发服务，可进入默认 preview/stop 流
- `需确认`: 有开发服务信号，但证据或停止边界不完整，应先看 stop plan / evidence
- `受保护`: 默认不进入普通停止流，通常是 system/root/app/self/protected 或明显不属于 workspace 的 listener
- `未知`: 证据不足，工具不能给出明确判断

右侧 `FOCUS` 默认不是 raw evidence dump，而是把 evidence 翻译成快速可用的 operator cues。它帮助你快速判断“这大概是什么、为什么出现在服务列表里、停止前要注意什么、下一步该做什么”。完整 raw evidence 仍然可以通过 `d` / detail / JSON 查看。

- items / eligible / ports
- 判断: 可停止 / 需确认 / 受保护 / 未知 数量
- `WHY`: 支撑这个服务判断的高信号理由，例如 project match、listening port、runtime/framework
- `ATTENTION`: 停止前值得注意的点，例如 process group 不可用、generic command、recovery unavailable、protected reason
- `IMPACT`: stop plan 预计影响的 PID/PGID、端口、project scope
- `RECOVERY`: 可恢复命令，或为什么无法推断恢复方式
- `ACTION`: 推荐下一步，例如预览停止计划或打开 evidence

CLI `detail` 也会先显示 Explanation，再显示完整 Evidence；结构化 JSON 会同时保留 raw evidence 和 explanation。

底部状态行只表达当前 mode 和最近状态，不再混入长篇快捷键说明；完整键位仍然在 `?` help 中。

`判断` 只是帮助判断的 UI 摘要，不替代 stop planner。真正执行前仍然会生成 stop plan。

## Recommended Manual Test

先只做只读测试：

```bash
.cache/vibe-running-helper list
.cache/vibe-running-helper list --json
.cache/vibe-running-helper detail 1
.cache/vibe-running-helper plan-stop 1
```

然后启动 TUI：

```bash
.cache/vibe-running-helper tui
```

建议在 TUI 里依次试：

1. `j/k` 移动焦点。
2. `/node` 或 `/vite` 过滤。
3. `d` 查看 detail/evidence，然后 `enter` 返回。
4. 观察 header 中的 `N s old · fresh/stale` snapshot freshness。
5. 观察 action strip 中的 `TARGET focus: ...`。
6. `x` 选择当前服务，确认 action strip 变成 `TARGET selection: ...`，右侧出现 selection summary。
7. `b` 查看默认折叠的 protected listeners，再按 `b` 隐藏。
8. `r` 刷新 snapshot，观察底部 refresh summary。
9. `p` 预览 stop plan，然后 `enter` 返回。
10. `u` 或 `c` 清空选择。
11. `q` 退出，确认终端恢复正常。

## Verification Tiers

当前阶段建议按这几层理解测试：

```text
safe default
  go test ./...
  go build
  CLI list/detail/plan-stop smoke
  TUI line-mode smoke

manual terminal
  Bubble Tea full-screen TUI smoke

explicit destructive
  disposable local server stop smoke
```

`scripts/verify-local.sh` 覆盖 safe default，包括 TUI line-mode fallback smoke。真实 Bubble Tea full-screen TUI 需要在终端里人工看一眼，因为它依赖 TTY 和终端渲染能力。真实 stop 测试使用 `scripts/smoke-stop-disposable.sh`，避免误停已有项目服务。

## Safe Stop Test

建议用一次性测试服务验证 stop，不要一上来停真实项目。

开一个新终端，在本 repo 目录下启动临时服务：

```bash
cd /Users/gunegg/Works/vibe-me/vibe-running-helper
python3 -m http.server 48991
```

回到另一个终端：

```bash
.cache/vibe-running-helper list
.cache/vibe-running-helper plan-stop :48991
```

确认 stop plan 只指向这个临时服务后，再执行：

```bash
.cache/vibe-running-helper stop :48991
```

命令会要求输入 `yes`。TUI 中也可以过滤 `/48991`，按 `p` 预览，再按 `s` 并输入 `yes`。

force stop 需要显式输入 `force`：

```bash
.cache/vibe-running-helper stop --force :48991
```

CLI 也支持 trailing flags，例如 `stop :48991 --force`，但文档里的示例优先把 flags 放在位置参数前，便于和 Go CLI 生态保持一致。

## CLI

```bash
.cache/vibe-running-helper list [--json] [--root /path]
.cache/vibe-running-helper detail <index|id|:port> [--json]
.cache/vibe-running-helper plan-stop <index|id|:port> [--json]
.cache/vibe-running-helper plan-stop --project <name-or-path>
.cache/vibe-running-helper plan-stop --all-dev
.cache/vibe-running-helper stop <index|id|:port> [--yes] [--force]
.cache/vibe-running-helper web [--addr 127.0.0.1:0]
```

CLI stop 也走 shared stop-control contract，会先生成 stop plan。没有 `--yes` 时需要交互确认。

## Web

当前 Web 是本地项目控制台的早期版本：

```bash
.cache/vibe-running-helper web --addr 127.0.0.1:0
```

它默认绑定 loopback，并生成 runtime token。Web 的 destructive API 需要 token 和 origin check。TUI 不依赖 Web，Web 也不依赖 TUI。

## Safety Notes

- `protected`、`self` 默认不会进入普通 stop target。
- `--all-dev` 只面向 high-confidence development services。
- process group stop 会在 stop plan 中展示目标 PGID、PIDs、ports 和 warnings。
- 如果 graceful stop 后端口仍在，会报告 still-running，再由用户决定是否 force。
- 在 Codex sandbox 内运行时，某些 `ps` metadata 可能不可用；在普通本机终端运行 binary 能拿到更完整的 PID/PGID/parent/cwd evidence。

如果终端异常退出后显示异常，通常执行：

```bash
reset
```
