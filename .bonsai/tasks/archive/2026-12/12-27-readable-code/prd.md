Process: coder: skip (交付物是措辞由用户判断的文字：一个技能、两份 agent 定义、两个阶段技能里的几句、docs 的一节加一条，外加守卫测试里几行和一个链接) · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — 注释、文档和代码可读性的资产：readable-code 技能，coder 和 reviewer 调用它

## Goal

这个任务给 Bonsai 加一份关于注释、文档和代码可读性的原则，并把它接进任务的固定流程。

它立的规矩是三句话：

- 代码库是事实来源。要靠注释才读得懂的代码，先改代码：改名、改类型、挪位置。代码自己说不出“为什么”时才写注释，所以写注释是降级。
- 一个任务的理由大多已经在任务文档里，就是 `prd.md` 的“决定与理由”，有 `design.md` 时还有它。只有代码自己说不出来的“为什么”才写到代码旁。
- 项目级的文档（`docs/`）不跟着任务变，只有设计和架构变了才写它。

交付四样东西：

1. 新技能 `readable-code`，只有 `SKILL.md` 一个文件。模型能自己触发，也随 `bonsai init` 分发。原则和做法都写在这个文件里：值不值得写，先改代码再写注释，删除清单，放在哪里，审计的范围和结论。写得通用，别的项目也能用。仓库里再为它建一个链接 `.claude/skills/readable-code`，和别的技能一样。
2. coder 和 reviewer 两份定义让 agent 调用这个技能。coder 写代码时照它做。reviewer 多做两件事，记录和审计，界线见“决定与理由”第 7 至 9 条。两份定义还各写明任务目录里它可以写的一处：自己做的决定记进 `prd.md` 的“决定与理由”，见第 24 条。
3. bonsai-code 和 bonsai-review 各加几句：编码时做的决定写回 `prd.md`；`self-check` 时主会话调用技能，只检查这次 diff 新写的注释；reviewer 返回里的问题由主会话回答，再续聊发回给它。主会话自己写代码时直接调用技能，不另加规则。
4. `docs/design-decisions.md` 加一节，写明理由放在哪里、为什么；另一节加一条，写明 subagent 和主会话之间怎么通信。

## Non-goals

- 不改 CLI，不改 bonsai-plan、bonsai-start、bonsai-finish，不改根 `AGENTS.md` 和 README。README 没有逐个列技能，它的话没有一句因为本任务变假。bonsai-doc-reviewer 只换 Return 的格式，规则和检查不动，见第 31 条。
- 不带旧工作流里让规范文件退役的那一步，也不带它和特定仓库绑定的放置规则。
- 不带和语言相关的句子。注释在一种语言里怎么写，由模型按语言决定。
- 不带术语标记。术语留在 `prd.md` 里。
- 不回头清理仓库里现有的注释和指令文件。审计只对以后任务的 diff 生效。
- `self-check` 的任务不清理改动附近原有的注释，不查目录级 `AGENTS.md`，也不把任务文档里的理由补到代码旁。见“决定与理由”第 12 条。
- 不提交 `.zcode/agents` 里的模型档位改动。根目录的安装副本由落地后的 `bonsai update` 更新。
- 不动其他未完成的任务。不修 Windows 的 CI，不给 `writing-for-users` 补句，这两件各是一个小任务。

## 现状与事实

**来源和带过来的原则**

- 原则的来源是研究任务 `12-26-long-term-value` 读过的旧工作流收尾技能，和它引用的注释标准。原文在本机的研究任务目录里，不入库，所以这里不设 ref。带过来的原则全部列在下面，任务文档自己够用。
- 值不值得写的共同标准：一个事实不在代码里，而且没有这次上下文的读者会被误导或困惑，才记录。值得写的有三类。意图：为什么这样，被否的做法是什么。契约：对别的服务、别的仓库或别处运行配置的依赖。意外：代码写的是怎么做，行为却和读者预期的不一样。
- 先改代码，再考虑注释。要写一条解释代码怎么工作的注释之前先改代码：改名让名字说出它做什么，改类型让坏状态构造不出来，把逻辑挪到读者会找的地方。注释只写为什么：不显然的约束，被否的做法，设计上去不掉的变通。一个改动加了好几条解释“怎么做”的注释，说明设计有问题，报告它，不是记录它。
- 删除清单：复述代码的（名字、步骤、分支、类型、字段、枚举值）；指向会被归档或重编号的文档的（写任务号或函数名，不写章节号）；会漂移的值（数量、阈值、时长、配置值，写键名或常量名）；历史和叙述（“为 X 加的”“现在我们”“以前”）；重复测试名或断言的测试注释。
- 放哪里：一个函数或调用点的事，注释在它旁边，这是默认位置。一个目录里多个文件共用的原则，或者代码显示不出来的仓库外事实，写该目录的 `AGENTS.md`，只在注释装不下时才写。再往上是按路径生效的规则文件，只有特定的 harness 读，是最后手段。
- 目录级 `AGENTS.md` 的范围。这份文件对它所在目录下的所有文件生效：agent 动这个目录里任何一个文件，它都会被读进上下文。所以写之前要数两个数，一个是这份文件会被多少个文件触发，一个是这个陷阱真正存在于几个文件里，两个数要接近。陷阱真正存在的文件超过五个，说明它不是一个具体的陷阱，而是整个目录都要遵守的原则，这时该写成一句原则或包的文档注释，不该写成“某个陷阱和它的处理办法”。触发的文件远多于陷阱所在的文件，说明放的位置太高，把 `AGENTS.md` 放低一层，放进恰好装着这几个文件的那个子目录。这几个文件在目录里分散着，没法用一个子目录圈起来，就不用目录级 `AGENTS.md`：在主要的那一处写注释，其他几处写上那个函数的名字。此外一屏以内，只写陷阱和做法，不写历史；写变量名或配置键名，不写值；一个陷阱跨两处，写在主位置，另一处写那个函数名。
- 指令文件：`AGENTS.md` 是真文件，同目录的 `CLAUDE.md` 是指向它的链接，改 `AGENTS.md`。删减的标准是空操作测试：每一行都要改变 agent 的做法，或者指向真实存在的东西。指令文件里不写签名、目录结构、测试矩阵和行号。
- 落笔之前对着代码核实。核实不了的笔记不写。
- 注释和它描述的声明在同一次编辑里写。写代码的 agent 写，评审的 agent 查。评审是兜底，不是注释产生的方式。
- 审计由没写这份 diff 的 agent 做，因为写的人判断不好代码已经显示了什么。范围是改动的地方加上它的邻域。每一项给一个结论，看着没问题的也给。删减和更新要给出替换文字。已经和代码不符的说法是删除，不是更新。
- 任务的叙述（做了什么、为什么）留在任务文档里，随任务归档，不复制进注释或 `AGENTS.md`。
- 两个写法：决定标记，一行，以 `ADR:` 开头，写在它管的那条声明上；`TODO(任务号)`，写推迟了什么、为什么。

**现在的接法**

- coder 定义里没有关于注释的话。第 0 步读 `AGENTS.md`、任务文档和它们的 ref。`coder: skip` 时由主会话写代码。
- reviewer 定义是修复式的：对照任务文档审 diff，直接改。返回里是发现与修复、判据、验证输出。没有记录和审计这两件事，返回里也没有放问题的位置。
- coder 和 reviewer 两份定义都写着任务目录只读（The task directory is read-only）。所以编码和评审时 subagent 自己做的决定只能写在返回里，由主会话记进任务文档。
- 提交都是主会话做的。bonsai-code 第 4 步、bonsai-review 第 2 步和第 4 步、bonsai-finish 第 1 步和第 2 步，每一处都写着 commit on confirmation, skip on refusal；两份定义写着 Git stays with the dispatcher。二进制只运行三条读状态的 git 命令，在 `internal/task/git.go`。
- bonsai-code 第 4 步在编码后的暂停里重读 `code-reviewer`。级别变了改在 Process 行上，有 `implement.md` 时也记进它的 Dispatcher notes。编码时做的决定现在没有指定的去处。
- bonsai-review 第 4 步逐条呈现发现和修复，由用户接受或拒绝。拒绝的让 reviewer 改回去，接受的提交后再派一次。
- `self-check` 的任务不派 reviewer。
- `prd.md` 每个任务都有“决定与理由”。`implement.md` 的 Dispatcher notes 只在有 `implement.md` 时存在。

**仓库里的相关事实**

- `.agents/skills/` 下，frontmatter 带 `bonsai-distribute: true` 的技能才进嵌入副本、才分发。现在分发的是 bonsai-start、bonsai-plan、bonsai-code、bonsai-review、bonsai-finish、writing-for-agents。同步时整个技能目录进嵌入副本。
- `.claude/skills/` 下每个技能有一个入库存放的链接，指向 `../../.agents/skills/<名字>`。以前加新技能时，链接跟着那个技能的提交入库，commit-messages 是 `3e58813`。
- 根目录的正本改完后跑 `go generate ./internal/assets`，三个测试守着嵌入副本和正本一致。
- 钉着技能和定义文字的测试都在 `internal/assets/`，新加的句子都要从它们下面过。`process_test.go` 钉着 doc-reviewer 的 `Change nothing`、bonsai-plan 的 `Process: coder: <`、文档评审在 advance 之前；它的夹具 `processCleanSet` 里只有 bonsai-plan 和 doc-reviewer 两个文件，子测试现在是 4 个。`base_test.go` 要求 bonsai-review 带着字面量 `base commit`、bonsai-plan 在第一次 `bonsai task advance` 之前提到 `branch convention`，并且任何 `bonsai-` 开头的技能和定义里都没有 `working-tree diff`。`skills_test.go` 要求 `bonsai-` 开头的技能里没有字面量 `"status":`。`readable-code` 不以 `bonsai-` 开头，后两条扫不到它。
- 技能和定义的 frontmatter 里，值不能含“冒号加空格”，也不能含“空格加井号”，也不能以 YAML 的指示符开头。引号算指示符，所以不能用引号把值括起来。守着这件事的是 `TestShippedFrontmatterUniversalYAML`。
- 根 `AGENTS.md` 写着文档就在代码里，也就是注释和它自己；设计背后的原因和被否的做法在 `docs/`。`CLAUDE.md` 是指向它的链接。`docs/` 的规矩是每一行都给用户看，设计变了才写。
- 仓库的 Go 代码里现在没有决定标记，也没有 `TODO(任务号)`。
- 在一个空的临时仓库里跑 `bonsai init --platform claude`，今天装出来的技能里没有 `readable-code`。

**subagent 能不能调用 skill**（2026-12-27 查的）

- ZCode 能。派 `bonsai-doc-reviewer` 做了一次探测：它的工具里有 `Skill`，调用 `writing-for-users` 成功，技能正文加载了。
- Claude Code 能。官方文档写明 subagent 可以通过 Skill 工具调用技能，定义里不写 `tools` 时继承 subagent 可用的全部工具。文档另有一句：后台运行的 subagent 会少掉一部分内建工具，没有说是哪些。
- OpenCode 和 Codex 的文档没有说 subagent 能不能调用 skill，只写了 skill 的加载是每个 agent 可以单独允许或拒绝的一个动作。MCode 没有查到。
- Bonsai 的三个 agent 定义都没有写 `tools`，在各平台上不限制工具。
- 改之前，ZCode 会话库里 32 个 subagent 会话没有调用过 `Skill`，因为没有哪份定义让它们调用过。

**subagent 和主会话之间的通道**（2026-12-27 查的）

- 派发时给一段输入，返回时收一条消息。这两样各平台都有。
- 续聊是接着原来那个 subagent 的对话继续发消息。ZCode 有，本任务的两轮评审之间用过。Claude Code 据用户所知也有，但隔太久就续不上。其他平台没有核实。
- 所以依赖续聊的规则，在不支持续聊的平台上要能自然退回重派。

```ref
{"ref": ".claude/agents/bonsai-coder.md", "reason": "加一句：写代码时调用 readable-code 技能；任务目录只读那行改成可写的一处"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "加记录和审计两件事，返回里加问题的位置；任务目录只读那行改成可写的一处"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "第 4 步加一句和一个分句：编码时的决定写回 prd.md；self-check 时调用技能"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 4 步加几句：处理返回里新增的部分，答案续聊发回"}
{"ref": "internal/assets/process_test.go#processContract", "reason": "守卫加两条，夹具跟着改"}
{"ref": "internal/assets/base_test.go", "reason": "也钉着技能和定义的文字，新句子不能含 working-tree diff"}
{"ref": "internal/assets/skills_test.go", "reason": "扫 bonsai- 开头技能里的字面量"}
{"ref": "internal/assets/frontmatter_test.go", "reason": "frontmatter 的值要满足的规则"}
{"ref": "internal/assets/assets.go#DistributeTag", "reason": "技能带这个标记才分发"}
{"ref": "internal/assets/init_test.go", "reason": "TestInitPlatformSubset 里一处自己和自己比的总数检查要删"}
{"ref": "internal/assets/mcode_test.go", "reason": "一处自己和自己比的总数检查要删"}
{"ref": "cmd/bonsai/main_test.go", "reason": "一处自己和自己比的总数检查要删"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "技能和定义的写法"}
{"ref": ".agents/skills/writing-for-agents/SKILL-MECHANICS.md", "reason": "模型触发的技能怎么写 description"}
{"ref": "docs/design-decisions.md", "reason": "加一节：理由放在哪里；subagent 一节加一条"}
{"ref": "docs/index.md#catalog", "reason": "加了节要改目录一行"}
{"ref": "AGENTS.md", "reason": "文档在代码里这句话，CLAUDE.md 是链接"}
```

## 决定与理由

**研究里定下的（用户，2026-12-27）**

1. 这块资产单独成一个任务，排在文档划分之后。
2. coder 也调用这个技能，写代码时照它做。理由：写的人按原则写，reviewer 少返工。注释本来就该和声明在同一次编辑里写。
3. 名字用 `readable-code`。用户先提的是 `code-readable`，今天开任务时用户自己写的是 `readable-code`。
4. 技能让模型能自己触发。理由：`self-check` 的任务要能调用它。常驻上下文的代价用户接受。
5. 带进两个写法：决定标记和 `TODO(任务号)`。
6. 和语言相关的句子不带。
7. reviewer 的界线分三种情况。它读不到对话，对话里说过、文档里没写的理由它只能猜，所以只写任务文档里已经写明的理由，或者它自己记进“决定与理由”的决定（第 24、25 条）。
   - 文档写了理由，代码旁没有注释。先看代码能不能自己说出来。能靠改名、改类型、挪位置说清楚的，改代码，不写注释。代码表达不了的“为什么”，reviewer 照文档的话写一条注释。
   - 理由管整个项目。`docs/` 不是任务理由的去处。reviewer 对 `docs/` 只查一件事：这个改动有没有让某一页变成假的。有就提出来给用户逐行看，自己不落笔。
   - 代码提出了问题，文档和注释都没回答。reviewer 把问题列进返回，主会话从对话里回答，答不了就问用户，再续聊把答案发回给它。某条注释要靠这个答案成立的，主会话先把这条理由记进“决定与理由”（第 24 条）。
   - 大多数任务什么都不记录是正常结果，检查不是为了产出注释。
8. 审计的范围：每个改动块和它所在的函数或代码块里的注释，新的旧的都算；从仓库根到每个改动文件路径上的目录级 `AGENTS.md`；只读过、没改的文件不算。每一项给一个结论：保留、删减、更新、删除，或者改代码，各带一句理由。和代码不符的说法是删除，不是更新。

**开任务后定的（2026-12-27，在 PRD 暂停里逐条过过）**

9. reviewer 对注释直接动手，对指令文件和 `docs/` 只报告。用户同意。改动块和它所在函数里的注释，结论是删、删减、更新的，reviewer 直接改，结论和理由写进返回。目录级 `AGENTS.md` 和 `docs/` 的页面是指令和设计文字，措辞由用户判断，按“谁写”的规则归主会话，所以 reviewer 只给结论和建议的文字。理由：reviewer 本来就是修复，不是报告。改动邻域里一条复述代码或已经变假的注释是 diff 里的缺陷，和别的缺陷一样直接修。被否的做法是全部只报告，那是旧工作流的做法，reviewer 会变成报告式，主会话要多做一轮。
   - 结论是改代码的（改名、改类型、挪位置）：reviewer 直接做，范围限于改动块所在的函数内。超出这个范围的重构只报告，由用户定，同意就交回 reviewer（第 27 条）。理由：函数内的改名和挪动风险小，当场能验证；更大的重构会改变 diff 的范围，该由用户定。
   - reviewer 的返回因此多四部分：它记进“决定与理由”的决定；照文档写下的注释，各带它依据的那条理由；审计的结论，直接改过的写明改了什么，只报告的给出建议的文字；代码提出而文档没有回答的问题。
10. bonsai-review 第 4 步加几句，处理返回里新增的部分。我的提议，从第 7、9 条推出来，用户在 PRD 暂停没有异议，评审后按第 24、25、27 条补全。只报告的两类结论，目录级 `AGENTS.md` 和 `docs/` 的页面，由主会话处理，自己改，或者把变成假的那一页请用户逐行看。只报告的、超出所在函数的改代码由用户定。返回里的问题，主会话从对话里回答，答不了的问用户，注释要靠的答案先记进 `prd.md`，再续聊发回给 reviewer；之后照旧再派一次。
11. 编码时做的决定写回 `prd.md` 的“决定与理由”，带理由。bonsai-code 第 4 步加一句。我的提议，用户没有异议。理由：`prd.md` 每个任务都有，只写 `prd.md` 的任务也有这个去处。coder 做的决定，任务文档里还没有的，由 coder 自己记进“决定与理由”（第 26 条；这一句原先写的是任务目录对 coder 只读，已作废）。被否的做法是写进 Dispatcher notes：只写 `prd.md` 的任务没有它，而且那里记的是派发上的决定。
12. `self-check` 的任务只检查新写的注释。用户的设想；我原先写成“轻用”，用户说读不懂，改成了直说。Process 行写 `code-reviewer: self-check` 的任务不派 reviewer，所以没有人做第 7、8 条里的记录和审计。这时主会话在自查 diff 时调用 `readable-code` 技能，只检查这次 diff 新写的注释：复述代码的、已经和代码不符的、指向会被归档的任务文档的，删掉。它不清理改动附近原有的注释，不查目录级 `AGENTS.md`，也不把任务文档里的理由补到代码旁。bonsai-code 第 4 步的 `self-check` 分支加一个分句，写明调用技能和这个范围。理由：这类任务通常很小，为一个很小的 diff 做完整的审计不值得。
13. 技能只有 `SKILL.md` 一个文件，原则和做法都在里面，不分出原则文件。用户的提议。理由：原先分成“薄技能加原则文件”，唯一的用处是让 coder 和 reviewer 的定义能直接指向那个文件。用户 2026-12-27 提出让它们直接调用技能，因为 agent 都能调用 skill，文件就不用拆了。被否的做法是薄技能加一份 `references/PRINCIPLES.md`。
14. coder 和 reviewer 的定义写“调用 `readable-code` 技能”，后面用括号标出技能的目录，不写条件句。理由：ZCode 和 Claude Code 已确认 subagent 能调用 skill，OpenCode、Codex、MCode 没有核实。标出位置只多几个字；调不到技能的模型看到位置会自己去读，读文件和调用技能到的是同一份内容。经过：这是我的提议，先写成“带上文件路径，并写明没有调用技能的工具就读这个文件”；用户先决定去掉，问清是哪三个平台、去掉以后会怎样，改为先加上；第二轮评审指出那句条件只覆盖“没有工具”，覆盖不了工具在但不认识这个技能；用户 2026-12-27 定为只标位置。见第 28 条。
15. 技能分发，frontmatter 带 `bonsai-distribute: true`。从用户“资产写得通用，别的项目也能用”的要求推出来的，用户没有异议。`.claude/skills/readable-code` 链接写进本任务的提交，做法和 commit-messages 那次一样。
16. 技能的开头是“先改代码，注释是降级”，不沿用来源里“注释是保存知识最便宜的地方”。“`docs/` 不跟着任务变”这一条是新加的。理由：用户 2026-12-27 的三点强调。
17. 守卫测试加两条：coder 和 reviewer 两份定义都必须出现技能名 `readable-code`。夹具 `processCleanSet` 加上这两个文件；每条新规则配一个反例用例。我的提议，用户没有异议。理由：这是两份定义和技能之间的接线，断了没有别的测试会红。和 `process_test.go` 现在钉的三条同类。
18. `docs/design-decisions.md` 加一节，标题用英文 `Where a reason lives`，四条；`docs/index.md` 的目录行跟着改。我的提议；用户问了具体加什么，看过草稿，没有异议。这一节只写四件事。第一件，注释为什么排在“代码自己说清楚”之后。第二件，代码旁写什么、什么时候写：代码显示不出来的理由，和声明在同一次编辑里写，而且只在没有这次上下文的读者会被误导时才写。第三件，理由的三处落点和各自的边界：任务文档收一个任务的理由，归档后留在那里；代码旁收代码显示不出来的理由；项目文档不跟着任务变，设计和架构变了才写，任务只在自己让某一页变成假的时候动它。第四件，为什么由 reviewer 查这三处，并且只写任务文档里已有的理由，其余的报告。它不写文件路径、测试和某个任务的安排，那些是任务文档的事。理由：这是设计层面的新增，工作流对注释、文档和可读性有了立场，而 `docs/` 收的是设计背后的原因。每一行照规矩先给用户看。被否的做法是不动 `docs/`：那一页会在“原因写在哪里”上空着，而技能文件里放得下做法，放不下为什么。
19. 主会话直接用技能，bonsai-code 不为“主会话自己写代码”加句子。用户的提问定下的。技能的 description 写明触发的情况：写代码或改代码；写注释或判断一条注释；审一个 diff 的注释；决定一句话该进注释、目录级 `AGENTS.md` 还是项目文档。理由：模型触发的技能靠 description 触发，Bonsai 的写法规则是先把 description 写准，不够才加固定指向；项目也约定原生的 agent 机制优先。用户 2026-12-27 在 PRD 暂停指出了这一点。被否的做法是 bonsai-code 第 3 步加一句，让主会话写代码前先读一份原则文件：那是趁触发条件还没证明不可靠，先加了一条固定规则。coder 和 reviewer 不一样，它们是 subagent，各自读定义，定义让它们调用技能，那就是它们必经的路径。
20. 不改 README 和根 `AGENTS.md`。我的提议，用户没有异议。理由：README 没有逐个列技能。`AGENTS.md` 那句“文档就在代码里”说的不是注释多少，没有变假。coder 和 reviewer 走的路径上已经有定义让它们调用技能。
21. 只写 `prd.md`，四条理由都成立。顺序不是约束，只有一条常规顺序：正本都改完后再跑 `go generate`。撤销就是 revert 这一个提交。要单独留档的只有决定，都在这一节里；技能文件和两份定义是交付物本身，编码时写。项目的验证覆盖了漂移、frontmatter 和守卫，验收标准只加本任务自己的检查。
22. 写代码时发现的，超出原计划：四个测试写死了 init 装出来的文件总数和技能链接数，在 `cmd/bonsai/main_test.go`、`internal/assets/init_test.go` 的两处和 `internal/assets/mcode_test.go`。多一个分发的技能，它们就各差一。没有改数字。`wantSkills` 加上 `readable-code`。其余三处当时改成用 `Manifest()` 和 `FilterFiles()` 从嵌入的文件清单里数出来，后来发现是自己和自己比，删掉了（第 29 条）。`TestInitFreshProject` 里那个写死的总数和注释里的算式，本来就重复了它前面按嵌入清单做的检查，删掉。理由：这些总数每加一个技能就过时一次；本任务发的技能自己就写着，会漂移的数不要写进注释，让它指向名字。规划时不知道有这几处。
23. 写代码时定的：reviewer 定义不把“记录”和“审计”写成两个带名字的步骤，按权限写成三条规则：能写什么，能直接改什么，只能报告什么。用户 2026-12-27 在编码后的暂停问有没有必要分成两步。理由：它们是 reviewer 带着同一份技能把 diff 看一遍，不是先后两个动作；分成两步是沿用旧工作流的样子。第 7、8、9 条的界线都还在，只是换了组织方式。

**评审后定的（2026-12-27，两轮评审之后，用户先退后一步看了设计，再批准）**

24. subagent 和主会话之间怎么通信，统一成四条。用户定的，理由也是用户的：能顺手改代码的就顺手改；文档用来沉淀有价值的、持久的内容，不用来传递中间消息。
   - subagent 发现问题直接改代码，不提交。提交都是主会话做的，每一个都等用户确认。
   - 有问题写在返回里问主会话。主会话回答，尽量续聊发回原来那个 subagent。技能里只写“续聊”，不写平台差异，也不写续不上怎么办：不支持的平台自然会重派，这是用户的批注。
   - subagent 自己的判断，直接记进 `prd.md` 的“决定与理由”，带理由。判断指任务文档里还没有的决定。只是把代码改得和文档一致，不记。coder 和 reviewer 一样，见第 26 条。
   - 答案是中间消息，不记进文档。只有一种例外：某条注释要靠这个答案成立。注释会一直在，理由就得跟着留下来，所以由主会话先把这条理由记进“决定与理由”，再续聊。

   这四条写进 `docs/design-decisions.md` 的 “Why a subagent writes the code” 一节，一条。文字用户 2026-12-27 批准时看过：

   > A subagent fixes what it finds in code and never commits; every commit is the main session's, on the user's confirmation. It asks its questions in its return, and the main session answers by resuming the same agent. A decision it makes itself, one the task docs do not already hold, it writes under Decisions and reasons in `prd.md`. The task docs keep what is worth keeping; what matters to one run only travels as a message.

   被否的做法有两个。一个是 subagent 只读、只返回消息，由主会话动手改。我的提议是保留 subagent 直接改，用户确认。理由：发现问题时的人和改它的人被拆开，主会话要读懂改法、动手、再派人验证，最紧的主会话上下文多花一轮；而“只读”换来的那点安全，提交这道关已经给了，subagent 写的任何东西都要用户接受才提交。另一个是让 reviewer 改任务文档来传消息。理由：任务文档是后面各个阶段照着执行的约定，中间消息走返回更直接。记下的唯一一次 reviewer 越界是 2026-12-22，它在用户接受前就提交了，原因是我派发时的说明写了让它提交。
25. reviewer 记进去的决定成了任务文档里的理由，它可以为这条理由写注释。从第 24 条推出来的，用户确认过。所以它写注释的规则多一个来源：任务文档里找到的理由，或者它自己已经记进“决定与理由”的决定。评审暂停时主会话呈现三样：reviewer 新增的决定、它的修复、它写的注释，用户逐项接受或拒绝。用户在这个暂停里做的决定还是由主会话记，和以前一样。返回因此多一部分，列出它记进去的决定：`prd.md` 在主检出里没有入库，没有 diff 可看。
26. coder 定义的那一行和 reviewer 用同一种写法：任务目录里只写一处，是 `prd.md` 的“决定与理由”。我的提议，用户批准。理由：用户说的是总的标准，coder 也是 subagent，行为要相对统一。`task.json` 仍然只有 CLI 写，bonsai-doc-reviewer 仍然什么都不改，它不做决定。
27. 只报告的、超出所在函数的改代码由用户定，同意就交回 reviewer。第二轮评审发现这一类改动在 bonsai-review 第 4 步里没有去处。我的提议，用户批准。
28. coder 和 reviewer 定义里调用技能那一句，只写调用，括号里标出目录：coder 是 `Before you write code, invoke the readable-code skill (.agents/skills/readable-code) and follow it while you write.`，reviewer 是 `Invoke the readable-code skill (.agents/skills/readable-code). Use it on the diff.`（发出去的文字里技能名和目录各带反引号）。第二轮评审指出原来的条件句只覆盖“没有工具”，覆盖不了工具在但不认识这个技能，本会话里就是这样：技能还没装到主会话所在的检出里。用户的决定：只标位置就够了，模型足够聪明，发现调不到，有位置自己会去找。
29. 三处从 `Manifest()` 和 `FilterFiles()` 数出来、再和 `Init` 的结果比的总数检查删掉：`cmd/bonsai/main_test.go` 的 all 用例、`internal/assets/init_test.go` 的 `TestInitPlatformSubset`、`internal/assets/mcode_test.go`。第二轮评审指出它们是自己和自己比：`Init` 的清单就是用同一个表达式建的，这三处不会因为装错而红。用户同意删。不补新的检查：装出来的技能和文件仍由 `wantSkills` 和 `TestInitFreshProject` 里逐个文件的比对守着。每删一处，返回里写明那个测试还剩什么检查。reviewer 删完后标出一点：`TestInitPlatformSubset` 和 `TestInitMCodeAgents` 原先各自说明的“子集安装的清单是完整的”，现在整套测试里没有端到端的检查了，`TestFilterFilesByPlatform` 只管筛选规则本身。我的建议是不补：一个不自己和自己比的检查只能手写该装哪些文件，那是会变的事实。已在评审暂停里告诉用户。
30. 技能 “Writing a comment” 一节末句补回 not the value，写成 “rewrite the comment so that it points at the name, not the value.”。第二轮评审发现：同一份技能里审计那一步写的是“和代码不符的说法是删除，不是更新”，而这一句只写“指向名字”，读起来正好相反；来源里带着这个限定。用户同意。
31. bonsai-review 第 4 步、bonsai-code 第 4 步，以及三份定义的 Return，从一大段话改成分条列表。用户 2026-12-27 看到第 4 步的新句子后提的：这样的格式模型遵循度更高，人读起来也更容易。第 4 步保留一句起头，下面每条对应返回里的一样东西或暂停里的一个结果，箭头前面是情况，后面是做法，和 bonsai-plan 第 8 步现在的写法一样。Return 每条是返回里的一部分。用户点的是 bonsai-review 第 4 步和 reviewer 的 Return；bonsai-code 第 4 步、coder 的 Return 和 doc-reviewer 的 Return 是我按同一个理由加的，为的是三份定义和两个阶段技能写法一致，用户可以否掉其中任何一处。理由：一段话里挤着五种情况，模型要自己拆；分条以后一种情况一行，返回里漏了哪一样，从形状上就看得出来。

## 验收标准

命令都在代码所在的 worktree 里运行。`base` 是 `task.json` 记下的提交。

1. `sh scripts/verify.sh` 输出 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok`。
2. 技能分发：`grep -c '^bonsai-distribute: true$' .agents/skills/readable-code/SKILL.md` 输出 1。
3. 技能由模型触发：`grep -c 'disable-model-invocation' .agents/skills/readable-code/SKILL.md` 输出 0（`grep -c` 没有命中时输出 0 并以状态 1 退出，这个状态在这里是预期的）。
4. 技能只有一个文件：`ls .agents/skills/readable-code | sort` 只输出 `SKILL.md` 这一行。
5. 技能分节写，每个带过来的原则各自成节：`test "$(grep -c '^## ' .agents/skills/readable-code/SKILL.md)" -ge 8 && echo "skill: 8 sections or more"` 输出 `skill: 8 sections or more`。
6. 带过来的原则里没有排除的内容（语言相关的句子、术语标记、规范文件退役、特定仓库的名字）：`grep -c -i -E 'gofmt|jsx|glossary|tre''llis|gra''b' .agents/skills/readable-code/SKILL.md` 输出 0。匹配式里最后两个名字拆成两段写，是为了不让它们连着出现在这份文档里。
7. coder 定义让 agent 调用技能，括号里标出技能目录：`grep -c -E 'skill \(..agents/skills/readable-code' .claude/agents/bonsai-coder.md` 输出 1。模式里的第一个点匹配路径前的反引号。
8. reviewer 定义让 agent 调用技能，括号里标出技能目录：`grep -c -E 'skill \(..agents/skills/readable-code' .claude/agents/bonsai-reviewer.md` 输出 1。
9. 守卫多了两条规则，每条有反例：`go test -count=1 -run 'TestProcessContract' ./internal/assets` 输出 `ok`；`go test -count=1 -run 'TestProcessContract' -v ./internal/assets | grep -c -- '=== RUN   TestProcessContract/'` 输出 6（改之前是 4：一组对嵌入资产的检查，三个反例）。
10. 嵌入副本和正本一致：`go test -count=1 -run 'TestTreeMatchesCanonicalCopies|TestRenderedAgentsMatchRoot|TestEveryCanonicalAssetIsEmbedded' ./internal/assets` 输出 `ok`。
11. 每个平台渲染出来的 coder 和 reviewer 都带着调用：`for f in internal/assets/tree/.*/agents/bonsai-coder.md internal/assets/tree/.*/agents/bonsai-reviewer.md; do grep -q 'readable-code' "$f" || echo "missing: $f"; done` 没有输出。
12. bonsai-code 里有编码时决定的去处，`self-check` 分支点名技能：`grep -c 'Decisions and reasons' .agents/skills/bonsai-code/SKILL.md` 输出 1；`grep -c 'readable-code' .agents/skills/bonsai-code/SKILL.md` 输出 1 或以上。
13. bonsai-review 第 4 步处理返回里的问题：`grep -c -i 'question' .agents/skills/bonsai-review/SKILL.md` 输出 1 或以上。
14. `docs/` 多一节和一条，只动这两个文件：`grep -c '^## ' docs/design-decisions.md` 输出 6；`git diff --name-only "$base" -- docs | wc -l` 输出 2。`docs/` 里每一行新增或改动的文字，提交前都给用户看过。
15. 新仓库装得到这个技能：`d=$(mktemp -d) && git -C "$d" init -q && go build -o "$d/bonsai" ./cmd/bonsai && (cd "$d" && ./bonsai init --platform claude >/dev/null) && test -f "$d/.agents/skills/readable-code/SKILL.md" && echo "readable-code: installed"` 输出 `readable-code: installed`。改之前这条线什么也不输出：2026-12-27 用 PATH 上的二进制试过，装出来的六个技能里没有它。
16. 改动的文件里没有不该进仓库的名字：`git diff "$base" -- . ':(exclude).bonsai' | grep -c -i -E 'tre''llis|gra''b'` 输出 0。不看 `.bonsai` 目录，因为任务文档归档时随归档提交入库，而这份文档的匹配式里有拆开写的这两个名字。
17. 链接在，指向对的目录：`readlink .claude/skills/readable-code` 输出 `../../.agents/skills/readable-code`。
18. 两份定义都写明任务目录里可写的那一处，不再写只读：`grep -c 'Decisions and reasons' .claude/agents/bonsai-coder.md` 输出 1 或以上；`grep -c 'Decisions and reasons' .claude/agents/bonsai-reviewer.md` 输出 1 或以上；`grep -c 'read-only' .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md` 输出两行，都以 `:0` 结尾。
19. bonsai-review 第 4 步写了把答案续聊发回：`grep -c 'with the answers' .agents/skills/bonsai-review/SKILL.md` 输出 1。
20. 三个测试里不再有从嵌入清单数出来再和 `Init` 比的总数：`git diff "$base" -- cmd/bonsai/main_test.go internal/assets/init_test.go internal/assets/mcode_test.go | grep -c -E '^\+.*(len\(embedded\)|FilterFiles\(embedded)'` 输出 0。
21. 通信那一条在 docs 里：`grep -c 'what matters to one run only travels as a message' docs/design-decisions.md` 输出 1。
22. bonsai-review 第 4 步是分条列表：`grep -c '^   - ' .agents/skills/bonsai-review/SKILL.md` 输出 6 或以上（改之前是 0）。
23. 三份定义的 Return 是分条列表：`awk '/^## Return/{p=1} p' .claude/agents/bonsai-reviewer.md | grep -c '^- '` 输出 8 或以上；对 bonsai-coder.md 和 bonsai-doc-reviewer.md 各输出 3 或以上。
