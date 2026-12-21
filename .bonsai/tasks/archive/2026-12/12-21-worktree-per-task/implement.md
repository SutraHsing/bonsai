# Implement — 每个任务一个 worktree

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用；其余行为以
design.md 为准。任务分支从 `main` 分出，验证里的基线就用 `main`。

1. **`task.json` 多一个字段**：`internal/task/task.go` 的 `Task` 在 `Branch` 之后加一行（注释列由
   gofmt 对齐）：
   ```go
   	Worktree   string `json:"worktree,omitempty"` // linked worktree holding the task's code, relative to the project root; recorded with Base and Branch, absent when the code is in the checkout itself
   ```
   {"ref": "internal/task/task.go#Task", "reason": "task.json 的结构"}
   判据：`go build ./... && go vet ./...` 通过；`/usr/bin/grep -c 'json:"worktree,omitempty"' internal/task/task.go` 为 1。

2. **核对函数**：`internal/task/git.go` 新函数 `linkedWorktree(root, dir string) (string, error)`，
   按 design 第 3 节：返回 `dir` 的绝对路径，错误是那里的三种原因之一（`not a directory`、
   `that is the main checkout; omit --worktree when the code lives there`、
   `not a linked worktree of this repository`）。git 照旧通过 `gitOutput` 调用。
   {"ref": "internal/task/git.go#head", "reason": "读 HEAD 的现有函数；新函数与它并列"}
   判据：`go vet ./internal/task` 通过；`/usr/bin/grep -c "func linkedWorktree" internal/task/git.go` 为 1。
   行为由第 3 项的测试覆盖。

3. **`Store.Advance`**：签名改为 `Advance(name, worktree string) (Task, error)`，进入 coding 那一次
   按 design 第 2 节的顺序做；现有调用处补上空串。
   {"ref": "internal/task/advance.go#Store.Advance", "reason": "记 worktree 的落点"}
   判据：`go test ./internal/task -run 'Advance' -v` 全部 PASS，且覆盖：附属 worktree 记下相对
   路径 `../…`，`Base`、`Branch` 来自它，重新读取与返回值一致；从项目根的子目录里给相对路径
   （`t.Chdir`）记下的相同；worktree 在 detached HEAD 上时 `Branch` 为空、`Worktree` 照记；经一个
   指向 worktree 的符号链接给路径也通过，记的是给的那条路径；主仓库目录、仓库里的普通目录、别的
   仓库的 worktree、不存在的路径各被拒并说出原因，`task.json` 逐字节不变；任务在 coding 时带
   `worktree` 报错说出状态，`task.json` 不变；之后的转换不动 `Worktree`。

4. **CLI**：`cmd/bonsai/main.go`，五处：
   {"ref": "cmd/bonsai/main.go#runAdvance", "reason": "选项、输出与用法的接线位置"}
   - `taskUsage` 的 `status [task]` 行换成：
     ```
       status [task]         print a task's status, title, base, branch and worktree
     ```
   - `taskUsage` 的 `advance [task]` 行换成两行，说明文字与其它行一样从第 25 列开始：
     ```
       advance [--worktree <dir>] [task]
                             move a task to its next status
     ```
   - 常量块加一行，`runAdvance` 用它建 FlagSet：
     ```go
     	advanceUsage = "usage: bonsai task advance [--worktree <dir>] [task]"
     ```
   - `runAdvance` 解析 `--worktree`（默认空串），原样传给 `Advance`；选项给了但值为空按用法错误
     返回（评审时补上的）；base 行之后，记了就输出 `worktree: <路径>`。
   - `runStatus` 在 Base、Branch 那几行之后，记了就输出 `Worktree: <路径>`；Branch 为空时也输出。
   判据：`go test ./cmd/bonsai -run 'Advance|Status' -v` 全部 PASS，且覆盖：带 `--worktree` 推进
   依次输出状态行、`base: … on <branch>`、`worktree: …`；`status` 输出 `Worktree:`；不带选项时照旧
   推进，输出里没有 `worktree:`，`task.json` 没有 `worktree`，`status` 不输出 `Worktree:`；选项写在
   任务名后面时按用法错误返回、stdout 为空；路径被拒时返回的错误说出原因；`--worktree ""` 与
   `--worktree=` 按用法错误返回、`task.json` 不变、状态仍是 planning。测试放新文件
   `cmd/bonsai/advance_test.go`；它需要 git 仓库与关卡文件的夹具，照 `internal/task` 的 `gitRoot`、
   `gateFiles` 写。
   {"ref": "cmd/bonsai/hook_test.go#chdirProject", "reason": "CLI 测试的夹具风格"}

5. **规范行**：`AGENTS.md` Conventions 里的 `- Tasks branch from \`main\`.` 换成：
   ```markdown
   - Tasks work in a git worktree, one per task, beside the main checkout: `../<repo>-worktrees/<task dir>`, `<repo>` being the checkout's directory name, on a branch named by the slug and cut from an updated `main`. Sessions and bonsai commands stay in the main checkout, which stays on `main`; the code lives in the worktree.
   ```
   {"ref": "AGENTS.md", "reason": "Conventions"}
   判据：`/usr/bin/grep -c worktree AGENTS.md` 为 1；`/usr/bin/grep -c "branch from" AGENTS.md` 为 0；
   `TestHarnessBlockMatchesAGENTSmd` 通过。

6. **技能**：`.agents/skills/` 下四个文件，逐字采用，然后 `go generate ./internal/assets`。
   - `bonsai-plan` 第 5 步最后一段，在 `before advancing.` 之后接一句：
     ```markdown
     Where the convention puts the task's code in a linked worktree, create it as the convention says and leave the checkout where it is: sessions and bonsai commands keep running here.
     ```
   - `bonsai-plan` 第 6 步换成：
     ```markdown
     6. **Advance on approval.** Present the task docs and where the work lands, and ask for approval to start; only on approval run `bonsai task advance <slug>` — with `--worktree <dir>` first when the code is in a linked worktree, the one transition that records it — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill.
     ```
   - `bonsai-code` 第 1 步与 `bonsai-review` 第 1 步，各自在末尾接同一句：
     ```markdown
     When `task.json` records a `worktree`, the code is there: say so in the notes, and commit there.
     ```
   - `bonsai-finish` 第 1 步换成：
     ```markdown
     1. **Close out the working tree** — the task's `worktree` when `task.json` records one, otherwise this checkout. If changes remain uncommitted — besides the task directory, which waits for the archive — propose one closing commit with a recommended message (commit on confirmation, skip on refusal).
     ```
   - `bonsai-finish` 第 2 步换成：
     ```markdown
     2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` (it stamps `finished` and `finishedAt`), then move the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, and commit the move — `chore(task): archive <slug>` — staging that directory alone, since the directories of other unfinished tasks stay untracked until their own archive; this single commit brings the task docs into the repo.
     ```
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 5、6 步"}
   {"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "第 1、2 步"}
   判据：`/usr/bin/grep -c worktree` 在 `bonsai-plan` 为 2，在 `bonsai-code`、`bonsai-review`、
   `bonsai-finish` 各为 1；`/usr/bin/grep -c "staging that directory alone" .agents/skills/bonsai-finish/SKILL.md`
   为 1；`go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过；第二次运行 `go generate ./internal/assets` 无 diff。

7. **子代理定义**：正本是 `.claude/agents/` 下两个文件，逐字采用，然后 `go generate ./internal/assets`。
   仓库根目录 `.zcode/agents/` 下的那两份是装出来的副本，要用新二进制重新生成。
   {"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "副本由它从 .claude/agents/ 渲染；.zcode/agents/ 原样照抄"}
   - `.claude/agents/bonsai-coder.md` 在 Step 0 那条规则之后加一条：
     ```markdown
     - The code is in the task's `worktree` — `task.json`, relative to the project root — where one is recorded, otherwise in the checkout you start in: read, edit, and run commands there.
     ```
   - `.claude/agents/bonsai-reviewer.md` 的 `Check the checkout is on the task's \`branch\` …` 那条换成：
     ```markdown
     - The code is in the task's `worktree` — `task.json`, relative to the project root — where one is recorded, otherwise in the checkout you start in: read, edit, and run commands there. Check that directory is on the task's `branch` where one is recorded; on another branch, stop and report it.
     ```
   {"ref": ".claude/agents/bonsai-reviewer.md", "reason": "核对分支的规则要跟着代码所在的目录走"}
   重新生成副本的办法：`go build -o /tmp/bonsai-verify ./cmd/bonsai`，在仓库根目录运行
   `/tmp/bonsai-verify update`。本仓库的 `.bonsai/assets.json` 不进 git，它会被重写；受跟踪的文件里
   只有那两份副本会变。
   判据：`/usr/bin/grep -c worktree .claude/agents/bonsai-coder.md` 与
   `/usr/bin/grep -c worktree .claude/agents/bonsai-reviewer.md` 各为 1；
   `cmp -s .claude/agents/bonsai-coder.md .zcode/agents/bonsai-coder.md` 与 reviewer 的同一条都退出 0；
   第 6 项的三个同步测试通过。

8. **README**：把 `fails. The skills run them for you;` 起、到 `` `list`, `status` and `refs` are there for looking. ``
   止的三行换成下面五行（80 列重新折行）：
   ```
   fails. A convention that keeps a task's code in a linked git worktree passes
   its directory — `advance --worktree <dir> [task]` — and the skills work there.
   The skills run these commands for you; when `bonsai` is missing, they stop
   and ask for it. `bind <task>` ties the session to a task so the hook can name
   it; `list`, `status` and `refs` are there for looking.
   ```
   {"ref": "README.md", "reason": "task 命令一段"}
   判据：`/usr/bin/grep -c -- "--worktree" README.md` 至少为 1。

9. **全套验证**：逐条跑完 Verification 节。前面的行各自独立，可以一条一条执行；最后那个脚本
   是一条命令，整个执行，不拆开。

## Dispatcher notes（subagent 不执行）

- 本任务自己走旧流程：它的计划关卡用的是已安装的二进制，没有 `--worktree`；代码在主仓库目录
  的任务分支上。新流程从落地后的下一个任务开始用（PRD 验收 12）。
- 带状态的黑盒检查放在 `verify.sh` 里，整条命令执行。起因是 2026-12-21 编码时的一次事故：
  原来的验证块被逐行执行，每一行放在 `$(eval …)` 里求值，命令替换在子 shell 里运行，变量、函数
  和 `cd` 在下一行之前全部丢弃。本该在临时仓库里跑的行因此跑在了真实仓库里，变量是空的：
  `rm -rf ".bonsai/tasks/$D2" ".bonsai/tasks/$D3"` 删掉了整个 `.bonsai/tasks/`（未跟踪的任务目录
  和已跟踪的归档），`echo readme > README.md` 覆盖了 README，`git worktree add` 建了一个 worktree
  和 `demo` 分支，还留下几个零散文件和一个空临时目录。恢复：三份文档从对话里恢复，README 与归档
  从 git 恢复，`task.json` 经 CLI 重建（先挪开目录，`task new`、放回文档、`advance`），会话重新
  绑定，多出的 worktree、分支、文件和临时目录都已清掉。详情见本目录下的 `incident.md`。
- `/tmp/bonsai-verify` 是待测二进制。除了第 7 项在仓库根目录跑的那一次 `update`（`.zcode/agents/`
  下的副本只能这样生成），它只在临时目录里跑；`verify.sh` 自己建临时仓库并在退出时删掉。
- `verify.sh` 在建任务之前先 `mkdir .bonsai`：`bonsai task new` 要求这个目录已存在，平时由
  `bonsai init` 建。`advance` 不需要会话 id。
- 归档提交只暂存归档目录。并行时 `.bonsai/tasks/` 下还有别的任务的未跟踪目录，`git add -A`
  会把它们一起提交——试跑验证脚本时踩到过。
- 落地后（dispatcher）：先 `go install ./cmd/bonsai`，再在仓库根目录 `bonsai update`。技能和
  子代理定义也是本仓库装着的资产，`.bonsai/assets.json` 要记下新的哈希；顺序不能反，旧二进制
  会把新文件当成已退役的资产删掉。
- 之后按 PRD 验收 12 做一次：下一个真实任务按新规范走，如实记录结果。

## Verification

每行末尾或下一行的注释是预期。在仓库根目录开始；每行各自独立，在 zsh 与 sh 下都能跑。`grep`
写全路径，因为这台机器的 shell 里它被换成了别的程序。最后一行是脚本，一条命令，不拆开。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
find internal/assets/tree -type f | sort | xargs shasum | shasum > /tmp/tree.before; go generate ./internal/assets; find internal/assets/tree -type f | sort | xargs shasum | shasum > /tmp/tree.after; cmp -s /tmp/tree.before /tmp/tree.after; echo "same=$?"   # same=0
/usr/bin/grep -c worktree AGENTS.md; /usr/bin/grep -c "branch from" AGENTS.md   # 1；0
for f in bonsai-plan bonsai-code bonsai-review bonsai-finish; do /usr/bin/grep -c worktree ".agents/skills/$f/SKILL.md"; done; /usr/bin/grep -c "staging that directory alone" .agents/skills/bonsai-finish/SKILL.md   # 2；1；1；1；1
diff -rq .agents/skills internal/assets/tree/.agents/skills > /dev/null; echo "skills=$?"   # skills=0
/usr/bin/grep -c worktree .claude/agents/bonsai-coder.md; /usr/bin/grep -c worktree .claude/agents/bonsai-reviewer.md   # 1；1
for a in bonsai-coder bonsai-reviewer; do cmp -s ".claude/agents/$a.md" ".zcode/agents/$a.md"; echo "installed-$a=$?"; done   # installed-bonsai-coder=0；installed-bonsai-reviewer=0
diff -rq .claude/agents internal/assets/tree/.claude/agents > /dev/null; echo "embedded=$?"; diff -rq .zcode/agents internal/assets/tree/.zcode/agents > /dev/null; echo "zcode-copies=$?"   # embedded=0；zcode-copies=0
/usr/bin/grep -c -- "--worktree" README.md   # 至少 1
go build -o /tmp/bonsai-verify ./cmd/bonsai   # 无输出
sh .bonsai/tasks/12-21-worktree-per-task/verify.sh /tmp/bonsai-verify   # PASS（PRD 验收 3、4、5、6、9）
git diff --name-only main -- internal/assets/harness.md .bonsai/tasks/archive   # 无输出
```

## Rollback

- 未提交时：`git checkout -- cmd internal README.md AGENTS.md .agents/skills .claude/agents .zcode/agents`，
  再删掉 `cmd/bonsai/advance_test.go`。
- 已提交后：`git revert <commit>`。旧二进制读 `task.json` 时会忽略 `worktree` 字段，旧版的技能
  也不认识它；回退时如果有一个任务正记着 worktree，它的代码在那个目录里，归档提交前要先在
  worktree 里 rebase 到 `main`。
- dogfood 装上的二进制：回退后再 `go install ./cmd/bonsai` 一次，然后 `bonsai update`。
