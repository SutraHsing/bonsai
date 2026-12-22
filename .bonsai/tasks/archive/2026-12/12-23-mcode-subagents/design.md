# Design — MCode Subagents：把 bonsai subagents 适配成 MiniMax Code custom agents

参考现有三平台渲染与用户级资产缺失的现实，本任务新增一个 MCode 渲染目标、一条用户级路径映射与
`update` 的少数分支；manifest schema 不改，逻辑路径仍是 `.minimax/agents/<name>/agent.md`。

```ref
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "三平台 subagent 渲染与 parseAgentFile"}
{"ref": "internal/assets/platforms.go#PlatformOf", "reason": "按路径前缀归属平台"}
{"ref": "internal/assets/init.go#Init", "reason": "init 的写入顺序与清单"}
{"ref": "internal/assets/update.go#Update", "reason": "update 的基线、冲突、退役与 manifest"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate 同步嵌入资产"}
{"ref": "internal/assets/frontmatter_test.go", "reason": "扫描 /agents/ 下 *.md 的通用 frontmatter 守卫"}
```

## 1. MCode 机制（2026-12-23 核验）

- custom agent 只从用户级数据目录加载：`<dataDir>/agents/<name>/agent.md`。项目级 `.minimax/` 只支持
  项目配置（含 `hooks.json`）、`skills/`、`ptc/` 等，没有项目级 agents 目录，也没有环境变量或配置能把
  agent 目录指向项目内。读取时 `readCanonicalAgentConfig` 拒绝 symlink，标准文件读取用 `O_NOFOLLOW`。
- 数据目录：trim 后非空的 `MINIMAX_DATA_DIR` → trim 后非空的 `MAVIS_DATA_DIR` → `os.UserHomeDir()/.minimax`。
- canonical Markdown：`---\n<YAML>\n---\n\n<body>`。frontmatter 必需 `name`（与目录名一致）与
  `description`；可选字段含 `model`、`effort`、`modelMode`、`tools`、`disallowedTools`、`mcpServers`、
  `skills`、`x-mavis`（`x-mavis.displayName`、`avatar` 等）。未知字段产生 diagnostic。正文即 system prompt。
- MCode 自己的 writer 用 `yaml.stringify` 输出 frontmatter 与 `---\n` + 正文；我们的渲染不依赖 MCode 的
  JS writer，只写它可解析的等价 YAML。
- 现有 `~/.minimax/agents/coder/agent.md`、`general/agent.md` 使用 `name` / `description` /
  `x-mavis.displayName` 的最小形状，本任务的渲染与其一致。

## 2. 渲染与平台归属

`RenderAgentFiles` 在现有 OpenCode / Codex / ZCode 三个输出外新增：

`.minimax/agents/<name>/agent.md`：

```markdown
---
name: <name>
description: '<description，单引号按 YAML 规则把内部单引号写两遍>'
x-mavis:
  displayName: '<由 name 派生的显示名>'
---

<body（parseAgentFile 修剪后的正文，保留单个结尾换行）>
```

- `name` 原样写（canonical agent 名为稳定的 kebab-case），目录名与 `name` 同源。
- `description` 与 `x-mavis.displayName` 一律用 YAML 单引号标量：新增小函数
  `yamlQuoted(s string) string` → `"'" + strings.ReplaceAll(s, "'", "''") + "'"`。单行描述不含换行；
  单引号能安全容纳冒号、双引号、反斜杠与 Unicode。这样未来 description 出现 `: ` 或引号也不会破坏 YAML。
- `displayName` 由 `name` 派生：按 `-` 切分，对每个非空段的第一个 rune 做 `unicode.ToUpper`，用空格连接
  （`bonsai-doc-reviewer` → `Bonsai Doc Reviewer`）。
- 不写 `model`、`tools`、`skills` 等字段，让 MCode 使用默认继承；与正本正文里的“不派发子代理”等约束
  保持由 system prompt 表达。
- `PlatformOf` 增加 `strings.HasPrefix(path, ".minimax/")` → `PlatformMCode`；`FilterFiles` 复用前缀规则，
  mcode 未选中时过滤掉三个渲染文件。`PlatformMCode` 已在 `AllPlatforms` 末尾，顺序不变。
- `internal/assets/sync_test.go` 的 `isRenderedPath` 增加 `.minimax/agents/` 前缀；`RenderAgentFiles` 的
  输出集会由现有 `TestRenderedAgentsMatchRoot` 与 `TestTreeMatchesCanonicalCopies` 自动钉住。
- 通用 frontmatter 守卫 `frontmatterProblems`（`frontmatter_test.go`）按路径含 `/agents/` 的 `*.md` 检查，
  只接受单行 plain scalar；MCode canonical 的嵌套 `x-mavis:` 与单引号标量必然违反它。决策：在
  `frontmatterProblems` 中对 `strings.HasPrefix(path, MCodeAgentsPrefix)` 直接跳过，并更新守卫注释
  说明理由（MCode 文件由 MCode 的严格 YAML parser 读取，字节格式由 `TestRenderAgentFiles` 精确模板与
  `TestRenderedAgentsMatchRoot` 钉住）；在 `TestShippedFrontmatterUniversalYAML` 增加一个
  `.minimax/agents/demo/agent.md` 反例说明它被跳过，其它 `/agents/` 路径的规则与反例保持不动。不要用
  `isRenderedPath` 做豁免（它同时含 `.opencode/agents/` 与 `.zcode/agents/`，会放松这些平台）。

## 3. 安装路径与数据目录

新增 `internal/assets/mcode.go`（实现细节）：

```go
// 逻辑资产前缀：保留在嵌入树与 manifest 中，便于 PlatformOf / FilterFiles 与跨机器基线。
const MCodeAgentsPrefix = ".minimax/agents/"

func mcodeDataDir() (string, error)   // MINIMAX_DATA_DIR > MAVIS_DATA_DIR > UserHomeDir()/.minimax
func isMCodeAgent(path string) bool   // strings.HasPrefix(path, MCodeAgentsPrefix)
func assetPath(dir, path string) (string, error)
```

- `mcodeDataDir`：按顺序读环境变量，`strings.TrimSpace` 后非空才采用；否则
  `filepath.Join(home, ".minimax")`，`os.UserHomeDir()` 出错时返回带 `locating MCode data directory` 的错误。
- `assetPath(dir, path)`：`path` 以 `.minimax/agents/` 开头时，`rest = strings.TrimPrefix(path, ".minimax/agents/")`，
  返回 `filepath.Join(dataDir, "agents", filepath.FromSlash(rest))`；其余返回
  `filepath.Join(dir, filepath.FromSlash(path))`。结果形如 `<dataDir>/agents/bonsai-coder/agent.md`。
- 只映射 `.minimax/agents/` 前缀，不映射整个 `.minimax/`，避免将来项目级 `.minimax/` 资产被误写到用户目录。
- manifest 的 `files` 仍记逻辑路径 `.minimax/agents/<name>/agent.md` 与内容 SHA256；不写绝对路径，保证
  `.bonsai/assets.json` 可跨机器提交/复用（每台机器按自己的数据目录解析）。
- `Result` 增加字段：

  `MCodeAgentsDir string // 本次写入 MCode agents 时的 <dataDir>/agents；未写为空`

  `Init` 在选中 mcode 时预检 `mcodeDataDir()`（在第一个写入之前），并把
  `res.MCodeAgentsDir = filepath.Join(dataDir, "agents")`；`Update` 在本次 `res.Files` 含任一
  `isMCodeAgent` 路径时同样设置。找不到 home 等错误在写入前返回，不留下半装状态。

## 4. init / update 契约

### init

- 在读取并校验 hook 配置之后、`.bonsai/tasks` 创建与任何资产写入之前，若选中 mcode 则先解析数据目录。
- 写每个资产时用 `assetPath(dir, f.Path)` 得到真实路径；MCode agents 写入 `<dataDir>/agents/<name>/agent.md`，
  创建父目录（`writeFile` 已有 `MkdirAll`）。
- 与项目内资产一致，init 不保留已有的同名目标文件（覆盖写），因为 manifest 要记录当前嵌入内容的基线。
  风险：用户目录下的同名 `bonsai-*` custom agent 会被覆盖；名字是 Bonsai 保留名，README 说明共享状态。
- `res.Files` 仍列出全部逻辑路径（顺序按 Manifest 路径序，`.minimax/...` 在 `.codex` 与 `.opencode` 之间）。

### update

- 所有 live 与（非 MCode 的）retired 文件都用 `assetPath(dir, f.Path)` 读写删；写入前若 live 集合含
  MCode agent 则先解析一次数据目录，解析失败在写入前报错。
- live 文件规则（在原有 `disk == f.SHA256` 跳过、`disk != baseSHA` 冲突之外增加一条）：

  | 磁盘状态（仅 `.minimax/agents/...`） | 无 `--force` | 有 `--force` |
  |---|---|---|
  | 内容 == 新嵌入 SHA256 | 跳过（manifest 仍记新基线） | 同左 |
  | 内容 == 基线 SHA256 | 写新内容 | 写新内容 |
  | 缺失（`disk == ""`） | 写新内容（视为本机尚未安装，不报 conflict） | 写新内容 |
  | 其它内容（本地修改或基线外的占位文件） | conflict，保持原样 | 覆盖 |

  live 冲突的 manifest 语义与现有行为一致：`live` 集合整体写回 manifest（记录新目标哈希），不是旧基线哈希；
  后续 update 仍会报告该文件冲突，直到 `--force` 或磁盘内容等于新嵌入内容。只有退役冲突经 `carried` 保留旧基线。

  缺失重装只对用户级 MCode agent 生效；项目内文件缺失仍按本地修改报 conflict（保持既有语义）。
- 退役（baseline 有但新 live 集合没有）：
  - 对非 MCode 资产保持原逻辑：未改则删文件并清理空目录，改了则 conflict 并把基线条目 `carried`。
  - 对 `.minimax/agents/...`：停止跟踪——从新 manifest 的 `files` 去掉，不删除磁盘文件、不报 conflict、
    不加入 `Res.Removed`。理由：这些文件在所有 Bonsai 项目间共享，某个项目取消选择 mcode 不应让机器上其他
    仍选 mcode 的项目失去 agents；重新选择 mcode 时若磁盘内容等于嵌入内容则跳过写入并重新记录基线，
    若被改过则按“基线外已有文件”报 conflict（`--force` 可覆盖）。
- 现有 hook 注册/摘除逻辑不变。

## 5. CLI 输出与 README

- `runInitWith` 与 `runUpdate`：在 `platforms: ...` 之后，若 `res.MCodeAgentsDir != ""`，打印逐字一行：

  `MCode custom agents: <res.MCodeAgentsDir> (user-level, outside the project)`

  init 选中 mcode 时总打印（因为写入了 agents）；update 仅在本 pass 实际写入某个 MCode agent 时打印
  （已最新或仅冲突时没有写入，不打印）。
- README 在 hook 段落之后、`Restart your agent session...` 之前补充 MCode custom agents 段落，至少说明：
  三个 agent 名（`bonsai-coder`、`bonsai-doc-reviewer`、`bonsai-reviewer`）；默认路径
  `~/.minimax/agents/<name>/agent.md` 与 `MINIMAX_DATA_DIR`（其次 `MAVIS_DATA_DIR`）覆盖；manifest 逻辑
  路径 `.minimax/agents/...` 与 `bonsai update` 冲突规则；这些文件在项目外、由本机所有 Bonsai 项目共享
  （必须包含逐字短语 `shared by every Bonsai project`）；取消选择 mcode 时停止跟踪但保留文件
  （逐字短语 `leaves the files in place`）；需要重启 MCode 会话加载新/更新的 agents
  （逐字短语 `Restart MCode sessions`）。

## 6. 测试隔离与已知共享风险

- 现有 `Init` / `Update` 测试（`AllPlatforms`、`PlatformMCode`、真实嵌入集）在实现后会写用户级目录；
  为保证 `go test ./...` 永不触碰真实 `~/.minimax`，给 `internal/assets` 与 `cmd/bonsai` 各加
  `TestMain`：创建临时目录并 `os.Setenv("MINIMAX_DATA_DIR", tmp)`，跑完清理。
- 数据目录解析优先级测试与修改/断言用户级 MCode agent 的用例各自用 `t.Setenv` 指向新的临时数据目录，
  避免跨用例污染；“未设”分支必须把对应变量 `t.Setenv(..., "")`（空串）以覆盖包级 TestMain 的值，
  “默认 `~/.minimax`”分支同时把 `HOME` 指向临时目录并清空两个 env。
- `cmd/bonsai` 的新 CLI 用例同样自己 `t.Setenv("MINIMAX_DATA_DIR", t.TempDir())`，不断言共享的包级
  数据目录；`TestRunInitOutput` 用当前 `MINIMAX_DATA_DIR` 拼出期望的 `MCode custom agents:` 行。
- 实现细节：`internal/assets/init_test.go` 的 `diskSum` 改为先 `assetPath(dir, f.Path)` 再读盘，manifest
  计数从 23 改为 26（8 个共享 skill 文件 + 3 agents × 5 平台 + opencode plugin + 2 个 license）；
  `cmd/bonsai/main_test.go` 的 `TestRunInitPlatformFlags/all` 同一计数也从 23 改为 26。`update_test.go` 的
  `writePreLicenseBaseline` 等直接写真实嵌入集（platforms 含 AllPlatforms）的地方也按 `assetPath` 落盘；
  `TestUpdateAgentRename` 的基线不含 platforms（默认仅 claude），理论上不触及 mcode，但仍给该用例与
  `writePreLicenseBaseline` 调用方各用独立临时 `MINIMAX_DATA_DIR` 以消除顺序依赖。`hooks_test.go` 使用真实
  嵌入集的用例在 TestMain 的隔离数据目录下运行即可。
- 共享风险：因为用户级文件只有一个副本，不同项目各自用不同版本的二进制时，在某个项目 `update` 可能看到
  另一项目写下的较新内容（与本地基线不同）而报 conflict；README 说明共享语义，`--force` 可覆盖。

## 7. 被否决的方案

| 方案 | 否决理由 |
|---|---|
| 把 MCode agents 写到项目级 `.minimax/agents/` | MCode 只扫描 `<dataDir>/agents`，项目级目录不会被读取；会变成死资产。 |
| 项目内保留文件并 symlink 到 `~/.minimax/agents/` | MCode 的 `inspectCanonicalCustomAgent` / 文件读取拒绝 symlink，且项目文件仍需目标路径。 |
| 让 skill 改用 MCode 内置 `worker` / `verifier` / `explore` | 用户明确否决；会丢失 bonsai 三个角色的专用 system prompt 与职责边界，且不符合“bonsai subagent 适应 MCode”。 |
| 调用 `agent_create` / MCode 设置 / 数据库注册 | CLI 无法自动化 MCode 的内部工具与 DB；文件才是 MCode 的 canonical 真相，直接写文件即可被加载。 |
| 不做 manifest，直接无条件覆盖 `~/.minimax/agents/` | 没有基线就无法区分未改/本地修改/其他项目版本，破坏 `bonsai update` 的冲突模型；取消选择也无法停止跟踪。 |
| 把绝对安装路径写进 manifest | `.bonsai/assets.json` 是提交进仓库的跨机器文件，绝对路径会破坏其他机器并泄露本机路径。 |
| `update` 遇到用户级文件缺失也报 conflict | 新机器 clone 后用户目录必然为空，会把正常首次安装变成冲突；用户级资产本来就是每台机器各自解析安装的。 |
| 取消选择 mcode 时删除未改的用户级 agents | 该目录由全机所有 Bonsai 项目共享，一个项目取消选择会破坏其他仍选 mcode 的项目；保留文件更安全，代价是手动删除。 |
| 把数据目录解析结果暴露成环境变量给用户手配路径 | 与 MCode 自身的解析优先级不一致，用户设置 `MINIMAX_DATA_DIR` 即可，无需新增 Bonsai 专属变量。 |
| 扩宽通用 frontmatter 守卫，接受单引号标量与嵌套映射 | 会放松 skills 与其它平台 agent 必须落在一行 plain scalar 子集里的约束；MCode canonical 文件只由 MCode 的 YAML parser 读取，改为对该前缀跳过、由精确渲染测试与嵌入集一致性测试钉住格式更安全。 |
