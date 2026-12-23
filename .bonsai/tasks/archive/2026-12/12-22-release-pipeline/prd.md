Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — release-pipeline

## Goal

Bonsai 能作为发行物安装：推一个 `v*` tag，GoReleaser 发布六个平台的 GitHub Release
产物，同一流程把 npm 包 `bonsai-do`（命令仍是 `bonsai`）发到 npm；`go install ...@latest`
与发布产物报告的版本来自构建信息或 tag，不再是 `dev`；CI 在 Ubuntu、macOS、Windows
三个系统上守住这些改动。

## 现状与改后

| 位置 | 现状 | 改后 |
|---|---|---|
| `cmd/bonsai/main.go` 的版本 | `var version = "dev"`，只有 `-ldflags -X` 能改 | 优先级：ldflags > `debug.ReadBuildInfo` 的模块版本 > `dev`；`--version`、`init`/`update` 摘要行与 `.bonsai/assets.json` 的 `version` 共用同一个值 |
| `.github/workflows/ci.yml` | 不存在 | push `main` 与 PR：Ubuntu、macOS、Windows 三系统跑 vet / build / test；Ubuntu 另跑 `gofmt` 检查与 node 测试（`node --test "npm/test/*.test.mjs"`） |
| `.goreleaser.yaml` | 不存在 | GoReleaser v2：六个目标，归档带 `LICENSE`、`THIRD_PARTY_LICENSES.md`、`README.md`，`checksums.txt`，Windows 用 zip |
| `.github/workflows/release.yml` | 不存在 | 推 `v*` tag：GoReleaser 建 GitHub Release，接着运行 npm 发布脚本 |
| `npm/` | 不存在 | 入口包 `bonsai-do`、六个平台包、入口 JS `bin/bonsai.js`、发布脚本 `publish.mjs` 与 node 测试 |
| `README.md` Install | 只有 `go install`，没有平台列表 | 三条安装路径（`go install`、npm、Releases 预编译包）、命令名与包名说明、六平台表、版本显示说明 |
| `.gitignore` | 忽略 `/dist/` 等 | 加 `node_modules/` |

```ref
{"ref": "cmd/bonsai/main.go#version", "reason": "现在写死的 dev，以及注入它的注释"}
{"ref": "cmd/bonsai/main.go#runInitWith", "reason": "--version 之外，版本还进这一行的摘要与 assets.Init"}
{"ref": "cmd/bonsai/main.go#runUpdate", "reason": "同上，走 assets.Update"}
{"ref": "internal/assets/init.go#Init", "reason": "版本写进 .bonsai/assets.json"}
{"ref": "README.md", "reason": "Install 一节要重写"}
{"ref": ".gitignore", "reason": "dist/ 已忽略，npm 工作要加 node_modules/"}
```

### 做法

- **版本号在运行时解析。** `version` 仍是 ldflags 的注入点；新增一个纯函数从
  `debug.ReadBuildInfo()` 取 `Main.Version`，为空或 `(devel)` 时退回 `dev`。`go install
  模块@版本` 由 go 命令把模块版本写进构建信息，于是装出来的二进制报真实 tag；本地
  `go build` 没有模块版本，仍报 `dev`。GoReleaser 构建用 ldflags 注入 tag，三种来源显示
  同一个串（含 `v` 前缀，如 `bonsai v0.1.0`）。
- **CI 与发布分开两个工作流。** `ci.yml` 在 push `main` 与 PR 上跑三系统矩阵；`release.yml`
  只在 `v*` tag 上跑，权限 `contents: write`，先 GoReleaser 后 npm。
- **npm 包是入口包 + 平台包的可选依赖布局。** 入口包 `bonsai-do` 带 `bin/bonsai.js`
  （经 `bin` 字段注册为命令 `bonsai`），`optionalDependencies` 钉住六个平台包；平台包按
  `os`/`cpu` 字段只在该平台安装，包里只放对应二进制。入口 JS 解析同平台的 `package.json`，
  找不到时打印 `go install` 指引并退出 1，找到则原样转发参数并用子进程的退出码退出。
- **平台包静态登记在仓库，二进制和版本号发布时填入。** `npm/bonsai-do-<platform>/package.json`
  先写成版本 `0.0.0`；发布脚本从 `dist/artifacts.json` 的 `Binary` 工件找到六个二进制，
  暂存阶段复制包内容、写入真实版本（入口包的 `optionalDependencies` 一并改写）、放入二进制
  与两份许可文件，先发六个平台包再发入口包。`--dry-run` 只暂存并打印包清单，不调用 npm。
- **发布压缩包与 npm 包都带两份许可文件。** 承接任务一：归档的 `files` 列出根目录三份文档，
  平台包与入口包暂存时复制 `LICENSE` 与 `THIRD_PARTY_LICENSES.md`。

### 默认采用、可在此否决

- 六个平台按 Node 的命名组成平台包：`darwin-arm64`、`darwin-x64`、`linux-arm64`、
  `linux-x64`、`win32-arm64`、`win32-x64`；平台包名 `bonsai-do-<platform>`，`os`/`cpu` 与
  名字一致。
- 发布顺序固定为六个平台包在前、入口包在后；脚本缺任何一个平台的 Binary 工件即失败退出。
- 版本串保留 tag 的 `v` 前缀，`go install ...@latest` 与 GoReleaser 产物显示一致；npm 的
  `package.json` 版本按 semver 不带 `v`。
- 发布流程用仓库 secret `NPM_TOKEN`，发布用 `npm publish --access public`；本任务不创建
  secret、不打 tag、不实际发布，首次发布前置写在 Dispatcher notes。
- 入口 JS 用 `spawnSync`、`stdio: "inherit"` 转发；仅支持六个平台，其他平台走 `go install`。
- CI 的 node 测试只在 Ubuntu 跑（入口 JS 的真实子进程测试在 Windows 上需要 PE 二进制，
  不放进三系统矩阵）；Go 测试在三个系统都跑。
- README 的 Status 保持 `Unreleased`；不改 License 一节。
- 三系统 CI 首次真正运行发生在推送后；若 Windows 上原有测试因 POSIX 假设失败，不在本任务
  里猜着修，记为遗留另开任务。

## Non-goals

- 不打 tag、不实际发布 GitHub Release 或 npm、不配置 `NPM_TOKEN` 或 npm 账号。
- 不改 `init`/`update`/`task` 的逻辑与命令行接口，不改 `.bonsai/assets.json` 的格式
  （只改写入其中的版本值）。
- 不引入 Go 第三方依赖，不引入 npm 运行时依赖（发布脚本与测试只用 Node 内置模块）。
- 不做 Homebrew、Scoop、Docker、签名、公证或自动更新。
- 不改 README 除 Install 一节之外的内容。
- 不把 `goreleaser` 装进本地工具链，也不要求本地跑通 GoReleaser；发布配置的真实执行由
  推送 tag 后在 GitHub 上验证。

## Acceptance criteria

命令都在本任务的 worktree 里运行：
`/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-release-pipeline`。
改动范围相对 `git merge-base main HEAD`。

1. 版本解析的单元测试覆盖 ldflags 覆盖、build info 模块版本、`(devel)` 与无构建信息四种
   情况，且确实跑到用例：
   `test "$(go test -count=1 -v -run TestResolveVersion ./cmd/bonsai | grep -c -- '--- PASS: TestResolveVersion/')" -ge 4 && echo version-tests`
   输出 `version-tests`。
2. 本地源码构建报 `dev`，ldflags 注入的版本原样报出：
   `d="$(mktemp -d)" && go build -o "$d/dev" ./cmd/bonsai && go build -ldflags "-X main.version=v0.9.9" -o "$d/rel" ./cmd/bonsai && [ "$("$d/dev" --version)" = "bonsai dev" ] && [ "$("$d/rel" --version)" = "bonsai v0.9.9" ] && rm -rf "$d" && echo version-sources`
   输出 `version-sources`。
3. 注入的版本原样写进清单，且 `init`/`update` 的调用与摘要行都换成了解析后的 `v`：
   `d="$(mktemp -d)" && go build -ldflags "-X main.version=v0.9.9" -o "$d/bonsai" ./cmd/bonsai && (cd "$d" && ./bonsai init --platform opencode >/dev/null) && grep -q '"version": "v0.9.9"' "$d/.bonsai/assets.json" && rm -rf "$d" && grep -q 'assets.Init(dir, v, platforms)' cmd/bonsai/main.go && grep -q 'assets.Update(dir, v, assets.FS()' cmd/bonsai/main.go && ! grep -q 'assets.Init(dir, version' cmd/bonsai/main.go && ! grep -q 'assets.Update(dir, version' cmd/bonsai/main.go && [ "$(grep -c 'assets.json"), v)' cmd/bonsai/main.go)" -eq 2 ] && echo manifest-version`
   输出 `manifest-version`。
4. CI 工作流在三个系统上跑 Go 测试，并在 Ubuntu 上跑 node 测试：
   `grep -q 'os: \[ubuntu-latest, macos-latest, windows-latest\]' .github/workflows/ci.yml && grep -q 'go test -count=1 ./...' .github/workflows/ci.yml && grep -qF 'node --test "npm/test/*.test.mjs"' .github/workflows/ci.yml && echo ci-matrix`
   输出 `ci-matrix`。
5. GoReleaser 配置覆盖六个目标、归档带两份许可文件与 README、Windows 为 zip、有校验和：
   `grep -q 'goos: \[darwin, linux, windows\]' .goreleaser.yaml && grep -q 'goarch: \[amd64, arm64\]' .goreleaser.yaml && grep -q 'main.version={{.Tag}}' .goreleaser.yaml && grep -q 'THIRD_PARTY_LICENSES.md' .goreleaser.yaml && grep -q 'formats: \[zip\]' .goreleaser.yaml && grep -q 'checksums.txt' .goreleaser.yaml && echo goreleaser-config`
   输出 `goreleaser-config`。
6. 发布工作流由 `v*` tag 触发，先 GoReleaser 后 npm 发布脚本，带写权限与 `NPM_TOKEN`：
   `grep -q 'tags: \["v\*"\]' .github/workflows/release.yml && grep -q 'goreleaser-action' .github/workflows/release.yml && grep -q 'npm/publish.mjs' .github/workflows/release.yml && grep -q 'NODE_AUTH_TOKEN:.*secrets.NPM_TOKEN' .github/workflows/release.yml && grep -q 'contents: write' .github/workflows/release.yml && echo release-wired`
   输出 `release-wired`。
7. npm 测试覆盖入口 JS（转发参数与退出码、缺平台包时的指引与退出 1）和发布脚本（dry-run
   暂存七个包、版本与 `optionalDependencies` 改写、二进制与两份许可文件就位、发布顺序、
   缺工件报错、参数与 `--out` 拒绝、默认 `--out` 与工件路径回退、假 npm 下逐包发布与首个
   失败即停）：
   `node --test "npm/test/*.test.mjs" >/dev/null && echo npm-tests-pass` 输出 `npm-tests-pass`。
8. README 的 Install 一节给出三条安装路径、命令名、版本显示说明与六个平台包名：
   `install="$(sed -n '/^## Install/,/^## Philosophy/p' README.md)" && echo "$install" | grep -q 'go install github.com/SutraHsing/bonsai/cmd/bonsai@latest' && echo "$install" | grep -q 'npm install --global bonsai-do' && echo "$install" | grep -q 'releases/latest' && echo "$install" | grep -q 'The command is `bonsai`' && echo "$install" | grep -q 'bonsai --version' && for p in darwin-x64 darwin-arm64 linux-x64 linux-arm64 win32-x64 win32-arm64; do echo "$install" | grep -q "bonsai-do-$p" || exit 1; done && echo readme-install`
   输出 `readme-install`。
9. 全套验证：运行 Verification，全部符合预期。
