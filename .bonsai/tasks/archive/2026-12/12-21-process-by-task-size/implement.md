# Implement — 流程随任务大小伸缩

按顺序逐项完成；每项的完成判据成立才算完成。逐字文本在 `design.md` 第 4 节。`<base>` 取本任务
`task.json` 的 `base`。任务的代码在 worktree 里；bonsai 命令只在主检出里运行，由 dispatcher 执行。

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 1 项的改写对象"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "第 2 项的改写对象"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 3 项的改写对象"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "第 4 项新文件的结构样板"}
{"ref": "internal/assets/sync/main.go", "reason": "第 5 项：go generate 从根目录正本重建嵌入副本"}
{"ref": "internal/assets/base_test.go#baseContract", "reason": "第 6 项照它写：lacks、agentPath、skillPath、settleBeforeAdvance"}
{"ref": "internal/assets/init_test.go", "reason": "第 7 项：两处文件数断言、两处清单"}
{"ref": "cmd/bonsai/main_test.go", "reason": "第 7 项：一处文件数断言、一处清单"}
{"ref": "internal/assets/update_test.go#TestUpdateAgentRename", "reason": "第 7 项：旧基线的构造与期望写入的文件"}

1. **bonsai-plan**：按 `design.md` 4.1 改 `.agents/skills/bonsai-plan/SKILL.md`。
   判据：验收 6 里关于 bonsai-plan 的四个 grep。

2. **bonsai-code**：按 `design.md` 4.2 换掉第 3 步。
   判据：验收 6 里关于 bonsai-code 的 grep；
   `git diff --numstat <base> -- .agents/skills/bonsai-code/SKILL.md` 为 `1 1`。

3. **bonsai-review**：按 `design.md` 4.3 换掉 description，插入新的第 1 步，后移原三步的编号。
   判据：验收 6 里关于 bonsai-review 的两个 grep；
   `git diff --numstat <base> -- .agents/skills/bonsai-review/SKILL.md` 为 `6 4`（含新第 1 步之后的空行）。

4. **bonsai-doc-reviewer**：新建 `.claude/agents/bonsai-doc-reviewer.md`，内容为 `design.md` 4.4。
   判据：`grep -c '^name: bonsai-doc-reviewer$' .claude/agents/bonsai-doc-reviewer.md` 输出 1；
   `grep -c 'Change nothing' .claude/agents/bonsai-doc-reviewer.md` 输出 1。

5. **重新生成嵌入副本**：`go generate ./internal/assets`。守卫和清单测试读的是嵌入副本，所以这一项
   排在它们之前；此后根目录的技能或 agent 定义再有改动，都重新运行一次。
   判据：验收 3；Verification 里输出 `idempotent` 的那一行。

6. **守卫测试**：新增 `internal/assets/process_test.go`，按 `design.md` 3.3。
   判据：验收 5。

7. **清单测试**：按 `design.md` 3.4 改 `internal/assets/init_test.go`、`cmd/bonsai/main_test.go`、
   `internal/assets/update_test.go`。
   判据：验收 4。

8. **全套验证**：运行 Verification。
   判据：Verification 全部符合预期；验收 1、2、7、8。

## Dispatcher notes（subagent 不执行）

- subagent 不运行 bonsai 命令，本任务自身的流转由 dispatcher 执行。
- 本任务按 `prd.md` 第一行走：文档审核是直接审，由通用子代理执行，因为 `bonsai-doc-reviewer`
  的定义正是本任务要做的东西；代码审核派 `bonsai-reviewer`。
- 文档审核（2026-12-21，直接审，通用子代理，只读）：4 条发现，全部成立，已改进文档——
  (1) 守卫测试读嵌入副本，`go generate` 原排它之后，coder 会停在第 5 项；已把 `go generate`
  挪到守卫测试之前。(2) `prd.md` 写 bonsai-code 要读 Dispatcher notes，而它只往里写；已改
  `prd.md`。(3) `bonsai-doc-reviewer` 的 description 漏了“问用户”后回答“要”的情况；已改。
  (4) `bonsai-review` 的 description 没有自查那条路；已给出新文本。它核对后认为可靠的有：守卫
  规则与既有函数的消息格式、文件数的算术、验收命令在对错两种实现上的表现。
- 计划期间 `main` 前进了：`12-21-claude-code-hooks` 落地（`f99da69`，归档 `afb87dc`）。对着新 `main`
  复核过：本任务依赖的技能、agent 定义、守卫测试、清单测试、嵌入副本都没有被它改动，`main` 上的
  测试通过。worktree 从 `afb87dc` 切出，分支 `process-by-task-size`。
- 编码期间的更正（dispatcher，2026-12-21）：第 3 项的 numstat 原写 `5 4`，漏了新第 1 步与第 2 步
  之间的空行；coder 在第 3 项停下报告，dispatcher 核实后（文件 14 行变 16 行）把判据改为 `6 4`，
  目标文本不变。
- 编码完成（2026-12-21）：coder 完成 8 项；dispatcher 重跑了 Verification 的两行和验收标准的
  grep，全部成立。代码审核按第一行走“派”，dispatcher 对照实际改动与计划一致，用户决定“提交并且
  审核”。提交 `def4189`，在 worktree 的分支 `process-by-task-size` 上。
- 代码审核（2026-12-21，派 `bonsai-reviewer`）：改动与文档一致，验收 1–9 和 Verification 全部
  成立。两条发现，都在逐字文本里，用户都接受：(1) `bonsai-doc-reviewer` 的“运行验收标准”和
  “不运行 git 命令”冲突，而验收标准常是 `git diff` 检查——改成不运行会改动东西的 git 命令，
  并把“运行验收标准”改成“运行编码前能跑的那些；用来证明改动的标准，编码前就成立的有问题”；
  (2) `ask` 的回答没有写回第一行——问了之后把第一行改成选定的档，bonsai-plan 第 5 步相应简化。
  `prd.md` 默认 4、6 与 `design.md` 4.1、4.4 已同步，worktree 里的文本由 reviewer 按它修改。
- 复核（2026-12-21，第二次派 `bonsai-reviewer`）：对 `afb87dc` 之后的全部改动再审一遍，干净通过，
  没有新问题，没有修复。用户决定提交修复：`0f4b8dc`。
- 落地与 dogfood（2026-12-21，验收 10，用户说“继续”之后）：worktree 里 `git rebase main`（`main`
  上已有归档提交 `5a036ae`），主检出 `git merge --ff-only process-by-task-size`，`main` 上重跑
  build、vet、test、gofmt 全部通过，推送 `afb87dc..ef2c258`，删除 worktree 和分支。变基后功能提交
  是 `957ea4d`、审核修复是 `ef2c258`。先 `go install ./cmd/bonsai`，再在仓库根目录运行
  `bonsai update`：退出 0，没有 conflict，harness block 不变，写出
  `.zcode/agents/bonsai-doc-reviewer.md`，与正本逐字节相同，`.zcode/agents/` 下列出 3 个文件。
  `.zcode/agents/` 下另外两个文件是被 git 跟踪的，所以这份新副本随本记录一起提交。
  没有卡住的地方。验收 10 的后半句——之后的第一个任务在 PRD 确认时呈现第一行、第一个小任务按
  判断取档——发生在后续任务里，到那时记在那些任务的文档中。

## Verification

整体命令，行尾注释是预期。跑完再逐条运行 `prd.md` 的验收标准。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 退出 0；go test 逐个包打印 ok 行
[ "$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)" = "$(go generate ./internal/assets >/dev/null; find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)" ] && echo idempotent   # 输出 idempotent
```

## Rollback

- 未提交时：`git checkout -- .agents/skills internal/assets/init_test.go internal/assets/update_test.go internal/assets/tree cmd/bonsai/main_test.go`，
  再删除 `.claude/agents/bonsai-doc-reviewer.md` 与 `internal/assets/process_test.go`。
- 已提交后：`git revert <commit>`；技能、新定义、测试与嵌入副本在同一个提交里，可整体回退。
