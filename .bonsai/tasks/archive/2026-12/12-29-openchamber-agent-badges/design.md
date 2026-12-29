# Design — OpenChamber 面板的平台徽标与 session ID 查看契约

本文记录需要精确对齐的契约：绑定记录文件名解析、平台映射、`/state` 快照形状、面板交互与测试覆盖。范围与理由见 `prd.md`。

## 1. 绑定记录名与平台映射

`.bonsai/.runtime/sessions/` 下的记录文件名只有两种形态：

- 已知平台前缀：`<prefix>-<id>.json`，其中 `prefix` 是下文平台表里的 `claude`、`opencode`、`zcode`、`mcode`、`workbuddy` 之一，`id` 是合法 session ID（`^[A-Za-z0-9_-]{1,128}$`）。
- 无前缀：`<id>.json`，`id` 是合法 session ID，平台为 `unknown`。

解析规则：

- 只考虑以 `.json` 结尾的名字；去掉 `.json` 得到 stem。`.json` 本身 stem 为空，是无效名字。
- 依次尝试已知前缀：若 `stem` 以 `<prefix>-` 开头且剩余部分满足合法 session ID，则 `platform` 为该前缀、`id` 为剩余部分。已知前缀匹配优先于无前缀解释（文件名 `zcode-sess_x.json` 是平台 `zcode`、ID `sess_x`，不是无前缀 ID `zcode-sess_x`）。
- 否则若整个 stem 是合法 session ID，则 `platform` 为 `unknown`、`id` 为 stem。已知前缀后接空或非法剩余部分时也走这条回退：例如 `claude-.json` 的 stem `claude-` 本身是合法 session ID，所以得到 `platform: "unknown"`、`id: "claude-"`；剩余部分含非法字符时同理只要整个 stem 仍合法就按无前缀处理，否则忽略。
- 其他名字忽略（不是记录文件）。
- `parseBindingFile(name)` 只接收文件名字符串，不接收也不判断文件系统类型；目录过滤（`entry.isFile()`）由 service 在扫描前完成。

平台映射与固定显示顺序（`state.js` 导出 `PLATFORMS`，每项 `{ id, label }`）：

| 顺序 | id | label |
|---|---|---|
| 1 | `claude` | `Claude Code` |
| 2 | `opencode` | `OpenCode` |
| 3 | `zcode` | `ZCode` |
| 4 | `mcode` | `MCode` |
| 5 | `workbuddy` | `WorkBuddy` |
| 6 | `unknown` | `Unknown` |

`bindingNames(id)` 在现有顺序末尾追加 `workbuddy-<id>.json`，完整顺序为：

```text
opencode-<id>.json
<id>.json
zcode-<id>.json
claude-<id>.json
mcode-<id>.json
workbuddy-<id>.json
```

该顺序同时用于当前会话绑定解析与全量记录扫描。`state.js` 新增纯函数 `parseBindingFile(name)`，返回 `{ platform, id }` 或 `null`，行为按上面的解析规则。

## 2. `/state` 快照与聚合规则

`/state` 的其他字段保持不变；`tasks` 每项在现有 `{ dir, title, status, bound }` 之外增加总是出现的 `platforms` 数组。精确形状：

```json
{
  "directory": "/abs/project",
  "sessionID": "ses_...",
  "project": true,
  "binding": { "task": "12-27-demo" },
  "task": {
    "dir": "12-27-demo",
    "title": "Demo task",
    "status": "coding",
    "base": "",
    "branch": "",
    "worktree": "",
    "finishedAt": "",
    "statusKnown": true,
    "artifacts": []
  },
  "tasks": [
    {
      "dir": "12-27-demo",
      "title": "Demo task",
      "status": "coding",
      "bound": true,
      "platforms": [
        {
          "platform": "opencode",
          "label": "OpenCode",
          "sessions": [
            { "id": "ses_current", "current": true },
            { "id": "ses_other", "current": false }
          ]
        },
        {
          "platform": "zcode",
          "label": "ZCode",
          "sessions": [
            { "id": "sess_1", "current": false }
          ]
        }
      ]
    },
    {
      "dir": "12-27-other",
      "title": "Other task",
      "status": "reviewing",
      "bound": false,
      "platforms": []
    }
  ]
}
```

- `platforms` 只包含至少有一个有效绑定的平台，按 `PLATFORMS` 顺序排列；`platform` 是平台 id，`label` 是显示名。
- `sessions` 是该平台下全部有效绑定会话，每项 `{ id, current }`。`current` 仅在 `id === sessionID` 时为 `true`；`sessionID` 为空、非法或不是有效绑定记录时所有 `current` 为 `false`。
- 同一平台不重复出现平台项，也不返回单独的 `count` 字段；数量由 `sessions.length` 得出。
- `platforms` 内的 `sessions` 按 `id` 字节序升序（session ID 只含 ASCII 字母、数字、`_`、`-`，普通字符串比较即可）；`tasks` 仍按任务目录名字节序升序。

**全量扫描算法（纯逻辑放在 `state.js`，I/O 由 service 回调传入）**

输入是 `sessions` 目录下的记录文件名列表（由 `readdirSync(..., { withFileTypes: true })` 得到；只考虑普通文件 `entry.isFile()`，并过滤 `parseBindingFile` 返回 `null` 的名字）、`readRecord(name)`（返回记录文本或 `null`）、`readTask(dir)`（返回 `parseTask` 结果或 `null`）和当前 `sessionID`。

1. 对每个有效记录文件名用 `parseBindingFile` 取出 `id`，按 `id` 去重收集候选 session ID。
2. 对每个唯一 `id`，按 `bindingNames(id)` 的顺序调用 `readRecord(name)`：返回非字符串（缺失/不可读）就继续下一个候选；第一个返回字符串的候选就是该 session 的记录。
3. 解析该记录（`parseBinding`）：不是合法 `{ task }` 就放弃这个 session，不再尝试后面的候选；`task` 不满足 `plainTaskDir` 也放弃，不再尝试后面的候选。
4. 用 `readTask(task)` 取任务并检查 `isUnfinished(task)`；缺失、损坏或 `finished` 都放弃这个 session，不再尝试后面的候选。
5. 通过后得到一条有效绑定：`{ id, platform, label, task }`，其中 `platform`/`label` 来自**实际胜出的记录文件名**（按 `parseBindingFile` 解析），无前缀记录即 `unknown`/`Unknown`；`current` 为 `id === sessionID`。
6. 按 `task` 聚合成 `platforms`：平台按 `PLATFORMS` 顺序出现，平台内会话按 `id` 升序；同一 session 的多个候选文件只产生一条有效绑定（或零条，若第一个可读记录无效/过期）。
7. 只为 `tasks` 列表里存在的未完成任务挂载 `platforms`；没有绑定的任务 `platforms` 为 `[]`。

**与 Go `LookupBinding` 的差异**：上述 `bindingNames(id)` 固定顺序来自当前 OpenChamber 会话的绑定解析（`opencode-<id>.json` 最优先，`workbuddy-<id>.json` 最后），全量扫描对所有 session ID 都用同一顺序。Go 的 `LookupBinding(prefix, id)` 会先试会话自身前缀再试其他候选；因此当同一个 ID 同时存在前缀记录和无前缀重复记录时，对非 OpenCode 会话两者可能选出不同任务/平台。这是有意的统一扫描顺序，测试按上面的固定顺序断言，不要求与 Go 的 per-session 前缀顺序一致。

**service 侧**

- `readState` 先读取所有任务目录得到未完成任务列表及 `dir -> parsed task` 表，再扫描 `sessions` 目录；`sessions` 目录不存在或读取失败按没有任何记录处理，`platforms` 全为空，不报错。
- 当前会话的 `binding`/`task` 仍由现有 `resolveBinding` 解析，不变；`tasks` 的 `bound` 仍表示 `dir === 当前绑定任务目录`，不变。
- 每次 `/state` 从磁盘重算，不缓存；service 不写入、不删除、不改写任何记录文件。现有 `.bonsai` 递归 watcher 已覆盖 `sessions` 目录，不新增 watcher 或 HTTP 路径。
- 快照中新增的只有 `tasks[].platforms` 及其内部的 `platform`、`label`、`sessions[].id`、`sessions[].current`。

## 3. 面板契约

**未完成任务第一行**

- `.task-head` 内容依次为 `.dir`、`.status`、新的 `.platforms` 容器；`.task-head` 允许换行（`flex-wrap: wrap`）。`.platforms` 是 flex 项且自身不收缩（`flex: none` 或 `flex: 0 0 auto`），同时 `max-width: 100%`；它内部是一组可换行的徽标（`inline-flex` + `flex-wrap: wrap` + `gap: 4px`），每个徽标不压缩（`flex: none`、`white-space: nowrap`）。这样任务名/状态那一行剩余空间不足时，整组 `.platforms` 换到下一行（仍在第二行 `.title` 之前），只有整组超过一整行宽度时才会在组内换行徽标；平台名和数量不会被压缩或截断。
- 每个平台渲染成一个 `<button type="button" class="platform">`，文字为 `label`，当 `sessions.length > 1` 时追加 ` ×${sessions.length}`（`×` 是 U+00D7，前面一个空格，例如 `ZCode ×2`）；只有一个会话时只显示 `label`。按钮 `aria-expanded` 为 `"true"` / `"false"` 表示该平台展开状态。
- 徽标样式与状态胶囊同一套小标签语言（细边框、圆角胶囊、0.75em 左右字号、次要文字色）；展开状态可把边框/文字切成主色；使用普通界面字体，不用等宽字体。第二行 `.title`（description）内容和样式不变，不添加徽标。
- 没有 `platforms` 的任务不渲染任何徽标或多余占位。

**悬浮/聚焦 tooltip**

- 每个徽标外层是 `.platform-wrap`，里面包含上述 `<button>` 与一个隐藏的 `<span class="tooltip" role="tooltip" id="...">`；按钮用 `aria-describedby` 指向该 tooltip。tooltip 的文本是该平台全部 session ID 用 `\n` 连接、按 `sessions` 顺序排列（完整不截断），用文本节点写入，不使用 `innerHTML`。
- tooltip 默认隐藏；CSS 在 `.platform-wrap:hover .tooltip` 与 `.platform-wrap:focus-within .tooltip` 时显示（键盘聚焦与悬浮都能看到）。tooltip 绝对定位在徽标附近，使用面板主题变量，`pointer-events: none`，每个完整 session ID 占一行且不在 ID 内换行（`white-space: pre`、`width: max-content`，不设 `max-width`、不加 `overflow-wrap`），不会被列表边框裁切。tooltip 元素 id 必须是无空白字符的渲染内唯一 token（例如每次渲染重置或递增的计数器 `platform-tip-1` 之类），不能直接把 `task.dir` 或平台名拼进 id，因为 `plainTaskDir` 允许任务目录名含空格，而 `id`/`aria-describedby` 以空白分隔。
- 不使用原生 `title` 作为替代；tooltip 内容是纯文本。

**点击展开/折叠**

- 面板维护一个展开集合（每项键为 `task.dir` + 平台 id，例如用不可见分隔符拼接），与现有 `expandedName` 预览状态并列。点击按钮或键盘激活按钮切换该项；多个平台可同时展开；再次点击折叠。切换只重渲染，不发请求、不写剪贴板。
- 展开时在该任务 `<li>` 的 `.title` 之后、按该任务 `platforms` 顺序渲染展开的平台组：一个 `.session-group` 内先显示平台 `label`（小号次要文字，便于多个平台同时展开时辨认），再是 `aria-label="<label> sessions"` 的 `<ul class="sessions">`；每个会话一行 `<code class="session-id">完整 ID</code>`，`current: true` 时追加 `<span class="session-current">this session</span>`，以及 `<button class="small">Copy</button>`。ID 使用普通界面字体（沿用现有面板约定）、可断行（`overflow-wrap: anywhere`）。
- Copy 按钮复用现有 `copy(value)` 与 `copied` 状态：调用 `host.writeClipboard(id)`，成功显示 `Copied`，失败显示 `Copy failed`，约 1.5 秒后恢复 `Copy`；复制反馈不影响展开状态。同一 session ID 只出现在一个任务的展开列表里。
- 展开集合只存在面板内存里，不做持久化：面板页面（iframe）重新加载后回到全部收起。目录或 session 切换时清空展开集合。每次成功收到 `/state` 快照后，删除快照中已经不存在的任务/平台对应的键，保留仍存在的键；因此同一目录与会话内新增/修改/删除绑定记录触发自动刷新时，仍然存在的展开项保持展开，消失的平台自动收起。服务错误时不清空已有展开集合。
- 未悬浮/未聚焦且未展开时，界面上不出现任何 session ID 文本；session ID 只存在于隐藏的 tooltip 元素和用户展开的列表里。已绑定任务详情区完全不改；面板不新增写入操作。

## 4. 测试与文件改动

- `test/state.test.mjs`：覆盖 `parseBindingFile`（五种已知前缀、带连字符 ID、无前缀 Unknown、已知前缀后接空/非法剩余部分的回退、非法名字忽略、已知前缀优先于无前缀解释）；`PLATFORMS` 顺序与 label；`bindingNames` 追加 `workbuddy`（现有五名候选数组的断言要改成六名）；绑定聚合纯逻辑（同任务多平台排序、同平台多会话、`current` 标记、候选优先级与第一个记录损坏/过期后不回落、已完成/缺失/损坏任务忽略、重复候选文件只算一次、平台取实际胜出文件名、无绑定任务空数组）。`parseBindingFile` 只测名字，不测目录类型。
- `test/service.test.mjs`：现有 fixture 里 `12-27-demo` 与 `12-27-other` 已经有绑定记录（`opencode-ses_ok.json`、`ses_plain.json`、`zcode-ses_zcode.json`、`opencode-ses_precedence.json` 等），所以所有现有任务期望都要改成 fixture 实际产生的 `platforms`（`current` 随查询的 `sessionID` 变化），不能统一写 `platforms: []`；只有没有任何绑定记录的项目或任务才期望空数组，涉及现有断言处（约 `service.test.mjs` 的 `/state` 初始快照、planning 任务、stale/broken/missing、precedence、无 `.bonsai`、task.json rewrite、fallback watcher 等测试）逐处更新。新增覆盖 `/state` 任务 `platforms` 精确字段与顺序、同一任务多平台/同平台多会话/Unknown/current、过期/损坏/已完成/重复记录不计入、`sessions` 目录下名字像记录文件的子目录（如目录 `foo.json` 或合法 ID 名）被忽略不产生平台项、项目无 `.bonsai` 时快照不变、读取不修改磁盘、绑定记录新增/修改/删除触发 `bonsai/changed` 后 `/state` 的 `platforms` 更新。现有绑定解析、artifact 与监听测试保持通过。
- `test/manifest.test.mjs`：保持现有校验；不新增依赖。`scripts/verify.sh` 不改动，仍显式运行三个测试文件。
- `panel/index.html` 增加 `.platforms`、`.platform`、`.platform-wrap`、`.tooltip`、`.session-group`、`.sessions`、`.session-id`、`.session-current` 及展开状态的样式；`src/panel.js` 增加徽标、tooltip、展开逻辑与展开集合清理；`src/state.js` 增加平台映射、`parseBindingFile`、扩展 `bindingNames` 与聚合纯函数；`src/service.js` 在 `readState` 里组装 `tasks[].platforms`。
- 改完源码后运行 `npm run build` 重建并提交 `panel/main.js`、`service/main.js`；`README.md` 的 `What the panel shows` 补充未完成任务平台徽标、`×N`、`Unknown`、悬浮/聚焦与点击查看 session ID 的说明，并包含 `prd.md` 验收 4 要 grep 的字面短语 `coding agent` 与 `session ID`（大小写不敏感匹配）。
- 面板 DOM/tooltip/展开与复制行为无法用无依赖的 `node --test` 驱动，由 `prd.md` 验收 6 的 OpenChamber Desktop 2.7.3 手工检查覆盖；其余逻辑由 `state.test.mjs` 与 `service.test.mjs` 覆盖，产物一致性由验收 3 的命令覆盖。验收 2 命令里的三个 grep 只证明测试引用/断言了新导出和新字段；审查时还要对照本节与 `prd.md` 验收 2 的覆盖清单逐项检查新增测试名称、导入和行为断言确实存在，不只依赖命令通过。
