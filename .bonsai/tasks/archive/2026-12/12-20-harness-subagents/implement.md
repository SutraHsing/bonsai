# Implement — 多平台 subagent 生成与 init 平台选择

按顺序逐项完成；每项的完成判据成立才算完成。细节以 design.md 为准。
`internal/task` 与 `.bonsai/tasks/archive` 不改。

1. **渲染器**：新建 `internal/assets/render.go`，实现 `parseAgentFile`、
   `tomlString`（TOML basic string 转义，含 `\r` 与 U+0000–U+001F/U+007F 控制字符）与
   `RenderAgentFiles(fsys fs.FS) (map[string][]byte, error)`：只遍历 `.claude/agents` 直属普通
   `*.md`（跳过子目录与非 `.md`），frontmatter 按第一个 `:` 切分只取 `name`/`description`
   （其他键忽略，缺失/为空报错），输出 `.opencode/agents/<name>.md`（frontmatter 固定为
   `name`、`description`、`mode: subagent`）、`.codex/agents/<name>.toml`（`name` /
   `description` / `developer_instructions`）、`.zcode/agents/<name>.md`（原始字节）。
   {"ref": ".claude/agents/bonsai-coder.md", "reason": "规范文件结构"}
   {"ref": ".claude/agents/bonsai-reviewer.md", "reason": "规范文件结构"}
   判据：新建 `internal/assets/render_test.go`，覆盖解析报错（缺 frontmatter/name/description）、
   转义（引号/反斜杠/换行/`\r`/控制字符）、三平台输出与遍历过滤；
   `go test ./internal/assets -run TestRender` 通过；`gofmt -l internal/assets` 为空。

2. **sync 生成**：`internal/assets/sync/main.go` 在复制 `SyncedDirs` 后调用
   `RenderAgentFiles(os.DirFS(root))`，把结果写入 `internal/assets/tree/`（tree 已先清空）。
   {"ref": "internal/assets/sync/main.go#run", "reason": "生成入口"}
   {"ref": "internal/assets/assets.go#SyncedDirs", "reason": "正本复制目录不变"}
   判据：`go generate ./internal/assets` 后 tree 下出现
   `.opencode/agents/bonsai-{coder,reviewer}.md`、`.codex/agents/bonsai-{coder,reviewer}.toml`、
   `.zcode/agents/bonsai-{coder,reviewer}.md` 共 6 个文件；再次运行无 diff；
   `.opencode` 文件各有 `^mode: subagent$`，`.codex` 文件各有三个必填键，
   `.zcode` 文件与 `.claude/agents/` 同名文件 `cmp` 一致。

3. **防 drift 测试**：调整 `internal/assets/sync_test.go`：`TestTreeMatchesCanonicalCopies`
   跳过平台生成路径，跳过判断用显式三前缀（`.opencode/agents/`、`.codex/agents/`、
   `.zcode/agents/`）或专门的 `isRenderedPath`，**不要复用 `PlatformOf`**（会把 `.claude/agents/`
   正本拷贝一起跳过）；新增 `TestRenderedAgentsMatchRoot`，断言嵌入生成文件的集合（含无陈旧
   多余文件）与内容等于 `RenderAgentFiles(os.DirFS(repoRoot))`（改根正本不重新生成时必须失败）。
   {"ref": "internal/assets/sync_test.go#TestTreeMatchesCanonicalCopies", "reason": "要区分的现有遍历"}
   判据：`go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestRenderedAgentsMatchRoot"` 通过；
   临时改动 `.claude/agents/bonsai-coder.md` 后该新测试失败，改回后通过。

4. **平台模型与 manifest**：在 `internal/assets` 增加 `Platform` 类型、四个常量、
   `AllPlatforms`、`ParsePlatforms`、`PlatformOf`、`FilterFiles`（`platforms` 空/nil 时不过滤）；
   `manifest` 增加 `Platforms []string \`json:"platforms,omitempty"\``，`writeManifest` 接收平台列表；
   平台校验放在 `readManifest`：缺失/空视为 `["claude"]`，未知平台名报错，重复值按规范顺序去重。
   {"ref": "internal/assets/init.go", "reason": "manifest 与 writeManifest 所在"}
   {"ref": "internal/assets/update.go#readManifest", "reason": "旧 manifest 读取与平台校验落点"}
   {"ref": "internal/assets/assets.go#Manifest", "reason": "文件清单来源"}
   判据：单测覆盖 `ParsePlatforms("all")`、逗号/重复值、未知名称、空输入，`PlatformOf` 四个前缀
   与共享路径，`FilterFiles` 保留共享文件、空平台不过滤，`readManifest` 对缺字段/未知值/重复值的处理；
   `go test ./internal/assets -run "Platform"` 通过。

5. **Init 平台过滤**：`Init(dir, version string, platforms []Platform)` 只写共享文件与所选平台
   文件；仅选 `claude` 时建 `.claude/skills` 链接与 `CLAUDE.md` 链接；manifest 写 `platforms`；
   `Result` 增加 `Platforms`。更新现有 `Init` 调用与 `TestInitFreshProject`（全选时 16 个文件、
   6 个新路径都在 manifest 中；文件数断言的注释同步改为 16）。
   {"ref": "internal/assets/init.go#Init", "reason": "改动主体"}
   {"ref": "internal/assets/init_test.go", "reason": "现有 init 测试与文件数断言"}
   判据：`go test ./internal/assets -run TestInit` 通过；新增用例覆盖只选
   `opencode,codex` 时不建 `.claude` 产物与 `CLAUDE.md`、manifest `platforms` 与 `files` 正确。

6. **Update 平台沿用与改选**：`Update` 增加 `platforms []Platform` 参数（空/nil 沿用基线，
   旧基线视为 `claude`）；令 `live := FilterFiles(files, effective)`，安装/删除/冲突循环与写回
   manifest 的 `next`（`live` + 残留 `carried`）都用它，未选平台路径不进入 manifest。
   移除 `claude`（生效平台不含 `claude`）时按 design §4 清理：不建 `.claude/skills` 与链接，
   `Result.Links` 为空；删 `.claude/skills` 直属匹配 `../../.agents/skills/<name>` 的符号链接
   （不看 retired），普通文件/目录/其他目标不动，空目录用 `removeDirIfEmpty` 清掉；仅当
   `CLAUDE.md` 是 `Lstat` 符号链接且目标为 `AGENTS.md` 时删除。含 `claude` 时沿用现有链接逻辑。
   更新现有 `update_test.go` 调用；`TestUpdateAgentRename` 模拟的旧基线要排除
   `.opencode/` / `.codex/` / `.zcode/` 路径（引入前的基线不会有这些文件）。
   {"ref": "internal/assets/update.go#Update", "reason": "改动主体"}
   {"ref": "internal/assets/update.go#updateLinks", "reason": "链接重建与清理"}
   {"ref": "internal/assets/update_test.go#TestUpdateAgentRename", "reason": "旧基线需排除平台生成物"}
   判据：`go test ./internal/assets -run TestUpdate` 通过；新增用例覆盖：沿用 manifest 平台、
   `update --platform` 等价的增平台（新文件出现）、删平台（未改文件删除）、删 claude 清理链接
   （含用户自建文件与其他目标链接不被删）、旧 manifest（无 `platforms`）只同步 claude、
   manifest `files` 不含未选平台、待删文件被改过时保留并报 conflict。

7. **CLI init/update**：`cmd/bonsai/main.go` 增加可重复 `--platform` flag；
   `runInit` 有 flag 直接解析，无 flag 交互读一行：先 trim 空格与 `\r\n`，内容非空时即使
   返回 `io.EOF`（无结尾换行）也照常处理；空行/`all` 全选，编号或 ID 可选；只有
   EOF 且内容为空才报错并提示 `--platform`。增加内部入口 `runInitWith(args, stdin)` 便于注入
   stdin。`runUpdate` 接受同一 flag 且未传时传 nil；init/update 输出加 `platforms: ...` 行，
   init 的该行必须在最后 restart 提示之前；usage 字符串更新；删除 `cmdFlagSet` 上
   「update 是唯一带 flag」的过时注释，不重写它。
   {"ref": "cmd/bonsai/main.go#runInit", "reason": "init 命令主体"}
   {"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 命令主体"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "现有 CLI 测试要传 --platform 或喂 stdin"}
   判据：`go test ./cmd/bonsai` 通过；测试覆盖 `--platform opencode,codex`、
   `--platform opencode --platform codex` 等价、`all`、非法名报错含合法 ID、交互空行全选、
   输入 `2` 与 `opencode` 选中 OpenCode、输入无结尾换行照常处理、空输入 EOF 报错提示
   `--platform`、update 改平台；现有 `TestRunInitOutput`、`TestRunInitGuard`、
   `TestUpdateConflictExit` 已适配注入或带 flag 且通过；`grep -n "update is the only one" cmd/bonsai/main.go`
   无输出；`go run ./cmd/bonsai init --platform opencode,codex` 在临时目录只生成共享产物与
   `.opencode/agents` / `.codex/agents`。

8. **README**：Install 一节补平台选择说明与 `--platform` 示例，并把现有无条件描述
   `CLAUDE.md` 链接的句子改为仅选 `claude` 时成立，其余不改。
   {"ref": "README.md", "reason": "Install 一节"}
   判据：`grep -n -- '--platform' README.md` 有输出，且提到交互选择；`CLAUDE.md` 链接描述带条件。

9. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Dispatcher notes（subagent 不执行）

- subagent 不运行会改任务状态的 bonsai 命令；本任务的 `task.json` 流转由 dispatcher 执行。
- 编码期间的更正记录在此节，由 dispatcher 追加。

## Verification

每行末尾或下一行的注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets
a="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
go generate ./internal/assets
b="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
test "$a" = "$b" && echo idempotent   # 输出 idempotent
ls internal/assets/tree/.opencode/agents internal/assets/tree/.codex/agents internal/assets/tree/.zcode/agents   # 各 2 个文件
grep -c '^mode: subagent$' internal/assets/tree/.opencode/agents/bonsai-coder.md internal/assets/tree/.opencode/agents/bonsai-reviewer.md   # 各 1
grep -c '^name = ' internal/assets/tree/.codex/agents/bonsai-coder.toml internal/assets/tree/.codex/agents/bonsai-reviewer.toml   # 各 1
cmp internal/assets/tree/.zcode/agents/bonsai-coder.md .claude/agents/bonsai-coder.md && cmp internal/assets/tree/.zcode/agents/bonsai-reviewer.md .claude/agents/bonsai-reviewer.md   # 无输出
go test ./internal/assets -run "TestRender|TestRenderedAgentsMatchRoot|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"   # 通过
go test ./internal/assets -run "TestInit|TestUpdate|Platform"   # 通过
go test ./cmd/bonsai   # 通过
tmp="$(mktemp -d)"; (cd "$tmp" && go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai init --platform opencode,codex)   # 只有 .agents、.opencode/agents、.codex/agents、AGENTS.md 等，无 .claude 与 CLAUDE.md
tmp="$(mktemp -d)"; (cd "$tmp" && printf '2\n' | go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai init && ls .opencode/agents)   # 交互选 OpenCode，列出两个 md
tmp="$(mktemp -d)"; (cd "$tmp" && go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai init < /dev/null)   # 报错并提示 --platform
tmp="$(mktemp -d)"; (cd "$tmp" && go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai init --platform opencode && go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai update --platform opencode,codex && ls .codex/agents)   # update 增平台成功，列出两个 toml
if command -v opencode >/dev/null 2>&1; then tmp="$(mktemp -d)"; (cd "$tmp" && go run /Users/sutra/dev/ai/go/bonsai/cmd/bonsai init --platform opencode && opencode debug agents | grep -c '"mode": "subagent"'); else echo skipped; fi   # 依赖本机 opencode；至少 2（bonsai-coder 与 bonsai-reviewer）；没有 opencode 时输出 skipped
grep -n -- '--platform' README.md   # 有输出
git diff <base> -- internal/task .bonsai/tasks/archive   # 无输出
```

## Rollback

- 未提交时：`git checkout -- cmd internal/assets README.md`，删除未跟踪的
  `internal/assets/render.go`、`internal/assets/render_test.go` 与 `internal/assets/tree/` 下生成物，
  再运行 `go generate ./internal/assets` 还原 tree/。
- 已提交后：`git revert <commit>`。
