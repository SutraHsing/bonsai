# Design — OpenCode Hooks：用 OpenCode 插件承载 SessionStart hook

参照 MCode 的适配（上一个接入 hook 的平台），本任务只新增一个平台布局、一条会话身份规则和一个插件
文件；hook 命令与那一行不变。所有实测数字与逐字文本如下。

```ref
{"ref": "internal/assets/hooks.go", "reason": "三个平台的 hook 注册机制，本任务不动它"}
{"ref": "internal/assets/init.go#Init", "reason": "资产文件的写入顺序，插件文件随 opencode 平台的资产一起写"}
{"ref": "internal/assets/update.go#Update", "reason": "整文件资产的同步、冲突、摘除、新装：插件文件走这条路"}
{"ref": "internal/assets/assets.go", "reason": "正本目录 SyncedDirs、HookCommand 与嵌入方式"}
{"ref": "internal/assets/platforms.go#PlatformOf", "reason": "已按 .opencode/ 前缀归类，不需要改"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate：从根目录正本重建嵌入副本"}
{"ref": "internal/assets/sync_test.go", "reason": "正本与嵌入副本一致性的守卫"}
{"ref": "internal/assets/init_test.go", "reason": "安装清单文件数的断言"}
{"ref": "internal/task/session.go#SessionIdentity", "reason": "身份判定表"}
{"ref": "internal/task/session.go#ResolveSession", "reason": "前缀规则，不改"}
{"ref": "internal/task/session.go#bindingNames", "reason": "候选名列表"}
{"ref": "internal/task/session_test.go", "reason": "现有会话测试的风格"}
{"ref": "cmd/bonsai/main.go#hookTrustLine", "reason": "提示行的写法与打印位置"}
{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "插件调用的 hook：取项目根、输出信封"}
{"ref": "cmd/bonsai/hook_test.go", "reason": "sessionVars 的隔离方式与 CLI 测试"}
{"ref": "cmd/bonsai/main_test.go", "reason": "安装清单文件数的断言"}
{"ref": "README.md", "reason": "Install 一节的 hook 说明"}
```

## 1. OpenCode 2 的机制（2026-12-22 实测，OpenCode 2.3.2）

- **没有 hook 配置。** `https://opencode.ai/config.json` 的顶层键里没有 `hook`/`hooks`。插件从每个被发现的
  `.opencode/plugin/`、`.opencode/plugins/` 目录加载：直接的 `.ts`/`.js` 文件与子目录（服务端源码
  `PluginSourceDirectory.discover`）。本地文件里的 `import { Plugin } from "@opencode/plugin"` 由模块钩子
  解析到内置 SDK，`Plugin.define` 是恒等函数。实测 `opencode run --standalone` 加载
  `.opencode/plugins/bonsai.js`，没有任何提示。
- **触发点。** `ctx.session.hook("context", fn)` 在 agent 循环的每个模型请求之前运行——含工具调用后的
  续跑，不含标题生成与 `ctx.session.generate`。事件字段：`sessionID, model, system, messages, options,
  agent, tools`；`system` 是 `{type: "text", text}` 的数组；`messages` 是 `{id, role, content}`，`role` 为
  `user`、`assistant` 或 `tool`。实测：首轮的首个请求就带着注入的文本（模型逐字复述）；一轮里一次工具
  调用触发两次事件，最后的 user 消息 id 不变；`-s` 续跑同一会话的新一轮，id 变了。
- **抛错的代价。** hook 里 `throw`，`opencode run` 退出 1 并打印 `Error: …`——整个模型请求失败。
- **子会话。** subagent 是 `parentID` 指向父会话的子会话，`context` hook 对它同样触发（`agent` 为
  `general`）；`ctx.session.get({sessionID})` 返回 `parentID`。子代理完成后，父会话多出一条 `role` 为
  `user` 的消息（它的汇报）。
- **环境。** shell 工具给每条命令设 `AGENT=1`、`OPENCODE=1`、`AI_AGENT ||= "opencode"`、
  `OPENCODE_SESSION_ID=<会话 id>`（服务端源码）。服务进程的 `process.env` 继承启动它的环境：本机的
  `opencode serve --service` 带着一次 Claude Code 会话的 `CLAUDECODE=1`、`CLAUDE_CODE_SESSION_ID`；
  OpenChamber 自带的服务没有。插件用 `spawn` 从服务的 `PATH` 上找 `bonsai`。插件的
  `console.warn`/`console.error` 不进服务日志。
- **关闭。** `.opencode/opencode.json` 里 `"plugins": ["-<插件 id>"]`（或 `["-bonsai.*"]`），插件不再加载。
- **运行时。** Bun（`process.version` 报 v26.3.0），`node:child_process` 可用；`import.meta.url` 是插件文件
  的 file URL；`ctx.location.directory` 是项目目录；`ctx.app` 只有 `name`、`version`、`channel`，没有日志
  接口。
- **没有用的机制。** `ctx.session.instructions.entry.put`（渲染成 `<context key="…">`，类型标着
  experimental）；`session.created` 事件（异步，赶不上首个请求；内置的 Plan 模式提醒插件用它配合
  `session.synthetic`）。本任务不用，理由见 prd.md 的第 2 条。

## 2. 插件做什么

`.opencode/plugins/bonsai.js`，id `bonsai.session-start`，`setup` 里只注册一个 `context` hook。

1. **项目根**：插件装在 `<项目根>/.opencode/plugins/` 下，根是 `import.meta.url` 往上两级。
2. **会话状态**：每个会话 id 一条 `{ child, turn, line }`，第一次见到该会话时用 `ctx.session.get` 读
   `parentID`；`parentID` 存在（子代理）就什么都不做。
3. **轮**：一条请求属于哪一轮，看它最后一条 `role` 为 `user` 的消息的 `id`（提示、steer、子代理汇报都
   算）；没有 user 消息时记为 `null`。轮变了（或这个会话还没算过）才重新运行 hook，否则复用上一轮的
   那一行。
4. **运行 hook**：`spawn("bonsai", ["hook", "session-start"])`，`cwd` 是项目根；环境是 `process.env` 的
   副本，去掉第 3 节 `OTHER_HARNESS_ENV` 列出的变量，再设 `OPENCODE=1`、`OPENCODE_SESSION_ID=<会话 id>`；
   stdin 是 `{"session_id":…,"hook_event_name":"SessionStart","cwd":…}`；10 秒超时后 kill。
5. **解析**：stdout 必须是 `bonsai hook session-start` 的信封
   `{"hookSpecificOutput":{"additionalContext":"…"}}`，取 `additionalContext`；空串、非 JSON、非字符串、
   启动失败（PATH 上没有 bonsai）、超时，都当作没有那一行。
6. **注入**：`event.system.push({ type: "text", text: line })`，加在最后。
7. **不抛**：整个回调包在 `try/catch` 里。`ctx.session.get` 抛错的会话不记状态，下条请求再试。

| 出错的地方 | 结果 |
|---|---|
| PATH 上没有 bonsai、或启动失败 | 没有那一行 |
| hook 超时（10 秒） | kill，没有那一行 |
| stdout 不是信封（含旧二进制、别的平台的纯文本） | 没有那一行 |
| hook 自己的错（`[bonsai] hook error: … · tell the user`） | 照常加上——这是 hook 让 agent 转告用户的方式 |
| `ctx.session.get` 抛错 | 这条请求没有那一行，下条再试 |
| 其它任何异常 | 这条请求没有那一行 |

## 3. 插件正文（逐字采用）

```js
// Bonsai's SessionStart hook for OpenCode 2. `bonsai init` installs this file
// and `bonsai update` syncs it: a local edit is reported as a conflict.
//
// OpenCode has no hook configuration of its own — its hooks are plugins — so
// this one runs `bonsai hook session-start` and adds the line it prints to the
// system instructions. It is the line Claude Code and ZCode get at session
// start, resume, and compact: the session's task, or the pointer to
// /bonsai-start. Here it is computed before the first model request of each
// turn — a new user message is where a session that lives on in the
// background service is picked up again — and repeats in every request of
// that turn, compaction included. Subagents run as child sessions with no
// task of their own and get nothing.
//
// To switch the hook off, add "-bonsai.session-start" to `plugins` in
// opencode.json(c).
import { Plugin } from "@opencode/plugin"
import { spawn } from "node:child_process"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"

// TIMEOUT_MS bounds the hook the way the `timeout` of the entry the other
// platforms get bounds theirs.
const TIMEOUT_MS = 10_000

// OTHER_HARNESS_ENV are the variables the hook reads to tell the other
// harnesses apart and to find their project root (task.SessionIdentity,
// internal/task/session.go). An OpenCode server inherits them from whatever
// session started it, so they are cleared: the hook sees only the session
// named on its stdin.
const OTHER_HARNESS_ENV = [
  "CLAUDECODE",
  "CLAUDE_CODE_SESSION_ID",
  "CLAUDE_SESSION_ID",
  "ZCODE_SESSION_ID",
  "MCODE_APP_SCHEME",
  "MINIMAX_HOOKS_DIR",
  "MINIMAX_PROJECT_DIR",
  "CLAUDE_PROJECT_DIR",
]

// FIRST names the turn of a session that has not been asked anything yet.
const FIRST = Symbol("first")

export default Plugin.define({
  id: "bonsai.session-start",
  async setup(ctx) {
    // Installed at <project>/.opencode/plugins/, so the project root — where
    // the hook looks for .bonsai — is two levels up.
    const root = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..")
    const seen = new Map() // sessionID → { child, turn, line }

    await ctx.session.hook("context", async (event) => {
      // A hook that throws fails the model request, so nothing in here is
      // let to: whatever goes wrong, the request goes on without a line.
      try {
        const sessionID = event.sessionID
        let state = seen.get(sessionID)
        if (state === undefined) {
          const { parentID } = await ctx.session.get({ sessionID })
          state = { child: parentID !== undefined, turn: FIRST, line: "" }
          seen.set(sessionID, state)
        }
        if (state.child) return

        const turn = lastTurn(event.messages)
        if (state.turn !== turn) {
          state.line = await hookLine(sessionID, root)
          state.turn = turn
        }
        if (state.line !== "") event.system.push({ type: "text", text: state.line })
      } catch {
        // the request goes on without the line
      }
    })
  },
})

// lastTurn names the turn a request belongs to: the id of its latest user
// message — a prompt, a steer, a subagent's report — or null when it has none.
function lastTurn(messages) {
  const last = messages.findLast((message) => message.role === "user")
  return last === undefined ? null : last.id
}

// hookLine runs the SessionStart hook for sessionID, in the project root, and
// returns the line it prints — "" when it prints none. The hook is silent
// outside a bonsai project and with nothing to say; a bonsai that is missing,
// slow, or unintelligible is silent the same way.
function hookLine(sessionID, root) {
  const env = { ...process.env }
  for (const key of OTHER_HARNESS_ENV) delete env[key]
  env.OPENCODE = "1"
  env.OPENCODE_SESSION_ID = sessionID
  return new Promise((done) => {
    const child = spawn("bonsai", ["hook", "session-start"], { cwd: root, env, stdio: ["pipe", "pipe", "pipe"] })
    let stdout = ""
    let timer
    const finish = (line) => {
      clearTimeout(timer)
      done(line)
    }
    timer = setTimeout(() => {
      child.kill()
      finish("")
    }, TIMEOUT_MS)
    child.stdout.setEncoding("utf8")
    child.stdout.on("data", (chunk) => {
      if (stdout.length < 65536) stdout += chunk
    })
    child.stderr.resume()
    child.on("error", () => finish(""))
    child.on("close", () => finish(contextOf(stdout)))
    child.stdin.on("error", () => {})
    child.stdin.end(JSON.stringify({ session_id: sessionID, hook_event_name: "SessionStart", cwd: root }))
  })
}

// contextOf returns the additionalContext of the hookSpecificOutput envelope
// the hook prints (cmd/bonsai's sessionStartOutput); anything else is no line.
function contextOf(stdout) {
  try {
    const context = JSON.parse(stdout).hookSpecificOutput.additionalContext
    return typeof context === "string" ? context : ""
  } catch {
    return ""
  }
}
```

## 4. 插件契约测试的场景表

`internal/assets/testdata/opencode-plugin/harness.mjs` 在 node 下把插件文件载入，用替身代替
`@opencode/plugin`（`registerHooks` 把它解析到一个 `export const Plugin = { define: (definition) => definition }`
的模块），`ctx` 只实现 `session.get` 与 `session.hook`（记下回调），PATH 最前面放一个假的 `bonsai`：

```sh
#!/bin/sh
echo call >> "$FAKE/log"
cat > "$FAKE/stdin"
pwd -P > "$FAKE/cwd"
env > "$FAKE/env"
if [ -n "${FAKE_HANG:-}" ]; then exec sleep 30; fi
printf '%s\n' "$FAKE_STDOUT"
```

harness 进程的环境预先带着 `OPENCODE_SESSION_ID=ses_stale` 与第 3 节 `OTHER_HARNESS_ENV` 的全部八项
（`CLAUDECODE`、`CLAUDE_CODE_SESSION_ID`、`CLAUDE_SESSION_ID`、`ZCODE_SESSION_ID`、`MCODE_APP_SCHEME`、
`MINIMAX_HOOKS_DIR`、`MINIMAX_PROJECT_DIR`、`CLAUDE_PROJECT_DIR`），模拟一个从别的 harness 里启动的服务。
调用形式 `node harness.mjs <plugin.js> <work dir> <scenario>`，场景成立退出 0，否则退出 1 并在 stderr
列出没成立的检查；node 没有 `module.registerHooks`（低于 22.15）时打印原因并以 3 退出。默认
`$FAKE_STDOUT` 是那一行为 `[bonsai] session task: 12-22-demo (planning) → bonsai-plan` 的信封。

| 场景 | 给定 | 期望 |
|---|---|---|
| first-request | 顶层会话，一条 user 消息 | `system` 多出的唯一一个 text 部件就是那一行；bonsai 运行 1 次；stdin JSON 的 `session_id` 是会话 id、`hook_event_name` 是 `SessionStart`；子进程环境里 `OTHER_HARNESS_ENV` 的八项一个都不在，`OPENCODE` 为 `1`、`OPENCODE_SESSION_ID` 是会话 id（盖掉 `ses_stale`）；cwd 是项目根 |
| tool-continuation | 同一会话的第二条请求：同一 user 消息 + assistant + tool 结果 | 带着那一行；bonsai 仍只运行 1 次 |
| new-turn | 同一会话又一条新的 user 消息 | bonsai 运行第 2 次 |
| no-user-message | 请求里没有 user 消息，连发两条 | 第一条带着那一行；bonsai 只运行 1 次 |
| child-session | `ctx.session.get` 返回 `parentID` | 什么都不加，bonsai 不运行，第二条请求也一样 |
| fork-session | 没有 `parentID`，有 `fork.sessionID` | 按顶层会话处理，带着那一行 |
| two-sessions | 两个会话各一条请求 | 各算各的，bonsai 运行 2 次 |
| missing-bonsai | `PATH` 只有一个空目录（既没有假的也没有真的 bonsai） | 什么都不加，hook 不抛 |
| unintelligible-output | 假 bonsai 输出一行纯文本 | 什么都不加 |
| empty-line | 信封里 `additionalContext` 是空串 | 什么都不加 |
| error-line | 信封里是 `[bonsai] hook error: boom · tell the user` | 原样加上 |
| timeout | 假 bonsai 不退出，harness 把 `globalThis.setTimeout` 的时长缩到 1/100 | 约 100 ms 后返回，什么都不加 |
| lookup-fails | `ctx.session.get` 抛错 | 什么都不加，hook 不抛；会话能查到之后的那条请求带着那一行 |
| broken-event | 事件里没有 `system` | hook 不抛；之后正常的请求带着那一行 |

`TestOpenCodePluginContract`（`internal/assets/plugin_test.go`）把嵌入的插件写到
`<临时目录>/project/.opencode/plugins/bonsai.js`，对每个场景跑一次 harness，按场景建子测试（子测试名就是
场景名）；harness 以 3 退出、`exec.LookPath("node")` 失败、或 GOOS 为 windows 时 Skip。

`TestOpenCodePluginSource` 静态读嵌入的插件，守住四件事：id 是 `bonsai.session-start`；命令的两段——
期望值由 `assets.HookCommand` 按空格拆出来拼成 `"bonsai", ["hook", "session-start"]`，不另写死；stdin 的键
`session_id` 在；第 3 节 `OTHER_HARNESS_ENV` 的八个名字各以带引号的 `"名字"` 出现一次（带引号，注释里的
裸名字不算）。

## 5. CLI 与文档的逐字文本

**提示行**（`cmd/bonsai/main.go`，`runInitWith` 与 `runUpdate` 在信任提示之后、`Restart the session` 或冲突
汇总之前打印；只在本次写了 `.opencode/plugins/bonsai.js` 时——init 选中 `opencode` 必然写；update 在文件
是新装的、内容变了、或被 `--force` 补回时写，干净的一遍不写）：

```
OpenCode runs the SessionStart hook through .opencode/plugins/bonsai.js, which it loads by itself; to switch the hook off, add "-bonsai.session-start" to plugins in .opencode/opencode.json
```

**路径常量**（`internal/assets/assets.go`）：

```go
// OpenCodePlugin is the OpenCode 2 plugin that runs the SessionStart hook —
// that platform's stand-in for the hook config the others get, since OpenCode
// hooks are plugins. An asset file like the agents: init writes it, update
// syncs it, and cmd/bonsai names it in what they say about the hook.
const OpenCodePlugin = ".opencode/plugins/bonsai.js"
```

**README**（Install 一节，同一段落里接在 `…editing the entry switches it off again.` 之后另起一行）：

```
OpenCode has no hook config of its own — its hooks are plugins — so for
`opencode` the same line comes from the plugin `bonsai init` installs at
`.opencode/plugins/bonsai.js`. OpenCode loads it by itself; it runs before the
first request of each turn and names the session's task or points to
`/bonsai-start`. To switch it off, add `"-bonsai.session-start"` to `plugins` in
`.opencode/opencode.json` (or in whichever `opencode.json(c)` you already keep).
```

**`SessionIdentity` 的判定表**（`internal/task/session.go`，注释里的表改成这样，表前的说明补上 OpenCode
为什么排第一——prd.md 第 4 条的两句：shell 工具给每条命令都设这两个变量；后台服务会带着外层会话的
变量）：

```
//	OPENCODE set          OpenCode, OPENCODE_SESSION_ID, platform opencode
//	CLAUDECODE set        Claude Code, CLAUDE_CODE_SESSION_ID, platform claude
//	else MCode flag set   MCode, no id, platform mcode
//	else ZCODE_SESSION_ID ZCode, that value, platform zcode
//	else CLAUDE_SESSION_ID — no prefix
```

## 6. 资产管线

- 正本：仓库根目录 `.opencode/plugins/bonsai.js`（新建目录），`SyncedDirs` 加 `.opencode/plugins`；
  `go generate ./internal/assets` 把它同步进 `internal/assets/tree/.opencode/plugins/bonsai.js`。
  `assets.go` 的包注释里“正本在仓库根目录”那句加上 `.opencode/plugins/`。
- `PlatformOf(".opencode/plugins/bonsai.js")` 已经按 `.opencode/` 前缀归 `opencode`，代码不用改；
  `FilterFiles` 自然按平台取舍：`init --platform opencode` 写它，`--platform codex` 不写，
  `update --platform <不含 opencode>` 摘除它，`update --platform opencode` 或带着旧清单（有 `opencode`、
  没有插件条目）的 `bonsai update` 新装它。
- 清单：它在 `files` 里，与 agent 文件一样有基线哈希；`hooks` 不记 `opencode`。
- `Init` 的注释（“Writing order”一段）补一句：OpenCode 的 hook 是资产文件
  `.opencode/plugins/bonsai.js`，随其它资产一起写。
- 受影响的现有断言与注释：`internal/assets/init_test.go` 的两处清单加上 `.opencode/plugins/bonsai.js`，
  两处文件数各加 1、两处注释跟着改；`cmd/bonsai/main_test.go` 的清单与文件数同理。数按落地时的 main
  写：main 上已合入 license 任务（嵌入资产多两个 license 文件，数是 22 与 16），所以是 22 → 23、
  16 → 17。

## 7. 会话身份、前缀与候选名

- `SessionIdentity`：`OPENCODE` 非空时取 `OPENCODE_SESSION_ID`（白名单），平台 `opencode`；id 不合法则
  来源作废（id 与平台都为空），与其它分支一致。
- 前缀规则不改：`ResolveSession` 只在选中的 id 等于环境里的 id 时带环境的平台。插件的 hook 调用里
  stdin 与环境的 id 相同，记录名就是 `opencode-<id>.json`；`task bind` 在 OpenCode 的 shell 工具里
  写的也是这个名字。
- `bindingNames` 的候选名在末尾加 `opencode-<id>.json`：旧二进制（不认识 OpenCode）在 `--session` 下
  绑出的无前缀记录、或手工指定的 id，都读得到。
- `runSessionStartHook` 找项目根的注释补一句：bonsai 的 OpenCode 插件在项目根里启动 hook，并清掉那两个
  锚点变量。

## 8. 已知限制

- 从 OpenCode 会话的 shell 里启动的 Claude Code / ZCode / MCode 继承 `OPENCODE=1`，被当成 OpenCode
  （prd.md 第 4 条的代价）。
- OpenCode 1 不支持。服务的 PATH 上没有 `bonsai` 时（例如从 Dock 启动、PATH 很短的应用）插件静默；
  OpenChamber 的服务进程 PATH 含 `~/go/bin`（实测）。
- 每个见过的会话在插件里留一条很小的状态，服务进程存活期间不清理。
- 没有自动化测试覆盖 OpenCode 的 TUI/Desktop 界面；插件加载无提示这一点在 `opencode run` 下实测。
