# PRD — 术语统一:status / skill / subagent 单一名词

## Goal

每个阶段在三层讲同一个词根:`task.json` status 用状态名,phase skill 用同一阶段名,
subagent 用同一词根加 `-er` 的施事名词。具体:

- status：`executing` → `implementing`（其余不变）
- subagent：`bonsai-code` → `bonsai-implementer`、`bonsai-check` → `bonsai-reviewer`
  （文件名与 frontmatter `name:` 同步）
- 4 个 phase skill 与 `bonsai-start` 的名字不变，仅正文/description 里的旧名与
  "Executing phase" 措辞同步更新

统一后的对照：

| 阶段 | status | skill | subagent |
|---|---|---|---|
| 1 | `planning` | `bonsai-plan` | — |
| 2 | `implementing` | `bonsai-implement` | `bonsai-implementer` |
| 3 | `reviewing` | `bonsai-review` | `bonsai-reviewer` |
| 4 | `finishing` | `bonsai-finish` | — |
| 终态 | `finished` | — | — |

{"ref": "internal/task/task.go", "reason": "status 常量与 next 状态链的落点"}
{"ref": ".claude/agents/bonsai-code.md", "reason": "重命名为 bonsai-implementer 的源文件"}
{"ref": ".claude/agents/bonsai-check.md", "reason": "重命名为 bonsai-reviewer 的源文件"}
{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "status→skill 路由表"}
{"ref": "internal/assets/assets.go", "reason": "嵌入资产清单与 go generate 同步约定"}
{"ref": "internal/assets/init_test.go", "reason": "硬编码的嵌入 agent 路径断言"}

## Non-goals

- 不改 skill 层名称（`bonsai-plan` / `bonsai-implement` / `bonsai-review` /
  `bonsai-finish` / `bonsai-start` 不变）
- 不改流程语义与机制（用户闸门、dispatch 协议、gate 条件、skill 直接改 task.json
  的现状一概不变——改由 CLI 写入是另一个 task）
- 不改 `.bonsai/tasks/archive/` 下的历史任务文档：归档即冻结的历史记录
- 不做旧值 `executing` 的向后兼容或迁移工具：项目未发布、无消费项目；
  task.json 出现旧值时 `advance` 自然报无法推进
- 不改 README（未提及这些名字）

## Acceptance criteria

1. `go build ./... && go vet ./... && go test ./...` 通过，`gofmt -l cmd internal`
   为空，`go generate ./internal/assets` 幂等（第二次运行无 diff）。
2. 旧术语在代码与资产中清零：`grep -rnE "executing|bonsai-code|bonsai-check" cmd internal .agents .claude AGENTS.md`
   无输出（`internal/assets/tree` 已由 generate 重新生成）。
3. `internal/task/task.go`：常量 `StatusImplementing = "implementing"`，
   `next` 链为 `planning → implementing → reviewing → finishing → finished`；
   gate 与 advance 测试相应更新并通过。
4. agent 文件：`.claude/agents/bonsai-implementer.md`（frontmatter
   `name: bonsai-implementer`）与 `.claude/agents/bonsai-reviewer.md`
   （`name: bonsai-reviewer`）存在；旧文件 `bonsai-code.md`、`bonsai-check.md`
   不存在。
5. skill 文档：`bonsai-start` 路由表为 `implementing` → `bonsai-implement`；
   `bonsai-plan` step 6 设 `"status": "implementing"`；`bonsai-implement`
   description/step 2 写 `bonsai-implementer` 且 status 为 `implementing`；
   `bonsai-review` description/step 2 写 `bonsai-reviewer`。
6. `AGENTS.md` 生命周期行写为
   `planning → implementing → reviewing → finishing → finished`；嵌入副本
   `internal/assets/harness.md` 与 `internal/assets/tree/` 由
   `go generate ./internal/assets` 重新生成，`sync_test.go` 通过。
7. 嵌入资产清单只含新 agent 路径：`init` 测试断言的路径为
   `.claude/agents/bonsai-implementer.md` 与 `.claude/agents/bonsai-reviewer.md`，
   且 `bonsai init` 到临时目录不产生旧 agent 文件。
8. 既有安装的升级路径：以旧 agent 文件为基线的项目执行 `bonsai update` 时，
   未修改的 `bonsai-code.md` / `bonsai-check.md` 按退役资产删除，新 agent 文件
   安装（嵌入真实集在临时目录构造旧基线烟测，或等价测试）。
9. 当前任务自身状态迁移：本任务 `.bonsai/tasks/12-20-unify-terminology/task.json`
   若仍为旧值 `executing`，改为 `implementing`，保证新二进制的 `advance` 可继续。
10. `git diff` 不包含 `.bonsai/tasks/archive/` 的任何变更。
