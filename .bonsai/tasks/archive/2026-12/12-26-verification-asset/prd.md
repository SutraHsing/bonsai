Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch

# PRD — 全项目验证做成一个项目资产，规划在它之上写任务自己的检查

## Goal

项目里有一条命令，跑完它就说明整个项目在本机上还成立。CI 调同一条命令，所以全项目的检查只定义一次。
规划在读过它之后才写验收标准：本任务自己的检查写在它之上，不重抄它已经覆盖的。coder 和 reviewer 跑它。没有命名这条命令的项目，验收标准只写本任务自己的检查。

现状：

- 全项目的检查写在每个任务 `implement.md` 的 Verification 段里。开任务时量过：34 个归档任务都有这一段，33 个重抄了构建、vet、测试、格式四条，至少四种写法。
- 副本落后过一次：CI 从 2026-12-24 起检查 `scripts` 目录的格式，任务里的命令只有当天两个跟上。
- CI 的 `test` job 分五步跑这些检查。它和任务里的副本是两份定义。
- `AGENTS.md` 没说全项目验证命令是什么。coder 定义里没有跑验证的规则。reviewer 定义跑的是 `implement.md` 的 Verification 命令。

| 位置 | 现状 | 改后 |
|---|---|---|
| 全项目检查的定义 | CI 的五个 step，加每个任务里的重抄 | `scripts/verify.sh`。本地、CI、任务文档都调它 |
| 规划 | 不知道有这样一条命令 | bonsai-plan 的第一步：任务的验证建立在项目已有的检查之上，只记录增量 |
| `prd.md` 验收标准 | 只有本任务自己的检查 | 有命名命令的项目里，第一条是项目验证，后面是本任务自己的检查 |
| `implement.md` 的 Verification 段 | 全项目命令、探针、指向验收标准的那一句 | 不再有任何全项目命令；只剩探针和那一句 |
| coder | 没有跑验证的规则 | 返回之前跑项目验证；没有命名的命令就只跑验收标准和 Verification 命令 |
| reviewer | 跑 Verification 命令 | 跑项目验证和 Verification 命令；没有命名的命令就只跑验收标准和 Verification 命令 |
| `AGENTS.md` | 没提 | Conventions 里一句，写明验证命令 |

```ref
{"ref": ".github/workflows/ci.yml", "reason": "test job 现在的五步，就是资产的范围"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md#steps", "reason": "第 1 步写 prd.md，第 3 步定义 Verification 段；两处都要改"}
{"ref": ".claude/agents/bonsai-coder.md#rules", "reason": "coder 定义的规范来源；.zcode/agents 下是安装副本，不手改"}
{"ref": ".claude/agents/bonsai-reviewer.md#rules", "reason": "跑 Verification 命令的那一条在这里改"}
{"ref": "internal/assets/assets.go", "reason": "发出去的技能和 agent 定义从仓库根同步进资产树，改完要 go generate"}
{"ref": "AGENTS.md#conventions", "reason": "worktree 的约定写在 Conventions 里，验证命令那一句放同一处"}
{"ref": "docs/design-decisions.md#why-these-task-artifacts-and-which-are-optional", "reason": "“全项目检查不放进任务文档”的理由记在这里"}
```

### 已定的做法

访谈里定下的，不再默认：

- **形态**：一个 shell 脚本 `scripts/verify.sh`，用 `sh scripts/verify.sh` 跑。仓库里的脚本本来都是 Go 程序，那是因为它们有流程逻辑要测；这个只按顺序跑五条命令，shell 就是合适的大小。CI 的 Windows runner 写明 `shell: bash` 就能调它。
- **范围**：CI `test` 现在跑的五样，不多不少——gofmt 检查 `cmd internal scripts`、`go vet ./...`、`go build ./...`、`go test -count=1 ./...`、npm 包的测试。归档任务里反复出现的“`go generate` 之后资产树无漂移”，`internal/assets` 的 `sync_test.go` 已经在测，`go test` 覆盖了它，不单列。
- **node**：机器上有 node 就跑 npm 包的测试；没有就跳过，并在汇总里写明。
- **输出**：每样检查前打一行标题，全部跑完打一行汇总；有任何失败就以非 0 退出。失败的后面照跑，所以一次能看到所有失败的检查。
- **CI**：`test` job 的五个 step 换成一个，只调脚本，三种系统都调。npm 包的测试因此从只在 Linux 跑变成三种系统都跑。
- **资产引用的位置**：有命名命令的项目里，`prd.md` 验收标准的第一条。理由是它让 `prd.md` 一份就带上全项目检查，reviewer 也本来就逐条核对验收标准。
- **规划只读不跑**：规划时知道它覆盖了什么；不跑。资产由 coder 和 reviewer 在 worktree 里跑；派了文档评审时，它本来就会在写代码之前跑一遍能跑的标准。
- **兜底**：coder 或 reviewer 跑资产时，发现失败落在本任务没改过的文件上，报给用户决定，不在本任务里顺手修。
- **没有命名验证命令的项目**：验收标准只写本任务自己的检查；coder 和 reviewer 只跑 Verification 命令和验收标准。
- **发出去的文字不指向 `AGENTS.md`**：bonsai-plan 的第一步和两个 agent 定义只说“项目已有的验证”“验证命令”，不说它在哪。`AGENTS.md` 每个会话都加载是我们项目的机制，别的项目不一定这样：命令可能在 Makefile、CI 配置里，或者没写下来。要留意项目已有的验证，至于是什么机制交给 agent 自己看。`AGENTS.md` 里那一句照写，它是我们项目自己的事实。
- **README 不改**：读它的人是来用 Bonsai 的，不是来改它的；原因和做法记在 `docs/design-decisions.md`。
- **`AGENTS.md` 那一句不复述脚本跑哪五样**：写它跑整个项目的检查、CI 跑同一个脚本；具体内容看脚本。

本任务自己按改动前的规矩写文档：`implement.md` 仍带 Verification 段。它的第一条验收标准已经按改动后的写法写，指向本任务做出来的脚本。

## Non-goals

- 不改 CLI：`cmd/` 和 `internal/task/` 不动，规划门槛不查验收标准的第一条。
- 不改 bonsai-start、bonsai-code、bonsai-review、bonsai-finish 四个 skill，不改 bonsai-doc-reviewer 的定义。
- 不改 `implement.md` 的其余结构，不开“只写 `prd.md`”那一档。那是后一个任务的事。
- `bonsai init` 不往新项目的 `AGENTS.md` 里预置验证命令；别的项目的 `AGENTS.md` 不在本任务范围。
- 不改 `.github/workflows/release.yml`。
- 不改 README。
- 不改 `.agents/skills/writing-for-users/SKILL.md`。它该补一句“原因和设计归 `docs/`，不归 README”，另开一个小任务做。
- 不手改仓库根的安装副本：`.zcode/`、`.opencode/`、`.codex/`、`.minimax/` 下的文件。它们在落地之后由 `bonsai update` 重新安装。
- `.zcode/agents/` 三个文件里没提交的模型档位改动不属于本任务：不进本任务的 diff，不随本任务提交。
- 不用 Go 程序，不用 `act`，不在输出里加 GitHub 专用的分组标记。

## Acceptance criteria

命令都在本任务的 worktree 里运行：`/Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset`。比较改动的基线取分支与 `main` 的分叉点，所以 `main` 在任务期间前进也不影响这几条。任务目录里的脚本在主检出里，用绝对路径调用。

1. 资产通过：`sh /Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-26-verification-asset/scripts/run-verify.sh /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset` —— 恰好打印两行：`exit 0`；`verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok`（本机有 node）。改过发出去的技能和 agent 定义之后要先 `go generate ./internal/assets`，这一条才过得了。
2. 失败照报、后面照跑、退出非 0，没有 node 时写明跳过：`sh /Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-26-verification-asset/scripts/scratch-fail.sh /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset` —— 恰好打印三行：`exit 1`；`verify.sh: gofmt FAIL · go vet ok · go build ok · go test ok · npm tests skipped (node not found)`；`headings: 5`。脚本在一个临时目录里建一个模块，形状照真实仓库：`cmd`、`internal`、`scripts` 三个目录都在，只有一个没格式化的 Go 文件；拷一份 `scripts/verify.sh` 进去，用不含 node 的 PATH 跑它。
3. CI 只调脚本：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && grep -nE 'run:|shell:' .github/workflows/ci.yml` —— `test` job 下恰好一个 `run:`，那一行是 `run: sh scripts/verify.sh`，它上面一行是 `shell: bash`；`grep -nE 'go (vet|build|test)|gofmt|node --test' .github/workflows/ci.yml` 没有输出；`git diff "$(git merge-base main HEAD)" -- .github/workflows/release.yml` 没有输出。
4. bonsai-plan，在 worktree 里：`grep -c 'build, tests, format, generated files' .agents/skills/bonsai-plan/SKILL.md` 打印 `0`；`grep -nE '^[0-9]\. \*\*' .agents/skills/bonsai-plan/SKILL.md | cut -c1-50` 恰好八行，第一行以 `1. **Build on the project's verification.**` 开头，最后一步编号是 8；`grep -c "verifies its own change on top of the checks the project already has" .agents/skills/bonsai-plan/SKILL.md` 打印 `1`；`grep -c "Look for those checks before writing the criteria" .agents/skills/bonsai-plan/SKILL.md` 打印 `1`；`grep -c "where the project has one" .agents/skills/bonsai-plan/SKILL.md` 打印 `1`；`grep -c 'must work on its own in a fresh shell' .agents/skills/bonsai-plan/SKILL.md` 打印 `1`；`grep -c "the project's checks are not repeated here" .agents/skills/bonsai-plan/SKILL.md` 打印 `1`；`grep -c 'when step 3 writes one' .agents/skills/bonsai-plan/SKILL.md` 打印 `1`，`grep -c 'when step 2 writes one' .agents/skills/bonsai-plan/SKILL.md` 打印 `0`。文字与 `implement.md` 里预写的逐字一致。
5. coder 与 reviewer 定义：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && grep -c "run the project's verification" .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md` —— 两个文件各打印 `bonsai-coder.md:1`、`bonsai-reviewer.md:1`；`grep -c 'do not repair that file' .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md` 两个文件各打印 `1`；`grep -c 'If the project has no such command' .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md` 两个文件各打印 `1`；`git diff "$(git merge-base main HEAD)" -- .agents/skills/bonsai-plan/SKILL.md .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md | grep '^+' | grep -c 'AGENTS.md'` 打印 `0`，即新增的行里没有一处把 `AGENTS.md` 当作验证命令的出处；`grep -c "proves the result with the project's verification" .claude/agents/bonsai-reviewer.md` 打印 `1`；`grep -c 'Run the .implement.md. Verification commands;' .claude/agents/bonsai-reviewer.md` 打印 `0`。文字与 `implement.md` 里预写的逐字一致。
6. `AGENTS.md`：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && git diff "$(git merge-base main HEAD)" --numstat -- AGENTS.md` —— `1	0	AGENTS.md`；`grep -n 'scripts/verify.sh' AGENTS.md` 打印 Conventions 里那一句，那一行包含 'runs the checks for the whole project'。harness block 不动。
7. 设计文档，在 worktree 里：`git diff "$(git merge-base main HEAD)" --numstat -- docs/design-decisions.md` 打印 `1	0	docs/design-decisions.md`；`git diff "$(git merge-base main HEAD)" -- docs/index.md` 没有输出；`git diff "$(git merge-base main HEAD)" -- README.md` 没有输出。
8. 安装副本没有手改：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && git status --short -- .zcode .opencode .codex .minimax` 没有输出。
9. 范围：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-26-verification-asset && git diff --name-only "$(git merge-base main HEAD)" -- cmd internal/task .agents/skills/bonsai-start .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish .agents/skills/bonsai-release .claude/agents/bonsai-doc-reviewer.md` 没有输出。
10. 落地之后看 GitHub 上 `test` 的三个 job。有红的，如实记进 `implement.md` 的 Dispatcher notes，报给用户，不在本任务里绕。

来源：做法和理由出自本机的研究任务 `12-26-long-term-value`（不入仓库），第 5 节与第 9 节“要改什么”第 5 条。
