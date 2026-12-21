# PRD — 每个任务一个 worktree：代码在主仓库旁边的 git worktree 里

## Goal

并行做多个任务。现在每个任务都把唯一的那份签出目录切到自己的分支上，同一时间只能有一个任务
在改代码。改后，任务的代码放在属于它自己的 git worktree 里，主仓库目录一直停在 `main`。

会话和 bonsai 的命令都留在主仓库目录里运行，所以任务目录、会话绑定记录、hook 的注册和
`.bonsai/assets.json` 都不动。worktree 只放代码。

三块：

1. **规范**：AGENTS.md 的 Conventions 把"任务从 `main` 开分支"改成"每个任务一个 worktree"。
   只写 bonsai 自己的 AGENTS.md：别的项目用不用 worktree、放在哪里，由它们自己的 AGENTS.md
   决定，技能照着各项目的约定做。
2. **CLI 记录 worktree**：`bonsai task advance --worktree <path> <task>` 核对那个目录是本仓库的
   附属 worktree，再从它读 base 和 branch，连同 `worktree` 一起记进 `task.json`。不带选项时
   行为不变。
3. **技能和子代理跟着 `task.json` 走**：记了 `worktree`，代码就在那里——coder 在那里改，
   reviewer 在那里看 diff，收尾在那里收；没记，一切照旧。归档照旧在主仓库目录做。

| 位置 | 现状 | 改后 |
|---|---|---|
| AGENTS.md Conventions | `Tasks branch from \`main\`.` | 每个任务一个 worktree，在 `../<repo>-worktrees/<task dir>`，分支名取 slug |
| CLI `bonsai task advance` | 读所在目录的 HEAD，记 base 和 branch | 可带 `--worktree <path>`：核对后从那个 worktree 读，并记下 `worktree` |
| `task.json` | `status`、`title`、`base`、`branch`、`finishedAt` | 另有 `worktree`：相对项目根的路径，没记时不出现 |
| CLI `bonsai task status` | 输出 Status、Title、Base、Branch | 记了 `worktree` 时多输出一行 |
| `bonsai-plan` 第 5、6 步 | 按约定在当前目录开分支 | 约定把代码放进 worktree 时，建好后把目录传给 `advance` |
| `bonsai-code`、`bonsai-review` 第 1 步 | 派发只带任务目录路径 | 同上，另交代一句：记了 `worktree` 时代码在那里 |
| coder、reviewer 的定义（正本在 `.claude/agents/`，`.zcode/agents/` 是装出来的副本） | 默认代码就在当前签出目录 | 记了 `worktree` 时代码在那里；reviewer 核对那个目录的分支 |
| `bonsai-finish` 第 1、2 步 | 收尾与归档都是当前目录 | 第 1 步收尾的是代码所在的目录；第 2 步归档位置不变，只补一句只暂存归档目录 |
| README | `advance [task]` | 提一句 `--worktree` |

{"ref": "AGENTS.md", "reason": "Conventions 里要换的那一行"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 5、6 步：建 worktree 并传给关卡"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "新选项的接线位置与输出风格"}
{"ref": "internal/task/advance.go#Store.Advance", "reason": "记 worktree 的落点"}
{"ref": "internal/task/task.go#Task", "reason": "task.json 的结构，要加 worktree 字段"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "reviewer 对分支的核对要跟着 worktree 走；正本在 .claude/agents/"}
{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "第 1 步：收尾的是代码所在的目录"}
{"ref": "README.md", "reason": "task 命令一览要提 --worktree"}

### 规范行

Conventions 里的 `- Tasks branch from \`main\`.` 换成：

```markdown
- Tasks work in a git worktree, one per task, beside the main checkout: `../<repo>-worktrees/<task dir>`, `<repo>` being the checkout's directory name, on a branch named by the slug and cut from an updated `main`. Sessions and bonsai commands stay in the main checkout, which stays on `main`; the code lives in the worktree.
```

- `..` 相对主仓库目录，不是相对 worktree；`<task dir>` 是任务目录名（`MM-DD-slug`）。
- 分支名取 slug：`bonsai-plan` 第 5 步就不必每次问分支名。
- harness block 不改。它是装进每个项目的工作流说明；别的项目要不要用 worktree 由它们自己写。

### `--worktree` 的行为

- 形式：`bonsai task advance --worktree <path> [task]`，选项写在任务名前面，与其它子命令一样。
- 给了选项但值为空（`--worktree ""`，多半是变量为空）：按用法错误退出，`task.json` 不变——agent
  想用 worktree 却没指定成功。不带选项则照旧，不报错：在主仓库目录里直接开发的流程仍然支持。
- 只在任务进入 coding 的那一次生效：先过计划关卡，再核对 `<path>`，都过了才写 `task.json`。
  任务已过了 planning 再带这个选项，报错退出，`task.json` 不变。
- 核对：把 `<path>` 按当前目录补成绝对路径，与 `git worktree list --porcelain` 在项目根列出的
  附属 worktree 逐一比较（两边都先解掉符号链接）。不是目录、不在清单里、或是主仓库目录本身，
  都报错并说出是哪一种，`task.json` 逐字节不变。
- 记录：`worktree` 记相对项目根的路径（`../bonsai-worktrees/12-21-demo`）；base 和 branch 在
  那个 worktree 里读，规则与现在相同。
- 输出：状态行与 base 行照旧，之后多一行 `worktree: <记下的路径>`。`bonsai task status` 在
  Base、Branch 那几行之后输出 `Worktree: <路径>`，Branch 为空时也输出。
- 不带选项：与现在逐字节相同，`task.json` 没有 `worktree` 键。

### 技能与子代理

- `bonsai-plan` 第 5 步：约定把代码放进附属 worktree 时，agent 按约定建好它，当前目录不动；
  第 6 步的推进命令带上 `--worktree <dir>`。别的项目没有这样的约定时，技能照旧。
- coder 与 reviewer 的定义各加一条规则：`task.json` 记了 `worktree`，代码就在那个目录（相对
  项目根），命令和改动都去那里；没记就在当前签出目录。reviewer 原来核对"当前签出目录在任务
  的分支上"，改成核对代码所在的目录。
- `bonsai-code`、`bonsai-review` 第 1 步的派发：补一句"记了 `worktree` 时代码在那里"。
- `bonsai-finish`：第 1 步收尾的是代码所在的目录。第 2 步的归档位置不变：归档目录移进主仓库
  目录的 `.bonsai/tasks/archive/{YYYY-MM}/`，在那里提交——主仓库目录在 `main` 上，归档提交落在
  `main`。两种模式共用同一套归档动作，只补一句"只暂存归档目录"：并行时 `.bonsai/tasks/` 下还有
  别的任务的未跟踪目录，`git add -A` 会把它们一起提交（试跑验证脚本时踩到了）。
- 落地不在技能里。带 worktree 的任务落地时，先在自己的 worktree 里 `git rebase main`，主仓库
  目录才能快进；然后快进、推送、`git worktree remove`、删分支。实测过：不 rebase 时
  `git merge --ff-only` 以 128 退出，rebase 之后退出 0，`main` 上归档提交排在功能提交之前。

### 默认采用、可在此否决

- **忘了带 `--worktree`：当作有意，不报错，暂不补记。** 不带选项就是在主仓库目录里直接开发的
  流程，CLI 分辨不出是有意还是忘记，而两种流程都要支持，所以不带选项一律照旧推进（2026-12-21
  评审时定的）。代价是：用户想要 worktree 而 agent 忘了带选项时，CLI 不提醒，base 和 branch 也
  只在那一次记录。补加的办法——报错提醒，或让 CLI 支持补充——延后到真遇到再做；在那之前 agent
  不手改 `task.json`（harness block 规定它只由 CLI 写）。
- **README 加一句。** 别的项目要自己定约定，得先知道 CLI 认 worktree 才写得出来。
- **`task.json` 里记相对路径。** 归档后它会进 git，绝对路径会把机器上的用户名带进仓库。

## Non-goals

- 不让 CLI 建 worktree 或分支：约定写在 AGENTS.md，git 命令由 agent 敲。
- 不改 harness block，不替别的项目定约定，不写面向用户的 manual。
- 不改会话绑定与 SessionStart hook：会话都在主仓库目录里，那一行照旧。
- 不做忘了带 `--worktree` 之后的补记命令。
- 不把落地写进技能，不做 rebase 自动化：落地时由 agent 在用户要求推送时做。
- 不处理 worktree 在任务中途被删掉的情况：coder 找不到目录会停下报告。

## Acceptance criteria

`bonsai` 指 `go build` 出的本仓库二进制。黑盒检查一律在临时 git 仓库里做，那个仓库至少有一次
提交；下面的 `<主目录>` 是它的绝对路径，`<名字>` 是它的目录名，`<D>` 是 demo 任务的任务目录名。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等。
2. 规范：`grep -c "worktree" AGENTS.md` 为 1，命中的行含 `../<repo>-worktrees/<task dir>`；
   `grep -c "branch from" AGENTS.md` 为 0。
3. 记录 worktree：`bonsai task new demo Demo`，写好 `prd.md`、`implement.md` 与一条 ref；
   `git worktree add -b demo "../<名字>-worktrees/<D>" main`；
   `bonsai task advance --worktree "../<名字>-worktrees/<D>" demo` 退出 0，输出含 `-> coding`、
   `on demo` 与 `worktree: ../<名字>-worktrees/<D>`；`task.json` 的 `worktree`、`branch` 与输出
   一致，`base` 等于那个 worktree 的 HEAD；`bonsai task status demo` 输出含
   `Worktree: ../<名字>-worktrees/<D>`；主仓库目录仍在 `main`。
4. 不带选项行为不变：再建一个任务走完计划关卡后 `bonsai task advance demo2`，`task.json` 没有
   `worktree` 键，`base` 与 `branch` 来自主仓库目录的 HEAD。
5. 核对不过就不推进：对仍在 planning 的任务分别用 `--worktree <主目录>`、
   `--worktree <主目录>/.bonsai`（在仓库里但不是 worktree）、`--worktree <一个不是 git 仓库的目录>`、
   `--worktree <一个不存在的路径>`，四次都退出非 0、错误各说出是哪一种；`--worktree ""`（值为空）与
   选项写在任务名后面的 `bonsai task advance demo --worktree <路径>` 这两次用法错误同样退出非 0。
   以上每一次之后 `task.json` 都逐字节不变，状态仍是 planning。
6. 只认进入 coding 的那一次：对已在 coding 的任务 `bonsai task advance --worktree <路径> demo`
   退出非 0，状态仍是 coding。
7. 技能：`bonsai-plan` 第 5 步与第 6 步、`bonsai-code` 与 `bonsai-review` 第 1 步、`bonsai-finish`
   第 1 步各有 `worktree`；`bonsai-finish` 第 2 步含 `staging that directory alone`；嵌入副本与
   正本一致（`sync_test.go` 的同步测试通过）。
8. 子代理定义：`grep -c "worktree" .claude/agents/bonsai-coder.md` 与
   `grep -c "worktree" .claude/agents/bonsai-reviewer.md` 各为 1；`.zcode/agents/` 下两个已安装的
   副本与正本逐字节相同；嵌入副本与正本一致。
9. 归档与落地走得通（接第 3 条）：在那个 worktree 里提交一次，`bonsai task advance demo` 三次
   推到 finished，把任务目录移进主仓库目录的 `.bonsai/tasks/archive/<YYYY-MM>/`，只暂存这个目录
   并在主仓库目录提交；`git merge --ff-only demo` 退出非 0；在 worktree 里 `git rebase main`
   之后再 `git merge --ff-only demo` 退出 0，`git log --oneline` 里归档提交在功能提交之前；
   `git worktree remove` 与 `git branch -d demo` 退出 0；`git status --porcelain` 为空。
10. README：`grep -c -- "--worktree" README.md` 至少为 1。
11. harness block 与归档任务未动：
    `git diff --name-only main -- internal/assets/harness.md .bonsai/tasks/archive` 为空。
12. dogfood（dispatcher 与用户一起做，落地后）：落地后的下一个真实任务按新规范走一遍——建
    worktree、带 `--worktree` 推进、coder 在 worktree 里改、归档在主仓库目录、落地时 rebase 并
    删 worktree。如实记录；卡住的地方记下来，留给后续任务。
