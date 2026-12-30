# Design — ZCode 侧栏面板与两个面板共用的 Go 核心

本文记录这个任务里别人要照着写的契约：快照的字段、读取 `.bonsai` 的规则、`bonsai mcp` 的协议、变更检测、OpenChamber 服务的转发、ZCode 插件的文件、共享视图的接口和文字、文件布局。每节先写决定，再写设置过的替代和原因。

## 1. 快照：两个宿主共同渲染的契约

`internal/panel` 对一个项目和一个会话生成一份快照。ZCode 的页面从 `bonsai_state` 工具拿到它，OpenChamber 的面板从 `/state` 拿到它，两边拿到的是同一个 JSON。每个字段总是存在，面板不需要探测某个字段在不在；没有对象时是 `null`，没有列表项时是 `[]`。

```json
{
  "directory": "/Users/me/dev/project",
  "sessionID": "sess_92de2f17",
  "project": true,
  "binding": { "task": "12-28-zcode-extension" },
  "task": {
    "dir": "12-28-zcode-extension",
    "title": "ZCode plugin: side panel for the session's Bonsai task",
    "status": "reviewing",
    "statusKnown": true,
    "skill": "bonsai-review",
    "stages": [
      { "name": "planning", "state": "passed" },
      { "name": "coding", "state": "passed" },
      { "name": "reviewing", "state": "current" },
      { "name": "finishing", "state": "future" },
      { "name": "finished", "state": "future" }
    ],
    "base": "96acf92c0d2b5b6e0d8d3b3a9d4c6e7f8091a2b3",
    "baseShort": "96acf92",
    "branch": "zcode-extension",
    "worktree": "../bonsai-worktrees/12-28-zcode-extension",
    "worktreePath": "/Users/me/dev/ai/go/bonsai-worktrees/12-28-zcode-extension",
    "finishedAt": "",
    "artifacts": [
      { "name": "prd.md", "path": ".bonsai/tasks/12-28-zcode-extension/prd.md" }
    ]
  },
  "tasks": [
    {
      "dir": "12-28-zcode-extension",
      "title": "ZCode plugin: side panel for the session's Bonsai task",
      "status": "reviewing",
      "bound": true,
      "platforms": [
        { "platform": "zcode", "label": "ZCode", "sessions": [ { "id": "sess_92de2f17", "current": true } ] }
      ]
    }
  ]
}
```

字段的来源和取值：

- `directory`：项目的根目录，绝对路径。由 `internal/task` 的 `FindRootFrom` 从服务拿到的目录向上找到最近的含 `.bonsai` 的祖先得到；找不到时是服务拿到的目录本身（转成绝对路径），此时 `project` 为 `false`。
- `sessionID`：调用方给出的会话 ID，原样返回，和现在的 `/state` 相同；无效的 ID 不会绑定到任何任务。
- `project`：根目录下有 `.bonsai` 目录时为 `true`。为 `false` 时 `binding` 和 `task` 是 `null`，`tasks` 是 `[]`。
- `binding`：`{ "task": <目录名> }`，没有绑定时 `null`。
- `task`：当前会话绑定的任务，没有绑定时 `null`。
  - `status` 是 `task.json` 里的原值，`statusKnown` 表示它是否是五个状态之一。
  - `skill` 是 `task.PhaseSkill(status)` 给出的阶段技能；`finished` 和未知状态是空字符串。
  - `stages` 是五个阶段按顺序的数组，`state` 在当前状态之前的是 `passed`，当前的是 `current`，之后的是 `future`；`statusKnown` 为 `false` 时 `stages` 是 `null`。
  - `base` 是原值；`baseShort` 是 `base` 的前七个字符，`base` 为空时为空。
  - `worktree` 是原值；`worktreePath` 是 worktree 的绝对路径，用 `state.js` 的 `resolveWorktreePath` 的算法原样搬过来计算：`worktree` 为空时等于 `directory`；已经是绝对路径时原样，绝对路径指 POSIX 的斜杠开头、Windows 的盘符或 UNC 共享，在任何操作系统上都这样判断；相对路径时和 `directory` 拼接并清理，结果用的分隔符跟随 `directory` 的写法。
  - `artifacts` 是存在的任务文档，按 `prd.md`、`design.md`、`implement.md` 的顺序，`path` 是相对项目根目录的路径，始终用正斜杠。
- `tasks`：全部未完成的任务，按目录名的字节序。
  - `bound` 表示它是不是当前会话绑定的那个任务。
  - `platforms` 按第 2 节的固定顺序；每个平台下的 `sessions` 按 ID 的字节序，`current` 标出 ID 等于 `sessionID` 的会话。

与现在 `extensions/openchamber/src/service.js` 的 `readState` 相比，`task` 多了 `skill`、`stages`、`baseShort`、`worktreePath` 四个字段，其余字段名和含义不变。

**编码。** 快照用 `internal/panel` 自己的结构体编码，字段不带 `omitempty`（`internal/task` 的 `Task` 带，只能用它解码，不能拿它编码）；切片在没有元素时是空的切片而不是 `nil`。Go 测试要把快照的 JSON 解码成 map，断言每个对象里该有的键都在，空列表是 `[]` 而不是 `null`。

设置过的替代：让视图自己从 `status` 算轨迹、从 `worktree` 算绝对路径（现在 `panel.js` 和 `state.js` 的做法）。这样逻辑留在 JavaScript 里，就是第二份实现；算在 Go 里，视图只负责画出来。

```ref
{"ref": "internal/task/store.go#FindRootFrom", "reason": "从服务的目录向上找项目根目录"}
{"ref": "extensions/openchamber/src/service.js#readState", "reason": "现在的快照字段：新字段之外的名称和含义不变"}
{"ref": "extensions/openchamber/src/state.js#resolveWorktreePath", "reason": "worktree 绝对路径的现有算法"}
```

## 2. 读取 `.bonsai` 的规则

核心只读。它不删除、不移动、不改写 `.bonsai` 下的任何文件，包括过期的绑定记录。下面的规则是现在 `extensions/openchamber/src/state.js` 的规则的 Go 版本，一条一条对应；`state.js` 的测试用例也一条一条对应到 Go 测试。

**会话 ID。** 1 到 128 个字母、数字、下划线或连字符。其它任何字符、空串、超长都算无效。

**记录文件名。** 绑定记录在 `.bonsai/.runtime/sessions/` 下，是普通文件，名字以 `.json` 结尾。去掉 `.json` 得到主干。依次看五个已知前缀 `claude-`、`opencode-`、`zcode-`、`mcode-`、`workbuddy-`：主干以某个前缀开头、并且去掉前缀后的剩余部分是有效的会话 ID 时，平台是这个前缀，ID 是剩余部分。否则，主干本身是有效的会话 ID 时，平台是 `unknown`，ID 是主干。再否则这个名字不是记录，忽略。所以 `claude-.json` 是平台 `unknown`、ID 为 `claude-` 的记录。

**平台。** 固定顺序和展示名：`claude` 是 `Claude Code`，`opencode` 是 `OpenCode`，`zcode` 是 `ZCode`，`mcode` 是 `MCode`，`workbuddy` 是 `WorkBuddy`，`unknown` 是 `Unknown`。`workbuddy` 在 `internal/task` 里还不存在，核心自己认识它。

**一个会话的绑定。** 候选文件名按固定顺序：`opencode-<id>.json`、`<id>.json`、`zcode-<id>.json`、`claude-<id>.json`、`mcode-<id>.json`、`workbuddy-<id>.json`。第一个存在且读得出来的文件就是记录，不管它写了什么；读不出来的文件跳过，试下一个。记录必须是 JSON 对象（不是数组、不是 `null`），并且 `task` 是字符串，否则结果是没绑定，不再试后面的候选。`task` 必须是一个单纯的任务目录名：不是空串、`.`、`..`、`archive`，不含路径分隔符、反斜杠和 NUL。然后读这个任务的 `task.json`：文件不存在、解析失败、或者状态是 `finished`，结果都是没绑定。记录原样留在磁盘上。

**`task.json` 的宽松解析。** 用 `internal/task` 的 `Task` 结构解码六个字段 `status`、`title`、`base`、`branch`、`worktree`、`finishedAt`。整个文档必须是一个 JSON 对象：是数组或 `null`、JSON 语法错误、或者六个字段里有不是字符串也不是 `null` 的值，这个任务算损坏。Go 的 `json.Unmarshal` 遇到整个文档是 `null` 会成功并留下零值，所以解码之前先看文档的第一个非空白字节是不是 `{`。字段缺失或为 `null` 时是空字符串。未知的字段忽略。损坏的任务在列表里被跳过，也不能被任何记录绑定到。

**列任务。** 读 `.bonsai/tasks/` 下的目录项，`archive` 和不是目录的项跳过，按名字的字节序。目录不存在时没有任务。状态不是 `finished` 的任务进入 `tasks`。

**分组。** 对 `sessions/` 下每个是记录文件名的普通文件取会话 ID，去重。对每个 ID 按上面「一个会话的绑定」的规则找到它胜出的记录和任务；胜出的记录的文件名前缀决定平台，无前缀是 `unknown`。只有指向现存、未损坏、未完成任务的记录进入结果。按任务分组，任务下按平台的固定顺序，平台下的会话按 ID 的字节序。

**任务文档。** `prd.md`、`design.md`、`implement.md` 三个名字，按这个顺序；存在指它是普通文件。

设置过的替代：用 `internal/task` 的 `Store.LookupBinding` 和 `Store.List`。`LookupBinding` 会删除过期的记录，并且把会话自己平台的前缀放在候选名第一位；`Store.List` 在 `task.json` 损坏时报错。两者都不是只读的使用方需要的行为，所以核心自己实现，`internal/task` 只贡献 `Task` 的结构、状态常量和 `PhaseSkill`。

```ref
{"ref": "extensions/openchamber/src/state.js#parseBindingFile", "reason": "记录文件名解析的现有规则"}
{"ref": "extensions/openchamber/src/state.js#resolveBinding", "reason": "一个会话的绑定的现有规则"}
{"ref": "extensions/openchamber/src/state.js#groupBindings", "reason": "分组规则的现有实现"}
{"ref": "extensions/openchamber/src/state.js#parseTask", "reason": "task.json 宽松解析的现有规则"}
{"ref": "extensions/openchamber/src/service.js#listTasks", "reason": "列任务时跳过损坏任务的现有做法"}
{"ref": "extensions/openchamber/test/state.test.mjs", "reason": "要逐条改成 Go 测试的现有用例"}
```

## 3. 任务文档的读取

`bonsai_doc` 工具读一个任务文档。`task` 必须是单纯的任务目录名，`name` 必须是三个名字之一；路径由这三部分拼成，不会指到 `.bonsai/tasks/` 之外。文件不是普通文件时结果是 `not-found`。文件大于 6,000,000 字节时不读就拒绝，结果是 `file-too-large`；小于时读出来，UTF-16 单位数超过 2,000,000 时结果也是 `file-too-large`。增补平面的码点算两个单位，所以数的是 `utf16.Encode` 之后的长度，不是 rune 的个数。否则结果是 `{ name, path, content }`，`path` 的形式和快照里的 `artifacts[].path` 相同。

上限的数值和判断方式沿用现在 `readArtifact` 的规则（`MAX_ARTIFACT_LENGTH = 2_000_000`，一个 UTF-16 单位至多三个 UTF-8 字节）。

```ref
{"ref": "extensions/openchamber/src/service.js#readArtifact", "reason": "文档大小上限的现有规则"}
```

## 4. `bonsai mcp` 的协议

`bonsai mcp [--directory <dir>] [--page <file>]` 在 stdio 上说 MCP。`--directory` 是服务的目录，默认是工作目录；`--page` 是 `ui://bonsai/panel.html` 要返回的 HTML 文件，可以不给。

**传输。** 每条消息是一行 JSON，以换行结束，UTF-8。stdin 上一行一条请求或通知；stdout 上一行一条应答或通知。stdout 上除了协议消息什么都不写；stderr 只在启动失败时由 `cmd/bonsai` 写一行 `bonsai: <错误>`。

**退出。** stdin 读到结尾时退出，状态码 0。收到 `SIGTERM` 或 `SIGINT` 时退出，状态码 0。写 stdout 失败（管道已关闭）时退出，状态码 0。

**消息的分派。**

| 方法 | 请求还是通知 | 应答 |
| --- | --- | --- |
| `initialize` | 请求 | 见下 |
| `ping` | 请求 | `{}` |
| `notifications/initialized` | 通知 | 无 |
| `tools/list` | 请求 | `{ "tools": [bonsai_state, bonsai_doc] }` |
| `tools/call` | 请求 | 见「工具」 |
| `resources/list` | 请求 | `{ "resources": [panel, state] }` |
| `resources/templates/list` | 请求 | `{ "resourceTemplates": [] }` |
| `resources/read` | 请求 | 见「资源」 |
| `resources/subscribe` | 请求 | `{}`；未知资源是错误 `-32002` |
| `resources/unsubscribe` | 请求 | `{}`；没有订阅时也是 `{}` |
| 其它方法 | 请求 | 错误 `-32601`，消息 `unknown method <方法>` |
| 其它方法 | 通知 | 忽略 |

没有 `id` 的消息一律不回，方法已知时也一样；有 `id` 的消息才回应答。

一行不是合法 JSON 时回 `{ "jsonrpc": "2.0", "id": null, "error": { "code": -32700, "message": "parse error" } }`。消息没有字符串类型的 `method` 时忽略。处理请求时出错回 `-32603`。错误码沿用探针用过的五个：`-32700` 解析错误，`-32601` 方法不存在，`-32602` 参数无效，`-32603` 内部错误，`-32002` 资源不存在。

`initialize` 的应答：

```json
{
  "protocolVersion": "<请求给的版本号，请求没给时是 2025-06-18>",
  "capabilities": { "tools": { "listChanged": false }, "resources": { "subscribe": true, "listChanged": true } },
  "serverInfo": { "name": "bonsai", "version": "<bonsai 的版本>" }
}
```

版本号来自 `cmd/bonsai` 的 `buildVersion()`，作为参数传进 `internal/panel`。

**工具。** 两个工具都只对面板可见（`_meta.ui.visibility` 是 `["app"]`），都标成只读、无破坏、不访问外部世界。工具的应答带两份同样的内容：`content` 里一段文本，和 `structuredContent` 里的对象。面板读 `structuredContent`。

```json
[
  {
    "name": "bonsai_state",
    "description": "The Bonsai task the calling session is bound to, and the project's unfinished tasks, read from .bonsai near this server's directory.",
    "inputSchema": { "type": "object", "properties": {}, "additionalProperties": false },
    "annotations": { "readOnlyHint": true, "destructiveHint": false, "openWorldHint": false },
    "_meta": { "ui": { "visibility": ["app"] } }
  },
  {
    "name": "bonsai_doc",
    "description": "One task doc of the project as text: prd.md, design.md or implement.md.",
    "inputSchema": {
      "type": "object",
      "properties": {
        "task": { "type": "string", "description": "Task directory name under .bonsai/tasks" },
        "name": { "type": "string", "enum": ["prd.md", "design.md", "implement.md"] }
      },
      "required": ["task", "name"],
      "additionalProperties": false
    },
    "annotations": { "readOnlyHint": true, "destructiveHint": false, "openWorldHint": false },
    "_meta": { "ui": { "visibility": ["app"] } }
  }
]
```

`bonsai_state` 没有参数。会话 ID 取 `params._meta.root_session_id`，它是非空字符串时用它；否则取 `params._meta.session_id`。先取 `root_session_id` 的理由：子代理发起的调用里 `session_id` 是子代理自己的会话，而绑定记录是派生它的顶层会话写的，子代理的面板要显示顶层会话的任务（审查时补记，代码注释里原本就有这个理由）。两者都没有时 `sessionID` 是空字符串，快照是一个没绑定的会话。`content[0].text` 是快照的紧凑 JSON，`structuredContent` 是快照本身。

`bonsai_doc` 成功时 `structuredContent` 是 `{ name, path, content }`，`content[0].text` 是文件内容。失败时是 `{ "content": [ { "type": "text", "text": "<code>" } ], "isError": true }`，`code` 是 `bad-request`、`not-found`、`file-too-large` 之一。工具名不是这两个时回错误 `-32602`，消息 `unknown tool <名字>`。

**资源。**

| URI | `name` | `mimeType` | 内容 |
| --- | --- | --- | --- |
| `ui://bonsai/panel.html` | `panel` | `text/html;profile=mcp-app` | `--page` 指向的文件，每次读取时读盘 |
| `ui://bonsai/state` | `state` | `application/json` | `{ "revision": <整数> }` |

`resources/read` 的应答是 `{ "contents": [ { "uri", "mimeType", "text" } ] }。页面资源的内容项多带一个 `_meta`：`{ "ui": { "permissions": { "clipboardWrite": {} } } }`。ZCode 的沙箱默认拒绝页面写剪贴板，宿主只按页面资源上的这个声明给 iframe 放开 `clipboard-write`（`zai-org/ZCode` 的 `packages/shared/src/mcp-apps/toolMeta.ts`，`normalizeMcpAppResourcePermissions`：键是四个权限名之一，值是对象）；没有它 Copy 按钮一律失败，2026-12-29 实机检查时看到过。没有给 `--page`、或者文件读不出来时，`ui://bonsai/panel.html` 的读取回错误 `-32002`，消息 `no page`。其它 URI 回 `-32002`，消息 `unknown resource <URI>`。

**通知。** `.bonsai` 下有变化时，对每个订阅了 `ui://bonsai/state` 的连接发：

```json
{ "jsonrpc": "2.0", "method": "notifications/resources/updated", "params": { "uri": "ui://bonsai/state" } }
```

这些格式来自探针的服务和页面（2026-12-28 在 ZCode 4.2.1 上跑通）：换行分帧、`initialize` 的应答形状、`_meta.ui.visibility`、`notifications/resources/updated` 的 `params.uri`，都是原样。

**包的分界。** `internal/mcp` 只管传输和分派：一行一行地读、按 `id` 对上应答、把方法分派给处理函数、登记每个 URI 的订阅数、串行地写 stdout。它不知道 Bonsai。`internal/panel` 提供处理函数：生成快照、读文档、读页面、以及第 5 节的变更检测。`internal/mcp` 在某个 URI 的订阅数从 0 变成 1、或者从正数变成 0 时调用 `internal/panel` 登记的回调；轮询的开始和停止由 `internal/panel` 决定。

设置过的替代：把协议和业务写在同一个包里。分开之后，协议的测试不碰文件系统，快照的测试不隔着协议写；以后别的 MCP 工具也能用 `internal/mcp`。

```ref
{"ref": "cmd/bonsai/version.go#buildVersion", "reason": "serverInfo 里的版本号"}
{"ref": "cmd/bonsai/main.go#runHook", "reason": "接收 stdin 的子命令现有的写法"}
```

## 5. 变更检测

`internal/panel` 里有一个检测器，只对 `ui://bonsai/state` 的订阅者工作。订阅数从 0 变成 1 时它启动：立刻算一次指纹作为基线，不发通知；之后每 500 毫秒算一次，和上一次不同时就更新基线、把 `revision` 加一、发一条第 4 节的通知。订阅数回到 0 时它停止，正在进行的比较做完就结束。再次启动时重新取基线。

指纹是下面这些项的哈希（路径、大小、修改时间，按路径排序后拼接）：

- 用 `FindRootFrom` 从服务的目录向上找到的根目录；找不到时记一个「没有根目录」的标记。所以 `bonsai init` 之后下一次比较就能发现。
- 根目录下 `.bonsai/tasks/` 的每一项的名字（`archive` 除外），不区分是文件还是目录。
- `.bonsai/tasks/` 下每个目录项里的四个文件：`task.json`、`prd.md`、`design.md`、`implement.md`，各自的存在、大小、修改时间。
- `.bonsai/.runtime/sessions/` 下每个普通文件的名字、大小、修改时间。

只比较这四个文件名，是因为快照只读它们；任务目录里别的文件变了，面板的内容不会变。会话目录只看普通文件，和分组的规则一致。

已知限制：修改时间的精度由文件系统决定。在一次 `bonsai task advance` 里状态从 `reviewing` 变成 `finishing`，`task.json` 的大小不变；只有在修改时间精度为一秒或更粗的文件系统上、并且两次推进落在同一个时间单位里时才会漏掉。APFS 和 ext4 的修改时间是纳秒级。

设置过的替代：fsnotify（见 prd.md 第 8 条）；比较文件内容而不是大小和修改时间（每 500 毫秒读 32 个文件，比 stat 慢两个数量级，没有收益）。

## 6. OpenChamber 的服务：转发

`extensions/openchamber/src/service.js` 不再自己读文件。它保留现在的启动方式、环境变量、令牌校验和三个 HTTP 接口，把读 `.bonsai` 的工作交给 `bonsai mcp`。

**子进程。** 服务为每个项目目录保留一个子进程：`bonsai mcp --directory <绝对路径>`，stdin 和 stdout 是管道，stderr 忽略。一个目录第一次被 `/state` 或 `/artifact` 问到时启动它的子进程，然后按顺序做三件事：发 `initialize` 并等应答（10 秒内没有应答就算失败），发 `notifications/initialized`，发 `resources/subscribe` 订阅 `ui://bonsai/state`。订阅之后那个子进程开始第 5 节的检测。请求的 `id` 在每个子进程内递增。

**最多 32 个项目。** 第 33 个目录到来时，最久没被问到的目录被丢弃：结束它的子进程，删除记录。进程结束后订阅随之消失，所以不发 `resources/unsubscribe`（审查时改：原来写的是先退订再结束）。被问到指 `/state` 或 `/artifact`，两者都更新一个目录的最近使用时间。这和现在 `MAX_DIRECTORIES` 的规则相同。

**接口的对应。**

| HTTP | MCP | 成功 | 失败 |
| --- | --- | --- | --- |
| `GET /health` | 无 | `200 { "ok": true }` | — |
| `GET /state?directory=&sessionID=` | `tools/call` `bonsai_state`，`_meta: { "session_id": <sessionID> }` | `200` 加 `structuredContent` | 见下 |
| `GET /artifact?directory=&task=&name=` | `tools/call` `bonsai_doc { task, name }` | `200 { "name", "path", "content" }` | 见下 |

- `/state` 的 `directory` 不是绝对路径：`400 { "error": "bad-directory" }`。`/artifact` 的 `directory` 不是绝对路径、`task` 不是单纯的目录名、或者 `name` 不是三个名字之一：`400 { "error": "bad-request" }`。两者都和现在一样，在调用子进程之前判断。
- 令牌不对：`401 { "error": "unauthorized" }`，和现在一样。
- `bonsai_doc` 回 `isError` 且文本是 `not-found`：`404 { "error": "not-found" }`；是 `file-too-large`：`413 { "error": "file-too-large" }`。
- 子进程启动不起来（PATH 上没有 `bonsai`）：`500 { "error": "bonsai-not-found" }`。
- 其它失败（子进程没有应答、意外退出、回了别的错误）：`500 { "error": "internal" }`。意外退出的子进程从记录里删掉，下一次请求重新启动。

**清单。** `extensions/openchamber/package.json` 的 `contributes.service` 多一项 `"permissions": { "exec": ["bonsai"] }`，其余不变。OpenChamber 的规则是服务运行哪些程序就在这一项里列出哪些：宿主把它存进授权范围，拿它和已批准的清单比较，不一样就重新请求批准，批准对话框据此写出程序的名字。宿主不拦截没列出的程序，服务以普通的 Node 子进程启动，没有预加载脚本（2026-12-30 在 2.7.3 的 `app.asar` 里核对过）。扩展更新后 OpenChamber 会为这一项请求批准一次。

**事件。** 子进程发来 `notifications/resources/updated`、并且 `params.uri` 是 `ui://bonsai/state` 时，服务调 `host.emit("bonsai/changed", { "directory": <该目录> })`。同一目录 75 毫秒内的多条通知合成一次，和现在的 `DEBOUNCE_MS` 相同。

**面板。** `extensions/openchamber/src/panel.js` 保留和宿主交互的部分（`connectHost`、`serviceRequest`、主题、剪贴板、打开链接）和界面状态（展开的文档、展开的平台、复制的反馈、预览的加载状态），绘制交给 `extensions/shared` 的视图。`/state` 回 `500` 且 `error` 是 `bonsai-not-found` 时，面板显示 `The bonsai command was not found on PATH. Install Bonsai and restart OpenChamber.`；其它失败沿用现在的文字。

```ref
{"ref": "extensions/openchamber/src/service.js#createServiceServer", "reason": "保持不变的三个 HTTP 接口和令牌校验"}
{"ref": "extensions/openchamber/src/service.js#createWatchers", "reason": "被替换的文件监听；32 个上限和 75 毫秒合并的规则从这里沿用"}
{"ref": "extensions/openchamber/src/panel.js#describe", "reason": "失败文字的现有映射"}
{"ref": "extensions/openchamber/src/panel.js#applyTheme", "reason": "主题变量写入页面的现有做法"}
```

设置过的替代：一个子进程服务所有项目，目录作为参数传给工具（Go 一侧要同时管理多个目录的订阅和轮询，资源 URI 要区分目录；这些复杂度留在了协议里，而子进程本身很轻）。服务保持现状只换面板（状态逻辑仍然有两份）。

## 7. ZCode 插件

目录 `extensions/zcode/` 是市场目录，里面是市场清单、README、构建脚本和源码；`extensions/zcode/bonsai/` 是插件目录，插件名是 `bonsai`。

`extensions/zcode/marketplace.json`：

```json
{
  "name": "bonsai-plugins",
  "plugins": [
    {
      "name": "bonsai",
      "source": "./bonsai",
      "version": "0.1.0",
      "description": "A side panel for the session's Bonsai task: status, phase track, worktree, task docs, and the project's unfinished tasks",
      "displayName": "Bonsai",
      "displayName_i18n": { "zh-CN": "Bonsai" },
      "description_i18n": {
        "zh-CN": "侧栏面板，显示当前会话的 Bonsai 任务：状态、阶段轨迹、worktree、任务文档和项目的未完成任务"
      }
    }
  ]
}
```

`extensions/zcode/bonsai/.zcode-plugin/plugin.json`：

```json
{
  "name": "bonsai",
  "version": "0.1.0",
  "description": "A side panel for the session's Bonsai task: status, phase track, worktree, task docs, and the project's unfinished tasks",
  "mcpServers": {
    "bonsai": {
      "type": "stdio",
      "command": "node",
      "args": ["${ZCODE_PLUGIN_ROOT}/server.mjs"],
      "cwd": "${ZCODE_PROJECT_DIR}",
      "env": { "ZCODE_WORKSPACE_ROOT": "${ZCODE_PROJECT_DIR}" }
    }
  },
  "ui": {
    "surfaces": [
      {
        "id": "bonsai",
        "title": { "en-US": "Bonsai", "zh-CN": "Bonsai" },
        "icon": "file-text",
        "server": "bonsai",
        "resourceUri": "ui://bonsai/panel.html",
        "availability": "session"
      }
    ]
  }
}
```

清单的形状、`ui.surfaces` 的各个字段、`cwd` 用 `${ZCODE_PROJECT_DIR}`，都是探针里跑通的写法。插件没有 hook。

**启动器 `extensions/zcode/bonsai/server.mjs`。** ZCode 用 Node 运行它。它只做一件事：启动 `bonsai mcp --page <插件目录>/panel.html`，stdio 全部继承，子进程退出时它以子进程的状态码退出；收到 `SIGTERM` 或 `SIGINT` 时转给子进程。在 PATH 上找不到 `bonsai`（`spawn` 报 `ENOENT`）时，它在 stderr 上写一行 `bonsai plugin: the bonsai command was not found on PATH; install Bonsai and restart ZCode`，以状态码 127 退出；其它启动错误写一行 `bonsai plugin: <错误>`，以状态码 1 退出。Windows 上通过 shell 启动，参数里有空格的加双引号，因为 npm 安装的 `bonsai` 是一个 `.cmd` 文件，Node 不允许不用 shell 直接启动它。

**页面 `extensions/zcode/bonsai/panel.html`。** 一个自带的 HTML 文件：样式和脚本都写在里面，由 `extensions/zcode/scripts/build.mjs` 从 `src/panel.html`、`src/panel.js` 和共享视图生成，提交入库。页面和宿主之间的消息与探针的 `panel.html` 相同：

1. `parent.postMessage({ jsonrpc: "2.0", id: 1, method: "ui/initialize", params: { appInfo: { name: "bonsai", version: "0.1.0" }, appCapabilities: {}, protocolVersion: "2026-01-26" } }, "*")`，等应答。
2. 发通知 `ui/notifications/initialized`。
3. `tools/call` `bonsai_state`，取 `structuredContent`，用共享视图画出来。
4. `resources/subscribe`，URI 是 `ui://bonsai/state`。
5. 收到 `notifications/resources/updated`、`params.uri` 是 `ui://bonsai/state` 时，再调一次 `bonsai_state`；上一次还没回来时记住，回来后再调一次。

应答按 `id` 对上，只接受 `event.source === parent` 的消息。工具结果带 `isError` 时当作失败。文档预览调 `bonsai_doc`。复制用 `navigator.clipboard.writeText`，失败时按钮显示 `Copy failed`，和 OpenChamber 面板的反馈相同。Markdown 预览里的链接点击时不让页面跳转，对 http 和 https 的地址向宿主发 `ui/open-link` 请求（`{ "jsonrpc": "2.0", "id", "method": "ui/open-link", "params": { "url" } }`），宿主在它内置的浏览器面板里打开并回 `{}`（2026-12-30 用户实测在侧边栏打开）；其它协议的地址不处理。页面不调 `window.open`：插件 iframe 的 `sandbox` 没有 `allow-popups`，调用会被静默拦截（审查时改，原来写的是 `window.open(url, "_blank", "noopener")`）。`ui/initialize` 的应答里 `hostContext.theme.mode` 是 `light` 或 `dark` 时，页面把它设为 `color-scheme`；没有时跟随系统设置。

设置过的替代：清单直接写 `"command": "bonsai"`，不要启动器（找不到 `bonsai` 时只有一个 `spawn ENOENT`，用户不知道该装什么；页面路径也没法传）。页面嵌进 Go 二进制（页面属于插件；二进制要增加几百 KB）。

## 8. 共享视图

`extensions/shared/src/view.js` 把快照画成一棵由普通对象组成的元素树，`extensions/shared/src/dom.js` 把这棵树变成 DOM，`extensions/shared/src/view.css` 是样式。这个目录没有 `package.json`，不依赖任何包；它的测试只靠 Node。

**元素树。** 一个节点是 `{ tag, props, children }`。`h(tag, props, ...children)` 返回一个节点：`children` 是拍平的数组，元素是节点或字符串，`null`、`undefined`、`false` 跳过，数字转成字符串。`props` 里 `class` 是类名，`on` 开头且值是函数的属性是事件监听，值是 `true` 的属性只设名字不设值，`null`、`undefined`、`false` 的属性跳过，其它值转成字符串设为属性。只有一个例外：`props.html` 是一段已经渲染好的 HTML 字符串，`mount` 用 `innerHTML` 放进去；它只给 Markdown 预览用，内容来自 `markdown-it` 且 `html: false`。

**`cards(snapshot, ui)` 返回卡片的数组**，按顺序：

- `project` 为 `false`：只有一张卡片，内容是 `Not a Bonsai project. Run bonsai init here to track tasks.`，其中 `bonsai init` 是 `<code>`。
- 否则先是一张 `Task` 卡片。有绑定的任务时：第一行是任务目录名和状态徽标（`statusKnown` 为 `false` 时徽标是 `unknown` 的样式）；然后是标题；然后是轨迹：五个阶段各显示一个记号和阶段名，`✓ planning`、`✓ coding`、`● reviewing`、`○ finishing`、`○ finished`，已走过的、当前的、未到的三种状态各有样式，当前阶段加重，放不下时整行换行；`skill` 非空时当前阶段名后面接着 ` · ` 和 `skill`。（2026-12-29 实机检查后改：之前只有记号、不留阶段名，用户看不出之前完成了什么、后面还有什么。）没有绑定时卡片里只有一句 `No task is bound to this session. Run /bonsai-start to bind one.`，其中 `/bonsai-start` 是 `<code>`。
- 有绑定的任务时接着 `Location` 卡片，三行：`branch`（空时显示 `—`）、`worktree`（`worktree` 的值，空时显示 `main checkout`；旁边的 Copy 按钮复制 `worktreePath`）、`base`（`baseShort`，空时显示 `—`，完整值放在提示文字里）。
- 再接着 `Task docs` 卡片：每个文档一行，按钮里是折叠符号（`▸` 或 `▾`）和文件名，下一行是路径和一个 Copy 按钮；展开时下面是预览（`ui.preview.status` 是 `ready` 或 `reloading` 时是 `props.html` 为渲染结果的元素，`loading` 时是 `Loading…`，`error` 时是 `ui.preview.note`）。`artifacts` 为空时是 `No task docs yet.`。
- 最后总是 `Unfinished tasks` 卡片：每个任务第一行是目录名、状态（空时 `—`）、平台徽标；第二行是标题；展开的平台下面是会话列表。徽标、提示、展开列表的元素和类名沿用现在 `platformsView` 和 `sessionGroup` 的结构。`bound` 的任务带 `bound` 类。`tasks` 为空时是 `No unfinished tasks.`。

**`ui` 是宿主给的界面状态和回调：**

```js
{
  expandedDoc: "prd.md" | null,
  preview: { status: "idle" | "loading" | "ready" | "reloading" | "error", html: "", note: "" },
  expandedPlatforms: Set<string>,      // 元素是 "<任务目录>/<平台>"
  copied: { key: "<路径或会话 ID>", label: "Copied" | "Copy failed" } | null,
  on: {
    toggleDoc(name),
    togglePlatform(taskDir, platform),
    copy(key),
    retry(),
  },
}
```

`ui.preview.html` 是宿主用 markdown-it 渲染好的 HTML；共享视图自己不渲染 Markdown，所以它在没有 `node_modules` 的环境里也能测试。

**文字。** 卡片标题是 `Task`、`Location`、`Task docs`、`Unfinished tasks`。按钮是 `Copy`，按下之后是 `Copied` 或 `Copy failed`。当前会话的标记是 `this session`。多于一个会话的平台徽标是 `<平台名> ×<数量>`。

**样式。** 变量沿用现在 `panel/index.html` 的 `:root`：`--bg`、`--fg`、`--muted`、`--border`、`--hover`、`--primary`、`--primary-fg`、`--font`、`--font-size`、`--radius`，默认值相同。每张卡片是一个带边框、圆角和内边距的块，卡片标题在上面，卡片之间有间距。OpenChamber 的页面把 `view.css` 作为独立的样式表文件引入，主题变量由 `applyTheme` 写入；ZCode 的构建把 `view.css` 作为文本打进脚本，页面加载时插进一个 `<style>`。

设置过的替代：视图直接创建 DOM 元素（现在 `h` 的做法；Node 里没有 DOM，测试不了）。把 Markdown 渲染放进共享视图（共享视图就要依赖 markdown-it，测试也要 `node_modules`）。

```ref
{"ref": "extensions/openchamber/src/panel.js#h", "reason": "现在直接创建 DOM 的 h 函数，改成生成元素树"}
{"ref": "extensions/openchamber/src/panel.js#platformsView", "reason": "徽标、提示和展开列表的元素结构"}
{"ref": "extensions/openchamber/src/panel.js#sessionGroup", "reason": "展开的会话列表的元素结构"}
{"ref": "extensions/openchamber/panel/index.html", "reason": "样式变量的默认值和现有样式"}
```

## 9. `internal/task` 的改动

`internal/task/task.go` 增加一个导出的函数：

```go
// PhaseSkill returns the phase skill that runs status, and whether there is
// one: finished and a status outside the lifecycle have none.
func PhaseSkill(status string) (string, bool)
```

它查现有的 `phaseSkill` 表；`SessionLine` 可以改为调用它，也可以继续直接查表。`internal/task` 没有其它改动。

## 10. 文件布局

新增：

- `internal/mcp/`：传输、分派、订阅登记，和测试。
- `internal/panel/`：快照、绑定解析、分组、文档、变更检测、处理函数，和测试。
- `cmd/bonsai/mcp.go`：`mcp` 子命令；`cmd/bonsai/mcp_test.go`。
- `extensions/shared/src/view.js`、`extensions/shared/src/dom.js`、`extensions/shared/src/view.css`；`extensions/shared/test/view.test.mjs`。
- `extensions/zcode/`：`marketplace.json`、`README.md`、`package.json`、`package-lock.json`、`scripts/build.mjs`、`src/panel.html`、`src/panel.js`、`bonsai/.zcode-plugin/plugin.json`、`bonsai/server.mjs`、`bonsai/panel.html`、`test/launcher.test.mjs`、`test/manifest.test.mjs`。`package.json` 的开发依赖是 `esbuild` 0.28.2 和 `markdown-it` 15.2.2，版本和 OpenChamber 扩展的相同。

修改：

- `cmd/bonsai/main.go`：`run` 分派 `mcp`，`rootUsage` 加一行 `mcp     MCP server for the Bonsai panels: run by the panel hosts, not by hand`。
- `internal/task/task.go`：`PhaseSkill`；可能还有 `session.go` 里对它的调用。
- `extensions/openchamber/src/service.js`：第 6 节的转发。
- `extensions/openchamber/src/panel.js`：宿主交互加共享视图。
- `extensions/openchamber/panel/index.html`：只留页面骨架、对 `main.js` 和 `main.css` 的引用；样式移到 `extensions/shared/src/view.css`。
- `extensions/openchamber/panel/main.js`、`extensions/openchamber/service/main.js`：重建；新增 `extensions/openchamber/panel/main.css`。
- `extensions/openchamber/scripts/build.mjs`：输出多一个 `panel/main.css`。
- `extensions/openchamber/package.json`：`test` 脚本的文件列表。
- `extensions/openchamber/test/service.test.mjs`、`test/manifest.test.mjs`：按第 11 节改写。
- `extensions/openchamber/README.md`、`README.md`：见第 12 节。
- `scripts/verify.sh`：第六项。

删除：

- `extensions/openchamber/src/state.js`、`extensions/openchamber/test/state.test.mjs`、`extensions/openchamber/test/no-recursive-watch.cjs`。

## 11. 测试

**Go。** `internal/panel` 的测试在临时目录里搭 `.bonsai`，断言第 1、2、3 节的规则，并断言只读：每个带过期记录的场景结束后记录文件仍在；一次快照前后目录树一致。`internal/panel` 的协议测试不经过进程，直接把请求行写进服务、从服务读应答行，断言第 4 节：会话 ID 的取法、订阅数从 0 到 1 时开始检测、改文件后 2 秒内收到一条通知、退订后不再收到、`tools/list` 的可见性。`internal/mcp` 的测试覆盖分帧、`id` 对应、错误码和订阅计数。`cmd/bonsai` 的测试覆盖 `--directory`、`--page` 和用法。

**Node。** 测试都只用 Node 和 Go，不依赖 `node_modules`。需要二进制的测试自己把二进制构建到临时目录（`go build -o <临时目录>/bonsai ./cmd/bonsai`，工作目录是仓库根目录，由测试文件的位置推出），并把它所在目录放在子进程 PATH 的最前面；这样测的永远是当前代码，不是 PATH 上可能过期的那个二进制。

- `extensions/zcode/test/launcher.test.mjs`：经 `bonsai/server.mjs` 启动，走 `initialize`、`resources/read`、`tools/call`；PATH 上没有 `bonsai` 时的退出码和 stderr。
- `extensions/zcode/test/manifest.test.mjs`：清单和市场清单的规则。
- `extensions/shared/test/view.test.mjs`：第 8 节的元素树。
- `extensions/openchamber/test/service.test.mjs`：第 6 节；用一个假的宿主回调对象接收 `emit`，和现在相同。
- `extensions/openchamber/test/manifest.test.mjs`：现有规则，加上三条：`panel/main.css` 存在，`panel/index.html` 引用它，`service.permissions.exec` 等于 `["bonsai"]`。

`scripts/verify.sh` 的第六项改名，注释说明它需要 Go：

```sh
echo "== extension tests =="
# The five files are named one by one: a glob with no match would let
# node --test pass with nothing run. They need node and go, not node_modules:
# the service and launcher tests build the bonsai binary into a temporary
# directory and put it first on the child's PATH.
if command -v node >/dev/null 2>&1; then
  if node --test extensions/shared/test/view.test.mjs extensions/zcode/test/launcher.test.mjs extensions/zcode/test/manifest.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs; then echo "verify.sh: extension tests ok"; else ext=FAIL; echo "verify.sh: extension tests FAIL"; fi
else
  ext='skipped (node not found)'
  echo "verify.sh: extension tests skipped, node not found"
fi
```

汇总行和退出规则里的名称随之从 `openchamber extension tests` 改成 `extension tests`。

## 12. README

主 `README.md` 在 Install 之后、Philosophy 之前加一小节 `Extensions`：两三句话，说明 Bonsai 有两个可选的侧栏面板（OpenChamber 和 ZCode），显示当前会话的 Bonsai 任务，是增强功能不是工作流的一部分，安装方法见 `extensions/openchamber/README.md` 和 `extensions/zcode/README.md`。措辞由主会话在编码阶段按 `writing-for-users` 技能写，本文不预先写。

`extensions/zcode/README.md`：面板显示什么、安装（市场目录是 `extensions/zcode`，插件名是 `bonsai`，`bonsai` 命令必须在 PATH 上，ZCode 里「插件市场 → 添加 → 添加插件市场」然后安装）、更新（先刷新市场再更新插件）、开发（`npm ci`、`npm run build`、`npm test`）。

`extensions/openchamber/README.md`：Install 一节写明 `bonsai` 命令必须在 PATH 上；Development 一节写明测试需要 Go；`What the panel shows` 按四张卡片改写。

设置过的替代：在主 README 里写完整的安装和功能说明（用户决定只提到，不展开）。
