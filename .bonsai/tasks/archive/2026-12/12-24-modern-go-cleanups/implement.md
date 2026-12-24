# Implement — modern-go-cleanups：应用 use-modern-go 指南清理 Go 代码

按顺序逐项完成；每项完成判据成立才算完成。全部路径相对任务 worktree（../bonsai-worktrees/12-24-modern-go-cleanups），任务文档留在主检出 .bonsai/tasks/12-24-modern-go-cleanups/。本任务不写 design.md，设计以本清单的改动说明为准。所有改动只做 Go 1.25.5 可用的标准库现代写法替换，保持行为、输出与嵌入资产不变；不得改动非 Go 文件。

1. **internal/assets/platforms.go：slices.Contains 与 SplitSeq**
   - import 增加 "slices"。
   - knownPlatform 的函数体改为：
     ```go
     return slices.Contains(AllPlatforms, p)
     ```
   - hasPlatform 的函数体改为：
     ```go
     return slices.Contains(platforms, p)
     ```
   - ParsePlatforms 中把 for _, part := range strings.Split(raw, ",") 改为：
     ```go
     for part := range strings.SplitSeq(raw, ",") {
     ```
   ```ref
   {"ref": "internal/assets/platforms.go", "reason": "slices.Contains 与 SplitSeq 改动点"}
   ```
   判据：PRD 验收 2、3 中 platforms.go 的计数分别成立（SplitSeq 1、slices.Contains 2）。

2. **cmd/bonsai/main.go：slices.ContainsFunc 与 errors.Is**
   - import 增加 "slices"（按 gofmt 排序放在 "path" 之后）。
   - wroteOpenCodePlugin 的函数体改为：
     ```go
     return slices.ContainsFunc(files, func(f assets.File) bool {
     	return f.Path == assets.OpenCodePlugin
     })
     ```
   - selectPlatforms 中两处 EOF 比较改为：
     ```go
     if err != nil && !errors.Is(err, io.EOF) {
     ```
     与
     ```go
     if errors.Is(err, io.EOF) {
     ```
   ```ref
   {"ref": "cmd/bonsai/main.go", "reason": "slices.ContainsFunc 与 errors.Is 改动点"}
   ```
   判据：PRD 验收 3（main.go 的 slices.Contains 计数 1）与验收 6（main.go 的 errors.Is(err, io.EOF) 计数 2、旧比较计数 0）成立。

3. **internal/assets/hooks.go：errors.Is、slices.Clone 与 maps.Values**
   - import 增加 "maps" 与 "slices"（按 gofmt 排序）。
   - readHookConfig 中第二次 Decode 的判断改为：
     ```go
     if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
     ```
   - sessionPath 改为：
     ```go
     sessionPath := strings.Join(append(slices.Clone(spec.parents), "SessionStart"), ".")
     ```
   - otherEntries 中最外层循环改为：
     ```go
     for v := range maps.Values(c.container()) {
     ```
   ```ref
   {"ref": "internal/assets/hooks.go", "reason": "maps.Values、errors.Is、slices.Clone 改动点"}
   ```
   判据：PRD 验收 5（hooks.go 的 maps.Values 计数 1）、验收 6（hooks.go 的 errors.Is 计数 1、旧比较计数 0）、验收 7（hooks.go 的 slices.Clone 计数 1）成立。

4. **internal/assets/init.go：slices.Clone**
   - import 增加 "slices"。
   - Init 中 res.HooksAdded 的赋值改为：
     ```go
     res.HooksAdded = slices.Clone(hooks)
     ```
   ```ref
   {"ref": "internal/assets/init.go", "reason": "slices.Clone 改动点"}
   ```
   判据：PRD 验收 7 中 init.go 的 slices.Clone 计数 1 成立。

5. **internal/assets/update.go 与 internal/assets/mcode.go：slices.Clone、strings.Cut 与 CutPrefix**
   - update.go 中 next 的构造改为：
     ```go
     next := append(slices.Clone(live), carried...)
     ```
   - update.go 的 skillOf 改为：
     ```go
     func skillOf(path string) (string, bool) {
     	rest, ok := strings.CutPrefix(path, ".agents/skills/")
     	if !ok {
     		return "", false
     	}
     	name, _, hasSlash := strings.Cut(rest, "/")
     	if !hasSlash {
     		return "", false
     	}
     	return name, true
     }
     ```
   - mcode.go 的 assetPath 改为（isMCodeAgent 保留不动，仍被 init/update 使用）：
     ```go
     func assetPath(dir, path string) (string, error) {
     	rest, ok := strings.CutPrefix(path, MCodeAgentsPrefix)
     	if !ok {
     		return filepath.Join(dir, filepath.FromSlash(path)), nil
     	}
     	dataDir, err := mcodeDataDir()
     	if err != nil {
     		return "", err
     	}
     	return filepath.Join(dataDir, "agents", filepath.FromSlash(rest)), nil
     }
     ```
   ```ref
   {"ref": "internal/assets/update.go", "reason": "slices.Clone 与 strings.Cut 改动点"}
   {"ref": "internal/assets/mcode.go", "reason": "strings.CutPrefix 改动点"}
   ```
   判据：PRD 验收 7 中 update.go 的 slices.Clone 计数 1、验收 9 的 update.go 与 mcode.go 全部计数成立。

6. **internal/assets/render.go：fmt.Appendf**
   - RenderAgentFiles 中三处 []byte(fmt.Sprintf(...)) 改为 fmt.Appendf(nil, ...)，格式化字符串与参数保持不变：
     ```go
     out[".opencode/agents/"+def.name+".md"] = fmt.Appendf(nil,
     	"---\nname: %s\ndescription: %s\nmode: subagent\n---\n\n%s",
     	def.name, def.description, def.body)
     out[".codex/agents/"+def.name+".toml"] = fmt.Appendf(nil,
     	"name = %s\ndescription = %s\ndeveloper_instructions = %s\n",
     	tomlString(def.name), tomlString(def.description), tomlString(def.body))
     out[".minimax/agents/"+def.name+"/agent.md"] = fmt.Appendf(nil,
     	"---\nname: %s\ndescription: %s\nx-mavis:\n  displayName: %s\n---\n\n%s",
     	def.name, yamlQuoted(def.description), yamlQuoted(agentDisplayName(def.name)), def.body)
     ```
   - .zcode/agents 分支继续直接使用 data，不改。
   ```ref
   {"ref": "internal/assets/render.go", "reason": "fmt.Appendf 改动点"}
   ```
   判据：PRD 验收 10 成立；Verification 的 go generate 幂等证明渲染输出未变。

7. **internal/task/git.go、session.go 与 store.go：SplitSeq、range over int 与 slices.IndexFunc**
   - git.go 的 linkedWorktree 中把 for _, line := range strings.Split(out, "\n") 改为：
     ```go
     for line := range strings.SplitSeq(out, "\n") {
     ```
   - session.go import 增加 "slices"；validSessionID 与 plainTaskDir 的计数循环分别改为：
     ```go
     for i := range len(id) {
     ```
     ```go
     for i := range len(name) {
     ```
   - session.go 的 ResolveSession 改为：
     ```go
     func ResolveSession(envID, envPlatform string, sources ...string) (id, prefix string) {
     	i := slices.IndexFunc(sources, validSessionID)
     	if i < 0 {
     		return "", ""
     	}
     	id = sources[i]
     	if envPlatform == PlatformMCode {
     		return id, PlatformMCode
     	}
     	if id == envID {
     		prefix = envPlatform
     	}
     	return id, prefix
     }
     ```
   - store.go import 增加 "slices"；Resolve 中按目录名精确匹配的循环改为：
     ```go
     if i := slices.IndexFunc(entries, func(e Entry) bool { return e.Dir == arg }); i >= 0 {
     	return entries[i].Dir, nil
     }
     ```
   ```ref
   {"ref": "internal/task/git.go", "reason": "SplitSeq 改动点"}
   {"ref": "internal/task/session.go", "reason": "range over int 与 slices.IndexFunc 改动点"}
   {"ref": "internal/task/store.go", "reason": "slices.IndexFunc 改动点"}
   ```
   判据：PRD 验收 2 的 git.go 计数、验收 4、验收 13 成立。

8. **测试文件：maps.Keys / slices.Collect、t.Context、bytes.Clone 与 SplitSeq**
   - internal/task/task_test.go：import 增加 "maps"；TestPhaseSkillCoversSuccessors 中改为 for status := range maps.Keys(next) {。
   - internal/assets/init_test.go：import 增加 "maps"；for p := range maps.Keys(installed) {。
   - internal/assets/sync_test.go：import 增加 "maps"；for path := range maps.Keys(got) {。
   - internal/assets/render_test.go：import 增加 "maps" 与 "slices"；keys 改为：
     ```go
     func keys(m map[string][]byte) []string {
     	return slices.Collect(maps.Keys(m))
     }
     ```
   - internal/assets/plugin_test.go：runPluginHarness 中改为 context.WithTimeout(t.Context(), 60*time.Second)，保留 defer cancel() 与 context import。
   - internal/assets/mcode_test.go：三处 modified 赋值改为：
     ```go
     modified := append(bytes.Clone(original), "# local\n"...)
     ```
     （316、420、519 行附近；bytes 已 import，无需新增。）
   - cmd/bonsai/hook_test.go：TestBindUsageText 中改为 for line := range strings.SplitSeq(taskUsage, "\n") {。
   ```ref
   {"ref": "internal/task/task_test.go", "reason": "maps.Keys 改动点"}
   {"ref": "internal/assets/init_test.go", "reason": "maps.Keys 改动点"}
   {"ref": "internal/assets/sync_test.go", "reason": "maps.Keys 改动点"}
   {"ref": "internal/assets/render_test.go", "reason": "slices.Collect(maps.Keys) 改动点"}
   {"ref": "internal/assets/plugin_test.go", "reason": "t.Context 改动点"}
   {"ref": "internal/assets/mcode_test.go", "reason": "bytes.Clone 改动点"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "SplitSeq 改动点"}
   ```
   判据：PRD 验收 2 的 hook_test.go 计数、验收 5、验收 11、验收 12 成立。

9. **internal/assets/update_test.go：slices.SortFunc、slices.Sort 与 slices.Clone**
   - import 移除 "sort"，增加 "cmp" 与 "slices"（按 gofmt 排序）。
   - newTestSet 与 newPlatformTestSet 中的 sort.Slice 都改为：
     ```go
     slices.SortFunc(files, func(a, b File) int { return cmp.Compare(a.Path, b.Path) })
     ```
   - 两处 base 构造改为：
     ```go
     base := append(slices.Clone(files),
     ```
   - 657、659 行改为：
     ```go
     gotRemoved := slices.Clone(res.Removed)
     wantRemoved := slices.Clone(oldAgents)
     ```
   - 658、660、674 行的 sort.Strings 改为 slices.Sort（参数不变）。
   ```ref
   {"ref": "internal/assets/update_test.go", "reason": "slices.SortFunc/Sort 与 slices.Clone 改动点"}
   ```
   判据：PRD 验收 7 中 update_test.go 的 slices.Clone 计数 4、验收 8 全部计数成立。

10. **scripts/release/verify.go 与 scripts/release/release_test.go：slices.Contains 与 SplitSeq（main 更新新增）**
   - verify.go：import 增加 "slices"（按 gofmt 排序）；checkReleaseAssets 中删除手工查找循环，改为：
     ```go
     if slices.Contains(names, checksumFile) {
     	return nil
     }
     return fmt.Errorf("missing %s", checksumFile)
     ```
   - release_test.go：TestVerifyOnlyDoesNotPublish 中的循环改为：
     ```go
     for line := range strings.SplitSeq(f.stdout.String(), "\n") {
     ```
   ```ref
   {"ref": "scripts/release/verify.go", "reason": "slices.Contains 改动点"}
   {"ref": "scripts/release/release_test.go", "reason": "SplitSeq 改动点"}
   ```
   判据：PRD 验收 14 成立。

## Verification

在任务 worktree（../bonsai-worktrees/12-24-modern-go-cleanups）运行：

- gofmt -l cmd internal scripts（输出为空）
- go build ./...
- go vet ./...
- go test -count=1 ./...
- go generate ./internal/assets 后再运行一次 go generate ./internal/assets，并确认 git diff --exit-code 为空（渲染与嵌入资产无变化）
- git diff --name-only main -- . ':!*.go'（输出为空）
- git diff --name-only main | sort（恰好为 prd.md 验收 15 列出的 20 个文件）

以上全部通过后，逐条走查 prd.md 的 Acceptance criteria 1–15，确认每条的命令输出都成立。

## Rollback

- 未提交时按步回退：第 1 步 git restore internal/assets/platforms.go；第 2 步 git restore cmd/bonsai/main.go；第 3 步 git restore internal/assets/hooks.go；第 4 步 git restore internal/assets/init.go；第 5 步 git restore internal/assets/update.go internal/assets/mcode.go；第 6 步 git restore internal/assets/render.go；第 7 步 git restore internal/task/git.go internal/task/session.go internal/task/store.go；第 8 步 git restore internal/task/task_test.go internal/assets/init_test.go internal/assets/sync_test.go internal/assets/render_test.go internal/assets/plugin_test.go internal/assets/mcode_test.go cmd/bonsai/hook_test.go；第 9 步 git restore internal/assets/update_test.go；第 10 步 git restore scripts/release/verify.go scripts/release/release_test.go。全部回退可直接 git restore 这 20 个文件。
- 已提交后：git revert 本任务的提交（git restore 只能恢复未提交改动）。本任务没有数据迁移或生成资产改动；若意外出现 internal/assets/tree 变化，git restore internal/assets/tree 并在 worktree 重新运行 go generate 确认无 diff。

## Dispatcher notes

- 工作目录：代码修改、gofmt、构建与测试全部在任务 worktree ../bonsai-worktrees/12-24-modern-go-cleanups（分支 modern-go-cleanups）；任务文档留在主检出。任务 base 记录为 54560c6；main 之后前进到 f770d7b（新增 scripts/release 等 8 个提交），按用户决定把 modern-go-cleanups rebase 到 main，并把 main 新增代码中的 2 处命中并入清单第 10 步。任务自身的 diff 是 git diff main（20 个 .go 文件），不要把 main 已有的提交算作本任务改动。
- 主检出当前有未提交改动（.zcode/agents/*.md）以及其它未跟踪任务目录与 .workbuddy/，均与本任务无关，不得纳入本任务 diff；本任务的改动范围守卫只覆盖上列 20 个 .go 文件。
- process line 为 doc review skipped / code review dispatch：文档写完后跳过 doc review；coding 完成后由 review 阶段派发 reviewer 审计 diff 与 PRD 验收。
- 每步可独立验证；如遇 gofmt 自动重排，按 gofmt 结果为准，但不得改动清单之外的逻辑。测试或生成资产出现预期之外的差异时停下来查原因，不要扩大改动范围。
