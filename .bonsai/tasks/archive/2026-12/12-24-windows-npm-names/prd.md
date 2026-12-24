Process: prd.md + design.md + implement.md · doc review: skipped (small mechanical rename covered by npm tests) · code review: self-check (small mechanical rename covered by tests and CI)

# PRD — windows-npm-names

## Goal

Windows 的两个 npm 平台包改用 npm 垃圾信息过滤器接受的 `bonsai-do-windows-<arch>` 名字（包内 `os` 字段仍是 `["win32"]`，CPU 与二进制不变）：入口包 `bonsai-do` 的 `optionalDependencies`、入口 JS 的包名解析、发布脚本的 `TARGETS`、npm 测试与转发测试同步更新。合入 `main` 后打 `v0.1.1`：GitHub Release v0.1.1 与 7 个 npm 包 `0.1.1` 全部上线（两个 windows 平台包与入口包 `bonsai-do` 首次发布，四个已存在的平台包发布 0.1.1 新版本）。

背景：`v0.1.0` 发布时 `bonsai-do-win32-arm64` 与 `bonsai-do-win32-x64` 被 npm 以 403 `Package name triggered spam detection` 拒绝（2026-12-23 13:36–13:55 UTC 多次尝试）；两个公开项目 pmock-cli 与 1pass-keychain 证实 npm 的 spam 过滤器会拦截含 `win32` 的新包名，把 Windows 拼作 `windows`（`os` 仍写 `["win32"]`）即可发布。

## 现状与改后

| 位置 | 现状 | 改后 |
|---|---|---|
| `npm/bonsai-do-win32-{arm64,x64}/package.json` | 目录与 `name` 都是 `bonsai-do-win32-<arch>` | 目录与 `name` 为 `bonsai-do-windows-<arch>`；`os: ["win32"]`、`cpu`、`description` 不变 |
| `npm/bonsai-do/package.json` | `optionalDependencies` 键为 `bonsai-do-win32-<arch>` | 键改为 `bonsai-do-windows-<arch>`（值仍 `0.0.0`） |
| `npm/bonsai-do/bin/bonsai.js` | 用 `process.platform` 直接拼包名（Windows 上为 `win32`） | 查包名时 `win32` 映射为 `windows`；选二进制仍按 `win32` 取 `bonsai.exe` |
| `npm/publish.mjs` | Windows 两项 `platform: "win32-<arch>"`；用 `platform.startsWith("win32-")` 选 `.exe` | `platform: "windows-<arch>"`；用 `t.goos === "windows"` 选 `.exe`（宿主判断 `process.platform === "win32"` 不变） |
| `npm/test/{publish,shim}.test.mjs` | 期望 win32 包名；`os` 从 `platform` 前缀推 | 期望 windows 包名；`os` 断言取目标的 `os` 字段（Windows 仍 `win32`）；新增模拟 win32 查 `bonsai-do-windows-<arch>` 的 shim 用例 |
| `README.md` | 已不列平台包名（12-23 README 重写） | 不改 |

```ref
{"ref": "npm/bonsai-do/bin/bonsai.js", "reason": "入口 JS 拼平台包名与选二进制"}
{"ref": "npm/bonsai-do/package.json", "reason": "入口包 optionalDependencies"}
{"ref": "npm/bonsai-do-win32-arm64/package.json", "reason": "Windows ARM64 平台包清单"}
{"ref": "npm/bonsai-do-win32-x64/package.json", "reason": "Windows x64 平台包清单"}
{"ref": "npm/publish.mjs", "reason": "TARGETS 与 .exe 选择"}
{"ref": "npm/test/publish.test.mjs", "reason": "发布脚本测试"}
{"ref": "npm/test/shim.test.mjs", "reason": "入口 JS 测试"}
```

## Non-goals

- 不改 macOS/Linux 包名与内容，不改入口包名 `bonsai-do`，不改平台包 `os`/`cpu` 语义。
- 不改 Go 代码与嵌入资产（`cmd/`、`internal/` 无改动）。
- 不删除、不重新发布、不 deprecate 已发布的 `0.1.0` 平台包（darwin/linux）与 GitHub Release `v0.1.0`。
- 不改版本号格式与发布流水线配置（`.github/`、`.goreleaser.yaml` 无改动）。
- 不引入第三方依赖。

## Acceptance criteria

1–7 在 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-windows-npm-names` 运行，改动范围相对 `git merge-base main HEAD`；8 在合入 `main` 后由 dispatcher 执行。

1. 旧包名全部消失：`! grep -rn 'bonsai-do-win32-' npm && echo old-names-gone` 输出 `old-names-gone`。
2. 目录与 `name` 改为 windows 且 `os` 仍为 win32：`[ ! -d npm/bonsai-do-win32-arm64 ] && [ ! -d npm/bonsai-do-win32-x64 ] && grep -q '"name": "bonsai-do-windows-arm64"' npm/bonsai-do-windows-arm64/package.json && grep -q '"name": "bonsai-do-windows-x64"' npm/bonsai-do-windows-x64/package.json && grep -q '"win32"' npm/bonsai-do-windows-arm64/package.json && grep -q '"win32"' npm/bonsai-do-windows-x64/package.json && echo windows-dirs` 输出 `windows-dirs`。
3. 入口包可选依赖键改名：`grep -q '"bonsai-do-windows-arm64": "0.0.0"' npm/bonsai-do/package.json && grep -q '"bonsai-do-windows-x64": "0.0.0"' npm/bonsai-do/package.json && echo entry-optional-deps` 输出 `entry-optional-deps`。
4. 入口 JS 映射与行为：`grep -q 'process.platform === "win32" ? "windows" : process.platform' npm/bonsai-do/bin/bonsai.js && node --test "npm/test/*.test.mjs" >/dev/null && echo shim-windows-name` 输出 `shim-windows-name`。
5. 发布脚本目标改名：`grep -q 'platform: "windows-arm64"' npm/publish.mjs && grep -q 'platform: "windows-x64"' npm/publish.mjs && grep -q 't.goos === "windows"' npm/publish.mjs && ! grep -q 'platform.startsWith("win32-")' npm/publish.mjs && echo publish-targets` 输出 `publish-targets`。
6. npm 测试全过：`node --test "npm/test/*.test.mjs" >/dev/null && echo npm-tests-pass` 输出 `npm-tests-pass`。
7. Verification 全套：`go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)" && node --check npm/bonsai-do/bin/bonsai.js && node --check npm/publish.mjs && go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md && echo verification-ok` 输出 `verification-ok`。
8. 发布验收（dispatcher，合入 `main`、CI 全绿、推 `v0.1.1` 之后）：
   `gh release view v0.1.1 -R SutraHsing/bonsai --json assets --jq '.assets | length'` 输出 `7`；逐个 `npm view <pkg> dist-tags.latest --registry https://registry.npmjs.org` 对 `bonsai-do`、`bonsai-do-darwin-arm64`、`bonsai-do-darwin-x64`、`bonsai-do-linux-arm64`、`bonsai-do-linux-x64`、`bonsai-do-windows-arm64`、`bonsai-do-windows-x64` 均输出 `0.1.1`；`d="$(mktemp -d)" && npm install --prefix "$d" bonsai-do@0.1.1 --registry https://registry.npmjs.org >/dev/null && "$d/node_modules/.bin/bonsai" --version` 输出 `bonsai v0.1.1`。
