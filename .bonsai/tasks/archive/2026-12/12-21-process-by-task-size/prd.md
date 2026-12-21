Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch

# PRD — 流程随任务大小伸缩：审核与 design.md 在计划阶段决定，记在 prd.md 第一行；检查只写一次

## Goal

两件事让流程随任务的大小和要紧程度伸缩。

**查多少。** 现在每个任务都一样：技能里没有“任务文档独立审核”这一步（此前有过两次，是用户当场
要求的）；代码审查一律派 reviewer。改后，计划阶段为每个任务决定文档审核取哪一档（不审、问用户、
直接审），代码审核取哪一档（自查、派 reviewer），记在 `prd.md` 第一行；之后的阶段照这一行做，
不重新判断。

**写多少。** 2026-12-20 归档的三个小任务各带全三份文档，204–293 行，而 bonsai-plan 第 2 步早已
写着 `design.md` 只在有取舍时才写——没有说出口的判断不会被执行。另外量了两个只写两份文档的小任务
（start-opens-task 共 186 行，hook-error-context 共 207 行），文档量在两处，都与文件个数无关：
同一个检查写了三遍（验收标准、条目判据、Verification 各一遍）；小任务的 Goal 一节写成了设计
（改动对照表和行为细节）。改后：写不写 `design.md` 在 PRD 确认时说出来并记在第一行；同一个检查、
同一段逐字文本只写一次。

| 位置 | 现状 | 改后 |
|---|---|---|
| `prd.md` 第一行 | 标题 | 标题之前多一行 `Process: …`，记录文档、文档审核、代码审核三项 |
| `bonsai-plan` 第 1 步 | 写完 `prd.md` 暂停，问是否继续 | 写 `prd.md` 时同时定下第一行；暂停时连同第一行一起呈现，用户可以否决其中任何一项 |
| `bonsai-plan` 第 1、3 步 | 验收标准通常拿第 1 条写整体命令；`implement.md` 每项重抄一遍检查；Verification 再抄一遍 | 同一个检查只写一次：验收标准只写本任务的检查，条目的判据指向验收标准或 Verification，Verification 只写整体命令；并点名 Dispatcher notes 一节：bonsai-code 把决定和自查记进去，bonsai-review 读它 |
| `bonsai-plan` 新增的第 5 步 | 技能里没有文档审核 | 第一行的文档审核是“直接审”时，派 `bonsai-doc-reviewer` 读一遍；逐条判断它报告的问题，改完文档再往下走 |
| `bonsai-code` 第 3 步 | 提出提交，问用户是否派 reviewer | 先读第一行里代码审核那一格，把实际改动和计划比一下并给出建议，再照旧问用户；不派 reviewer 只在用户发话时成立 |
| `bonsai-review` | 一进来就派 reviewer | Dispatcher notes 里记了用户选的自查时不派，直接问是否收尾；description 写明这两种情况 |
| `bonsai-doc-reviewer` 的定义 | 没有 | 新增。只读的第二读者：读文档和 ref，报告后面的阶段会在哪里做错或只能靠猜，不改任何文件 |
| 守卫与清单测试 | — | 新增 `TestProcessContract`；安装清单的文件数从 16 改为 20、从 12 改为 14；列举 agent 文件名的测试加上新文件 |
| CLI、coder 与 reviewer 的定义 | — | 不改 |

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 1、3 步与新增第 5 步的改动正本"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "第 3 步的改动正本"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "自查那一条路的改动正本"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "新定义照它的结构写：frontmatter、派发只带路径、Rules、Return"}
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "按目录渲染每个定义，新文件不需要改这里的代码"}
{"ref": "internal/assets/init_test.go", "reason": "安装清单文件数的断言与列举 agent 文件的清单"}
{"ref": "cmd/bonsai/main_test.go", "reason": "安装清单文件数的断言与列举 agent 文件的清单"}
{"ref": "internal/assets/update_test.go#TestUpdateAgentRename", "reason": "旧基线同样不含新 agent，期望写入的文件要加上它"}
{"ref": "internal/assets/base_test.go#baseContract", "reason": "守卫的写法：规则函数加逐条反例"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "必须继续通过的守卫"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate：从根目录正本重建嵌入副本"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "技能与 agent 文本的写法依据"}
{"ref": ".bonsai/tasks/archive/2026-12/12-20-code-naming/design.md", "reason": "阶段词与产物词分离的规则：新 agent 叫 bonsai-doc-reviewer、不叫 bonsai-plan-reviewer 的依据"}
{"ref": ".bonsai/tasks/archive/2026-12/12-20-start-opens-task/implement.md", "reason": "同一个检查写三遍的实例：第 1–3 项的判据与 Verification 重复了 prd.md 的验收标准 2–4"}

`idea.md` 是 2026-12-21 的讨论记录；与本文不一致的地方以本文为准。

### 第一行的形式

```markdown
Process: <文档> · doc review: <档> · code review: <档>
```

- `<文档>`：任务会有的文档，`prd.md + implement.md`，写了设计时再加 `+ design.md`。
- `doc review`：`skipped (<理由>)`、`ask (<理由>)`、`dispatch`。`ask` 得到回答之后，这一格改成
  选定的档。
- `code review`：`self-check (<理由>)`、`dispatch`。

两个例子：

```markdown
Process: prd.md + implement.md · doc review: skipped (skill wording, guarded by greps) · code review: self-check (one guard test)
Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch
```

固定以 `Process:` 开头，是为了归档之后能用一条命令查出每个任务当时走了哪种流程。

### 判断怎么做

- **依据是出错的代价。** 文档写错：coder 照错的文档写出错的代码，最好情况是 reviewer 发现，
  最坏情况是合进 `main`。代码审核该派 reviewer 而没派：缺陷进 `main`。代价低才取轻的一档。
- **不看行数。** 编码之前不知道行数；改动小但位置要紧的任务，审核却要做全。这正是文档审核和
  代码审核分开判断的原因。
- **拿不准取重的一档。** 重的一档是：写 `design.md`（有边界或取舍时）、文档审核直接审、代码审核
  派 reviewer。
- **取轻的一档要写理由**，写在第一行的括号里。`ask` 是拿不准时把决定交给用户，也写理由。

### 默认采用、可在此否决

以下是随三个决定定下的做法。每一条写明是什么、为什么、对你意味着什么。

1. **第一行叫 `Process:`，放在 `prd.md` 的第一行，标题之前。**
   为什么：判断只做一次、记在任务文档的第一行，换会话或上下文压缩之后的 agent 读它，不重新判断。
   对你意味着：每个任务的 `prd.md` 第一行不再是标题。
2. **写不写 `design.md`，在 PRD 确认那个暂停里说出来，并记在第一行的 `<文档>` 里。规则本身不变：
   有包边界、对外契约或真正的取舍时才写。**
   为什么：这条规则技能里早就有，但 2026-12-20 归档的每个任务都带了 `design.md`。说出来才能被
   否决，记下来之后没人会因为它不在而补写。
   对你意味着：PRD 确认时你会听到“这个任务不写 design.md”或“写”，可以否决。
3. **同一个检查、同一段逐字文本只写一次。** 具体是：
   - `prd.md` 的验收标准：只写本任务自己的改动带来的检查，每条是一个可以运行的命令加预期
     结果。整体命令不在这里重复。
   - `implement.md` 的条目：写改什么。完成判据写它满足验收标准的第几条，或 Verification 的哪
     一行；两者都没有覆盖的中间检查，才写在条目里。
   - 逐字文本：只写一处——有 `design.md` 时在它里面，否则在 `implement.md` 的条目里。`prd.md`
     写目标和检查，不抄文本。
   - Verification：先是整体命令（build、vet、test、格式、生成幂等），这是它们唯一被写下来的
     地方；最后一句是“再逐条运行 `prd.md` 的验收标准”。
   为什么：量出来的第一处重复就是这个。写成一处之后文档变短，审查时改一条检查也只改一处。
   对你意味着：读 `implement.md` 时要对照 `prd.md` 的验收标准编号。按 start-opens-task 的行数
   粗估，小任务的文档从大约 190 行降到 150–160 行——这是推算，没有实测；剩下的是逐字文本和
   检查本身，再往下减就要少写内容，不是少写重复。
4. **文档审核的时间。** `ask`：在 PRD 确认那个暂停里，连同第一行一起问用户，回答之后把第一行
   改成选定的档。`dispatch`：在全部文档写完之后、确定代码落点和请求批准之前做。做法是派发时
   只给任务目录路径和一两句备注，它报告问题，dispatcher 逐条判断是否成立、改文档，然后往下走。
   为什么：沿用 2026-12-20 两次实际做法里有效的顺序——审在批准之前，发现的问题能进文档。
   对你意味着：直接审的任务，批准之前多一轮子代理运行和一份发现清单。
5. **代码审核。** coding 到 reviewing 的暂停照旧每次都问用户。新增三件事：问之前读第一行里
   `code review` 那一格；把实际改动的文件和范围与计划比一下，说明有没有超出；给出建议
   （派 reviewer 还是自查）和理由。用户照旧可以选任何一边，不派 reviewer 只在用户发话时成立。
   不派时，dispatcher 自查还没有人读过的部分，把决定和自查内容记进 Dispatcher notes。
   `bonsai-review` 开头加一条：Dispatcher notes 里有这条记录就不派，直接问是否收尾；没有记录
   照旧派。
   为什么：计划时不知道实际改动，所以计划的那一格只是预期，要对着真实改动复核一次；而
   “跳过 reviewer 必须有用户的话”是已有的做法，不改。
   对你意味着：这个暂停比现在多一段“计划与实际是否一致”的说明。
6. **`bonsai-doc-reviewer` 只读。** 不改文件，不运行 bonsai 命令和会改动东西的 git 命令，不再
   派子代理，只返回发现。它运行编码之前就能运行的验收标准：用来证明改动的标准，编码之前就
   成立的什么也证明不了。名字取 `doc`，因为它是产物一侧的词，不占用阶段词（12-20 的命名规则）。
   不指定模型。
   为什么：任务文档和 `task.json` 只由 dispatcher 写；现有两个定义也都没有指定模型。
   对你意味着：它返回的是一份按严重程度排序的清单，改不改由 dispatcher 判断。
7. **本任务自己写 `prd.md`、`implement.md`、`design.md`，两项审核都派，文档按第 3 条写。**
   本任务的文档审核由一个通用子代理按 `bonsai-doc-reviewer` 的要点执行，因为那个定义正是本任务
   要做的东西，此刻还不存在。
   为什么：本任务定的是以后每个任务都要走的流程，文档写错的代价高；文档按新规则写，等于先试
   一次新规则。
   对你意味着：PRD 确认之后，全部文档写完会先审一遍，再请你批准；编码完成后派 `bonsai-reviewer`。

### 面谈已定的三个决定（2026-12-21）

1. **不做单文档布局。** 面谈中先定的是“单文档叫 `prd.md`，`implement.md` 变为可选”；呈现 PRD
   后，用户指出单文档的内容和两份文档相同，只是让 CLI、agent 定义和技能多认一种布局，工作量没有
   减少，于是改为不做。连带结果：CLI、coder 和 reviewer 的定义都不改。
2. **文档审核“直接审”时派的是 Bonsai 自带的第三个 agent 定义 `bonsai-doc-reviewer`**，
   不靠 dispatcher 每次给通用子代理写要点。依据是：稳定的信息放在定义里，派发时只给路径和
   一两句备注；四个平台行为一致。
3. **现在不做“项目在自己的 AGENTS.md 里固定某一格”。** 详见 Non-goals。

## Non-goals

- 不做单文档布局：每个任务照旧写 `prd.md` 和 `implement.md`，计划关卡不变。
- 不改 CLI 的行为，不改 coder、reviewer 的定义。
- 不做“项目在自己的 AGENTS.md 里固定某一格”：现在没有项目需要；每个任务在暂停里都有用户的
  否决；规定算不算数需要单独设计。以后需要时单开任务。
- 不改 harness block（`internal/assets/harness.md` 与 AGENTS.md）、README。
- 不改 `bonsai-start`、`bonsai-finish`，不改计划阶段的两次暂停（PRD 确认、批准开始）。
- 不给 `bonsai-doc-reviewer` 指定模型；不做多轮对话的计划审核子代理（已推到 v2）。
- 不加 CLI 选项，不往 `task.json` 加字段，不让 CLI 检查第一行。
- 不改归档任务。

## Acceptance criteria

`<base>` 取本任务 `task.json` 的 `base`；除最后一条外，命令都在代码所在的 worktree 里运行。
`<任务目录>` 是派发时给出的任务目录路径。

1. CLI 的行为代码没动：
   `git diff --name-only <base> -- cmd internal/task | grep -v "_test.go"` 无输出。
2. coder 与 reviewer 的定义没动：
   `git diff --name-only <base> -- .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md`
   无输出。
3. 第三个 agent 在四个平台都有：
   `test -f .claude/agents/bonsai-doc-reviewer.md -a -f internal/assets/tree/.zcode/agents/bonsai-doc-reviewer.md -a -f internal/assets/tree/.opencode/agents/bonsai-doc-reviewer.md -a -f internal/assets/tree/.codex/agents/bonsai-doc-reviewer.toml`
   退出 0；`head -n 3 .claude/agents/bonsai-doc-reviewer.md | grep -c "name: bonsai-doc-reviewer"`
   输出 1；`grep -c "^mode: subagent$" internal/assets/tree/.opencode/agents/bonsai-doc-reviewer.md`
   输出 1；`grep -c '^name = "bonsai-doc-reviewer"$' internal/assets/tree/.codex/agents/bonsai-doc-reviewer.toml`
   输出 1；`cmp internal/assets/tree/.zcode/agents/bonsai-doc-reviewer.md .claude/agents/bonsai-doc-reviewer.md`
   退出 0。
4. 安装与更新带上它：`grep -c "want 20" internal/assets/init_test.go` 与
   `grep -c "want 20" cmd/bonsai/main_test.go` 各至少为 1；
   `grep -c "want 14" internal/assets/init_test.go` 至少为 1；
   `grep -c "bonsai-doc-reviewer" internal/assets/init_test.go` 至少为 4；
   `grep -c "bonsai-doc-reviewer" cmd/bonsai/main_test.go` 与
   `grep -c "bonsai-doc-reviewer" internal/assets/update_test.go` 各至少为 1。
5. 新守卫：`go test ./internal/assets -run TestProcessContract -v` 通过，子测试为 `embedded assets`
   加三条规则各一条反例。三条规则是：`bonsai-doc-reviewer` 的定义含 `Change nothing`；
   `bonsai-plan` 含 `Process: <docs>`；`bonsai-plan` 里 `bonsai-doc-reviewer` 出现在第一个
   `bonsai task advance` 之前。
6. 技能写明新行为：
   `grep -c "Process: <docs>" .agents/skills/bonsai-plan/SKILL.md`、
   `grep -c "Write each check" .agents/skills/bonsai-plan/SKILL.md`、
   `grep -c "bonsai-doc-reviewer" .agents/skills/bonsai-plan/SKILL.md` 各输出 1；
   `grep -c "^[0-9]\." .agents/skills/bonsai-plan/SKILL.md` 输出 7；
   `grep -c "self-check" .agents/skills/bonsai-code/SKILL.md` 与
   `grep -c "self-check" .agents/skills/bonsai-review/SKILL.md` 各至少为 1；
   `grep -c "^[0-9]\." .agents/skills/bonsai-review/SKILL.md` 输出 4。
7. 既有守卫与同步测试照旧通过：
   `go test ./internal/assets -run "TestSkillsWriteTaskJSONViaCLI|TestTaskBaseContract|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`。
8. 不该动的没动：
   `git diff --name-only <base> -- AGENTS.md README.md internal/assets/harness.md .bonsai/tasks/archive .agents/skills/bonsai-start .agents/skills/bonsai-finish`
   无输出。
9. 本任务自己的文档按新约定写（reviewer 读文档核对）：
   `head -n 1 <任务目录>/prd.md | grep -c "^Process: "` 输出 1；`implement.md` 每一项的完成判据指向
   本节的条号或 Verification 的某一行，或是两者都没有覆盖的检查；Verification 里没有哪条命令是
   验收标准已经写过的。
10. dogfood（dispatcher 与用户一起做，落地后）：重装二进制并在仓库根目录运行 `bonsai update`，
    `.zcode/agents/` 下列出 3 个文件；之后的第一个任务在 PRD 确认时呈现第一行；第一个小任务按
    判断取档。如实记录；卡住的地方记下来。
