# Design — 每个任务一个 worktree

CLI 不建 worktree、不建分支：约定写在 AGENTS.md，git 命令由 agent 敲。CLI 只做一件事——在任务
进入 coding 时核对并记下 worktree；技能与子代理读 `task.json` 决定代码在哪。本文给出契约与
取舍；逐字的目标文本在 implement.md。

## 1. 代码落点

| 职责 | 位置 |
|---|---|
| `task.json` 多一个 `worktree` 字段 | `internal/task/task.go`，`Task` |
| 进入 coding 时核对并记录 worktree | `internal/task/advance.go`，`Store.Advance` |
| 核对：是不是本仓库的附属 worktree | `internal/task/git.go`，新函数 `linkedWorktree`，与 `head` 并列 |
| 选项、输出、`status` 多一行 | `cmd/bonsai/main.go`：`runAdvance`、`runStatus`、`taskUsage` |
| 规范行 | `AGENTS.md` Conventions |
| 技能 | `.agents/skills/` 下的 `bonsai-plan`、`bonsai-code`、`bonsai-review`、`bonsai-finish` |
| 子代理定义 | 正本 `.claude/agents/bonsai-coder.md`、`bonsai-reviewer.md`；`.zcode/agents/` 下是 `bonsai update` 装出来的副本，要用新二进制重新生成 |
| 嵌入副本 | `go generate ./internal/assets` |

核对放进 `internal/task` 而不是另起包：它只服务于 `Advance` 的那一次记录，用的也是 `git.go`
里现成的 `gitOutput`。

技能的正本就是 `.agents/skills/` 本身；子代理定义的正本在 `.claude/agents/`，其它平台的副本
（`.zcode/agents/` 原样照抄，`.opencode/`、`.codex/` 换格式）由 `go generate` 渲染进嵌入树、由
`bonsai update` 装进仓库根目录。所以改的是正本，副本要重新生成，不能手改。

{"ref": "internal/task/advance.go#Store.Advance", "reason": "记 worktree 的落点"}
{"ref": "internal/task/git.go#head", "reason": "读 HEAD 的现有函数；新函数与它并列"}
{"ref": "internal/task/store.go#FindRoot", "reason": "项目根怎么定：从当前目录向上找 .bonsai/"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "选项与输出的接线位置"}
{"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "哪些根目录是正本：.agents/skills 与 .claude/agents"}
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "子代理定义的副本由它从 .claude/agents/ 渲染"}

## 2. `Store.Advance` 的契约

签名改为 `Advance(name, worktree string) (Task, error)`：`worktree` 是 `--worktree` 原样传进来的
路径，没给就是空串。一个方法、一份契约，调用处传空串表示没给——与 `assets.Update` 用空切片
表示"没指定平台"是同一种写法。现有调用处（`main.go` 一处，测试十二处）都补上空串。

进入 coding 那一次，按这个顺序，任何一步失败都不写 `task.json`：

1. 计划关卡（现状）。
2. `worktree` 非空：核对（第 3 节）。
3. 读 HEAD：`worktree` 非空时在它的绝对路径里读，否则在项目根里读（现状）。规则不变：base 是
   HEAD 的完整 SHA，branch 在 detached HEAD 上为空。
4. 写 `task.json`：`Base`、`Branch`、`Worktree`（相对项目根的路径；没核对过就没有这个字段）。

`worktree` 非空而任务已过了 planning（coding、reviewing、finishing）：报
`task <name>: --worktree is recorded only as a task enters coding, not from <status>`，不写文件。
选项被静默忽略会让人以为记上了。finished 照旧是 `cannot advance from "finished"`。

选项给了但值为空是用法错误，在 CLI 层拦下：`Advance` 把空串当作没给，放过去会把主仓库目录记成
base，而且一个字都不说。这一步在打开 store 之前，所以任务已过了 planning 时带上空值，先报的
也是用法错误。判断选项给没给用 `fs.Visit`（只访问设置过的选项），回调里只把它置为真、不赋值：
`Visit` 按字母序访问，赋值会被排在后面的选项改回去，检查就静默失效了。

其余转换与现在逐字节相同。

## 3. 核对

`worktree` 非空时，`linkedWorktree(root, dir)`：

1. `filepath.Abs` 按当前目录补成绝对路径——agent 通常在项目根里跑，但 `FindRoot` 允许从子目录里跑。
2. 它必须是一个存在的目录，否则 `not a directory`。
3. 在项目根里跑 `git worktree list --porcelain`，取每个 `worktree <path>` 行；第一项是主仓库
   目录，之后的是附属 worktree。
4. 给的路径与清单里的路径都先 `filepath.EvalSymlinks` 再比较：macOS 上临时目录给的是
   `/var/…`，git 列出来的是 `/private/var/…`，不解掉符号链接永远对不上。
5. 等于第一项：`that is the main checkout; omit --worktree when the code lives there`。
6. 等于之后的某一项：通过。否则 `not a linked worktree of this repository`——别的仓库的
   worktree、仓库里一个普通目录、worktree 的子目录，都是这一种。

错误都包成关卡的失败：`task <name>: planning -> coding gate failed: --worktree <dir>: <原因>`，
与 `cannot resolve HEAD` 同一个格式。git 的输出照旧按 `LC_ALL=C` 读（`gitOutput`），porcelain
格式不带翻译。

## 4. 记下的路径

`filepath.Rel(root, abs)`：`../bonsai-worktrees/12-21-demo`。归档后 `task.json` 进 git，绝对路径
会把机器上的用户名带进仓库；相对路径读起来也和规范行一样。`Rel` 失败时（Windows 上跨盘）记
绝对路径。读它的一方（技能、子代理）把它相对项目根来解——bonsai 的命令都在那里跑。

## 5. 谁读 `worktree`

- **子代理**（coder、reviewer）：定义里各一条规则——`task.json` 记了 `worktree`，代码就在那个
  目录，读、改、跑命令都去那里；没记就在当前签出目录。reviewer 原来核对"当前签出目录在任务的
  分支上"，改为核对代码所在的目录：worktree 模式下当前目录在 `main`（一个分支不能同时签出在
  两处），旧的写法会让它一上来就停。
- **dispatcher**（阶段技能）：`bonsai-plan` 第 5 步建 worktree、第 6 步带 `--worktree`；
  `bonsai-code`、`bonsai-review` 第 1 步的派发里说一句代码在哪（提交也由 dispatcher 在那里做）；
  `bonsai-finish` 第 1 步收尾的是代码所在的目录，第 2 步只补一句只暂存归档目录。
- **hook 那一行**不变：它只说任务和阶段。压缩后 agent 要接着改代码时，用 `bonsai task status`
  看 `Worktree:`。
- **落地**不在技能里：归档提交落在主仓库目录的 `main` 上，所以带 worktree 的任务先在自己的
  worktree 里 `git rebase main`，主仓库目录才能快进；然后快进、推送、`git worktree remove`、
  删分支。

## 6. 被否的方案

- **CLI 建 worktree**（`advance --worktree <path> --branch <name>`）：agent 少敲一条命令，但 CLI
  第一次执行会改动仓库的 git 命令，还要多一个分支名选项；别的项目约定不同时 CLI 要跟着改。
  现在的分工是约定在 AGENTS.md、git 由 agent 敲、CLI 只记录并核对。
- **会话开在 worktree 里**：hook、`bind`、任务目录都从当前目录向上找 `.bonsai/`，任务会跟着
  worktree 走；每个 worktree 要各信任一次 hook，这个仓库里还要各跑一次 `bonsai init`。会话留在
  主仓库目录就没有这些成本，并行时多个会话各绑定各的任务。
- **归档提交做在 worktree 里**：能保住直接快进，但 `bonsai-finish` 第 2 步要分两种模式写。
  归档做在主仓库目录，归档动作不变，代价是落地多一步 rebase、归档提交排在功能提交之前。
- **`Advance` 保留旧签名、另加一个带 worktree 的方法**：两个公开方法描述同一次转换。
  改签名要动十二处测试调用，都是机械地补一个空串。
- **手改 `.zcode/agents/` 下的副本**：它们是从 `.claude/agents/` 渲染出来的，手改会在下一次
  `bonsai update` 时被覆盖。改正本，再用新二进制重新生成。
- **不带 `--worktree` 时报错，或补记命令**：不带选项就是在主仓库目录里直接开发的流程，CLI 分辨不出
  是有意还是忘记，所以不报错、照旧推进；补记命令等真遇到再加，在那之前 agent 不手改 `task.json`。
- **写进 harness block**：别的项目要不要用 worktree 由它们自己的 AGENTS.md 定。
- **`task.json` 记绝对路径**：见第 4 节。
