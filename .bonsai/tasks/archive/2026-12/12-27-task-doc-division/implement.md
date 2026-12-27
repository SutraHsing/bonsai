# Implement — 三份任务文档各管一件事

命令里的 `W` 是 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division`，`T` 是 `/Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-27-task-doc-division`。每一项写它满足的验收标准，验收标准在 `prd.md`；契约、固定说法和每份文字要说的规则在 `design.md`。

## 清单

- [x] 1. 门槛：`internal/task/advance.go` 的 `planningGate` 不再要求 `implement.md`，注释跟上。满足验收 2。
- [x] 2. 门槛的测试：`TestPlanningGate` 把“缺 `implement.md` 要报错”的用例换成“只有 `prd.md` 能过”，用例名含 `prd only`；`cmd/bonsai/advance_test.go` 里写着门槛要 `implement.md` 的注释跟上。满足验收 4 的一半。
- [x] 3. 守卫：`process_test.go` 的 `processFormat` 改钉 `Process: coder: <`，两个夹具里的行改成新形状。满足验收 5 的第一半。第 4 项做完之后 `go test ./internal/assets` 才会过，因为守卫读的是 bonsai-plan 的文字。
- [x] 4. bonsai-plan：按 `design.md`“每份文字要说的规则”第 1 至 7 条重写第 2、3、4 步和 The process line 一节，第 6 步的键名改掉。满足验收 6、7、8、9 和验收 10 的第一半。
- [x] 5. bonsai-code：按第 8 至 10 条写谁写的规则、读 `coder` 一项、第 2 步里“按顺序做清单”那句改成有清单才适用、编码后暂停的记录，description 跟上。满足验收 11。
- [x] 6. bonsai-review：按第 11、12 条改第 1 步和第 3 步。满足验收 14 的第一半。
- [x] 7. 三个 agent 定义：按第 13 至 21 条改 `.claude/agents/` 下的 coder、reviewer、doc-reviewer，三个 description 都跟上。满足验收 12、13 和验收 14 的其余部分。
- [x] 8. README：按第 22 条改 subagent 那一行和 Task artifacts 一节，照 `writing-for-users` 写。满足验收 15 的前两半。
- [x] 9. `docs/design-decisions.md`：按第 23 至 25 条改两条、加一条。满足验收 15 的后两半。自己的检查：改动的每一行在提交前于对话里逐行呈现给用户。
- [x] 10. 在 `W` 里跑 `go generate ./internal/assets`，确认嵌入副本和正本一致。满足验收 16；验收 5 的第二半和验收 10 的第二半在这之后查。
- [x] 11. 在 `W` 里跑项目验证和黑盒脚本。满足验收 1、3 和验收 4 的另一半。

## Verification

本任务自己的检查，每一条都能在新的 shell 里单独运行。项目的检查不在这里，见 `prd.md` 验收 1。

1. 只有 `prd.md` 的任务能过门槛：`sh /Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-27-task-doc-division/scripts/prd-only-advance.sh /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division` —— 四行，末行 `prd-only-advance: ok`，退出码 0。
2. 旧的键清干净：`git -C /Users/sutra/dev/ai/go/bonsai-worktrees/12-27-task-doc-division grep -n -E -e 'doc review`?:' -e 'code review`?:' -e 'Process: <docs>' -- .agents .claude README.md docs internal/assets/tree` —— 没有输出。
3. 本任务文档的 ref 都有效：`cd /Users/sutra/dev/ai/go/bonsai && bonsai task refs 12-27-task-doc-division | grep -c '"ref"'` —— 输出不小于 20。

其余各条见 `prd.md` 的验收标准，逐条运行。

## Rollback

- 每一项只动它列出的文件。撤销一项，就把那些文件恢复到 base。
- 第 1、2 项要一起撤销：只撤销第 1 项，第 2 项新加的用例会失败。
- 第 3、4 项要一起撤销：守卫钉的前缀和 bonsai-plan 的文字必须对得上。
- 第 10 项没有可撤销的内容：`go generate` 只重建副本，撤销前面的项之后再跑一次就回到原样。

## Dispatcher notes（subagent 不执行）

- `coder: skip`。所有改动由主会话在 `W` 里写。
- 开工前把 `.zcode/agents` 的三处模型档位改动收起来（`git stash push -m … -- .zcode/agents`），再建 worktree。
- `docs/design-decisions.md` 的每一行改动在提交前给用户看，等用户看完再提交。
- 落地照旧：功能提交、reviewer、归档提交、快进 `main`；推送等用户说。推送之后先 `go install ./cmd/bonsai`，再 `bonsai update`，按路径提交安装副本，最后 `git stash pop`，冲突手工解。
- 落地之后归档 `12-21-write-once-rules`：在它的 `prd.md` 标题下写一行，说明它被本任务取代、内容已并进 bonsai-plan 第 4 步；然后用新装的二进制把它推进四次到归档。不删目录。
- 文档评审（2026-12-27）回了五条发现，全部采纳：coder 没有清单时怎么工作原来没有写；两个节名出现的次数钉得太死；围栏检查会误伤 ref 块；文档评审定义的 description 里的旧用词没有验收标准查；只写 `prd.md` 的任务，自查的记录没有着落。
- 编码（2026-12-27，用户“批准”后，`coder: skip`，主会话在 `W` 里写）：十一项都做完，十七条验收标准全部成立，项目验证末行五项 ok。编码中改了四处计划之外的东西，已在编码后的暂停里报给用户：验收 16 的命令原来用 `git status` 查嵌入副本没有改动，提交之前那条命令永远有输出，改成跑仓库已有的三个漂移守卫；README 的流程图里把 coder 标成可选，这是 PRD 说的两处之外的第三处，不改的话图上的话就不真了；`cmd/bonsai/advance_test.go` 的 `planTask` 去掉了 `implement.md` 夹具，让夹具和改过的注释一致，计划只说了改注释；`docs/design-decisions.md` 的小标题去掉了“and no inline mode”，那是 PRD 说的三条之外的第四行。另外文档评审定义的 description 第一版写了 `` `doc-reviewer: dispatch` ``，YAML 的无引号值里不能有冒号加空格，仓库的 `TestShippedFrontmatterUniversalYAML` 查了出来，改了说法。
- 编码后的暂停（2026-12-27），用户没有直接定提交和评审，先对第一版文字提了五条，已全部改进，`prd.md` 的“决定与理由”第 11 至 14 条记着原话和理由：bonsai-plan 第 2 步的五个部分和第 5 步的四个条件列成列表；`docs/design-decisions.md` 面向长期重写，去掉历史，正面说原因，加一条设计理念；“谁写”写宽，文档类归主会话，小到派发没有好处的代码也不派；README 流程图去掉 `optional` 标签，由 Subagents 的引子说明。用户自己在这个暂停里改了 worktree 的 README，把 coder 那一行的括号删了，照用户的改法保留。改完十七条验收标准重新跑过，全部成立。
- 同一个暂停的第二轮（2026-12-27）：用户说整体可以，但没有明确点出“模型越强，限制越小”这条总原则。设计决定页加了第一节“Why the constraints stay few”；任务文档那一节里单写的设计理念并进 `prd.md` 那一条；`docs/index.md` 的目录加半句。`prd.md`“决定与理由”第 15 条记着原话。
- 评审（2026-12-27）：用户定了 `docs/` 可以、提交、派 reviewer，并要 README 的 Philosophy 加第五条。功能提交 `86bbdd9`，31 个文件。reviewer 没有改动，自己重跑了全部清单和验收标准，提了三点：README 第五条没有记进任务文档（已补成 `prd.md` 决定 16，“默认采用”第 7 条改成四处）；bonsai-plan 里“较轻的等级在括号里写理由”一句没有点名等级，`ask` 可能被读成要括号；根目录的安装副本等落地后更新。第二点改了一句，点名 `skip` 和 `self-check`，提交 `a715225`；用户说不用再派 reviewer。用户说“可以收尾”：快进 `main`，归档提交。推送、重装二进制、`bonsai update`、提交安装副本、恢复 stash，等用户说推送。
- 效果观察：落地后第一个只写 `prd.md` 的任务，核对文档是否齐全、coder 是否按权限边界工作，结果记在那个任务的记录里。
