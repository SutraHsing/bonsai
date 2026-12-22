Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch

# PRD — OpenCode Hooks：用 OpenCode 插件承载 SessionStart hook，并识别 OpenCode 会话

## Goal

Bonsai 已为 ZCode、Claude Code、MCode 接入 SessionStart hook（`bonsai hook session-start`）：会话开始、
恢复、压缩时说一行——会话绑定的任务，或指向 `/bonsai-start`。OpenCode（`opencode` 平台）目前只装
subagent，没有 hook。本任务把同一行接到 OpenCode 2 上，并让 CLI 认得 OpenCode 的会话：
`bonsai task bind` 不再需要 `--session`，hook 找得到 OpenCode 会话的绑定记录。

OpenCode 的机制与三个平台都不同：它没有可以登记命令的 hook 配置——hook 就是插件，`.opencode/plugins/`
下的 JS/TS 文件由常驻的后台服务自动加载。所以本任务安装的不是一条配置项，而是一个插件文件
`.opencode/plugins/bonsai.js`：它在顶层会话每一轮的第一个模型请求之前运行 `bonsai hook session-start`，
把 hook 输出的那一行加进该请求的系统指令。hook 命令、那一行的内容、绑定记录的格式都不变。

| 位置 | 现状 | 改后 |
|---|---|---|
| 安装物（`opencode` 平台） | `.opencode/agents/` 下三个 subagent | 另加 `.opencode/plugins/bonsai.js`：版本管理的资产文件，`init` 写、`update` 同步 |
| OpenCode 上的触发 | 无 | 插件注册 session 的 `context` hook：顶层会话每轮首个模型请求前运行 hook，并把那一行加进系统指令 |
| 会话身份（`task.SessionIdentity`） | 识别 claude、mcode、zcode | 最先识别 OpenCode：`OPENCODE=1` → `OPENCODE_SESSION_ID`，前缀 `opencode` |
| 绑定记录的候选名 | `<id>`、`zcode-<id>`、`claude-<id>`、`mcode-<id>` | 另加 `opencode-<id>.json` |
| `init` / `update` 的输出 | 三个平台的信任/开启提示 | 写了插件文件的那一次另输出一行：文件在哪、怎么关 |
| README 的 Install 一节 | 只讲三个平台的 hook 配置 | 补 OpenCode 的插件 hook 与关闭办法 |
| hook 配置机制（`internal/assets/hooks.go`） | 三个平台 JSON 配置的合并、摘除、冲突 | 不动：插件是整文件资产，不走 `hookSpec`，不记进清单的 `hooks` |

### 背景与依据（2026-12-22 实测，OpenCode 2.3.2；细节见 design.md 第 1 节）

- OpenCode 2 的配置 schema 没有 hook 字段；插件从 `.opencode/plugins/` 自动发现并加载，没有信任提示。
- session 的 `context` hook 在 agent 循环的每个模型请求之前运行，可以改 `system`；加进去的文本首个请求
  就到模型。**hook 抛错会让整个模型请求失败**（实测 `opencode run` 退出 1），所以插件里任何一处出错都
  只能是“没有那一行”。
- 子代理是带 `parentID` 的子会话，`context` hook 对它同样触发；`ctx.session.get` 能读出 `parentID`。
- OpenCode 的 shell 工具给每条命令设 `OPENCODE=1`、`OPENCODE_SESSION_ID=<会话 id>`（服务端源码确认）；
  id 形如 `ses_<26 位字母数字>`，在会话 id 白名单内。
- OpenCode 的后台服务继承启动它的那个会话的环境：本机的 `opencode serve --service` 进程里带着一次
  Claude Code 会话的 `CLAUDECODE=1`、`CLAUDE_CODE_SESSION_ID`。所以 `OPENCODE` 要排在 `CLAUDECODE`
  之前，插件给 hook 的环境要去掉其它 harness 的变量。
- 关闭办法实测：`.opencode/opencode.json` 的 `plugins` 数组里加 `"-<插件 id>"`，插件不再加载。

```ref
{"ref": "internal/task/session.go#SessionIdentity", "reason": "会话身份的判定顺序，本任务在最前面加 OpenCode"}
{"ref": "internal/task/session.go#bindingNames", "reason": "绑定记录的候选名"}
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "仓库根目录的正本目录，本任务加 .opencode/plugins"}
{"ref": "internal/assets/platforms.go#PlatformOf", "reason": "按 .opencode/ 前缀把插件文件归给 opencode 平台；不需要改"}
{"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 的输出，加 OpenCode 的提示行"}
{"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 的输出，加 OpenCode 的提示行"}
{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "插件调用的 hook：取项目根与环境变量的读法"}
{"ref": ".bonsai/tasks/archive/2026-12/12-22-mcode-hooks/design.md", "reason": "上一个接入 hook 的平台的适配做法与实测记录"}
```

### 默认采用、可在此否决

这个任务的各道关卡由 dispatcher 自行判断（用户已授权），下面是随之定下的做法。每条写明是什么、为什么、
对你意味着什么。

1. **插件文件是版本管理的资产，正本在仓库根目录的 `.opencode/plugins/bonsai.js`。**
   为什么：`init` 写、`update` 同步、本地改动报冲突、平台取消选择时摘除——资产文件的路都现成；
   正本在根目录，这个仓库自己的 OpenCode 会话（包括开发 Bonsai 的会话）就是在 dogfood。
   对你意味着：清单的 `files` 里多一个条目；`hooks` 不记 `opencode`；手删插件文件后 `bonsai update`
   报冲突而不是悄悄补回，与其它平台手删条目一致。
2. **触发点是“顶层会话每一轮的首个模型请求”，用 `context` hook，不用 `session.created` 事件或
   指令条目（`session.instructions.entry`）。**
   为什么：`context` hook 与请求组装同步，首轮一定带着那一行（实测）；事件是异步的，赶不上首个请求；
   指令条目 API 标着 experimental。OpenCode 的会话活在后台服务里，“恢复”没有事件，新的一条 user
   消息就是会话被重新拾起的地方，所以每一轮重新算，一轮之内复用。
   对你意味着：`bonsai hook session-start` 每轮运行一次（实测 3–17 ms）；那一行在该轮每个请求里都在，
   压缩也不会丢。
3. **子会话（子代理）不注入。** 它们没有自己的任务；实测注入会让子代理也看到“→ bonsai-code”这样的
   指向。fork 出来的会话没有 `parentID`，按顶层会话处理。
4. **`OPENCODE` 排在 `CLAUDECODE` 与 MCode 标志之前。** 为什么：OpenCode 的 shell 工具给自己跑的每条
   命令都设这两个变量，它们说的就是“此刻在跑命令的是 OpenCode”；而 `CLAUDECODE` 可能只是后台服务
   从外层会话继承来的（本机实测）。代价：从 OpenCode 会话的 shell 里启动的 Claude Code / ZCode / MCode
   会继承这两个变量，被当成 OpenCode，绑到外层 OpenCode 会话的 id 上。这是已知的限制，记在
   `SessionIdentity` 的注释里。其余顺序不变：`CLAUDECODE` → MCode → `ZCODE_SESSION_ID` →
   `CLAUDE_SESSION_ID`。
5. **插件给 hook 的环境去掉其它 harness 的变量**（`CLAUDECODE`、`CLAUDE_CODE_SESSION_ID`、
   `CLAUDE_SESSION_ID`、`ZCODE_SESSION_ID`、`MCODE_APP_SCHEME`、`MINIMAX_HOOKS_DIR`、
   `MINIMAX_PROJECT_DIR`、`CLAUDE_PROJECT_DIR`），再设 `OPENCODE=1`、`OPENCODE_SESSION_ID=<会话 id>`；
   工作目录是项目根。
   为什么：后台服务继承的环境会让 hook 认错平台（输出变成 MCode 的纯文本）、找错项目根。stdin 仍然
   带 `session_id`，与其它平台一致。
6. **`init` 和 `update` 在写了插件文件的那一次输出一行提示**（逐字见 design.md 第 5 节）：文件在哪、
   怎么关。为什么：OpenCode 没有信任步骤，但一个会每轮运行 `bonsai` 的插件装进来了，用户应该知道。
   干净的 update 不输出。
7. **插件的契约用 node 测试**：`go test ./internal/assets -run TestOpenCodePluginContract` 把插件文件
   载入 node，用 `@opencode/plugin` 的替身和一个假的 `bonsai` 跑一组场景。PATH 上没有 node、node 低于
   22.15（没有 `module.registerHooks`）、或系统是 windows 时 Skip。
   为什么：插件跑在用户的 OpenCode 服务里，抛错会让请求失败，这是 Go 测试够不到的地方；node 自带
   `module.registerHooks`，与 OpenCode 解析 `@opencode/plugin` 的机制相同。
8. **只支持 OpenCode 2。** OpenCode 1 的插件 API 不同，本机也没有可测的 OpenCode 1。

## Non-goals

- 不支持 OpenCode 1：插件文件在 OpenCode 1 下加载失败，只进日志。
- 不用 `session.instructions.entry`、`session.synthetic`、`prompt` hook，不做 OpenCode 的其它事件。
- 不改 `bonsai hook session-start` 输出的那一行、绑定记录的格式、`task.json` 的字段、CLI 的子命令。
- 不改 ZCode / Claude Code / MCode 的配置形状、条目、提示、输出；不改 `internal/assets/hooks.go`。
- 不改 `AGENTS.md`、`internal/assets/harness.md`、技能、归档任务。
- 不支持把会话直接开在 linked worktree 里（与其它平台相同：插件在 worktree 里以 worktree 为根，找不到
  任务，静默）。
- 不往 `.bonsai/assets.json` 的 `hooks` 里记 `opencode`。

## Acceptance criteria

`bonsai` 指在任务 worktree 里 `go build` 出的待测二进制。黑盒检查在临时目录做，全部写在下面“验收脚本”
这一条命令里，每个条目的末尾打印 `OK <条号>`；基线取 `git merge-base main HEAD`（进入 coding 时记进
`task.json` 的 `base`）。

1. 全套验证通过：implement.md 的 Verification 全部符合预期，其中
   `go test ./internal/assets -run TestOpenCodePluginContract -v | grep -c -- '--- PASS: TestOpenCodePluginContract/'`
   输出 14。
2. 安装：`bonsai init --platform opencode` 写出 `.opencode/plugins/bonsai.js`，与仓库根目录的正本逐字节
   相同；清单的 `files` 含该路径、没有 `hooks` 键；输出含 `OpenCode runs the SessionStart hook through
   .opencode/plugins/bonsai.js`。`bonsai init --platform codex` 不创建 `.opencode/`。
3. update：紧接着的 `bonsai update` 退出 0、插件文件逐字节不变、不输出上面那行；手删后 `bonsai update`
   退出 1、最后一行是 `1 conflict (use --force to overwrite): .opencode/plugins/bonsai.js`、文件没有被
   补回；`--force` 补回并输出那行；手改后报冲突、改过的内容留在盘上；`bonsai update --platform codex`
   摘掉文件并在输出里列出 `- .opencode/plugins/bonsai.js`；只选 codex 的安装上
   `bonsai update --platform opencode` 写下插件文件并输出那行。
4. 会话身份：`OPENCODE=1 OPENCODE_SESSION_ID=ses_a bonsai task bind demo` 打印 `<任务目录> -> session ses_a`
   并写 `.bonsai/.runtime/sessions/opencode-ses_a.json`，没有无前缀的 `ses_a.json`；同时带着继承来的
   `CLAUDECODE=1`、`CLAUDE_CODE_SESSION_ID`、`MCODE_APP_SCHEME`、`ZCODE_SESSION_ID` 时结果相同；
   `OPENCODE=1` 而没有 id、或 id 不在白名单时，报 `no session id (pass --session <id>)`，不回落到别的
   harness 的变量；清掉 `OPENCODE` 后 ZCode 的绑定照旧写 `zcode-<id>.json`。
5. hook 输出：绑定后 `printf '{"session_id":"ses_a","hook_event_name":"SessionStart"}' | env OPENCODE=1
   OPENCODE_SESSION_ID=ses_a bonsai hook session-start` 的 stdout 恰为
   `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"[bonsai] session task: <任务目录> (planning) → bonsai-plan"}}`；
   换成旧二进制绑出的无前缀记录 `ses_a.json` 时输出相同（候选名）；未绑定的会话输出
   `[bonsai] no session task · unfinished: <任务目录> (planning) · /bonsai-start`。
6. 插件契约：`go test ./internal/assets -run 'TestOpenCodePlugin' -v` 通过，`TestOpenCodePluginContract`
   在 node 下跑完 design.md 第 4 节场景表的 14 个场景（条目 1 数的就是这 14 行 PASS）；
   `TestOpenCodePluginSource` 静态守住：插件 id 是 `bonsai.session-start`、命令的两段由
   `assets.HookCommand` 拆出来、stdin 的键是 `session_id`、design.md 第 3 节列出的其它 harness 变量
   八个带引号的名字都在被清除的列表里。
7. 真实 OpenCode 2（本机有 `opencode` 与可用模型时；没有时如实记“未跑”）：用待测二进制 `init` 出的
   项目里，插件找到的 `bonsai` 是待测二进制（它排在 PATH 最前）。`opencode run --standalone` 的新会话
   回复里含 `[bonsai] no session task · unfinished: <任务目录> (planning) · /bonsai-start`；以 OpenCode
   身份绑定的会话（记录名 `opencode-<会话 id>.json`）回复里含
   `[bonsai] session task: <任务目录> (planning) → bonsai-plan`；把
   `{"plugins": ["-bonsai.session-start"]}` 写进 `.opencode/opencode.json` 后，新会话回复 `NONE`。
8. README：`grep -n 'opencode/plugins/bonsai.js' README.md`、`grep -n -- '-bonsai.session-start' README.md`、
   `grep -n 'opencode.json(c)' README.md` 各有输出；三个平台原有的说明仍在。
9. 不该动的没动：`git diff --name-only $(git merge-base main HEAD) -- AGENTS.md internal/assets/harness.md
   .bonsai/tasks/archive .agents/skills internal/assets/hooks.go internal/assets/hooks_test.go
   internal/assets/tree/.claude internal/assets/tree/.codex internal/assets/tree/.zcode
   internal/assets/tree/.opencode/agents` 无输出。
10. 升级路径：`go test ./cmd/bonsai -run 'TestRunUpdateOpenCodeHookLine' -v` 通过，其中两个子测试分别
    覆盖——只选 codex 的旧安装 `bonsai update --platform opencode`；清单里有 `opencode` 而没有插件条目的
    旧安装 `bonsai update`——都写下插件文件、输出提示行、清单多出该条目。

### 验收脚本（一条命令；条目 2–5、7、8、9）

在任务 worktree 根目录把下面的内容存成文件运行：`sh prd-verify.sh`。它只在 `mktemp -d` 出来的目录里
写东西；`BONSAI_PROBE_MODEL` 是条目 7 用的模型（默认本机 magpie 的 `magpie/zhipu/glm-5.3-flash`）。

```sh
set -eu
unset OPENCODE OPENCODE_SESSION_ID ZCODE_SESSION_ID CLAUDE_SESSION_ID CLAUDE_CODE_SESSION_ID CLAUDECODE MCODE_APP_SCHEME MINIMAX_HOOKS_DIR MINIMAX_PROJECT_DIR CLAUDE_PROJECT_DIR
R=$(pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
B="$T/bonsai"; go build -o "$B" ./cmd/bonsai
# N: 运行待测二进制；会话变量已在上面清掉，各节用 env 显式设置
N="$T/n"; printf '#!/bin/sh\nexec "%s" "$@"\n' "$B" > "$N"; chmod +x "$N"
# 插件从 PATH 上找 bonsai：条目 7 让待测二进制排在最前
mkdir "$T/bin"; cp "$B" "$T/bin/bonsai"
NOTE='OpenCode runs the SessionStart hook through .opencode/plugins/bonsai.js, which it loads by itself; to switch the hook off, add "-bonsai.session-start" to plugins in .opencode/opencode.json'

# --- 2 安装
P="$T/p"; mkdir "$P"; cd "$P"
"$N" init --platform opencode > init.out
cmp -s .opencode/plugins/bonsai.js "$R/.opencode/plugins/bonsai.js"
grep -q '"path": ".opencode/plugins/bonsai.js"' .bonsai/assets.json
! grep -q '"hooks"' .bonsai/assets.json
grep -qF "$NOTE" init.out
K="$T/k"; mkdir "$K"; cd "$K"; "$N" init --platform codex > /dev/null; test ! -e .opencode
cd "$P"; echo OK 2

# --- 3 update
cp .opencode/plugins/bonsai.js plugin.keep
"$N" update > update.out
cmp -s .opencode/plugins/bonsai.js plugin.keep
! grep -qF "$NOTE" update.out
rm .opencode/plugins/bonsai.js
if "$N" update > removed.out 2>&1; then echo 'expected conflict exit'; exit 1; fi
test "$(tail -n 1 removed.out)" = '1 conflict (use --force to overwrite): .opencode/plugins/bonsai.js'
test ! -e .opencode/plugins/bonsai.js
"$N" update --force > forced.out
cmp -s .opencode/plugins/bonsai.js plugin.keep
grep -qF "$NOTE" forced.out
printf '// edited by hand\n' > .opencode/plugins/bonsai.js
if "$N" update > edited.out 2>&1; then echo 'expected conflict exit'; exit 1; fi
test "$(cat .opencode/plugins/bonsai.js)" = '// edited by hand'
"$N" update --force > /dev/null
"$N" update --platform codex > switch.out
test ! -e .opencode/plugins/bonsai.js
grep -q -- '- .opencode/plugins/bonsai.js' switch.out
! grep -q '"opencode"' .bonsai/assets.json
# 只选 codex 的安装改选 opencode：写下插件并输出提示行
cd "$K"; "$N" update --platform opencode > adopt.out
cmp -s .opencode/plugins/bonsai.js "$R/.opencode/plugins/bonsai.js"
grep -qF "$NOTE" adopt.out
echo OK 3

# --- 4 会话身份
D="$T/d"; mkdir "$D"; cd "$D"
"$N" init --platform opencode > /dev/null
dir=$(basename "$("$N" task new demo Demo)")
env OPENCODE=1 OPENCODE_SESSION_ID=ses_a "$N" task bind demo > bind.out
test "$(cat bind.out)" = "$dir -> session ses_a"
test -f .bonsai/.runtime/sessions/opencode-ses_a.json
test ! -e .bonsai/.runtime/sessions/ses_a.json
env OPENCODE=1 OPENCODE_SESSION_ID=ses_a CLAUDECODE=1 CLAUDE_CODE_SESSION_ID=3345ca98-541e-455f-9074-49c9aeca6ccd MCODE_APP_SCHEME=minimax-cn ZCODE_SESSION_ID=sess_z "$N" task bind demo > bind2.out
test "$(cat bind2.out)" = "$dir -> session ses_a"
if env OPENCODE=1 ZCODE_SESSION_ID=sess_z "$N" task bind demo > err.out 2>&1; then echo 'expected no session id'; exit 1; fi
grep -q 'no session id (pass --session <id>)' err.out
if env OPENCODE=1 OPENCODE_SESSION_ID=../x ZCODE_SESSION_ID=sess_z "$N" task bind demo > err2.out 2>&1; then echo 'expected no session id'; exit 1; fi
grep -q 'no session id (pass --session <id>)' err2.out
env ZCODE_SESSION_ID=sess_z "$N" task bind demo > bind3.out
test "$(cat bind3.out)" = "$dir -> session sess_z"
test -f .bonsai/.runtime/sessions/zcode-sess_z.json
echo OK 4

# --- 5 hook 输出（插件就是这样调用它的）
LINE='{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"[bonsai] session task: '"$dir"' (planning) → bonsai-plan"}}'
out=$(printf '%s' '{"session_id":"ses_a","hook_event_name":"SessionStart"}' | env OPENCODE=1 OPENCODE_SESSION_ID=ses_a "$N" hook session-start)
test "$out" = "$LINE"
mv .bonsai/.runtime/sessions/opencode-ses_a.json .bonsai/.runtime/sessions/ses_a.json
out=$(printf '%s' '{"session_id":"ses_a"}' | env OPENCODE=1 OPENCODE_SESSION_ID=ses_a "$N" hook session-start)
test "$out" = "$LINE"
out=$(printf '%s' '{"session_id":"ses_b"}' | env OPENCODE=1 OPENCODE_SESSION_ID=ses_b "$N" hook session-start)
test "$out" = '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"[bonsai] no session task · unfinished: '"$dir"' (planning) · /bonsai-start"}}'
echo OK 5

# --- 7 真实 OpenCode 2
if command -v opencode > /dev/null 2>&1; then
  L="$T/live"; mkdir "$L"; cd "$L"
  "$N" init --platform opencode > /dev/null
  "$N" task new demo Demo > /dev/null
  live=$(basename "$(ls .bonsai/tasks)")
  M="${BONSAI_PROBE_MODEL:-magpie/zhipu/glm-5.3-flash}"
  ASK='Reply with exactly one line: the [bonsai] line in your context, or NONE if there is none.'
  # O: 清掉继承来的 OPENCODE_*，像从终端启动 opencode 一样；PATH 让插件找到待测二进制
  O=$(env | sed -n 's/^\(OPENCODE[A-Z_]*\)=.*/-u \1/p' | tr '\n' ' ')
  # 会话 id 带进程号：重复跑不会撞上一次留在 OpenCode 数据库里的归档探针会话
  S1="ses_live1_$$"; S2="ses_live2_$$"; S3="ses_live3_$$"
  # shellcheck disable=SC2086
  out=$(env $O -u AI_AGENT PATH="$T/bin:$PATH" opencode run --standalone --archived -s "$S1" -m "$M" "$ASK")
  printf '%s' "$out" | grep -F -- '[bonsai] no session task · unfinished: '"$live"' (planning) · /bonsai-start'
  env OPENCODE=1 OPENCODE_SESSION_ID="$S2" "$N" task bind demo > /dev/null
  test -f ".bonsai/.runtime/sessions/opencode-$S2.json"
  # shellcheck disable=SC2086
  out=$(env $O -u AI_AGENT PATH="$T/bin:$PATH" opencode run --standalone --archived -s "$S2" -m "$M" "$ASK")
  printf '%s' "$out" | grep -F -- '[bonsai] session task: '"$live"' (planning) → bonsai-plan'
  # 关掉插件：plugins 里的 -<插件 id>
  printf '{\n  "plugins": ["-bonsai.session-start"]\n}\n' > .opencode/opencode.json
  # shellcheck disable=SC2086
  out=$(env $O -u AI_AGENT PATH="$T/bin:$PATH" opencode run --standalone --archived -s "$S3" -m "$M" "$ASK")
  test "$out" = 'NONE'
  echo OK 7
else
  echo 'SKIPPED 7: no opencode on PATH'
fi

# --- 8 README
cd "$R"
grep -q 'opencode/plugins/bonsai.js' README.md
grep -q -- '-bonsai.session-start' README.md
grep -q 'opencode.json(c)' README.md
grep -q 'claude/settings.json' README.md && grep -q 'zcode/config.json' README.md && grep -q 'minimax/hooks.json' README.md
echo OK 8

# --- 9 不该动的没动
BASE=$(git merge-base main HEAD)
test -z "$(git diff --name-only "$BASE" -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive .agents/skills internal/assets/hooks.go internal/assets/hooks_test.go internal/assets/tree/.claude internal/assets/tree/.codex internal/assets/tree/.zcode internal/assets/tree/.opencode/agents)"
echo OK 9
```
