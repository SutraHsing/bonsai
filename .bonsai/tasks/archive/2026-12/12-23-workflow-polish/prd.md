Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — 打磨 Bonsai 工作流文案与 CLI：标题改名、删除 task status、同步 hook 与 bonsai-start

## Goal

CLI 已经演进到 `bonsai task list`、`bonsai task new/advance/bind`、`bonsai task refs`，而 AGENTS.md 的工作流说明、SessionStart hook 与 `bonsai-start` skill 仍保留旧说法和不再需要的细节。本任务把这些工作流入口收敛到当前 CLI 和术语，并删除已被 `task list` 与直接读 `task.json` 覆盖的 `bonsai task status`：

- **标题与嵌入块**：AGENTS.md 块标题从 `# Bonsai Harness Workflow Instructions` 改为 `# Bonsai Workflow Instructions`；不做旧标题兼容（早期单人使用，直接替换）。`HarnessMarker` 同步新值，`go generate` 同步 `internal/assets/harness.md`。
- **AGENTS.md 块**：去掉 “harnessed by Bonsai” 开场和 inline refs 段落；保留任务位置说明，改用目录形式 `.bonsai/tasks/<dir>/`（`task.json` 仅由 CLI 写），查找任务仍走 `bonsai task list`；无 task 时明确 “Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.”；保留 phase skills、`/bonsai-start`、`bonsai` 缺失时停下询问、phase transition 暂停审批等规则。
- **CLI**：删除 `bonsai task status` 子命令（不新增 `show`，不保留别名），同步 root/task usage 与依赖它的测试。
- **Hook**：未绑定 session 的输出统一为 anchor 行：
  - 有未完成任务（N>0）：`[bonsai] no session task · <N> unfinished · follow Bonsai Workflow Instructions → /bonsai-start`
  - 无未完成任务：`[bonsai] no session task · follow Bonsai Workflow Instructions → /bonsai-start`
  - 绑定行、无有效 session id 的静默、错误行不变；单个未完成任务不再列任务名，0 个未完成时也不再静默。
- **bonsai-start skill**：列任务和按 slug 查找改用 `bonsai task list`；不写 task.json 路径与创建细节；bind 明确 MCode 需 `--session <sessionId>` 且在 `<task>` 之前；保留 status→phase skill 表格并明确状态来源与加载对应 skill。

```ref
{"ref": "AGENTS.md", "reason": "工作流块规范文本与旧标题"}
{"ref": "internal/assets/assets.go#HarnessMarker", "reason": "标题 marker 常量与嵌入块入口"}
{"ref": "internal/task/session.go#SessionLine", "reason": "SessionStart hook 未绑定行的实现"}
{"ref": "cmd/bonsai/main.go#runStatus", "reason": "待删除的 task status 命令"}
{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "待改写的入口 skill"}
```

## Non-goals

- 不兼容旧标题/旧安装块的 marker；不加 legacy marker 识别或迁移测试。
- 不新增 `task show` / `task info`，不给 `status` 保留别名。
- 不改 `bonsai task list` 的输出列：仍是 `目录名<TAB>状态<TAB>标题`，目录名不带 `.bonsai/tasks/` 前缀。
- 不改 `bonsai task new/advance/bind/refs` 的行为，不改 `task.json` 字段和写入规则。
- 不改 phase skills（`bonsai-plan` / `bonsai-code` / `bonsai-review` / `bonsai-finish`）、subagent 定义、README、归档任务。
- 不改 `bonsai init` / `update` 的输出文案（仍含 `AGENTS.md: harness block …`）以及内部 Go 标识符和 manifest 字段名。
- 不改 hook 的绑定态输出、平台判定、绑定文件格式和错误行格式。

## Acceptance criteria

`bonsai`（下文 `$B`）指在任务 worktree 中执行 `go build -o "$B" ./cmd/bonsai` 构建出的待测二进制；黑盒检查在临时目录进行。

1. **基础验证**：`go build ./... && go vet ./... && go test -count=1 ./...` 通过；`gofmt -l cmd internal` 输出为空；`go generate ./internal/assets` 再运行一次不产生 diff。
2. **AGENTS.md 与嵌入块**：
   - `grep -c '^# Bonsai Workflow Instructions$' AGENTS.md` 打印 `1`；`grep -n 'Bonsai Harness Workflow Instructions' AGENTS.md internal/assets/harness.md` 无匹配；
   - `AGENTS.md` 中从 `# Bonsai Workflow Instructions` 到文件尾的文本逐字等于 design.md 的 “AGENTS workflow block”；
   - 该块不含 `harnessed by Bonsai`、inline refs 说明，且包含 `.bonsai/tasks/<dir>/`、`task.json`、`bonsai task new`、`bonsai task advance`、`bonsai task list` 与 `Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.`；
   - `internal/assets/harness.md` 与该段逐字一致；`go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestSkillsWriteTaskJSONViaCLI'` 通过。
3. **删除 `task status`**：
   - `$B` 输出的 root usage 含 `task    task lifecycle: new, list, advance, bind` 且不含 `status`；`$B task` 的 commands 只含 `new`、`list`、`advance`、`bind`、`refs`，不含 `status [task]`；
   - `$B task status` 退出非 0，stderr 含 `unknown task command "status"`，stdout 为空；
   - `grep -rn 'bonsai task status' cmd internal .agents README.md AGENTS.md` 无匹配；
   - 临时项目 `$B task new demo Demo` 后，`$B task list` 打印 `<MM-DD-demo>\tplanning\tDemo`；
   - 原依赖 `task status` 的测试改用读取 `task.json` 或等价断言，仍覆盖 worktree/base/branch 记录，以及被拒绝的 advance 不改变任务状态等原行为；没有测试或帮助文本再调用 `task status`。
4. **Hook 未绑定行**：
   - `SessionLine` 对有效 session、无绑定时：
     - 1 个未完成：`[bonsai] no session task · 1 unfinished · follow Bonsai Workflow Instructions → /bonsai-start`
     - N>1 个未完成：`[bonsai] no session task · N unfinished · follow Bonsai Workflow Instructions → /bonsai-start`
     - 0 个未完成 / 无 tasks 目录 / binding 指向 finished 任务：`[bonsai] no session task · follow Bonsai Workflow Instructions → /bonsai-start`
   - 绑定行仍为 `[bonsai] session task: <dir> (<status>) → <phase skill>`；无有效 session id 仍静默；错误行仍为 `[bonsai] hook error: <error> · tell the user`；
   - `go test ./internal/task -run TestSessionLine -v` 与 `go test ./cmd/bonsai -run 'Hook|Bind' -v` 通过，覆盖以上情形；MCode 无任务时输出纯文本 anchor 行，worktree anchor 缺失时回退 cwd 输出 JSON 信封 anchor 行；`TestBindUsageText` 断言 rootUsage 的 hook 描述行（见 design §4）。
5. **`bonsai-start` skill 与嵌入副本**：
   - `.agents/skills/bonsai-start/SKILL.md` 逐字等于 design.md 的 “bonsai-start skill”；`internal/assets/tree/.agents/skills/bonsai-start/SKILL.md` 与之逐字相同；
   - 包含 `bonsai task list`、`bonsai task bind --session <sessionId> <task>`，不含 `bonsai task status` 或 `.bonsai/tasks/*/task.json`；保留 `| status | phase skill |` 表格，四行映射为 `planning`→`bonsai-plan`、`coding`→`bonsai-code`、`reviewing`→`bonsai-review`、`finishing`→`bonsai-finish`；
   - `grep -n -- '--session' .agents/skills/bonsai-start/SKILL.md` 命中且 `--session` 在 `<task>` 之前；
   - `go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestSkillsWriteTaskJSONViaCLI'` 通过。
6. **范围守卫**：`git diff --name-only main -- README.md .agents/skills/bonsai-plan .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish .claude/agents .zcode/agents .minimax/agents .bonsai/tasks/archive` 输出为空；hook 绑定输出的既有断言只做必要同步。
