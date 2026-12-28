Process: coder: skip (交付物是文字，每句话的措辞由用户判断) · doc-reviewer: skip (prd.md 就是对照表，每一行都由用户逐行定过) · code-reviewer: dispatch (改动散在 18 个文件的句子里，需要另一个人把替换后的整句读一遍)

# PRD — 把 Bonsai 自己写的文字改成不带比喻的说法

## Goal

把 Bonsai 自己写的文字里的比喻、修辞和压缩的说法，逐句改成直述句：一句话说一件事，字面意思就是它的意思。改动只换措辞，不改任何规则的意思。

范围是 Bonsai 自己写的全部文字类内容，README 也在内。

这个规矩本身写成一句话放进 `AGENTS.md`，以后的会话和以后写的文字都照它写。

## Non-goals

- 不改 release notes 和已归档的任务文档，它们是历史记录。
- 不改第三方技能（writing-for-agents、use-modern-go）和许可证文件，它们不是我们写的。
- 不改 Go 代码和 Go 注释。Go 注释只按词表查过一遍，没有通读；字面上是比喻的有下面几处，这个任务不处理：
  - `cmd/bonsai/main.go` 的 `hookFailed` 注释：`swallows it so the hook still exits 0 — the one error stdout cannot carry`
  - `internal/task/session.go` 的 `SessionLine` 上方：`A session bound to none hears the anchor line steering it to the workflow instructions`
  - `internal/task/session.go` 的 `unbind` 注释：`the hook prunes it once stale`
  - `internal/assets/update.go` 的 `Update` 注释：`The only comparison anchor is the local .bonsai/assets.json baseline`
  - `internal/assets/init.go` 的 `linkSkills` 注释：`mirroring this repository's layout`
  - `internal/task/git.go`：`HEAD on a branch no commit has landed on`
  - `internal/assets/sync/main.go` 文件头：`the equality test in sync_test.go stays red`（测试是失败，不是红色）
- 不改 CLI 的提示文本和报错文本。按词表查过，没有发现比喻。
- 不解开文件已有的折行：改动的那一段写成一行，没改的行保持原样。
- 不动另一个任务：`implement.md` 和 `design.md` 更名。

## 现状与事实

- 通读的是 20 个文件，加上 `bonsai init` 写进项目 `AGENTS.md` 的那一段：
  - 给人看的四个：`README.md`、`npm/bonsai-do/README.md`、`docs/index.md`（没有要改的）、`docs/design-decisions.md`
  - 每次会话都加载的：`AGENTS.md`
  - 分发的技能六个：bonsai-start、bonsai-plan、bonsai-code、bonsai-review、bonsai-finish、readable-code
  - 只在本仓库的技能三个：bonsai-release、writing-for-users、commit-messages（另有 `references/ADOPTING.md` 和 `references/ATOMIC-COMMITS.md`）
  - agent 定义三个：bonsai-coder、bonsai-reviewer、bonsai-doc-reviewer
  - `extensions/openchamber/README.md`：2026-12-28 另一个会话的 PR #2 合入 main 之后补读的，除了一句 `where its code lives`（属于保留下来的通行说法）没有比喻，没有要改的
- harness 那一段的源文件是 `internal/assets/harness.md`，读过，没有要改的。
- `main` 在通读之后前进过一次：`7638ad6` 到 `4a4ad20`，是 PR #2 合入 `12-27-openchamber-extension`。它改的文件里没有对照表的任何一个；对照表的 101 格“现在”在 `4a4ad20` 上重新查过，仍然各自恰好出现一次。
- 有测试检查技能和定义里的短语，改动不能碰到这些短语：`Change nothing`、`Process: coder: <`、`readable-code`、`bonsai task advance`、`bonsai task new`（只允许出现在 bonsai-start 里）、`branch convention`、`git diff <base>`；`working-tree diff` 不得出现在 bonsai-* 技能和定义里。对照表里的改动都避开了它们。
- 技能和定义有生成的副本。`go generate ./internal/assets` 运行 `internal/assets/sync`，它删掉 `internal/assets/tree/` 再从根目录的源文件重新生成：带 `bonsai-distribute: true` 的技能，和 `.claude/agents/*.md` 渲染成的各平台定义。`sync_test.go` 有一条测试检查副本和源文件一致，改了源文件不重新生成它就失败。
- `.zcode/agents/bonsai-*.md` 三个文件有不提交的模型档位改动，和 HEAD 的差别只在 frontmatter：`name` 和 `description` 加了引号，多出 `color`、`model`、`thoughtLevel`、`injectAgentsMd` 四行。定工作位置那一步已经把它们收进 `stash@{0}`，说明是 `zcode agent model tiers (trial, set aside for 12-28-coder-level-wording)`。
- `sh scripts/verify.sh` 的汇总行有六项，最后一项是 PR #2 加的 openchamber extension tests。
- npm 包里的 README（`npm/bonsai-do/README.md`）是独立文件，随下一次发版进入 npm。
- README 的 Philosophy 第 3 条写着 hooks `kept debuggable`。实际成立的只有两点：每个 hook 是一条可以手动运行的命令（`bonsai hook session-start --session <id>` 会打印它注入的那一行）；hook 内部出错时以退出码 0 把错误报告给会话（有测试）。不成立的是：没有 hook 运行的日志，也没有解释开关。

```ref
{"ref": "README.md#philosophy", "reason": "五条里有三条带比喻，另有一条的说法不成立"}
{"ref": "internal/assets/harness.md", "reason": "bonsai init 写进项目 AGENTS.md 的那段话，读过，没有要改的"}
{"ref": "internal/assets/process_test.go#processContract", "reason": "检查技能和定义措辞的测试，改动不能碰到它要求的短语"}
{"ref": "internal/assets/base_test.go#baseContract", "reason": "同上"}
{"ref": "cmd/bonsai/main.go#runHook", "reason": "hook 子命令，README 里 kept debuggable 的说法要对照它"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate 运行的程序，改了源文件之后要重新生成副本"}
{"ref": "scripts/verify.sh", "reason": "项目的验证"}
```

## 决定与理由

**用户定的（2026-12-28）**

1. 范围是 Bonsai 自己写的全部文字，README 也按新规矩改。理由：用户的话，“是否考虑把所有的文字类内容都过一遍呢”，接着“同意。那么我觉得 README 可以按照新的改”。
2. 规矩本身：我写的任何文字都不带比喻和暗喻，包括会话、prd.md、Process 行括号里的理由、提交说明。CI 的作业是成功或失败，不说变绿、变红。
3. 对照表的 101 行全部同意（“都同意”）。其中 8 行是更早一次同意的：`a dispatch buys nothing` 四处，AGENTS.md 第 10 行，bonsai-plan 第 73 行的另两处，readable-code 第 9 行，writing-for-users 第 21 行。
4. 解释项目名字来历的两句不改：README 开头的 `A bonsai is shaped by careful, deliberate pruning — not by leaving it overgrown and untended.`，和 AGENTS.md 第 3 行的 `It is shaped by light intervention`。理由：它们说名字从哪里来，是字面上说的那个意思，不是修饰。AGENTS.md 第 3 行只把 `external spec trees` 换成说法更直白的词。
5. 一组通行的说法保留，不当比喻处理：`land`（提交合入 main）、`gate`（状态转换前的检查）、`contract`、`gap`、`clean context`、`live(s) in`、`carry / carries`、`hold(s)`、`say(s)`、`drift`、`stale`、`pass`。理由：它们是本项目已经定名的术语（代码里就叫 `planningGate`），或者普通到读者不会按字面去想。都改的话大约再加 25 行，用户选择不改。
6. Go 注释不进这个任务，清单见 Non-goals。理由：它们是代码注释，归 readable-code 管；这次只按词表查过，没有通读。

7. 把这个规矩写成一句话放进 `AGENTS.md` 的 `## Conventions`，紧跟在代码风格那一条后面，不放进 `bonsai init` 写进项目 `AGENTS.md` 的那一段（标题是 `# Bonsai Workflow Instructions`）。那一句是：

   > Write everything in plain prose, replies and files alike: full sentences, one meaning each, meant exactly as written — no metaphor, no figure of speech, no compressed statement.

   理由：用户 2026-12-28 提出是否可以把这个原则总结成一句话写在 AGENTS.md，让未来所有的会话和写的文字都遵循这个语言风格；因为作用范围广，所以放在 AGENTS.md，同时不是 marker 的一部分；规则要尽量明确简洁。`AGENTS.md` 每个会话都加载，三个 agent 定义又要求 subagent 先读它，所以主会话和 subagent 都受它约束。范围里写明 replies，是因为用户要的是会话的回复也照它写。用户同日对这一句回复“确定”。

8. 评审提出 commit-messages 的两个文件对同一条规则用了两个词（SKILL.md 第 3 步 `carries`，reference 文件按对照表改成了 `contains`），用户选乙：SKILL.md 第 3 步也改成 `contains`，对照表加一行。理由：用户 2026-12-28 的话“乙”。两个互相链接的文件读起来一样，用的是更贴近字面的词，而且只增不减。被否的做法：甲，不动，同一条规则留下两种写法；丙，把 reference 改回 `carries`，那要撤掉一行用户已经批准的改动。
9. bonsai-reviewer 第 29 行的从句可以挂在 the reason 上，也可以挂在 the task docs 上，改成 `each with the reason from the task docs behind it`，behind it 只能指那条注释。理由：用户 2026-12-28 的话“改一下”。对照表第 29 行的目标文字换成这一句，行数不变。

**我提议、用户批准的（2026-12-28，“都同意”）**

10. 改动的段落写成一行，不解开也不重排文件里其余的折行。理由：diff 里只有改过的句子，评审看得出哪句话变了。被否的做法是把折行的文件整体解开：那会让 diff 里出现几百行没改过意思的改动。
11. 验收用一个脚本。对照表的每一行写成任务目录里 `rows.tsv` 的一行（文件、现在的文字、改成后的文字，制表符分隔），`check-wording.sh` 读它，逐行检查：改成后的文字在文件里恰好出现一次；现在的文字不再出现，查的时候文件和文字两边的连续空白先并成一个空格，因为原文有的段落按 80 列折行。脚本带一个参数，是要检查的那个目录。它需要 python3。理由：一百零一行逐条手查做不到一致，一条命令能重复运行，评审也能再跑一遍。
12. Process 行三个级别：coder 不派，因为交付物是文字，措辞由用户判断；doc-reviewer 不派，因为对照表的每一行都是用户逐行定过的，没有另外给人读的文档；code-reviewer 派，因为改动散在 18 个文件的句子里，替换一个片段之后整句是否通顺，写的人自己看不出来，需要另一个人读一遍。
13. 三个模型档位文件的处理：定工作位置那一步收进 stash；合入 main 之后按 HEAD 的正文重写这三个文件，不用 `git stash pop`，因为这个任务改了它们的正文。重写时 frontmatter 里 `description` 要用合入后的新文字，因为 bonsai-doc-reviewer 的 description 在这个任务里改了。然后丢弃这个 stash。理由：`bonsai update` 把本地改过的安装文件当作用户改过的，不覆盖，不先收起来它就不会装新的定义。
14. 合入 main 之后的三步：重新生成副本、重装二进制、跑 `bonsai update` 并提交装进本仓库的副本。理由：这个任务改了六个分发技能和三个定义，它们都是嵌入的资源。

## 对照表

行号是 `4a4ad20` 上文件的行号。102 行：101 行用户 2026-12-28 全部同意；评审之后按用户的两个决定加了一行（commit-messages 第 65 行的 `contains`），换了第 29 行 bonsai-reviewer 的目标文字。

### README.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 8–10 | Where vibe coding spells everything out in a long, unmanaged conversation and hopes the agent finishes from what remains in memory, Bonsai writes the essentials down first and runs the agent against that record. | In vibe coding, everything the agent needs stays in a long conversation that nobody manages, and the agent is expected to finish from what is still in its context. Bonsai writes the essentials down first and runs the agent against that record. |
| 16 | Each phase is a skill that drives the session and delegates the heavy lifting to subagents. | Each phase is a skill that drives the session and delegates work to subagents. |
| 93–96 | 1. **The codebase is the spec.** No parallel doc tree to keep in sync: code that reads as documentation, native comments carrying the why, and the AGENTS.md / CLAUDE.md files coding agents already read as the agent-facing layer. Nothing extra to maintain — so nothing drifts or rots. | 1. **The codebase is the spec.** No second set of documents to keep in sync: code that reads as documentation, comments that state the reason, and the AGENTS.md / CLAUDE.md files that coding agents already read. Nothing extra to maintain, so nothing falls out of date. |
| 97–99 | 2. **Agent-native mechanisms first** — skills, subagents, AGENTS.md: the portable common denominator across coding agents, not tool-specific plumbing. | 2. **Agent-native mechanisms first** — skills, subagents, AGENTS.md: the mechanisms every coding agent supports, not mechanisms tied to one tool. |
| 100–101 | 3. **Hooks as seasoning, not structure** — used sparingly and kept debuggable; never the backbone of the workflow. | 3. **Few hooks** — a small number, each event-driven and runnable as one command by hand; none that the workflow depends on. |
| 102–103 | 4. **One Go binary** — CLI and hooks alike ship as one fast, static, dependency-light binary. No runtime to install, no script sprawl. | 4. **One Go binary** — CLI and hooks alike ship as one fast, static, dependency-light binary. No runtime to install, and no separate scripts to maintain. |
| 104–107 | 5. **Fewer constraints as models grow** — Bonsai records what a model cannot know by itself: the goal, the facts and the decisions behind a change. What it tells the model about how to work stays down to the few rules the model still needs, and as models improve those are the rules it drops. | 5. **Fewer constraints as models grow** — Bonsai records what a model cannot know by itself: the goal, the facts and the decisions behind a change. What it tells the model about how to work is only the few rules the model still needs, and as models improve, those are the rules it removes. |

### npm/bonsai-do/README.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 36 | bonsai hook    SessionStart hook: one line naming the session task, or silence | bonsai hook    SessionStart hook: one line naming the session task, or no output |

### AGENTS.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 3 | It is shaped by light intervention: skills / subagents / AGENTS.md as the interface, and workflow knowledge kept inline in the codebase rather than in external spec trees. | It is shaped by light intervention: skills / subagents / AGENTS.md are the interface, and workflow knowledge is kept in the codebase rather than in documents outside it. |
| 8 | Documentation lives inline: code comments and this file. | Documentation is kept in the code: in comments and in this file. |
| 8 | Code wins over any note: a false one is fixed or deleted in the same change. | When code and a note disagree, the code is right: the false note is fixed or deleted in the same change. |
| 10 | Hooks are seasoning: a few, small, event-driven; native agent mechanisms come first. | Keep hooks few, small and event-driven; prefer the agent's native mechanisms. |
| 14 | on a branch named by the slug and cut from an updated `main` | on a branch named by the slug and created from an updated `main` |

### docs/design-decisions.md

`docs/` 下的每一行照规矩在提交前给用户看一遍，这张表就是那一遍。

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 13 | The main session's context is spent on the discussion with the user and on exploring the code; | The main session's context is used by the discussion with the user and by exploring the code; |
| 18 | The coder earns a dispatch where its clean context pays: work whose way from the plan to the result takes reading and judgment. | The coder is dispatched where its clean context helps: work whose way from the plan to the result takes reading and judgment. |
| 18 | because their wording comes out of its discussion with the user, which a subagent does not have. | because their wording comes from its discussion with the user, which a subagent does not have. |
| 18 | A change small enough to write outright stays with the main session as well, since a dispatch buys nothing there. | A change small enough to write directly stays with the main session as well, because a subagent's clean context would not help there. |
| 19 | what matters to one run only travels as a message. | what matters to one run only is passed as a message. |
| 23 | so a reason outlives the discussion whether or not any other document is written. | so a reason is still there after the discussion has ended, whether or not any other document is written. |
| 24 | The three documents answer separate questions, so a task writes each on its own merit. | The three documents answer separate questions, so a task decides each one separately. |
| 24 | `design.md` keeps a decision or a contract that deserves a record of its own, with any string or format that has to be exact. | `design.md` keeps a decision or a contract that needs a record of its own, with any string or format that has to be exact. |
| 26 | the copies differed in wording and fell behind CI. | the copies differed in wording and became different from what CI ran. |
| 30 | A comment is kept in step with the code by hand, so it can drift from what it describes. | A comment is updated by hand when the code changes, so it can drift from what it describes. |
| 31 | a constraint or a dependency that lives elsewhere. That is written beside the code it governs, in the same edit, | a constraint or a dependency that is defined elsewhere. That is written beside the code it is about, in the same edit, |
| 37 | The status routes, so the user has nothing to remember about phases: | The status decides which skill runs next, so the user has nothing to remember about phases: |
| 41 | The hook stays light: it fires only at session boundaries, never on every turn. | The hook does little: it fires only at session boundaries, never on every turn. |

### .agents/skills/bonsai-start/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 10 | not found or ambiguous → say so, then fall through to the list. | not found or ambiguous → say so, then show the list and wait for the choice. |
| 13 | slug and title from the request; work that cannot yet be named, ask about first. | with the slug and the title taken from the request; when the work cannot yet be named, ask the user about it first. |
| 13 | The command fails → say why, then fall through to the list. | The command fails → say why, then show the list and wait for the choice. |
| 15 | If binding fails for want of a session id, say so and carry on unbound. | If binding fails because no session id is available, say so and continue without a binding. |

### .agents/skills/bonsai-plan/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 13 | Each round, ask the single question that unblocks the most decisions. | Each round, ask the one question whose answer lets the most other decisions be made. |
| 28 | **Verification.** This task's own multi-step probes, each of which | **Verification.** This task's own multi-step checks, each of which |
| 41 | Where the docs lean on knowledge that already exists, anchor it with a ref block next to that prose: | Where the docs depend on knowledge that already exists in the repository, add a ref block next to that prose: |
| 48 | A live ref lives only inside a fenced block opened by a line reading ```` ```ref ```` and closed by ```` ``` ````; each non-empty line is one JSON object (leading whitespace allowed, blank lines ignored) and must be a valid ref, while other fences and text outside a ref block are not extracted. | A ref is read only from inside a fenced block, one opened by a line reading ```` ```ref ```` and closed by ```` ``` ````. Each non-empty line in it is one JSON object (leading whitespace allowed, blank lines ignored) and must be a valid ref; other fences and text outside a ref block are not extracted. |
| 48 | `reason` only when the prose alone doesn't carry why. | `reason` only when the prose alone does not say why the ref is there. |
| 48 | `#L23` line numbers are a discouraged fallback — they drift. | `#L23` line numbers are the last choice, because they stop pointing at the right line when the file changes. |
| 48 | Only the file part is machine-checked. Refs feed both workers — the coder builds against them, the reviewer checks against them — so a file neither consumes is a ref to delete. | Only the file part is machine-checked. Both the coder and the reviewer use the refs: the coder builds against them and the reviewer checks against them. A ref that neither would use is deleted. |
| 50 | dispatch the `bonsai-doc-reviewer` agent with the pointer dispatch, the task directory path plus at most a sentence or two of session notes; weigh each finding it returns, fix what holds, and read the edited docs once more yourself. | dispatch the `bonsai-doc-reviewer` agent with the task directory path plus at most a sentence or two of session notes; judge each finding it returns, fix the findings that are right, and read the edited docs once more yourself. |
| 57 | HEAD is detached → a branch. | HEAD is detached → create a branch. |
| 61 | **Rewrite `prd.md` whole before you ask to start.** | **Rewrite the whole of `prd.md` before you ask to start.** |
| 63 | only on approval run `bonsai task advance <slug>` — with `--worktree <dir>` first when the code is in a linked worktree, the one transition that records it — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill. | only on approval run `bonsai task advance <slug>`, with `--worktree <dir>` when the code is in a linked worktree; only this transition records the worktree. The command checks the planning gate, records the base commit and branch, and moves the task to `coding`. Then continue with the bonsai-code skill. |
| 69 | `coder`: `dispatch`, or `skip (<reason>)` when the code is small enough that dispatching buys nothing and the main session writes it. | `coder`: `dispatch`, or `skip (<reason>)` when the change is small enough that a subagent's clean context would not help, and the main session writes it. |
| 70 | `ask` — the question put to the user at the `prd.md` pause, the line then rewritten to the level chosen; | `ask` — whether to dispatch is asked at the `prd.md` pause, and the line is then rewritten to the level chosen; |
| 73 | The coder is judged by what a dispatch buys: its clean context pays where the way from the plan to the code takes reading and judgment, and a change small enough to write outright needs none. | Decide the coder's level by whether its clean context helps. It helps where the way from the plan to the code takes reading and judgment. A change small enough to write directly does not need it. |
| 73 | The two review levels are judged apart from each other, by what getting it wrong would cost — a wrong doc is coded from; a missed defect lands on `main`. Size is no guide to them: a small change in a delicate place takes few docs and a full review. Unsure, take the heavier level; | The two review levels are judged apart from each other, by what follows when each is wrong: a wrong doc is coded from; a missed defect lands on `main`. The size of the change does not decide the two review levels: a small change in a risky place needs few docs and a full review. When unsure, choose the stricter level; |

### .agents/skills/bonsai-code/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 11 | `coder: skip (<reason>)` means the code is small enough that dispatching buys nothing, and the main session writes it. | `coder: skip (<reason>)` means the change is small enough that a subagent's clean context would not help, and the main session writes it. |
| 11 | because its wording comes out of the discussion the main session had with the user, which a subagent does not have. | because its wording comes from the discussion the main session had with the user, and a subagent does not have that discussion. |
| 13 | with the pointer dispatch. The task directory path plus at most a sentence or two of session notes — no file contents; | with the task directory path plus at most a sentence or two of session notes and no file contents; |
| 21 | compare the diff with what the plan described: name what landed within it and what went beyond, and recommend a level with your reason — a diff that outgrew the plan calls for `dispatch` whatever the line says. | compare the diff with the plan: name which parts of it the plan covers and which go beyond, and recommend a level with your reason — a diff larger than the plan needs `dispatch` whatever the line says. |

### .agents/skills/bonsai-review/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 13 | The task directory path plus at most a sentence or two of session notes — no file contents; | The task directory path plus at most a sentence or two of session notes and no file contents; |
| 17 | **Adjudicate, then loop or advance.** | **Adjudicate, then redispatch or advance.** |
| 21 | an answer that a comment will rest on goes under Decisions and reasons in `prd.md` first; | an answer that a comment will be based on goes under Decisions and reasons in `prd.md` first; |
| 24 | A clean pass with Verification green → ask the user whether to finish; | A clean pass with every Verification command succeeding → ask the user whether to finish; |

### .agents/skills/bonsai-finish/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 7 | Phase 4. Land the work and leave a trail. | Phase 4. Land the work and archive the task. |
| 11 | besides the task directory, which waits for the archive — | other than the task directory, which is committed after the archive — |
| 13 | it stamps `finished` and `finishedAt` and moves the task directory | it records `finished` and `finishedAt` and moves the task directory |

### .agents/skills/readable-code/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 3 | when a reason, a contract or a trap has to be recorded somewhere. | when a reason, a contract or a surprise has to be recorded somewhere. |
| 9 | it decides when a comment earns its place and what goes into it. | it decides whether a comment should be written and what goes into it. |
| 13 | A comment is kept in step with the code by hand, so it can drift from what it describes, | A comment is updated by hand when the code changes, so it can drift from what it describes, |
| 36 | Pick the smallest place that holds the point. | Pick the smallest place that fits the fact. |
| 39 | and only when a comment cannot carry it. | and only when a comment is not enough for it. |
| 40 | A few files in a large directory that nesting cannot isolate. A rule file scoped by path is the last resort, because only some harnesses read it. | A few files in a large directory that nesting cannot separate out. Use a rule file scoped by path only when the two places above do not work, because only some harnesses read it. |
| 42 | When a trap spans two places, write it once at the primary place and name that function at the other. | When a surprise concerns two places, write it once at the primary place and name that function at the other. |
| 46 | so its cost is paid on every such read. Before writing one, count two numbers: how many files would trigger it, and in how many files the trap you want to record really lives. | so it adds to the context on every such read. Before writing one, count two numbers: how many files would trigger it, and in how many files the surprise you want to record really occurs. |
| 48 | The trap lives in more than five files. Then it is not one trap but a principle for the whole directory. Write it as one principle, or as the documentation comment of the package, not as a trap and its remedy. | The surprise occurs in more than five files. Then it is not a fact about a few files but a principle for the whole directory. Write it as one principle, or as the documentation comment of the package, not as a warning and what to do about it. |
| 49 | Far more files trigger it than hold the trap. Then it sits too high. Move it one level down, into the subdirectory that holds exactly those files. | Far more files trigger it than contain the surprise. Then the file is at too high a directory level. Move it one level down, into the subdirectory that contains exactly those files. |
| 51 | Keep it to one screen, with the trap and the remedy and no history. | Keep it to one screen, with the surprise and the rule that prevents the error, and no history. |
| 65 | Two forms carry a decision or a deferral from task to task. | Two forms record a decision or a deferral so that a later task finds it. |
| 72 | A review checks them afterwards, and it is the backstop, not the way comments come to exist. | A review checks them afterwards, and it is only a check, not the way comments come to exist. |
| 78 | 1. **Fix the scope.** The write-set is every file the change touched. | 1. **Set the scope.** The files to audit are every file the change touched. |

### .claude/agents/bonsai-coder.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 15 | Progress up to that one stands. | The work done up to that item is kept. |
| 19 | Git stays with the dispatcher: commits, pushes, merges, and branch creation happen outside you. | Git stays with the dispatcher: commits, pushes, merges, and branch creation are done by the dispatcher, not by you. |

### .claude/agents/bonsai-reviewer.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 13 | and report one that reaches further. | and report one that goes beyond the enclosing function. |
| 14 | An audit that writes nothing is a normal result, not a miss. | An audit that writes nothing is a normal result, not a failure. |
| 16 | Audit it against the task docs and their ref'd files. | Audit it against the task docs and the files their refs name. |
| 29 | each with the reason in the task docs it rests on. | each with the reason from the task docs behind it. |

### .claude/agents/bonsai-doc-reviewer.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 3 | reports the gaps a coder or reviewer would hit. | reports the gaps a coder or a reviewer would meet. |
| 13 | Reading is free, and so are commands that leave the tree as they found it | Reading is allowed, and so are commands that leave the tree as they found it |

### .agents/skills/bonsai-release/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 24 | A GitHub Release body can be corrected or backfilled after publishing; | A GitHub Release body can be corrected after publishing, or filled in later; |
| 27 | Publish only from a clean, up-to-date `main` with green CI. | Publish only from a clean, up-to-date `main` whose latest CI run succeeded. |
| 32 | do not blindly retry a tag push, failed workflow, or npm publish. | do not retry a tag push, a failed workflow, or an npm publish without having looked. |

### .agents/skills/writing-for-users/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 8–11 | every branch covered, completeness rewarded. | every branch covered, nothing left out. |
| 10–11 | Omission is normal; completeness is the failure mode. | Leaving things out is normal; putting everything in is what goes wrong. |
| 21 | A line earns its place only through the **first-success test**: | Keep a line only if it passes the **first-success test**: |
| 29–30 | Alternative install methods compress to a sentence with a link; branches belong to the manual, not beside the default on the first screen. | Alternative install methods get one sentence with a link; the differences between platforms belong in the manual, not beside the default path at the top of the README. |
| 31 | **Promise behaviour, not mechanism.** | **Describe behaviour, not mechanism.** |
| 32–35 | the files, switches, and trust prompts that make it happen are the tool's own job to tell through `--help`, interactive prompts, init output, and error text. A README passage patching over an awkward tool behaviour points at the tool to change. | the files, switches, and trust prompts behind it are for the tool itself to explain, through `--help`, interactive prompts, init output, and error text. When a README passage has to work around an awkward behaviour of the tool, the tool is what should be changed. |
| 37–38 | **The quick start is walked.** When an install or init flow changes, run the README's path from zero. That walk validates it, not a read-through. | **The quick start is run, not only read.** When an install or init flow changes, follow the README's steps from a clean start. Following them shows whether they work; reading them does not. |
| 45 | The manual holds the operational detail the README rejects: | The manual holds the operational detail the README leaves out: |
| 46–48 | It documents usage and troubleshooting, not design truth; the codebase is the spec, and the manual never competes with it. | It documents usage and troubleshooting, not the reasons behind the design: the codebase is the spec, and the manual does not describe the design. |
| 50–54 | each detail goes to its final home now — `--help`, prompts, error text, code comments — instead of parking in the README. | each detail goes where it will stay — `--help`, prompts, error text, code comments — and not into the README for the time being. |
| 53–54 | Each meaning written once in its final home lets the manual grow fresh and spares the README a second trim. | Each meaning is written once, where it will stay. Then the manual has nothing to move when it is written, and the README does not have to be cut a second time. |

### .agents/skills/commit-messages/SKILL.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 10 | ## Which rules win | ## Which rules apply |
| 12 | **Written rules in the repository** win over everything here — | **Written rules in the repository** take precedence over everything here — |
| 16 | ask the user once which wins, then write the answer into the repository's rules | ask the user once which applies, then write the answer into the repository's rules |
| 65 | A commit carries one logical change; | A commit contains one logical change; |
| 65 | `git add -p` and `git add -i` wait for a person. | `git add -p` and `git add -i` are interactive and need a person at the terminal. |

### .agents/skills/commit-messages/references/ADOPTING.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 3 | History alone decides nothing, so the choice belongs to the user, made once and then written down. | The history alone does not settle the choice, so the user makes it once, and it is then written down. |
| 9 | It becomes a written rule and wins over this standard from then on. | It becomes a written rule that takes precedence over this standard from then on. |

### .agents/skills/commit-messages/references/ATOMIC-COMMITS.md

| 行 | 现在 | 改成 |
| --- | --- | --- |
| 3 | A commit carries one logical change, so it can be reviewed, reverted and bisected on its own. | A commit contains one logical change, so it can be reviewed, reverted and bisected on its own. |
| 7 | Split when the staged set answers more than one question — a refactor beside a behaviour change, a bug fix beside a new feature, a dependency bump beside unrelated edits. | Split when the staged set holds more than one logical change — a refactor beside a behaviour change, a bug fix beside a new feature, a dependency version update beside unrelated edits. |
| 9 | Unrelated changes are, however small. | Unrelated changes are a reason to split, however small they are. |

### AGENTS.md 新增的一行

对照表之外有一处新增：`AGENTS.md` 第 12 行，代码风格那一条（第 11 行）的下一行。它不在 `rows.tsv` 里，由验收标准第 7 条检查。

```text
- Write everything in plain prose, replies and files alike: full sentences, one meaning each, meant exactly as written — no metaphor, no figure of speech, no compressed statement.
```

### 读过、没有要改的

- `internal/assets/harness.md`
- `docs/index.md`
- `extensions/openchamber/README.md`

## 验收标准

`check-wording.sh` 和 `rows.tsv` 在主检出的本任务目录里，脚本带一个参数，是要检查的目录。其余命令在代码所在的 worktree 里运行。`base` 是 `task.json` 记下的提交。

1. `sh scripts/verify.sh` 输出 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok · openchamber extension tests ok`。
2. 每一行都换好了：`sh .bonsai/tasks/12-28-coder-level-wording/check-wording.sh ../bonsai-worktrees/12-28-coder-level-wording` 输出一行 `check-wording: 102 rows ok`，退出码 0。
3. 生成的副本是新的，而且只有对照表里的分发技能和定义对应的副本变了：`go generate ./internal/assets && git status --porcelain -- internal/assets/tree | grep -v -c -E '(bonsai-start|bonsai-plan|bonsai-code|bonsai-review|bonsai-finish|readable-code)/SKILL\.md|bonsai-(coder|doc-reviewer|reviewer)'` 输出 0。
4. 测试检查的短语都还在：`grep -c -F 'Change nothing' .claude/agents/bonsai-doc-reviewer.md`、`grep -c -F 'Process: coder: <' .agents/skills/bonsai-plan/SKILL.md`、`grep -c -F 'branch convention' .agents/skills/bonsai-plan/SKILL.md`、`grep -c -F 'git diff <base>' .claude/agents/bonsai-reviewer.md` 各输出 1。
5. 只改了对照表列出的文件，一共 18 个：`git diff "$base" --name-only -- . ':(exclude).bonsai' ':(exclude)internal/assets/tree' | wc -l` 输出 18；`git diff "$base" --name-only -- . ':(exclude).bonsai' ':(exclude)internal/assets/tree' | grep -v -c -E '^(README\.md|npm/bonsai-do/README\.md|AGENTS\.md|docs/design-decisions\.md|\.claude/agents/bonsai-(coder|reviewer|doc-reviewer)\.md)$|^\.agents/skills/(bonsai-start|bonsai-plan|bonsai-code|bonsai-review|bonsai-finish|readable-code|bonsai-release|writing-for-users|commit-messages)/'` 输出 0。
6. 改动里没有不该进仓库的名字：`git diff "$base" -- . ':(exclude).bonsai' | grep -c -i -E 'tre''llis|gra''b'` 输出 0。
7. 规矩在 `AGENTS.md` 里，位置在代码风格那一条的下一行：`sed -n '12p' AGENTS.md | grep -c -F -- 'Write everything in plain prose, replies and files alike: full sentences, one meaning each, meant exactly as written — no metaphor, no figure of speech, no compressed statement.'` 输出 1。
