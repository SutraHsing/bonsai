Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — MCode Subagents：把 bonsai subagents 适配成 MiniMax Code custom agents

## Goal

Bonsai 已经以 `.claude/agents/*.md` 为唯一正本，渲染 OpenCode、Codex、ZCode 三个平台的 subagent 资产。
本任务按同样的方式为 MiniMax Code（MCode）渲染并安装 `bonsai-coder`、`bonsai-doc-reviewer`、
`bonsai-reviewer` 三个 custom agent，让 5 个 phase skill 里“dispatch the `bonsai-*` agent”的流程在
MCode 里原样可用，不改 skill 文案、不映射到 MCode 内置 subagent。

MCode 的 custom agent 只在用户级数据目录被读取（`<dataDir>/agents/<name>/agent.md`，目录里没有项目级
agent 目录；不接受 symlink），所以本任务需要在资产树里新增 MCode 渲染结果，同时给 `init` / `update`
加一条“逻辑路径 `.minimax/agents/...` → 用户级数据目录”的安装映射，并保持现有 manifest 基线与冲突模型。

| 位置 | 现状 | 改后 |
|---|---|---|
| 渲染 | `.claude/agents/*.md` → opencode / codex / zcode | 另渲染 MCode canonical agent：`.minimax/agents/<name>/agent.md` |
| frontmatter 守卫 | 检查所有路径含 `/agents/` 的 `*.md`，只接受单行 plain scalar | 跳过 `.minimax/agents/` 的 MCode canonical YAML（由渲染测试钉住格式），其余路径规则不变 |
| 平台归属 | `PlatformOf` 不识别 `.minimax/` | `.minimax/` → `PlatformMCode`，平台过滤包含 MCode 渲染文件 |
| 安装路径 | 所有资产写到项目根 `dir` 下 | `.minimax/agents/<name>/agent.md` 写到 MCode 数据目录；其余仍在项目根 |
| 数据目录 | 无 | `MINIMAX_DATA_DIR` > `MAVIS_DATA_DIR` > `~/.minimax`（trim 后判空） |
| 清单 | manifest 只记项目内相对路径 | 仍记逻辑路径 `.minimax/agents/...`，路径与 SHA256 基线不变 |
| init | 只写项目资产 | 额外写入 MCode 用户级 agents；输出实际安装目录 |
| update | 基线外资产按已安装处理；退役未改删除 | MCode agents 也按基线同步；缺失视为未安装可写入；取消选择 mcode 时停止跟踪但保留用户级文件 |
| 测试隔离 | 测试会直接写 `~/.minimax` | `internal/assets` 与 `cmd/bonsai` 包级 TestMain 隔离 `MINIMAX_DATA_DIR`，测试不触碰真实 `~/.minimax` |
| README | 只描述 hook | 补 MCode custom agents 的安装位置、共享与更新/重启说明 |

## Non-goals

- 不修改 `.claude/agents/*.md` 的正本内容，不修改任何 skill 文案或流程；不把 skill 改成调用 MCode 内置
  `worker` / `verifier` / `explore`。
- 不把 MCode agents 放到项目级目录，不用 symlink，不通过 MCode 的 `agent_create` 工具、设置界面或数据库注册。
- 不改 MCode hook 注册、hook 输出格式、会话身份与绑定前缀；不改其他平台（claude/opencode/codex/zcode）的
  资产、渲染格式、hook 配置与行为。
- 不写用户级 hooks 或 MCode 设置；不实现额外的 uninstall 命令。
- 不改 `AGENTS.md`、`internal/assets/harness.md`、归档任务；不触碰 WorkBuddy 平台的未合并工作。
- 不处理 MCode custom agent 的高级 frontmatter 字段（`model`、`tools`、`skills` 等），只写最小可用配置。

## Acceptance criteria

黑盒检查在临时目录进行；`B` 指从任务 worktree 构建的待测二进制
（`B=$(mktemp -d)/bonsai; (cd "$WT" && go build -o "$B" ./cmd/bonsai)`）。
所有黑盒命令都显式传入临时 `MINIMAX_DATA_DIR="$D"` 或临时 `HOME`，并清除 `MAVIS_DATA_DIR`，
绝不使用真实 `~/.minimax`。命令输出除特别说明外以退出码 0 为准。

1. 全套验证：`go build ./... && go vet ./... && go test -count=1 ./...` 通过，
   `gofmt -l cmd internal` 为空；`go generate ./internal/assets` 后再运行一次无 diff
   （`git diff --exit-code internal/assets/tree internal/assets/harness.md` 无输出）。
2. MCode 渲染与同步：
   - 存在 `internal/assets/tree/.minimax/agents/bonsai-coder/agent.md`、
     `internal/assets/tree/.minimax/agents/bonsai-doc-reviewer/agent.md`、
     `internal/assets/tree/.minimax/agents/bonsai-reviewer/agent.md` 三个嵌入文件；
   - 对每个文件用 Ruby YAML 解析 frontmatter 成功，`name` 等于其目录名，
     `x-mavis.displayName` 依次为 `Bonsai Coder`、`Bonsai Doc Reviewer`、`Bonsai Reviewer`，
     `description` 与 `.claude/agents/<name>.md` 的 description 逐字相等，正文与正本正文逐字相等；
   - `go test ./internal/assets -run 'TestRenderAgentFiles|TestRenderedAgentsMatchRoot|TestTreeMatchesCanonicalCopies|TestShippedFrontmatterUniversalYAML' -count=1`
     全部 PASS；`TestShippedFrontmatterUniversalYAML` 增加 fixture：`.minimax/agents/demo/agent.md` 带单引号
     `description` 与嵌套 `x-mavis:` 时返回零问题（被跳过），而其它 `/agents/` 路径（如 `.claude/agents/demo.md`）
     仍被检查并有反例覆盖。
3. `bonsai init --platform mcode`（临时项目 `T`，`MINIMAX_DATA_DIR=$D`）：
   - 退出 0，输出逐行包含三个逻辑路径
     `.minimax/agents/bonsai-coder/agent.md`、`.minimax/agents/bonsai-doc-reviewer/agent.md`、
     `.minimax/agents/bonsai-reviewer/agent.md`，包含逐字一行
     `MCode custom agents: $D/agents (user-level, outside the project)`，
     以及 hook 信任行 `MCode needs this project's hook turned on: Settings → Hooks → Project`；
   - `$T/.bonsai/assets.json` 的 `platforms` 为 `["mcode"]`，`files` 含上述三个逻辑路径，
     其 `sha256` 分别等于 `$D/agents/<name>/agent.md` 的 SHA256；
   - `$D/agents/bonsai-{coder,doc-reviewer,reviewer}/agent.md` 是普通文件且不是 symlink
     （`test -f ... && ! test -L ...`），内容与嵌入副本 `cmp` 一致；
   - 项目根 `T` 下没有 `.minimax/agents`，也没有 `.claude`、`.codex`、`.opencode`、`.zcode` 或 `CLAUDE.md`；
     `$T/.minimax/hooks.json` 存在。
4. MCode 数据目录解析优先级（三个独立临时项目）：
   - `MINIMAX_DATA_DIR=$D1 MAVIS_DATA_DIR=$D2` 时只写到 `$D1/agents/...`，`$D2/agents` 不存在；
   - 仅 `MAVIS_DATA_DIR=$D2`（`MINIMAX_DATA_DIR` 未设）时写到 `$D2/agents/...`；
   - 两者都未设且 `HOME=$H` 时写到 `$H/.minimax/agents/...`；
   - `MINIMAX_DATA_DIR="   "`（trim 后为空）按未设处理，落到 `MAVIS_DATA_DIR`。
5. `update` 缺失重装：在第 3 条的项目中 `rm -rf "$D/agents"` 模拟新机器 clone 后运行 `bonsai update`：
   - 退出 0，输出包含三个 `.minimax/agents/...` 路径与 `MCode custom agents: $D/agents (user-level, outside the project)`，
     不出现 `conflict`；三个文件在 `$D/agents/` 下按嵌入内容重建，manifest 文件集合与哈希不变；
   - 紧接着再运行一次 `bonsai update`：退出 0，输出不含 `.minimax/agents/` 行、不含 `MCode custom agents:`
     且不含 `conflict`，文件内容不变。
6. `update` 冲突与 `--force`：
   - 修改 `$D/agents/bonsai-coder/agent.md`（追加 `# local\n`）后运行 `bonsai update`：退出 1，stdout 最后一行是
     `1 conflict (use --force to overwrite): .minimax/agents/bonsai-coder/agent.md`，被改文件保持原样；
     `bonsai update --force` 退出 0，文件恢复为嵌入内容，之后再运行 `bonsai update` 退出 0 且无冲突；
   - 在只装过 `--platform claude` 的项目里预先创建 `$D/agents/bonsai-reviewer/agent.md`（内容 `foreign\n`），
     运行 `bonsai update --platform claude,mcode`：退出 1，冲突名为 `.minimax/agents/bonsai-reviewer/agent.md`，
     该文件保持 `foreign\n`，另外两个缺失的 MCode agent 被安装；加 `--force` 后覆盖并退出 0。
7. `update` 取消选择 mcode（临时项目已 `init --platform mcode`，数据目录 `$D`，修改其中一个 agent 文件追加标记）：
   - 运行 `bonsai update --platform claude`：退出 0，不出现 `conflict`，输出不含 `- .minimax/agents/`，
     不打印 `MCode custom agents:`；manifest 的 `platforms` 为 `["claude"]`，`files` 不含任何
     `.minimax/agents/`；`.minimax/hooks.json` 中本工具条目被移除；
   - `$D/agents/bonsai-*` 三个文件仍在且修改过的那个保持修改后的字节（不被删除、不被覆盖）；
   - 重新选择：另起一个 `init --platform mcode` 的项目与新的临时数据目录 `$D2`（agents 未修改），依次运行
     `bonsai update --platform claude`、`bonsai update --platform mcode`：第二次退出 0、无冲突，manifest `files`
     重新包含三个 `.minimax/agents/...` 路径；
   - 保留被修改文件的项目上直接运行 `bonsai update --platform mcode`：退出 1，冲突名为被改的
     `.minimax/agents/...` 路径，`--force` 后退出 0 并覆盖为嵌入内容。
8. CLI 输出条件：`bonsai init --platform claude`（临时项目，`MINIMAX_DATA_DIR=$D`）退出 0，输出不含
   `MCode custom agents:`，且 `$D/agents` 不存在；`bonsai init --platform mcode` 输出该行。
9. 测试隔离：`internal/assets` 与 `cmd/bonsai` 两个测试包都有 `TestMain` 把 `MINIMAX_DATA_DIR`
   指向临时目录；每个会修改用户级 agents、断言数据目录内容或测试环境变量优先级的用例都用
   `t.Setenv` 显式设置自己的 `MINIMAX_DATA_DIR` / `MAVIS_DATA_DIR` / `HOME`（未设场景用空串），不依赖
   包级目录或测试执行顺序；在任务验证阶段（dogfood 安装之前）执行 `go test ./...` 前后
   `(ls -d "$HOME/.minimax/agents"/bonsai-* 2>/dev/null || true)` 输出一致（均为空）。
10. README：`grep -n` 在 `README.md` 分别命中 `~/.minimax/agents/`、`MINIMAX_DATA_DIR`、`MAVIS_DATA_DIR`、
    `bonsai-coder`、`bonsai-doc-reviewer`、`bonsai-reviewer`、`shared by every Bonsai project`、
    `leaves the files in place`、`Restart MCode sessions`。
11. 平台过滤与归属：`go test ./internal/assets -run 'TestPlatformOf|TestFilterFilesByPlatform' -count=1`
    通过，且测试覆盖 `.minimax/agents/bonsai-coder/agent.md` 归属 `PlatformMCode`、选 claude 时被过滤、
    选 mcode 时保留。
12. 范围守恒：`git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive .agents/skills .claude/agents`
    无输出。

## 实测与核验依据（2026-12-23，MCode Desktop app.asar）

- MCode 的 custom agent 文件真相是 `<dataDir>/agents/<name>/agent.md`；`AgentFiles.listCanonicalCustomAgents`
  只扫描 `<dataDir>/agents` 直接子目录，`inspectCanonicalCustomAgent` 要求 `agent.md` 是普通文件且拒绝 symlink。
- canonical frontmatter 至少需要 `name`（必须等于目录名）与 `description`；可选 `x-mavis.displayName`。
  未知字段会进入 diagnostics；正文是 system prompt。MCode 用严格 YAML 解析 frontmatter（`yaml.parseDocument`）。
- 数据目录解析顺序：`MINIMAX_DATA_DIR` > `MAVIS_DATA_DIR` > `~/.minimax`（旧名 `~/.mavis` 在本机是软链）。
- 当前 `~/.minimax/agents/` 下没有任何 `bonsai-*` 目录。
