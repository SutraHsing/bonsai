# Implement — 新增 docs/index.md 与 docs/design-decisions.md，改准 AGENTS.md 的那一条

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用，文件以单个换行
结尾；其余以 prd.md 为准。这个任务不派 coder：主会话在 worktree 里直接写。任务的代码在
worktree 里，分支从 `main` 分出。任务目录（本文档所在）留在主检出里，不进 worktree；bonsai
命令也只在主检出里运行。

```ref
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "三段文本的写法依据"}
```

1. **新建 `docs/index.md`**：内容为下面这段。判据：验收 1。

   ```markdown index.md
   # Bonsai design docs

   ## Catalog

   | Doc | What it covers | Open when |
   | --- | --- | --- |
   | [design-decisions.md](design-decisions.md) | The reasons behind the parts of the workflow — the subagents, the task artifacts and which are optional, the entry point and the session hook — and the alternatives set aside. | Before changing a skill, an agent definition, the task docs or the hook, or before proposing a design that may already have been tried. |

   ## Scope

   - Keep what the code cannot show in one place and what changes slowly: the reason behind a design and the alternatives that were set aside.
   - Leave out what the workflow is and how to run it. README has the phases and the artifacts, the skills have their rules, `AGENTS.md` has what a session must do, and a choice made at one implementation belongs in a comment beside it.
   - Leave out inventories and implementation detail: commands and flags, files, config keys, the wording of a skill or an agent, and how anything is built inside.
   - Code anchors are optional: omit one when the package layout makes the place evident. When one is truly needed, name a package; a file or a symbol only when necessary, and never a line number.
   - One fact, one page: another page links to it rather than repeating it.
   - No dates, and nothing true only for a while; a requirement that holds only until a change lands belongs in that task's docs.

   ## Maintenance

   The code changes with every version and shows what it does now; the reasons behind it change only when the design itself changes, and they are written here. A change to the code is judged against these pages: it follows them, or it edits them on purpose. A statement about what the code does is checked against the code; the rule is in [AGENTS.md](../AGENTS.md).

   ### How to change these docs

   - Treat these pages as nearly immutable, hand-reviewed design references: show the developer every added or changed line, and wait for the line-by-line review before committing; a generated draft is not ready until that review is done.
   - Verify a new or changed statement against the code first.
   - Write only a settled reason; one still being decided waits.
   - When adding, renaming or deleting a doc, update the catalog in the same change, and delete a doc rather than leaving it stale.
   - Every doc opens with the shortcut disclaimer pointing back here.
   - Follow the `writing-for-agents` skill.
   ```

2. **新建 `docs/design-decisions.md`**：内容为下面这段。判据：验收 2。

   ```markdown design-decisions.md
   # Design decisions behind the workflow

   > Shortcut, not the source of truth (see [index.md](index.md#maintenance)).

   ## Why a subagent writes the code

   - The coder works from a clean context holding only the written task docs. The main session's context is spent on the discussion with the user and on exploring the code; coding from a clean one means no compaction in the middle and better code.
   - Each role can be given its own model tier: a subagent's model is set in its definition, which makes splitting models by role easier than inside one session.
   - The coder is dispatched with the task directory, never the conversation, so a run of it shows whether the docs alone are enough to build from: an item it cannot complete is a gap in the docs, found before any review.
   - The coder's definition bounds what the coding step may do, so those bounds hold by the role the agent was given, not by its self-restraint while it works.
   - Each agent is a shipped definition carrying its own instructions, so a skill dispatches it by name and its dispatch carries only what cannot be fixed in advance.

   ## Why these task artifacts, and which are optional

   - `prd.md` and `implement.md` are always written: the diff is reviewed against every acceptance criterion and every checklist criterion in them.
   - `design.md` only at a boundary. All three documents for every task was the earlier practice, and small tasks came out long. One merged document was tried next: the same content as the pair, and one more layout for the CLI gate, the agents and the skills to recognise. What remained is the rule in bonsai-plan.

   ## Why one entry point, one hook line, and no inline mode

   - One entry point rather than a command per phase. The status routes, so the user has nothing to remember about phases:
     - `/bonsai-start` does it when a session takes up a task.
     - The session hook does it when a bound session starts again, naming the skill to run.
     - Inside a session, the running skill names the next at its end.
   - The hook stays light: it fires only at session boundaries, never on every turn. A line on every turn would be repeated with every prompt, for a status that changes only a few times in a task.
   - The hook line is a pointer, not an instruction: what to do is written once, in the phase skills.
   - There is no mode in which the main session writes the code. The coder is dispatched on every platform; a user who wants the main session to write something itself says so in the conversation. A need that small is left to the developer, not made a workflow variant.

   ## Boundaries

   - The scope rules, what these pages leave out, are in [index.md](index.md#scope); this page adds none of its own.
   ```

3. **替换 AGENTS.md Conventions 里的一条**：把以 `- Documentation lives inline` 开头的那一行
   整行换成下面这一行。文件其余部分一个字节都不动，包括它下面的 harness block。
   ```ref
   {"ref": "AGENTS.md", "reason": "要替换的那一行在 Conventions 里，harness block 在它下面"}
   ```
   判据：验收 3、4。

   ```text AGENTS.md
   - Documentation lives inline: code comments and this file. The reasons behind a design and the alternatives set aside are kept under `docs/` ([index.md](docs/index.md)), hand-reviewed; read them before changing a skill, an agent definition or the hook. Code wins over any note: a false one is fixed or deleted in the same change.
   ```

三项完成后、提交之前跑验收 6、7；提交之后跑验收 8。

## Verification

每条都能在新的 shell 里独立执行，所以每条都自己进入 worktree。比较改动的基线取分支与
`main` 的分叉点，所以 `main` 在任务期间前进也不影响这几条。

- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-24-design-decisions-doc && go build ./... && go vet ./... && go test -count=1 ./...` —— 通过，没有 FAIL。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-24-design-decisions-doc && gofmt -l cmd internal` —— 没有输出。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-24-design-decisions-doc && go generate ./internal/assets && git diff --exit-code -- internal/assets` —— 没有输出，退出 0：嵌入副本与根目录正本一致。
- 再逐条运行 prd.md 的验收标准 1–8，同样先 `cd` 进 worktree。

## Rollback

- 没有格式变化：`task.json`、绑定记录、任何配置都不动，回退不需要迁移。
- 落地前：`git -C /Users/sutra/dev/ai/go/bonsai-worktrees/12-24-design-decisions-doc checkout -- AGENTS.md`，再删掉 worktree 里 `docs/` 下的两个新文件。
- 落地后：在主检出的 `main` 上 `git revert` 那个功能提交，归档提交不动。二进制没有变化，不需要重装。

## Dispatcher notes（主会话执行，不派 coder）

- 2026-12-25：用户决定这个任务不派 coder，由主会话在 worktree 里直接写这三个文件。写完后在
  coding → reviewing 的暂停自查，自查的内容和结果记在这里。
- 2026-12-25：第一次 `bonsai task advance` 被关卡拒绝，`no refs in the task docs`。原因是我把 ref
  写成了裸的 JSON 行，没有放进 ```ref 围栏，照抄了围栏规则之前的归档任务的写法；规划阶段的
  自检只核对了 ref 指向的文件存在，没有用 CLI 的提取器跑。放进围栏后 `bonsai task refs`
  取到 7 条，再推进。
- 2026-12-25，编码：主会话按本文的三段文本直接写了三个文件。两个新文件由脚本从本文的围栏块
  逐字节生成，AGENTS.md 由脚本只替换第 8 行。验收 1–7 在 worktree 里全部通过；Verification
  三条通过：build、vet、test 全部 ok，`gofmt -l` 无输出，`go generate` 之后 `internal/assets`
  无差异。改动范围：`AGENTS.md` 一行替换（+1 −1），新增 `docs/index.md` 28 行、
  `docs/design-decisions.md` 32 行，与计划一致，没有多出来的改动。验收 8 等提交之后跑。
- 2026-12-25，coding → reviewing 的暂停里，用户提出一处改动：index 里没有说这些文档是跨版本
  不变的原则，也没有 "nearly immutable""slow-changing" 的说法。改了三处：Scope 第一条加上
  "what changes slowly"；Maintenance 一段写成“代码随版本变、背后的原则只在设计本身变时才变，
  代码改动以这些页面为准”；逐行审那一条前面加上 "nearly immutable, hand-reviewed design
  references"。`design-decisions.md` 开头一段与这条原则重复，删去。`prd.md` 的两个 blob id
  同步，worktree 里的两个文件重新生成，验收 1–7 与 Verification 三条重跑通过。现在
  `docs/index.md` 28 行、`docs/design-decisions.md` 30 行。
- 2026-12-25，同一暂停里用户又指出 Scope 缺了“不写什么”的明确标准（公司那份 index 里有，这里
  丢了）。补了两条：不抄清单和实现细节，对 Bonsai 是命令与参数、文件、配置键、skill 或 agent 的
  原文、内部怎么构建；代码锚点可有可无，必要时只到包，不写行号。原来两条里的“行号”“锚点”并入
  这两条。`prd.md` 的 id 同步，worktree 里的 `docs/index.md` 重新生成，验收 1–7 与 Verification
  三条重跑通过。现在 `docs/index.md` 29 行。
- 2026-12-25：用户确认提交，`6701641`（`AGENTS.md`、`docs/index.md`、`docs/design-decisions.md`，
  +60 −1），提交在 worktree 的 `design-decisions-doc` 分支上。验收 8 通过：自分叉点以来只有这三个
  文件。提交后 worktree 干净。
- 2026-12-25，coding → reviewing：用户的话是“不派 reviewer，推进到 reviewing”，与第一行的
  `code review: self-check` 一致。自查的是机械检查没覆盖的部分：五个 markdown 链接全部解析，
  含 `index.md#maintenance` 与 `index.md#scope` 两个标题锚点；目录恰好列出 `docs/` 下除
  `index.md` 外的文件；AGENTS.md 那一条放回 Conventions 列表通读，位置是第二条；嵌入只有
  `tree` 与 `harness.md`，套件与发布路径下改动为零，`docs/` 不随套件分发。
- 代码在 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-design-decisions-doc`，分支
  `design-decisions-doc`，从 `main` 切出。任务目录和 bonsai 命令留在主检出。
- 主检出里有三个未提交的改动：`.zcode/agents/` 下三个 agent 定义的模型分档试验。worktree 从
  `main` 的提交切出，它们不进本任务的审查；保持原样，不提交也不暂存。
- 三段逐字文本在批准开始前给用户逐行审。用户改了哪一行，就改这里的文本，并同步 prd.md 里
  对应的 blob id。
- 提交在主会话、用户确认之后做。落地时如果 `main` 前进了，先在 worktree 里 `git rebase main`。
- 二进制没有变化，落地后不需要重装。
