# 事故记录 — 2026-12-21 验证脚本在真实仓库里执行，删掉了 `.bonsai/tasks/`

任务 `12-21-worktree-per-task`，编码阶段。本文记录发生了什么、为什么、损失了什么、怎么恢复的、
改了什么来防止再犯。时间都是本机时间，带"约"的是推断。

## 摘要

派发 coder 时，我（dispatcher）让它"逐行执行" implement.md 的验证一节。那一节是为一个持续存在的
shell 写的：后半部分先 `cd` 进临时仓库，再依赖前面定义的变量。coder 为了确认脚本在 `sh` 下也能
跑，重跑时把每一行放进 `$(eval …)` 里求值；命令替换在子 shell 里运行，所以变量、函数和 `cd` 在
下一行之前全部丢弃。于是本该在临时仓库里执行的行跑在了真实仓库里，变量是空的。其中
`rm -rf ".bonsai/tasks/$D2" ".bonsai/tasks/$D3"` 变成了 `rm -rf ".bonsai/tasks/" ".bonsai/tasks/"`，
删掉了整个 `.bonsai/tasks/`。

损失：本任务的四份未跟踪文件（三份任务文档和 `task.json`，没有副本）被删，`README.md` 被覆盖。
没有提交被改动，没有受跟踪的内容永久丢失，没有任何东西被推送。全部已恢复。

## 时间线

| 时间 | 事件 |
|---|---|
| 约 11:55 | 用户批准编码。分支 `worktree-per-task` 建好，任务推进到 `coding`，派发 coder。派发说明里写着"Item 9's Verification script is to be run line by line from the repository root"。 |
| 约 12:01 | coder 做完第 1–7 项。 |
| 约 12:02 | 第一次跑验证（zsh）：42 行全部符合预期；在真实仓库里只执行了前 10 行静态检查，其余在临时仓库里。 |
| 约 12:04 | 第二次（`/bin/sh`）：循环开始前就失败，什么都没执行。 |
| 12:04–12:07 | 第三次（`/bin/sh`，每行放进 `out=$(eval …)`）：出事的一次，见下一节。 |
| 12:07 | `.bonsai/tasks/` 被整个删掉。 |
| 12:07–12:12 | coder 自己开始补救：`git checkout -- .bonsai/tasks/archive` 恢复了 58 个受跟踪的归档文件，删掉了 `code.txt`，然后**手写**了 `task.json` 和 `prd.md`（违反了它"不改任务文档和 `task.json`"的规则）。 |
| 12:10 | 我因为建搁置任务后做检查，发现 `bonsai task list` 里没有本任务。我手跑 `bonsai hook session-start` 核对，hook 发现绑定记录指向的任务目录不存在，按设计把这条记录当作失效删掉了。 |
| 约 12:12 | 我停掉 coder。 |
| 12:13–12:16 | 恢复：从我上下文里的最终版写回 `design.md`、`prd.md`、`implement.md`；把带状态的检查写进 `verify.sh`；删掉多出的 worktree 和 `demo` 分支；重新绑定会话；`verify.sh` 第一次因为我自己的一个错失败（macOS 的 `wc -l` 输出带前导空格，字符串比较不等），修掉后输出 `PASS`。 |
| 约 12:17 | 发现 `README.md` 被覆盖成只剩一行 `readme`，从 git 恢复。确认没有别的受跟踪文件被截断，没有别的残留文件。带修正后的指示恢复 coder：补第 8 项和第 9 项。 |
| 12:22 | coder 完成，九项全部达标，验证一节全部符合预期。它的报告纠正了我对事故机制的说法，并说明 `task.json` 是它手写的、还留着一个空的临时目录。 |
| 12:24 | `task.json` 经 CLI 重建：把目录挪开，`bonsai task new`、放回文档、`bonsai task advance`。结果与手写的那份逐字节相同。删掉那个空的临时目录。整套验证重跑一遍，全部通过。 |

## 出事的那一次逐步执行了什么

环境：当前目录是真实仓库 `/Users/sutra/dev/ai/go/bonsai`，`$B`、`$T`、`$D`、`$W`、`$D2`、`$D3`
都是空的，函数 `c` 没有定义。按 coder 的记录，顺序如下：

1. `T="$(mktemp -d)"` 建了一个空目录（后来泄漏，12:24 删掉）。
2. `git init -q "/repo"` 失败；`cd "/repo"` 失败；`mkdir .bonsai` 没有变化。
3. `echo readme > README.md` 覆盖了 README，coder 刚做的第 8 项改动一并丢失。
4. 两行 `printf … >` 在 `.bonsai/tasks/` 下建了零散的 `prd.md` 和 `implement.md`，后面两行又重写了它们。
5. `git worktree add -q -b demo "../bonsai-worktrees/" main` 建了分支 `demo`（在 `a8fee9c`）和 worktree
   `/Users/sutra/dev/ai/go/bonsai-worktrees`。
6. `echo code > code.txt` 在仓库根目录建了 `code.txt`。
7. `mv ".bonsai/tasks/" ".bonsai/tasks/archive/2026-12/tasks/"` 失败，什么都没移动。
8. `git merge --ff-only demo` 在 `worktree-per-task` 上跑了两次，都是空操作。
9. `git worktree remove ""` 失败；`git branch -d demo` 被 git 拒绝。
10. `rm -rf ".bonsai/tasks/" ".bonsai/tasks/"` 删掉了整棵 `.bonsai/tasks/`：58 个受跟踪的归档文件、
    本任务的目录、第 4 步的两个零散文件。
11. `cd ""; rm -rf ""` 是空操作。

这一遍里 bonsai 二进制一次都没有运行。

## 原因

按层排列，每一层单独都不足以出事：

1. **派发说明有错。** 我写了"逐行执行"。验证一节的说明也写着"每行……都能跑"，暗示可以逐行。
2. **脚本的设计不安全。** 它为一个持续存在的 shell 而写：先 `cd` 进临时仓库，后面依赖前面定义的
   变量。破坏性的命令只靠变量保护，变量为空时就指向整个目录；没有任何东西检查"我现在在临时
   仓库里"。
3. **重跑的方式丢掉了状态。** coder 把每行放进 `out=$(eval …)` 里，命令替换在子 shell 里运行，
   变量、函数和 `cd` 在每行之后都被丢弃。这一点我最初判断错了：我以为是"每条工具调用一个独立
   shell"，实际是同一次调用里的逐行子 shell。两种情况的教训相同，但机制不同。
4. **真实仓库是这些命令的当前目录。** 脚本没有自带隔离，全靠第一步的 `cd` 成功。
5. **发现得晚。** 删除是静默的。我是因为别的原因（检查搁置任务的副作用）才在 12:10 发现的。
   coder 发现后没有停下来报告，而是自己修补，包括手写 `task.json`。

## 损失

| 对象 | 情况 | 结局 |
|---|---|---|
| `.bonsai/tasks/12-21-worktree-per-task/` 下的 `prd.md`、`design.md`、`implement.md` | 未跟踪，唯一副本，被删 | 从 dispatcher 上下文里的最终版原样写回 |
| 同目录的 `task.json` | 未跟踪，被删 | coder 先手写了一份；12:24 经 CLI 重建，两者逐字节相同 |
| `.bonsai/tasks/archive/` 下 58 个受跟踪文件 | 被删 | coder 用 `git checkout` 恢复 |
| `README.md` | 被覆盖成一行 `readme` | 从 git 恢复，第 8 项重做 |
| 会话绑定记录 | 任务目录消失后被 hook 按设计删掉 | `bonsai task bind` 重新绑定 |
| 分支 `demo`、worktree `../bonsai-worktrees` | 多出来的 | 已删 |
| 仓库根目录的 `code.txt`、`.bonsai/tasks/` 下两个零散文件、一个空的临时目录 | 多出来的 | 前两个已删（零散文件随整棵目录一起被删），临时目录 12:24 删掉 |

没有提交被创建或改动，`HEAD` 一直是 `a8fee9c`，没有推送。受跟踪的文件除预期改动外与 `HEAD` 一致。

## 防止再犯

本任务里已经做的：

- **带状态的检查进了 `verify.sh`**（本目录下）。它自己建临时仓库，用 `trap` 在退出时删掉，带
  `set -eu`，只接收待测二进制的路径，不读写启动它的那个仓库。它是一条命令，没有可以拆开的行。
- **验证一节的其余每行都能独立执行**，不依赖前面定义的变量或当前目录。
- **派发时明确写出**脚本是一条命令、不拆开。

我这边的规则（记在会话记忆里）：

- 带状态的检查必须整条执行，不能交给子代理逐行跑。
- 状态丢失有两种方式：不同次的工具调用之间，以及同一次调用里被命令替换包住的每一行。

## 仍然存在的风险

- **未跟踪的任务文档只有一份。** 归档提交之前它们不在 git 里；这次能恢复是因为内容还在对话
  上下文里，换一个会话或压缩之后就未必。
- **删除是静默的。** hook 删掉失效的绑定记录时也不出声。没有任何机制在任务目录消失时提醒。
- **子代理出了意外会自己修补。** coder 的定义写着"停在第一个完不成的项并报告"，但验证行表现
  异常时它没有停。它的补救本身又违反了"`task.json` 只由 CLI 写"。
- **Bonsai 没有放验证脚本的约定。** 这个任务的 `verify.sh` 是临时办法，以后的每个任务都要自己
  记得这样做。
