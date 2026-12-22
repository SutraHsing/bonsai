# Design — MCode Hooks：把 SessionStart hook 接入 MiniMax Code

参考现有 `hookSpec` 抽象（Claude Code 任务加入），本任务只新增一个平台布局、一条会话身份规则与
一条输出分支；并顺手修掉 MCode 读不了 5 个 skill 的通用 YAML 问题。所有平台常量、文案与形状如下。

```ref
{"ref": "internal/assets/hooks.go", "reason": "hookSpec 与注册/摘除/冲突逻辑"}
{"ref": "internal/assets/platforms.go", "reason": "平台列表与 canonical 顺序"}
{"ref": "internal/task/session.go", "reason": "SessionIdentity、ResolveSession、bindingNames"}
{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "hook 输出与项目根锚定"}
```

## 1. MCode 机制（2026-12-22 实测）

用临时用户级 hook（`~/.minimax/hooks.json`，已清理）在新会话触发 SessionStart 测得：

- stdin JSON 字段：`source`、`hook_event_name`、`session_id`、`transcript_path`、`cwd`、`model`、
  `permission_mode`。`session_id` 为 `mvs_...`，等于该会话的 session id（agent 上下文里的 `sessionId`）。
- hook 子进程环境是白名单构造的：`MINIMAX_HOOKS_DIR`、`MINIMAX_HOOKS_DATA`、`MINIMAX_PROJECT_DIR`、
  `CLAUDE_PROJECT_DIR`、`CODEX_PROJECT_DIR` 都在；**`MCODE_APP_SCHEME` 不在**。所以 hook 进程里
  不能用 `MCODE_APP_SCHEME` 识别 MCode。
- Bash 工具 shell 的环境里 `MCODE_APP_SCHEME=minimax-cn` 在；没有 `*_SESSION_ID` 会话变量。
- SessionStart 的 stdout 纯文本（exit 0）会被注入会话上下文（发 `BONSAI-PROBE-CONTEXT-7Q3` 后新会话
  逐字引用了它）。因此 MCode 输出裸行，不套 JSON 信封。
- 项目级 hook 文件是 `<项目根>/.minimax/hooks.json`，形状 `{"hooks":{"SessionStart":[{"hooks":[...]}]}}`；
  项目文件忽略 `enabled`（顶层与 handler 上的都忽略），没有全局开关键；项目 hook 要先在
  MCode 设置 → 钩子 → 项目 手工打开，修改 event/matcher/command/timeout 会被重新关闭，所以条目要稳定。
- 可用 handler 字段只有 `type: "command"`、非空 `command`、可选 `name` / `commandWindows`、整数
  `timeout` 1–10（默认 5）；没有 ZCode 的 `process` 形式。
- MCode 工作区 skill 根包含 `.agents/skills`，但 frontmatter 由严格 YAML 解析：5 个 phase skill 的
  `description` 纯量含 `: `，导致整份 frontmatter 解析失败、skill 不被加载（`writing-for-agents` 无冒号所以正常）。

## 2. 平台与 hook 规格

- `PlatformMCode Platform = "mcode"`，追加到 `AllPlatforms` 末尾（claude, opencode, codex, zcode, mcode）。
  没有 MCode 专属嵌入资产文件，因此 `PlatformOf` 不加分支。
- `hookSpec` 新增：

  | 字段 | 值 |
  |---|---|
  | `platform` | `PlatformMCode` |
  | `file` | `.minimax/hooks.json`（常量 `MCodeConfig`） |
  | `parents` | `[]string{"hooks"}` |
  | `matcher` | 空（新组没有 `matcher` 键） |
  | `process` | false（只认 `command` 形式） |

- 条目仍是 `hookEntry()`：`{"type":"command","command":"bonsai hook session-start","timeout":10}`；
  序列化按键排序后为 `command`、`timeout`、`type`。
- `add()`：`mcode` 没有全局开关要写或提示，不加 `enabled`、不产生 `HookNotes`；顶层已有的
  `enabled` 原样保留（项目文件忽略它）。
- `remove()`：与其它平台共用，只删本工具条目，空组连删，其余保留。
- 信任/开启提示 `hookTrustLine(PlatformMCode)` 返回逐字：
  `MCode needs this project's hook turned on: Settings → Hooks → Project`
  （`init` 选了 mcode 时与 `update` 本次新增条目时输出，位置与其它平台的信任行相同）。
- 帮助与交互文案：`initUsage` / `updateUsage` 的合法平台列表加 `mcode`；`platformLabel(PlatformMCode)` 为
  `MCode`；`selectPlatforms` 的两条 `no platform selected` 提示改为
  `no platform selected: pass --platform claude,opencode,codex,zcode,mcode or --platform all`；
  数字越界提示改为 `invalid platform number %q (choose 1-5 or: claude, opencode, codex, zcode, mcode)`。
- `init`/`update` 的 hook 循环已按 `AllPlatforms` 与 `hookSpecFor` 工作，无需新分支；
  `hooks` 清单记 `mcode`。`--platform all` 会同时写三个平台的 hook 配置。

## 3. 会话身份、前缀与候选名

`SessionIdentity(getenv)` 的判定表改为（顺序即优先级）：

| 条件 | 返回 id | 平台 |
|---|---|---|
| `CLAUDECODE` 非空 | `CLAUDE_CODE_SESSION_ID` 经白名单 | `claude`（白名单不过则空、空平台） |
| 任一 MCode 标志非空：`MCODE_APP_SCHEME`、`MINIMAX_HOOKS_DIR`、`MINIMAX_PROJECT_DIR` | 空（MCode 不导出会话 id 环境变量） | `mcode` |
| `ZCODE_SESSION_ID` 非空 | 该值经白名单 | `zcode` |
| 否则 | `CLAUDE_SESSION_ID` 经白名单 | 空（不加前缀） |

理由：Claude Code 会设 `CLAUDECODE`，保持最高优先；MCode 在 hook 里给 `MINIMAX_HOOKS_DIR` 与
`MINIMAX_PROJECT_DIR`、在 shell 里给 `MCODE_APP_SCHEME`，都不带 id；把 MCode 放在 `ZCODE_SESSION_ID`
之前，避免 MCode 从 ZCode 会话继承 `ZCODE_SESSION_ID` 时把 MCode 会话绑到 ZCode 的 id 上。

`ResolveSession(envID, envPlatform, sources...)`：选中合法 id 后，前缀的规则是
`envPlatform == "mcode"` 时总是取 `mcode`（因为 MCode 的 id 只能来自 hook stdin 或 `--session`，不可能
等于恒空的 envID）；其余平台保持原规则「id == envID 才带 envPlatform」。

- 平台常量在 `internal/task` 导出 `PlatformMCode = "mcode"` 供 `cmd/bonsai` 判断输出格式；
  `platformMCode = PlatformMCode` 作为内部别名或直接用导出常量。
- `bindingNames(prefix, id)` 候选列表改为四个非精确名：`<id>.json`、`zcode-<id>.json`、
  `claude-<id>.json`、`mcode-<id>.json`，仍排除与精确名相同的那个；顺序先精确名再按上述顺序。
- MCode 下 `bonsai task bind --session <mvs_...> <task>` 写出 `mcode-<id>.json`；不带 `--session` 时
  `SessionIdentity` 给不出 id，仍按既有错误退出并提示 `no session id (pass --session <id>)`。

## 4. hook 输出与项目根

- `runSessionStartHook` 在解析出 `envPlatform` 后：`envPlatform == task.PlatformMCode` 时把 `line`
  以一行纯文本写到 stdout（`fmt.Fprintln(os.Stdout, line)`，换行结尾；写失败走 `hookFailed`）；
  其它平台（含平台识别不出）保持 `sessionStartOutput` JSON 信封。空行两种情况都静默。
  `SessionLine` 出错时的 `HookErrorLine` 同样按该平台格式输出（MCode 纯文本，其余 JSON）。
- 项目根锚定顺序：`MINIMAX_PROJECT_DIR` → `CLAUDE_PROJECT_DIR` → 从 cwd 向上。每个候选先
  `task.FindRootFrom`，失败试下一个；MCode 两个变量都设且相等（实测），显式用 `MINIMAX_PROJECT_DIR`
  让意图清楚。

## 5. skill 资产

- 5 个 `.agents/skills/bonsai-{start,plan,code,review,finish}/SKILL.md` 第 3 行的 `description` 把
  冒号加空格改为破折号（` — `），保持单行纯量、无 `: `、不以 YAML 指示符开头；逐字替换见 implement.md。
  这是全平台通用的一份，不加引号——朴素行解析器也不会把引号带进描述。
- `bonsai-start` 的 bind 句改为：
  `With the session task settled — new or picked — run \`bonsai task bind <task>\`, adding \`--session <id>\` when the harness exports no session id (MCode: this session's id from your context); when it fails for want of a session id, say so and carry on unbound.`
- 改完正本运行 `go generate ./internal/assets` 同步 `internal/assets/tree/`。

## 6. 不做什么

MCode 的 custom agent 安装（`~/.minimax/agents/`）与 subagent 适配；用户级 hooks；项目 hook 启用状态的
读写；MCode 其它事件；ZCode/Claude Code 的任何改变。
