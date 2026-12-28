Process: coder: dispatch · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — OpenChamber 扩展：当前 session 的 Bonsai 任务面板

## Goal

给 OpenChamber 提供一个右侧栏扩展面板（rail panel），把当前 session 绑定的 Bonsai 任务及其状态从流式对话里摘出来，变成随时可点开的常驻页面。信息只读；面板跟随 OpenChamber 当前 session 切换。

v0 面板显示：

- **任务**：任务目录名、标题、当前 `status`；标题（描述）用更小的字号和次要颜色显示。五阶段轨迹条 `planning → coding → reviewing → finishing → finished`，当前阶段高亮、已过阶段标记、未到阶段灰显。`status` 不在该序列里时按原文显示、不画轨迹（空 `status` 显示 `unknown`）。
- **位置信息**：`branch`、`worktree`（相对项目根）、`base`（短 SHA），值使用更小的字号；尚未记录（如 planning 阶段）时不编造。worktree 为空表示代码在主检出。`worktree` 旁带复制按钮，复制解析后的绝对路径（相对路径按当前项目根解析；为空时复制项目根目录）。
- **任务文档（artifacts）**：只列出**已存在**的文件，按 `prd.md`、`design.md`、`implement.md` 的固定顺序（`design.md` / `implement.md` 可能没有写或不需要写），文件名不加粗。点击文件名在面板内展开该文件的 Markdown 渲染预览（不执行也不渲染原始 HTML；链接只把 http(s) 交给宿主打开）；文件名下方显示项目相对路径 `.bonsai/tasks/<task>/<file>`，带复制操作。文件新增、删除或修改后，列表与已展开的预览随之更新。
- **未完成任务**：列出所有未完成任务，每项第一行目录名（可带状态徽标）、第二行标题；当前绑定的任务在列表中高亮，不另外重复展示。
- **空态**：当前 session 未绑定任务时显示「未绑定任务」和 `/bonsai-start` 提示，仍列出未完成任务；当前项目没有 `.bonsai` 时显示对应提示。绑定指向已不存在的任务或已结束任务（Bonsai 视为过期绑定）按未绑定处理。

更新方式：面板打开时向扩展自带的本地 service 取一次完整快照；service 用 `fs.watch` 监听项目 `.bonsai` 下任务与绑定文件的变化，变化后通过 OpenChamber 的 service event 推给面板，面板再取新快照。没有真实的状态迁移时间线，不展示每阶段耗时。

## Non-goals

- 不做状态迁移历史、时间戳或事件日志（`12-21-transcript-trail` 尚未做，明确推迟）。
- 不做 Work Status 区块（`contributes.statusSection`）和侧栏行 mark（`contributes.marks`）；三者以后可以叠加，不在本次。
- 不提供修改操作：不绑定/解绑任务，不执行 `bonsai task advance` / `new`，不写入任何项目文件或 `.bonsai` 状态。
- 不调用 `bonsai` CLI；service 只读文件（`task.json` 与绑定记录）。
- 不展示 archived 的已结束任务，不做跨项目任务总览。
- 不处理以 worktree 目录为 session 目录的场景（Bonsai 约定 session 与 `bonsai` 命令留在主检出）。
- 不发布到独立仓库 / OpenChamber 扩展目录；v0 源码与构建产物放本仓 `extensions/openchamber/`，用本地 folder 安装开发。
- 不给扩展捆绑 OpenCode plugin（`contributes.opencodePlugin`），也不改动现有 `.opencode/plugins/bonsai.js`。

## Current state and facts

**Bonsai 侧数据都是现成文件**

- 任务状态与字段在 `task.json`：`status`、`title`、`base`、`branch`、`worktree`、`finishedAt`；生命周期严格单向 `planning → coding → reviewing → finishing → finished`，`finished` 为终态。`task.json` 不记录每次迁移的时间。
- session 与任务的绑定记录在 `.bonsai/.runtime/sessions/`，内容为 `{"task":"<任务目录名>"}`。文件名候选与 `bindingNames` 一致：OpenCode/OpenChamber 的 session id（形如 `ses_...`）先看 `opencode-<id>.json`，再依次看 `<id>.json`、`zcode-<id>.json`、`claude-<id>.json`、`mcode-<id>.json`；第一个存在的文件就是记录，解析失败按未绑定处理、不再往后找。记录指向不存在的任务目录或 `status` 为 `finished` 的任务时是过期绑定，等价于未绑定。Bonsai 自己的 lookup 会删除过期/不可用记录，本扩展只读，不删除也不改写任何文件。
- `planning → coding` 时 `task.json` 才写入 `base` / `branch` / `worktree`（`worktree` 为相对项目根、斜杠分隔；在主检出工作时为空）。`finished` 会把任务目录移到 `.bonsai/tasks/archive/<YYYY-MM>/<task>/` 并清掉 session 绑定。
- 任务文档随任务可选：`prd.md` 总有，`design.md` 只在有值得单独记录的决定/契约时写，`implement.md` 只在顺序是约束时写；任一时刻可能只存在其中一部分。
- 项目的统一检查是 `scripts/verify.sh`：gofmt、go vet、go build、go test 与 `node --test npm/test/*.test.mjs`；最后一行汇总各项状态。扩展测试应作为其中一项纳入。

```ref
{"ref": "internal/task/task.go#Task", "reason": "task.json 字段与生命周期常量"}
{"ref": "internal/task/task.go#next", "reason": "严格单向的状态顺序"}
{"ref": "internal/task/session.go#bindingNames", "reason": "绑定记录候选文件名与顺序"}
{"ref": "internal/task/session.go#lookupBinding", "reason": "过期/无效绑定按未绑定处理的语义"}
{"ref": "internal/task/advance.go#Advance", "reason": "branch / worktree / base 的写入时机与 finished 归档、解绑"}
{"ref": "scripts/verify.sh", "reason": "项目统一检查的接入点"}
{"ref": "README.md", "reason": "任务文档 artifact 的三件套与可选性"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "design.md / implement.md 何时写、何时不必写"}
```

**OpenChamber 侧机制与限制（2026-12-27 实测/查证）**

- 当前运行的是 OpenChamber Desktop 2.7.3（Settings → Extensions 支持扩展）。扩展是一个文件夹：根 `package.json` 带 `openchamber` 清单，页面是普通 HTML + 预构建的 classic IIFE（`panel/main.js`，运行时不再编译），可选一个本地 service（`service/main.js`，`runtime: "host"`，由 OpenChamber 用自带 Node 启动，首次 `serviceRequest` 时拉起；默认空闲约 10 分钟会停，清单声明 `service.keepRunning: true` 则随 OpenChamber 常驻并自动拉起）。
- 插件页面通过 `@openchamber/sdk@2.7.3` 的 `connectHost()` 拿到 host 客户端：`onReady` / `onDirectory` / `onSession` 提供当前项目目录与 session（`{ id, title, busy }`）；`serviceRequest()` 调本扩展 service 的 loopback HTTP；`onServiceEvent()` 接收 service 的推送；`writeClipboard()` 复制文本。面板页面是沙箱 iframe，不能直接读写磁盘或开文件监听。
- service 通过环境变量 `OPENCHAMBER_SERVICE_PORT`、`OPENCHAMBER_SERVICE_TOKEN`、`OPENCHAMBER_HOST_CALLBACK_URL` 运行：监听 `127.0.0.1:<port>`，用 `Authorization: Bearer <token>` 校验，`GET /health` 返回 200 表示就绪；用 `@openchamber/sdk` 的 `createServiceHost({ env: process.env })` 调 `emit(topic, data)` 把事件推给打开的面板（`onServiceEvent` 收到 `{ topic, data }`）。
- 2.7.3 的清单形态是 `openchamber: { apiVersion: 1, engines, contributes: { panel: { id, name, icon, entry }, service: { entry, runtime: "host", keepRunning }, ... } }`；`panel.id` 为 kebab-case，`icon` 是宿主内置图标名（已在 2.7.3 图标表里核实可用 `task`；`task-line` 不在表里、会退化成通用图标）。
- 扩展目前没有「按路径在 Files / 编辑器打开项目文件」的 API：`host.openUrl` 只接受 http(s)，`host.openSurface` 只能打开已知 surface（面板），不能按路径打开或选中项目文件（OpenChamber issue #7822 仍未实现）；因此任务文档只能做面板内预览 + 路径复制，不做外部跳转。
- 本机构建环境有 Node v26.7.0 / npm 11.19.0，没有 bun；SDK 自带的打包脚本要求 Bun，按官方文档可用 esbuild 产出 IIFE（面板）与 Node bundle（service）。
- v0 开发期源码放本仓 `extensions/openchamber/`，`Settings → Extensions` 粘贴绝对路径安装（folder 安装原地运行、无自动更新）；发布时再原样拆到独立 repo（根目录即扩展包）用 Git URL 安装以获得版本更新提示。

## Decisions and reasons

1. **用 OpenChamber Extension（面板 + 本地 service），不用 OpenCode 插件。** OpenCode 插件的 UI（TUI `session.panel`、Desktop GUI 面板）只在 OpenCode 自己的客户端渲染，OpenChamber 不加载；OpenChamber 自己的扩展 API 才能加右侧栏面板并读取当前 session。设置过的替代：OpenCode 插件做面板（OpenChamber 看不到）、只用轮询面板（见第 2 条）。
2. **事件驱动用扩展自带的本地 service，而不是面板轮询。** 面板是被沙箱化的 iframe，只能请求-响应，不能 `fs.watch`，也收不到 `bonsai task advance` 这类 CLI 命令；由 service 监听 `.bonsai` 下的文件变化（递归监听，覆盖 `task.json`、任务文档与绑定文件）并 `emit` 推送，面板打开时取首帧、收到事件再刷新，既即时又不空转。Bonsai CLI 的 `advance` / `new` / `bind` / 归档都写 `.bonsai` 下的文件（`task.json` 是唯一写入口），监听文件等价于监听这些命令，无须改 Bonsai CLI。service 声明 `keepRunning: true` 随 OpenChamber 常驻，避免默认约 10 分钟空闲停止后打开的面板静默变旧。设置过的替代：面板每秒 `stat` 轮询（效率低、看不到轮询间隙且面板不可见时也在跑）；让 Bonsai CLI 主动发事件（需要新通道与 CLI 改动，收益为零）。
3. **service 直接读 `task.json` 与绑定记录，不调用 `bonsai` CLI；面板不申请 `files` / `sessions` 权限。** `task.json` 是 Bonsai 声明的工具契约，绑定文件名规则在 `session.go` 已固定；service 已有完整用户文件访问，不再增加 `files` 权限（那会允许面板读写整个项目）。设置过的替代：面板用 `host.readFile` 读文件（需要批准「读写项目文件」权限，且仍然要轮询）；service 执行 `bonsai task list`/`show`（需要额外声明 exec，且没有 `show` 命令、输出需解析）。
4. **任务文档只列已存在的文件，点击在面板内预览，并显示相对路径 + 复制。** 文件可能没写或不需要写，所以不显示占位；`prd.md / design.md / implement.md` 固定顺序。面板当前 API 不能跳转到项目文件（见 facts），内嵌预览最符合“随时可能需要看”；先用这条路，效果不好再退回「只显示路径 + 复制」。设置过的替代：三个文件固定列出并标注未写/缺失（用户明确不要）；`host.openUrl` 打开外部编辑器（只接受 http(s)；自定义 URL scheme 仅本地桌面可用且需额外批准）；等 OpenChamber 支持按路径选中文件（不在本次范围）。
5. **状态轨迹从当前 `status` 推导，不保存迁移历史。** 生命周期严格单向，已过阶段就是当前状态之前的前缀；`task.json` 没有迁移时间戳。用户明确把真实时间线推迟到以后（见 `12-21-transcript-trail`）。设置过的替代：service 记录观察到的迁移（仅从安装时起有效，且用户说先不做）。
6. **v0 只做右侧栏面板这一个可见位置，但 service 从一开始就有。** 用户选择只做 rail panel。`statusSection`（聊天旁 Work Status 区块）和 `marks`（侧栏行标记）以后作为清单项叠加，service 的推送模型可直接复用；粘性更高但 v0 不扩范围。
7. **v0 源码放本仓 `extensions/openchamber/`，发布形态以后拆独立 repo。** 当前 repo 的 task/worktree/验证能直接覆盖它；folder 安装即可自用。要 Git URL 安装和 Settings → Extensions 的 Update 提示时，OpenChamber 要求扩展包在仓库根目录，届时把该目录原样搬去独立 repo（如 `bonsai-openchamber`）；不把扩展塞进 `bonsai init` 的项目资产（扩展按 OpenChamber 服务器安装，不属于某个项目）。设置过的替代：现在就拆独立 repo（v0 阶段多一个仓库和任务体系）；直接放独立 repo 子目录（OpenChamber git 安装不支持子目录，拿不到更新提示）。
8. **扩展清单与 SDK 版本锁 2.7.3 的契约：`apiVersion: 1`、`engines.openchamber: ">=2.7.3"`、`@openchamber/sdk@2.7.3`；构建用 esbuild，`panel/main.js` 与 `service/main.js` 提交入库。** 当前宿主是 2.7.3，2.7.3 的 manifest 是 `panel.id/name/icon` 形态；用更新的 SDK 可能要求新宿主字段/API。OpenChamber 安装不编译也不装依赖，所以构建产物必须随源码提交。设置过的替代：依赖 Bun 的官方打包脚本（本机没有 Bun）；手写 host 协议（重复 SDK 且容易漂移）。
9. **把扩展测试作为 `scripts/verify.sh` 的第六项，和现有 npm tests 一样只用 `node --test` 跑，不依赖 `npm install`。** 纯状态/解析逻辑与 service 冒烟测试（启动已提交的 `service/main.js`、用临时项目与临时目录、failing fast 的断言）都可以只用 Node 内置模块和已提交产物；verify.sh 明确列出三个测试文件（通配符在没有匹配文件时会让 `node --test` 绿着通过）。构建一致性由验收 3 的命令单独检查（会移除产物后重建并确认产物已入库），不放进 verify.sh/CI。设置过的替代：扩展自带独立检查命令不接入 verify（项目 CI 覆盖不到新代码）；在 verify.sh 里跑 `npm ci`/构建（CI 增加网络与 node_modules 依赖）。
10. **面板显示与错误处理保持只读、无阻塞。** 过期/损坏的绑定或 `task.json` 按未绑定处理（与 Bonsai lookup 的语义一致，不显示成另一类错误），项目没有 `.bonsai` 显示非 Bonsai 项目提示，service 未启动/请求失败显示错误态与重试而不是空白或崩溃；service 的 `/state` 每次基于当前磁盘内容计算（不缓存），面板在收到 service event 后重新取 `/state`。
11. **面板正文基准字号跟随宿主的 `fontSize` token（写入 `--font-size`），宿主未提供时回退 13px。** 用户否决了固定 12px 的写法；SDK 的 `theme.tokens.fontSize` 随外观的界面字号设置变化，并在旧宿主上可缺省。设置过的替代：固定 12px（用户否决）。

## Acceptance criteria

每条以命令及其必须打印/返回的结果表述；最后一条是需要在 OpenChamber Desktop 2.7.3 里做的实测。

1. `sh scripts/verify.sh` 退出码 0，输出包含 `verify.sh: openchamber extension tests ok`，且最后汇总行各项为 ok/skipped（含新项）。
2. `node --test extensions/openchamber/test/state.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs` 退出码 0、`fail 0`；覆盖：
   - 绑定候选名顺序、过期/损坏/缺失绑定与损坏 `task.json` 按未绑定处理、非法 session id 不做绑定；
   - 每个合法 `status` 的五阶段轨迹（已过/当前/未来），以及未知/空 status 的降级显示；
   - worktree 绝对路径解析（相对路径按项目根规范化、已是绝对路径原样、空值回退项目根）；
   - 文档 artifact 只返回实际存在的 `prd.md` / `design.md` / `implement.md`（任意子集、顺序固定、无文件时为空）及相对路径；
   - service 冒烟：用临时项目目录启动已提交的 `extensions/openchamber/service/main.js`（临时端口与 token、伪造 host 回调 URL），`GET /health` 返回 200（需 Bearer）；`GET /state` 返回绑定任务、状态、文档列表、未完成任务；修改 `task.json` / 新增或删除任务文档后，在不重启 service 的情况下收到 `panels.emit` 的 `bonsai/changed` 事件且 `/state` 反映新状态；未知路径/方法返回 404，越界 `name`/`task` 返回 400，未知 query 参数被忽略（200）；
   - `extensions/openchamber/package.json` 清单校验（`apiVersion: 1`、`engines.openchamber`、`keepRunning`、panel/service 入口文件存在、图标符合 SDK 的 `isPanelIcon` 规则）与 `panel/index.html` 引用 `main.js`、`panel/main.js` 为无 `import`/`export` 的 classic IIFE。
3. `cd extensions/openchamber && rm -f panel/main.js service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js service/main.js && git ls-files --error-unmatch panel/main.js service/main.js` 退出码 0、diff 为空（先删产物再重建后无差异，且两个产物都已入库）。
4. 在 OpenChamber Desktop 2.7.3 的 Settings → Extensions 添加 `extensions/openchamber` 绝对路径并批准本地 service 后，按 `implement.md` Verification 4 的准备（临时项目、一个已过 planning gate 到 `coding` 且带 `branch`/`base`/`worktree` 的测试任务、绑定到 OpenChamber session）：右侧栏 Bonsai 面板显示任务目录、小字号次要色的标题、当前状态与五阶段轨迹、小字号值的 branch/worktree/base、已存在的任务文档（点击可展开 Markdown 渲染预览并复制相对路径，worktree 复制按钮复制绝对路径）及两行式未完成任务列表（目录名 + 状态在上、标题在下，绑定任务高亮）；在另一终端对该测试任务执行 `bonsai task advance` 或新建/修改/删除任务文档后，面板在约 1 秒内自动更新，无需刷新页面；切到未绑定任务的 session 显示未绑定提示与 `/bonsai-start` 及未完成任务列表。
