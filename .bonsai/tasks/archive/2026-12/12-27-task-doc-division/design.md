# Design — 三份任务文档各管一件事

本文件只放契约、固定说法和取舍。各份文字要说的规则在“每份文字要说的规则”一节，是要求，不是逐字内容；散文在编码时写。

## Process 行

契约。三个技能和三个 agent 定义读它，CLI 不读。

```text
Process: coder: <coder> · doc-reviewer: <doc review> · code-reviewer: <code review>
```

- 位置不变：`prd.md` 的第一行，在标题之前。字段之间是 ` · `。
- 等级：

  | 字段 | 取值 |
  | --- | --- |
  | `coder` | `dispatch`；`skip (<理由>)` |
  | `doc-reviewer` | `dispatch`；`ask`；`skip (<理由>)` |
  | `code-reviewer` | `dispatch`；`self-check (<理由>)` |

- 旧的键不再出现：`doc review:`、`code review:`、`Process: <docs>`。等级里的 `skipped` 改成 `skip`。
- 谁读哪一项：bonsai-code 读 `coder` 和 `code-reviewer`；bonsai-review 读 `code-reviewer`；bonsai-plan 写整行，在 PRD 暂停时呈现给用户。
- 守卫：`internal/assets/process_test.go` 的 `processFormat` 钉住前缀 `Process: coder: <`，两个夹具里的行改成新形状。

```ref
{"ref": "internal/assets/process_test.go#processContract", "reason": "守卫钉住的前缀和夹具"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md#the-process-line", "reason": "写这一节的地方"}
```

## 两节的名字

固定说法。英文的技能文字和本仓库的中文 PRD 各用各的语言，意思相同。

| 技能文字里 | 本仓库的中文 PRD 里 | 放什么 |
| --- | --- | --- |
| `Current state and facts` | 现状与事实 | 探查到的东西，带指向 |
| `Decisions and reasons` | 决定与理由 | 每个选择带理由，被否的做法写明为什么否 |

只写 `prd.md` 的任务，把它写哪几份文档的决定和四个条件的理由写进 `Decisions and reasons`。

## 门槛

契约。

- 门槛查两件事：`prd.md` 在；任务文档里至少一条 ref，并且每条 ref 的文件部分存在。
- `internal/task/advance.go` 的 `planningGate` 不再出现 `implement.md` 这个名字，注释改成新的说法。
- 报错字符串不变：`missing prd.md`、`no refs in the task docs`、`missing ref path <路径>`。
- 测试：`TestPlanningGate` 里“缺 `implement.md` 要报错”的用例，换成“只有 `prd.md` 能过”的用例，用例名含 `prd only`；其余用例不变。`cmd/bonsai/advance_test.go` 里写着门槛要 `implement.md` 的注释跟上。
- ref 的抽取不变：三份文档里存在的那几份都抽。

```ref
{"ref": "internal/task/advance.go#planningGate", "reason": "门槛函数"}
{"ref": "internal/task/task_test.go#TestPlanningGate", "reason": "用例表"}
{"ref": "cmd/bonsai/advance_test.go", "reason": "注释和夹具"}
```

## 黑盒脚本

契约。`scripts/prd-only-advance.sh <仓库路径>`，在本任务目录里。

- 从给定的仓库构建 bonsai，不用 PATH 上的二进制，因为 PATH 上的可能是旧版。
- 在一个临时 git 仓库里开三个 planning 任务：只有 `prd.md` 且带一条 ref；没有 `prd.md`；有 `prd.md` 但没有 ref。
- 对每个任务跑 `bonsai task advance`，打印一行。过了门槛打印 `-> coding`，没过打印 `gate failed: <原因>`。
- 四行输出：`only prd.md: …`、`no prd.md: …`、`no refs: …`、`prd-only-advance: ok` 或 `FAIL`。三行都符合预期才退出 0。
- 2026-12-27 在 `main` 上实测：第一行 `only prd.md: gate failed: missing implement.md`，第三行 `no refs: gate failed: missing implement.md`，末行 `prd-only-advance: FAIL`，退出码 1。

## 固定说法

契约。验收标准按它们检查。括号里的“恰好 1 次”是验收标准钉死的次数，其余只要求出现。

**bonsai-plan**（`.agents/skills/bonsai-plan/SKILL.md`）

- `Process: coder: <`
- `Current state and facts`
- `Decisions and reasons`
- `nothing decided is missing`（恰好 1 次）
- `order is a constraint`
- `worth its own record`
- `no code, no contracts, no verbatim text`（恰好 1 次）
- `reverting the commit`
- ``only `prd.md` ``
- 不能再有：`doc review:`、`code review:`、`Process: <docs>`、`verbatim text lives here`、`Write each check, and each verbatim text, once`

**bonsai-code**（`.agents/skills/bonsai-code/SKILL.md`）

- `Text whose wording the user judges`（恰好 1 次）
- `coder: skip`
- ``where there is an `implement.md` ``
- 不能再有：`work the implement.md checklist`、`works the checklist in order`

**bonsai-review**（`.agents/skills/bonsai-review/SKILL.md`）

- ``where there is an `implement.md` ``

**coder**（`.claude/agents/bonsai-coder.md`）

- ``implement.md` if present``
- `nothing the non-goals forbid`（恰好 1 次）
- `the acceptance criteria are your work list`（恰好 1 次）
- 不能再有：`Codes the implement.md checklist`

**reviewer**（`.claude/agents/bonsai-reviewer.md`）

- ``implement.md` if present``
- ``where there is an `implement.md` ``，description 那一行里也要有一次

**doc-reviewer**（`.claude/agents/bonsai-doc-reviewer.md`）

- ``implement.md` if present``
- `what the change is made of`
- `doc-reviewer`，description 那一行里要有
- 不能再有：`docs present in the directory`、`doc review is dispatched`

**README**（`README.md`）

- `order is a constraint`
- 不能再有：`worked through by`

**设计决定页**（`docs/design-decisions.md`）

- 不能再有：`are always written`、`no mode in which the main session writes`

**全部正本和嵌入副本**（`.agents`、`.claude`、`README.md`、`docs`、`internal/assets/tree`）

- 不能再有旧键，反引号隔着冒号的写法也算：`doc review:`、``doc review`:``、`code review:`、``code review`:``、`Process: <docs>`

```ref
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "技能和定义的写法"}
{"ref": "internal/assets/sync/main.go", "reason": "正本改后重建嵌入副本"}
```

## 每份文字要说的规则

要求。写的时候按 `writing-for-agents` 写：直白的散文，一步说一个原则，不写操作手册，不指向 `AGENTS.md`，不复述脚本和代码的内容。

**bonsai-plan**

1. 第 2 步，`prd.md`：五个部分列成列表，每项是加粗的名字加一句说明。Goal；Non-goals；`Current state and facts`，探查到的东西，带指向；`Decisions and reasons`，每个选择带理由，被否的做法写明为什么否；Acceptance criteria，项目的验证在前，每条是一个命令加它必须打印的结果。写完照旧在 PRD 暂停呈现。
2. 整体重写：请求批准开工之前，把 `prd.md` 对着整场讨论读一遍并重写，做到 `nothing decided is missing`。讨论里确认过的假设进 `Current state and facts`，之后的每个选择和它的理由进 `Decisions and reasons`。这一条放在它发生的那一步里，自成一条。
3. 第 3 步，`design.md`：任务有一个 `worth its own record` 的决定或契约，或者有必须一字不差的字符串、落盘格式时才写。里面是决定、被否的做法和理由、契约、字符串和格式。skill 这类文字不预先写，它们在编码时写。
4. 第 4 步，`implement.md`：`order is a constraint`，或有一步难撤销时才写。它只有步骤、每步的完成判据、Verification、Rollback、Dispatcher notes，`no code, no contracts, no verbatim text`。“同一个检查只写一次”的规则留在这里，写成各自独立的条目。ref 块照旧可以放在三份文档的正文旁，这一份也算。
5. 只写 `prd.md`：四个条件列成列表（顺序不是约束；撤销就是 `reverting the commit`；没有值得单独留档的决定、契约、字符串或格式；项目的验证命令已经覆盖这个任务的检查），以及“写哪几份文档的决定和理由进 `Decisions and reasons`”。
6. The process line 一节：新的形状、三个字段和等级（见上面“Process 行”）。等级在规划时判断，在 PRD 暂停呈现，用户可以否决。`coder` 一项按派发划不划算判断：coder 的干净上下文在“从计划到代码要靠读和判断”时有用，小到可以直接写的改动不需要。两个评审等级照旧按出错的代价判断，“大小不是依据”那一句只说它们。
7. 第 6 步：键名改成 `doc-reviewer`，等级改成 `dispatch`、`ask`、`skip`。

**bonsai-code**

8. 谁写：代码归 coder，小到派发没有好处的代码除外。`Text whose wording the user judges`（任何文档类的东西：skill、agent 定义、`docs/` 的页面、README）由主会话写，因为措辞来自它和用户的讨论，subagent 没有这场讨论。
9. 读行上的 `coder`：`dispatch` 就派；`coder: skip` 就不派，主会话直接写，理由是代码小到派发没有好处。第 2 步里“按顺序做清单”那句改成有清单才适用（`where there is an `implement.md``）；没有清单时，coder 按验收标准工作。
10. 编码后暂停：读 `code-reviewer`，照旧对比改动和计划、给建议、由用户定。等级变了就改行；有 `implement.md` 的任务照旧再记进 Dispatcher notes。没有 `implement.md` 的任务，行是唯一的记录；自查具体做了什么留在对话里，不另找地方写。

**bonsai-review**

11. 第 1 步：自查的记录读行上的 `code-reviewer`，不再只看 Dispatcher notes。
12. 第 3 步：reviewer 跑 Verification 命令，`where there is an `implement.md``。

**coder 定义**

13. 第 0 步：任务文档里的 `implement.md` 改成 `if present`。
14. 权限边界写成两段。有 `implement.md`：只写清单要的。没有它：验收标准要求的都可以写，`nothing the non-goals forbid`。
15. 没有 `implement.md` 时怎么工作，也写进定义。验收标准就是工作清单（`the acceptance criteria are your work list`）。顺序由 coder 自己定，因为这类任务顺序不是约束。停在第一条做不到的验收标准上，报告是哪一条、卡在哪、需要什么。返回按验收标准逐条写。原来默认清单一定在的几句，都改成有清单才适用：按顺序做清单、停在第一条做不完的、逐项返回，以及 Verification 那条里的 Verification 命令。
16. description 跟上：不再说 "Codes the implement.md checklist"，两种情况都说到。

**reviewer 定义**

17. 第 0 步同上。清单判据和 Verification 规则都加 `where there is an `implement.md``。
18. description 跟上：Verification 命令也是有 `implement.md` 才跑。

**doc-reviewer 定义**

19. 第 0 步同上。
20. 检查清单里“Process 行和目录里的文档对不对得上”那一条，改成“行的每一项和 `what the change is made of` 对不对得上”，例如没有代码的任务写了 `coder: dispatch`。
21. description 跟上：不说 "doc review is dispatched"，改成说 `doc-reviewer`。

**README**

22. README 改四处：前三处不写理由，Task artifacts 一节（`prd.md` 每个任务都写，`design.md`、`implement.md` 各在什么情况下写，只写 `prd.md` 的任务怎么说）；Subagents 那一行的引子（写明三个 subagent 都只在 Process 行说派发时才派发）；流程图里原有的两个 `optional` 标签去掉，三个 subagent 的线保持一样的画法。第四处是 Philosophy 的第五条，写总原则。

**docs/design-decisions.md**（面向长期写：不写过去的做法，正面叙述原因，把设计思考讲清楚）

23. “Why these task artifacts”一节重写，五条：文档只记模型自己不知道的东西，也就是目标、探查到的现状、人做的决定和理由，把做法留给模型，因为模型越来越强，写死做法会拖累它；`prd.md` 每个任务都写，diff 按它的每一条验收标准评审，它记环境，把做法留开；三份文档回答互不相干的问题，按任务复杂度决定写哪几份，`implement.md` 把每一步长什么样留给 coder；只写 `prd.md` 的条件和理由（用户已认可原句）；项目验证那一条不动。
24. “谁写”那一条从“Why one entry point”一节挪进“Why a subagent writes the code”一节，写宽：coder 在干净上下文有用时才值得派；文档类由主会话写，因为措辞来自它和用户的讨论；小到可以直接写的改动也留在主会话；Process 行记录每个任务的选择。
25. 小标题去掉“and no inline mode”。
26. 页首加一节“Why the constraints stay few”（用户，编码后的暂停）：Bonsai 建立在“模型会一直变强”的预期上，模型越强，越少告诉它怎么干活；规则分两类，一类让结果对人有交代，模型再强也需要，另一类是替模型补它还做不好的事，这才是限制，要刻意少，模型不需要了就去掉。任务文档那一节里 `prd.md` 那一条写明它属于第一类；原来单写的一条设计理念并进这一节。`docs/index.md` 的目录里说这一页先讲这条原则。

## 取舍

- **守卫钉前缀，不钉整行。** 整行的等级随任务变，钉不住；前缀 `Process: coder: <` 足以发现行退回旧的形状。
- **`skip` 和 `self-check` 带理由，`ask` 不带。** 较轻的等级照旧在括号里写理由；`ask` 本身就是去问用户。
- **测试里保留“缺 `prd.md`”的用例，它的文件只有 `implement.md`。** 这证明 `implement.md` 在了也不能代替 `prd.md`。
- **黑盒脚本从给定仓库构建二进制。** PATH 上的二进制可能落后于仓库，用它测不出改动。
- **不给 `bonsai task` 加归档或取消命令。** 旧任务用推进四次的办法归档，范围外的 CLI 改动不做。
- **门槛不为 `implement.md` 留分支。** ref 的抽取本来就跳过不存在的文件，门槛只要不再要求它存在。
