# Implement — 编码阶段改名

按顺序逐项完成；每项的完成判据成立才算完成。`implement.md` 是产物名，保持不动。

1. **改 task 状态常量与状态链**（`internal/task/task.go`）：
   `StatusImplementing = "implementing"` → `StatusCoding = "coding"`，`next` 表的
   键与值同步改为 `StatusCoding`。
   {"ref": "internal/task/task.go", "reason": "status 常量与 next 链"}
   判据：`grep -nE "implementing|StatusImplementing" internal/task/task.go` 无输出；
   `go test ./internal/task/...` 通过（常量改名会连带编译错误，先看过第 2 项）。

2. **更新 task 包测试**（`internal/task/task_test.go`）：`StatusImplementing` 引用
   改为 `StatusCoding`；测试名与注释中的 "implementing" 改为 "coding"
   （`gateFiles` 注释、`TestAdvanceLifecycle` 表项、`TestPlanningGate` 期望、
   `TestResolve` / `TestListSkipsArchive` 夹具）。
   {"ref": "internal/task/task_test.go", "reason": "引用旧常量的测试夹具与断言"}
   判据：`go test ./internal/task/...` 通过。

3. **重命名编码阶段 skill**：`git mv .agents/skills/bonsai-implement
   .agents/skills/bonsai-code`；更新 `.agents/skills/bonsai-code/SKILL.md`：
   - frontmatter `name: bonsai-code`；
   - description：`Coding phase of an active task: dispatch the bonsai-coder subagent
     to work the implement.md checklist. Use when task status is coding.`；
   - step 2 的 `bonsai-implementer` 改为 `bonsai-coder`。
   并把符号链接 `.claude/skills/bonsai-implement` 换成 `.claude/skills/bonsai-code`，
   指向 `../../.agents/skills/bonsai-code`。
   判据：`.agents/skills/bonsai-code/SKILL.md` 存在且内容符合；
   `git ls-files -s .claude/skills` 可见 `bonsai-code` 符号链接目标为
   `../../.agents/skills/bonsai-code`（或 `readlink` 验证），旧目录与旧链接不存在。

4. **重命名 subagent 文件**：`git mv .claude/agents/bonsai-implementer.md
   .claude/agents/bonsai-coder.md`；frontmatter `name: bonsai-coder`；description
   中的 "bonsai-implement phase skill" 改为 "bonsai-code phase skill"。正文其余不变。
   判据：文件存在、`name:` 与 description 正确，旧文件不存在。

5. **更新其余 skill 文档**（`.agents/skills/` 下）：
   - `bonsai-start/SKILL.md` 路由表 `implementing` / `bonsai-implement` →
     `coding` / `bonsai-code`；
   - `bonsai-plan/SKILL.md`：step 6 的 `"status": "implementing"` → `"status": "coding"`、
     `bonsai-implement skill` → `bonsai-code skill`；开头 "implement and review
     phases" → "coding and review phases"；refs 段 "the implementer builds"
     → "the coder builds"；
   - `bonsai-review/SKILL.md` 检查无旧阶段名引用（预期无需改动）。
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "status→skill 路由表"}
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 6 状态值与阶段措辞"}
   判据：验收 2 的 grep 在 `.agents` 下无输出。

6. **改 AGENTS.md**：阶段 skill 列表改为
   `bonsai-plan → bonsai-code → bonsai-review → bonsai-finish`；生命周期行改为
   `planning → coding → reviewing → finishing → finished`。
   {"ref": "AGENTS.md", "reason": "harness block 的阶段列表与生命周期行"}
   判据：`grep -n "bonsai-code\|coding" AGENTS.md` 命中两行，旧词无输出。

7. **重新生成嵌入副本**：运行 `go generate ./internal/assets`；`tree/` 中出现
   `.agents/skills/bonsai-code/SKILL.md` 与 `.claude/agents/bonsai-coder.md`，旧路径
   移除；`harness.md` 更新。
   {"ref": "internal/assets/assets.go", "reason": "go generate 同步约定与嵌入清单"}
   判据：第二次运行 `go generate ./internal/assets` 无 diff；`go test ./internal/assets -run TestSync` 通过。

8. **更新资产测试**：
   - `internal/assets/init_test.go`：`wantSkills` 中 `bonsai-implement` →
     `bonsai-code`；清单断言路径改为 `.claude/agents/bonsai-coder.md`、
     `.claude/agents/bonsai-reviewer.md`（必要时加 `.agents/skills/bonsai-code/SKILL.md`），
     文件数仍为 10；
   - `internal/assets/update_test.go` 的 `TestUpdateAgentRename`：`newAgents` map 与
     `wantWritten` 改为 `.claude/agents/bonsai-coder.md` 与
     `.claude/agents/bonsai-reviewer.md`，注释同步；保留旧基线路径的运行时拼接方式，
     不引入验收 2 的旧词字面量。
   {"ref": "internal/assets/init_test.go", "reason": "wantSkills 与嵌入式路径断言"}
   {"ref": "internal/assets/update_test.go", "reason": "改名升级测试的期望与夹具"}
   判据：`go test ./internal/assets/...` 全部通过。

9. **旧术语清零与全套验证**：按 Verification 节逐条跑完并全部通过。

## Dispatcher notes（subagent 不执行）

- 本任务自身的 `.bonsai/tasks/12-20-code-naming/task.json` 若仍是旧值
  `"implementing"`，dispatcher 将其改为 `"coding"`（保留 title），保证新二进制
  `bonsai task advance` 可继续推进。
- 完成后由 dispatcher 汇总、确认提交，再进入 review 阶段。

## Verification

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"
go generate ./internal/assets && test -z "$(git status --porcelain internal/assets/tree internal/assets/harness.md | grep -v '^[AMDR]')"
grep -rnE "implementing|bonsai-implement|implementer|implement phase|implement and review" cmd internal .agents .claude AGENTS.md
git diff --name-only -- .bonsai/tasks/archive   # 必须为空
```

（`go generate` 幂等性：generate 后复位/观察 `git status`，再跑一遍确认无新变化。）

## Rollback

- 未提交时：`git checkout -- internal .agents .claude AGENTS.md` 恢复已跟踪文件，
  `git clean -fd internal/assets/tree .agents/skills/bonsai-code .claude/agents`
  清掉重命名/生成产生的未跟踪文件与符号链接；本任务 `task.json` 改回 `implementing`。
- 已提交后：`git revert <commit>`（改名与内容改动在同一提交内可整体回退）。
