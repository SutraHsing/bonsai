# PRD — hook 的非预期错误：退出 0，错误那一行报给 agent

## Goal

`bonsai hook session-start` 遇到非预期错误时，agent 能看到它。

现状：错误只在 stderr 写一行，stdout 为空，退出 0。ZCode 在 hook 以 0 退出时只读 stdout，
stderr 收下之后不发给任何人（2026-12-21 在安装的运行时 `zcode.cjs` 里读到）。所以这种错误
哪里都看不到，agent 分不出"没有未完成的任务"和任务存储坏了。

改后：退出码仍是 0；stdout 输出和正常情况同一种 JSON，`additionalContext` 是
`[bonsai] hook error: <错误> · tell the user`。

| 位置 | 现状 | 改后 |
|---|---|---|
| hook 遇到非预期错误 | stderr 一行 `bonsai hook session-start: <错误>`，stdout 为空，退出 0 | stdout 一份 JSON，`additionalContext` 为 `[bonsai] hook error: <错误> · tell the user`；stderr 为空；退出 0 |
| 往 stdout 写失败 | stderr 一行，退出 0 | 不变 |
| 其余一切情况（已绑定、未绑定、不在项目里、没有会话 id、没有未完成任务、用法错误） | — | 不变 |

{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "出错的分支在这里"}
{"ref": "internal/task/session.go#Store.SessionLine", "reason": "错误从这里返回"}
{"ref": ".bonsai/tasks/archive/2026-12/12-20-session-start-hook/design.md", "reason": "第 3 节 hook 的 I/O 契约；本 PRD 修订其中“stdout 仍为空”一句，归档不改"}

### hook 的行为

- **退出码不变，仍是 0。** 归档设计里的理由继续成立：hook 不能让会话启动变糟。非预期错误
  改走 stdout，是为了实现同一句话的后半句——"但要查得到"。当时靠 stderr，而 harness 不把
  stderr 给任何人。改成非 0 退出也不行：ZCode 会把这次 hook 记为失败（日志里一条
  `hook.run.failed`），错误文字只进发给客户端的事件，照样不进日志。
- **什么算非预期错误**：`SessionLine` 返回错误。今天能造出来的一种是 `.bonsai/tasks/` 下
  某个 `task.json` 不是合法 JSON，列出未完成任务时读到了它。受影响的会话：所有未绑定的，
  以及绑定在这个坏任务上的。绑定在别的任务上的会话不受影响——那一行在列未完成任务之前
  就返回了。
- **那一行**：`[bonsai] hook error: <错误> · tell the user`。
  - `<错误>` 是 CLI 报出来的原话，不改写、不缩短。今天它是带绝对路径的一句话。
  - 分隔符 ` · ` 与现有的三种行一致。
  - 除了错误和 `tell the user` 不加别的指令。`task.json` 只由 CLI 写，这条规则已经在
    AGENTS.md 的 harness block 里，不在这里重复。
- **是替代，不是附加**：出错时正常那一行算不出来，stdout 只有这一行。
- **stderr 不再写。** 在终端里手跑的人看 stdout 上的 JSON。唯一的例外是往 stdout 写失败：
  连 stdout 都写不进去时没有别的通道，这时写一行 stderr、退出 0，和现在一样。
- **按设计的副作用仍然不报。** hook 删掉指向已不存在任务目录（或已结束任务）的绑定记录时
  还是静默，正常那一行不提这件事。删掉之后这个会话没有绑定任务，那一行会说
  `no session task · … · /bonsai-start`，agent 据此问用户是新建任务还是绑定已有的。
  删除本身失败（比如没有权限）属于非预期错误，走错误那一行。
- **harness 一侧不需要改动。** 注册的条目逐字节不变，所以不需要重新信任。输出走的是和
  正常那一行相同的类型和编码器，harness 不读这一行的内容。

{"ref": "AGENTS.md", "reason": "harness block 不改：task.json 只由 CLI 写的规则已在"}

这一行起作用，靠的是 agent 读到后把它转告用户——和正常那一行是同一个假设。ZCode 只在
hook 产出了上下文时写一条日志（`hook.session_start_context.resolved`）：会话开头注入时
`result: written`，压缩之后重新注入时 `result: included`。所以出错时日志里会多这一条；
那一行的内容要去会话的模型请求里看。压缩之后内容没变的那一行不会重复注入
（`skipped_duplicate`），存储一直坏着也不会每压缩一次就多一份。

### 默认采用、可在此否决

- **验收只做到 CLI 的 stdout。** 不在真实的 ZCode 会话里触发：那要弄坏本仓库的一个
  `task.json`，所有未绑定的会话都会报错，`bonsai task list` 也会失败。
- **错误文字保持原样**，包括绝对路径。
- **出错场景的检查放在 Go 测试里，不另写脚本。** 场景只有一步——一个目录里放一个坏的
  `task.json`，跑一次 hook——`TestHookSessionStartInternalError` 已经在自己建的临时目录里
  做这件事。多步骤的场景才值得写成任务目录里的脚本。

## Non-goals

- 不给 hook 加日志文件、调试开关或 `--verbose`。
- 不改错误文字，不把绝对路径换成相对路径。
- 不报告 hook 的其它副作用（删失效绑定）。
- 不改退出码的边界：用法错误仍是非 0，其余运行期情况仍是 0。
- 不改正常情况下三种行的措辞。
- 不改注册条目、`.zcode/config.json`、AGENTS.md、README。
- 不接 Claude Code 的注册。Claude Code 走同一段代码、同一套协议，行为随之改变，但不实测。
- 不改归档任务的文档。

## Acceptance criteria

命令都在本任务的 worktree 里运行。比较改动的基线取分支与 `main` 的分叉点
（`git merge-base main HEAD`），所以 `main` 在任务期间前进也不影响这几条。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空。
2. 单元测试：
   - `go test -count=1 -run TestHookSessionStartInternalError ./cmd/bonsai` 通过，断言的是 stdout 上
     那份 JSON（`hookEventName` 为 `SessionStart`，`additionalContext` 以 `[bonsai] hook error: `
     开头、含 `task.json`、以 ` · tell the user` 结尾）、stderr 为空、返回 nil；
   - `go test -count=1 -run TestHookErrorLine ./internal/task` 通过。
3. 改动范围：`git diff --name-only "$(git merge-base main HEAD)"` 只有 `cmd/bonsai/main.go`、
   `cmd/bonsai/hook_test.go`、`internal/task/session.go`、`internal/task/session_test.go`。
4. 注册条目没变：`git diff "$(git merge-base main HEAD)" -- .zcode internal/assets AGENTS.md README.md`
   为空。
5. 归档任务没动：`git diff --name-only "$(git merge-base main HEAD)" -- .bonsai/tasks/archive` 为空。
6. 落地后不在真实仓库里触发这个错误。哪天真实会话里出现了这一行而 agent 没有转告用户，
   如实记到 implement.md 的 Dispatcher notes，不在本任务里绕。
