# PRD — 任务基线：进入 coding 时记下 base 与分支，task.json 改为展开格式

## Goal

任务进入 coding 时记下它的改动从哪里开始——基线提交 `base` 和所在分支 `branch`——
review 阶段审的是 base 之后的全部改动。审查对象从此不依赖「dispatcher 有没有在派发前
提交」，也不再靠 dispatch 备注手写提交范围。同一个闸门上，bonsai-plan 先和开发者确定
改动落在哪个分支。顺带把 `task.json` 从单行改成展开格式。

根因：reviewer 的规则（`Run git status and git diff yourself`）是 v1 资产带过来的，
当时审查前没有提交。`f032479` 把提交检查点加到派发 reviewer 之前，这条规则和
bonsai-review 第 2 步没有跟着改：提交之后工作区只剩任务目录，按字面执行的 reviewer
审到的是空 diff。

选基线的标准：让 reviewer 审的 diff 等于这个任务的分支带进主干的 diff——用 MR 的项目里
就是 MR 的 diff。它从任务分支与主干的共同祖先算起，`base` 扮演这个祖先——所以除非任务
叠在未合并的工作上，每个任务都从主干出发。

| 位置 | 现状 | 改后 |
|---|---|---|
| `task.json` | status、title、finishedAt；单行 | 增加 `base`（完整提交 SHA）与 `branch`，进入 coding 时由 CLI 写入一次，之后的流转不改写；文件改为展开格式（两个空格缩进、末尾换行，与 `.bonsai/assets.json` 一致） |
| `bonsai task advance`（planning → coding） | 过 gate 后只改 status | 过 gate 后读 HEAD 与当前分支并记录；HEAD 解析不了则流转失败，不写文件 |
| `bonsai task advance` 的输出、`bonsai task status` | 只报状态；状态与标题 | 同时报出 base 与 branch |
| bonsai-plan 第 6 步 | 呈现任务文档，批准后 advance | 批准前先确定改动落在哪个分支；批准后先执行 git 操作，再 advance |
| bonsai-review 第 2 步、bonsai-reviewer | 审 working-tree diff | 审 base 之后的全部改动：`git diff <base>` 加未跟踪文件 |
| AGENTS.md 项目约定 | 没有分支约定 | 加一行 `Tasks branch from main.`（访谈已定：在分支上开发，不走 MR；分支名不限格式） |

{"ref": "internal/task/task.go#Task", "reason": "task.json 的 schema，新增两个字段"}
{"ref": "internal/task/store.go#Store.Save", "reason": "task.json 的唯一写入口，格式的改动位置"}
{"ref": "internal/task/advance.go#Store.Advance", "reason": "planning → coding 的流转，记录 base 的位置"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "advance 的输出"}
{"ref": "cmd/bonsai/main.go#runStatus", "reason": "status 的输出"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 6 步：批准进入 coding 的停顿点"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 2 步的审查对象"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "审查对象规则的正本"}
{"ref": "AGENTS.md", "reason": "项目约定，分支约定的落点"}

### 分支检查的行为（bonsai-plan）

进入 coding 前的那次批准本来就是停顿点，`base` 也在这时记录，所以分支的决定放进同一个
停顿点，不增加新的停顿。

- 先读分支状态：当前分支、HEAD、未提交的改动。
- 分支名的格式不由 Bonsai 限定：约定里写了格式就照它命名，没写就由开发者按自己的习惯
  命名——skill 只负责问，推荐用 slug。
- AGENTS.md 写了分支约定，且在主干上、除任务目录外没有未提交的改动：照约定执行；批准
  摘要里写明分支。约定没给分支名格式时，只多问一个分支名。
- 其余情况问一句，带推荐项：
  - 在主干上，没有约定：推荐开分支，名字由开发者定，并说明在 AGENTS.md 写一行约定
    以后不用每次定；
  - 在别的分支上：推荐切回主干并更新，除非本任务叠在它未合并的改动上；
  - 那个分支属于一个未完成的任务：推荐先处理那个任务；
  - 有无关的未提交改动：推荐先提交或 stash——它们会进审查范围；
  - detached HEAD：推荐开分支。
- 开发者同意后，dispatcher 自己执行 git 操作（切分支、开分支），然后才 advance。
  CLI 只读 git、不写 git。

### 审查对象

- `git diff <base>`——基线对工作区，已提交的编码改动、未提交的审查修复、跳过提交的情况
  都在内——加上 `git status` 列出的未跟踪文件，任务目录除外。二次审查是同一条命令。
- reviewer 先确认自己在任务的 `branch` 上，不在就停下来报告。
- `task.json` 没有 `base` 时由 dispatch 指明基线，reviewer 不猜。

### 失败处理（已定）

HEAD 解析不了（不在 git 仓库、没有 git、仓库还没有提交）：`advance` 失败，报错点名原因，
task.json 不变。不留空继续——留空等于回到「审查对象没定义」。开发者处理后再跑。

{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "守住新契约的测试沿用现有守卫的写法"}

### 本任务自身

本仓库的约定从本任务起生效：改动落在从 `0d6ba26` 开出的分支上，分支名由开发者在进入
coding 时定，审查对象是这个分支相对 `0d6ba26` 的改动。本任务在旧 CLI 下进入 coding，
`task.json` 里不会有 `base`，正是上面「由 dispatch 指明基线」那一种情况。

## Non-goals

- CLI 不写 git：不开分支、不切分支、不改历史；gate 也不强制分支策略——在不在主干、
  工作区干不干净，由开发者在闸门处决定。
- 不动提交检查点：仍是先提交后审查，裁决时 `git diff` 恰好是 reviewer 的修复。
- 不处理任务中途混进来的无关提交，它们会进入审查范围。
- 不做恢复会话时的分支核对：bonsai-start 路由时不检查是否在任务的分支上，只有 reviewer 核对。
- finish 阶段把分支合回主干并推送，不在本任务：按现有规则，推送只在用户要求时进行。
- 不迁移已有的 `task.json`：归档任务不动，其余文件在下一次写入时自然变成展开格式。
- 不改 `task new`、状态链和 planning gate 的文件条件。
- 不做 stacked MR 的工具支持，不用 worktree，不在 finish 清理分支。
- 不改归档任务。
- README 不动（编码期间用户裁决）：行为改动较小，README 不必逐项记。

## Acceptance criteria

任务基线为提交 `0d6ba26`。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等（第二次运行无 diff）。
2. schema：`grep -nE 'json:"(base|branch),omitempty"' internal/task/task.go` 输出 2 行。
3. 展开格式：`go test ./internal/task -count=1 -run TestNew -v` 通过，断言的是两个空格
   缩进、末尾换行的完整文件；`grep -rn "compact" internal/task` 无输出。
4. `internal/task` 的测试覆盖四种情形，`go test ./internal/task -count=1 -v` 通过：
   进入 coding 时记下 base（等于 `git rev-parse HEAD`）与 branch；coding 之后的流转不改写
   这两个字段；HEAD 解析不了（不在 git 仓库、仓库没有提交、PATH 上没有 git 各一例）时报错
   且 task.json 不变；detached HEAD 时 branch 为空、base 照记。
5. 旧措辞清零：
   `grep -rn "working-tree diff" .agents/skills/bonsai-start .agents/skills/bonsai-plan .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish .claude/agents`
   无输出；`grep -c "git diff <base>" .claude/agents/bonsai-reviewer.md` 至少为 1。
6. bonsai-plan 在 advance 之前确定分支，且不写死分支名格式：
   `grep -n "branch convention" .agents/skills/bonsai-plan/SKILL.md` 有输出，命中行在
   `bonsai task advance` 所在行之前；上面五种情况各有推荐项（通读核对）；
   `grep -n "feat/" .agents/skills/bonsai-plan/SKILL.md` 无输出。
7. 守卫测试守住新契约：`go test ./internal/assets -run TestTaskBaseContract -v` 通过，
   每条规则各有一个反例夹具。
8. 嵌入副本与正本一致：
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过；原有守卫 `go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI` 仍通过。
9. AGENTS.md：`git diff 0d6ba26 -- AGENTS.md` 只有 marker 之前新增的一行
   `Tasks branch from main.`，harness block 不变。
10. README 未动：`git diff --name-only 0d6ba26 -- README.md` 无输出。
11. 归档任务未动：`git diff --name-only 0d6ba26 -- .bonsai/tasks/archive` 为空。
