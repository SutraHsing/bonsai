# Implement — hook 的非预期错误：退出 0，错误那一行报给 agent

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用；其余行为以
prd.md 为准。任务的代码在 worktree 里，分支从 `main` 分出。任务目录（本文档所在）留在
主检出里，不进 worktree；bonsai 命令也只在主检出里运行。

1. **错误那一行的格式**：`internal/task/session.go` 加一个导出函数 `HookErrorLine`，放在
   `SessionLine` 之后：
   {"ref": "internal/task/session.go#Store.SessionLine", "reason": "三种正常行的格式在这里，错误行挨着它"}
   ```go
   // HookErrorLine renders the line the SessionStart hook injects when the store
   // would not give it its line — the error as the CLI reports it, and the one
   // thing left to do with it:
   //
   //	[bonsai] hook error: <error> · tell the user
   //
   // It takes the line's place on stdout, since stdout is what a harness reads
   // back from a hook that exits 0. The error text is not reworded: it is what
   // the other commands report too.
   func HookErrorLine(err error) string {
   	return fmt.Sprintf("[bonsai] hook error: %v · tell the user", err)
   }
   ```
   测试放 `internal/task/session_test.go`：`TestHookErrorLine`，用
   `errors.New("parse .bonsai/tasks/x/task.json: boom")` 断言返回值整行等于
   `[bonsai] hook error: parse .bonsai/tasks/x/task.json: boom · tell the user`。
   判据：`go test ./internal/task -run TestHookErrorLine -v` PASS。

2. **hook 出错时走 stdout**：`cmd/bonsai/main.go` 的 `runSessionStartHook`。`SessionLine` 返回
   错误时不再 `return hookFailed(err)`，改成 `line = task.HookErrorLine(err)`，然后和正常那一行
   走同一段输出：`line == ""` 才静默，否则编码到 stdout。`hookFailed` 只剩 `Encode` 失败那一处
   调用，函数体不动。两处注释换成下面的文字：
   {"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "出错的分支"}
   - `runSessionStartHook` 注释的第一段，从 `// runSessionStartHook prints` 到
     `// non-zero, through the regular path.`：
     ```go
     // runSessionStartHook prints the one line naming the session's task — or
     // nothing. A hook must never make a session start worse: outside a bonsai
     // project, without a session id, or with nothing to say, it is silent and
     // exits 0. An unexpected error exits 0 as well and is reported on stdout in
     // place of the line, for the agent to pass on: stdout is what the harness
     // reads back from a hook that exits 0 — ZCode, for one, sends that hook's
     // stderr nowhere. Only a usage error, a person typing in a terminal, exits
     // non-zero, through the regular path.
     ```
     第二段（会话 id 的来源）不动。
   - `hookFailed` 的注释：
     ```go
     // hookFailed reports a failure to write the hook's output on stderr, for
     // whoever goes looking, and swallows it so the hook still exits 0 — the one
     // error stdout cannot carry.
     ```
   判据：`go build ./... && go vet ./...` 通过。

3. **测试翻转**：`cmd/bonsai/hook_test.go` 的 `TestHookSessionStartInternalError` 改用
   `hookLine(t, hookInput)`，断言三点：返回 nil；stderr 为空；那一行以 `[bonsai] hook error: `
   开头、含 `task.json`、以 ` · tell the user` 结尾（`hookLine` 已经校验过 stdout 是 hook 的
   JSON、`hookEventName` 为 `SessionStart`）。测试上方的注释同步改成“错误在 stdout 上、stderr
   为空”。不再断言“恰好一行”：旧测试钉的是 stderr 上的那一行，现在 stderr 为空；错误文字
   原样注入、不折行也不截断，这是有意的，不要补回这条断言。其余断言静默的测试（不在项目里、
   没有会话 id、没有任务、任务已结束）不动。
   {"ref": "cmd/bonsai/hook_test.go#hookLine", "reason": "解析 stdout 的测试辅助函数"}
   判据：`go test ./cmd/bonsai -run 'Hook|Bind' -v` 全部 PASS。

4. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Verification

每条都能在新的 shell 里独立执行，所以每条都自己进入 worktree。比较改动的基线取分支与
`main` 的分叉点，所以 `main` 在任务期间前进也不影响这几条。

- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && go build ./... && go vet ./... && go test -count=1 ./...` —— 通过，没有 FAIL。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && go test -count=1 -run TestHookSessionStartInternalError -v ./cmd/bonsai` —— PASS。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && go test -count=1 -run TestHookErrorLine -v ./internal/task` —— PASS。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && gofmt -l cmd internal` —— 没有输出。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && git diff --name-only "$(git merge-base main HEAD)"` —— 恰好四行：`cmd/bonsai/hook_test.go`、`cmd/bonsai/main.go`、`internal/task/session.go`、`internal/task/session_test.go`。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && git diff "$(git merge-base main HEAD)" -- .zcode internal/assets AGENTS.md README.md` —— 没有输出。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context && git diff --name-only "$(git merge-base main HEAD)" -- .bonsai/tasks/archive` —— 没有输出。

## Rollback

- 没有落盘格式变化：`task.json`、绑定记录、`.zcode/config.json` 都不动，回退不需要迁移任何东西。
- 落地前：丢弃 worktree 里的改动即可，`git -C /Users/sutra/dev/ai/go/bonsai-worktrees/12-21-hook-error-context checkout main -- cmd/bonsai internal/task`。
- 落地后：在主检出的 `main` 上 `git revert` 那个功能提交（归档提交不动），再
  `go install ./cmd/bonsai` 重装 PATH 上的二进制。

## Dispatcher notes（subagent 不执行）

- 这是“每个任务一个 worktree”落地后第一个这样跑的任务（12-21-worktree-per-task 的验收 12）。
  哪里顺、哪里卡，如实记在这里。
- 派发 coder 和 reviewer 时写明：代码在 worktree 里，任务文档和 bonsai 命令在主检出里。
- 落地前 `main` 前进了（比如 `12-21-claude-code-hooks` 先落地），按落地做法先在 worktree 里
  `git rebase main` 再合并。Verification 不依赖这一点。
- 落地后重装二进制：`cd /Users/sutra/dev/ai/go/bonsai && go install ./cmd/bonsai`。
- prd.md 验收 6：真实会话里出现这一行而 agent 没有转告用户时，记在这里。
- 2026-12-21，按 worktree 方式跑的记录：
  - 规划阶段的文档评审子代理在 worktree 里应用过一遍改动并自行还原，事后核对干净。
  - coder 在 worktree 里改了四个文件、未提交；每条命令带绝对路径单独执行，没有出问题，
    也没有碰 worktree 以外的任何东西。
  - 编码后我在临时目录里用 worktree 编出的二进制跑了一次真实进程：坏存储 → 退出 0、
    stderr 0 字节、那一行正确；修好后 → 正常行；用法错误 → 退出 1、stdout 为空。
  - coder 注意到 `rootUsage` 里 `hook` 那一行仍写“one line naming the session task, or
    silence”，清单没要求改，它没动。
- 2026-12-21，编码 → 评审：用户确认提交 `a0ebba1`（四个文件，+40 −12），并决定不派 reviewer——
  改动只有一个分支、几段注释和两个测试。所以评审阶段没有评审意见。替它做的自查：逐行读了
  diff；在提交上重跑 build、vet、全部测试、gofmt，全部通过；上面的真实进程检查就是在这次改动
  上做的；规划阶段的文档评审子代理也应用过一遍同样的改动。`rootUsage` 那一行用法说明：我
  建议保持原样，用户没有要求改，按原样提交。
- 2026-12-21，收尾：用户的话是“继续。并且完成收尾”——推进经过 reviewing 到 finishing，不派
  reviewer；归档提交做在主检出的 `main` 上，只暂存归档目录；worktree 里 `git rebase main` 之后
  快进合并；删掉 worktree 和分支；重装 PATH 上的二进制。推送没有要求，不做。预检时
  `main` 与远端一致，另一个任务 `12-21-claude-code-hooks` 也在自己的 worktree 里，同样从
  `8017a2b` 切出，后落地的那个要先 rebase。
