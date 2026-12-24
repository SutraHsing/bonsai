# Implement — workflow-polish：标题改名、删除 task status、同步 hook 与 bonsai-start

按顺序逐项完成；每项完成判据成立才算完成。所有逐字文本以 `design.md` §2/§4/§5 为准，其余行为以 `prd.md` 与 `design.md` 为准。
任务 worktree 按仓库约定为 `../bonsai-worktrees/12-23-workflow-polish`（分支 `workflow-polish`，从最新 `main` 切出）；所有代码/资产正本修改与提交都在该 worktree，任务文档留在主检出 `.bonsai/tasks/12-23-workflow-polish/`。

1. **AGENTS.md 工作流块与标题 marker**：把根 `AGENTS.md` 中从 `# Bonsai Harness Workflow Instructions` 到文件尾的整段替换为 design.md §2 的逐字块（前面的标题与 Conventions 原样保留）。把 `internal/assets/assets.go` 的 `HarnessMarker` 值改为 `# Bonsai Workflow Instructions`；不加旧标题兼容。更新 `internal/assets/sync_test.go` 中唯一的旧标题字面量，改用 `HarnessMarker` 构造（或新标题）。
   ```ref
   {"ref": "AGENTS.md", "reason": "工作流块规范正本"}
   {"ref": "internal/assets/assets.go#HarnessMarker", "reason": "标题 marker 常量"}
   {"ref": "internal/assets/sync_test.go", "reason": "marker 识别测试的旧标题字面量"}
   ```
   判据：`grep -c '^# Bonsai Workflow Instructions$' AGENTS.md` 打印 `1`；`grep -n 'Bonsai Harness Workflow Instructions' AGENTS.md internal/assets/sync_test.go` 无匹配；`AGENTS.md` 标题到 EOF 与 design §2 逐字一致。

2. **改写 bonsai-start skill**：把 `.agents/skills/bonsai-start/SKILL.md` 整个文件替换为 design.md §5 的逐字文本（frontmatter 与末尾换行保留）。
   ```ref
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "入口 skill 正本"}
   {"ref": "internal/assets/skills_test.go", "reason": "skill 守卫测试"}
   ```
   判据：与 design §5 逐字一致；`grep -n 'bonsai task list' .agents/skills/bonsai-start/SKILL.md` 命中；`grep -n -- '--session' .agents/skills/bonsai-start/SKILL.md` 命中且 `--session` 在 `<task>` 之前；`grep -n 'bonsai task status' .agents/skills/bonsai-start/SKILL.md` 无匹配；`grep -n '| status | phase skill |' .agents/skills/bonsai-start/SKILL.md` 命中。

3. **同步嵌入资产**：在代码 worktree 运行 `go generate ./internal/assets`。预期只更新 `internal/assets/harness.md` 与 `internal/assets/tree/.agents/skills/bonsai-start/SKILL.md`（检查 `git status --short internal/assets`，若出现其它文件变化先查原因）。
   ```ref
   {"ref": "internal/assets/assets.go", "reason": "嵌入与生成约定"}
   {"ref": "internal/assets/sync/main.go", "reason": "go generate 同步入口"}
   {"ref": "internal/assets/harness.md", "reason": "嵌入工作流块产物"}
   {"ref": "internal/assets/tree/.agents/skills/bonsai-start/SKILL.md", "reason": "入口 skill 嵌入产物"}
   ```
   判据：`go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestSkillsWriteTaskJSONViaCLI'` 通过；再次 `go generate ./internal/assets` 不产生新 diff；`internal/assets/harness.md` 与 design §2 逐字一致；嵌入 skill 与 design §5 逐字一致。

4. **Hook 未绑定 anchor 行**：按 design.md §4 修改 `internal/task/session.go#SessionLine` 及函数注释：绑定分支保持不变；未绑定且有效 session 时 N>0 输出带 `<N> unfinished` 的 anchor 行、N=0 输出不带计数的 anchor 行，删除单任务列名字分支，保留 `unfinished()` 错误返回与无有效 session 静默。把 `cmd/bonsai/main.go` 的 `rootUsage` hook 描述行改为 design §4 的逐字文本。同步测试按 design §4：`internal/task/session_test.go` 的 `TestSessionLine` 更新未绑定断言/用例名（1 个、多个、stale、0 个、无 tasks 目录、无 session 静默）；`cmd/bonsai/hook_test.go` 更新 `TestHookSessionStartStdin` 的未绑定断言，改写 `TestHookSessionStartSilentWhenNothingToSay` 的两个场景、`TestHookSessionStartProjectAnchor` 的 unset/missing 子测试（期望 JSON 信封 anchor 并改名/改注释）、`TestHookSessionStartMCodePlainText` 的 no-tasks 子测试（期望纯文本 anchor，含结尾换行、无 `{`）及顶层注释；在 `TestBindUsageText` 增加 rootUsage hook 描述行断言；保留绑定、错误、其它平台 JSON 信封与无有效 session id 静默断言。
   ```ref
   {"ref": "internal/task/session.go#SessionLine", "reason": "未绑定输出实现与注释"}
   {"ref": "internal/task/session_test.go", "reason": "SessionLine 精确文案测试"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "hook 输出、静默与平台格式测试"}
   {"ref": "cmd/bonsai/main.go#rootUsage", "reason": "hook usage 描述行"}
   ```
   判据：PRD 验收 4 的三种格式全部成立，四类 hook 测试站点与 rootUsage hook 行断言均通过；`go test ./internal/task -run TestSessionLine -v` 与 `go test ./cmd/bonsai -run 'Hook|Bind' -v` 通过。

5. **删除 `bonsai task status`**：按 design.md §3 修改 `cmd/bonsai/main.go`：`rootUsage` 任务行改新值；`taskUsage` 删除 `status [task]` 行；`runTask` 删除 `status` dispatch；删除 `runStatus` 函数；保留 `taskArg`、`list`、`refs` 与 `new/advance/bind`。同步测试：`cmd/bonsai/hook_test.go` 的 rootUsage 断言改新任务行；`cmd/bonsai/advance_test.go` 删除 status usage 断言并更新注释；把其中 6 处 `task status` 断言改为读取并解析 `.bonsai/tasks/<dir>/task.json`（或等价 advance 输出断言），保持对 status/title/base/branch/worktree 记录及被拒绝 advance 不改变状态的原覆盖；`TestStatusWorktreeWithoutBranch` 改为不含 Status 含义的名字。确认 `grep -rn 'bonsai task status' cmd internal .agents README.md AGENTS.md` 无匹配。
   ```ref
   {"ref": "cmd/bonsai/main.go#runStatus", "reason": "待删除函数"}
   {"ref": "cmd/bonsai/main.go#runTask", "reason": "待删除 dispatch"}
   {"ref": "cmd/bonsai/main.go#taskUsage", "reason": "usage 行与 rootUsage"}
   {"ref": "cmd/bonsai/advance_test.go", "reason": "6 处 status 断言及 usage 测试"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "rootUsage 测试断言"}
   ```
   判据：PRD 验收 3 的 usage、`unknown task command "status"`、grep、`task list` 列格式全部成立；`go test ./cmd/bonsai -count=1` 通过。

## Verification

在任务 worktree 运行：

- `gofmt -l cmd internal`（输出为空）
- `go vet ./...`
- `go build ./...`
- `go test -count=1 ./...`
- `go generate ./internal/assets` 后再运行一次 `go generate ./internal/assets` 并确认无新 diff（`git diff --exit-code` 为空）
- `go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestSkillsWriteTaskJSONViaCLI'`
- `go test ./internal/task -run TestSessionLine -v`
- `go test ./cmd/bonsai -run 'Hook|Advance|Bind' -v`
- 构建 `$B`（`go build -o "$B" ./cmd/bonsai`）后按 PRD 验收 3 在临时目录验证 root/task usage、`task status` 报错与 `task list` 输出。

以上全部通过后，逐条走查 `prd.md` 的 Acceptance criteria 1–6，确认每条都成立。

## Rollback

- 未提交时按项回退：第 4 步 `git restore internal/task/session.go internal/task/session_test.go cmd/bonsai/hook_test.go`（含 `rootUsage` hook 行）；第 5 步 `git restore cmd/bonsai/main.go cmd/bonsai/advance_test.go cmd/bonsai/hook_test.go`（与第 4 步重叠的按项片段还原）；第 1–3 步 `git restore AGENTS.md .agents/skills/bonsai-start/SKILL.md internal/assets/assets.go internal/assets/sync_test.go` 后再运行 `go generate ./internal/assets`。
- 已提交后：`git revert` 本任务的提交（`git restore` 从 index 恢复，不能撤销已提交改动）。
- 本任务没有数据迁移；若在回滚前用新二进制运行过 `bonsai init/update`，需手动把对应项目的 AGENTS.md 还原为旧标题块。

## Dispatcher notes

- 工作目录：代码与资产正本改动都在任务 worktree `../bonsai-worktrees/12-23-workflow-polish`，任务文档在主检出；进入 coding 前按约定创建 worktree，并只在该 worktree 修改与提交；验证命令也在 worktree 运行。进入 coding 时用 `bonsai task advance --worktree ../bonsai-worktrees/12-23-workflow-polish 12-23-workflow-polish` 记录 worktree。
- 步骤 1–3 可连续做，生成资产后再做步骤 4–5；`internal/assets` 的预期 diff 只有 `harness.md` 与 `tree/.agents/skills/bonsai-start/SKILL.md`。
- process line 的 doc review 与 code review 都走 `dispatch`：文档写完后派发 `bonsai-doc-reviewer`（pointer dispatch + 任务目录 + 一两条会话备注），逐条评估并采纳成立的问题，再进入 coding；用户批准前不要 advance。
- 黑盒验收用 worktree 重新构建的 `$B`，不要依赖本机已安装的旧 `bonsai`（它仍带 `task status`）。
