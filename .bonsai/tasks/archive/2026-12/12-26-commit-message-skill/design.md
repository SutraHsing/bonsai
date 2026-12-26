# Design — commit-message skill

## 1. 选定做法

**三层优先级。** 「成文规则 > 本规范 > 历史只作证据」。判定"规则"的依据从 `git log` 收紧为成文的东西；历史只用来判断仓库是否做过选择——混着两种风格或没有类型就等于没选过，直接用本规范。历史一致、刻意、但与本规范不同且没有成文规则时，问一次并把答案写进仓库规则，之后它就落在第一层。规范从下一个提交生效，不改写历史。

**三个文件的信息层级。** `SKILL.md` 放每次都要用的：优先级、消息格式、类型表、六个步骤、安全规则。拆分与暂存的细节放 `references/ATOMIC-COMMITS.md`（只有暂存区里不止一个逻辑变更时才需要）；在历史不合规的仓库里怎么落地放 `references/ADOPTING.md`（只有"历史一致但不同、且无成文规则"这一支才需要）。

**model-invoked。** frontmatter 带 `description`，agent 自己能触发，用户点名也能用。提交是 agent 主动发起的动作，等人点名就晚了。

**原创文本。** 实践来自三份公开资料（Conventional Commits 1.0.0、GitLab 的 commit-messages skill、GitHub awesome-copilot 的 git-commit skill），措辞重写、不复制原文，因此不登记第三方。

## 2. 被否决的替代方案

| 方案 | 为什么否决 |
| --- | --- |
| 照两份官方 skill 的写法：先看 `git log`，现有风格优先 | `git log` 反映习惯而非决定，会把"还没人定过"固化成规范 |
| 历史一致（最近 N 条统一）时让历史赢 | 一致可以来自同一个人或同一段时期的习惯，仍不是决定；"一致"的阈值本身还要人拍板 |
| 一律 Conventional Commits，仓库成文规则也让路 | 会覆盖仓库明确写下的约定，例如本仓库 `bonsai-finish` 里写死的归档提交消息 |
| 改写 GitLab / GitHub 的原文而不是重写 | 两份都是 MIT，改写要带归属与许可；它们带平台专属 frontmatter 字段；措辞也不合 `writing-for-agents`（禁令式表述、复述环境） |
| 把拆分与落地细节全放进 `SKILL.md` | 每次运行都要读，只有个别分支用得到 |
| user-invoked（`disable-model-invocation: true`） | agent 提交前必须能自己到达它；user-invoked 只有人能触发 |

## 3. 四处冲突的裁决

| 冲突 | 采纳 | 依据 |
| --- | --- | --- |
| 冒号后首词大小写 | 小写 | Conventional Commits 1.0.0 的示例与 commitlint 生态都是小写；GitLab 那份的规则表要求大写，但它的 CC 示例自己就是小写 |
| 标题长度 | 72 字符（含前缀） | 两份官方 skill 一致；Chris Beams 的 50 字符是更早的建议 |
| 类型前缀 | 默认带类型 | 本规范默认走 Conventional Commits；GitLab 把 `feat:` 列为红旗，只在不用 CC 的仓库成立 |
| issue 引用 | 放 footer：`Refs: #456`、`Closes #123`，或完整 URL | 引用不进标题，标题保持独立可读；`Token: value` 形式 git 能当 trailer 解析；完整 URL 离开托管平台仍可读 |

## 4. 契约

- **frontmatter 子集**：`frontmatterFileProblems` 对本地 skill 同样生效——首行 `---`、闭合 `---`、每行一个 `key: value` 单行纯量、必须有 `name` 与 `description`、值不能为空、不能以 YAML 指示符开头、不能含 `": "` 与 `" #"`。`description` 因此写成一句不含冒号的话。
- **本地 skill 契约**（`TestLocalSkillsStayInRepo`）：不带 `bonsai-distribute: true` → 不进 `internal/assets/tree/`；`.claude/skills/commit-messages` 必须是指向 `../../.agents/skills/commit-messages` 的 symlink（或内容为该目标的普通文件）。
- **正文承载的规则短语**：prd.md AC 2 的 15 个短语必须逐字出现在 `SKILL.md` 里。

```ref
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "措辞与信息层级依据：正向表述、单一来源、不复述环境"}
{"ref": ".agents/skills/writing-for-agents/SKILL-MECHANICS.md", "reason": "model-invoked 与 description 触发分支的判据"}
{"ref": "internal/assets/frontmatter_test.go", "reason": "frontmatter 纯量子集，description 不能含 ': '"}
{"ref": "internal/assets/sync_test.go#TestLocalSkillsStayInRepo", "reason": "本地 skill 必须有 .claude/skills 链接、不得进嵌入树"}
{"ref": "internal/assets/assets.go#SkillDistributed", "reason": "不带 DistributeTag 的 skill 不被 sync 嵌入"}
{"ref": ".agents/skills/writing-for-users/SKILL.md", "reason": "本仓库既有的不带 tag 的本地 skill 先例"}
```

## 5. 逐字文本

落地时三个文件逐字采用本节文本，不改写、不增删。review 阶段（2026-12-26）按用户裁决修订了 §5.1 的两处与 §5.3 的一处措辞，理由见 `implement.md` 的 Dispatcher notes。

### 5.1 `.agents/skills/commit-messages/SKILL.md`

````markdown
---
name: commit-messages
description: Use when about to run git commit, when writing a commit message, or when splitting changes into commits — the repository's written rules first, then Conventional Commits with the staging, commit and verification steps.
---

# Commit messages

One format for every commit message, and one place that decides which rules apply: the repository's written rules when it has them, this standard when it does not.

## Which rules win

1. **Written rules in the repository** win over everything here — whatever the repository states about commits, in a config, a doc, a hook or a skill.
2. **This standard** applies to whatever those rules leave open.
3. **Observed history** — what `git log` shows — is evidence about rule 1, never a rule itself. History without types, or mixing two styles, means no convention was ever chosen: use this standard.

When history is consistent, deliberate and different from this standard, and nothing is written down, ask the user once which wins, then write the answer into the repository's rules — [references/ADOPTING.md](references/ADOPTING.md) has the question and the paragraph to add.

Never rewrite existing commits to fit a convention. It applies from the next commit on.

## Message format

```text
<type>(<scope>): <summary>

<body>

<footer>
```

The scope, the body and the footer are optional; without a scope write `<type>: <summary>`.

- Write the summary in the imperative mood, so the subject completes "If applied, this commit will …".
- Start the summary lowercase and leave the period off — it is a title, not a sentence.
- Keep the first line at 72 characters or less, prefix included.
- Leave one blank line between the summary and the body, and wrap the body at 72 characters.
- In the body, tell why, not what; the diff already shows what changed.
- Put issue references in the footer, never in the summary: `Refs: #456`, `Closes #123`, or the full URL when the reference should still read outside the hosting platform.

| Type | Use it for |
| --- | --- |
| `feat` | a new feature |
| `fix` | a bug fix |
| `docs` | documentation only |
| `style` | formatting only, no change to behaviour |
| `refactor` | a code change that is neither a feature nor a fix |
| `perf` | a performance improvement |
| `test` | new or changed tests |
| `build` | the build system or its dependencies |
| `ci` | the CI configuration |
| `chore` | other maintenance |
| `revert` | a revert of an earlier commit |

A breaking change takes `!` before the colon, or a `BREAKING CHANGE:` footer:

```text
feat(api)!: remove the v1 endpoints

BREAKING CHANGE: Clients must use the v2 endpoints.
```

## Steps

1. **Read the rules.** Look for a commitlint config, `CONTRIBUTING.md`, `AGENTS.md`, a commit template, a `commit-msg` hook and the repository's own skills; then read `git log --oneline -20` for the evidence. Settle which level applies to this commit.
2. **Read the changes.** `git status --porcelain`, `git diff --staged`, `git diff`. With nothing to commit, say so and stop.
3. **Stage one logical change.** A commit carries one logical change; when the staged set holds more, split it — [references/ATOMIC-COMMITS.md](references/ATOMIC-COMMITS.md) has the staging moves. Stage by path; `git add -p` and `git add -i` wait for a person.
4. **Write the message** from the staged diff: the type from the kind of change, the scope from the area it touches when the summary alone does not name it, the summary from what the change does.
5. **Commit** when the user asked for a commit; when they asked only for a message, stop here. Give each paragraph its own `-m`, or write a long message to a file and commit with `-F`.
6. **Check the result.** `git log -1 --stat` and `git status --porcelain`.

## Safety

- Keep hooks on: commit with the repository's hooks running, and fix what a failing hook reports rather than passing `--no-verify`.
- Leave pushed commits alone — no amend, rebase or reset on them.
- Push only when the user asks.
- Keep secrets out of commits: `.env` files, credentials, private keys.
- When a merge, cherry-pick or revert is in progress, commit with `--no-edit` so the message Git prepared survives.
````

### 5.2 `.agents/skills/commit-messages/references/ATOMIC-COMMITS.md`

````markdown
# Atomic commits

A commit carries one logical change, so it can be reviewed, reverted and bisected on its own. This file is the detail behind step 3 of [SKILL.md](../SKILL.md): when to split, how to stage the split, and what an operation in progress means for staging.

## When to split

Split when the staged set answers more than one question — a refactor beside a behaviour change, a bug fix beside a new feature, a dependency bump beside unrelated edits. A subject line containing "and" is the usual sign.

Spanning many files is not a reason to split: one logical change often touches several. Unrelated changes are, however small.

## How to stage a split

Unstage what belongs to another change, then stage this one by path:

```bash
git reset -q -- path/to/other-file
git add -- path/to/this-file
git add -- 'src/components/'
```

Quote a glob so the shell does not expand it before git sees it. Read `git diff --staged --name-only` back before writing the message.

Splitting one file needs a person: say so and let the user stage it.

## When an operation is in progress

A merge, cherry-pick, revert or rebase may already be under way, and the index may hold conflict entries. Unstaging then drops the other side's changes.

```bash
git rev-parse -q --verify --symbolic-full-name MERGE_HEAD
git rev-parse -q --verify --symbolic-full-name CHERRY_PICK_HEAD
git rev-parse -q --verify --symbolic-full-name REVERT_HEAD
git diff --name-only --diff-filter=U
git status --long
```

Each `rev-parse` prints a ref name when its operation is in progress, and nothing otherwise. When one does, or when the `git diff` lists unmerged files, leave the index alone and skip the split; the safety rule in [SKILL.md](../SKILL.md) covers the commit itself. A rebase in progress is not a state to commit from: say so and stop.
````

### 5.3 `.agents/skills/commit-messages/references/ADOPTING.md`

````markdown
# Adopting this standard where history differs

The case: the repository's rules leave these commits open, and its history is consistent and deliberate but different from this standard — no types, another prefix, another subject style. History alone decides nothing, so the choice belongs to the user, made once and then written down.

## Ask once

Put the question in one line, with both outcomes:

- **Keep the existing style.** It becomes a written rule and wins over this standard from then on.
- **Adopt this standard.** New commits follow it; existing commits stay as they are.

## Write the answer down

Add a short section to the repository's `CONTRIBUTING.md` or `AGENTS.md`, where a reader of the repository finds it, so the next agent reads a written rule instead of asking again. One paragraph is enough:

```markdown
## Commit messages

Commits follow Conventional Commits: `<type>(<scope>): <summary>`, imperative mood, first line at 72 characters or less.
```
````
