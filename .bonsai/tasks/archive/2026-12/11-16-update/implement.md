# Implement — bonsai update

按序执行;每项后面是完成判据。

1. **schema v2**:`internal/assets` 的清单结构加 `Harness` 字段;init 写 v2;
   init_test 断言更新。判据:`go test ./internal/assets` 绿。
2. **`internal/assets/update.go`**:按 design 签名实现 Update——文件四结局、
   段三结局(splice 保段外字节与权限)、链接刷新/退役清理、冲突收集、
   assets.json 重写。判据:`go build ./internal/assets` 通过。
3. **`internal/assets/update_test.go`**(fs.MapFS 注入):四结局各一例、段三
   结局各一例、旧 schema 安全默认、force 覆盖冲突、外来文件/链接不动、
   退役链接删除、干净同步零变化、Result 汇总字段。判据:
   `go test ./internal/assets` 绿。
4. **init 护栏**:init.go 开头检测 assets.json 存在→报错指向 update;
   init_test 加用例(报错且零写入)。判据:用例绿。
5. **cmd 接线**:`update` 子命令(--force flag),退出码语义与汇总行按 design;
   rootUsage 更新;`main_test.go`:无基线报错、护栏报错文案。判据:
   `go build ./cmd/bonsai` 通过。
6. **README**:约定一行(消费项目提交 assets.json;源仓库例外)。判据:
   文件含该句。
7. **烟测**:临时项目构造旧安装(基线含退役 command 条目 + 落盘同内容 + 一个
   改过文件)→ `update`(冲突报告、退役删除、其余装新、码 1)→ `--force`
   (码 0,终态=新集);本仓库重跑 init(应被护栏拒绝)。判据:输出贴
   review 交接。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal && go generate ./internal/assets && git diff --exit-code
```

## Rollback

- 步骤 1–5:`git checkout -- internal/ cmd/ && git clean -fd internal/assets/`
- 步骤 6:`git checkout -- README.md`
