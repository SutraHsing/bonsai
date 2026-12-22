Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch

# PRD — MCode Hooks：把 SessionStart hook 接入 MiniMax Code

## Goal

Bonsai 已经为 ZCode 和 Claude Code 注册 SessionStart hook（`bonsai hook session-start`）。
本任务把同一套 hook 适配到 MiniMax Code（MCode），并补上 MCode 上工作流能真正跑起来的前提：
skill 的 frontmatter 能被 MCode 的严格 YAML 解析器读取。

MCode 的机制与两个平台不同：项目级 hook 文件是 `.minimax/hooks.json`（`hooks.SessionStart` 数组，
没有 `events` 层，没有可写的全局开关），项目 hook 要在 MCode 设置里手工打开；SessionStart 的
注入上下文用 stdout 纯文本而不是 `hookSpecificOutput` JSON 信封；会话 id 只出现在 hook 的
stdin `session_id` 与 MCode 的会话上下文里，不在环境变量中；hook 子进程的环境被清洗过（实测
不继承 `MCODE_APP_SCHEME`）。本任务按这些事实适配。

| 位置 | 现状 | 改后 |
|---|---|---|
| 平台列表 | claude、opencode、codex、zcode | 新增 `mcode`，`all` 包含它 |
| hook 注册 | `.claude/settings.json`、`.zcode/config.json` | 选中 `mcode` 时写 `.minimax/hooks.json` |
| hook 输出 | 一律 `hookSpecificOutput` JSON | MCode 进程输出纯文本一行，其余平台不变 |
| hook 找项目根 | `CLAUDE_PROJECT_DIR` → cwd | `MINIMAX_PROJECT_DIR` → `CLAUDE_PROJECT_DIR` → cwd |
| 会话身份 | 识别 claude / zcode | 识别 mcode（无环境会话 id，平台来自 MCode 标志） |
| 绑定记录 | `zcode-<id>.json` / `claude-<id>.json` / `<id>.json` | 另加 `mcode-<id>.json`，MCode 下优先带前缀 |
| `bonsai-start` skill | bind 不带参数 | 无环境 id 的 harness 传 `--session <id>` |
| 5 个 phase skill | description 含 `: `，MCode 解析失败不加载 | 改为不含 `: ` 的通用纯量，所有平台兼容 |
| README / CLI 帮助 | 只列四个平台与两种 hook 配置 | 补 `mcode`、`.minimax/hooks.json` 与开启方式 |

## Non-goals

- 不安装 MCode 的 custom agent（`~/.minimax/agents/`）；MCode 的 subagent 适配另立任务。
- 不写用户级 `~/.minimax/hooks.json`；不读写 MCode 设置里的项目 hook 启用状态。
- 不实现 MCode 的 PreCompact / PostCompact / Stop 等其它事件。
- 不改 ZCode / Claude Code 的配置形状、条目、提示与 JSON 输出。
- 不改现有 5 个 skill 的流程内容（除 description 去冒号与 `bonsai-start` 的 bind 一句）。
- 不改 `AGENTS.md` 与 `internal/assets/harness.md`，不改归档任务。

## Acceptance criteria

`bonsai` 指从任务 worktree `go build -o "$B" ./cmd/bonsai` 出的待测二进制。黑盒检查在临时目录做；
需要“非 MCode 环境”时清掉 `MCODE_APP_SCHEME`、`MINIMAX_HOOKS_DIR`、`MINIMAX_PROJECT_DIR`、
`CLAUDECODE`、`ZCODE_SESSION_ID`、`CLAUDE_SESSION_ID`、`CLAUDE_CODE_SESSION_ID`。

1. 全套验证：`go build ./... && go vet ./... && go test -count=1 ./...` 通过，
   `gofmt -l cmd internal` 为空，`go generate ./internal/assets` 再运行一次无 diff。
2. 5 个 skill 的 frontmatter 是合法 YAML：对 `.agents/skills/*/SKILL.md` 提取 frontmatter 用
   `ruby -ryaml -e 'YAML.safe_load(...)'` 解析全部成功，且 description 不含 `: `；嵌入副本与正本
   一致（`go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd'` 通过）。
3. `bonsai init --platform mcode`（临时目录）：
   - `.minimax/hooks.json` 逐字节等于下文“期望文件”；没有 `.zcode/config.json` 或 `.claude/settings.json`；
   - `.bonsai/assets.json` 的 `platforms` 为 `["mcode"]`、`hooks` 为 `["mcode"]`；
   - 输出含 `MCode needs this project's hook turned on: Settings → Hooks → Project`。
4. `update`：紧接着 `bonsai update` 退出 0、`.minimax/hooks.json` 逐字节不变、输出不含 `conflict`；
   手工删掉条目后 `bonsai update` 退出 1 且最后一行是
   `1 conflict (use --force to overwrite): .minimax/hooks.json`，条目没被加回，`--force` 后加回；
   `bonsai update --platform claude` 摘掉 mcode 条目、清单不再记 mcode，同时写 `.claude/settings.json`；
   `.minimax/hooks.json` 不是合法 JSON 或 `hooks.SessionStart` 非数组时退出非 0，报错指明
   `.minimax/hooks.json`，文件未被改写，`init` 失败时没有写任何资产或清单。
5. 已有内容保留：预置 `.minimax/hooks.json` 含其它顶层键、其它事件、`SessionStart` 里其它分组、
   数字写法 `1.0` / `1e3` / 超出 float64 的整数、字符串 `<a&b>` 与顶层 `"enabled": false`，注册后这些
   值不变、我们的条目追加在数组末尾、没有新增 `events` 层或 `enabled` 字段。
6. 绑定前缀（临时项目，建任务 demo）：`MCODE_APP_SCHEME=minimax-cn bonsai task bind --session mvs_demo demo`
   退出 0，写出 `.bonsai/.runtime/sessions/mcode-mvs_demo.json`（内容两空格缩进、`{"task": "<demo 目录名>"}`、
   结尾换行），且没有无前缀的 `mvs_demo.json`；同一环境不带 `--session` 时退出非 0 并报
   `no session id (pass --session <id>)`。
7. MCode hook 输出：上述绑定后，在项目根执行
   `env -i PATH="$PATH" HOME="$HOME" MINIMAX_HOOKS_DIR="$T/.minimax" MINIMAX_PROJECT_DIR="$T" CLAUDE_PROJECT_DIR="$T" $B hook session-start`
   并从 stdin 喂 `{"source":"startup","hook_event_name":"SessionStart","session_id":"mvs_demo"}`：
   退出 0，stdout 恰为 `[bonsai] session task: <demo 目录名> (planning) → bonsai-plan` 加一个换行，
   不含 `{`；项目里没有任务时 stdout 为空、退出 0。
8. 项目根锚定：在上面环境里把 cwd 切到一个自带 `.bonsai/` 的诱饵子目录，hook 仍以
   `MINIMAX_PROJECT_DIR` 为根并输出第 7 条的任务行；只给 `CLAUDE_PROJECT_DIR` 时同 Claude Code 行为。
9. 其它平台不变：清掉 MCode 变量、设 `ZCODE_SESSION_ID=mvs_demo`（或加 `CLAUDECODE=1` 与
   `CLAUDE_CODE_SESSION_ID=mvs_demo`）运行同一 hook stdin，stdout 仍是
   `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"..."}}` JSON 信封。
10. 候选名兼容：只存在 `mcode-<id>.json` 时，不带任何 MCode 标志的运行也能通过候选名读到绑定，输出仍是 JSON 信封，其 `additionalContext` 为第 7 条的那一行。
11. `bonsai-start` skill：`grep -n -- '--session' .agents/skills/bonsai-start/SKILL.md` 命中 step 1 的 bind 句；
    README 的 `grep -n` 分别命中 `mcode`、`.minimax/hooks.json`、`Settings → Hooks → Project`、`switches it off again`。
12. `git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive` 为空。

### 期望的 `.minimax/hooks.json`（init 产物，逐字节）

```json
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "command": "bonsai hook session-start",
            "timeout": 10,
            "type": "command"
          }
        ]
      }
    ]
  }
}
```

（末尾带一个换行。）

## 实测依据（2026-12-22，MCode Desktop）

- 真实 SessionStart hook 的 stdin 为
  `{"source":"startup","hook_event_name":"SessionStart","session_id":"mvs_d6aab468b54d4585bc4838f3e9c7e31c",...}`，
  与新建会话的 session id 一致（也与 agent 上下文里的 `sessionId` 同源）。
- hook 子进程环境被清洗：只有 `HOME`、`LANG`、`PATH`、`PWD`、`SHELL`、`SHLVL`、`TERM`、`TMPDIR`、`USER`
  与 `MINIMAX_PROJECT_DIR`、`MINIMAX_HOOKS_DIR`、`MINIMAX_HOOKS_DATA`、`CLAUDE_PROJECT_DIR`、
  `CODEX_PROJECT_DIR`；**没有 `MCODE_APP_SCHEME`**。Bash 工具 shell 里有 `MCODE_APP_SCHEME=minimax-cn`
  且没有任何会话 id 环境变量。
- hook stdout 的纯文本行在 exit 0 时被注入下一会话上下文；`hookSpecificOutput` JSON 信封不在 MCode
  文档承诺的 SessionStart 注入方式里，所以 MCode 走纯文本。
