# PRD — 建任务移到 bonsai-start

## Goal

新工作打开任务的那一步（`bonsai task new`）从 bonsai-plan 搬到 bonsai-start：会话任务的建立——
选一个已有任务，或新建一个——由入口 skill 一处负责。bonsai-plan 从面谈开始，不再建任务；
写任务文档与 `bonsai task advance` 仍留在 bonsai-plan（已定）。`bind` 与 hook 不在本任务。

| 位置 | 现状 | 改后 |
|---|---|---|
| bonsai-start step 1 | 只选已有任务或列出清单；新任务由 plan 的 step 1 创建 | 选了新工作：运行 `bonsai task new <slug> <title>`，新任务即会话任务，再按状态路由 |
| bonsai-plan step 1 | **Open the task.** 运行 `bonsai task new` | 删除；step 2–7 依次前移为 1–6 |
| bonsai-plan description | `Use when new work arrives and this session has no task, or the session task is in planning.` | `Use when the session task is in planning.` |
| README Install 一节 | `The phase skills run them for you` | `The skills run them for you` |
| 守卫测试 `taskJSONWriters` | 断言 bonsai-plan 含 `bonsai task new` | 断言 bonsai-start 含它，且其余 bonsai-* skill 都不含 |

{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "step 1 的改写对象"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 1 的删除对象；description 与 step 7 的 advance 保持不动"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "把 bonsai task new 钉在 bonsai-plan 上的守卫，规则与夹具一起搬"}
{"ref": "README.md", "reason": "Install 一节末段的措辞"}
{"ref": "AGENTS.md", "reason": "harness block 已写明 /bonsai-start 的两种建立方式，不需改动"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "措辞依据：单一来源、不复述环境、正向表述"}

随搬动定下的三处行为（默认采用，可在此否决）：

- **slug 与 title**：从用户的请求得出，直接建任务；请求还不足以给任务命名时，先问清工作内容再建。
- **`task new` 失败**（如同日同名任务已存在）：说明原因，然后落到未完成任务清单。
- **plan 的入口守卫**：没有处于 planning 的会话任务却被进入时，转去 bonsai-start，不在 plan 里建任务。

改完后的两份 skill 文本以 implement.md 的条目为准，逐字采用。

## Non-goals

- 不改 CLI 行为：`cmd/` 与 `internal/task/` 不动。
- `bonsai task advance` 留在 bonsai-plan 的最后一步，不搬。
- 不做 planning skill 的可替换、可插拔（已搁置）。
- 不改任务文档格式：小任务单文档另开任务。
- subagent 定义（`.claude/agents/*.md`、`.zcode/agents/*.md`）与 AGENTS.md harness block 不改。
- 不改归档任务。

## Acceptance criteria

`<base>` 取本任务 `task.json` 的 `base`。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等（第二次运行无 diff）。
2. `bonsai task new` 只出现在入口 skill：
   `grep -l "bonsai task new" .agents/skills/bonsai-*/SKILL.md` 只列出 `bonsai-start/SKILL.md`。
3. bonsai-start 的 step 1 含 `bonsai task new`，路由表仍把 `planning` 指向 bonsai-plan：
   `grep -n "bonsai task new" .agents/skills/bonsai-start/SKILL.md` 命中 step 1；
   `grep -n "bonsai-plan" .agents/skills/bonsai-start/SKILL.md` 命中路由表。
4. bonsai-plan 不再建任务，步骤从面谈开始：
   `grep -c "bonsai task new" .agents/skills/bonsai-plan/SKILL.md` 输出 0；
   `grep -n "^[0-9]\." .agents/skills/bonsai-plan/SKILL.md` 恰好 1–6 六行；
   `grep -n "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md` 命中第 6 步。
5. bonsai-plan 的 description 为 `Use when the session task is in planning.`。
6. 守卫测试有正反两面：`go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI -v` 通过，
   其中既有「bonsai-start 缺 `bonsai task new`」被拒绝的用例，也有「bonsai-plan 仍带它」被拒绝的用例。
7. 嵌入副本与正本一致：
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过。
8. README 措辞：`grep -n "The skills run them for you" README.md` 有输出。
9. CLI 零改动：`git diff --name-only <base> -- cmd internal/task` 为空。
10. 归档任务未动：`git diff --name-only <base> -- .bonsai/tasks/archive` 为空。
11. dogfood（dispatcher 在编码完成后执行）：先 `go install ./cmd/bonsai`，再在仓库根目录运行
    `bonsai update`，退出码 0 且输出不含 `conflict`；`ls .zcode/agents` 仍列出 2 个文件。
