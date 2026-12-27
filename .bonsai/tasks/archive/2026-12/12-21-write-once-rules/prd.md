Process: prd.md + implement.md · doc review: ask (one step's wording; unsure a second reader adds anything) · code review: self-check (the diff is the text the user reads verbatim before coding, plus the regenerated copy)

# PRD — bonsai-plan 第 3 步拆成独立的规则，让“同一个检查只写一次”生效

> **已被取代，归档于 2026-12-27。** 这个任务要做的事没有单独做，由 `12-27-task-doc-division` 一并完成：那次任务重写了 bonsai-plan 里写任务文档的步骤，写 `implement.md` 从第 3 步变成了第 4 步。
> “同一个检查只写一次”现在是第 4 步里的两条：Checklist 的每一项以它满足的验收标准或 Verification 行为判据，两者都没覆盖时才另写检查；Verification 不重复项目已有的检查。
> 逐字文本也不再预先写进任务文档：技能、代理定义这类文本由主会话在编码时写，只有用户或别的系统要读的字符串和落盘格式才写进 `design.md`。
> 下面的内容保持原样，只作记录。验收标准第 5 条的前提已经不成立：`Write each check` 这句原文已经不在，步数也变了。

## Goal

上一个任务 `12-21-process-by-task-size` 定下一条写作规则：同一个检查、同一段逐字文本只写一次。
规则写进了 bonsai-plan 的第 3 步，是一句话里的五个分句。它落地后的第一个真实任务
（`12-21-fenced-refs`）没有照做：那个会话加载的技能文本里有这条规则，写出来的文档仍然把同一个
检查写了两到三遍。

本任务只改一件事：把第 3 步从一句话拆成四条各自独立的规则，第 1 步补半句说明验收标准是检查
唯一的落点。改完之后看下一个任务的文档是否照做。

```ref
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "改动对象：第 3 步与第 1 步的一处"}
{"ref": ".bonsai/tasks/archive/2026-12/12-21-process-by-task-size/prd.md", "reason": "上一个任务：定了这条写作规则（默认第 3 条）"}
{"ref": ".bonsai/tasks/archive/2026-12/12-21-process-by-task-size/implement.md", "reason": "照这条规则写出来的样例：每项的判据指向验收条号"}
{"ref": ".bonsai/tasks/archive/2026-12/12-21-fenced-refs/implement.md", "reason": "没有照做的实例：6 项的判据都是重抄的命令"}
{"ref": "internal/assets/process_test.go#processContract", "reason": "守卫钉住了字面量 Write each check，改动后必须仍然通过"}
{"ref": "internal/assets/sync/main.go", "reason": "根目录正本改后要重建嵌入副本"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "技能文本的写法依据"}
```

### 上一个任务验收 10 的核对结果（2026-12-21）

对象：Claude Code 会话 `a24da440-9711-4fe8-a949-54c0e8135202`，任务 `12-21-fenced-refs`，
20:11–20:53。依据是会话记录和归档后的两份文档。

按预期发生的：

- `prd.md` 第一行是 `Process:`，格式正确；PRD 确认时连同第一行一起呈现，并写明“级别可以过目
  一下”，用户回复了“可以”。
- 文档审核是 `skipped`，没有派发。
- 先建 worktree，再请求批准；推进时带了 `--worktree`。
- 进入审查前读了第一行、对比了实际改动（“diff 共 8 个文件，都在计划范围内”）、给出建议，
  再由用户决定。
- bonsai-review 先查有没有自查记录；没有，所以派了 reviewer。

没有按设计生效的：

- **写作规则没有被执行。** 6 个检查被重复写（`go test -run TestExtractRefs`、`go build`、
  `go test ./...`、生成物无 diff、`bonsai task refs`），各出现在验收标准、条目判据、
  Verification 的两到三处；`implement.md` 的 6 项里没有一项的判据写“验收 N”；Rollback 在
  `prd.md` 和 `implement.md` 里各写了一遍。
- **两处判断偏轻。** 文档审核取 `skipped` 的理由是“规则单一、文档短”，是按大小判断；同一个任务
  给代码审核的理由却是“ref 语法是长期契约”。没有写 `design.md`，而任务改的是对外契约，
  契约被放进了 `prd.md` 的一节。两处都记在第一行上并经用户过目。

较小的偏差：dispatcher 让 coder 去改任务目录里的文档，而定义规定任务目录对 coder 只读；分支名
用了任务目录名而不是 slug。

核对时另外发现的（与任务大小无关）：那次落地把功能改了回去。归档提交 `bada0ee` 是用
`git reset --soft` 加 `git commit -C ORIG_HEAD` 重建的，暂存区还是合并前的内容，结果把
`56751dc` 的 8 个文件全部撤销；`git diff 7985a8c HEAD -- . ':(exclude).bonsai'` 为空。
PATH 上的二进制是 coder 从 worktree 装的新版，所以此刻二进制与仓库不一致。修复已报告给用户，
不在本任务里。

### 默认采用、可在此否决

1. **形态：加粗的标题行，下面四条缩进的规则。** 第 3 步换成：

   ```markdown
   3. **Write `implement.md`.** Write each check, and each verbatim text, once:

      - **Items** say what to change — the verbatim text lives here when there is no `design.md` — and each names as its completion criterion the acceptance criterion or Verification line it fulfils, adding a check of its own only where neither covers it.
      - **Verification** holds the commands that keep the project as a whole true — build, tests, format, generated files — and ends with a line that sends the reader to each acceptance criterion of `prd.md`.
      - **Rollback** says how to undo each step.
      - **Dispatcher notes** hold what the dispatcher decides and does along the way.
   ```

   第 1 步里的 `one per thing this task's change must hold` 之后加半句：
   `; they are the one place this task's checks are written`。

   为什么：上一个任务里，自成一步或有固定格式的行为（第一行、代码审核的对比）都生效了，
   塞在一句话里的规则没有。拆成四条之后，每条规则有自己的名字，读的时候不会被略过。

2. **只做拆分，不加行内例子，也不指向样例文件。** 这样下一个任务照不照做，可以归因到拆分
   本身。例子和样例指引留作下一个尝试。

3. **守卫不改。** `Write each check` 仍是第 3 步的原文，`TestProcessContract` 不用动。

4. **怎么看效果：** 本任务落地之后第一个写出文档的任务，按三条核对——每一项的判据写了它满足
   的验收条号或 Verification 的哪一行，除非两者都没覆盖；没有一条命令同时出现在验收标准和
   Verification 里；Rollback 只写一遍。结果记在那个任务的文档里。

## Non-goals

- 不加行内例子，不建样例文件，不让 reviewer 把重复的检查当作发现。
- 不处理两处偏轻的判断（`design.md` 写不写、文档审核取哪一档）。
- 不改归档查询的说明（`grep -r '^Process:'` 会命中 PRD 正文里的示例行，要加 `-m1`）。
- 不修复 `12-21-fenced-refs` 的落地：单独处理。

## Acceptance criteria

命令都在代码所在的 worktree 里运行。

1. `grep -c '^   - \*\*' .agents/skills/bonsai-plan/SKILL.md` 输出 4。
2. `grep -c '^   - \*\*Items\*\* ' .agents/skills/bonsai-plan/SKILL.md`、
   `grep -c '^   - \*\*Verification\*\* ' .agents/skills/bonsai-plan/SKILL.md`、
   `grep -c '^   - \*\*Rollback\*\* ' .agents/skills/bonsai-plan/SKILL.md`、
   `grep -c '^   - \*\*Dispatcher notes\*\* ' .agents/skills/bonsai-plan/SKILL.md` 各输出 1。
3. 一句话的旧形式没有了：
   `grep -c "once: an ordered checklist" .agents/skills/bonsai-plan/SKILL.md` 输出 0
   （`grep -c` 没有命中时输出 0 并以状态 1 退出，这个状态在这里是预期的）。
4. `grep -c "the one place this task's checks are written" .agents/skills/bonsai-plan/SKILL.md`
   输出 1。
5. 守卫依赖的两处没变：`grep -c "Write each check" .agents/skills/bonsai-plan/SKILL.md` 输出 1；
   `grep -c "^[0-9]\." .agents/skills/bonsai-plan/SKILL.md` 输出 7。
6. 效果（落地之后，读文档核对，结果记在后续任务的文档里）：之后第一个写出文档的任务，
   `implement.md` 每一项的判据指向验收条号或 Verification 的某一行，除非两者都没覆盖；
   没有命令同时出现在验收标准和 Verification 里；Rollback 只写一遍。
