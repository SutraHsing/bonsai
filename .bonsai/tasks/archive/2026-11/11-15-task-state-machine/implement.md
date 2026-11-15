# Implement — CLI 核心：任务状态机

按序执行；每项后面是完成判据。

1. **`internal/task/task.go`**：Task 结构体（Status/Title/FinishedAt，json tag 见
   design.md schema）+ 状态常量与 `next` 映射。
   判据：`go build ./internal/task` 通过。
2. **`internal/task/store.go`**：`FindRoot`（向上找 `.bonsai/`）、`Store.List`
   （扫描 `.bonsai/tasks/*/task.json`，跳过 archive/）、`Store.Load`、
   `Store.Save`（重写 task.json）、`Store.Resolve`（design.md 寻址规则）、
   `Store.New`（建 `{MM-DD-slug}` 目录 + 初始 task.json，日期取今天）。
   判据：`go build ./internal/task` 通过。
3. **`internal/task/advance.go`**：gate 表 + `Store.Advance`（终态报错；gate 失败
   返回点名缺失项的错误；finishing→finished 写 finishedAt）。
   判据：`go build ./internal/task` 通过。
4. **`internal/task/task_test.go`**：表驱动测试覆盖——五态合法流转、finished 拒绝
   advance、planning gate 缺文件/缺 context.jsonl 条目时各报错、gate 齐备放行、
   Resolve 的全名/后缀/歧义/空参数四路、finishedAt 写入。测试用 t.TempDir()
   搭 `.bonsai` 目录。
   判据：`go test ./internal/task` 通过。
5. **`cmd/bonsai/main.go`**：`task` 子命令下挂 new/list/status/advance 四个 FlagSet
   子命令；保留 `-version`；输出格式：list 每行 `目录名\tstatus\ttitle`，
   status 打两行（Status/Title）。错误一律写 stderr，退出码非零。
   判据：`go build ./cmd/bonsai` 通过；`./bonsai task` 无参数时打印用法且退出码非零。
6. **手测**：在仓库根构建后依次跑 AC 2–9 的真实命令（用一个临时 slug，如
   `smoke-cli`，测完 `rm -rf .bonsai/tasks/<MM-DD>-smoke-cli`）。
   判据：prd.md 验收标准 2–9 逐条符合。

## Verification

```
go build ./... && go vet ./... && go test ./...
```

加手测记录（步骤 6 的命令与输出）贴在 review 交接里。

## Rollback

- 步骤 1–4：`rm -rf internal/task`
- 步骤 5：`git checkout -- cmd/bonsai/main.go`
- 步骤 6：`rm -rf .bonsai/tasks/*smoke-cli*`
- 全部：`git clean -fd internal/ && git checkout -- cmd/`
