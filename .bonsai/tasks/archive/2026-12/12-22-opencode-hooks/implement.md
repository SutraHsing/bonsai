# Implement — OpenCode Hooks：用 OpenCode 插件承载 SessionStart hook

按顺序逐项完成；每项的完成判据成立才算完成。逐字文本都在 design.md；其余行为以 design.md 与 prd.md
为准。任务 worktree 在 `../bonsai-worktrees/12-22-opencode-hooks`（分支 `opencode-hooks`，从 `main` 切出）：
所有代码修改都在该 worktree 里；任务文档在主 checkout，只读。验收标准指 `prd.md` 的 “Acceptance
criteria”，`OK <n>` 指其验收脚本各节的结尾输出。

1. **插件正本与资产管线**：新建 `.opencode/plugins/bonsai.js`，内容逐字取 design.md 第 3 节。
   `internal/assets/assets.go`：`SyncedDirs` 加 `.opencode/plugins`；加 design.md 第 5 节的 `OpenCodePlugin`
   常量（连同注释）；包注释里正本目录那句加上 `.opencode/plugins/`。`internal/assets/init.go` 的 `Init`
   注释按 design.md 第 6 节补一句。`internal/assets/platforms.go` 不改（`PlatformOf` 已按 `.opencode/`
   前缀归类）。运行 `go generate ./internal/assets` 同步嵌入副本。按 design.md 第 6 节改现有断言与注释：
   `internal/assets/init_test.go`（落地时 main 上是 22 → 23、16 → 17；两处清单加
   `.opencode/plugins/bonsai.js`，两处注释跟着改）、`cmd/bonsai/main_test.go`（22 → 23，清单同理）。
   ```ref
   {"ref": "internal/assets/assets.go#SyncedDirs", "reason": "正本目录列表"}
   {"ref": "internal/assets/init.go#Init", "reason": "注释补充的位置"}
   {"ref": "internal/assets/platforms.go#PlatformOf", "reason": "已按前缀归类，确认不需要改"}
   {"ref": "internal/assets/sync/main.go", "reason": "go generate 的实现"}
   {"ref": "internal/assets/init_test.go", "reason": "文件数、清单与注释"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "文件数与清单的断言"}
   ```
   判据：验收脚本 `OK 2` 里 `cmp -s .opencode/plugins/bonsai.js "$R/.opencode/plugins/bonsai.js"` 与清单
   两行成立（可单独跑该节）；Verification 第 3 行（`go generate` 幂等）成立；
   `go test ./internal/assets ./cmd/bonsai -count=1` 全部 PASS。

2. **插件契约测试**：新建 `internal/assets/testdata/opencode-plugin/harness.mjs`（design.md 第 4 节：假的
   `bonsai` 脚本逐字采用，场景表逐行实现）与 `internal/assets/plugin_test.go`：`TestOpenCodePluginContract`
   按场景表建子测试，每个子测试把嵌入的插件（`FS()` 里的 `OpenCodePlugin`）写到
   `<临时目录>/project/.opencode/plugins/bonsai.js` 后运行 `node harness.mjs <该文件> <临时目录> <场景>`，
   非 0 退出即失败并附上输出；harness 以 3 退出（node 没有 `module.registerHooks`，低于 22.15）、
   `exec.LookPath("node")` 失败、或 `runtime.GOOS == "windows"` 时 Skip。
   `TestOpenCodePluginSource` 静态读嵌入的插件，守住 design.md 第 4 节末段的四件事：id；命令的两段——
   期望值由 `assets.HookCommand` 按空格拆出来拼成 `"bonsai", ["hook", "session-start"]`，不在测试里另写；
   stdin 的键 `session_id`；design.md 第 3 节 `OTHER_HARNESS_ENV` 的八个名字各以带引号的 `"名字"` 出现
   （测试里列这八个名字，注释说明它们是 `task.SessionIdentity` 与 hook 取项目根时读的其它 harness 变量）。
   ```ref
   {"ref": "internal/assets/sync_test.go", "reason": "读嵌入文件做断言的写法"}
   {"ref": "internal/assets/assets.go#HookCommand", "reason": "命令两段的出处"}
   {"ref": "internal/task/session.go#SessionIdentity", "reason": "其它 harness 变量的出处，测试里逐个列出"}
   {"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "锚点变量的出处"}
   ```
   判据：验收标准 6——`go test ./internal/assets -run 'TestOpenCodePlugin' -v` 通过，
   `grep -c -- '--- PASS: TestOpenCodePluginContract/'` 输出 14（本机不出现 SKIP）。

3. **会话身份、前缀与候选名**：`internal/task/session.go` 按 design.md 第 5 节的表与第 7 节改
   `SessionIdentity`（`OPENCODE` 分支排在最前，平台常量 `platformOpenCode = "opencode"`，判定表与表前
   的说明照 design.md 第 5 节）、`bindingNames`（候选名末尾加 `opencode-<id>.json`，注释同步）。
   `internal/task/session_test.go` 补：`OPENCODE` 身份（id、平台）；`OPENCODE` 压过 `CLAUDECODE`、MCode
   标志、`ZCODE_SESSION_ID`；`OPENCODE` 空串按没设算；`OPENCODE=1` 无 id 或 id 不在白名单时来源作废
   （id、平台都空，不回落）；`TestBindingNames` 与 `TestLookupBindingNames` 加上 opencode 的行（含
   “无前缀记录被 opencode 读到”“opencode 的记录被无前缀读到”）。
   ```ref
   {"ref": "internal/task/session.go#SessionIdentity", "reason": "身份判定"}
   {"ref": "internal/task/session.go#bindingNames", "reason": "候选名"}
   {"ref": "internal/task/session_test.go", "reason": "现有用例的写法"}
   ```
   判据：`go test ./internal/task -run 'Session|Bind|LookupBinding|BindingNames' -v` 全部 PASS，覆盖上面
   列的每一项；验收脚本 `OK 4`、`OK 5` 成立。

4. **CLI：提示行、注释与测试**：`cmd/bonsai/main.go`：加 design.md 第 5 节的提示行常量；一个小函数判断
   本次写入的文件（`res.Files`）里有没有 `assets.OpenCodePlugin`；`runInitWith` 与 `runUpdate` 在信任提示
   的循环之后、`Restart the session`（init）或冲突汇总（update）之前，成立时打印提示行。
   `runSessionStartHook` 取项目根那段注释按 design.md 第 7 节补一句。`cmd/bonsai/hook_test.go`：
   `sessionVars` 加 `OPENCODE`、`OPENCODE_SESSION_ID`（注释同步：go test 在 OpenCode 会话里会继承它们）；
   新增 `TestBindOpenCodePrefixedRecord`（`OPENCODE=1`、`OPENCODE_SESSION_ID=ses_a` 下 `bind demo` 打印
   `<目录> -> session ses_a`、记录是 `opencode-ses_a.json`、没有无前缀文件；同时带着 `CLAUDECODE=1`、
   `CLAUDE_CODE_SESSION_ID=sess_c` 时结果相同）、`TestHookSessionStartOpenCode`（同一环境下 stdin 给
   `ses_a` 输出绑定那一行的信封；只剩无前缀的 `ses_a.json` 时输出相同）、
   `TestRunInitOpenCodeHookLine`（`--platform opencode` 恰好一行、在 `Restart the session` 之前；
   `--platform all` 恰好一行且在 claude、zcode、mcode 的信任行之后；`--platform codex` 没有）、
   `TestRunUpdateOpenCodeHookLine`（干净 update 没有；手删后冲突的那次没有、最后一行是冲突汇总；
   `--force` 补回的那次有；`--platform codex` 摘除的那次没有；只选 codex 的安装上
   `--platform opencode` 新装的那次有；清单里有 `opencode` 而没有插件条目的旧安装上 `bonsai update`
   新装的那次有——后两个子测试都断言插件文件已写入、清单多出该条目）。
   ```ref
   {"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 输出"}
   {"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 输出"}
   {"ref": "cmd/bonsai/main.go#hookTrustLine", "reason": "提示行打印位置的参照"}
   {"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "注释补充的位置"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "sessionVars 与现有测试"}
   ```
   判据：`go test ./cmd/bonsai -count=1` 全部 PASS，覆盖上面列的每一项；验收标准 10
   （`go test ./cmd/bonsai -run 'TestRunUpdateOpenCodeHookLine' -v`）；验收脚本 `OK 2`、`OK 3` 的
   `grep -qF "$NOTE"` 各处成立。

5. **README**：Install 一节按 design.md 第 5 节插入逐字文本。
   ```ref
   {"ref": "README.md", "reason": "Install 一节"}
   ```
   判据：验收脚本 `OK 8`。

6. **全套验证**：逐条跑完 Verification，再逐条核对验收标准 1–10，结果记入最终汇报。

## Verification

在任务 worktree 根目录开始；前五行各自独立。第 4 行与 `TestOpenCodePluginContract` 需要 Node 22.15 以上
（`module.registerHooks`）；本机是 v26。

```sh
go build ./... && go vet ./... && go test -count=1 ./...   # 全部通过
test -z "$(gofmt -l cmd internal)"   # 无输出
go generate ./internal/assets && git diff --exit-code -- internal/assets/tree internal/assets/harness.md   # 无输出
node --check .opencode/plugins/bonsai.js && node --check internal/assets/testdata/opencode-plugin/harness.mjs   # 退出 0
git diff --name-only "$(git merge-base main HEAD)" -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive .agents/skills   # 无输出
```

再逐条运行 `prd.md` 的验收标准：条目 1 是上面五行加 `TestOpenCodePluginContract` 的 14 行 PASS；条目
2–5、7、8、9 是 `prd.md` 的验收脚本（依次打印 `OK 2` … `OK 9`）；条目 6 是
`go test ./internal/assets -run 'TestOpenCodePlugin' -v`；条目 10 是
`go test ./cmd/bonsai -run 'TestRunUpdateOpenCodeHookLine' -v`。

## Rollback

- 未提交时：`git checkout -- cmd internal README.md`；删掉 `.opencode/`、
  `internal/assets/testdata/opencode-plugin/`、新建的 `internal/assets/plugin_test.go`；重跑
  `go generate ./internal/assets`。
- 已提交后：`git revert <commit>`；已经装了插件的项目，用旧二进制跑 `bonsai update` 会把
  `.opencode/plugins/bonsai.js` 当作已退役的资产摘掉，或在 `plugins` 里加 `"-bonsai.session-start"` 关掉。
- 探针：验收脚本只在 `mktemp -d` 出来的目录里写东西；条目 7 留下的三个 `--archived` 会话在 OpenCode
  的归档会话里，不影响仓库（会话 id 每次运行不同）。

## Dispatcher notes（subagent 不执行）

- 关卡：这个任务的各道关卡（PRD 确认、批准开始、提交、审查发现、收尾）由 dispatcher 自行判断，用户
  已授权；按第一行的流程，文档审核与代码审核都派。
- 子代理的默认模型（Zhipu GLM）在 coding 途中用完 5 小时额度（19:10 重置）：第一个 coder 写完第 1–4 项
  后卡在第 5 项前；续跑的同一会话仍被拦，于是给新的 coder 与后续审查子代理显式指定本会话的模型
  `magpie/minimax-cn/DeepSeek-Flash`，验收脚本条目 7 也用 `BONSAI_PROBE_MODEL` 指到它。
- 条目 7 的探针会话 id 带脚本进程号（`ses_live*_$$`）：固定 id 第二次运行会接到上一次留在 OpenCode
  数据库里、目录已删的归档会话上（`Location not found`）。
- 实测（2026-12-22，OpenCode 2.3.2，`opencode run --standalone`，模型 magpie 上的
  `zhipu/glm-5.3-flash`）：design.md 第 3 节的插件正文在真实 OpenCode 上跑过三种会话——已绑定的会话
  回复 `session task` 那一行，未绑定的会话回复 `no session task · unfinished: …`，子代理回复 `NONE`；
  `plugins` 里的 `-<id>` 让插件不加载；同一份正文在 node 下用 design.md 第 4 节的场景表（14 个场景）
  跑过，全部成立。探针项目是临时目录。
- `go test` 在 OpenCode 会话里跑会继承 `OPENCODE=1`、`OPENCODE_SESSION_ID`：断言“没有会话”的测试必须
  用 `sessionVars` 清掉它们，否则全部落进 OpenCode 分支。
- 本机的 OpenCode 后台服务（`opencode serve --service`）带着一次 Claude Code 会话的环境变量；OpenChamber
  自带的服务是干净的。这是 `OPENCODE` 排第一的依据（prd.md 第 4 条）。
- 验收脚本的条目 7 需要 `opencode` 与一个能答话的模型；PATH 上没有 `opencode` 时脚本打印 `SKIPPED 7`。
  脚本把待测二进制复制到 `PATH` 最前（插件从 PATH 上找 `bonsai`），并在跑 `opencode run` 前清掉继承来
  的 `OPENCODE_*`。
- dogfood（落地后，与用户一起做）：`go install ./cmd/bonsai`，在仓库根目录跑
  `bonsai update --platform claude,zcode,opencode`；正本就在根目录，OpenCode 新会话的第一轮起就有那一行。
  本会话的绑定记录是旧二进制写的无前缀 `ses_….json`，靠候选名读得到。
- worktree：`../bonsai-worktrees/12-22-opencode-hooks`（分支 `opencode-hooks`）；任务目录在主 checkout。
- 代码提交 `1f52230 Run the SessionStart hook on OpenCode through a plugin`；`bonsai-reviewer` 一轮无发现、
  验收标准 1–10 全部成立（含真实 OpenCode 2 探针），worktree 干净。
- 落地：任务进行中 main 前进到 `449280d`（12-22-license-and-notices 合入：多两个嵌入的 license 文件，
  文件数 22/16）。`opencode-hooks` rebase 到 main 成 `8380241`；冲突在 `cmd/bonsai/main_test.go`、
  `internal/assets/assets.go`、`internal/assets/init_test.go`（README 两侧改动不重叠、自动合入），按合后
  的数 23/17 解决；rebase 后全套 Verification 重跑通过，再快进合入 main。
- 落地 dogfood：`go install ./cmd/bonsai`；仓库根目录 `bonsai update --platform claude,zcode,opencode`
  写下 `.opencode/agents/` 下三个 subagent，`.opencode/plugins/bonsai.js` 正本已在且内容相同（没重写、
  不输出提示行），清单 `platforms` 为 `claude, opencode, zcode`、`hooks` 仍为 `claude, zcode`；`.opencode/agents/`
  三个文件提交进仓库，与 `.claude/agents/`、`.zcode/agents/` 一样是 dogfood 副本。在仓库根目录跑一个
  新的 OpenCode 2 会话（`opencode run --standalone --archived`，模型 `magpie/minimax-cn/DeepSeek-Flash`），
  模型逐字回复 `[bonsai] no session task · 5 unfinished · /bonsai-start`——正本插件、新二进制、hook 的
  未绑定分支在真实 OpenCode 2 上通了。
