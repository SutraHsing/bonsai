Process: coder: skip (Go 只有三处小改) · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — 三份任务文档各管一件事，四件事都不需要的任务只写 prd.md

## Goal

三份任务文档从此各管一件事，都写明在 bonsai-plan 里：

- `prd.md` 每个任务都写。除了目标、不做的事、验收标准，它多两节固定内容。“现状与事实”放探查到的东西，带指向。“决定与理由”里每个选择带理由，被否的做法写明为什么否。规划定稿前把 `prd.md` 整体重写一遍，讨论里定下的东西一条不丢。
- `design.md` 只在任务有值得单独留档的决定或契约时写，或者有必须一字不差的字符串、落盘格式。
- `implement.md` 只在顺序是真约束、或有一步难撤销时写。它只有步骤、每步的完成判据、Verification、Rollback、Dispatcher notes。没有代码，没有契约，没有逐字文字。
- 四件事都不需要的任务只写 `prd.md`。四件事是：顺序是不是约束；有没有难撤销的一步；有没有要单独留档的决定、契约、字符串或格式；项目的验证命令有没有覆盖这个任务的检查。

另外三件事跟着变：

- 谁写，按写的是什么分，写明在 bonsai-code 里。代码由 coder 写。措辞要用户判断的文字由主会话写，也就是 skill、agent 定义、`docs/` 的页面、README。一个任务两类都有，就各写各的。
- Process 行一项对应一个 agent：`coder`、`doc-reviewer`、`code-reviewer`，各带自己的等级。
- CLI 的规划门槛不再要求 `implement.md`，并且照旧不读 Process 行。

## Non-goals

- 不给 `implement.md`、`design.md` 改名。用户认为两个名字笼统，改名复杂，后面单独开任务。
- CLI 不解析 Process 行，不检查它的格式，也不检查只写 `prd.md` 的条件。
- 不做注释、文档和代码可读性的资产，那是下一个任务。
- 不改 bonsai-start、bonsai-finish、bonsai-release，不改 commit-messages、writing-for-agents、writing-for-users。不修 Windows 的 CI。
- 不提交 `.zcode/agents` 里的模型档位改动。根目录的安装副本（`.zcode/`、`.opencode/`）不在本任务的改动里，落地后由 `bonsai update` 更新。
- 不动其他未完成的任务。`12-21-write-once-rules` 除外：它提的内容并进 bonsai-plan 第 4 步的重写。

## 现状与事实

探查过一遍，下面是改之前的事实。

**门槛和测试**

- CLI 的规划门槛查三件事：`prd.md` 在、`implement.md` 在、任务文档里至少一条 ref 且文件存在。CLI 不读 Process 行。
- ref 从 `prd.md`、`design.md`、`implement.md` 三份文档里抽取，文件不在就跳过。
- `bonsai task advance` 成功时打印 `<目录> -> coding` 和一行 `base: <提交> on <分支>`；门槛不过时报 `… gate failed: <原因>`。
- `internal/task/task_test.go` 里有一组用例，断言缺 `implement.md` 时门槛报错。
- 守卫测试钉着 bonsai-plan 里的字面量 `Process: <docs>`，它的夹具里还写着 ` · doc review: dispatch`。

**写着旧规则的地方**

- bonsai-plan：第 2 步写 `prd.md` 的内容，第 3 步写 `design.md` 的出场条件，第 4 步让 `implement.md` 在没有 `design.md` 时放逐字文字，“The process line”一节写三个旧键 `doc review`、`code review` 和文档字段。
- bonsai-code：description 和第 1 至 3 步都围着派 coder 展开，第 3 步读行上的 `code review`。
- bonsai-review：第 3 步写着 reviewer 跑 `implement.md` 的 Verification 命令。
- 三个 agent 定义：第 0 步把 `implement.md` 当成一定有的文档来读。coder 的 description 和清单规则、reviewer 的清单判据和 Verification 规则，都默认它在。文档评审定义的检查清单里有一条“Process 行和目录里的文档对不对得上”。
- README 的 Task artifacts 一节写着 `implement.md` 由 coder 逐条执行；上面的 subagent 一行也这么写。
- `docs/design-decisions.md` 有两句要变：“`prd.md` and `implement.md` are always written”，以及“There is no mode in which the main session writes the code”。

**旧任务**

- `12-21-write-once-rules` 未完成、未入库，只有一份 `prd.md`。它提一件事：把 bonsai-plan 当时第 3 步里的一句话拆成四条各自独立的规则，因为塞在一句话里的规则没有被照做。本任务重写那一步（现在是第 4 步）时并进来。

```ref
{"ref": "internal/task/advance.go#planningGate", "reason": "门槛现在查什么"}
{"ref": "internal/task/task_test.go", "reason": "断言缺 implement.md 要报错的用例"}
{"ref": "cmd/bonsai/advance_test.go", "reason": "夹具里有 implement.md，注释写着门槛要它"}
{"ref": "internal/assets/process_test.go#processContract", "reason": "守卫钉住的字面量和夹具"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 2 至 4 步和 The process line 一节要重写"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "谁写的规则加在这里"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 3 步提到 implement.md 的 Verification"}
{"ref": ".claude/agents/bonsai-coder.md", "reason": "权限边界改成两段"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "implement.md 有才读它的清单和 Verification"}
{"ref": ".claude/agents/bonsai-doc-reviewer.md", "reason": "第 0 步和 Process 行那条检查"}
{"ref": "README.md#task-artifacts", "reason": "写着 implement.md 由 coder 逐条执行"}
{"ref": "docs/design-decisions.md#why-these-task-artifacts-and-which-are-optional", "reason": "两句要变的理由"}
{"ref": "docs/index.md#how-to-change-these-docs", "reason": "改 docs/ 的规矩：每一行给用户看"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "技能和 agent 定义的写法"}
{"ref": ".agents/skills/writing-for-users/SKILL.md", "reason": "README 的写法"}
```

## 决定与理由

研究里定下、本任务照做的四条：

1. **`design.md` 和 `implement.md` 互不绑定，各有各的出场条件。** 被否掉的做法：像旧工作流那样两份同进同出。否掉它的理由：它们回答的是两个不相干的问题，一个是“有没有要留档的决定”，一个是“顺序是不是约束”。
2. **`prd.md` 多两节，定稿前整体重写。** 理由：`prd.md` 现在在“目标和验收标准稳定时”写一次，之后讨论里产生的决定没有去处；用户担心事后说不清为什么，根源在这里。
3. **只写 `prd.md` 的四个条件。** 理由：有些任务足够小、方案足够明显；四个条件都能判断，由用户在 PRD 暂停时把关。
4. **coder 的权限边界留在 agent 定义里，写成两段。** 有 `implement.md` 时只写清单要的；没有时，验收标准要求的都可以写，不做的事一律不碰。被否掉的做法：逐任务把边界写进任务文档。否掉它的理由（用户，2026-12-26）：边界是稳定的，不属于某个任务。

访谈里定下的六条：

5. **逐字文字的范围（2026-12-27，用户定）。** `design.md` 只放两类逐字内容：给用户或别的系统读的字符串，落盘的格式。skill、agent 定义、`docs/` 的页面、README 这类文字不预先写，编码时直接写，用户看 diff。被否掉的做法：把“必须和用户批准的内容一字不差的文字”都放进 `design.md`，包括整篇 skill 文本。否掉它的理由（用户）：不要预写的文字。文字不预写之后，`implement.md` 只剩步骤，“implement.md 太重”的主要来源就没有了。
6. **谁写，按写的是什么分（2026-12-27，用户定）。** 代码由 coder 写；措辞要用户判断的文字由主会话写；两类都有就各写各的。谁写记在 Process 行的 `coder` 一项上，PRD 暂停时用户可以否决。reviewer 照常审整个 diff。被否掉的做法：只在本任务不派 coder，靠用户在对话里说一声，这是 2026-12-24 的做法。否掉它的理由：coder 的上下文干净，只拿着任务文档写，这对代码是优点，对来自讨论的措辞是缺点；Bonsai 自己的任务几乎都是文字任务，每次都说一遍不是偶尔一次。本任务自己取 `coder: skip`（用户，2026-12-27）：Go 只有三处小改，由主会话一起改。
7. **Process 行按 agent 写（2026-12-27，用户提议）。** 三项：`coder: dispatch` 或 `coder: skip (<理由>)`；`doc-reviewer: dispatch`、`ask` 或 `skip (<理由>)`；`code-reviewer: dispatch` 或 `self-check (<理由>)`。没有文档字段。一个任务写哪几份文档，是 `prd.md`“决定与理由”里的一条，带理由。被否掉的做法：文档字段加“谁写”字段，一共四个字段。否掉它的理由（用户）：格式先统一，一项对应一个 agent；目录里有哪些文档一看就知道。
8. **CLI 不读 Process 行（2026-12-27，用户定）。** 被否掉的做法：门槛解析文档字段、核对声明和目录一致、查只写 `prd.md` 时理由非空。否掉它的理由（用户）：任务会太复杂。
9. **门槛去掉 `implement.md` 这一项（2026-12-27，用户定）。** 门槛只剩 `prd.md` 在、至少一条 ref。被否掉的做法：门槛不动，只写 `prd.md` 的任务也放一个空的 `implement.md`。否掉它的理由：那等于没有这一档。
10. **文档改名不在本任务（2026-12-27，用户定）。** 用户觉得两个名字笼统，没有点出文档的意义；改名复杂，后面单独开任务。

编码后的暂停里，用户看了第一版文字又定了四条：

11. **`prd.md` 的五个部分列成列表（2026-12-27，用户）。** 第 2 步里 `prd.md` 的结构和第 4 步一样，每项是加粗的名字加一句说明。理由（用户的）：列成列表，格式上的遵循会更好。第 5 步的四个条件同样列成列表，这是我的类推。
12. **`docs/` 面向长期写（2026-12-27，用户）。** 理由（用户的）：nearly immutable 的文档不要写得太具体，要能长期指导，把背后的设计思考讲清楚。落到本任务：不提过去的具体做法，正面说原因；强调三份文档的职责互不相干，按任务复杂度决定写哪几份；写进一条设计理念，模型越来越强，文档只记它自己不知道的东西，不限制做法；coder 即使用轻量模型也会越来越强，`implement.md` 把每一步长什么样留给它。被否掉的做法：保留“以前三份都写、试过合并方案”的历史，和“`implement.md` 以前吸收了设计和逐字文字，所以重”这句。否掉的理由（用户的）：冗余，而且不是正面叙述。
13. **谁写，写得更宽（2026-12-27，用户）。** 文档类通常由主会话做，因为 coder subagent 只是把任务文档里的文字再写一遍；简单的代码也不派发，派发的好处体现不出来。被否掉的做法：只把“措辞要用户判断的文字”归主会话，`coder: skip` 只在任务没有代码时用。否掉的理由（用户的）：太窄。
15. **把“模型越强，限制越小”写成总原则（2026-12-27，用户）。** 用户看了改过的 `docs/design-decisions.md`，说整体可以，但没有明确点出设计 Bonsai 时的原则：模型越来越强，加在它身上的限制必须小。做法：设计决定页加第一节“Why the constraints stay few”，写三句话：Bonsai 建立在“模型会一直变强”的预期上，模型越强，越少告诉它怎么干活；规则分两类，一类让结果对人有交代（目标、范围、人做的决定和被否的做法、开工前的批准、写成命令的验收标准），模型再强也需要，因为这些它自己推不出来；另一类是替模型补它还做不好的事（告诉它步骤、替它预写文字、不管什么任务都要一份文档），这才是限制，要刻意少，模型不需要了就去掉；任务文档那一节原来那条“设计理念”并进这条总原则，不再单写。`docs/index.md` 的目录里加半句，说这一页先讲这条原则。被否掉的做法：只在任务文档那一节说“文档把做法留给模型”。否掉的理由（用户的）：那只是总原则在一个地方的表现，没有把总原则说出来。
16. **README 的 Philosophy 加第五条（2026-12-27，用户）。** 内容就是第 15 条的总原则：Bonsai 记模型自己不知道的东西，告诉模型怎么干活的规则只留它还需要的，模型变强就去掉。理由（用户的）：这条点出了设计 Bonsai 的核心原则，也是我们的判断和坚持，可能是用户用这个项目的理由，所以属于 README 该说的话。
14. **流程图不标 `optional`（2026-12-27，用户）。** 三个 subagent 都可选，就不必在图上逐个标，图保持干净，由文字说明它们都按 Process 行派发。另一个做法是把线都改成虚线箭头，用户也提了；我选了前一种，因为虚线在等宽字体里宽窄不一。

## 默认采用、可在此否决

1. **本任务的 Process 行**是 `coder: skip (Go 只有三处小改) · doc-reviewer: dispatch · code-reviewer: dispatch`。用户定了 `skip`（2026-12-27）：Go 的改动（门槛、测试、守卫的字面量）和发出去的文字都由我直接写，reviewer 照常审。
2. **两节的名字。** 英文的技能文字里叫 `Current state and facts` 和 `Decisions and reasons`；本仓库用中文写的 PRD 里叫“现状与事实”和“决定与理由”。
3. **整体重写的时机。** 在请求批准开工之前做，重写后的 `prd.md` 随任务文档一起给你看，批准开工就是批准它。
4. **编码后暂停的记录。** 决定写在 Process 行上：等级变了就改行。有 `implement.md` 的任务照旧再记进 Dispatcher notes；bonsai-review 第 1 步改为读行。
5. **等级的用词。** `dispatch`、`skip`、`ask`、`self-check`。较轻的等级照旧在括号里写理由。
6. **“同一个检查只写一次”的规则**留在重写后的第 4 步里，写成各自独立的条目，不塞在一句话里。这是 `12-21-write-once-rules` 提的内容。本任务落地之后把那个任务归档，不删目录（用户，2026-12-27）：先在它的 `prd.md` 标题下写一行，说明它被本任务取代、内容已并进 bonsai-plan 第 4 步；再用新装的二进制把它推进到归档。
7. **README 改四处**，让说的话保持为真：Task artifacts 一节；Subagents 那一行的引子，写明三个 subagent 都只在 Process 行说派发时才派发；流程图里原有的两个 `optional` 标签去掉（用户，编码后的暂停：三个都可选，就不必逐个标，图保持干净，由文字说明）；Philosophy 加第五条，写总原则（见“决定与理由”第 16 条）。前三处不写理由，第四处就是原则。coder 那一行括号里的说法是用户自己删的，照用户的改法。
8. **`docs/design-decisions.md` 面向长期写**（用户，编码后的暂停）：不写过去的做法，正面叙述原因。改五处：三份文档那一节重写，写的是“文档只记模型自己不知道的东西，把做法留给模型”“三份文档回答互不相干的问题，按任务复杂度取舍”“`prd.md` 每个任务都写”；加一条只写 `prd.md` 的理由；“谁写”那一条写宽，挪进“为什么由 subagent 写代码”一节；小标题去掉“and no inline mode”。改动的每一行在提交前给你逐行看。
9. **文档评审定义的检查清单**跟上新行：原来查“Process 行和目录里的文档对不对得上”，改成查每一项的等级和这个任务的内容对不对得上，例如没有代码的任务写了 `coder: dispatch`。
10. **ref 的要求不变**：门槛仍然要至少一条，仍然从三份文档里抽取。
11. **`coder: dispatch` 的含义**是“这个任务有代码，交给 coder”。文字归主会话是规则定的，不用在行上另写一项。
12. **效果怎么看**：落地后第一个只写 `prd.md` 的任务，核对它的文档是否齐全、coder 是否按权限边界工作，结果记在那个任务的记录里；它有 `implement.md`，记录就在 Dispatcher notes。修 Windows CI 的小任务会是自然的候选。
13. **coder 没有 `implement.md` 时怎么工作。** 验收标准就是它的工作清单，顺序由它自己定，停在第一条做不到的验收标准上并报告，返回按验收标准逐条写。
14. **只写 `prd.md` 的任务，自查的记录在哪。** Process 行是唯一的记录；自查具体做了什么留在对话里，不另找地方写。

## Acceptance criteria

`W` 指 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division`，`S` 指 `/Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-27-task-doc-division/scripts`。每一条都能在新的 shell 里单独运行。

1. **项目验证通过。** `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division && go generate ./internal/assets && sh scripts/verify.sh` —— 末行是 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok`，退出码 0。
2. **门槛代码不再提 `implement.md`。** `grep -c "implement.md" /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/internal/task/advance.go` —— 输出 0。
3. **只有 `prd.md` 的任务能过门槛（黑盒）。** `sh /Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-27-task-doc-division/scripts/prd-only-advance.sh /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division` —— 恰好打印四行：`only prd.md: -> coding`；`no prd.md: gate failed: missing prd.md`；`no refs: gate failed: no refs in the task docs`；`prd-only-advance: ok`。同一个脚本指向 `main` 时，第一行是 `only prd.md: gate failed: missing implement.md`，末行是 `prd-only-advance: FAIL`，退出码 1。
4. **三个包的测试通过。** `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division && go test -count=1 ./internal/task ./cmd/bonsai ./internal/assets` —— 三行 `ok`。
5. **守卫钉住新的行。** `grep -c 'Process: coder: <' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/internal/assets/process_test.go` —— 输出至少 1；`grep -rc 'Process: <docs>' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/internal /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.agents /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude | grep -v ':0$'` —— 没有输出。
6. **bonsai-plan 写明 `prd.md` 的两节和整体重写。** 对 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.agents/skills/bonsai-plan/SKILL.md`：`grep -c "Current state and facts"` 输出至少 1；`grep -c "Decisions and reasons"` 输出至少 1；`grep -c "nothing decided is missing"` 输出 1。
7. **两份可选文档各自的出场条件。** 同一个文件：`grep -c "order is a constraint"` 输出至少 1；`grep -c "worth its own record"` 输出至少 1。
8. **`implement.md` 只写步骤。** 同一个文件：`grep -c "no code, no contracts, no verbatim text"` 输出 1；`grep -c "verbatim text lives here"` 输出 0；`grep -c "Write each check, and each verbatim text, once"` 输出 0。
9. **只写 `prd.md` 的条件。** 同一个文件：`grep -c "reverting the commit"` 输出至少 1；`grep -c 'only `prd.md`'` 输出至少 1。
10. **新的行写明，旧的键清干净。** `grep -c 'Process: coder: <' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.agents/skills/bonsai-plan/SKILL.md` —— 输出至少 1；`git -C /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division grep -n -E -e 'doc review`?:' -e 'code review`?:' -e 'Process: <docs>' -- .agents .claude README.md docs internal/assets/tree` —— 没有输出。查的范围是发出去的文字和它们的嵌入副本，不含 Go 源文件和测试；反引号隔着冒号的旧键写法也算。
11. **bonsai-code 写明谁写，清单那句话有条件。** 对 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.agents/skills/bonsai-code/SKILL.md`：`grep -c "Text whose wording the user judges"` 输出 1；`grep -c "coder: skip"` 输出至少 1；`grep -c 'where there is an `implement.md`'` 输出至少 1；`grep -c "work the implement.md checklist"` 输出 0；`grep -c "works the checklist in order"` 输出 0。
12. **coder 的权限边界是两段话，没有清单时怎么工作也写了。** `grep -c "nothing the non-goals forbid" /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-coder.md` —— 输出 1；`grep -c "the acceptance criteria are your work list" /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-coder.md` —— 输出 1；`grep -c "Codes the implement.md checklist" /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-coder.md` —— 输出 0。
13. **三个 agent 定义都把 `implement.md` 当成可有可无的。** `grep -c 'implement.md` if present' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-coder.md /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-reviewer.md /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-doc-reviewer.md` —— 三行，每行的数都是 1；`grep -c 'where there is an `implement.md`' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-reviewer.md` —— 输出至少 1；`grep -c '^description:.*where there is an `implement.md`' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-reviewer.md` —— 输出 1。
14. **bonsai-review 和文档评审定义跟上，旧的用词清掉。** `grep -c 'where there is an `implement.md`' /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.agents/skills/bonsai-review/SKILL.md` —— 输出至少 1；对 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division/.claude/agents/bonsai-doc-reviewer.md`：`grep -c "docs present in the directory"` 输出 0；`grep -c "what the change is made of"` 输出至少 1；`grep -c "doc review is dispatched"` 输出 0；`grep -c '^description:.*doc-reviewer'` 输出 1。
15. **README 和设计决定页说的话保持为真。** 在 `W` 里：`grep -c "worked through by" README.md` 输出 0；`grep -c "order is a constraint" README.md` 输出至少 1；`grep -c "are always written" docs/design-decisions.md` 输出 0；`grep -c "no mode in which the main session writes" docs/design-decisions.md` 输出 0。
16. **嵌入副本和正本一致。** `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division && go generate ./internal/assets && go test -count=1 -run 'TestTreeMatchesCanonicalCopies|TestRenderedAgentsMatchRoot|TestEveryCanonicalAssetIsEmbedded' ./internal/assets` —— 一行 `ok`。原稿用 `git status --porcelain -- internal/assets/tree` 查没有输出，但提交之前嵌入副本本来就是未提交的改动，那条命令在它的位置上永远有输出；2026-12-27 编码时改成仓库已有的三个漂移守卫。
17. **本任务自己的文档按新划分写。** `T` 指 `/Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-27-task-doc-division`：`head -n 1 $T/prd.md` 以 `Process: coder: ` 开头；`grep -c '^## 现状与事实' $T/prd.md` 输出 1；`grep -c '^## 决定与理由' $T/prd.md` 输出 1；`a=$(grep -c '^[[:space:]]*```' $T/implement.md); b=$(grep -c '^[[:space:]]*```ref' $T/implement.md); echo $((a - 2 * b))` 输出 0，也就是 `implement.md` 里除了 ref 块没有别的围栏。
