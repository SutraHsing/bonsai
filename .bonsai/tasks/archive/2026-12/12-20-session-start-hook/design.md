# Design — SessionStart hook：一行定位与会话任务绑定

实现只接 ZCode；取会话 id 的规则按 Claude Code 实测到的环境变量一并写好，但只在 ZCode 上验证。
本文给出取舍与契约；逐字的目标文本在 implement.md。

## 1. 代码落点

| 职责 | 位置 |
|---|---|
| 会话身份、绑定记录、那一行的渲染 | `internal/task/session.go`（新文件） |
| 任务结束时清记录 | `internal/task/advance.go`，`Store.Advance` 推到 finished 的分支 |
| 状态到阶段 skill 的映射 | `internal/task/task.go`，紧挨 `next` 表 |
| hook 注册（校验、合并、摘除、识别） | `internal/assets/hooks.go`（新文件） |
| 清单多一项已注册 hook 的平台 | `internal/assets/init.go`、`update.go` 的 `manifest` |
| CLI 接线 | `cmd/bonsai/main.go`：`runHook`、`runBind` |

绑定记录放进 `internal/task` 而不另起包：它回答的是"这个会话在做哪个任务"，要复用
`Store` 的任务解析与读取，而且记录目录与任务目录是 `.bonsai/` 下的兄弟。

{"ref": "internal/task/store.go#Store", "reason": "绑定记录挂在 Store 上：它持有项目根，并能读任务"}
{"ref": "internal/task/advance.go#Store.Advance", "reason": "推到 finished 时清记录，放在 Save 之后"}
{"ref": "internal/task/task.go#next", "reason": "状态链；阶段 skill 映射放在它旁边"}
{"ref": "internal/assets/init.go#manifest", "reason": "清单结构，要加 hooks 字段"}
{"ref": "cmd/bonsai/main.go#runTask", "reason": "bind 与 hook 的接线位置"}

## 2. 会话身份：一个函数

`SessionIdentity(getenv func(string) string) (id, platform string)`，`bind` 与 hook 共用。
变量是空串按没设算：

1. 设了 `CLAUDECODE`：Claude Code，取 `CLAUDE_CODE_SESSION_ID`，平台 `claude`。
2. 否则设了 `ZCODE_SESSION_ID`：ZCode，取它，平台 `zcode`。
3. 否则取 `CLAUDE_SESSION_ID`，平台为空（不加前缀）。
4. 都没有：两者皆空。

id 必须匹配 `^[A-Za-z0-9_-]{1,128}$`；取到的 id 不合规时平台一并丢弃，两者都返回空。

先判断 harness 再取名字，是因为从 ZCode 会话里启动的 Claude Code 会继承 ZCode 的
`CLAUDE_SESSION_ID`，环境里同时有两个不同的 id。

取 id 的顺序：hook 是 stdin JSON 的 `session_id` → 上面的函数 → `--session` 参数；`bind`
没有 stdin，是 `--session` 参数 → 上面的函数。某个来源给出的 id 不合规，这个来源作废，
落到下一个；都没有合规的 id 就是没有会话。这样单个来源坏了不会遮住好的来源。

stdin 的 id 最可靠，两个 harness 都在这里给出自己的 id。前缀仍由环境判断，且只在环境的
harness id 与选定的 id 相同时才用，否则不加前缀。

## 3. hook 的 I/O 契约

- 输入：stdin 一个 JSON，只读 `session_id`；解析失败或为空都当作这个来源没有。
- 输出：有内容时是
  `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<那一行>"}}`，
  用 `encoding/json` 生成以保证转义正确；否则 stdout 为空。
- 退出码：用法错误（不认识的参数）走 `flag` 包的常规路径——usage 在 stderr、非 0——那是
  人在终端里敲错了。其余运行期情况（找不到 `.bonsai/`、没有会话 id、记录读不了）stdout
  为空、退出 0。非预期的内部错误（比如读目录失败）允许在 stderr 写一行
  `bonsai hook session-start: <错误>`，stdout 仍为空、退出码仍为 0：hook 不能让会话启动
  变糟，但要查得到。
- 手工在终端里运行它会等 stdin 到 EOF；测试时用管道喂或 `</dev/null`。

实测到的运行时事实（ZCode 4.2.1，2026-12-20）：

- hook 进程的 PATH 取自登录 shell，本机含 `~/go/bin`，所以条目写裸的 `bonsai` 就行。
  `bonsai` 不在 PATH 上时 hook 以 127 退出、什么也不注入；`bonsai` 可执行本来是安装前提。
- 会话的 hook runner 在会话构造时建立一次：注册之前就开着的会话不会运行它，压缩时也
  不会。`init` 的提示本来就要求重启会话。
- 压缩走 `runCompactSessionStartHooks`，以 `source: "compact"` 调用 SessionStart，用的是
  同一个会话对象、同一个会话 id（一次自动压缩前后 id 相同，已观察）。hook 在压缩时真正
  跑一遍，留给验收 15。

那一行由 `Store.SessionLine(prefix, id string) (string, error)` 渲染，空串表示不输出：

| 情况 | 输出 |
|---|---|
| 记录指向未结束的任务 | `[bonsai] session task: <任务目录名> (<status>) → <阶段 skill>` |
| 未绑定，恰好一个未完成任务 | `[bonsai] no session task · unfinished: <任务目录名> (<status>) · /bonsai-start` |
| 未绑定，多个未完成任务 | `[bonsai] no session task · <N> unfinished · /bonsai-start` |
| 没有未完成任务 | 空 |

状态到阶段 skill 的映射是 `phaseSkill`：planning→bonsai-plan、coding→bonsai-code、
reviewing→bonsai-review、finishing→bonsai-finish。这张表只在这里有；bonsai-start 的路由是
skill 里的散文，不由测试钉住。由测试钉住的是：`next` 里有后继的每个状态都必须在
`phaseSkill` 里。遇到表外的状态，只输出任务与状态，不带箭头。

## 4. 绑定记录

- 路径：`.bonsai/.runtime/sessions/<前缀>-<会话id>.json`；前缀为空就是 `<会话id>.json`。
- 内容：`{"task": "<任务目录名>"}`，两空格缩进、结尾换行，普通 `os.WriteFile`。
- `Store.Bind(name, prefix, id)`：校验 id，按需创建目录和 `.bonsai/.runtime/.gitignore`（内容 `*`），
  覆盖写。
- `Store.LookupBinding(prefix, id)`：先读精确路径；不存在再试 `<会话id>.json`、
  `zcode-<会话id>.json`、`claude-<会话id>.json` 里与精确名不同的那两个。精确名存在但解析
  失败：按未绑定处理、保留文件、不再试别的名字。候选名一个都不存在才算没找到。
- 查到记录后：任务目录不存在，或 `task.json` 读出 finished，删掉记录并按未绑定处理；
  记录或 `task.json` 解析失败，按未绑定处理但不动文件。
- `Store.Advance` 推到 finished 时，扫一遍目录，删掉 `task` 等于该任务的记录；解析失败的跳过。
  清理是尽力而为：失败不影响已完成的流转，残留的记录 hook 下次见到会自己删掉。

取舍：一会话一文件，不要总索引——并行会话各写各的，不用锁；不记绑定时间、不按时间过期——
会话 id 不重用，没人再读的记录只有几十字节；不做临时文件加 rename——没有并发读者，坏记录
当作未绑定的代价很小。候选名写死三个而不是按后缀扫目录：后缀 `-<id>.json` 会把
`zcode-a-<id>.json` 也算进来，写死的名字没有歧义。

## 5. 注册

正本是一个 Go 值：`{"type":"command","command":"bonsai hook session-start","timeout":10}`。
它要在各个 Bonsai 版本间逐字节不变：ZCode 按声明内容记录信任，改了就要重新信任。信任的
摘要还含条目的位置，所以新条目只追加在 `hooks.events.SessionStart` 数组末尾，之后不挪动。

合并算法（`internal/assets/hooks.go`）：

1. 读文件；不存在或内容全是空白就从一个空对象开始；不是合法 JSON 则报错。
2. 用 `UseNumber` 解码成通用树。根不是对象，或 `hooks`、`hooks.events`、
   `hooks.events.SessionStart` 存在但类型不对（依次须为对象、对象、数组），报错。
3. 在 `SessionStart` 的各个组里找本工具的条目：`type` 为 `command` 且 `command` 相同，或
   `type` 为 `process` 且 `command` 为 `bonsai`、`args` 为 `["hook","session-start"]`。
4. 没找到就在数组末尾追加一个新组 `{"hooks":[条目]}`；已有条目与已有组一个字段都不改——
   用户在本工具的条目上写 `"enabled": false`，就是持久的关闭。
5. `hooks.enabled` 缺失才写 `true`。
6. 用 `json.Encoder` 重新序列化（`SetEscapeHTML(false)`、两空格缩进、结尾换行），与原字节
   比较，相同就不写。键会重排；其它键的值不变，数字保留原写法（`1.0`、`1e3`、超出
   float64 的整数），`<`、`>`、`&` 不转义。

`init` 与 `update` 都先把要读的读完、要校验的校验完，再写任何文件：配置不合法时报错，
不留装了一半的状态。

提示（`Result.HookNotes`，每条一行，逐字）：

- `hooks.enabled` 已是 `false`：
  `hooks.enabled is false in .zcode/config.json; the SessionStart hook stays off until you set it to true`
- `hooks.enabled` 缺失、且合并前 `hooks.events` 下已有别的条目：
  `hooks.enabled was absent in .zcode/config.json; set to true, which also switches on the other hooks in it`

只要 `zcode` 生效，`init` 与 `update` 都输出。`update` 里提示在前，冲突汇总仍是最后一行。

`update` 的处理，按 `zcode` 是否在生效平台里：

| 情况 | `.zcode/config.json` | 清单 `hooks` |
|---|---|---|
| 生效，条目已在，或本次添加 | 不动，或添加 | 记 `zcode` |
| 生效，旧清单记了 `zcode` 而条目没有 | 冲突：不加回，`--force` 才加回 | 照旧记 `zcode` |
| 生效，`hooks.enabled` 为 `false` | 不动 `enabled` | 记 `zcode` |
| 生效，旧清单没有记录而条目在 | 不动 | 记 `zcode` |
| 不生效，旧清单记了 `zcode` | 摘掉条目，整组空了连组删 | 去掉 `zcode` |
| 不生效，旧清单没有记录 | 不读不写 | 不记 |

冲突项是 `.zcode/config.json`，与现有冲突项一样是路径，汇总是
`1 conflict (use --force to overwrite): .zcode/config.json`。冲突未解决时清单照旧记着，
和保留在原地的冲突文件同一处理：下次还报，直到强制或手工恢复。

`init`：选了 `zcode` 就走一遍合并，清单的 `hooks` 记下 `zcode`，输出信任提示。清单新增
`hooks []string`（JSON 键 `hooks`，空时省略），旧清单没有这个字段就当空。

取舍：注册是安装时编辑共享配置，不走清单的整文件哈希——那是给"文件整个归本工具所有"的
资产用的；重新序列化会重排键顺序，所以只在字节会变时才写。清单与配置要么都进 git、要么
都不进，因为冲突判定比较的是这两者。不做插件分发：那是用户级的 marketplace 安装，资产与
二进制会分头升级，也不覆盖 OpenCode 与 Codex。

## 6. CLI 与资产文本

- `bonsai hook session-start [--session <id>]`。
- `bonsai task bind [--session <id>] <task>`：选项在任务名前面，与其它子命令一样用 `cmdFlagSet`
  （`flag` 包）解析；`--session` 优先于环境；任务参数走 `Store.Resolve`，只匹配未结束的任务，
  报错沿用它的原文；`--session` 给了但不合规报 `invalid session id "<id>"`，哪里都没有会话 id
  报 `no session id (pass --session <id>)`。报错格式沿用
  `runTask`，非 0 退出。选项写在任务名后面时 `flag` 包读不到它，命令按用法错误退出。
- `bind` 成功时输出 `<任务目录名> -> session <会话id>`。
- 信任提示逐字：`ZCode will ask you to trust this workspace's hook at the next session start`。
  `init` 在选了 `zcode` 时输出，`update` 只在本次添加条目时输出。
- `bonsai-start` step 1 末尾加一句：会话任务确定后运行 bind；bind 失败就说明并继续。
- README 补 hook、一次性信任与关闭办法。

逐字文本见 implement.md。

## 7. 不做什么

Claude Code 的注册；每轮状态比对；任何拦截类 hook；把绑定展示给别的会话；OpenCode、Codex；
选项与位置参数交叉（计划改用 spf13/pflag，单独的任务）。
