# PRD — Claude Code Hooks：把 SessionStart hook 注册进 `.claude/settings.json`

## Goal

Bonsai 已经为 ZCode 注册了 SessionStart hook（`bonsai hook session-start`）。本任务把同一套
hook 适配到 Claude Code：`bonsai init` / `update` 在选中 `claude` 时把条目合并进项目级
`.claude/settings.json`，沿用同一条 hook 命令与输出；并处理一个 Claude Code 特有的工作目录问题：
会话 cwd 漂进任务 worktree 时，hook 仍以主 checkout 为项目根。

`bonsai hook session-start` 的 I/O 协议本身已经兼容 Claude Code（stdin 的 `session_id`、
stdout 的 `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"..."}}`、
环境变量 `CLAUDECODE` / `CLAUDE_CODE_SESSION_ID`），本次不改输出的那一行，也不新建 hook 子命令。

| 位置 | 现状 | 改后 |
|---|---|---|
| 注册 | 只写 `.zcode/config.json` | 选中 `claude` 时也写 `.claude/settings.json` |
| `internal/assets/hooks.go` | 单一 ZCode 布局写死 | 按平台取布局：配置文件、嵌套路径、分组 matcher、全局开关提示 |
| `.bonsai/assets.json` 的 `hooks` | 只记 `zcode` | 按平台记 `claude`、`zcode` |
| `init` / `update` 输出 | 只有 ZCode 的信任提示 | init 按选中的带 spec 平台、update 按本次新增条目的平台输出各自提示 |
| hook 找项目根 | 从 cwd 向上找 `.bonsai/` | hook 里优先从 `CLAUDE_PROJECT_DIR` 向上找，失败再退回 cwd |
| README | 只提 ZCode hook | 两种平台的注册、信任与关闭办法 |
| `.gitignore` | 忽略 `.zcode/config.json` 等 dogfood 产物 | 同样忽略生成的 `.claude/settings.json` |

{"ref": "internal/assets/hooks.go", "reason": "现有 ZCode 注册逻辑"}
{"ref": "internal/assets/init.go#Init", "reason": "注册的 init 入口与先读校验后写顺序"}
{"ref": "internal/assets/update.go#Update", "reason": "注册的 update 入口、摘除与冲突规则"}
{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "hook 取项目根的位置"}
{"ref": "internal/task/store.go#FindRoot", "reason": "从 cwd 向上找 .bonsai/"}
{"ref": "internal/task/session.go#SessionIdentity", "reason": "Claude Code 会话身份的现有识别"}

### 背景与依据（为什么这样做）

- **Claude Code 的配置形状**：项目级共享配置是 `.claude/settings.json`（会进 git；
  `.claude/settings.local.json` 是个人配置，不选）。hook 树为 `hooks.SessionStart`，数组元素是
  matcher 分组 `{ "matcher"?: "...", "hooks": [...] }`；没有 ZCode 的 `hooks.enabled`，全局关闭是
  根上的 `"disableAllHooks": true`。配置文件是严格 JSON，允许保留其它键；Bonsai 只在必须改动时
  才重写（键会重排、两空格缩进，与 ZCode 的取舍相同）。
- **matcher 排除 `clear`**：用户确认 `/clear` 按 ZCode 语义处理，不触发这条 hook，所以 Claude Code
  的分组带 `"matcher": "startup|resume|compact"`，与新会话、resume、compact 三个触发点对齐；
  `clear`（以及 `fork`）不匹配。ZCode 分组保持没有 matcher。
- **hook 的工作目录问题**：Claude Code 的 hook 在调用时的当前目录运行，会跟随会话的 cd；而
  worktree 里因为 `.bonsai/tasks/archive` 是受跟踪文件，也存在一个 `.bonsai/` 目录。主会话一旦
  cd 进 worktree，再从 cwd 找根就会停在 worktree，那里没有当前任务和 `.runtime/sessions`
  绑定记录，hook 会静默。Claude Code 在 hook 环境里提供 `CLAUDE_PROJECT_DIR`（会话启动目录，
  不随 cd 变），所以 hook 优先从它向上找 `.bonsai/`，失败再退回 cwd。这不需要改注册条目，
  ZCode 没有这个变量、行为不变。
- **信任与生效**：Claude Code 在交互式会话里先问文件夹的 workspace trust，信任后才运行来自
  settings 的 hook；`/hooks` 只是只读查看；没有按内容记信任摘要（不像 ZCode），也没有按条目的
  持久关闭字段。因此不要写 `disableAllHooks`，只在它已是 `true` 时提示；`update` 的冲突判定
  仍靠清单的 `hooks` 记录。

### 注册：`.claude/settings.json`

- 选中 `claude` 时，在 `hooks.SessionStart` 数组末尾追加一个分组：

  ```json
  {
    "matcher": "startup|resume|compact",
    "hooks": [
      { "type": "command", "command": "bonsai hook session-start", "timeout": 10 }
    ]
  }
  ```

  条目本身与 ZCode 的那一个（`hookEntry()`）逐字节相同，只有外层分组多 matcher。
- 识别本工具的条目：在 `hooks.SessionStart` 任意分组里，存在 `type` 为 `command` 且
  `command` 为 `bonsai hook session-start` 的条目（ZCode 的手写 `process` 形式不适用于
  Claude Code）。已在则不动文件；用户在本工具条目上加的任何字段或改 matcher 都不改回。
- 只添加缺失的条目；已有分组、其它事件（`PreToolUse`、`Stop` 等）、其它顶层键原样保留。
  不写 `disableAllHooks`。若 `.claude/settings.json` 根的 `disableAllHooks` 为 `true`，输出一行
  提示（见下），配置不动；与 ZCode 的 `hooks.enabled` 提示一样，这个提示在每次注册通过时
  都给出，无论条目是否本次新增。
- 摘除：`update` 里 `claude` 不再生效且旧清单记了 `claude` 时，删掉本工具条目，空组一并删掉，
  其余内容保留；文件不需要变时不写。
- 冲突：旧清单记了 `claude` 而配置里条目被手工删掉时，`update` 报 `.claude/settings.json`
  冲突、退出 1、不加回；`--force` 加回。记录在冲突解决前照旧保留。
- 读写校验与 ZCode 同一套：文件不存在或全空白当 `{}`；根非对象，或 `hooks` 非对象、
  `hooks.SessionStart` 非数组时报错并指明 `.claude/settings.json`，什么都不写。`init` 与
  `update` 都先把所有要读的平台配置读完、校验完，再写任何文件。
- 提示逐字：
  - `disableAllHooks` 为 `true`：`disableAllHooks is true in .claude/settings.json; the SessionStart hook stays off until you set it to false`
  - 本次新添加条目时的信任提示：`Claude Code holds the hook until you accept this workspace's trust prompt; review it with /hooks`
- ZCode 的配置格式、合并规则、`hooks.enabled` 两条提示、信任提示逐字不变。

### hook 找项目根

- `runSessionStartHook` 取项目根的顺序：环境变量 `CLAUDE_PROJECT_DIR` 非空时先从该目录向上找
  `.bonsai/`；找到就用；没设、目录不存在或向上没找到时，退回现在的从 cwd 向上找。
- 只有 hook 子命令用这个变量；`task bind`、`task new` 等其它命令行为不变。
- 输出那一行、stdin 的解析、静默与退出码规则都不变。

### 默认采用、可在此否决

- **配置文件选 `.claude/settings.json`**（项目共享、可提交），不选 `settings.local.json`。
- **matcher 只含 `startup|resume|compact`**，不含 `clear`、`fork`。
- **不写 `disableAllHooks`**，只在其已是 `true` 时提示。
- **信任提示文案**用上面那句英文，`init` 在选中 `claude` 时输出，`update` 只在本次新添加
  条目时输出；与 ZCode 的提示各自独立，两个平台都新增时两行都输出，顺序按平台规范顺序
  （claude 在 zcode 前）。
- **README** 的 Install 一节同时说清两种平台 hook 的信任与关闭办法；Claude Code 的配置
  `.claude/settings.json` 与 `.bonsai/assets.json` 一样提交进 git（本仓库自己的 dogfood
  产物在 `.gitignore` 里忽略）。

## Non-goals

- **不改 ZCode 的任何行为。** ZCode 的 hook 工作目录是否会随会话变化没有实测、没有证实；
  若它也能漂进 worktree，同一类问题可能存在，但本任务不调查、不修、不改
  `.zcode/config.json` 形状或提示文案。
- **不支持把会话直接开在 linked worktree 里**：按现有约定会话与 bonsai 命令留在主 checkout；
  本任务不把 `FindRoot` 改成识别 linked worktree 并回到主 checkout，那影响所有命令，是另一件事。
- 不注册 Claude Code 的其它 hook 事件（拦截类、Stop、PreToolUse 等），不做每轮状态比对。
- 不改 `bonsai hook session-start` 的输出内容、绑定记录格式、`task.json` 字段、AGENTS.md 的
  harness block、归档任务。
- 不处理 OpenCode、Codex；不做插件分发；不改 `settings.local.json` 或用户级
  `~/.claude/settings.json`。

## Acceptance criteria

`bonsai` 指 `go build` 出的本仓库二进制。黑盒检查在临时目录里做；从 Claude Code / ZCode 会话
里跑测试时，凡断言"没有会话 id"或"没有项目根锚点"的先清空 `ZCODE_SESSION_ID`、
`CLAUDE_SESSION_ID`、`CLAUDE_CODE_SESSION_ID`、`CLAUDECODE`、`CLAUDE_PROJECT_DIR`。

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等。
2. 在临时目录 `bonsai init --platform claude` 后：
   - `.claude/settings.json` 存在，`hooks.SessionStart` 恰好一个分组，`matcher` 为
     `startup|resume|compact`，`hooks` 恰好一条：`type=command`、`command=bonsai hook session-start`、
     `timeout=10`；没有 `disableAllHooks` 键；
   - `.bonsai/assets.json` 的 `hooks` 含 `claude`；
   - 输出含信任提示那一行；没有创建 `.zcode/config.json`。
3. 注册幂等：紧接着 `bonsai update` 退出 0，`.claude/settings.json` 与 `.bonsai/assets.json`
   逐字节不变，输出不含 `conflict`。
4. 边界（各用一份预置的 `.claude/settings.json` 验证）：
   - 已有其它顶层键、其它事件 hook、`SessionStart` 里别的分组：合并后全部保留，数字写法
     （`1.0`、`1e3`）与 `<`、`>`、`&` 不被改写；新分组追加在数组末尾；
   - 本工具条目已存在（哪怕带额外字段或不同 matcher）：文件逐字节不变，不加第二份；
   - `"disableAllHooks": true`：保持 `true`，输出含 `disableAllHooks is true in .claude/settings.json`；
     条目已存在、本次未新增的 update 通过同样输出这条提示；
   - 手工删掉条目后 `bonsai update`：退出 1，输出含 `.claude/settings.json` 与 `conflict`，
     条目没有被加回；`bonsai update --force` 后加回；
   - `bonsai update --platform zcode`（不再选中 `claude`）：条目被摘掉，空组删掉，其它内容
     不变，清单不再记 `claude`；
   - 不是合法 JSON，或 `hooks` / `hooks.SessionStart` 类型不对：非 0 退出，报错指明
     `.claude/settings.json`，文件未被改写；
   - 空文件：当作 `{}`，正常写入。
5. `bonsai init --platform claude,zcode`：两份配置各有一条本工具条目，ZCode 的形状与提示不变；
   `bonsai init --platform codex` 不创建 `.claude/settings.json` 或 `.zcode/config.json`。
6. hook 找根：在临时项目 A（有未完成任务并已绑定会话）之外另建目录 B，B 下有自己的
   `.bonsai/` 但无任务（模拟 worktree）；在 B 里运行 `bonsai hook session-start`：
   - `CLAUDE_PROJECT_DIR=A`、stdin 给该会话 id：输出 A 里该任务的绑定那一行，退出 0；
   - `CLAUDE_PROJECT_DIR` 未设（或指向不存在的目录）：输出为空、退出 0；
   - `CLAUDE_PROJECT_DIR` 指向 A 的子目录：同样从它向上找到 A 并输出那一行；
   - 不带该变量时行为与现有 ZCode 路径一致（`internal/task` 测试不改语义；`cmd/bonsai` 里
     仅信任提示相关测试按新平台提示调整）。
7. ZCode 行为不变：`.zcode/config.json` 的写入形状、两条提示、信任提示、摘除/冲突规则与
   hook 输出不变；受 Claude 注册影响的现有测试（如默认平台为 claude 的 update 快照、
   信任提示常量）按 implement 清单显式调整后全部通过。
8. README：`grep -n "claude/settings.json" README.md` 有输出，且提到 Claude Code 的 workspace
   trust、用 `/hooks` 查看、关闭办法（`disableAllHooks` 或删条目）。
9. `.gitignore` 的 dogfood 区包含 `.claude/settings.json`；仓库里已跟踪的 `.claude/agents`、
   `.claude/skills` 不受影响。
10. AGENTS.md 与 `internal/assets/harness.md` 无改动；`.bonsai/tasks/archive` 无改动。

{"ref": "cmd/bonsai/hook_test.go", "reason": "现有 hook 契约与测试变量清理方式"}
{"ref": "internal/assets/hooks_test.go", "reason": "现有注册边界测试风格"}
{"ref": "README.md", "reason": "Install 一节现有 ZCode hook 说明"}
{"ref": ".gitignore", "reason": "dogfood 产物忽略区"}
