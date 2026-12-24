Process: prd.md + implement.md · doc review: skipped (mechanical stdlib substitutions; checklist is the design) · code review: dispatch

# PRD — 应用 use-modern-go 指南清理 Bonsai 的 Go 代码

## Goal

把用 use-modern-go skill 对全仓库扫描出的现代化清理建议全部落地：base 54560c6 上的 **36 处直接命中 + 3 处可选候选**，加上 main 后续更新（scripts/release）中新增的 **2 处直接命中**，覆盖 cmd/bonsai、internal/assets、internal/task、scripts/release 的生产代码与测试代码。改动全部是在当前 go.mod 的 Go 1.25.5 下已可用的标准库现代写法替换，保持行为、输出、公开 API 与嵌入资产不变，不引入新依赖（只增加标准库 cmp / maps / slices 的使用，并在 update_test.go 移除 sort）。

改动的规则类别（以技能规则 ID 计）：

- strings_split_seq、slices_contains、range_over_int、maps_keys_values_iter、slices_collect、errors_is、slices_clone、slices_sort_func、slices_sort、strings_cut、fmt_appendf、testing_t_context、bytes_clone
- 可选：strings_cut_prefix_suffix（internal/assets/mcode.go）、slices_index_func（internal/task/store.go、internal/task/session.go）

```ref
{"ref": "internal/assets/platforms.go", "reason": "slices.Contains 与 SplitSeq 改动点"}
{"ref": "internal/assets/hooks.go", "reason": "maps.Values、errors.Is、slices.Clone 改动点"}
{"ref": "internal/assets/update.go", "reason": "slices.Clone 与 strings.Cut 改动点"}
{"ref": "internal/task/session.go", "reason": "range over int 与 slices.IndexFunc 改动点"}
{"ref": "cmd/bonsai/main.go", "reason": "slices.ContainsFunc 与 errors.Is 改动点"}
{"ref": "internal/assets/render.go", "reason": "fmt.Appendf 改动点"}
{"ref": "scripts/release/verify.go", "reason": "slices.Contains 改动点"}
{"ref": "scripts/release/release_test.go", "reason": "SplitSeq 改动点"}
```

## Non-goals

- 不修改上一轮安装的 use-modern-go skill 及其相关文件：.agents/skills/use-modern-go/、.claude/skills/use-modern-go、skills-lock.json 不属于本任务改动；本任务不处理它们的提交/暂存（由任务外另行决定）。
- 不改任何行为、CLI 输出文案、错误文案、hook 协议、JSON/manifest 格式、任务生命周期逻辑与测试断言语义；不修改非 Go 文件、任务文档、skills、README、AGENTS.md、嵌入资产正本。
- 不新增清单之外的现代化重构（例如 joinPlatforms、platformNames 的映射循环保持原样）。
- 不新增依赖、不引入新测试框架；测试只做清单列出的语法替换与必要的 import 调整。
- 不改 .bonsai/tasks/archive、已有的其它未完成任务目录与 .workbuddy/。

## Acceptance criteria

以下命令均在任务 worktree 根目录（../bonsai-worktrees/12-24-modern-go-cleanups）执行；每条写明命令与必须打印的结果。

1. **基础验证**：
   - gofmt -l cmd internal scripts 不打印任何内容；
   - go build ./... && go vet ./... && go test -count=1 ./... 退出码为 0；
   - go generate ./internal/assets 后 git diff --exit-code 不打印 diff（生成物不变）。
2. **strings_split_seq**：
   - grep -c 'strings.SplitSeq' internal/assets/platforms.go internal/task/git.go cmd/bonsai/hook_test.go 打印：
     ```
     internal/assets/platforms.go:1
     internal/task/git.go:1
     cmd/bonsai/hook_test.go:1
     ```
   - grep -rn 'range strings.Split(' internal/assets/platforms.go internal/task/git.go cmd/bonsai/hook_test.go 不打印任何内容。
3. **slices_contains**：
   - grep -c 'slices.Contains' internal/assets/platforms.go cmd/bonsai/main.go 打印 internal/assets/platforms.go:2 与 cmd/bonsai/main.go:1（后者为 slices.ContainsFunc）。
4. **range_over_int**：
   - grep -c 'range len(' internal/task/session.go 打印 2；grep -c 'for i := 0; i < len(' internal/task/session.go 打印 0。
5. **maps_keys_values_iter / slices_collect**：
   - grep -c 'maps.Values(c.container())' internal/assets/hooks.go 打印 1；
   - grep -c 'maps.Keys' internal/task/task_test.go internal/assets/init_test.go internal/assets/sync_test.go internal/assets/render_test.go 每项打印 1；
   - grep -c 'slices.Collect(maps.Keys' internal/assets/render_test.go 打印 1。
6. **errors_is**：
   - grep -c 'errors.Is(err, io.EOF)' cmd/bonsai/main.go internal/assets/hooks.go 打印 cmd/bonsai/main.go:2 与 internal/assets/hooks.go:1；
   - grep -c 'err == io.EOF\|err != io.EOF' cmd/bonsai/main.go internal/assets/hooks.go 每项打印 0。
7. **slices_clone**：
   - grep -c 'slices.Clone' internal/assets/init.go internal/assets/hooks.go internal/assets/update.go internal/assets/update_test.go 打印 1、1、1、4；
   - grep -rn 'append(append(\[\]' cmd internal 不打印任何内容。
8. **slices_sort_func / slices_sort**：
   - grep -c 'slices.SortFunc' internal/assets/update_test.go 打印 2；grep -c 'slices.Sort(' internal/assets/update_test.go 打印 3；
   - grep -c 'sort\.' internal/assets/update_test.go 与 grep -c '"sort"' internal/assets/update_test.go 均打印 0。
9. **strings_cut / strings_cut_prefix_suffix**：
   - grep -c 'strings.Cut(rest, "/")' internal/assets/update.go 打印 1；grep -c 'IndexByte(rest' internal/assets/update.go 打印 0；
   - grep -c 'CutPrefix(path, MCodeAgentsPrefix)' internal/assets/mcode.go 打印 1；grep -c 'TrimPrefix(path, MCodeAgentsPrefix)' internal/assets/mcode.go 打印 0。
10. **fmt_appendf**：
    - grep -c 'fmt.Appendf(nil' internal/assets/render.go 打印 3；grep -c '\[\]byte(fmt.Sprintf' internal/assets/render.go 打印 0。
11. **testing_t_context**：
    - grep -c 'context.WithTimeout(t.Context()' internal/assets/plugin_test.go 打印 1；grep -c 'context.Background()' internal/assets/plugin_test.go 打印 0。
12. **bytes_clone**：
    - grep -c 'bytes.Clone(original)' internal/assets/mcode_test.go 打印 3；grep -c 'append(append(\[\]byte' internal/assets/mcode_test.go 打印 0。
13. **slices_index_func（可选候选）**：
    - grep -c 'slices.IndexFunc' internal/task/store.go internal/task/session.go 每项打印 1。
14. **main 新增代码（scripts/release）**：
    - grep -c 'slices.Contains(names, checksumFile)' scripts/release/verify.go 打印 1；grep -c 'name == checksumFile' scripts/release/verify.go 打印 0；
    - grep -c 'strings.SplitSeq' scripts/release/release_test.go 打印 1；grep -c 'range strings.Split(' scripts/release/release_test.go 打印 0。
15. **改动范围守卫**：
    - git diff --name-only main -- . ':!*.go' 不打印任何内容；
    - git diff --name-only main | sort 恰好打印以下 20 行：
      ```
      cmd/bonsai/hook_test.go
      cmd/bonsai/main.go
      internal/assets/hooks.go
      internal/assets/init.go
      internal/assets/init_test.go
      internal/assets/mcode.go
      internal/assets/mcode_test.go
      internal/assets/plugin_test.go
      internal/assets/platforms.go
      internal/assets/render.go
      internal/assets/render_test.go
      internal/assets/sync_test.go
      internal/assets/update.go
      internal/assets/update_test.go
      internal/task/git.go
      internal/task/session.go
      internal/task/store.go
      internal/task/task_test.go
      scripts/release/release_test.go
      scripts/release/verify.go
      ```
