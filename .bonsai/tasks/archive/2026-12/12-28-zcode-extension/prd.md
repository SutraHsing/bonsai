Process: coder: dispatch · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — ZCode 侧栏面板，以及两个面板共用的 Go 核心

## Goal

给 ZCode 做一个插件，在侧栏里显示当前会话绑定的 Bonsai 任务：任务目录、状态、已经走过哪些状态、当前状态对应的阶段技能、分支、worktree、base、任务文档及其预览，以及项目里全部未完成任务和绑定它们的 coding agent 平台。会话本身是流式的，这些信息跟着任务走，应当随时可见，不必在会话里翻找。

支撑这个面板的任务状态逻辑用 Go 写，放在 `bonsai` 二进制里，以 MCP 服务的形式提供，命令是 `bonsai mcp`。ZCode 插件和现有的 OpenChamber 扩展都从这同一个服务取状态，两个面板用同一份视图代码绘制同样的内容。任务合入 `main` 之后，读任务状态的逻辑只有 Go 这一份，视图只有一份。

面板内容是四张卡片，每张卡片有自己的标题和边距，卡片之间留间距：

```text
┌ Task ────────────────────────────────────┐
│ 12-28-zcode-extension         planning   │
│ ZCode plugin: side panel for the         │
│ session's Bonsai task                    │
│ ✓ ✓ ● ○ ○   reviewing · bonsai-review    │
└──────────────────────────────────────────┘
┌ Location ────────────────────────────────┐
│ branch     zcode-extension               │
│ worktree   ../bonsai-worktrees/12-28-… Copy│
│ base       96acf92                       │
└──────────────────────────────────────────┘
┌ Task docs ───────────────────────────────┐
│ ▸ prd.md       .bonsai/tasks/12-28-… Copy │
│ ▸ design.md    .bonsai/tasks/12-28-… Copy │
│   点文件名展开 Markdown 预览              │
└──────────────────────────────────────────┘
┌ Unfinished tasks ────────────────────────┐
│ 12-28-zcode-extension planning [ZCode]   │
│   ZCode plugin: side panel …             │
│ 12-22-workbuddy-platform reviewing       │
│   [Claude Code] [ZCode ×2]               │
│   Support WorkBuddy as a Bonsai platform  │
└──────────────────────────────────────────┘
```

- Task 卡片里，轨迹是一行：五个记号，后面是当前状态和它的阶段技能。
- Unfinished tasks 卡片保留现在的平台徽标：点徽标展开该平台的会话 ID，每个 ID 有 Copy 按钮，当前会话标 `this session`。
- 面板只读：不绑定、不推进、不归档、不写任何文件；按钮只做展开、复制、重试。
- `.bonsai` 下有变化时，面板在一秒内更新，不需要重新打开。
- 标签文字是英文，和 Bonsai 的其它文字一致。
- 主 README.md 用一小节提到这两个面板，定位是增强功能，具体说明在各自目录的 README 里。

## Non-goals

- 不做 Progress 卡片（base 之后的提交数、改了但没提交的文件数）。用户在 2026-12-29 决定去掉：改了哪些文件和 git 的状态通常由 coding agent 平台负责，Bonsai 专注在任务自身附带的能力和资产上。为它准备的「页面每 5 秒自己取一次状态」随之取消。
- 不显示审查轮数和打回次数。用户最想要这一项，但工作量大，留到以后；从会话记录推导的版本在 `12-21-transcript-trail`。
- 不为 MCode 写面板。它是 `12-28-mcode-task-panel`；这个任务做出的核心和视图就是它以后要用的东西。
- 不把插件打进 npm 包，也不给 `bonsai` 加注册插件市场的子命令。安装方式见 Decisions and reasons 第 12 条；npm 分发以后单独开任务。
- 不显示会话此刻正在执行的技能或步骤。轨迹后面的技能名由任务状态推出，不是实际执行到的技能。
- 不改 `task.json` 的格式、绑定记录的格式、CLI 现有命令的行为、hook、技能、子代理定义、AGENTS.md 和 `docs/`。
- 不改 `internal/task` 里 `LookupBinding` 的行为。它会删除过期的绑定记录，面板的核心不能用它来读；核心自己读记录，并且不删。
- 不引入 MCP SDK 和任何第三方 Go 依赖，`go.mod` 保持零依赖；不用 fsnotify。
- 不在 `internal/task` 里加 WorkBuddy 前缀。那是 `12-22-workbuddy-platform` 的范围；面板包自己识别 `workbuddy-` 前缀，和现在 `state.js` 的做法一样。

## Current state and facts

**ZCode 的面板机制**

以下事实来自 2026-12-28 的探针插件（在 ZCode 桌面版 4.2.1、运行时 `zcode` 0.18.4 上实测）和开源仓库 `zai-org/ZCode` 的源码（提交 `82a618d`，对应 v4.2.0）。

- 插件在 `.zcode-plugin/plugin.json` 里用 `ui.surfaces` 声明一个侧栏面板：`id`、`title`、`icon`、`server`、`resourceUri`（必须以 `ui://` 开头）和 `availability`（必须是 `"session"`）。`server` 必须是同一个清单里 `mcpServers` 声明的服务。探针的面板按这个方式渲染成功。
- 页面是一个 HTML 资源，由插件的 MCP 服务以 `text/html;profile=mcp-app` 提供，显示在沙箱 iframe 里。页面只能通过 MCP Apps 的桥和自己的服务通信：`ui/initialize`，然后 `tools/call`、`resources/read`、`resources/subscribe`。页面只能调用 `_meta.ui.visibility` 含 `"app"` 的工具。
- 会话 ID 不能在配置时取得：清单里写 `${ZCODE_SESSION_ID}` 会报错，服务进程的环境变量和 `initialize` 请求里也没有会话 ID。但每一次 `tools/call` 都带 `_meta`，其中有 `session_id`（发起调用的会话）、`root_session_id`（只在子代理的调用里出现，是派生它的顶层会话）、`trace_id`、`span_id`、`runtime_scope`、`workspace_path`。`initialize`、`tools/list`、`resources/read`、`resources/subscribe` 都不带 `_meta`。探针里，面板调用的 `_meta.session_id` 和 Bash 环境里的 `ZCODE_SESSION_ID`、hook 收到的会话 ID、绑定记录文件名 `zcode-<id>.json` 是同一个值。
- `resources/subscribe` 之后，服务发的 `notifications/resources/updated` 能到达页面。探针里每 3 秒一条，一条都没丢，页面收到后可以再调用工具。
- 第三方插件的服务进程按会话各启一个，`isolation` 声明被忽略。插件按用户安装，所以每个工作区的每个会话都会启动它。探针安装后，7 个打开的会话各连了一个，没开面板的连接在 0.5 秒到 300 秒之间被 ZCode 自己断开。
- 关闭面板或页面重新加载时，宿主会对页面订阅过的每个资源向服务发 `resources/unsubscribe`（源码 `packages/ui/src/plugin-ui/app/pluginUiHostController.ts` 的 `dispose` 和 `attachPort`，以及同目录的 `pluginUiResourceSubscriptions.ts`）。源码注释说明这一步不保证送达，会话关闭时服务进程结束是最终的保证。通知只投给订阅过的页面。探针没有测过关面板这一步。
- 服务进程的工作目录是清单里 `cwd` 写的 `${ZCODE_PROJECT_DIR}`，也就是工作区的根目录。它的环境变量是运行时自己的环境变量：`"command": "node"` 可用，PATH 末尾追加了 ZCode 自带的 Node 目录；在这台机器上，探针的服务进程记录的 PATH 里也有 `/Users/sutra/go/bin`，`bonsai` 就装在那里。服务的环境变量里没有会话 ID，也没有 `ZCODE_OFFICIAL_ENDPOINT_TOKEN`（hook 的环境变量里有，它是一个凭据）。

**ZCode 安装插件的机制**

- ZCode 从插件市场安装插件。一个市场是一个目录，里面有 `marketplace.json` 列出插件，每个插件是它的一个子目录，子目录名等于清单里的 `name`。市场的来源可以是目录：`~/.zcode/cli/plugins/known_marketplaces.json` 里探针所在的市场的 `source` 是 `{"source": "directory", "path": "…"}`。市场名没有必须以 `dev-` 开头的规则，那只是 plugin-creator 技能给临时市场起名的习惯（2026-12-29 在 ZCode 源码的 `marketplace.ts` 里核对过，没有这条规则）。
- 用户在界面里选「插件市场 → 添加 → 添加插件市场」，粘贴市场目录的路径，然后在「个人」里找到插件点「安装」。安装时 ZCode 把插件复制到 `~/.zcode/cli/plugins/cache/<市场>/<插件>/<版本>/`；之后源目录的改动要经过「刷新市场」和「更新」才生效。
- 随应用发布的 `plugin-creator` 技能（0.1.1）描述的就是这条路径，并说明普通桌面用户不安装全局的 `zcode` 命令行，所以安装步骤只依赖界面操作。

**OpenChamber 扩展现状（`main`，提交 `fae6241`）**

- 目录 `extensions/openchamber/`：`src/state.js`（317 行，纯逻辑）、`src/service.js`（450 行，回环 HTTP 服务和文件监听）、`src/panel.js`（538 行，视图和 SDK 调用混在一起）、`panel/index.html`（473 行，页面和样式）、构建产物 `panel/main.js` 和 `service/main.js`（已提交）、测试 `test/state.test.mjs`、`test/service.test.mjs`、`test/manifest.test.mjs`、辅助文件 `test/no-recursive-watch.cjs`。
- `/state` 返回的快照是 `{ directory, sessionID, project, binding, task, tasks }`。`task` 带目录、标题、状态、base、branch、worktree、finishedAt、statusKnown 和存在的任务文档；`tasks` 每项带目录、标题、状态、`bound` 和按平台分组的会话 `platforms`（`12-29-openchamber-agent-badges` 加的）。`sessionID` 原样返回请求里的值。
- 服务启动时从环境变量读端口和令牌，每个请求都校验令牌。`/state` 的 `directory` 不是绝对路径时回 400，`error` 是 `bad-directory`；`/artifact` 的参数不对时回 400，`error` 是 `bad-request`；`/artifact` 不要求之前请求过 `/state`。最多为 32 个项目保留监听，最久没被问到的先丢弃。
- 面板没有分卡片：任务、Location、Task docs 用二级标题连成一串，样式都写在 `panel/index.html` 里。
- 面板的说明只在 `extensions/openchamber/README.md` 里；主 `README.md` 没有提到任何面板或扩展。
- OpenChamber 的服务入口必须是 JavaScript：清单的 `service.runtime` 现在只接受 `"host"`，由 OpenChamber 自带的 Node 启动，环境变量只保留 PATH、HOME、临时目录和区域设置，再加 `OPENCHAMBER_SERVICE_PORT`、`OPENCHAMBER_SERVICE_TOKEN` 等。
- 宿主怎么启动服务、怎么对待 `service.permissions.exec`（2026-12-30 在 OpenChamber 2.7.3 的 `app.asar` 里核对）：服务以普通的 Node 子进程启动（`spawn(process.execPath, [入口文件], { cwd, env, stdio })`），没有预加载脚本，不拦截 `child_process`，所以服务可以启动 `bonsai mcp`。清单里的 `service.permissions.exec` 被存进授权范围（`~/.config/openchamber/extensions.json` 的 `capabilityScopes`），宿主拿它和已批准的清单比较，不一样就重新请求批准；OpenChamber 的扩展文档要求服务把运行的程序列在这一项里，批准对话框据此写出程序的名字。现在已安装的扩展这一项是空的，清单里也没有 `permissions`。
- 正在运行的 Bonsai 服务进程（2026-12-29 20:27 启动）的 `PATH` 来自登录 shell，最后一项是 `/Users/sutra/go/bin`，用这个 `PATH` 能解析到 `bonsai`。

```ref
{"ref": "extensions/openchamber/src/state.js#resolveBinding", "reason": "当前会话绑定的解析规则：候选名顺序固定，第一个可读记录胜出，损坏或过期即无绑定"}
{"ref": "extensions/openchamber/src/state.js#groupBindings", "reason": "按任务和平台分组全部绑定记录的规则，Go 核心要算出同样的结果"}
{"ref": "extensions/openchamber/src/state.js#PLATFORMS", "reason": "六个平台的展示名和固定顺序"}
{"ref": "extensions/openchamber/src/service.js#readState", "reason": "现在的快照形状，Go 核心的快照以它为基础"}
{"ref": "extensions/openchamber/src/service.js#createServiceServer", "reason": "OpenChamber 面板依赖的 HTTP 接口、状态码和令牌校验，保持不变"}
{"ref": "extensions/openchamber/src/panel.js#taskView", "reason": "现在的任务区没有分卡片"}
{"ref": "extensions/openchamber/src/panel.js#platformsView", "reason": "平台徽标和展开会话 ID 的现有行为，共享视图要保留"}
{"ref": "extensions/openchamber/panel/index.html", "reason": "现在的页面和样式"}
{"ref": "extensions/openchamber/test/state.test.mjs", "reason": "纯逻辑的现有测试，用例逐条改写成 Go 测试"}
{"ref": "extensions/openchamber/test/service.test.mjs", "reason": "服务测试的现有结构"}
```

**Go 侧可以共用的代码**

- `internal/task` 的 `Task` 结构和五个状态常量是 `task.json` 的契约；`phaseSkill` 把前四个状态映射到阶段技能（planning 对应 `bonsai-plan`，coding 对应 `bonsai-code`，reviewing 对应 `bonsai-review`，finishing 对应 `bonsai-finish`，finished 没有对应），SessionStart hook 打印的那一行里的技能名就查的是它，但它没有导出。
- `Store.List` 读全部任务，但 `task.json` 损坏时报错、没有任务目录时也报错；面板需要的是跳过损坏的任务、把缺失当作没有任务，所以核心自己列任务，只用 `Task` 解码。
- `LookupBinding` 会删除指向不存在或已完成任务的记录，并且把会话自己平台的前缀放在候选名第一位。面板只读，不能用它的行为。
- `FindRootFrom` 从一个目录向上找最近的含 `.bonsai` 的祖先目录。
- `cmd/bonsai/main.go` 的 `run` 按第一个参数分派子命令，现在有 `init`、`update`、`task`、`hook`；`rootUsage` 列出它们。`--help` 在这个 CLI 里不是特殊参数：`bonsai task advance --help` 打印用法后以 1 退出。
- `go.mod` 没有任何依赖，Go 版本 1.25.5。PATH 上的 `bonsai`（`/Users/sutra/go/bin/bonsai`）是从 `main` 手工安装的，3,919,202 字节。

```ref
{"ref": "internal/task/task.go#Task", "reason": "task.json 的结构，核心用它解码"}
{"ref": "internal/task/task.go#phaseSkill", "reason": "状态到阶段技能的映射，核心需要它"}
{"ref": "internal/task/store.go#Store.List", "reason": "现有列表在损坏和缺失时的行为，与面板需要的不同"}
{"ref": "internal/task/session.go#LookupBinding", "reason": "它会删除过期记录，面板不能用它"}
{"ref": "internal/task/session.go#bindingNames", "reason": "CLI 的候选名顺序：会话自己的前缀优先"}
{"ref": "internal/task/session.go#validSessionID", "reason": "会话 ID 的字符规则，与 state.js 一致"}
{"ref": "internal/task/store.go#FindRootFrom", "reason": "向上找项目根目录"}
{"ref": "cmd/bonsai/main.go#run", "reason": "子命令分派，新子命令加在这里"}
```

**测试与构建**

- `sh scripts/verify.sh` 是项目的统一检查，共六项：gofmt、go vet、go build、go test、npm 测试、OpenChamber 扩展测试。第六项逐个点名三个测试文件，只需要 Node 和已提交的文件，不依赖 `node_modules`。CI 在三个操作系统上运行同一个脚本。
- 扩展用 esbuild 构建，产物提交入库，确定性由单独的命令检查（`extensions/openchamber/README.md` 的 Development 一节）。

```ref
{"ref": "scripts/verify.sh", "reason": "统一检查脚本，第六项要随测试文件的变化而改"}
{"ref": "extensions/openchamber/scripts/build.mjs", "reason": "现有产物的构建方式"}
{"ref": "extensions/openchamber/package.json", "reason": "构建和测试的脚本入口"}
```

**测量结果（2026-12-28，这台机器）**

- 轮询：`.bonsai` 下 32 个文件每轮 stat 一共 26 微秒。500 毫秒一轮占单核 0.005%。
- fsnotify v1.10.1：`go.mod` 加入第一个依赖并带来 `golang.org/x/sys`；二进制增加 143 KB；不递归，每个任务目录要单独加监听；macOS 上每次写入多一个 CHMOD 事件。
- git：`git rev-list --count` 8.4 毫秒，`git status --porcelain` 11.0 毫秒（各测五次取最小值，323 个被跟踪的文件）。Progress 卡片的数字只能从这两条命令来，而文件改动在 `.bonsai` 下不留痕迹，所以它需要页面定期取状态；这是它被去掉之外的另一层代价。

**ZCode 实机检查（2026-12-29 到 2026-12-30，用户在 ZCode 里看，主会话在 stdio 上量）**

- 第一轮：面板空白，ZCode 报 `plugin-ui: ui/initialize handshake timed out`，原因和修正见决定 20。
- 第二轮：四张卡片按顺序显示；轨迹只有记号、Copy 一律 `Copy failed`、文档预览停在 `Loading…`，原因和修正见决定 21。
- 第三轮（2026-12-30，更新插件并重启 ZCode 之后，用户确认）：轨迹显示五个阶段的名字，Copy 显示 `Copied`，点开 `prd.md` 看到渲染后的内容。
- 更新插件不会换掉正在运行的服务进程：2026-12-30 更新前有四个 `bonsai mcp` 进程是 22:49 启动的，运行的还是重建前的二进制，所以要重启 ZCode。服务每次 `resources/read` 页面都从磁盘读，重装的插件目录里的新页面不需要重启服务。
- 实时更新，服务这一侧：主会话用 stdio 订阅 `ui://bonsai/state`，建和删一个临时任务目录各在不到一个轮询周期（500 毫秒）内收到一条 `notifications/resources/updated`，每次变化一条，没有重复。
- 实时更新，页面这一侧（2026-12-30，用户确认）：临时任务 `zz-live-check` 出现在 Unfinished tasks 卡片里，删除后消失。

**OpenChamber 实机检查（Z2，2026-12-30，用户做的）**

- 用户把 `~/.config/openchamber/extensions.json` 的 `paths` 第三项从主检出换成了工作树的 `extensions/openchamber`（09:57），重启 OpenChamber 后批准了一次：授权范围里 `bonsai-task` 的 `service.exec` 变成 `["bonsai"]`，和决定 22 预期的一样。`paths` 的前两项是不存在的旧工作树路径，没有动。
- 服务进程（10:00:20 启动）运行工作树的 `service/main.js`，它启动了 `bonsai mcp --directory /Users/sutra/dev/ai/go/bonsai` 子进程。
- 用户报告：面板正常工作，布局和 ZCode 面板完全一致。Z2 里的复制、展开会话 ID、改 `task.json` 后更新没有单独报告。
- 合入之后要把 `paths` 的第三项换回 `/Users/sutra/dev/ai/go/bonsai/extensions/openchamber`：任务归档时工作树会被删除，不换回来扩展就找不到文件。

**实机检查后确认的三件事（2026-12-30）**

- 确认框：`build` 模式（界面上的「变更前确认」）下面板调用工具要用户确认。用户在新会话里试了：面板第一次加载时没有提示，之后每一次刷新和每一次打开文档都要确认，提示是「等待确认 mcp__plugin_bonsai_bonsai_bonsai_doc」这类对插件 MCP 工具的调用（客户端日志里该会话是 `"mode":"build"`；会话库 `session.permission` 列对三个会话都记 `yolo`，不是权威来源）。原因是宿主把面板发起的 `tools/call` 当作模型的工具调用来授权，`bonsai_state` 和 `bonsai_doc` 各算一次。yolo 模式下没有提示。用户决定先接受这个行为，不在这个任务里处理；要减少确认得把状态改成资源读取，或者查 ZCode 有没有按工具「总是允许」的设置，都超出本任务的范围。
- 链接：最初用户实测点不动，只显示成蓝色，也没有右键菜单可以复制链接。原因在 ZCode 宿主：插件 iframe 的 `sandbox` 是 `allow-scripts allow-same-origin allow-forms`，没有 `allow-popups`，页面里的 `window.open` 被静默拦截，而 design.md 第 7 节和 `panel.js` 当时用的正是 `window.open`。宿主提供的正规途径是 MCP Apps 的 `ui/open-link` 请求（`{ jsonrpc, id, method: "ui/open-link", params: { url } }`），宿主只放行 http 和 https，打开后回 `{}`（`pluginUiHostAppHandlers.ts` 的 `bridge.onopenlink`）。按决定 24 改过之后，用户实测 `example` 链接在 ZCode 侧边栏的浏览器面板里打开；相对链接不处理，右键菜单在沙箱里不可用。
- 剪贴板：ZCode 的沙箱默认拒绝页面写剪贴板，页面资源的 `resources/read` 内容项声明 `_meta.ui.permissions.clipboardWrite` 之后放开（决定 21b），实机确认 Copy 按钮可用。
- 探针阶段在一个工作区里，服务的启动报过 `spawn node ENOENT`，原因没有确定；正式插件的三轮实机检查里服务都正常启动。

**仓库里相关的未完成任务**

- `12-22-workbuddy-platform`（reviewing）：在 Go 侧加入 `workbuddy` 前缀和它的候选名。
- `12-28-mcode-task-panel`（planning）：MCode 的面板。
- `12-21-transcript-trail`（planning）：从会话记录推导审查轮数和状态变化。

## Decisions and reasons

1. **共享的层级是 B：两个面板共用一个核心和一份视图，不为将来的平台做抽象。** 用户的决定（2026-12-28）。再多接一个平台时，再按它的需要调整抽象的程度。设置过的替代：A，每个面板各自完整实现（同一段逻辑写两遍，改一处漏一处）；C，现在就为任意数量的平台设计插件框架（没有第三个使用者，设计不出它的接口）。

2. **核心用 Go 写，放在 `bonsai` 二进制里。** 用户的决定，理由有两条：Go 是用户熟悉的语言；一部分逻辑和 CLI 共用实现，不会和 CLI 漂移。设置过的替代：核心继续用 JavaScript（和 CLI 没有任何共享，`state.js` 里对 `task.json` 和绑定记录的理解是第二份实现）；单独的 Go 二进制（多一个要安装、要发布的东西）。

3. **核心以 MCP 服务的形式提供，命令是 `bonsai mcp`，不是单独的二进制，也不是另一种协议。** ZCode 的面板只能通过 MCP 和服务通信，所以 MCP 服务是必须有的；OpenChamber 的服务入口必须是 JavaScript，它可以把请求转给同一个服务。一个服务、一种协议，随现有的二进制一起发布。设置过的替代：给 OpenChamber 另做一个回环 HTTP 的 Go 服务（两种协议，两套测试）；单独的二进制（同第 2 条）。

4. **代码分两个包：`internal/mcp` 是 JSON-RPC 在 stdio 上的分帧、请求分派和资源订阅的登记，`internal/panel` 是快照、只读的绑定解析、变更检测和面板的服务；`cmd/bonsai/main.go` 加 `mcp` 子命令。** 协议部分不含任何 Bonsai 的概念，以后别的工具也能用它；Bonsai 的读法集中在一个包里。`internal/task` 只增加一个导出的函数 `PhaseSkill`：它返回某个状态的阶段技能名，查的是现有的 `phaseSkill` 表，这样 hook 打印的和面板显示的来自同一张表。设置过的替代：把快照放进 `internal/task`（那个包是 `task.json` 的唯一写入者，混进一个只读的使用方会让它的职责不清）；不分包（协议和业务读在一起，测试要隔着协议写）。

5. **核心只读：不删、不写 `.bonsai` 下的任何文件；绑定解析沿用现在 `state.js` 的规则，不用 `Store.LookupBinding`。** `LookupBinding` 把过期记录删掉，面板没有资格删除；它还把会话自己平台的前缀放在第一位，而全量扫描时不知道每个 ID 的平台，用的是固定顺序。`state.js` 的规则刚在 `12-29-openchamber-agent-badges` 里被审查和接受，把它原样搬进 Go。设置过的替代：让 `LookupBinding` 带一个只读开关（给写入者加一个模式，两种行为同一个函数）；面板删除过期记录（一个显示面板改变了磁盘上的记录，用户没有要求）。

6. **快照的形状以现在的 `/state` 为基础，多出四样由 Go 算好的内容：当前任务的阶段轨迹、它的阶段技能、worktree 的绝对路径、base 的短形式。** 视图不再做任何计算，只把快照画出来；两个宿主的视图因此可以完全相同。精确的字段在 `design.md`。设置过的替代：视图自己从状态算轨迹和路径（现在 `panel.js` 的做法；逻辑留在 JavaScript 里就有了第二份实现）。

7. **MCP 服务手写，用标准库的 `encoding/json` 和 stdio，不用 SDK。** 服务只需要五个方法：`initialize`、`tools/list`、`tools/call`、`resources/subscribe`、`resources/unsubscribe`，外加主动发一种通知。探针的 JavaScript 服务不带任何依赖，在 ZCode 4.2.1 上工作正常，消息的顺序和字段已经知道。SDK 会带来 `go.mod` 的第一批依赖和二进制体积，换来的是这里用不到的方法。用户 2026-12-28 说明过对依赖的态度：标准库优先，但不拒绝成熟的包，前提是不会让二进制过大；这一条在这里没有可用的地方，因为没有哪个包能让这五个方法写得更有效率。

8. **变更检测用轮询：有订阅者时每 500 毫秒比较一次 `.bonsai` 下文件的状态，没有订阅者时不做任何事。** 用户提出 500 毫秒（2026-12-28），变更本身频率很低，半秒的延迟看不出来；实测每轮 26 微秒。fsnotify 搁置，理由有三条：它是 `go.mod` 的第一个依赖；三种操作系统上的事件行为不同，要分别验证；测试依赖事件到达的时机。fsnotify 不能递归对 Bonsai 影响很小，因为 `.bonsai` 只有两层，需要监听的目录是固定的几个加上每个未完成任务自己的目录，这不构成反对它的理由。以后出现文件很多或要求毫秒级延迟的需求时再换。设置过的替代：fsnotify（如上）；200 毫秒轮询（用户认为没有必要那么快）；ZCode 页面定期取状态代替订阅（没有变化时也要读盘，且和 Progress 卡片一起取消了）。

9. **面板分四张卡片，轨迹压成一行并带阶段技能名，Unfinished tasks 保留平台徽标。** 用户在 2026-12-29 确认版面时说现在的面板没有分块、内容挤在一起，所以不沿用现在的形式。平台徽标和展开会话 ID 是 `12-29-openchamber-agent-badges` 刚加的功能，共享视图必须保留。设置过的替代：Progress 卡片（用户去掉，理由见 Non-goals）；「没推送的提交」一行（它是项目层面的状态，不是任务层面的，任务归档后面板不再显示它）；照搬现在的不分块布局（用户的意见相反）。

10. **共享的视图放在 `extensions/shared/`，由两边的构建各打进自己的产物；每个宿主只保留和自己宿主交互的那部分代码。** 视图把快照画成一棵由普通对象组成的元素树，一个小函数把这棵树变成 DOM；测试在没有 DOM 的 Node 里断言这棵树。复制、取文档内容、打开链接这三件事两个宿主的做法不同，由各自的代码作为回调传进来。设置过的替代：视图直接创建 DOM 元素（现在 `panel.js` 的 `h` 函数；Node 里没有 DOM，测不了）；把视图分别写两遍（同一段绘制代码两份，样式会走样）。

11. **ZCode 插件放在 `extensions/zcode/`，这个目录同时是市场目录；插件名是 `bonsai`。** 里面有 `marketplace.json`、`README.md`、构建脚本、源码和插件目录 `bonsai/`。插件目录里有清单、构建好并提交的 `panel.html`，和一个 Node 启动器 `server.mjs`：它在 PATH 上找 `bonsai`，以继承 stdio 的方式启动 `bonsai mcp`，把 `panel.html` 的路径传给它，子进程退出时启动器以同样的状态码退出。插件不带 hook，工具的可见性都是 `["app"]`，所以它们不进入模型的工具列表。启动器存在的理由是找不到 `bonsai` 时能说清楚，而不是只留一个 `spawn ENOENT`。设置过的替代：清单直接写 `"command": "bonsai"`（找不到时没有任何说明，也没法传页面路径）；页面嵌进 Go 二进制（页面属于插件，而且会让二进制增加几百 KB）。

12. **安装方式在这个任务里只有一种：从仓库目录添加市场。** 有仓库克隆的人都能装；通过 npm 安装 `bonsai-do` 的人暂时装不了，因为 npm 包里只有启动器和许可证文件。等插件本身稳定之后，再单独开任务把它打进 npm 包并给 `bonsai` 加一个打印或注册市场目录的子命令。用户的决定（2026-12-29）。设置过的替代：现在就改 npm 打包（打包和发布有自己的测试和流程，放进这个任务会让审查范围变大，而插件本身的内容不会因此不同）。

13. **OpenChamber 扩展保持 HTTP 接口和令牌校验不变，清单只多 `service.permissions.exec` 一项（见第 22 条）；服务改为转发：每个项目目录启动一个 `bonsai mcp --directory <dir>` 子进程，`/state` 和 `/artifact` 转成工具调用，子进程的通知转成 `bonsai/changed` 事件。** 面板这一侧的代码不用改接口，只换成共享视图。项目目录的保留规则沿用现在的 32 个、最久没被问到的先丢弃；一个项目第一次被问到（无论是 `/state` 还是 `/artifact`）时启动它的子进程并订阅，被丢弃时结束它的子进程（审查时改：原来写的是「退订并结束」，代码只结束进程，进程结束后订阅随之消失，没有可观察的差别）。`state.js` 和它的测试删除，用例改写成 Go 测试。设置过的替代：一个子进程服务所有项目，目录作为参数传入（Go 一侧要同时管理多个目录的订阅和轮询，资源 URI 要带上目录；复杂度留在了协议里）；服务的 JavaScript 保持现状，只把面板换成共享视图（状态逻辑仍然有两份，和第 2 条的理由冲突）。

14. **主 README.md 加一小节，`extensions/zcode/README.md` 新写，`extensions/openchamber/README.md` 跟着改动更新。** 用户的决定（2026-12-29）：面板是增强功能，不是主打功能，主 README 只提到它们并指向各自的 README，不展开。小节放在 Install 之后，用 `writing-for-users` 技能的规则写，措辞由主会话在编码阶段写。设置过的替代：主 README 不动（OpenChamber 面板之前的做法；用户这次明确要提到）；在主 README 里写完整的安装和功能说明（用户不要）。

15. **`docs/` 和 AGENTS.md 不动。** `docs/` 记录的是工作流的设计和理由；面板在工作流之外，它的理由写在代码注释和这个任务的文档里。设置过的替代：在 `docs/design-decisions.md` 加一节面板（一个增强功能进了「几乎不变、逐行审查」的设计页，和它的范围不符）。

16. **写 `prd.md`、`design.md` 和 `implement.md` 三份。** 快照的字段、MCP 的方法集、订阅的规则、OpenChamber 服务和子进程之间的转发、两个扩展目录的文件布局，都是别人要照着写的契约，值得单独记录，所以有 `design.md`。步骤的顺序是约束：先做核心和服务，再做 ZCode 插件让用户尽早看到面板，OpenChamber 的迁移排在最后，这样用户可以在它之前停下看效果而不用返工；删除 `state.js` 和重建产物也只能在最后做，所以有 `implement.md`。

17. **Process 行三项都是 dispatch。** 从计划到代码要跨 Go、JavaScript、CSS 三种语言和两个宿主，读和判断都多，一个干净的上下文有帮助。文档里有几份契约，写错了就会被照着写出来，所以文档要独立的审查（2026-12-29 做过一次，八条发现全部成立并已改进文档）。改动会进入两个已安装的扩展和二进制，漏掉的缺陷会留在 `main` 上，所以代码要完整的审查。

18. **测试分三层，`verify.sh` 的第六项改为运行全部扩展测试，名称改成 `extension tests`。** Go 测试用临时项目目录覆盖快照、只读、分组、变更检测和协议；Node 测试覆盖真实的启动链：ZCode 的启动器测试把二进制构建到临时目录，经 `server.mjs` 启动它，走一遍初始化、取状态、订阅、收到通知、退订后不再收到；OpenChamber 的服务测试用同样的二进制；共享视图的测试断言元素树。第六项因此需要 Go 来构建二进制，不再只依赖 Node。现有 `state.test.mjs` 的每一条用例都在 Go 测试里有对应的断言。

19. **订阅的基线在回调里同步算出，先于应答写出（编码时的决定，design.md 第 5 节的「立刻算一次指纹」落到这一步）。** `internal/mcp` 的 Subscribed 回调在应答写出之前运行，watcher.Start 在回调里取基线后才返回；这样客户端收到订阅应答时检测已经在跑、基线已经在了，订阅之后立刻改文件不会漏掉第一次变化。internal/panel 和 ZCode 启动器的两个协议测试都依赖这个顺序。设置过的替代：基线在轮询协程里取（应答先到、基线后定，订阅后立刻改文件有竞态，测试要靠 sleep 才稳）。

20. **构建脚本把 bundle 内联进骨架用函数替换，产物测试必须解析内联脚本（编码时的决定，Z1 实机检查发现的面板空白事故）。** `scripts/build.mjs` 最初用字符串作 replace 的替换值，String.prototype.replace 的字符串替换会展开其中的 `$&`、`` $` ``、`$'`、`$$` 等记号，而打包结果里 markdown-it 的源码带着 `"\\$&"`（escapeRE 和 mdurl 的正则转义）和一个 `` $` `` 序列，于是骨架的 `<!doctype html>` 到 `<div id="root">` 被展开进了产物脚本，脚本语法错误，页面发不出 `ui/initialize`，ZCode 报 handshake timed out。函数替换的返回值原样插入，没有这个问题；manifest 测试相应加了两条：内联脚本 `new vm.Script` 解析成功（和 OpenChamber 对 panel/main.js 的经典脚本检查同类），以及 `<!doctype html>` 和 `id="root"` 在页面里各只出现一次。设置过的替代：骨架里不用占位注释、直接拼接字符串再写盘（能绕开 replace，但占位注释让骨架里 bundle 的位置可读；教训在测试这一层兜住更可靠）。

21. **Z1 实机检查后的三处修正（2026-12-29，用户在 ZCode 里看到面板之后）。** (a) 轨迹显示每个阶段的记号和名字，不再只留记号：用户看不出之前完成了什么、后面还有什么。(b) 页面资源的 `resources/read` 内容项带 `_meta.ui.permissions.clipboardWrite: {}`：ZCode 的沙箱默认拒绝页面写剪贴板，只按这个声明放开，没有它 Copy 按钮一律 `Copy failed`。(c) ZCode 页面在文档内容取回之后重新绘制：漏了这一行，预览一直停在 `Loading…`，和工具结果的大小上限无关（那个上限只作用于会话里的工具结果展示，不作用于面板自己的调用）。另外记下事实：yolo 模式下面板取状态不弹确认；非 yolo 模式仍未验证。设置过的替代：轨迹压成只有记号的一行（窄面板里省地方，但用户要的是阶段名）；复制改用隐藏文本框加 `execCommand`（不依赖权限声明，但在没有用户手势的调用里不可靠，而且宿主提供了正规的声明方式）；文档内容改走 `resources/read`（不需要，见上）。

22. **OpenChamber 扩展的清单加上 `service.permissions.exec: ["bonsai"]`（编码时的决定，2026-12-30；第 13 条的「清单不变」改成「只多这一项」）。** OpenChamber 的规则是服务运行哪些程序就在这一项里列出哪些：宿主把它存进授权范围，拿它和已批准的清单比较，不一样就重新请求批准，批准对话框据此写出程序的名字。转发服务要运行 `bonsai`，不列出来，用户批准的内容就和扩展实际做的事不一致。宿主并不拦截没列出的程序（2026-12-30 在 2.7.3 的 `app.asar` 里核对过，见 Current state and facts），所以这一项是为了让批准的内容完整，不是为了服务能够启动；代价是扩展更新后 OpenChamber 会请求批准一次。设置过的替代：清单不动（少一次批准，但批准对话框不会提到 `bonsai`，违背宿主的规则）。

23. **审查时定下的三处（2026-12-30）。** (a) 被丢弃的项目只结束子进程，不发 `resources/unsubscribe`：进程结束后订阅随之消失，没有可观察的差别；design.md 第 6 节和第 13 条原来写的「退订并结束」改成「结束」。(b) 会话 ID 先取 `root_session_id` 的理由补进 design.md 第 4 节：子代理的调用里 `session_id` 是子代理自己的会话，绑定记录是派生它的顶层会话写的，子代理的面板要显示顶层会话的任务；代码注释里原本就有这个理由。(c) ZCode 的 README 在安装步骤里写明插件名 `bonsai`，和界面上显示的 Bonsai 并列，满足第 8 条。

24. **ZCode 预览里的链接通过 `ui/open-link` 请求交给宿主打开，不再调 `window.open`（审查时实机检查后的修正，2026-12-30，用户指定由主会话直接改、不派 coder）。** 插件 iframe 的 `sandbox` 是 `allow-scripts allow-same-origin allow-forms`，没有 `allow-popups`，`window.open` 被静默拦截，用户实测链接只显示成蓝色、点不动。宿主实现了 MCP Apps 的 `ui/open-link` 请求，只放行 http 和 https。manifest 测试加一条守卫：产物里有 `"ui/open-link"`，没有 `window.open(`（对旧产物不成立）。相对链接仍然不处理，右键菜单在沙箱里不可用，这两点不改。设置过的替代：记为已知限制、以后单独开任务（用户选择现在修）。

## Acceptance criteria

`bonsai` 指从本仓库构建的二进制：`go build -o <临时目录>/bonsai ./cmd/bonsai`。

1. `sh scripts/verify.sh` 退出码 0，输出包含 `verify.sh: extension tests ok`，最后的汇总行仍是六项，每项是 ok 或 skipped。

2. `go test -count=1 ./internal/panel ./internal/mcp ./cmd/bonsai` 退出码 0，每个包输出 `ok`。按 `design.md` 逐项检查，Go 测试确实断言：
   - 快照的字段和 `design.md` 一致；把快照的 JSON 解码成 map 后，每个对象里该有的键都在，空列表是 `[]` 而不是 `null`。
   - 五个状态的轨迹分别是已走过、当前、未到的组合；阶段技能和 `internal/task` 的 `phaseSkill` 一致；未知状态没有轨迹和技能。
   - 绑定解析：候选名按固定顺序，第一个可读记录胜出；记录损坏、指向不存在的任务目录、指向 `task.json` 损坏或已完成的任务时，结果是没绑定，并且不再试后面的候选。
   - `task.json` 的宽松解析：整个文档是 `null` 或数组、JSON 语法错误、六个字段里有不是字符串也不是 `null` 的值，都算损坏。
   - 分组：同一任务多个平台按固定顺序；同一平台多个会话只出现一项并列出全部 ID，ID 按字节序；当前会话标出；名字像记录的子目录被忽略。
   - 只读：以上每一种过期记录的场景之后，记录文件仍在；一次快照前后 `.bonsai` 的目录树一致。
   - 任务目录里的 `task.json` 损坏时该任务被跳过，其它任务照常列出；没有 `tasks` 目录时任务列表为空。
   - 文档：三个名字之外的被拒绝；文件不存在时返回未找到；超过大小上限的文件被拒绝而不是读出。
   - 协议：`tools/call` 的会话 ID 取 `root_session_id`，没有时取 `session_id`；两者都没有时快照是没有绑定的会话；没有订阅者时改文件不发通知；有订阅者时改文件在 2 秒内发出一次 `notifications/resources/updated`；退订之后改文件不再发通知；没有 `id` 的消息不回；`tools/list` 的每个工具的 `_meta.ui.visibility` 是 `["app"]`；`resources/read` 读页面资源时内容项带 `_meta.ui.permissions`，其中 `clipboardWrite` 是 `{}`。
   - 现有 `extensions/openchamber/test/state.test.mjs`（截至提交 `fae6241`）的每一条断言在 Go 测试里有一条对应的断言。

3. `node --test extensions/zcode/test/launcher.test.mjs` 退出码 0，输出 `fail 0`。测试把二进制构建到临时目录并放进 PATH，经 `bonsai/server.mjs` 启动，断言：`initialize` 的应答来自 `bonsai mcp`；`resources/read` 读 `ui://bonsai/panel.html` 得到启动器传入的页面文件的内容，并且内容项的 `_meta.ui.permissions.clipboardWrite` 是 `{}`；PATH 上没有 `bonsai` 时启动器退出非 0，stderr 里有 `bonsai` 这个词。

4. `node --test extensions/zcode/test/manifest.test.mjs` 退出码 0。测试断言：`extensions/zcode/bonsai/.zcode-plugin/plugin.json` 可解析，`ui.surfaces[0]` 的 `server` 在 `mcpServers` 里有声明，`resourceUri` 以 `ui://` 开头，`availability` 是 `"session"`；`extensions/zcode/marketplace.json` 的插件 `name` 与清单的 `name` 相同，`source` 指向的目录存在，并且插件的清单就在那个目录的 `.zcode-plugin/plugin.json`；清单里没有 `hooks`。

5. `node --test extensions/shared/test/view.test.mjs` 退出码 0，输出 `fail 0`。测试在没有 DOM 的 Node 里运行，断言元素树：
   - 一个已绑定的会话依次产生 Task、Location、Task docs、Unfinished tasks 四张卡片，顺序固定。
   - Task 卡片的轨迹是五个阶段，每个带记号和阶段名：已走过的是 `✓`，当前是 `●`，未到的是 `○`，当前阶段名后面接 ` · ` 和阶段技能；未知状态时没有轨迹。
   - Unfinished tasks 的每个任务带它的平台徽标，多于一个会话的平台带 `×N`，当前会话标 `this session`；当前会话绑定的任务带标记。
   - 没有绑定的会话显示一张带 `/bonsai-start` 提示的 Task 卡片，下面仍然列出未完成任务；不是 Bonsai 项目时只有一张带 `bonsai init` 提示的卡片，没有别的卡片。
   - 没有任务文档时显示 `No task docs yet.`；没有未完成任务时显示 `No unfinished tasks.`。
   - `grep -q 'shared' extensions/openchamber/src/panel.js && grep -q 'shared' extensions/zcode/src/panel.js` 退出码 0：两个宿主的面板源码都引用共享视图。

6. `node --test extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs` 退出码 0，输出 `fail 0`，并且 `test ! -e extensions/openchamber/src/state.js && test ! -e extensions/openchamber/test/state.test.mjs` 退出码 0。服务测试把二进制构建到临时目录并放进 PATH，断言：
   - `/state` 的应答和 `bonsai_state` 对同一个项目、同一个会话的应答相同（`task`、`tasks`、`platforms` 字段一致）；`directory` 不是绝对路径时是 400 且 `error` 是 `bad-directory`；令牌不对时是 401。
   - `/artifact` 返回文件内容，在一个从未请求过 `/state` 的目录上也能用；参数不对时是 400 且 `error` 是 `bad-request`；文件不存在时是 404；超过大小上限时是 413。
   - 改 `task.json` 之后 2 秒内面板收到一次 `bonsai/changed`，`data.directory` 是那个项目。
   - 同一个项目第二次请求 `/state` 不再启动新的子进程；第 33 个项目到来时最久没被问到的项目的子进程被结束。
   - manifest 测试继续通过，并多出两条：`panel/main.css` 存在，`panel/index.html` 引用它。
   - `grep -qi 'PATH' extensions/openchamber/README.md` 退出码 0：README 的 Install 一节写明 `bonsai` 命令必须在 PATH 上。

7. 构建确定性：`cd extensions/openchamber && rm -f panel/main.js service/main.js panel/main.css && npm ci && npm run build && git diff --exit-code -- panel/main.js panel/main.css service/main.js` 退出码 0；`cd extensions/zcode && rm -f bonsai/panel.html && npm ci && npm run build && git diff --exit-code -- bonsai/panel.html` 退出码 0；`git ls-files --error-unmatch extensions/openchamber/panel/main.js extensions/openchamber/panel/main.css extensions/openchamber/service/main.js extensions/zcode/bonsai/panel.html` 退出码 0。最后一步必须有：没有被跟踪的文件不会出现在 `git diff` 里。

8. README：`grep -q 'extensions/zcode/README.md' README.md && grep -q 'extensions/openchamber/README.md' README.md` 退出码 0，主 README 的小节在 Install 之后、Philosophy 之前，把面板称为可选的增强功能，不写安装步骤；`grep -q 'Add Plugin Marketplace' extensions/zcode/README.md` 退出码 0，`extensions/zcode/README.md` 写明市场目录是 `extensions/zcode`、插件名是 `bonsai`、`bonsai` 命令必须在 PATH 上、更新要先刷新市场再更新插件。

9. 依赖和范围（比较分支上的提交，从 `main` 分出以来）：`test -z "$(git diff --name-only main...HEAD -- go.mod go.sum)"` 退出码 0；`git diff --name-only main...HEAD -- internal/task` 只输出 `internal/task/task.go` 和 `internal/task/session.go`，差异只有 `PhaseSkill` 和对它的调用；`git diff --name-only main...HEAD -- docs AGENTS.md .agents .claude .zcode/agents internal/assets .bonsai/assets.json .opencode` 输出为空。

10. 改动范围：`git diff --name-only main...HEAD | grep -v -E '^(extensions/|internal/panel/|internal/mcp/|cmd/bonsai/|internal/task/task\.go$|internal/task/session\.go$|scripts/verify\.sh$|README\.md$|\.bonsai/tasks/)'` 输出为空。

11. 二进制的 `mcp` 子命令：`bonsai` 不带参数时 `rootUsage` 列出 `mcp`；`bonsai mcp --bogus` 退出非 0 并输出以 `usage: bonsai mcp` 开头的一行，和其它子命令对未知参数的处理一致（`--help` 在这个 CLI 里同样不是特殊参数）；在一个没有 `.bonsai` 的临时目录里启动 `bonsai mcp`，`bonsai_state` 返回 `"project":false`，stdin 结束后进程以 0 退出。

12. 和用户一起做的检查（编码阶段暂停时，dispatcher 和用户一起做，结果记入本文档的 Current state and facts）：
    - 在 ZCode 里把 `extensions/zcode` 添加为市场、安装 `bonsai`，在一个有 `.bonsai` 的项目里绑定一个会话并打开 Bonsai 面板：四张卡片按顺序显示；运行 `bonsai task advance` 之后一秒内状态、轨迹和阶段技能更新；关闭再打开面板正常；在非 yolo 的权限模式下记下面板的调用有没有弹确认；Copy 按钮能不能用。
    - 在 OpenChamber 里打开 Bonsai 面板：四张卡片和 ZCode 的一致；平台徽标、展开会话 ID、复制都和现在一样；`task.json` 改动后面板更新。
