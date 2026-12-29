# Implement — agent frontmatter 白名单与字段级 update

命令里的 `W` 是 `/Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve`，`T` 是 `/Users/sutra/dev/ai/go/bonsai/.bonsai/tasks/12-29-agent-frontmatter-preserve`。

## Checklist

- [ ] 1. 在 `internal/assets` 实现嵌入白名单过滤（`design.md` §1）：精确 `---` 边界、恰好一个顶层 `name:` 和 `description:`、丢弃其余 frontmatter、CRLF 转 LF、错误与 `parseAgentFile` 一致；让 `RenderAgentFiles` 的所有平台渲染都消费过滤后的定义，ZCode 不再原样返回规范字节。更新 `render.go` 中与 ZCode 原样复制有关的注释。满足 `prd.md` 验收 2。
- [ ] 2. 让 sync 生成的 `.claude/agents` 内嵌副本使用过滤结果，并给 sync 生成器一个可在临时目录运行的测试入口；新增 `TestSyncFiltersEmbeddedAgents` 验证 `.claude/agents` 和 `.zcode/agents` 都过滤额外字段。更新 `assets.go` 包注释和 `SyncedDirs` 注释、`sync/main.go` 开头注释、`sync_test.go` 中 `isRenderedPath`/`TestTreeMatchesCanonicalCopies` 的说明与期望。满足 `prd.md` 验收 2、3。
- [ ] 3. 在 `Update` 的 live 循环中实现 agent 字段级合并（`design.md` §2）：Markdown 替换 `name`、`description` 和正文，Codex TOML 先验证简单赋值语法再替换三个受管键，保留其他行；合并结果等于磁盘时不写不报，失败时回退现有整文件冲突/覆盖逻辑，`--force` 仍写完整嵌入文件，退役与缺失逻辑不变。更新 `update.go` 顶部和行为注释。满足 `prd.md` 验收 4、5。
- [ ] 4. 新增 `TestEmbeddedAgentWhitelist`、`TestUpdateAgentPreservesLocalFrontmatter`、`TestUpdateAgentPreservesLocalFrontmatterCodex`，调整 `render_test.go`、`sync_test.go` 的期望和说明，并把 `mcode_test.go` 的 `TestUpdateMCodeModifiedConflictAndForce`、`TestUpdateMCodeReselectModifiedConflicts` 改用不可解析夹具继续钉冲突与强制覆盖。运行 `go test ./internal/assets/... -count=1` 通过。满足 `prd.md` 验收 2、3、4、5。
- [ ] 5. 在 `W` 里运行 `go generate ./internal/assets`，检查内嵌树无本地字段；运行 `sh scripts/verify.sh`。满足 `prd.md` 验收 1、3；验收 6 由 dispatcher 在收尾阶段于 main checkout 执行。

## Verification

本任务自己的检查，每条可在新的 shell 单独运行，命令中的 `W` 同文件开头。

1. 白名单与 sync 过滤测试：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go test ./internal/assets/... -v -run '^(TestEmbeddedAgentWhitelist|TestSyncFiltersEmbeddedAgents)$' -count=1` 输出同时包含 `--- PASS: TestEmbeddedAgentWhitelist` 和 `--- PASS: TestSyncFiltersEmbeddedAgents`。
2. 字段级 update 测试：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go test ./internal/assets -v -run '^(TestUpdateAgentPreservesLocalFrontmatter|TestUpdateAgentPreservesLocalFrontmatterCodex)$' -count=1` 输出同时包含 `--- PASS: TestUpdateAgentPreservesLocalFrontmatter` 和 `--- PASS: TestUpdateAgentPreservesLocalFrontmatterCodex`。
3. 嵌入树无本地字段：`cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-29-agent-frontmatter-preserve && go generate ./internal/assets && ! grep -RInE '^(model|thoughtLevel|injectAgentsMd|color):' internal/assets/tree/.claude/agents internal/assets/tree/.zcode/agents internal/assets/tree/.opencode/agents internal/assets/tree/.minimax/agents && ! grep -RInE '^(model|model_reasoning_effort|thoughtLevel|color|injectAgentsMd)[[:space:]]*=' internal/assets/tree/.codex/agents` 退出码 0。
4. `prd.md` 的验收标准 1 至 5 逐条运行；验收 6 由 dispatcher 在收尾阶段于 main checkout 执行，不在 worktree 内运行。

## Rollback

- 第 1 至 4 项都是代码与测试改动，撤销对应文件恢复即可；第 5 项只重建内嵌树，撤销前面的过滤和渲染改动后再运行一次 `go generate ./internal/assets` 回到基线。
- 如果已经运行 update 写入过带本地字段的合并结果，回滚代码不会自动撤销那些文件；手工恢复即可，清单不需要迁移。

## Dispatcher notes

- 开工前在 main checkout 把 `.zcode/agents` 的三个本地模型绑定改动 stash（只 stash 这三个路径，带说明，例如 `zcode agent model tiers (set aside for 12-29-agent-frontmatter-preserve)`），再创建 worktree 和分支 `agent-frontmatter-preserve`。该 stash 已存在为 `stash@{0}`。
- 代码改动由 coder 在 `W` 完成；提交在 `W`，评审按流程派 `bonsai-reviewer`。
- 落地后把分支快进合入 main，`git stash pop` 恢复 main 的 `.zcode/agents` 改动，在 main checkout 单独提交这三个文件，保留它们的本地字段；不要把这三个文件或内嵌树里的本地字段带进产品资产提交。推送等用户明确要求。
- 收尾时按 `prd.md` 验收 6 检查 main checkout：`git status --porcelain -- .zcode/agents` 无输出，三个文件各有四个本地字段行；同时确认 `internal/assets/tree` 中没有任何本地字段。
