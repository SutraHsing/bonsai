Process: prd.md + implement.md · doc review: skipped (the docs' every line is reviewed by the user at the approval pause) · code review: self-check (three verbatim texts, each pinned to its approved text)

# PRD — 把流程背后的设计理由和放掉的方案记在一篇人工逐行审过的文档里，由 index.md 索引

## Goal

仓库里写着流程是什么（README）、规则是什么（skills）、每处实现旁的局部取舍（代码注释），
但没有一处写着“为什么这样设计、试过什么又放掉了”：这些只在归档任务目录里作为历史存在。

新增两篇：

- `docs/index.md`：目录、收什么不收什么、怎么改这些文档。它是面向以后的索引，现在只有一篇
  也要有。
- `docs/design-decisions.md`：只写理由和放掉的方案，不描述流程的结构。

AGENTS.md 的 Conventions 里“not separate spec trees”那一条改准，指向 `index.md`。三段逐字文本在
`implement.md`，批准开始之前逐行给用户审。

编码由主会话直接做，不派 coder（用户 2026-12-25 的决定）；实际做了什么记在 Dispatcher notes。

这套文档守的规矩，随这次一起定下，写在 `index.md` 里：

- 只收代码在单独一处展示不了的东西：设计理由、被放弃的方案。
- 一个事实只写一处；不写带日期或“目前”“尚未”的话；不写行号。
- 写的规程放在 `index.md`：改文档的 agent 从 AGENTS.md 的指针走到 index，再走到某一篇，规程
  正好在它被读到的那条路上。AGENTS.md 只留指针和读的规则（代码优先）。每篇文档开头一句指回
  index。
- 每一行新增或修改都先给用户逐行看过，再提交。
- 不进套件：skill、agent 定义、harness block 都不动。

reviewer 为什么直接修，这次不写：用户倾向改成只报告、由主会话 triage，那个设计还没定。

```ref
{"ref": "AGENTS.md", "reason": "Conventions 里要替换的是“Documentation lives inline”那一条；它下面的 harness block 由测试守着"}
{"ref": "internal/assets/sync_test.go#TestHarnessBlockMatchesAGENTSmd", "reason": "验收 4 用它确认 harness block 没被改动"}
{"ref": ".bonsai/tasks/archive/2026-12/12-21-process-by-task-size/design.md", "reason": "被否做法的原始记录：文档里“任务文档”和“agent 定义”两条理由的出处"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "派发只带任务目录路径：文档里 coder 那几条理由的事实依据"}
{"ref": ".claude/agents/bonsai-coder.md", "reason": "编码这一步受定义约束：文档里相应一条的出处"}
```

## Non-goals

- 不写描述结构和机制的文章（任务生命周期、资产安装、会话 hook）：它们已经在 README、
  AGENTS.md、skills、代码注释里各写在一处。
- 不改 README。“external spec trees”“parallel doc tree”的字面不包含一篇不复述代码的内部文档。
- 不改任何分发出去的资产：skill、agent 定义、harness block。
- 不改 reviewer。改成只报告、由主会话 triage，另开任务。
- 不做“主会话写代码”的流程变体（用户 2026-12-24 否决）。这个任务由主会话直接写，是用户
  当场的话，不是变体。
- 不加检查文档的 Go 测试（比如目录是否列全）：这次的检查只在验收标准里。
- 不补任务生命周期那篇草稿剩下的两行代码注释。

## Acceptance criteria

命令都在本任务的 worktree 里运行；比较改动的基线取分支与 `main` 的分叉点
（`git merge-base main HEAD`）。三段逐字文本在 `implement.md`，这里用 blob id 钉住；文本改了，
id 跟着改。

1. `docs/index.md` 就是审过的那段文本：
   `test "$(git hash-object docs/index.md)" = d5426d26500d719d1c14cef6c2867e795db7a07b && echo "index is the approved text"`
   输出 `index is the approved text`。
2. `docs/design-decisions.md` 就是审过的那段文本：
   `test "$(git hash-object docs/design-decisions.md)" = bb7ae5f8423e0db5ba8f2fa8b9d68ef0c3dca532 && echo "doc is the approved text"`
   输出 `doc is the approved text`。
3. AGENTS.md 里那一条就是审过的那句，且只出现一次：
   `test "$(sed -n '/^- Documentation lives inline/p' AGENTS.md | git hash-object --stdin)" = f2ac55ad54944f85c86e59879d2225a7a41f9fe4 && echo "bullet is the approved text"`
   输出 `bullet is the approved text`。
4. AGENTS.md 别处没动：
   `git diff --numstat "$(git merge-base main HEAD)" -- AGENTS.md` 输出 `1	1	AGENTS.md`；
   `go test -count=1 -run TestHarnessBlockMatchesAGENTSmd ./internal/assets` 通过。
5. 套件没动：
   `git diff --name-only "$(git merge-base main HEAD)" -- .agents .claude .opencode .zcode internal/assets README.md`
   无输出。
6. 目录列全了 `docs/` 下的每一篇：
   `for f in docs/*.md; do [ "$f" = docs/index.md ] || grep -q "(${f#docs/})" docs/index.md || echo "not in catalog: $f"; done`
   无输出。
7. 两篇文档守自己的规矩，不写日期、行号、“目前”：
   `! grep -nE '20[0-9]{2}-[0-9]{2}|#L[0-9]+|\.(go|md|ts|py):[0-9]+|currently|not yet' docs/index.md docs/design-decisions.md`
   无输出。
8. 改动范围（提交之后）：
   `git diff --name-only "$(git merge-base main HEAD)"` 只有 `AGENTS.md`、`docs/index.md` 和
   `docs/design-decisions.md`。
