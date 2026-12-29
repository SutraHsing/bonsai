Process: coder: dispatch · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — 本地 agent frontmatter 不进入内嵌资产，并在 update 中保留

## Goal

1. Build-time 的资产同步 (`go generate ./internal/assets`) 嵌入 `.claude/agents/*.md` 时只保留 frontmatter 中的 `name`、`description` 和正文。根目录 `.claude/agents` 中除此之外的 frontmatter 字段，包括 `model`、`thoughtLevel`、`injectAgentsMd`、`color`，以及任何 ZCode、MCode、Claude、OpenCode、Codex 或其他编码代理后来增加的字段，都属于本地配置，不进入 `internal/assets/tree` 和二进制发布资产。内嵌的 `.claude/agents` 副本和 `.zcode/agents` 渲染结果都遵守这条规则；OpenCode、Codex、MCode 已经只生成固定字段。
2. `bonsai update` 对已安装的 agent 文件只更新 `name`、`description` 和正文 instruction（Codex 为 `developer_instructions`），不动磁盘上 frontmatter 或 TOML 中的其他行。本地模型绑定和强度字段不会被覆盖，也不会因为它们单独导致冲突。新的安装和 `init` 仍然写入完整的嵌入定义；无法解析为 agent 格式的已有文件仍按现有规则报告冲突；本地删除的已管理文件仍报告冲突；`--force` 仍用完整嵌入定义覆盖。
3. 代码落地到 main 后，提交 main checkout 中 `.zcode/agents/` 下的三个子代理定义（`bonsai-coder.md`、`bonsai-doc-reviewer.md`、`bonsai-reviewer.md`），保留其中的本地模型绑定与强度字段。

## Non-goals

- 不实现本地绑定配置文件、命名档位（如 fast/strong）、平台原生档位映射或可发布的 preset。
- 不改变 skill、plugin、license、`AGENTS.md` harness 块和 hook 的 update 行为；字段级更新只针对各平台的 agent 文件。
- 不做通用的三方合并、本地接管（detach）状态或版本链。
- 不把根目录 `.zcode/agents` 或其他平台的已安装副本作为 sync 输入；规范源仍然只有 `.claude/agents`。
- 不修改随产品发布的 agent 定义的 `name`、`description` 或正文内容；本任务只改变嵌入和更新的处理方式。
- 不改变 `bonsai init` 的安装格式，只让它安装过滤后的嵌入 agent 定义。

## Current state and facts

- sync 由 `internal/assets/sync/main.go` 的 `run` 完成：它逐字节复制 `SyncedDirs` 中的 `.agents/skills`、`.claude/agents`、`.opencode/plugins` 到 `internal/assets/tree`，再调用 `RenderAgentFiles` 生成 OpenCode、Codex、ZCode、MCode 的 agent 文件并写入 tree。因此根目录 `.claude/agents` 的全部 frontmatter 会进入内嵌的 `.claude/agents`，ZCode 的原始字节副本也会进入内嵌的 `.zcode/agents`。

```ref
{"ref": "internal/assets/sync/main.go#run", "reason": "sync 复制 SyncedDirs 并调用 RenderAgentFiles 的入口"}
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "嵌入源目录清单"}
```

- `RenderAgentFiles` 的 `parseAgentFile` 只读取 `name`、`description` 和正文；OpenCode、Codex、MCode 渲染只输出各自固定字段。ZCode 渲染直接返回规范文件的原始字节，所以额外 frontmatter 会留在内嵌的 `.zcode/agents` 中。

```ref
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "五个平台 agent 渲染的入口"}
{"ref": "internal/assets/render.go#parseAgentFile", "reason": "规范 agent 的解析契约只读取 name 和 description"}
```

- 根目录 `.claude/agents` 当前没有模型字段；main checkout 中 `.zcode/agents` 的三个改动带有引号形式的 `name`/`description`，以及 `color`、`model`、`thoughtLevel`、`injectAgentsMd`，目前保存在 `stash@{0}` 中等待收尾提交。sync 不读取根目录 `.zcode/agents`，但这三个文件是已安装副本，后续会通过 update 同步定义。

```ref
{"ref": ".claude/agents/bonsai-coder.md", "reason": "规范 agent 当前只包含 name、description 和正文"}
{"ref": ".zcode/agents/bonsai-coder.md", "reason": "main checkout 中该已安装副本，本地模型绑定改动保存在 stash 中"}
```

- `Update` 目前对所有资产使用同一套整文件基线逻辑：磁盘哈希等于 `.bonsai/assets.json` 里的基线哈希时覆盖，否则报告冲突并保留磁盘文件，只有 `--force` 才覆盖。清单中的 `File.SHA256` 是嵌入资产内容的哈希。agent 文件分布在 `.claude/agents/*.md`、`.opencode/agents/*.md`、`.codex/agents/*.toml`、`.zcode/agents/*.md` 和 `.minimax/agents/<name>/agent.md` 五个平台位置，后者的物理路径是用户级数据目录。

```ref
{"ref": "internal/assets/update.go#Update", "reason": "当前整文件哈希基线与冲突逻辑"}
{"ref": "internal/assets/mcode.go#isMCodeAgent", "reason": "逻辑路径到用户级目录的映射"}
{"ref": "internal/assets/mcode.go#assetPath", "reason": "MCode agent 的实际落盘路径"}
```

- 现有测试把内嵌 `.claude/agents` 与根目录正本逐字节比较，并把 ZCode 内嵌结果钉为规范文件原始字节；本任务需要改这些测试的期望，同时保留防漂移守卫。frontmatter 守卫检查内嵌资产的 YAML 子集。项目验证命令是 `sh scripts/verify.sh`。

```ref
{"ref": "internal/assets/sync_test.go#TestTreeMatchesCanonicalCopies", "reason": "嵌入副本与根正本逐字节比较的守卫"}
{"ref": "internal/assets/sync_test.go#TestRenderedAgentsMatchRoot", "reason": "平台渲染结果与根目录渲染一致性守卫"}
{"ref": "internal/assets/frontmatter_test.go#frontmatterProblems", "reason": "内嵌 frontmatter 的通用 YAML 守卫"}
{"ref": "internal/assets/update_test.go#TestUpdateFileOutcomes", "reason": "现有四个文件结局的测试形式"}
```

## Decisions and reasons

1. **嵌入白名单只有 `name` 和 `description`。** 过滤只作用于 frontmatter，正文保持原样；所有其他行默认丢弃。理由：各平台 frontmatter 字段差异大且会继续增加，白名单是默认拒绝，未来任何平台标签都自动留在本地；规范解析契约本来也只读取这两个键。未来如果确实要发布某个平台字段，再显式加入白名单。
2. **白名单同时作用于 `.claude/agents` 嵌入副本、ZCode 渲染和 sync 的防漂移检查。** ZCode 不再原样复制规范文件字节，而是输出过滤后的定义；OpenCode、Codex、MCode 继续由现有渲染器只输出自己的固定字段。生成的 agent 文本统一使用 LF，保证跨操作系统一致。
3. **`bonsai update` 对 agent 文件做字段级更新，不再用整文件哈希判定冲突。** 已有 agent 文件只要能被解析成对应格式，就用嵌入定义的 `name`、`description` 和正文替换磁盘上的同名字段，保留其余所有 frontmatter/TOML 行原样。理由：这三项是 Bonsai 拥有的定义内容，其他字段是使用者本地拥有的运行配置；只要本地新增了模型绑定，整文件哈希就必然失配，旧逻辑会让每次上游定义更新都冲突。因为 `name`、`description` 和正文明确归更新所有，本地对这三项的修改也由上游内容替换；无法解析的文件仍报告冲突，避免破坏未知内容。
4. **不同平台的受管字段固定为三种。** Markdown agent 文件受管的是 `name`、`description` 和正文；Codex TOML 受管的是顶层 `name`、`description`、`developer_instructions`，其他行包括本地 key、注释和空行都保留。磁盘文件必须包含全部受管字段且每个只出现一次，否则视为无法识别而回退冲突，不自动补键。`--force` 仍保持现有含义：用完整嵌入文件覆盖，丢弃本地额外字段。缺失的已管理 agent 文件仍报告冲突，新的 agent 路径仍直接安装。
5. **不对清单 schema 做扩展。** 清单里的 `File.SHA256` 继续是嵌入资产哈希；agent 文件在写入判断前先做字段级合并，合并结果等于磁盘时不写也不报改动，因此本地额外字段不需要进入基线。退役资产的删除判断保持整文件规则，带本地字段的退役文件仍按冲突保留。
6. **三个 `.zcode/agents` 文件在收尾阶段于 main checkout 提交。** 它们保留本地模型绑定字段；sync 白名单保证它们不进入内嵌资产。任务代码分支不修改这三个安装副本，避免把本地配置带进产品资产。
7. **任务需要 `design.md` 和 `implement.md`。** 白名单过滤后的精确字节格式、两种平台的受管字段和合并行为是必须写清的契约，所以保留 `design.md`；改动跨越渲染、sync、update 和测试，先改嵌入路径再重建内嵌树，顺序会影响防漂移测试，所以保留 `implement.md`。

## Acceptance criteria

1. 项目验证在任务 worktree 通过：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && sh scripts/verify.sh` 退出码 0，末行六项检查全部为 `ok` 或 node 缺失时的 `skipped (node not found)`。
2. 嵌入白名单可测：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go test ./internal/assets/... -v -run '^(TestEmbeddedAgentWhitelist|TestSyncFiltersEmbeddedAgents)$' -count=1` 输出中包含 `--- PASS: TestEmbeddedAgentWhitelist` 和 `--- PASS: TestSyncFiltersEmbeddedAgents`。前者用带有 `model`、`thoughtLevel`、`injectAgentsMd`、`color` 和任意未知键的规范文件验证过滤与渲染输出只保留 `name`、`description` 和正文，并覆盖缺失必填键、空值、未闭合和重复键错误；后者在临时仓库夹具上运行 sync 生成过程，断言写出的 `.claude/agents` 和 `.zcode/agents` 内嵌副本都不含额外键。过滤后的 `.claude`/`.zcode` 输出保留允许字段行文本和正文逐字节（CRLF 转 LF），其他平台渲染语义不变。
3. 现有渲染/漂移/通用 frontmatter 守卫全部通过，作为回归守卫而不是白名单生效的单独证明：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go generate ./internal/assets && go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestRenderedAgentsMatchRoot|TestEveryCanonicalAssetIsEmbedded|TestShippedFrontmatterUniversalYAML' -count=1` 输出 `ok`；在任务 worktree 运行 `grep -RInE '^(model|thoughtLevel|injectAgentsMd|color):' internal/assets/tree/.claude/agents internal/assets/tree/.zcode/agents internal/assets/tree/.opencode/agents internal/assets/tree/.minimax/agents` 无输出（退出码 1）；运行 `grep -RInE '^(model|model_reasoning_effort|thoughtLevel|color|injectAgentsMd)[[:space:]]*=' internal/assets/tree/.codex/agents` 无输出（退出码 1）。
4. update 字段级保留可测：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go test ./internal/assets -v -run '^(TestUpdateAgentPreservesLocalFrontmatter|TestUpdateAgentPreservesLocalFrontmatterCodex)$' -count=1` 输出中包含 `--- PASS: TestUpdateAgentPreservesLocalFrontmatter` 和 `--- PASS: TestUpdateAgentPreservesLocalFrontmatterCodex`。这两个测试覆盖五个平台的 agent 文件：v1 已安装后向磁盘加入本地额外 frontmatter/TOML 字段，再用 v2 改变 `name`/`description`/正文执行 `Update`，断言 `res.Conflicts` 为空、本地额外字段逐行保留、三个受管字段来自 v2、正文更新、manifest 仍记录嵌入哈希；第二次执行不写文件也不报冲突；同时覆盖本地受管字段修改被上游替换、缺失或重复受管键与畸形 Codex 文件回退冲突，以及从可解析且带额外字段的文件执行 `--force` 后丢弃本地字段。
5. 既有 agent 的冲突与强制语义不回归：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go test ./internal/assets -count=1` 输出 `ok`，覆盖不可解析的已有 agent 文件仍冲突且不修改、`--force` 写入完整嵌入定义、已删除的已管理 agent 文件仍冲突、新的 agent 文件直接安装、退役 agent 带本地改动仍按冲突保留。原来的两个 MCode 正文修改冲突测试改用不可解析夹具继续测试冲突与强制覆盖，可解析正文修改由新增字段级测试覆盖。
6. 收尾阶段在 main checkout 提交 `.zcode/agents` 三个文件：`cd /Users/sutra/dev/ai/go/bonsai && git status --porcelain -- .zcode/agents` 无输出；`grep -H -c -E '^(color|model|thoughtLevel|injectAgentsMd):' .zcode/agents/bonsai-coder.md .zcode/agents/bonsai-doc-reviewer.md .zcode/agents/bonsai-reviewer.md` 输出三行，每条以 `:4` 结尾。此条由 dispatcher 在 main 上执行，不在任务 worktree 内完成。
