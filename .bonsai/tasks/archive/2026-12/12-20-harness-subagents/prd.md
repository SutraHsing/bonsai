# PRD — 多平台 subagent 定义生成与 init 平台选择

## Goal

`bonsai init` 安装的项目里，`bonsai-coder` 与 `bonsai-reviewer` 不只对 Claude Code 生效，
也分别以 OpenCode、Codex、ZCode 的原生格式落到各自目录；装哪些平台由用户在 init 时选择。

规范源仍是 `.claude/agents/*.md` 一份；其余三份由 `go generate ./internal/assets` 生成进
`internal/assets/tree/`，随现有 manifest / init / update 机制安装、更新并参与冲突检测。

### 平台与产物

| 平台 ID | 产物 | 格式 |
|---|---|---|
| `claude` | `.claude/agents/<name>.md`、`.claude/skills/*` 符号链接、`CLAUDE.md -> AGENTS.md` | 现状不变 |
| `opencode` | `.opencode/agents/<name>.md` | Markdown + YAML frontmatter：重写为 `name`、`description`、`mode: subagent`，正文即 system prompt |
| `codex` | `.codex/agents/<name>.toml` | 独立 TOML：必填 `name`、`description`、`developer_instructions`（规范文件的正文） |
| `zcode` | `.zcode/agents/<name>.md` | Markdown + YAML frontmatter，必填 `name`、`description`；现有规范文件已合法，原样复制 |

共享产物（无论选择哪些平台都安装）：`.agents/skills/**`、`AGENTS.md` 的 harness block、
`.bonsai/tasks/`。`.agents/skills` 是各平台都发现的公共位置，因此选单独平台时不装
`.claude/skills` 链接也不影响该平台读到 skills。

{"ref": ".claude/agents/bonsai-coder.md", "reason": "规范源的 frontmatter 与正文结构"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "规范源的 frontmatter 与正文结构"}
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "现有规范目录同步进 tree/ 的机制，生成物接入点"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate 的同步入口，负责清空并重建 tree/"}
{"ref": "internal/assets/sync_test.go", "reason": "现有防 drift 测试：嵌入副本必须与根正本一致"}
{"ref": "internal/assets/init.go#Init", "reason": "按 Manifest 写文件、链接 skills、链接 CLAUDE.md，平台过滤接入点"}
{"ref": "internal/assets/update.go#Update", "reason": "基于 .bonsai/assets.json 的更新、删除与冲突语义"}
{"ref": "cmd/bonsai/main.go#runInit", "reason": "init 的参数解析与输出，平台选择 CLI 入口"}
{"ref": "cmd/bonsai/main_test.go", "reason": "init 输出、拒绝多余参数与 guard 的现有测试风格"}

各 harness 依据（已核对）：

- OpenCode v2.3.2 实际扫描 `.opencode/{agent,agents}/**/*.md`；`mode` 缺省为 `primary`，
  subagent 必须写 `mode: subagent`，`description` 会展示给选择 subagent 的模型。
- Codex 递归扫描 `.codex/agents/*.toml`，每个文件一个 agent，按 `name` 标识，
  三个必填字段缺一不可，权限与 MCP 继承主 agent。
- ZCode 读取 `<project>/.zcode/agents/<name>.md`，YAML frontmatter 必填 `name`
  （字母、数字、连字符，3–50 字符）与 `description`，正文即 system prompt。

### 平台选择 UX

- **Flag**：`bonsai init --platform claude,opencode`，逗号分隔且可重复传入；
  值 `all` 等价于四个平台全选。非法平台名报错并列出合法 ID。至少选择一个平台。
- **无 flag 时交互选择**：列出带编号的平台清单，读取一行输入；直接回车或 `all` 选全部，
  也可输入编号或平台 ID（逗号分隔）。输入在 EOF 前到达时（包括无结尾换行）照常处理；
  只有 EOF 且读到空内容（非交互且无输入）时报错并提示用 `--platform`，不默认安装任何平台。
- 选择结果按固定顺序写入 `.bonsai/assets.json` 的 `platforms` 字段；manifest 的 `files`
  只列共享产物与所选平台的产物，磁盘上也只写这些文件。
- `bonsai update` 默认沿用 manifest 记录的 `platforms`；也接受同一个 `--platform` flag
  用来变更平台选择（新增平台安装其文件，移除平台按 update 现有语义删除未修改文件、
  保留已修改文件并报冲突）。不带 `platforms` 的旧 manifest 视为 `["claude"]`。
- 交互选择只发生在 `bonsai init`；`bonsai update` 不留 stdin，换平台用 flag 显式指定。

## Non-goals

- 不改 `.claude/agents/*.md` 的内容：规范定义本身保持现状。
- 不做平台自动探测（根据已安装 CLI 或已有配置目录推断），选择只来自交互或 flag。
- 不改 skills、AGENTS.md、CLAUDE.md 的格式与内容，不新增其他 harness 的 subagent 输出。
- 不处理用户级全局目录（`~/.config/opencode/agents`、`~/.codex/agents`、`~/.zcode/agents`）。
- 不在仓库根目录额外生成 `.opencode` / `.codex` / `.zcode` 副本：仓库自身是规范源，
  只有 `internal/assets/tree/` 携带生成物。
- 不引入 TOML 解析/写入依赖，也不引入 TUI 依赖（交互提示用标准库读取一行）。
- 不修改 `internal/task` 与 `.bonsai/tasks/archive`。

## Acceptance criteria

1. `go build ./... && go vet ./... && go test -count=1 ./...` 通过，`gofmt -l cmd internal` 为空，
   `go generate ./internal/assets` 幂等（第二次运行无 diff），`go.mod` 无新增依赖。
2. 生成物齐全：
   - `internal/assets/tree/.opencode/agents/bonsai-coder.md` 与 `bonsai-reviewer.md` 存在，
     frontmatter 含 `mode: subagent`，正文与规范文件正文一致；
   - `internal/assets/tree/.codex/agents/bonsai-coder.toml` 与 `bonsai-reviewer.toml` 存在，
     每个含与文件名一致的 `name`、`description`、`developer_instructions`，后者为规范文件正文；
   - `internal/assets/tree/.zcode/agents/bonsai-coder.md` 与 `bonsai-reviewer.md` 存在，
     且与 `.claude/agents/` 下同名文件字节一致。
3. 渲染与防 drift 有测试守住：`go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestRendered"` 通过；
   改规范文件而不重新生成时，测试能报出差异。
4. 平台选择行为：
   - 空目录执行 `bonsai init --platform opencode,codex` 后，共享产物与 OpenCode / Codex 文件存在，
     `.claude/agents`、`.claude/skills`、`CLAUDE.md`、`.zcode/agents` 不存在；
     manifest 的 `platforms` 为 `["opencode","codex"]`，`files` 不含未选平台的文件。
   - `--platform all`、`--platform opencode,codex`、重复 `--platform opencode --platform codex`
     得到同一安装结果；非法平台名返回错误并列出合法 ID。
   - 交互路径有测试覆盖：输入空行选全部；输入编号或平台 ID 选对应平台；stdin EOF 报错并提示 `--platform`。
   - `bonsai init --platform all` 安装 10 个原有资产加 6 个平台文件，原符号链接与
     AGENTS.md harness block 行为不变。
   - `bonsai update` 沿用 manifest 的平台选择；缺 `platforms` 的旧 manifest 只同步 `claude`；
     `bonsai update --platform claude,opencode` 增删平台文件并更新 manifest，
     已修改的待删文件按现有冲突规则保留并报冲突。
5. 本机 OpenCode 实测：在 `bonsai init --platform opencode` 后的临时目录运行
   `opencode debug agents`，列出 `bonsai-coder` 与 `bonsai-reviewer`，两者 `mode` 为 `subagent`。
   本机没有 `opencode` CLI 时跳过此条，不阻塞其他环境。
6. README 的 Install 一节说明 `bonsai init` 会交互选择平台，并给出 `--platform` 用法；
   现有无条件描述的 `CLAUDE.md` 链接改为仅选 `claude` 时成立：
   `grep -n -- '--platform' README.md` 有输出。
7. `internal/task` 与归档任务零改动：`git diff <base> -- internal/task .bonsai/tasks/archive` 为空。
