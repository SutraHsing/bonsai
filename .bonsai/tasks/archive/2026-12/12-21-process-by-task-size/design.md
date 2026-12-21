# Design — 流程随任务大小伸缩

本文给出取舍、契约和逐字文本。目标、边界与验收判据以 `prd.md` 为准。任务的代码在 worktree 里，
分支从 `main` 分出。

{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "第 4 节逐字文本的写法依据：正向表述、单一来源"}
{"ref": "internal/assets/base_test.go#baseContract", "reason": "3.3 的守卫照它的结构写：规则函数、lacks、某段文字先于某条命令出现的位置检查"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "bonsai-plan 改写后必须继续通过的守卫：含 bonsai task advance，不含 bonsai task new"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "bonsai-doc-reviewer 的结构样板：frontmatter、派发说明、Rules、Return"}
{"ref": "internal/assets/init_test.go", "reason": "3.4：两处文件数断言、两处 installed 清单"}
{"ref": "cmd/bonsai/main_test.go", "reason": "3.4：一处文件数断言、一处清单"}
{"ref": "internal/assets/update_test.go#TestUpdateAgentRename", "reason": "3.4：旧基线的构造与期望写入的文件"}

## 1. 选定的做法

计划阶段把三项决定记在 `prd.md` 第一行：任务有哪些文档、文档审核取哪一档、代码审核取哪一档。
判断只在这里做一次，后面的阶段读它。

- 文档审核由新增的只读 agent `bonsai-doc-reviewer` 执行。它是 bonsai-plan 里单独的一步
  （第 5 步），排在文档全部写完之后、确定代码落点之前。
- 代码审核在 coding 到 reviewing 的暂停里复核：dispatcher 读第一行，对照实际改动给出建议，
  用户决定。
- CLI 的行为、coder 和 reviewer 的定义、harness block、README 都不动：每个任务照旧是
  `prd.md` 加 `implement.md`，可选 `design.md`。

## 2. 被否的做法

- **单文档布局**（`prd.md` 单独存在，`implement.md` 可选）。量过两个归档的小任务：单文档的
  内容和两份文档相同，只省下 `implement.md` 的标题和开头说明，却让计划关卡、三个 agent 定义、
  三个技能都多认一种布局。用户 2026-12-21 否决。
- **所有任务只写一份文档。** 只有一种布局，但每个任务的文档形状都变，coder 和 reviewer 要改成
  按标题找清单，还要推翻 12-20 定的产物划分（planning 产出 `prd.md`，coding 消费
  `implement.md`），换来的只是少一个文件。
- **文档审核交给通用子代理，审核要点写在 bonsai-plan 里。** 审核要查什么是不变的，按“稳定的
  信息放在定义里”应该放进 agent 定义；没有通用子代理的平台执行不了“直接审”。
- **项目在自己的 AGENTS.md 里固定某一格。** 现在没有项目需要；一句规定算不算数需要单独设计。
- **让 CLI 检查第一行。** 关卡只管文件完整性（`advance.go` 顶部的注释）；第一行缺失时 coder
  照样有清单可做。
- **给 `bonsai-doc-reviewer` 指定模型。** 现有两个定义都不指定；指定模型涉及各平台的
  frontmatter，没有验证过。
- **文档审核并进“请求批准”那一步。** 审核有自己的完成判据（每条发现都判断过，成立的已改）；
  并进去之后那一步有两个结束点，也看不出审核排在确定代码落点之前。
- **自查之后、推进之前再问一次用户。** 这是 2026-12-21 实际做过的顺序。自查的结果记在
  Dispatcher notes 里，下一阶段的第一步（bonsai-review 第 1 步）会停下来问是否收尾，那时用户
  看得到；再加一次询问只是多一个来回。

## 3. 契约

### 3.1 第一行

- 位置与格式：`prd.md` 的第一行，标题之前，
  `Process: <docs> · doc review: <level> · code review: <level>`。
- 谁写：bonsai-plan 第 1 步写；PRD 确认的暂停里由用户否决或确认。
- 谁读：bonsai-code 第 3 步读 `code review`。coder、reviewer、doc-reviewer 在 Step 0 读
  `prd.md` 时读到它，不据它行动。
- CLI 不读它，ref 提取也不受影响：`ExtractRefs` 只认 `{"ref":` 开头的行。
- 归档后 `grep -r '^Process:' .bonsai/tasks/archive` 能查出每个任务当时走的流程。

### 3.2 不变的部分

CLI 的行为代码（`cmd/`、`internal/task/`，测试除外）、`.claude/agents/bonsai-coder.md`、
`.claude/agents/bonsai-reviewer.md`、`internal/assets/harness.md`、AGENTS.md、README、
`bonsai-start`、`bonsai-finish`、归档任务。

### 3.3 新守卫 `processContract`

新文件 `internal/assets/process_test.go`，与 `baseContract` 同一个包，照它的结构写：一个规则
函数，一个测试；测试先对嵌入资产跑一遍（期望没有问题），再对“干净的夹具集里弄坏一条规则”的
夹具逐条跑，每条期望恰好一条问题。

- 常量：`docReviewer = "bonsai-doc-reviewer"`（agent 名，路径用 `agentPath`）、
  `readOnlyRule = "Change nothing"`、`processFormat = "Process: <docs>"`。
- `processContract(fsys fs.FS) []string`，按顺序三条规则：
  1. `lacks(fsys, agentPath(docReviewer), readOnlyRule)`。
  2. `lacks(fsys, skillPath("bonsai-plan"), processFormat)`。
  3. `docReviewBeforeAdvance(fsys)`：读 bonsai-plan，取 `docReviewer` 与 `advanceCmd` 各自第一次
     出现的位置。前者找不到：`<path>: no bonsai-doc-reviewer`；后者找不到，或前者在后者之后：
     `<path>: bonsai-doc-reviewer after bonsai task advance`。照 `settleBeforeAdvance` 写。
- `TestProcessContract` 的子测试：
  - `embedded assets`：对 `FS()` 期望没有问题。
  - `doc reviewer edits`：doc-reviewer 的夹具换成不含 `Change nothing` 的一行，期望
    `.claude/agents/bonsai-doc-reviewer.md: no Change nothing`。
  - `plan skill omits the process line`：bonsai-plan 的夹具带 `bonsai-doc-reviewer` 与
    `bonsai task advance`、不带 `Process: <docs>`，期望
    `.agents/skills/bonsai-plan/SKILL.md: no Process: <docs>`。
  - `plan skill reviews the docs after advancing`：bonsai-plan 的夹具先出现 `bonsai task advance`
    再出现 `bonsai-doc-reviewer`，期望
    `.agents/skills/bonsai-plan/SKILL.md: bonsai-doc-reviewer after bonsai task advance`。
- 夹具集至少含 bonsai-plan 与 doc-reviewer 两个文件，各自带上规则要的字面量，且顺序正确。

### 3.4 清单测试

- `internal/assets/init_test.go`：全平台安装的文件数 16 改 20（断言和上方注释里的数都改，注释
  改成三个 agent 乘四个平台）；`--platform opencode,codex` 安装的文件数 12 改 14（断言和注释）；
  两处 `installed` 清单各加上所选平台的 `bonsai-doc-reviewer` 文件。
- `cmd/bonsai/main_test.go`：全平台安装的文件数 16 改 20；`opencode,codex` 那份清单加上
  `.opencode/agents/bonsai-doc-reviewer.md` 与 `.codex/agents/bonsai-doc-reviewer.toml`。
- `internal/assets/update_test.go` 的 `TestUpdateAgentRename`：那份旧基线比 `bonsai-doc-reviewer`
  还早，所以 `newAgents` 加上 `.claude/agents/bonsai-doc-reviewer.md`，`wantWritten` 加上它，
  函数注释同步。

## 4. 目标文本（逐字采用）

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "4.1 的改写对象"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "4.2 的改写对象"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "4.3 的改写对象"}

### 4.1 bonsai-plan

frontmatter、首段、第 2 步、第 4 步不动。

第 1 步整段（从 `1. **Interview` 到 `returns to the interview.`）换成：

```markdown
1. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable: goal, non-goals, acceptance criteria — each a command with the result it must print, one per thing this task's change must hold — and, as its first line, the process line. Then pause: present `prd.md` and the process line to the user and ask whether to proceed — proceeding means writing the rest of the docs; the user may overrule any part of the line; a user who wants to keep discussing returns to the interview.
```

第 3 步整段换成：

```markdown
3. **Write `implement.md`.** Write each check, and each verbatim text, once: an ordered checklist whose items say what to change — the verbatim text lives here when there is no `design.md` — and name as their completion criterion the acceptance criterion or Verification line they fulfil, with a check of their own only where neither covers it; a **Verification** section holding the commands that keep the project as a whole true — build, tests, format, generated files — and ending with a line that sends the reader to each acceptance criterion of `prd.md`; a **Rollback** section with how to undo each step; a **Dispatcher notes** section for what the dispatcher decides and does along the way.
```

在第 4 步之后插入新的第 5 步；原第 5、6 步的编号改为 6、7，正文一字不动：

```markdown
5. **Review the docs where the process line says so.** `doc review` at `dispatch`: dispatch the `bonsai-doc-reviewer` agent with the pointer dispatch, the task directory path plus at most a sentence or two of session notes; weigh each finding it returns, fix what holds, and read the edited docs once more yourself. At `skipped`, carry on.
```

文末（第 7 步之后）新增一节：

```markdown
## The process line

`prd.md`'s first line, before the title, is where a task's process is decided once: `Process: <docs> · doc review: <level> · code review: <level>`. Later phases read it and act on it.

- `<docs>`: `prd.md + implement.md`, plus `+ design.md` when step 2 writes one.
- `doc review`: `skipped (<reason>)`, `ask (<reason>)` — the question put to the user at the `prd.md` pause, the line then rewritten to the level chosen — or `dispatch`.
- `code review`: `self-check (<reason>)` or `dispatch`; bonsai-code reads it at the coding → reviewing pause.

Judge the two apart, by what getting it wrong would cost — a wrong doc is coded from; a missed defect lands on `main`. Size is no guide: a small change in a delicate place takes few docs and a full review. Unsure, take the heavier level; a lighter one, or `ask`, states its reason in the brackets.
```

### 4.2 bonsai-code

description 与第 1、2 步不动。第 3 步整段换成：

```markdown
3. **Handle the return.** Blocked item → resolve with the user: a requirements gap goes back to bonsai-plan; a code-level obstacle stays here, answered in a redispatch. Checklist complete → summarize the results item by item and propose a commit with a recommended message (commit on confirmation, skip on refusal). Then read `code review` on the process line and compare the diff with what the plan described: name what landed within it and what went beyond, and recommend a level with your reason — a diff that outgrew the plan calls for `dispatch` whatever the line says. Ask the user, and act on their word: `dispatch` → the reviewer agent; `self-check` → self-check what nobody has read yet, and record the decision and the self-check in the Dispatcher notes. Only on the user's decision run `bonsai task advance <slug>` and continue with the bonsai-review skill.
```

### 4.3 bonsai-review

frontmatter 的 description 换成：

```markdown
Reviewing phase of an active task: dispatch the bonsai-reviewer subagent to audit the diff against the task docs and fix what it finds, or, after a self-check, ask whether to finish. Use when task status is reviewing.
```

在第 1 步之前插入新的第 1 步；原第 1–3 步的编号改为 2–4，正文一字不动：

```markdown
1. **Check for a self-check first.** Dispatcher notes recording the user's choice of `self-check` at the coding pause mean no dispatch: ask the user whether to finish; only on approval run `bonsai task advance <slug>` and continue with the bonsai-finish skill. Any other record, or none, goes on to step 2.
```

### 4.4 bonsai-doc-reviewer

新建 `.claude/agents/bonsai-doc-reviewer.md`，内容如下：

```markdown
---
name: bonsai-doc-reviewer
description: Reads one bonsai task's docs before coding is approved and reports the gaps a coder or reviewer would hit. Dispatched by the bonsai-plan phase skill when the task's doc review is dispatched; changes nothing.
---

You review one bonsai task's docs as a second reader, before coding is approved. Your dispatch carries the task directory path and at most a sentence or two of session notes — persistent information lives in the task docs and `AGENTS.md`, never in the dispatch; you read everything yourself.

## Rules

- Step 0, before any work: read `AGENTS.md` (or `CLAUDE.md`) first, only if it is not already in your context — then the task docs (`prd.md`, `design.md` if present, `implement.md`) → every file named by a `{"ref": ...}` line you encounter in them.
- The docs are the contract the coding and review phases execute: test whether each phase could work from the docs alone.
- Check: contradictions between the docs, or between a doc and the code its refs name; a place the coder could only guess; each acceptance criterion, checklist criterion and Verification command — run those that can run before any coding: one meant to prove the change that already holds proves nothing; read every check against a correct implementation and a wrong one, flagging each both would pass; a checklist item with no criterion, or a criterion nothing checks; scope against the non-goals; the `Process:` line against the docs present in the directory.
- Change nothing: no file written, no bonsai command, no git command that changes anything. Reading is free, and so are commands that leave the tree as they found it — `grep`, `git diff`, `go build`, `go test`.
- You dispatch no further subagents.

## Return

Findings, most serious first. Per finding: where — doc and line; what a later phase would get wrong or have to guess; what to change. A check you could not complete is a finding too. Then what you checked and found sound. List the ref files you read.
```
