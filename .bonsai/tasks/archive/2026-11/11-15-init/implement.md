# Implement — bonsai init

按序执行;每项后面是完成判据。

1. **`internal/assets/`**:embed 声明 + 同步副本 `tree/`(go:generate 从仓库根
   规范副本同步,generator 代码随包);导出 `FS()`、`Manifest()`(逐文件 sha256)、
   harness block 文本。判据:`go build ./internal/assets` 通过。
2. **等值测试** `internal/assets/sync_test.go`:tree/ 与根规范副本逐字节一致;
   harness block 与 AGENTS.md 标记段落一致。判据:`go test ./internal/assets`
   通过(先同步一次使两侧一致)。
3. **`internal/assets/init.go`(或 cmd 层直用)**:`Init(dir)`——按 design 顺序
   写 .bonsai/tasks/、资产文件、符号链接、AGENTS.md 三态处理、CLAUDE.md、
   assets.json;返回写入清单供输出。判据:build 通过。
4. **`cmd/bonsai/main.go`**:`init` 子命令(注意与 Go 内建 init 无冲突的命令
   注册方式),输出安装摘要 + `version` + `/bonsai:start` 提示。判据:
   `go build ./cmd/bonsai` 通过。
5. **测试** `internal/assets/init_test.go`(t.TempDir 目标项目):AC 2–5、7、8
   的表驱动覆盖(AGENTS.md 三态、幂等重跑、清单与文件对应、task list 可跑)。
   判据:`go test ./internal/assets` 通过。
6. **手测**:临时目录 `bonsai init` 全流程 + 重跑幂等;本仓库重跑 init(应幂等,
   工作树除 assets.json 外无 diff——本仓库已有等价资产,验证不破坏 dogfood)。
   判据:AC 2–8 逐条符合,输出贴 review 交接。
7. **README**:补一段安装与 init 用法(仓库门面文档,三五行)。判据:文件含
   init 说明。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal
```

## Rollback

- 步骤 1–5:`git checkout -- internal/ cmd/ && git clean -fd internal/`
- 步骤 6 的临时目录:rm 即可
- 步骤 7:`git checkout -- README.md`
