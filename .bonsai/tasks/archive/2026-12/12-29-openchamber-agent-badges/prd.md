Process: coder: dispatch · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — OpenChamber 面板：未完成任务显示绑定的 coding agent 平台与按需查看 session ID

## Goal

在 OpenChamber 右侧栏 Bonsai 面板的 Unfinished tasks 列表里，为每个未完成任务显示绑定到它的 coding agent 平台徽标；平台名默认显示，完整 session ID 默认隐藏，可以通过悬浮/键盘聚焦或点击徽标展开查看并复制。

- **徽标位置**：放在每个未完成任务第一行，紧跟任务目录名和 `status` 胶囊之后；第二行的任务标题（description，`title` 字段）保持现状，不加徽标。徽标显示平台名；同一平台有多个会话时，在该平台徽标上显示数量（如 `ZCode ×2`），平台只出现一次。徽标顺序固定为 Claude Code、OpenCode、ZCode、MCode、WorkBuddy、Unknown，记录变化时顺序不跳。
- **平台来源**：从 `.bonsai/.runtime/sessions/` 下绑定记录的文件名前缀得到已知平台；没有前缀的记录显示 `Unknown`。`workbuddy-` 前缀即使 `main` 的 Go 代码里还没有，面板也直接识别。
- **查看 session ID**：鼠标悬浮或键盘聚焦在平台徽标上时，tooltip 列出该平台绑定的完整 session ID，每个 ID 单独一行且不在 ID 内换行。点击徽标在任务条目下方展开/折叠该平台的 session ID 列表，每条显示完整 ID，旁边有 Copy 按钮；当前 OpenChamber 会话自己的那条标 `this session`。展开多个徽标时各自独立；同一目录与会话内自动刷新后保留仍然存在的展开状态，切换目录或 session 时清空，面板页面重新加载后回到默认收起；平台或记录消失后自动收起。
- **数据来源**：service 的 `/state` 快照为每个未完成任务带回按平台分组的会话信息（包含 session ID，只供面板按需显示）；扫描和分组沿用当前扩展的固定候选顺序与第一个可读记录胜出规则（精确契约见 `design.md`）。面板仍然只读，不绑定、不解除、不删除、不改写任何文件。

## Non-goals

- 不改 Go 代码、`task.json`、绑定记录格式、Bonsai CLI、hook 或各平台资产，也不改 `scripts/verify.sh`。
- 不显示具体模型名：绑定记录只带平台信息，没有模型字段。
- 不在徽标文字里直接放 session ID，不在未悬浮/未展开的界面上默认显示 session ID。
- 不改已绑定任务的详情区（当前任务目录/标题/轨迹/位置/任务文档预览），不改任务文档预览的行为。
- 不改 Unfinished tasks 的排序、状态胶囊、标题（description）样式或当前任务的高亮方式；不显示已结束/已归档任务。
- 不提供跳转到某个 session、打开 session、绑定/解绑任务等操作，不增加写入按钮。
- 不新增 service HTTP 接口，不新增 watcher，不引入轮询或缓存。
- 不改 MCode 面板、ZCode 插件或扩展的安装/清单方式；不做移动端专门适配。

## Current state and facts

**面板与扩展现状**

- `extensions/openchamber/src/service.js` 的 `/state` 返回 `tasks` 数组，每项目前是 `{ dir, title, status, bound }`；`bound` 只标出当前 OpenChamber 会话绑定的任务。当前服务只用 `resolveBinding` 解析当前会话自己的绑定，未扫描其他会话的记录。
- 面板 `tasksView` 把每个未完成任务渲染成两行：第一行 `.task-head` 里是 `.dir`（任务目录名）和 `.status` 胶囊，第二行是 `.title`（任务标题/description）；`bound` 的行加 `.bound` 高亮。
- 现有递归 watcher 已经覆盖 `.bonsai` 下的 `.runtime/sessions`，绑定记录新增、修改、删除都会触发 `bonsai/changed` 事件让面板重新取 `/state`；扩展只读，不会删除过期记录。

```ref
{"ref": "extensions/openchamber/src/service.js#readState", "reason": "当前 /state 快照与任务列表的生成位置"}
{"ref": "extensions/openchamber/src/service.js#listTasks", "reason": "当前未完成任务列表只带 bound 布尔值"}
{"ref": "extensions/openchamber/src/service.js#createWatchers", "reason": "现有递归 watcher 已覆盖 .runtime/sessions 记录变化"}
{"ref": "extensions/openchamber/src/state.js#resolveBinding", "reason": "当前会话绑定的解析语义：第一个存在的记录胜出，损坏/过期即无绑定"}
{"ref": "extensions/openchamber/src/state.js#bindingNames", "reason": "当前会话绑定的候选文件名顺序"}
{"ref": "extensions/openchamber/src/panel.js#tasksView", "reason": "未完成任务两行渲染的现有实现"}
{"ref": "extensions/openchamber/panel/index.html", "reason": "未完成任务列表与状态胶囊的现有样式"}
```

**绑定记录与平台前缀**

- 绑定记录位于 `.bonsai/.runtime/sessions/`，文件名为 `<prefix>-<id>.json`（已知平台前缀）或 `<id>.json`（无前缀，平台未知），内容是 `{"task": "<任务目录名>"}`；session ID 允许字母、数字、下划线、连字符，长度 1 到 128，因此 ID 自身可能包含 `-`。
- `main` 的 `internal/task/session.go` 目前认识的平台前缀是 `opencode`、`claude`、`zcode`、`mcode`，以及无前缀的未知 harness；`bindingNames` 对 OpenCode/OpenChamber 会话按 `opencode-<id>.json`、`<id>.json`、`zcode-<id>.json`、`claude-<id>.json`、`mcode-<id>.json` 的顺序查找，第一个存在的文件就是记录，记录损坏或指向过期任务时不再继续找后面的候选。
- 未合并的 `12-22-workbuddy-platform`（状态 `reviewing`）在 Go 侧加入 `workbuddy` 前缀，并把 `workbuddy-<id>.json` 追加在候选名末尾；当前主检出 `.bonsai/.runtime/sessions/` 里已经有 `workbuddy-*.json` 记录，也有同一个任务同时被 `zcode-`、`workbuddy-` 和无前缀记录绑定的情况，以及同一平台多条记录的情况。
- Go 的 `platformLabel` 现有展示名是 `Claude Code`、`OpenCode`、`Codex`、`ZCode`、`MCode`；WorkBuddy 分支补 `WorkBuddy`。Codex 目前没有 session hook/绑定记录支持，不产生绑定前缀。

```ref
{"ref": "internal/task/session.go#SessionIdentity", "reason": "平台前缀与未知无前缀的来源"}
{"ref": "internal/task/session.go#bindingNames", "reason": "候选记录名与第一个存在记录胜出的顺序"}
{"ref": "internal/task/session.go#sessionFile", "reason": "绑定记录文件名格式"}
{"ref": "cmd/bonsai/main.go#platformLabel", "reason": "各平台展示名的现有来源"}
```

**测试与构建**

- 扩展测试是 `scripts/verify.sh` 的第六项，显式运行 `test/state.test.mjs`、`test/service.test.mjs`、`test/manifest.test.mjs`，只需要 Node，不依赖 `node_modules`；service 测试启动已提交的 `service/main.js`，用临时项目和假 host 回调验证 HTTP、监听与事件。
- 面板与 service 的源码在 `src/`，构建产物 `panel/main.js`、`service/main.js` 提交入库，由 `scripts/build.mjs` 用 esbuild 确定性打包，构建一致性由单独命令检查。
- `README.md` 的 `What the panel shows` 目前描述未完成任务列表只有目录名/状态/标题和当前绑定高亮。

```ref
{"ref": "scripts/verify.sh", "reason": "扩展测试接入的统一检查脚本"}
{"ref": "extensions/openchamber/test/state.test.mjs", "reason": "共享纯逻辑的现有测试"}
{"ref": "extensions/openchamber/test/service.test.mjs", "reason": "service 快照、监听与事件测试的现有结构"}
{"ref": "extensions/openchamber/scripts/build.mjs", "reason": "两份提交产物的构建方式"}
{"ref": "extensions/openchamber/README.md", "reason": "面板显示说明需要同步更新"}
```

## Decisions and reasons

1. **service 在每次 `/state` 时扫描全部绑定记录并把按平台分组的会话信息放进 `tasks`，面板默认只渲染平台徽标。** 绑定信息都在现成的 session 文件里；一次 `/state` 就能给全量数据，点击展开不需要再发请求，现有 watcher 事件刷新时也会自动更新。设置过的替代：新增按任务查询会话的接口（多一层请求和状态）；快照只返回平台计数不返回 session ID（无法满足按需查看完整 ID）；默认直接显示 ID（用户明确不要）。

2. **平台展示名和顺序固定为 Claude Code、OpenCode、ZCode、MCode、WorkBuddy、Unknown。** 与 Go 的 `platformLabel` 保持一致，WorkBuddy 名字沿用未合并分支；顺序固定让任务行布局稳定，记录变化时徽标不换位。已知前缀显式匹配，不用第一个 `-` 切分（session ID 自身含连字符）。`workbuddy-` 前缀现在就在扩展里识别，不必等 `12-22-workbuddy-platform` 合并。Codex 目前不产生绑定记录，不加入平台映射。设置过的替代：按文件名首段猜平台（会把带连字符的普通 ID 误判）；等 WorkBuddy 合并后再支持（现有记录已经会出现未知平台）。

3. **徽标放在第一行任务目录名与状态胶囊之后，description 行不加；放不下时整组徽标换到下一行，不压缩平台名。** 第一行是扫视任务时的主行，平台和状态同属固定属性；description 长短不一，徽标跟在后面会位置不定。用户讨论后同意第一行方案。设置过的替代：放在第二行 description 之后（位置随标题长度变化）；放在第二行开头（与任务名隔一行）。

4. **同一平台多个会话合并成一个徽标，数量大于 1 时显示 ` ×N`（例如 `ZCode ×2`），展开后列出该平台全部 session ID。** 既回答用了哪个 coding agent，也保留会话数量信息，同时不占多份徽标宽度。设置过的替代：每个会话一个徽标（重复且拥挤）；不显示数量（看不出多个会话）。

5. **session ID 的查看方式同时提供悬浮/聚焦 tooltip 和点击展开/折叠。** tooltip 用自绘隐藏元素配合 `aria-describedby`，因为原生 `title` 在键盘聚焦时不可靠；徽标本身是带 `aria-expanded` 的 `button`，触屏和键盘都能通过点击/回车展开。展开列表显示完整 ID、每条带 Copy 按钮（反馈沿用现有 Copied 样式），当前会话自己的记录标 `this session`。多个平台徽标可独立展开，刷新后保留仍存在的展开项，消失的平台自动收起。设置过的替代：只用原生 `title`（键盘聚焦不可靠）；只悬浮不点击（触屏不可用）；只点击不悬浮（快速查看要多次点击）；显示截断 ID（用户需要完整 ID）。

6. **范围只在 Unfinished tasks 列表；已绑定任务详情区、任务文档预览、当前高亮和排序都不变。** 用户只需要在任务列表里辨认 coding agent；详情区重复显示会扩大改动面。所有绑定会话都会显示，包括当前会话自己的平台徽标；`bound` 仍只表示当前会话绑定的任务，当前会话的身份只在展开列表里用 `this session` 标出。设置过的替代：详情区也重复徽标（范围扩大）；用徽标取代当前任务的整行高亮（丢失当前会话区分）。

7. **扫描按 session ID 去重并沿用当前 OpenChamber 扩展的固定候选顺序（`opencode-<id>.json`、`<id>.json`、`zcode-<id>.json`、`claude-<id>.json`、`mcode-<id>.json`，末尾追加 `workbuddy-<id>.json`）；第一个可读记录胜出，损坏、过期或指向已完成任务的记录不显示且不再找后面的候选。** 这个固定顺序与现有 `resolveBinding` 的语义一致，避免同一个 session 的多个候选文件被重复计入，也避免把损坏记录后面的旧记录显示成有效绑定；注意 Go 的 `LookupBinding` 会按会话自身前缀优先查找，对非 OpenCode 会话在同一 ID 同时有前缀记录和无前缀重复记录时，全量扫描的固定顺序可能与 Go 的选择不同，这是全量扫描的统一规则。只有指向现存未完成任务的记录进入平台分组；分组内会话 ID 按固定规则排序，平台按固定顺序排列。平台取实际胜出记录文件名的前缀，无前缀即 `Unknown`。service 每次请求从磁盘重算，不删除或改写记录，不新增 watcher。设置过的替代：目录里每个 `.json` 文件都算一个会话（会重复计数）；第一个候选损坏时继续尝试后续候选（与现有 `resolveBinding` 语义不一致）；给当前会话特殊标记成 OpenCode（即使它命中的是无前缀记录）；按 Go 的每个会话前缀优先顺序（扫描时不知道每个 ID 的平台，无法唯一确定）。

8. **改动只落在 `extensions/openchamber/`：`src/state.js` 放纯逻辑（记录文件名解析、平台映射、绑定聚合），`src/service.js` 读取并组装快照，`src/panel.js` 与 `panel/index.html` 负责徽标、tooltip、展开列表和样式，测试与 README 同步更新，最后重建并提交两份产物。** Go 代码与 `scripts/verify.sh` 不需要改动，现有扩展测试已在统一检查里。设置过的替代：改 Go 在绑定记录里写平台字段（需要改格式并兼容旧记录，收益为零）；把平台识别放到面板里逐个读文件（面板不能读磁盘，违反现有架构）。

9. **写 `prd.md` 和 `design.md`，不写 `implement.md`。** 精确的 `/state` 数据形状、平台映射、tooltip/展开交互与测试用例属于需要对齐的契约，放进 `design.md`；改动集中在一个扩展目录，实现步骤顺序不是约束，撤销就是 revert 提交，因此不需要单独的 `implement.md`。

## Acceptance criteria

1. `sh scripts/verify.sh` 退出码 0，输出包含 `verify.sh: openchamber extension tests ok`，最后汇总行仍是六项且每项为 ok 或 skipped。

2. `node --test extensions/openchamber/test/state.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs && grep -q 'parseBindingFile' extensions/openchamber/test/state.test.mjs && grep -q 'PLATFORMS' extensions/openchamber/test/state.test.mjs && grep -q 'platforms' extensions/openchamber/test/service.test.mjs` 退出码 0，输出 `fail 0`，并按 `design.md` 第 4 节逐项检查新增测试确实断言：
   - 记录文件名解析（纯名字，不含目录判定）：已知前缀 `claude`、`opencode`、`zcode`、`mcode`、`workbuddy` 正确得到平台与完整 session ID（含带连字符的 ID）；无前缀合法 ID 得到 `Unknown`；已知前缀后接空或非法剩余部分时回退为无前缀解释（`claude-.json` 得到 `Unknown` 与 ID `claude-`）；非 `.json`、含非法字符 ID、空 stem（`.json`）等无效名字被忽略；`PLATFORMS` 展示名和顺序严格为 Claude Code、OpenCode、ZCode、MCode、WorkBuddy、Unknown。
   - 任务聚合：同一任务多个平台按固定顺序分组；同平台多个会话只出现一个平台项，包含全部会话 ID 且数量可由会话列表得出；会话 ID 排序稳定；当前会话对应的记录 `current: true`；同一 session ID 同时存在多个候选记录文件时按 `opencode`、无前缀、`zcode`、`claude`、`mcode`、`workbuddy` 顺序只取第一个可读文件且只算一次；第一个记录损坏、指向不存在/损坏/已完成任务时不显示且不回落后续候选；无会话记录的任务返回空平台列表。
   - service `/state`：`tasks` 每项包含按平台分组的会话信息（精确字段见 `design.md`），能同时反映当前会话和其他会话的绑定；当前任务 `bound` 与 `task` 详情字段不变；`sessions` 目录下名字像记录文件的子目录被忽略，不产生平台项；项目无 `.bonsai` 时快照不变；扫描与读取不修改磁盘（tree 前后一致）；新增、修改、删除绑定记录触发 `bonsai/changed` 后 `/state` 的平台分组随之更新。
   - 现有 manifest 测试继续通过：`panel/index.html` 仍是引用 `main.js` 的页面，`panel/main.js` 是 classic IIFE，`service/main.js` 是打包了 SDK 的 ESM。

3. `cd extensions/openchamber && rm -f panel/main.js service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js service/main.js && git ls-files --error-unmatch panel/main.js service/main.js` 退出码 0，diff 为空，两份产物都已入库。

4. `grep -qi 'coding agent' extensions/openchamber/README.md && grep -qi 'session ID' extensions/openchamber/README.md` 退出码 0；README 的 `What the panel shows` 包含这两个英文短语并说明未完成任务显示平台徽标、同一平台多会话计数、`Unknown` 回退，以及悬浮/聚焦和点击查看 session ID 的方式。

5. `test -z "$(git diff --name-only main...HEAD | grep -v '^extensions/openchamber/')" && echo scope-ok` 输出 `scope-ok`：任务提交只改 `extensions/openchamber/` 下的文件，不改 Go 代码或其他目录。

6. 在 OpenChamber Desktop 2.7.3 中加载重建后的扩展并打开右侧栏 Bonsai 面板，未完成任务列表的实际显示满足：
   - 徽标出现在第一行任务目录名与状态胶囊之后，第二行 description 不变；平台按固定顺序排列，徽标放不下时整组换行且文字不被压缩。
   - 同一平台多个会话显示为 `平台名 ×N`，展开后列出该平台全部完整 session ID；无前缀记录显示 `Unknown` 徽标且同样可展开查看其 ID。
   - 悬浮或键盘聚焦徽标时 tooltip 显示该平台的完整 session ID（每个 ID 单独一行且不换行）；点击或键盘激活徽标在条目下方展开/折叠 ID 列表，每条带 Copy 按钮，点击复制后显示 Copied，当前会话自己的记录旁标 `this session`；多个徽标可同时展开。
   - 同一目录与会话内自动刷新（新增/修改/删除绑定记录）后徽标和展开列表更新，仍存在的展开项保持展开，平台消失后自动收起；切换目录或 session 时展开项清空，面板页面重新加载后默认收起；未悬浮/未展开时不直接显示任何 session ID；上方已绑定任务详情区保持原样，整个面板仍然只读。
