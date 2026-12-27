# Implement — 全项目验证做成一个项目资产

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用，文件以单个换行
结尾；其余以 `prd.md` 和 `design.md` 为准。任务的代码在 worktree 里，分支从 `main` 分出。任务
目录（本文档所在）留在主检出里，不进 worktree；bonsai 命令也只在主检出里运行。

```ref
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "bonsai-plan、agent 定义、AGENTS.md 三段文本的写法依据"}
{"ref": "docs/index.md#scope", "reason": "设计文档那条理由的边界：只收理由，不收命令和文件"}
```

每份要改的文件，动手前先核对它的 blob id 与下面写的相同；不同就停下报告。

1. **新建 `scripts/verify.sh`**：内容为下面这段，加可执行位。判据：验收 2。

   ```sh scripts/verify.sh
   #!/bin/sh
   # This script runs the checks that CI's test job runs, so the checks exist in one place.
   # CI calls this script, and the task docs name it as the first acceptance criterion.
   # A failed check does not stop the ones after it; the last line summarises all five.
   gofmt=ok; vet=ok; build=ok; test=ok; npm=ok
   echo "== gofmt =="
   out=$(gofmt -l cmd internal scripts 2>&1) || gofmt=FAIL
   if [ -n "$out" ]; then echo "$out"; gofmt=FAIL; else echo "verify.sh: gofmt ok"; fi
   echo "== go vet ./... =="
   if go vet ./...; then echo "verify.sh: go vet ok"; else vet=FAIL; echo "verify.sh: go vet FAIL"; fi
   echo "== go build ./... =="
   if go build ./...; then echo "verify.sh: go build ok"; else build=FAIL; echo "verify.sh: go build FAIL"; fi
   echo "== go test -count=1 ./... =="
   if go test -count=1 ./...; then echo "verify.sh: go test ok"; else test=FAIL; echo "verify.sh: go test FAIL"; fi
   echo "== npm tests =="
   if command -v node >/dev/null 2>&1; then
     if node --test "npm/test/*.test.mjs"; then echo "verify.sh: npm tests ok"; else npm=FAIL; echo "verify.sh: npm tests FAIL"; fi
   else
     npm='skipped (node not found)'
     echo "verify.sh: npm tests skipped, node not found"
   fi
   echo "verify.sh: gofmt $gofmt · go vet $vet · go build $build · go test $test · npm tests $npm"
   case "$gofmt $vet $build $test $npm" in
     'ok ok ok ok ok' | 'ok ok ok ok skipped (node not found)') exit 0 ;;
     *) exit 1 ;;
   esac
   ```

2. **CI 的 `test` job 只调脚本**：`.github/workflows/ci.yml`（blob `a5b034eb`）。把 `setup-go`
   那个 step 之后的全部内容，换成下面这段，缩进照旧。判据：验收 3 的前三句。

   ```yaml .github/workflows/ci.yml
         - uses: actions/setup-node@v4
           if: runner.os == 'Linux'
           with:
             node-version: 22
         - name: Verify
           shell: bash
           run: sh scripts/verify.sh
   ```

3. **bonsai-plan 加第一步，改两处措辞**：`.agents/skills/bonsai-plan/SKILL.md`（blob `26e20d6b`）。
   新的一步插在 `1. **Interview one question at a time.**` 之前，原来的 1 至 7 顺次改成 2 至 8：

   ```markdown bonsai-plan step 1
   1. **Build on the project's verification.** A task verifies its own change on top of the checks the project already has, so its acceptance criteria add only what the change brings. Look for those checks before writing the criteria.
   ```

   另外改四处措辞，都是整段替换。前三处在步骤里；第四处在文件末尾“process line”一节，
   那里按编号提到写 `design.md` 的步骤，编号要跟着改：

   - 第 2 步：`acceptance criteria — each a command with the result it must print,` → `acceptance criteria — the project's verification first, where the project has one, then each a command with the result it must print,`
   - 第 4 步：`a **Verification** section holding the commands that keep the project as a whole true — build, tests, format, generated files — and ending with a line` → `a **Verification** section holding this task's own multi-step probes, each of which must work on its own in a fresh shell, and ending with a line`
   - 第 4 步：`of \`prd.md\`;` → `of \`prd.md\`; the project's checks are not repeated here;`
   - process line 一节：`plus \`+ design.md\` when step 2 writes one.` → `plus \`+ design.md\` when step 3 writes one.`

   判据：验收 4。

4. **coder 定义**：`.claude/agents/bonsai-coder.md`（blob `73b58748`）。在
   `- The task directory is read-only:` 那一条之前插入一行。判据：验收 5 的 coder 部分。

   ```markdown .claude/agents/bonsai-coder.md
   - Before you return, run the project's verification, which is the command that checks the whole project, and it must pass. If the project has no such command, the `implement.md` Verification commands and the acceptance criteria must pass instead. If the verification fails in a file that this task did not change, do not repair that file. Report the file and the failing check in your return.
   ```

5. **reviewer 定义**：`.claude/agents/bonsai-reviewer.md`（blob `c715bc32`）。两处。判据：验收 5 的 reviewer 部分。
   `- Run the \`implement.md\` Verification commands; they must pass before you return.` 整行换成：

   ```markdown .claude/agents/bonsai-reviewer.md
   - Before you return, run the project's verification, which is the command that checks the whole project, and run the `implement.md` Verification commands. Both must pass. If the project has no such command, the Verification commands and the acceptance criteria must pass instead. If the verification fails in a file that this task did not change, do not repair that file. Report the file and the failing check in your return.
   ```
   这条定义的 description 里 `proves the result with the Verification commands` 改成
   `proves the result with the project's verification and the Verification commands`。

6. **`AGENTS.md`**：blob `590996f0`。在 `- Match the surrounding code style; comment density follows the code, not a template.` 之后插入一行。判据：验收 6。

   ```markdown AGENTS.md
   - `sh scripts/verify.sh` runs the checks for the whole project, and CI runs the same script. Run it before you say a change is done.
   ```

7. **设计文档**：`docs/design-decisions.md`（blob `bb7ae5f8`）。按 `docs/index.md` 的规矩，
   新增的这一行要先给用户逐行看，得到同意才写进去。在
   `- \`design.md\` only at a boundary.` 那一条之后插入一行。判据：验收 7。

   ```markdown docs/design-decisions.md
   - The checks that apply to the whole project are in one command, not in the task docs. When every task wrote them out again, the copies differed in wording and fell behind CI. Now the command is written once and `AGENTS.md` names it, so CI and every task run the same checks, and a task's docs list only the checks for that task.
   ```

8. **`go generate ./internal/assets`**，让发出去的副本跟上根目录的正本。判据：验收 1 的那一行通过，其中含 `go test`（`sync_test.go` 守着嵌入副本不漂移）。

## Verification

每条都能在新的 shell 里独立执行，所以每条都自己进入 worktree。本任务自己的探针；全项目的
命令在 `scripts/verify.sh`，见验收标准第 1 条。

- 逐条运行 `prd.md` 的验收标准 1–9。
- `cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && git status --short` —— 只有任务目录之外的、计划内的改动；`.zcode`、`.opencode`、`.codex`、`.minimax` 下没有未跟踪或修改的文件。

## Rollback

- 没有格式变化：`task.json`、绑定记录、任何配置都不动，回退不需要迁移。
- 落地前：丢弃 worktree 里的全部改动，`git -C /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset reset --hard main`，再删掉新建的 `scripts/verify.sh`。
- 落地后：在主检出的 `main` 上 `git revert` 那个功能提交（归档提交不动）。落地后若已跑过 `bonsai update`，再跑一次，它会把安装副本改回 `main` 上提交的版本。二进制没有变化，不需要重装。

## Dispatcher notes（subagent 不执行）

- 本任务按改动前的规矩写文档：Verification 段照旧在。验收标准第 1 条已经是改动后的写法。
- 任务目录里的三个脚本给主会话和文档评审用，coder 不必跑：`scripts/dry-run.sh` 把下面的逐字块应用到一份
  临时克隆上并逐条打印验收 1 至 9 的结果，推进到 coding 之前跑一次，改过本文之后再跑；
  `scripts/run-verify.sh` 是验收 1 的命令；`scripts/scratch-fail.sh` 是验收 2 的命令。
- 派 coder 和 reviewer 时写明：代码在 worktree 里，任务文档和 bonsai 命令在主检出里；
  `scripts/verify.sh` 是本任务做出来的东西，不是已有的。
- 主检出里 `.zcode/agents/` 三个文件有没提交的模型档位改动。推进到 coding 之前用
  `git stash push -- .zcode/agents` 收起来；落地、`bonsai update`、提交安装副本之后
  `git stash pop` 恢复。本任务的 worktree 从 `main` 切出，那里本来就没有这些改动。
- 落地后先在主检出跑一次 `bonsai update`，把新的 agent 定义和 skill 装进 `.zcode/` 等目录，
  提交安装副本；再恢复 stash。顺序反了，update 会把那三个文件当成本地改过而报冲突。
- 第 7 项按 `docs/index.md` 的规矩要逐行给用户看；用户改了哪一行就改这里的文本，再往下做。
- 落地后看 GitHub 上 `test` 的三个 job（验收 10）：有红的如实记在这里，报给用户，不在本任务里绕。
- 落地前 `main` 前进了，先在 worktree 里 `git rebase main`。二进制没有变化，落地后不需要重装。
- 2026-12-27，coding：coder 两轮。第一轮完成八项，报告了 bonsai-plan 末尾“process line”一节里按编号引用步骤的
  一句（“when step 2 writes one”）在新编号下指错，清单没覆盖，它按规矩没动。清单第 3 项补了第四处替换、
  验收 4 补了计数，第二轮 coder 只补这一处并重新生成副本。
- 2026-12-27，编码后的暂停：验收 1 至 9 由主会话在 worktree 里重跑，全部成立；整份 diff 读过，改动只在计划
  内的六个文件、新脚本和生成副本。用户的话是“提交 dispatch”：提交 `dcb2e3d`（18 个文件，+69 −38，含生成副本），
  评审等级按 Process 行派 reviewer。
- 2026-12-27，reviewing：reviewer 派了三次。前两次在只读阶段因模型端“模型繁忙”中断，什么都没改（worktree 干净、
  HEAD 仍是 `dcb2e3d`）。第二次中断前在多种 shell 下试了脚本，这一项由主会话补做：`verify.sh` 在 sh、bash、dash、
  ksh 和 `bash --posix` 下，通过与失败两条路径的退出码和汇总行一致。第三次完整跑完：`implement.md` 八项与验收
  1 至 9 全部成立，逐字文本与预写的一致，重新 `go generate` 后无漂移，没有要修的东西，worktree 未动。
  reviewer 另做的探针：gofmt、vet、go test、npm 四样同时失败时五段照跑、退出 1；缺 `scripts/` 目录时报 gofmt FAIL。
  它提醒落地后看 macOS 和 Windows 两个 job：`setup-node` 仍只在 Linux 装，那两个 job 用镜像自带的 node。查了
  runner-images 的软件表：macOS 15 是 22.23.2，Ubuntu 24 是 22.23.5，Windows 2022 是 22.24.0，带引号的
  `node --test "npm/test/*.test.mjs"` 要 node 21 起才由 node 自己展开通配符，三个都满足。
  一处外观上的不一致它没改（脚本由本文逐字定死）：gofmt 非 0 退出且一个字不打印时，单条那行写 ok、汇总写 FAIL、
  退出 1；真实的 gofmt 失败时总会往 stderr 写，所以碰不到。
- 2026-12-27，finishing：用户确认归档。归档后本目录在 `.bonsai/tasks/archive/2026-12/12-26-verification-asset/`，
  `prd.md` 验收 1 和 2 的命令里写的是归档前的路径，重跑时把路径里的 `tasks/` 换成 `tasks/archive/2026-12/`；
  两个脚本本身不依赖位置，只以仓库根为参数。
