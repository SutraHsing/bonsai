# Design — 多平台 subagent 生成与 init 平台选择

## 1. 生成物在 sync 时渲染进 tree/（选定）

规范源只有 `.claude/agents/*.md`。`go generate ./internal/assets` 除复制 `SyncedDirs` 外，
把每个规范 agent 渲染成三份平台产物写进 `internal/assets/tree/`：

- `.opencode/agents/<name>.md`
- `.codex/agents/<name>.toml`
- `.zcode/agents/<name>.md`（与规范文件字节一致）

渲染逻辑放在 `internal/assets` 包（`render.go`），sync 生成器与测试共用：
`RenderAgentFiles(fsys fs.FS) (map[string][]byte, error)` 只遍历 `fsys` 下 `.claude/agents`
直属的普通 `*.md` 文件（跳过子目录与非 `.md` 文件，目录不存在也按空集返回），
返回「tree 相对路径 → 内容」。sync 用 `os.DirFS(repoRoot)` 调用它并写入 tree/；测试用
`FS()` 和 `os.DirFS(repoRoot)` 对比嵌入副本与根正本渲染结果，防 drift。

被拒绝的方案：init/update 时临时渲染。那样 manifest 需要记录生成内容的 hash、update 要绕过
`src fs.FS` 读文件、冲突检测要另走路径；放进 tree/ 后 `Manifest` / `Init` / `Update` /
防 drift 测试全部沿用现有机制。

{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "sync 复制的正本目录清单"}
{"ref": "internal/assets/sync/main.go#run", "reason": "清空 tree/、复制正本、写 harness.md 的生成入口"}
{"ref": "internal/assets/sync_test.go#TestTreeMatchesCanonicalCopies", "reason": "防 drift 测试要区分正本拷贝与生成文件"}

## 2. 渲染契约

`parseAgentFile` 解析规范 Markdown：开头 `---` 与下一个 `---` 之间为 frontmatter，
按第一个 `:` 切分读取单行 `key: value` 的 `name`、`description`（缺失或为空即报错）；
其他 frontmatter 键忽略。闭合行之后到文件尾为正文，去掉首尾空白行并保留一个结尾换行。

- OpenCode：frontmatter 固定重写为 `name`、`description`、`mode: subagent`，空行后接正文。
- Codex：TOML 顶层三个键：

  ```toml
  name = "..."
  description = "..."
  developer_instructions = "..."
  ```

  三个值都用 TOML basic string（单行，`\` `"`、换行/制表/回车 `\r` 与 U+0000–U+001F、
  U+007F 控制字符转义为 `\u00XX`）。手写转义，不引入 TOML 依赖；
  `developer_instructions` 解码后等于正文（含换行）。
- ZCode：直接返回规范文件原始字节，不做解析往返。

{"ref": ".claude/agents/bonsai-coder.md", "reason": "当前规范文件的 frontmatter 与正文"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "当前规范文件的 frontmatter 与正文"}

## 3. 平台模型与 manifest

平台 ID 固定为 `claude`、`opencode`、`codex`、`zcode`，规范顺序即此顺序。
`internal/assets` 提供：

```go
type Platform string
const (
    PlatformClaude   Platform = "claude"
    PlatformOpenCode Platform = "opencode"
    PlatformCodex    Platform = "codex"
    PlatformZCode    Platform = "zcode"
)
var AllPlatforms = []Platform{PlatformClaude, PlatformOpenCode, PlatformCodex, PlatformZCode}

// ParsePlatforms 展开 "all"、逗号与重复值，去重并按规范顺序返回；未知名称报错，空列表报错。
func ParsePlatforms(values []string) ([]Platform, error)
// PlatformOf 按路径前缀判定文件归属：.claude/ -> claude, .opencode/ -> opencode,
// .codex/ -> codex, .zcode/ -> zcode, 其余为共享文件（false）。
func PlatformOf(path string) (Platform, bool)
// FilterFiles 保留共享文件与所选平台的文件。platforms 为空/nil 时不过滤，返回全部文件。
func FilterFiles(files []File, platforms []Platform) []File
```

`manifest` 增加 `Platforms []string \`json:"platforms,omitempty"\``。新 init 写入规范顺序的非空
列表；`omitempty` 让旧基线夹具不写该字段。平台列表校验统一放在读 manifest 处
（`readManifest`）：缺失或为空视为 `["claude"]`（该字段引入前只有 Claude 产物），
未知平台名报错（即使本次传了显式 `--platform` 也校验旧基线），重复值按规范顺序去重。
更新后的 manifest 始终写规范顺序的非空列表。

{"ref": "internal/assets/assets.go#Manifest", "reason": "嵌入文件清单，平台过滤的输入"}
{"ref": "internal/assets/init.go", "reason": "manifest 结构体与 writeManifest"}

## 4. Init / Update 契约

- `Init(dir, version string, platforms []Platform) (Result, error)`：只用 `FilterFiles` 后的清单
  写文件；选 `claude` 时才建 `.claude/skills` 符号链接与 `CLAUDE.md -> AGENTS.md`；
  manifest 记录 `platforms`。`Result` 增加 `Platforms []Platform`。
- `Update(dir, version string, src fs.FS, files []File, harness string, force bool, platforms []Platform) (Result, error)`：
  `files` 仍是完整嵌入清单；读基线后解析出有效平台列表（manifest 平台经 §3 校验），
  `platforms` 非空表示显式改选，空/nil 沿用基线 manifest 的平台（旧基线 = `claude`）。
  令 `live := FilterFiles(files, effective)`；安装/删除/冲突循环与写回 manifest 的 `next`
  （`live` + 残留的 `carried`）都用这份过滤后的清单，未选平台的路径绝不进入 manifest。
  生效平台写回 manifest。移除其他平台走既有「基线有、新集合无」删除路径
  （未修改文件删除，已修改文件保留并报冲突）。
- 移除 `claude`（生效平台不含 `claude`）时的链接清理，不沿用 `updateLinks` 的退役技能条件
  （技能本身仍在基线里，不是退役）：
  - 不创建 `.claude/skills` 目录，不建任何链接，`Result.Links` 为空；
  - 若 `.claude/skills` 存在，只删除其直属符号链接中目标匹配 `skillLink`
    （`../../.agents/skills/<name>`）的项，不按 `retired` 过滤；普通文件、目录与其他目标的
    链接不动；随后 `removeDirIfEmpty` 清理 `.claude/skills` 与 `.claude`；
  - `CLAUDE.md` 仅当 `Lstat` 为符号链接且 `Readlink` 目标恰为 `AGENTS.md` 时删除，
    其他情况（普通文件、别的目标）保持不动。
- 生效平台含 `claude` 时沿用现有 `updateLinks` 行为（建目录、重建链接、删除退役技能链接）
  与 `CLAUDE.md` 逻辑（已有文件/链接不碰）。
- 符号链接不在 manifest 里，与现状一致由 init/update 按平台重建/清理。

{"ref": "internal/assets/init.go#Init", "reason": "现有写入顺序与 manifest 写入"}
{"ref": "internal/assets/init.go#linkSkills", "reason": "Claude 技能链接的创建方式"}
{"ref": "internal/assets/init.go#linkCLAUDE", "reason": "Claude.md 链接的创建方式"}
{"ref": "internal/assets/update.go#Update", "reason": "现有文件更新/删除/冲突与 manifest 重写流程"}
{"ref": "internal/assets/update.go#updateLinks", "reason": "链接重建与退役技能链接删除的现有语义"}

## 5. CLI 选择 UX

`cmd/bonsai/main.go` 新增可重复的 `--platform` flag（自定义 `flag.Value`，`Set` 收集原始值
到 slice）。`runInit`：

- 有 `--platform`：`assets.ParsePlatforms(values)` 解析，不提示。
- 无 `--platform`：向 stdout 打印带编号清单（claude/Claude Code、opencode/OpenCode、
  codex/Codex、zcode/ZCode）与提示行，从 stdin 读一行（`bufio.Reader.ReadString('\n')`）：
  - 返回值先去掉首尾空格与 `\r\n`；内容非空时即使 err 是 `io.EOF`（输入无结尾换行）
    也照常按这一行处理；其他读取错误直接报错。
  - 空行或 `all` → 全部平台；
  - 其余输入逗号/空白分隔，元素可以是 1–4 编号或平台 ID；不允许混用不存在的编号。
  - 读到 `io.EOF` 且内容为空 → 报错，提示用
    `--platform claude,opencode,codex,zcode|all`。
- 不检测 TTY、不引入终端库。为了让 CLI 测试注入 stdin，提供内部入口
  `runInitWith(args []string, stdin io.Reader) error`（`runInit(args)` 传 `os.Stdin`）。
- `runUpdate` 注册同一 `--platform` flag；未传则传 nil 给 Update（沿用 manifest）。
- init/update 输出各多一行 `platforms: claude, opencode, ...`，让用户看到实际选择；
  init 的 `platforms:` 行必须打印在最后的 restart/`/bonsai-start` 提示之前。
- `cmdFlagSet` 上「update 是唯一带 flag 的命令」这类易漂移、无信息量的注释直接删除，
  不改写为新的枚举式说明；以代码为准。

被拒绝的方案：用 `x/term`/`isatty` 判断 TTY 并在非交互时默认全选——引入依赖，且会把 CI 里
漏写 flag 的调用静默变成全平台安装；读一行输入并在 EOF 报错更可预期。

{"ref": "cmd/bonsai/main.go#runInit", "reason": "init 当前无 flag，只校验 NArg"}
{"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 当前只有 --force"}
{"ref": "cmd/bonsai/main.go#cmdFlagSet", "reason": "每个子命令一个 FlagSet 的既有写法"}
{"ref": "cmd/bonsai/main_test.go", "reason": "stdout 捕获与 Chdir 的测试写法"}

## 6. 测试落点

- `internal/assets/render_test.go`：frontmatter 解析与报错、TOML 转义（引号/反斜杠/换行/`\r`/控制字符）、
  三平台渲染结果、`TestRenderedAgentsMatchRoot`（嵌入生成文件集合与内容 == 根正本实时渲染结果，
  集合相等以便发现已删除 agent 的陈旧生成物）。
- `internal/assets/sync_test.go`：`TestTreeMatchesCanonicalCopies` 跳过平台生成路径，
  跳过判断用显式三前缀或专门的 `isRenderedPath`，不能复用 `PlatformOf`
  （否则 `.claude/agents/` 正本拷贝也会被跳过）；其余正本检查不变。
- `internal/assets/init_test.go` / `update_test.go`：平台解析/归属/过滤单测；
  init 子集安装与 manifest 内容；update 沿用、改选增删、旧 manifest 视为 claude、
  移除 claude 清理链接、已修改文件冲突保留。现有 `TestUpdateAgentRename` 用完整 `Manifest()`
  构造旧基线，需将其模拟的旧基线排除 `.opencode/` / `.codex/` / `.zcode/` 路径（引入前的
  基线不会有这些文件）；`TestInitFreshProject` 的文件数与注释一起改为 16。
- `cmd/bonsai/main_test.go`：`--platform` 逗号/重复/all/非法值；交互输入空行、编号、ID；
  输入无结尾换行（`io.EOF` 携带内容）照常处理；空输入 EOF 报错提示 `--platform`；update 改平台。
  现有 `TestRunInitOutput`、`TestRunInitGuard`、`TestUpdateConflictExit` 会因无 stdin 触发
  EOF，改为传 `--platform` 或经 `runInitWith` 注入输入；`platforms:` 行在 restart 提示之前。
- README Install 一节补平台选择与 `--platform` 示例，并把现有无条件描述 `CLAUDE.md` 链接的
  句子改为仅选 `claude` 时成立。

{"ref": "internal/assets/sync_test.go", "reason": "现有同步测试结构"}
{"ref": "internal/assets/init_test.go#TestInitFreshProject", "reason": "当前文件数 10 的断言要随全平台改为 16"}
{"ref": "internal/assets/update_test.go#newTestSet", "reason": "注入式资产集夹具"}

## 7. 非目标复述

不改规范 agent 内容；不做平台自动探测；不引入 TOML/TUI 依赖；不改 `internal/task`、
skills 与 AGENTS.md harness block；不在仓库根目录生成平台副本。
