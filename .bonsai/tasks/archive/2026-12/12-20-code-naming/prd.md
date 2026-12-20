# PRD — 编码阶段改名:coding / bonsai-code / bonsai-coder

## Goal

解除阶段词与任务文档 `implement.md` 的四重撞名：status、skill、subagent 三层统一改用
code 词根，`implement.md` 保留为跨阶段任务产物的名字。

| 阶段 | status | skill | subagent | 产物 |
|---|---|---|---|---|
| 1 | `planning` | `bonsai-plan` | — | `prd.md`、`design.md` |
| 2 | `coding` | `bonsai-code` | `bonsai-coder` | 消费 `implement.md` |
| 3 | `reviewing` | `bonsai-review` | `bonsai-reviewer` | — |
| 4 | `finishing` | `bonsai-finish` | — | — |
| 终态 | `finished` | — | — | — |

具体改动：

- status 值 `implementing` → `coding`（常量 `StatusCoding`）
- skill `bonsai-implement` → `bonsai-code`（目录、frontmatter `name:`、
  `.claude/skills` 符号链接）
- subagent `bonsai-implementer` → `bonsai-coder`（文件、frontmatter `name:`、
  description 中的 phase skill 名）
- 其余 skill / AGENTS.md 中引用旧阶段名、旧状态词的措辞同步更新
- `implement.md` 不改名、不改结构

{"ref": "internal/task/task.go", "reason": "status 常量与 next 状态链的落点"}
{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "status→skill 路由表;路径本身不变"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 6 写状态的任务文档协议;含 implement phase 措辞"}
{"ref": "AGENTS.md", "reason": "harness block 中的阶段 skill 列表与生命周期行"}
{"ref": "internal/assets/assets.go", "reason": "嵌入资产清单与 go generate 同步约定"}
{"ref": "internal/assets/init_test.go", "reason": "wantSkills 与嵌入 agent 路径断言"}
{"ref": "internal/assets/update_test.go", "reason": "TestUpdateAgentRename 的改名升级测试"}

## Non-goals

- 不改 `implement.md` 的文档名或结构（`prd.md` / `design.md` / `implement.md`
  保持原样）
- 不改 `planning` / `reviewing` / `finishing` / `finished` 的名称，也不改
  `bonsai-review` / `bonsai-reviewer`
- 不改流程语义：用户闸门、dispatch 协议、gate 条件、skill 直接改 `task.json` 的现状
  一概不变
- 不改 CLI 命令；不改测试语义（仅随之更新名称引用与夹具）
- 不改归档任务（含 `12-20-unify-terminology`，归档即冻结历史）
- 不做旧 status 值 `implementing` 的兼容或迁移：未发布、无消费项目；
  `advance` 遇旧值自然报无法推进

## Acceptance criteria

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，
   `gofmt -l cmd internal` 为空，`go generate ./internal/assets` 幂等
   （第二次运行无 diff）。
2. 旧阶段术语清零：`grep -rnE "implementing|bonsai-implement|implementer|implement phase|implement and review" cmd internal .agents .claude AGENTS.md`
   无输出（`implement.md` 作为产物名允许且应保留）。
3. `internal/task/task.go`：常量 `StatusCoding = "coding"`，`next` 链为
   `planning → coding → reviewing → finishing → finished`；`task_test.go`
   的夹具、表项、注释同步更新并通过。
4. skill：`.agents/skills/bonsai-code/SKILL.md` 存在且 frontmatter
   `name: bonsai-code`，description 为 Coding phase、派发 `bonsai-coder`、
   使用条件 `task status is coding`，step 2 写 `bonsai-coder`；旧目录
   `.agents/skills/bonsai-implement/` 不存在；符号链接
   `.claude/skills/bonsai-code` 指向 `../../.agents/skills/bonsai-code`，旧链接
   `.claude/skills/bonsai-implement` 不存在。
5. subagent：`.claude/agents/bonsai-coder.md` 存在且 frontmatter
   `name: bonsai-coder`，description 写明由 `bonsai-code` phase skill 派发；
   旧文件 `.claude/agents/bonsai-implementer.md` 不存在。
6. 其余文档：`bonsai-start` 路由表为 `coding` → `bonsai-code`；
   `bonsai-plan` step 6 设 `"status": "coding"` 并指向 `bonsai-code` skill，
   正文的 "implement and review phases" → "coding and review phases"、
   "the implementer builds" → "the coder builds"。
7. `AGENTS.md` 阶段 skill 列表为
   `bonsai-plan → bonsai-code → bonsai-review → bonsai-finish`，生命周期行为
   `planning → coding → reviewing → finishing → finished`；嵌入副本
   `internal/assets/harness.md` 与 `internal/assets/tree/` 由
   `go generate ./internal/assets` 重新生成，`sync_test.go` 通过。
8. 嵌入清单与 init 测试：`wantSkills` 含 `bonsai-code` 不含旧名；清单断言路径为
   `.claude/agents/bonsai-coder.md` 与 `.claude/agents/bonsai-reviewer.md`、
   `.agents/skills/bonsai-code/SKILL.md`（文件数仍为 10）；
   `TestInitFreshProject` 通过（含新符号链接断言）。
9. 升级测试：`TestUpdateAgentRename` 更新为断言新集写入
   `bonsai-coder.md` 与 `bonsai-reviewer.md`、基线中的旧 agent 文件被删除、
   无冲突；`go test ./internal/assets/...` 通过（测试源码不出现验收 2 的旧词
   字面量）。
10. dispatcher 同步：本任务自身 `.bonsai/tasks/12-20-code-naming/task.json`
    若为旧值 `implementing`，改为 `coding`；`git diff --name-only -- .bonsai/tasks/archive`
    为空。
