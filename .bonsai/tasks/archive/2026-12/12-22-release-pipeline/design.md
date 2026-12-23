# Design — release-pipeline

## 1. 版本号：运行时解析，单点

`var version = "dev"` 继续作为 ldflags 注入点。解析放在 `cmd/bonsai/version.go`：

```go
func resolveVersion(override string, info *debug.BuildInfo) string
func buildVersion() string
```

优先级：`override` 非空且不为 `"dev"` → 原样使用；否则 `info.Main.Version` 非空且不为
`"(devel)"` → 原样使用；否则 `"dev"`。`go install module@v0.1.0` 由 go 命令把模块版本
写进 `Main.Version`，本地 `go build` / `go test` 是 `"(devel)"`，GoReleaser 用
`-X main.version={{.Tag}}` 注入 `v0.1.0`。三种来源都保留 `v` 前缀，唯一例外是 npm 的
`package.json` 版本按 semver 去掉 `v`。

调用点只有三个：`main` 的 `--version`、`runInitWith`（传 `assets.Init` 与摘要行）、
`runUpdate`（传 `assets.Update` 与摘要行）。`resolveVersion` 是纯函数，表驱动测试覆盖
各分支；`main_test.go` 的 `TestRunInitOutput` 两处拿 `version` 当期望值的地方改成
`buildVersion()`。

被否决的方案：

- **`go install` 时靠 ldflags**：用户执行 `go install` 无法注入 ldflags，读构建信息是唯一
  不改用户命令的路。
- **用 `debug.ReadBuildInfo().Settings` 里的 vcs 信息拼版本**：`go install pkg@vX` 没有
  vcs 后台构建信息，且要自己拼 `+dirty`，与 tag 不一致。`Main.Version` 就是模块版本。
- **把解析结果做成包级 `var appVersion = resolveVersion(...)`**：初始化顺序隐式，测试
  里不好构造输入；函数按次调用即可，`ReadBuildInfo` 开销可忽略。

## 2. CI 与发布：两个工作流，职责不混

- `.github/workflows/ci.yml`：push `main` 与 `pull_request`，`permissions: contents: read`。
  矩阵 `os: [ubuntu-latest, macos-latest, windows-latest]`，跑 `go vet ./...`、
  `go build ./...`、`go test -count=1 ./...`；Linux 上额外跑 `test -z "$(gofmt -l cmd internal)"`
  与 `node --test "npm/test/*.test.mjs"`（`setup-node` 只在 Linux；Node 22 的 `--test <dir>`
  会把目录当模块加载，必须传 glob）。矩阵 `fail-fast: false`，一个系统红不
  掩盖另两个。
- `.github/workflows/release.yml`：只由 `push.tags: ["v*"]` 触发，`contents: write`，
  单 job：checkout `fetch-depth: 0`（GoReleaser 需要 tag 历史）→ setup-go → setup-node
  （`registry-url: https://registry.npmjs.org`，生成读 `NODE_AUTH_TOKEN` 的 `.npmrc`）→
  `goreleaser/goreleaser-action@v6` `release --clean` → `node npm/publish.mjs --version
  "$GITHUB_REF_NAME"`，`NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}`。

`.goreleaser.yaml`（v2）：一个 build 交叉出 `darwin/linux/windows` × `amd64/arm64`，
`CGO_ENABLED=0`，`ldflags: -s -w -X main.version={{.Tag}}`；一个 archive 配置，默认
`tar.gz`，`format_overrides` 让 `windows` 用 `zip`，`files` 显式列 `LICENSE`、
`README.md`、`THIRD_PARTY_LICENSES.md`（覆盖默认的只含 license/readme/changelog 的
文件集，确保两份声明都在）；`checksum.name_template: checksums.txt`；`changelog.sort: asc`。

被否决的方案：

- **npm 发布拆成第二个 `release: published` 工作流**：拿不到 GoReleaser 的
  `dist/artifacts.json` 与二进制，除非把产物做成 artifact 来回传；单 job 顺序执行最直接。
- **用 GoReleaser 的 npm 相关第三方管道**：没有官方 npm 发布 pipe，仓里不引额外工具。
- **在 `ci.yml` 里加 tag 触发**：tag 构建由 release 流程验证（Goreleaser 编译即构建），
  不重复跑一套矩阵。

## 3. npm 包布局：入口包 + 六个平台包

目录（提交进仓库的源）：

```
npm/
  bonsai-do/package.json            # 入口包，name: bonsai-do
  bonsai-do/bin/bonsai.js           # 入口 JS，bin: {"bonsai": "bin/bonsai.js"}
  bonsai-do-<platform>/package.json # 六个平台包（见下表），只有 package.json
  publish.mjs                       # 发布脚本（Node 内置模块，零依赖）
  test/shim.test.mjs
  test/publish.test.mjs
```

| 平台包 | GoReleaser 目标 | `os` | `cpu` | 包内二进制 |
|---|---|---|---|---|
| `bonsai-do-darwin-arm64` | `darwin/arm64` | `["darwin"]` | `["arm64"]` | `bin/bonsai` |
| `bonsai-do-darwin-x64` | `darwin/amd64` | `["darwin"]` | `["x64"]` | `bin/bonsai` |
| `bonsai-do-linux-arm64` | `linux/arm64` | `["linux"]` | `["arm64"]` | `bin/bonsai` |
| `bonsai-do-linux-x64` | `linux/amd64` | `["linux"]` | `["x64"]` | `bin/bonsai` |
| `bonsai-do-win32-arm64` | `windows/arm64` | `["win32"]` | `["arm64"]` | `bin/bonsai.exe` |
| `bonsai-do-win32-x64` | `windows/amd64` | `["win32"]` | `["x64"]` | `bin/bonsai.exe` |

源里的 `version` 都是 `0.0.0` 占位；入口包的 `optionalDependencies` 列六个平台包，值
也是 `0.0.0`。发布脚本在暂存副本上把版本改成真实版本（含六个 `optionalDependencies`
的值），源文件不被改写。npm 安装时按 `os`/`cpu` 只装匹配的平台包；`npm install -g
bonsai-do` 把 `bin/bonsai.js` 链接为命令 `bonsai`。

被否决的方案：

- **单包带全部六个二进制**：包体积 ×6，且一个包无法用 `os`/`cpu` 过滤。
- **scoped 包 `@bonsai-do/...`**：用户指定入口名 `bonsai-do`（非 scope），平台包沿用
  `bonsai-do-<platform>` 前缀，与入口同命名空间，且安装时不需要额外 scope 配置。
- **平台包在仓库里只有模板、发布时生成 package.json**：六个静态 JSON 可审阅、可被测试
  直接校验 `os`/`cpu`/`files`，脚本只做版本与二进制填入。

### 入口 JS 契约（`npm/bonsai-do/bin/bonsai.js`，CJS）

1. 从自身位置 `require.resolve("bonsai-do-<process.platform>-<process.arch>/package.json")`
   找平台包；解析失败 → stderr 一行点名 `bonsai-do-<platform>-<arch>` 并给出
   `go install github.com/SutraHsing/bonsai/cmd/bonsai@latest`，退出 1。
2. 二进制路径 `path.join(平台包目录, "bin", "bonsai" | "bonsai.exe")`；平台包不得加
   `exports` 字段挡住 `package.json` 子路径。
3. `spawnSync(bin, process.argv.slice(2), { stdio: "inherit" })`；`result.error` → stderr
   `bonsai: <message>` 退出 1；`result.signal` → 对自身重发该信号；否则以 `result.status`
   退出（`null` 时 1）。

被否决的方案：

- **入口 JS 自己按平台 map 找包**：`require.resolve` 走 Node 的查找规则，全局安装、
  本地安装、嵌套 `node_modules` 三种布局都成立。
- **用 `execFile` + 手动转发输出流**：`stdio: "inherit"` 保留 TTY、颜色与交互，交互式
  `bonsai init` 的 stdin 提示才能正常工作。

### 发布脚本契约（`npm/publish.mjs`）

```
node npm/publish.mjs --version <tag|semver> [--dist dist] [--out <dir>] [--dry-run]
```

- `--version` 必填，去掉前导 `v` 后必须是 semver，否则退出 1。`--dist` 默认 `dist`，
  相对当前目录；`--out` 默认 `<dist>/npm`。`--out` 在暂存前做安全守卫：等于文件系统根、
  用户主目录、当前目录、仓库根、`npm/` 或 `npm/` 的子目录，或是仓库根的祖先目录，一律
  拒绝退出 1（它随后会被递归删除）。
- 读 `<dist>/artifacts.json`，取 `type === "Binary"` 的条目按 `goos/goarch` 建索引。
  工件 `path` 解析顺序：绝对路径 → 相对当前目录 → 相对 `--dist` 的父目录（兼容
  GoReleaser 写的相对仓库根路径）。缺少六个目标中的任一个 → 在创建 `--out` 之前报错
  列出缺失的 `goos/goarch`，退出 1。
- 暂存：先删除并重建 `--out`。六个平台包按上表顺序各建 `<out>/<包名>/`：复制源
  `package.json` 并改 `version`，写入 `bin/bonsai[.exe]`（模式 0755），复制仓库根
  `LICENSE` 与 `THIRD_PARTY_LICENSES.md`。入口包最后：复制 `npm/bonsai-do/` 整树到
  `<out>/bonsai-do/`，改 `version` 并把六个 `optionalDependencies` 的值都改成该版本，
  `bin/bonsai.js` 模式 0755，同样复制两份声明。
- 打印计划：每个包一行 `<name>@<version>`，顺序固定为六个平台包在前、入口包在后。
- `--dry-run` 到此结束（不调用 npm，退出 0）。真实发布依次在各暂存目录跑
  `npm publish --access public`（Windows 下可执行名为 `npm.cmd` 且 `spawnSync` 需
  `shell: true`）；某包失败时打印包名并以非零退出，后面的包不再发布。
- 所有源码路径相对脚本自身位置解析（`import.meta.url`），不依赖调用者的 cwd；只用
  `node:` 内置模块，兼容 Node ≥ 18。

被否决的方案：

- **脚本自己猜 GoReleaser 构建目录名**：`dist/bonsai_linux_amd64_v1/...` 的目录名带
  `goamd64`/`goarm64` 变体后缀，规则会随 GoReleaser 版本变；`artifacts.json` 是它公开
  的工件索引（`type: "Binary"`，带 `path`/`goos`/`goarch`）。
- **发布时在临时目录重建包、不动仓库里的包目录**：正是所选做法——暂存到 `dist/npm`
  （已被 `.gitignore` 的 `/dist/` 忽略），源目录保持 `0.0.0` 占位，重复运行幂等。
- **发布顺序入口包在前**：入口包的 `optionalDependencies` 指向平台包，先发入口会让安
  装方短暂拿到解析不到的平台包版本；平台包在前，失败时入口包未发布，用户不受影响。

## 4. README Install 一节

重写 `## Install` 到 `Then set up a project:` 之前：三条安装路径（`go install ...@latest`、
`npm install --global bonsai-do`、Releases 预编译包与 `checksums.txt`）、命令名 `bonsai`
与 `--version` 语义、六平台表（OS / 架构 / npm 平台包名）、其余平台走 `go install`。
`Then set up a project` 及之后的现有段落不动；Status、License 等其它节不改。

## 5. 边界与风险

- **工作流与 GoReleaser 配置本地不可执行**：本机没有 `goreleaser`，也不实际推 tag /
  发布 npm。验证靠静态检查（prd 验收 4–6）、node 测试与文档审核；真实执行在首次推 tag
  后发生，若 GoReleaser schema 或 Actions 权限有偏差，属于首次发布时要修的遗留。
- **GitHub 需要仓库 secret `NPM_TOKEN`** 与 npm 上六个包名（`bonsai-do` 及六个平台包）
  的发布权；本任务不创建。缺 secret 时 release 工作流的 npm 步骤失败，GitHub Release
  已创建。
- **部分发布**：平台包发到一半失败时，已发布版本不可覆盖，修好后需给剩余包补发（入口
  包未发，用户侧不受影响）或升版本重来。
- **Windows CI 未知**：现有 Go 测试用软链、只读 chmod 等 POSIX 假设，Windows runner
  上未必全绿；本机无法验证，首次推送后暴露则另开任务修，不在本任务猜着改测试。
- **包名占用**：`bonsai-do` 由用户定名；六个平台包名按同一前缀推导，若 npm 上被占用
  需整体改名（脚本 `TARGETS`、目录名、README 表、测试同步）。
