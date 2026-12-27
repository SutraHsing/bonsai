Process: coder: skip (交付物是一句话，措辞由用户判断) · doc-reviewer: skip (只写 prd.md 的小任务，改动是一句话，没有顺序问题，也没有要单独留档的东西) · code-reviewer: self-check (改动是一行新增，写的就是用户选定的那句话)

# PRD — writing-for-users 补一条：功能的原因和设计归 docs，不归 README

## Goal

给 `.agents/skills/writing-for-users/SKILL.md` 的 README 一节加一条：一个功能的原因和设计写在 `docs/` 下，不写进 README。README 说用户得到什么，不说为什么这样建。

带一个例外，写明哲学原则两处都放：一条说明 Bonsai 本身是什么判断的原则，可能是别人来用 Bonsai 的理由，所以也进 README 的 Philosophy。

## Non-goals

- 不改这个文件里的其他行，不把已经按 80 列折行的正文解开，也不重新折行。
- 不改 README，不改 `docs/` 下的页面。
- 不给这个技能加 `bonsai-distribute: true`。它留在仓库里，不分发。
- 不动另外两个小任务：修 Windows 的 CI；`implement.md` 和 `design.md` 更名。

## 现状与事实

- 这个技能只服务本仓库：description 写的是 Writing Bonsai's user-facing docs。frontmatter 没有 `bonsai-distribute: true`，所以它不进嵌入副本，`bonsai init` 不装它。`.claude/skills/writing-for-users` 是指向它的链接。
- README 一节的结构：一段讲三个问题和 first-success 测试，其中写着 Philosophy 一节能留下来，因为它回答了 “is it for me” 和 “why”；下面三条，分别是 Default path first、Promise behaviour, not mechanism、The quick start is walked。
- 现在的写法只间接带着这个意思：Promise behaviour, not mechanism 讲的是机制的细节交给 `--help`、提示和报错，没有说原因和设计去哪里。照着现在的文字，agent 会把一条“只说行为、不说机制”的 README 条目留下来，哪怕它讲的是一个功能为什么这样设计。
- README 现在有 `## Philosophy` 一节，没有提到 `docs/`。2026-12-27 用户定过：一条核心设计原则既写进 `docs/`，也写进 README 的 Philosophy，因为它说明 Bonsai 是关于什么的判断，可能是用它的理由。
- 文件的正文按 80 列硬折行，frontmatter 的 description 是一行 205 个字符。
- 没有任何测试读这个文件。`sh scripts/verify.sh` 是项目的验证，它里面没有一项看这个文件。
- 用户 2026-12-26 的话：看 README 的人大部分是来用的，极少部分是自己会改的。

```ref
{"ref": ".agents/skills/writing-for-users/SKILL.md", "reason": "要改的文件"}
{"ref": "README.md#philosophy", "reason": "例外说的那一节"}
```

## 决定与理由

**用户定的（2026-12-27）**

1. 文字用变体 B，三句话，放在 Promise behaviour, not mechanism 那一条的后面，自成一条：

   > - **A feature's reason and design go to `docs/`, not the README.** Most people who read the README have come to use Bonsai, and few of them will change it, so the README says what they get, and the documents under `docs/` say why it was built that way. One reason belongs in both places: a principle that says what Bonsai itself is a judgement about. It can be a reason to use Bonsai, so it also goes under Philosophy.

   被否的做法是只写第一句的变体 A：文件上面第二段已经让 Philosophy 回答 “why”，只写 A 会让照着做的人以为 Philosophy 里的内容也该搬走，以后也不再往那里加原则。

**PRD 暂停里用户批准的（2026-12-27，我的提议，用户回复“批准”）**

2. 新加的一条写成一行，不折行，也不动文件里已有的行。理由：diff 里只有这一行新增，评审时一眼看得完。被否的做法是按 80 列折行去配旁边的写法：那会把一句话拆成四五行，和文件里已有的折行问题混在一起。
3. 自成一条，不并进 Promise behaviour, not mechanism。理由：那一条讲的是机制的细节交给 `--help`、提示和报错，这一条讲的是原因和设计交给 `docs/`，两个意思各自一条，每条的开头各说一件事。
4. 只写 `prd.md`，四条理由都成立。顺序不是约束，只有一处要改。撤销就是 revert 这一个提交。没有要单独留档的决定或契约：这句话是交付物本身，记在第 1 条里。项目的验证覆盖了这个改动需要的检查：`verify.sh` 保持全过，验收标准查这一行在不在、位置对不对、有没有多改。
5. 落地时不跑 `go generate`，不跑 `bonsai update`，三个模型档位文件不用收进 stash。理由：这个技能不进嵌入副本，任务不改任何 agent 定义。
6. Process 行三个级别都取轻的：coder 不派，文档评审不派，代码评审由主会话自查。理由见行上括号里的话；按规矩，不派和自查要用户点头，用户 2026-12-27 批准了。

## 验收标准

命令都在代码所在的 worktree 里运行。`base` 是 `task.json` 记下的提交。

1. `sh scripts/verify.sh` 输出 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok`。
2. 这一条在文件里：`grep -c -F "A feature's reason and design go to " .agents/skills/writing-for-users/SKILL.md` 输出 1。
3. 例外也在：`grep -c -F 'It can be a reason to use Bonsai, so it also goes under Philosophy.' .agents/skills/writing-for-users/SKILL.md` 输出 1。
4. 位置在 The quick start is walked 那一条的前一行：`awk '/quick start is walked/{print prev} {prev=$0}' .agents/skills/writing-for-users/SKILL.md | grep -c -F -- '- **A feature'` 输出 1。
5. 只改了这一个文件，只有新增的一行：`git diff "$base" --numstat -- . ':(exclude).bonsai'` 只输出 `1	0	.agents/skills/writing-for-users/SKILL.md` 这一行。
6. 改动里没有不该进仓库的名字：`git diff "$base" -- . ':(exclude).bonsai' | grep -c -i -E 'tre''llis|gra''b'` 输出 0。
