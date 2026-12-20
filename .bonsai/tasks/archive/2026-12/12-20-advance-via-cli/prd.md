# PRD — skill 对 task.json 的写入改走 bonsai CLI

## Goal

skill 不再手写或手改 `task.json`：四次状态流转都由 `bonsai task advance` 完成，
`bonsai-plan` 建任务改用 `bonsai task new`。planning gate 由此在流程里真正生效，
「CLI 是 task.json 的唯一写入口」从注释变成事实。

| 位置 | 现状 | 改后 |
|---|---|---|
| bonsai-plan step 1 | 手建目录、手写 task.json | `bonsai task new <slug> <title>` |
| bonsai-plan step 6 | 批准后手改 status 为 coding | 批准后 `bonsai task advance <slug>`，过 planning gate |
| bonsai-code step 3 | 手改 status 为 reviewing | `bonsai task advance <slug>` |
| bonsai-review step 3 | 手改 status 为 finishing | `bonsai task advance <slug>` |
| bonsai-finish step 2 | 手改 status 为 finished 和 finishedAt | `bonsai task advance <slug>`（写入 finishedAt），再归档 |

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 1 与 step 6 的改写对象"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "step 3 的流转句"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "step 3 的流转句"}
{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "step 2 的流转与归档顺序：先 advance 再移目录"}
{"ref": "internal/task/advance.go", "reason": "advance 实际执行的 gate、写 finishedAt 与报错文本"}
{"ref": "internal/task/store.go#Store.New", "reason": "task new 的目录命名、校验与重复检测"}

失败处理——两种情况都不回退手改（已定）：

- `bonsai` 命令不存在：停下，询问用户并等待。
- `bonsai task advance` 被 gate 拦下：按报错修任务文档，重跑。

规则只写一处：AGENTS.md 的 harness block 声明「task.json 只由 CLI 写」和 `bonsai` 缺失时停下询问；
gate 拦下后的处理不另写——CLI 独占写入已排除手改，按报错修复重跑是默认行为。
各 phase skill 的步骤只写要跑的命令。

{"ref": "AGENTS.md", "reason": "harness block 的生命周期段，规则落点"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "措辞依据：单一来源、不复述环境、正向表述"}

### 附带改动（建议一并纳入）

- **harness block 加两行**：规则与失败处理。它是常驻上下文，skill 步骤被略读时规则仍在；
  也免去在五个 skill 里各写一遍。
- **README 补一段 `bonsai task` 用法**：skill 会在流程里自己运行这两个命令，`bonsai` 缺失时
  停下来询问——这是使用的人要知道的事实。
- **Go 守卫测试**（`internal/assets`）：断言四个 phase skill 都含 `bonsai task advance`、
  `bonsai-*` skill 都不含 `"status":`、harness block 含两个命令。与 `sync_test.go` 防 drift
  同一思路，让「不手改」由测试守住。

{"ref": "README.md", "reason": "Install 一节，补 task 命令的位置"}
{"ref": "internal/assets/sync_test.go", "reason": "守卫测试的现有风格与嵌入资产的读取方式"}
{"ref": "internal/assets/assets.go", "reason": "嵌入资产与 harness block 的读取入口、go generate 约定"}

## Non-goals

- 不改 CLI 行为：`cmd/` 与 `internal/task/` 不动（gate 条件、状态链、报错文本保持现状），
  也不给其余三次流转加机器 gate。
- 读取不改：`bonsai-start` 列任务和各处读 task.json 仍直接读文件，不引入 `task list` / `task status`。
- 不写回退分支：`bonsai` 不在 PATH 时没有「自查 gate 后手改」的路径，skill 里也不写 `go run` 之类的替代调用。
- subagent 定义（`.claude/agents/*.md`）不改：任务目录只读、流转归 dispatcher 的规则照旧。
- 不处理 bonsai 未安装的问题（装二进制在仓库之外）。
- README 的 Status 一节和 slash commands 措辞过时，不在本任务处理。
- 不改归档任务。

## Acceptance criteria

任务基线为提交 `277f661`。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等（第二次运行无 diff）。
2. 四个 phase skill 都执行 CLI：
   `grep -l "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md .agents/skills/bonsai-code/SKILL.md .agents/skills/bonsai-review/SKILL.md .agents/skills/bonsai-finish/SKILL.md`
   列出 4 个文件；`grep -n "bonsai task new" .agents/skills/bonsai-plan/SKILL.md` 有输出。
3. 手改措辞清零：
   `grep -rn '"status":' .agents/skills/bonsai-start .agents/skills/bonsai-plan .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish`
   无输出（改前 5 处）。
4. harness block（`internal/assets/harness.md`）含 `bonsai task new` 与 `bonsai task advance`，
   写明 task.json 只由 CLI 写，以及 `bonsai` 缺失时停下询问；AGENTS.md marker 之前的内容不变。
5. 嵌入副本与正本一致：
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过。
6. 守卫测试有正反两面：`go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI` 通过，
   其中一个用例给一份含 `"status":` 的 skill 夹具，断言被拒绝。
7. README 补充：`grep -n "bonsai task" README.md` 有输出，并写明 `bonsai` 缺失时 skill 停下询问。
8. CLI 零改动：`git diff --name-only 277f661 -- cmd internal/task` 为空。
9. 归档任务未动：`git diff --name-only 277f661 -- .bonsai/tasks/archive` 为空。
