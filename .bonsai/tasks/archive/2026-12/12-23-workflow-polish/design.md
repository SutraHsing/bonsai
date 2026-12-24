# Design — workflow-polish

本文件是编码与审查的契约。标注“逐字”的文本以此为准；其余行为由 `prd.md` 与 `implement.md` 约束。

## 1. 标题改名：不兼容旧 marker

- `internal/assets/assets.go` 的 `HarnessMarker` 常量值改为 `# Bonsai Workflow Instructions`；Go 内部标识符和 manifest 字段名不改。`AGENTS.md` 从该标题行到 EOF 的整块替换为 §2 的逐字文本，前面的 `# Bonsai Agent Guide` 与 Conventions 原样保留。
- `go generate ./internal/assets` 负责同步 `internal/assets/harness.md` 和 `internal/assets/tree/.agents/skills/bonsai-start/SKILL.md`。
- 不识别旧标题 `# Bonsai Harness Workflow Instructions`，不加 legacy 常量、分支或迁移测试。理由：项目早期、单用户，直接替换更简单；旧安装的块在 `bonsai update` 时不会被当成标记段（如需可用手动删旧块）。
- `internal/assets/sync_test.go` 中唯一的旧标题字面量（行中出现旧标题的反例）改用 `HarnessMarker` 拼接，不保留旧标题字符串；归档任务不动。
- 拒绝方案：双 marker 兼容（长期保留模糊词和额外分支）；重命名内部 Go 标识符/生成文件（与文案目标无关的大 diff）。

```ref
{"ref": "AGENTS.md", "reason": "工作流块规范正本，标题到 EOF 整块替换"}
{"ref": "internal/assets/assets.go#HarnessMarker", "reason": "标题 marker 常量"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate 同步嵌入副本"}
{"ref": "internal/assets/sync_test.go", "reason": "marker 识别测试中的旧标题字面量"}
{"ref": "internal/assets/harness.md", "reason": "嵌入工作流块，由生成同步"}
```

## 2. AGENTS workflow block（逐字）

`AGENTS.md` 中从 `# Bonsai Workflow Instructions` 到 EOF 必须逐字为下列内容，末尾一个换行；它前面到 Conventions 的最后一行保持原样：

```markdown
# Bonsai Workflow Instructions

Work that changes this project is managed by a Bonsai task.
A task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status is its lifecycle: planning → coding → reviewing → finishing → finished.
Task files live in `.bonsai/tasks/<dir>/`; `task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
`bonsai task list` shows unfinished tasks.
When `bonsai` is missing, stop and ask the user.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.
```

不变量：无 inline refs 段落、无旧开场、无 `.bonsai/tasks/*/task.json` glob；任务位置用目录形式说明；查找任务仍由 `bonsai task list` 负责；`bonsai task new` 与 `bonsai task advance` 保留在块内（资产测试依赖）。

## 3. 删除 `bonsai task status`

读写分工：状态变更和记录只走 CLI；任务发现/列举用 `bonsai task list`（`<dir>\t<status>\t<title>`，只列未完成任务）；已拿到 task 目录的 dispatcher/subagent 可直接读 `task.json`（worktree 场景的可靠方式）。`task status` 只把单条记录重新排版，删除它不损失工作流能力；拒绝改名为 `show` 或保留 alias。

契约：

- `rootUsage` 任务行逐字变为：`  task    task lifecycle: new, list, advance, bind`。不把 `refs` 加入这一行，维持现状。
- `taskUsage` 删除 `status [task]` 行；保留 `new`、`list`、`advance`、`bind`、`refs` 及其对齐。
- 删除 `runTask` 的 `case "status"` 与 `runStatus` 函数；保留 `taskArg`（`advance`、`refs` 仍用）。`bonsai task status` 走 unknown task command 路径：退出非 0，stderr 含 `unknown task command "status"`，stdout 为空。
- `bonsai task list` 的列与过滤不变；不新增 `show`。
- 不改 `bonsai init`/`update` 输出中的 `AGENTS.md: harness block …`、Go 内部标识符与 manifest 字段名。

测试契约：`advance_test.go` 里 6 处用 `run([]string{"task","status",dir})` 验证结果的断言改为读取并解析 `.bonsai/tasks/<dir>/task.json`（或使用已有 advance 输出）断言相同字段与状态，保留原覆盖：worktree/base/branch 四种记录情况、拒绝 advance 后状态不变、`TestAdvanceUsageText` 去掉 status usage 断言并同步注释、`TestStatusWorktreeWithoutBranch` 改为不含 Status 含义的名字。`cmd/bonsai/hook_test.go` 的 rootUsage 断言改成新任务行。

```ref
{"ref": "cmd/bonsai/main.go#runStatus", "reason": "待删除的命令与输出"}
{"ref": "cmd/bonsai/main.go#runTask", "reason": "待删除的 status dispatch"}
{"ref": "cmd/bonsai/main.go#taskUsage", "reason": "待删除的 usage 行与 rootUsage 任务行"}
{"ref": "cmd/bonsai/advance_test.go", "reason": "6 处 task status 断言与 usage 测试"}
{"ref": "cmd/bonsai/hook_test.go", "reason": "rootUsage 断言与未绑定 hook 断言"}
```

## 4. SessionStart hook 未绑定行

`SessionLine(prefix, id)` 契约（`internal/task/session.go`）：

- 绑定态保持现状：
  - 有 phase skill：`[bonsai] session task: <dir> (<status>) → <phase skill>`
  - 无 phase skill 时没有箭头，仍为 `[bonsai] session task: <dir> (<status>)`
- 有效 session id、未绑定：
  - N>0（N 只数未完成任务，1 个与多个同格式）：`[bonsai] no session task · <N> unfinished · follow Bonsai Workflow Instructions → /bonsai-start`
  - N=0（含无 tasks 目录、binding 指向 finished 而失效）：`[bonsai] no session task · follow Bonsai Workflow Instructions → /bonsai-start`
  - 不再有单任务列名字分支；有效 session 下未绑定不再静默。
- 无有效 session id 仍返回空串；`HookErrorLine` 仍为 `[bonsai] hook error: <error> · tell the user`。
- 同步 `SessionLine` 的文档注释，说明三种输出、anchor 与计数/不列清单的原因。
- `rootUsage` 的 hook 描述行改为：`  hook    SessionStart hook: one line naming the session task, or pointing to the workflow`。
- 测试：
  - `internal/task/session_test.go` 的 `TestSessionLine` 更新未绑定断言并调整用例名（1 个、多个、stale、0 个、无 tasks 目录、无 session 静默）。
  - `cmd/bonsai/hook_test.go`：`TestHookSessionStartStdin` 的未绑定断言改为带 `1 unfinished` 的 anchor 行；`TestHookSessionStartSilentWhenNothingToSay` 改名/改写为 0 个任务与绑定指向 finished 两种都期望 anchor 行（JSON 信封）；`TestHookSessionStartProjectAnchor` 的 “unset or missing anchor stays silent” 子测试改为期望回退到 cwd 的 JSON 信封 anchor 行并改名/改注释；`TestHookSessionStartMCodePlainText` 的 “no tasks: silence” 子测试改为期望纯文本 anchor 行（含结尾换行、无 `{`），同步顶层测试注释。绑定行、错误行、其它平台 JSON 信封与无有效 session id 的静默断言保持。
  - 在 `cmd/bonsai/hook_test.go` 的 `TestBindUsageText` 增加对 `rootUsage` hook 描述行的断言（与现有 rootUsage 任务行断言并列）。
- 拒绝方案：保留单个未完成任务列名字（宽度、注意力、与多任务分支不一致）；0 个未完成静默（新项目/清空后失去提醒）；在 hook 里列任务清单（占用上下文）。

```ref
{"ref": "internal/task/session.go#SessionLine", "reason": "未绑定行实现与注释"}
{"ref": "internal/task/session_test.go", "reason": "SessionLine 精确文案测试"}
{"ref": "cmd/bonsai/hook_test.go", "reason": "hook 输出与静默行为测试"}
{"ref": "cmd/bonsai/main.go#rootUsage", "reason": "hook usage 描述行"}
```

## 5. bonsai-start skill（逐字）

`.agents/skills/bonsai-start/SKILL.md` 整个文件逐字为下列内容（frontmatter 与末尾换行保留）：

```markdown
---
name: bonsai-start
description: Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.
bonsai-distribute: true
---

The session's entry into the bonsai workflow.

1. **Establish the session task.**
   - Slug given (`/bonsai-start <slug>`): find it in `bonsai task list`; not found or ambiguous → say so, then fall through to the list.
   - No argument, and the session already names a task (hook line or conversation): that task.
   - No argument, no session task: show `bonsai task list` output — directory, status, title — alongside the option to start new work; wait for the choice.
   - New work: run `bonsai task new <slug> <title>` — slug and title from the request; work that cannot yet be named, ask about first. It opens the task in `planning` and prints its directory; that is the session task. The command fails → say why, then fall through to the list.

   With the task settled — new or picked — bind it: `bonsai task bind <task>`. In MCode there is no session id in the environment: pass the `sessionId` from your context with `bonsai task bind --session <sessionId> <task>`. If binding fails for want of a session id, say so and carry on unbound.

2. **Route on the session task's status** (from the hook line, the list row, or `planning` for a new task):

   | status | phase skill |
   |---|---|
   | `planning` | bonsai-plan |
   | `coding` | bonsai-code |
   | `reviewing` | bonsai-review |
   | `finishing` | bonsai-finish |

3. State the route — task slug and phase — in one line, then continue in that skill.
```

说明：查找任务/状态走 `bonsai task list`；保留 route 表格（人维护可读性）；MCode 的 `--session` 写在 `<task>` 之前（Go flag 停止于首个位置参数）；不出现 `bonsai task status` 或 `.bonsai/tasks/*/task.json`。

```ref
{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "逐字改写的入口 skill"}
{"ref": "internal/assets/skills_test.go", "reason": "skill 资产守卫（bonsai task new、无 hand-edit status）"}
{"ref": "internal/assets/tree/.agents/skills/bonsai-start/SKILL.md", "reason": "go generate 产物，须与正本一致"}
```
