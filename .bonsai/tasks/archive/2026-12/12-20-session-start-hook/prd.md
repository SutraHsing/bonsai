# PRD — SessionStart hook：一行定位与会话任务绑定

## Goal

会话边界（启动、resume、compact）由 hook 注入一行"你在哪"，并把会话任务绑定落盘，
使 compact 之后那一行仍能说出"这个会话的任务是哪个"。用户进入或恢复工作流不再依赖
自己记住输入 `/bonsai-start`。设计同时考虑 ZCode 和 Claude Code（取会话 id 的规则对两者
都成立），实现与验证只接 ZCode；Claude Code 的注册与实测由用户稍后在实机完成。

三块：

1. `bonsai hook session-start`：读 hook 输入，输出一行，或静默。
2. `bonsai task bind <task>`：把当前会话绑定到一个任务，记录落盘；任务结束时清掉记录。
3. 注册：`bonsai init` / `update` 把 hook 条目合并进 `.zcode/config.json`，并提示用户去信任。

| 位置 | 现状 | 改后 |
|---|---|---|
| CLI | 没有 hook 子命令 | `bonsai hook session-start` |
| CLI | 没有绑定 | `bonsai task bind <task>`，写 `.bonsai/.runtime/sessions/<平台>-<会话id>.json` |
| `bonsai task advance` 推到 finished | 只改 `task.json` | 另删掉指向该任务的全部绑定记录 |
| `bonsai init` / `update` | 只装文件 | 选了 `zcode` 时，另把 hook 条目合并进 `.zcode/config.json` |
| `.bonsai/assets.json` | 记录文件哈希与平台 | 另记录已注册 hook 的平台 |
| `init` / `update` 的输出 | 提示重启并运行 `/bonsai-start` | 另加一行：ZCode 会在下次会话开始时请求信任这个工作区的 hook |
| `bonsai-start` step 1 | 建任务或选任务 | 会话任务确定后运行 `bonsai task bind <task>` |
| README Install 一节 | 只列 skill、subagent、harness 块 | 另提 hook、一次性信任与关闭办法 |

{"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "step 1 加 bind 调用"}
{"ref": "cmd/bonsai/main.go#runTask", "reason": "新子命令的接线位置与现有输出风格"}
{"ref": "internal/task/store.go#Store.Resolve", "reason": "bind 的任务参数解析，直接复用"}
{"ref": "internal/task/advance.go#Store.Advance", "reason": "推到 finished 时清记录的落点"}
{"ref": "internal/assets/init.go#writeManifest", "reason": "清单要多记一项已注册 hook 的平台"}
{"ref": "internal/assets/update.go#Update", "reason": "注册的幂等合并、冲突与摘除都走这里"}
{"ref": "internal/assets/update.go#readManifest", "reason": "旧清单没有新字段时的兼容读法"}
{"ref": "README.md", "reason": "Install 一节要补 hook 与信任"}

### hook 的行为

- **会话 id 的来源**：stdin JSON 的 `session_id`（两个平台都由 harness 自己给出，最可靠），
  其次环境变量，最后 `--session` 参数。环境变量先判断 harness，再取它自己的原生名字：设了
  `CLAUDECODE` 就是 Claude Code，取 `CLAUDE_CODE_SESSION_ID`；否则设了 `ZCODE_SESSION_ID`
  就是 ZCode，取它；都没有就不加前缀，取 `CLAUDE_SESSION_ID`。原因是嵌套：从 ZCode 的会话里
  启动 Claude Code 时，环境里同时留着两套变量，先读 `CLAUDE_SESSION_ID` 会把 Claude Code 的
  会话绑到 ZCode 的 id 上。id 只允许字母、数字、下划线、连字符；某个来源给的 id 不合规，
  这个来源作废，落到下一个来源。三个来源都没有合规的 id 就是"没有会话"：不输出，退出 0。
- **平台前缀**：随上面的判断给出 `claude` 或 `zcode`；判断不出就不加前缀。
- **查记录**：先按精确文件名找，找不到再按另外两个已知的名字各找一次（见"绑定记录"）。
- **输出三种**：
  - 已绑定：`[bonsai] session task: <任务目录名> (<status>) → <阶段 skill>`
  - 未绑定且只有一个未完成任务：`[bonsai] no session task · unfinished: <a> (<status>) · /bonsai-start`
  - 未绑定且有多个：`[bonsai] no session task · <N> unfinished · /bonsai-start`，不列清单。
    清单很长时，每次会话边界都注入它会白占上下文和注意力；`bonsai-start` 被触发时本来
    就会列出全部任务，到那时再付这份成本。
  - 不在 bonsai 项目里、没有未完成任务、出现任何非预期错误：不输出，退出 0。
- **退出的边界**：用法错误（参数不对）走普通命令的报错路径，非 0 退出——那是人在终端里
  敲错了。其余一切运行期情况（不在 bonsai 项目里、没有会话 id、记录读不了）stdout 为空、
  退出 0。非预期的内部错误允许在 stderr 写一行 `bonsai hook session-start: <错误>`，
  stdout 仍为空、退出码仍为 0：hook 不能让会话启动变糟，但要查得到。
- **记录失效**：任务目录不存在或任务已是 finished，当作未绑定并删掉该记录；记录或
  `task.json` 解析失败，当作未绑定但保留文件。
- 输出是严格 JSON：
  `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<那一行>"}}`。

这一行起作用，靠的是 agent 读到后自己说出任务和阶段并接着干，不需要谁再下命令。这是本
任务的假设，验收 15 就是验它；若 agent 不理会这一行，允许在本任务内调整这一行的措辞——
要逐字节不变的是注册的条目，不是它的输出。

### 绑定记录

- 一个会话一个文件：`.bonsai/.runtime/sessions/<前缀>-<会话id>.json`，内容只有
  `{"task": "<任务目录名>"}`。一会话一文件，并行会话各写各的，不需要锁。
- 查找时除精确名外，还认 `<会话id>.json`、`zcode-<会话id>.json`、`claude-<会话id>.json`
  里与精确名不同的那两个：bind 与 hook 对平台的判断万一不一致，读取也不会落空。
- 重新 bind 就是覆盖，对应"一个会话同一时间只做一个任务"。
- `bind` 复用现有的任务参数解析；任务是 finished 或找不到匹配就报错退出，不写悬空记录；
  取不到合规的会话 id 也报错退出，不静默跳过。
- 命令形式是 `bonsai task bind [--session <id>] <task>`：选项写在任务名前面，与其它子命令
  一样由 Go 的 `flag` 包解析。选项写在任务名后面时（`bind <task> --session <id>`）`flag` 包
  不会读取它，命令按用法错误退出，不写记录。让选项与位置参数交叉要换命令行库
  （spf13/pflag），留给后续任务。
- 写法与 `task.json` 一致：普通写入、两空格缩进、结尾换行。
- 不进 git：`.bonsai/.runtime/.gitignore` 内容为 `*`，由 `bind` 按需创建。
- 不做按时间过期的清理：会话 id 不会重用，没人再读的记录只是几十字节。

### 注册

- 正本只有一份 hook 条目：`{ "type": "command", "command": "bonsai hook session-start", "timeout": 10 }`，
  放在 `.zcode/config.json` 的 `hooks.events.SessionStart` 数组末尾，不带 matcher。
- 条目在各个 Bonsai 版本间保持逐字节不变：ZCode 的信任按声明内容记录，改了就要重新信任；
  信任的摘要还含条目的位置，所以已有条目不挪动。
- 识别本工具的条目：`type` 为 `command` 且 `command` 相同，或 `type` 为 `process` 且
  `command` 为 `bonsai`、`args` 为 `["hook","session-start"]`。
- 合并规则：只在缺失时添加，不改已有条目——用户在本工具的条目上写 `"enabled": false`
  就是持久的关闭，不算冲突。`hooks.enabled` 缺失才写 `true`，这会连带打开文件里别的
  hook，有别的 hook 时在输出里说明；已是 `false` 就不动并在输出里提示。用户取消了
  `zcode` 平台就摘掉条目。清单里记了已装、配置里却没有，算冲突（用户删的），不加回，
  `--force` 才恢复；冲突没解决时清单照旧记着。
- 读写顺序：`init` 与 `update` 都先把 `.zcode/config.json` 读进来并校验，再写任何文件。
  文件不存在或为空当作 `{}`；不是合法 JSON，或 `hooks`、`hooks.events`、
  `hooks.events.SessionStart` 的类型不对（最后一个须为数组），就报错，什么都不写。
- 配置文件里其它内容保留原值：键会重排，但数字写法（`1.0`、`1e3`）原样，`<`、`>`、`&`
  不转义。
- 清单与配置要么都进 git、要么都不进：冲突判定比较的是清单的记录与配置里的条目。

{"ref": "AGENTS.md", "reason": "harness block 不改：hook 行自解释，不需要新规则"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "措辞依据"}

### 默认采用、可在此否决

- **注册只做 ZCode**。Claude Code 做过一次无界面探针，拿到了 hook 的输入和环境变量；
  `claude -p` 在这里不可用，其余几项由用户在实机上测。
- **合并写入会重排 `.zcode/config.json` 的键顺序和缩进**（按本工具的规范重新序列化）。
  所以只在必须改动时才写这个文件；条目已存在且正确时一个字节都不动。
- **信任提示**：`init` 选了 `zcode` 就输出；`update` 只在本次新写入条目时输出。

## Non-goals

- 不实现 Claude Code 的注册：不写 `.claude/settings.json`。取会话 id 的规则按 Claude Code
  实测到的环境变量写，但只在 ZCode 上验证。
- 不做每轮的状态比对 hook、任何拦截类 hook、Stop hook。
- 不把绑定展示给别的会话，不改 `bonsai task list` 的输出。
- 不改 `task.json` 的字段，不改 AGENTS.md 的 harness block。
- 不处理 OpenCode、Codex 的 hook。
- 不改归档任务。

## Acceptance criteria

`bonsai` 指 `go build` 出的本仓库二进制。黑盒检查一律在临时目录里做；ZCode 会话里的
shell 自带 `ZCODE_SESSION_ID`、`CLAUDE_SESSION_ID`、`CLAUDE_CODE_SESSION_ID`，凡是断言
"没有会话 id"的检查都要先把这三个变量和 `CLAUDECODE` 清掉再跑。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等。
2. hook 的输出，在 `bonsai init --platform zcode` 过的临时目录里：
   - 没有任务时，`printf '{"session_id":"sess_a","hook_event_name":"SessionStart"}' | ZCODE_SESSION_ID=sess_a bonsai hook session-start` 输出为空、退出 0；
   - `bonsai task new demo Demo` 之后同一命令输出含 `no session task`、`demo` 与 `planning` 的那一行；
   - `bonsai task bind demo`（同一环境变量）之后再跑，输出含 `session task:` 与 `(planning) → bonsai-plan`。
3. 多个任务时不列清单：在未绑定的临时目录里再建第二个任务后，第 2 条的命令输出含 `2 unfinished`，
   且不含任何一个任务名。
4. 记录落盘：第 2 条的 bind 之后 `.bonsai/.runtime/sessions/zcode-sess_a.json` 存在，内容为
   `{"task": "<demo 的任务目录名>"}`；`.bonsai/.runtime/.gitignore` 内容为 `*`；
   `git status --porcelain` 不列出 `.bonsai/.runtime/`。
5. 记录随任务结束清掉：`bonsai task advance demo` 推到 finished 后，该记录文件不存在。
6. 没有会话 id 时 `bonsai task bind demo` 退出码非 0；id 含 `/` 或 `..` 时：只有这一个来源
   的 `bonsai hook session-start` 输出为空、退出 0，`bonsai task bind --session ../x demo`
   退出码非 0；选项写在任务名后面的 `bonsai task bind demo --session sess_a` 按用法错误退出非 0；
   stdin 的 id 不合规而环境里有合规 id 时，hook 用环境里的那个，正常输出。
7. 注册：临时目录里 `bonsai init --platform zcode` 之后，`.zcode/config.json` 的
   `hooks.enabled` 为 `true`，`hooks.events.SessionStart` 下恰好一条条目，其 `command` 为
   `bonsai hook session-start`；`.bonsai/assets.json` 记录了 `zcode` 的 hook 已装；
   `init` 的输出含 `trust`。
8. 注册幂等：紧接着运行 `bonsai update`，`.zcode/config.json` 逐字节不变，退出码 0，输出不含 `conflict`。
9. 注册的边界，各用一份预置的 `.zcode/config.json` 验证：
   - 已有其它键：合并后那些键的值不变，数字写法原样；
   - `hooks.enabled` 已是 `false`：保持 `false`，输出含提示；
   - 手工删掉条目后 `bonsai update`：退出码 1，输出含 `conflict`，条目没有被加回；`--force` 后加回；
   - `bonsai update --platform claude`：条目被摘掉，其它内容不变，清单不再记 `zcode`；
   - 不是合法 JSON，或 `hooks` 的类型不对：非 0 退出，报错指明 `.zcode/config.json`，文件未被改写；
   - 空文件：当作 `{}`，正常写入。
10. `bonsai init --platform claude` 既不创建 `.claude/settings.json`，也不创建 `.zcode/config.json`。
11. skill：`grep -n "bonsai task bind" .agents/skills/bonsai-start/SKILL.md` 命中 step 1；
    嵌入副本与正本一致（`sync_test.go` 的三个同步测试通过）。
12. README：`grep -n "hook" README.md` 有输出，且提到信任与关闭办法。
13. AGENTS.md 与 `internal/assets/harness.md` 无改动：`git diff --name-only main -- AGENTS.md internal/assets/harness.md` 为空。
14. 归档任务未动：`git diff --name-only main -- .bonsai/tasks/archive` 为空。
15. dogfood（dispatcher 与用户一起做，落地后）：在仓库根目录 `bonsai update` 写入注册，用户在
    新开的 ZCode 会话里信任；绑定一个任务后触发一次 compact，下一轮 agent 说出任务和阶段，
    用户没有输入任何命令。若 compact 没有带回这一行，如实记录——绑定在启动与 resume 上
    仍然有用，缺口留给后续任务，不在本任务里绕。
