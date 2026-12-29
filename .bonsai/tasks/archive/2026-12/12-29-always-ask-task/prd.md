Process: coder: skip (几处措辞改动和钉住它们的测试，主会话直接写) · doc-reviewer: dispatch · code-reviewer: dispatch

# 没有任务时会话要问是否开一个

## 目标

一个没有 Bonsai 任务的会话，在每一轮工作开始时问用户是否开一个任务来跟踪，而不是自己判断这轮工作不需要任务。

## 非目标

- 不新增 hook 事件。PostToolUse、PreToolUse、UserPromptSubmit 都不加。
- 不改已绑定任务的那一行。
- 不改 `bonsai task` 的任何命令，不改 `task.json` 的格式。
- 不改各平台的 hook 注册方式。
- 不写 anti-rationalization 表。

## 现状与事实

- 提示行由 `internal/task/session.go#Store.SessionLine` 生成。无绑定且有未完成任务时输出 `[bonsai] no session task · <N> unfinished · follow Bonsai Workflow Instructions → /bonsai-start`；无绑定且没有未完成任务时输出同一句去掉计数；已绑定时输出 `[bonsai] session task: <dir> (<status>) → <phase skill>`。

```ref
{"ref": "internal/task/session.go#Store.SessionLine", "reason": "提示行在这里生成，措辞改动落在这一个函数里"}
```

- `AGENTS.md` 第 28 行是 `Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.`。
- `.agents/skills/bonsai-start/SKILL.md` 的 description 是 `Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.`。
- `docs/design-decisions.md` 里有一句 `The hook line is a pointer, not an instruction: what to do is written once, in the phase skills.`。
- 旧措辞被测试钉在两处：`internal/task/session_test.go` 五处，`cmd/bonsai/hook_test.go` 四处。
- 指这条行的 `anchor line` 说法出现在四处：`internal/task/session.go` 的文档注释一处，`cmd/bonsai/hook_test.go` 的两处注释和一个子测试名。`internal/task/session_test.go` 的两个子测试名用的是 `anchor without a count`。它们在新措辞下会变成假话。
- `internal/assets/sync/main.go` 从仓库根的规范副本生成 `internal/assets/tree` 和 `internal/assets/harness.md`。`internal/assets/sync_test.go#TestHarnessBlockMatchesAGENTSmd` 把 `harness.md` 钉在 `AGENTS.md` 的块上。

```ref
{"ref": "internal/assets/sync/main.go", "reason": "tree 与 harness.md 由根目录的规范副本生成"}
{"ref": "internal/assets/sync_test.go#TestHarnessBlockMatchesAGENTSmd", "reason": "钉住 harness.md 与 AGENTS.md 的块一致"}
```

- 项目的验证是 `sh scripts/verify.sh`，它跑 gofmt、go vet、go build、go test、npm tests 和 openchamber extension tests。
- MCode 每轮把 SessionStart 的那一行重新放进上下文。Claude Code 只在 startup、resume、compact 时触发。
- 上一次会话没有问，是因为插件写在仓库外，按 `AGENTS.md` 的字面条件不成立。

## 决定与理由

- **每次都问，不把条件写宽。** 条件再宽也有边界，边界由模型划；上一次就是在边界上判断这不算改项目。放弃的方案：把触发条件写得更宽、更明确。
- **提示行用命令措辞，不用指针。** Trellis 的 workflow.md 记着它的经验：每轮那条短消息是唯一可靠的通道，必经步骤只写在长文档里时模型会静默跳过。放弃的方案：只改 `AGENTS.md`。
- **不写用户说不之后怎么办。** 用户说不，模型不会去建任务；写出来多一层回指。放弃的方案：`on a no, carry on without one`。如果出现反复问，加 `once` 一个词。
- **`AGENTS.md` 保留一句兜底。** Claude Code 只在会话边界注入那一行，`AGENTS.md` 是会话中途和无 hook 平台的兜底。
- **删掉 `Questions and read-only work need no task.`。** 这一句是上一次跳过提问的依据，留着它，提示行的命令和它冲突。
- **指这条行的注释和子测试名不再用 `anchor line`。** 新措辞不再指向 workflow instructions，`anchor` 在 `cmd/bonsai/hook_test.go` 里还指项目根锚点。
- **不写 `implement.md`。** 步骤顺序不是约束，撤销就是 revert 提交。

## 验收标准

1. `sh scripts/verify.sh` 退出 0，末行是 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok · openchamber extension tests ok`。
2. `go generate ./internal/assets && go test -count=1 ./internal/assets/` 通过，且 `git status --porcelain internal/assets` 只列出 `internal/assets/harness.md` 和 `internal/assets/tree/.agents/skills/bonsai-start/SKILL.md`。
3. `go test -count=1 ./internal/task/ -run TestSessionLine` 通过，且该测试断言无绑定、有未完成任务时输出 `[bonsai] no session task · <N> unfinished · ask whether to start a task to track this work → /bonsai-start`。
4. 同一个测试断言无绑定、没有未完成任务时输出 `[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start`。
5. 同一个测试断言已绑定的那一行不变。
6. `go test -count=1 ./cmd/bonsai/` 通过，且 `! grep -q 'follow Bonsai Workflow Instructions' cmd/bonsai/hook_test.go internal/task/session_test.go internal/task/session.go` 退出 0。
7. `! grep -q 'Questions and read-only work need no task' AGENTS.md internal/assets/harness.md` 退出 0。
8. `grep -q 'With no session task, ask whether to start one to track the work; start one only on a clear yes.' AGENTS.md && grep -q 'With no session task, ask whether to start one to track the work; start one only on a clear yes.' internal/assets/harness.md` 退出 0。
9. `! grep -q 'or new work arrives in a session with no task' .agents/skills/bonsai-start/SKILL.md internal/assets/tree/.agents/skills/bonsai-start/SKILL.md` 退出 0。
10. `grep -q 'Use when the user wants to start or resume bonsai task work\.$' .agents/skills/bonsai-start/SKILL.md && grep -q 'Use when the user wants to start or resume bonsai task work\.$' internal/assets/tree/.agents/skills/bonsai-start/SKILL.md` 退出 0。
11. `! grep -q 'The hook line is a pointer, not an instruction' docs/design-decisions.md` 退出 0，且 `grep -q 'The hook line is an instruction when a session has no task' docs/design-decisions.md` 退出 0。
12. `! grep -q 'anchor line' internal/task/session.go cmd/bonsai/hook_test.go` 退出 0。
13. `! grep -q 'anchor without a count' internal/task/session_test.go` 退出 0。
