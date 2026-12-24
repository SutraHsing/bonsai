Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — release-docs

## Goal

落地三项面向用户的发行与文档改进：

1. 重写 `README.md` 的 `## Install` 段，保留用户把 npm 命令独立成代码块方便复制粘贴的意图，但修掉代码块外悬空的逗号与不齐的措辞，让三种安装方式（Go、npm、预编译包）排版一致。用户明确选择三种方式都直接可见，这一显式要求覆盖 `writing-for-users` 里「替代安装方式压缩成一句」的默认规则。
2. 为 npm 入口包 `bonsai-do` 新增面向 npm 用户的 `npm/bonsai-do/README.md`（当前 npm 页面没有 README），并用测试保证发布暂存时带上它；已发布的 `0.1.1` README 不可改，需在合入后打 `v0.1.2` 生效。
3. 为 GitHub Release 增加人工撰写的 `## Highlights` 总结，置于 GoReleaser 自动 changelog 之上；按 tag 维护在 `.github/release-notes/<tag>.md`，由 `.goreleaser.yaml` 的 `release.header` 读取，并过滤 `chore(task):` 这类内部提交噪音。合入后回填 `v0.1.0`、`v0.1.1` 的 Release 正文，并用 `v0.1.2` 验证新流程。

背景：仓库公开后 `v0.1.0`、`v0.1.1` 两个 GitHub Release 只有自动 commit 列表（含完整 SHA、`chore(task): archive ...` 等内部噪音），`bonsai-do@0.1.1` 在 npm 页面没有 README；同时本地 `README.md` 的 Install 段有用户未提交的排版调整，任务收尾前需纳入最终文本并保持主检出干净。

## 现状与改后

| 位置 | 现状 | 改后 |
|---|---|---|
| `README.md` Install | 用户未提交的改动把 npm 命令单独成块，但 `Or install the npm package, ` 行尾残留空格、代码块后另起 `, or download...` 行，Markdown 句子断裂 | 三种方式各成一段、各带独立命令块或链接，句子完整（见 implement.md 第 1 项原文） |
| `npm/bonsai-do/README.md` | 不存在，npm 页面显示 `ERROR: No README data found!` | 新增面向 npm 用户的 README：安装、快捷开始、命令概览、绝对链接；平台覆盖写在此处 |
| `npm/bonsai-do/package.json` | `files` 不含 README（npm 仍总是打包 README.md） | 不改 |
| `npm/test/publish.test.mjs` | 只断言 package.json、二进制、许可文件 | dry-run 用例新增断言：暂存的入口包 `README.md` 与 `npm/bonsai-do/README.md` 一致 |
| `.goreleaser.yaml` | 只有 `changelog: sort: asc`，无人工总结 | `changelog.filters.exclude` 过滤 `^chore\(task\):`；新增 `release.header` 模板按 `.Tag` 读取 `.github/release-notes/<tag>.md` |
| `.github/release-notes/` | 不存在 | 新增 `v0.1.0.md`、`v0.1.1.md`、`v0.1.2.md` 三个 `## Highlights` 文件（原文见 implement.md） |
| 已发布的 GitHub Release | `v0.1.0`/`v0.1.1` 正文从 `## Changelog` 开始；Release 正文是挂在 tag 上的可编辑记录（改它不动 git tag） | 合入后用 `gh release edit` 把对应 Highlights 文件插到原正文之前，保留原 changelog 在其下 |

```ref
{"ref": "README.md", "reason": "第 1 项改 Install 段"}
{"ref": "npm/bonsai-do/package.json", "reason": "入口包清单：files、bin、optionalDependencies，确认不改"}
{"ref": "npm/publish.mjs", "reason": "发布脚本用 cpSync 复制整个入口包目录，第 2 项据此带出 README"}
{"ref": "npm/test/publish.test.mjs", "reason": "第 3 项新增 README 暂存断言"}
{"ref": ".goreleaser.yaml", "reason": "第 4 项加 release.header 模板与 changelog 过滤"}
{"ref": ".github/workflows/release.yml", "reason": "推 v* tag 触发 GoReleaser 与 npm 发布，确认不需要改工作流"}
{"ref": ".agents/skills/writing-for-users/SKILL.md", "reason": "README 与 npm 包页的用户文档判据；三种安装方式按用户明确要求保留为例外"}
```

## Non-goals

- 不改 `README.md` 除 Install 段以外的任何章节，不改 `npm/bonsai-do/package.json` 与 `npm/publish.mjs`。
- 不给六个平台包（`bonsai-do-darwin-*` 等，内部 optionalDependencies）加 README。
- 不改 Go 代码、嵌入资产（`cmd/`、`internal/` 无改动）、CI 工作流、版本号方案或 npm 发布脚本逻辑。
- 不改自动 changelog 的 SHA 展示格式，不重写 `v0.1.0`/`v0.1.1` 原有 changelog 内容（只在其上插入 Highlights），不修改历史 tag。
- 不回补发布 npm `0.1.0` 入口包、不删除或 deprecate 已有 npm 版本与 GitHub Release。
- 不引入依赖，不把 goreleaser 加入仓库工具链。

## Acceptance criteria

1–6 在任务 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-docs` 运行，改动范围相对 `git merge-base main HEAD`；7–8 在合入 `main` 后由 dispatcher 执行。

1. README Install 段修好且其余段落未丢：`grep -q '^## Install$' README.md && grep -q '^Or install it with npm:$' README.md && grep -q '^npm install --global bonsai-do$' README.md && grep -q '^Or download a prebuilt archive from the$' README.md && grep -q '^Then run ' README.md && grep -q '^Restart your agent session and run ' README.md && grep -q '^## Philosophy$' README.md && ! grep -q '^, or download' README.md && ! grep -q 'install the npm package' README.md && echo readme-install` 输出 `readme-install`。
2. npm 入口包 README 存在且自足：`test -f npm/bonsai-do/README.md && grep -q '^# Bonsai' npm/bonsai-do/README.md && grep -q '^## Install$' npm/bonsai-do/README.md && grep -q '^## Quick start$' npm/bonsai-do/README.md && grep -q 'https://github.com/SutraHsing/bonsai#install' npm/bonsai-do/README.md && ! grep -q '](LICENSE)' npm/bonsai-do/README.md && echo npm-readme` 输出 `npm-readme`。
3. 发布暂存与测试覆盖 README：`node --test "npm/test/*.test.mjs" >/dev/null && grep -q '"npm", "bonsai-do", "README.md"' npm/test/publish.test.mjs && echo npm-readme-staged` 输出 `npm-readme-staged`。
4. GoReleaser 按 tag 读取 Highlights 并过滤内部提交，配置通过校验：`grep -q 'readFile (printf ".github/release-notes/%s.md" .Tag)' .goreleaser.yaml && grep -A4 '^changelog:' .goreleaser.yaml | grep -q 'exclude:' && grep -A4 '^changelog:' .goreleaser.yaml | grep -q 'chore.*task' && /tmp/gr-owam09/goreleaser check >/dev/null && echo goreleaser-release-notes` 输出 `goreleaser-release-notes`。
5. 三个版本的 Highlights 文件齐全且 v0.1.0 不虚称 npm 安装：`for v in v0.1.0 v0.1.1 v0.1.2; do test -f ".github/release-notes/$v.md" && grep -q '^## Highlights$' ".github/release-notes/$v.md" && [ "$(grep -c '^- ' ".github/release-notes/$v.md")" -ge 2 ] || exit 1; done && ! grep -q 'npm install' .github/release-notes/v0.1.0.md && echo release-notes-files` 输出 `release-notes-files`。
6. Verification 全套：`go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)" && node --test "npm/test/*.test.mjs" >/dev/null && node --check npm/bonsai-do/bin/bonsai.js && node --check npm/publish.mjs && go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md && echo verification-ok` 输出 `verification-ok`。
7. 回填历史 Release 且保留原 changelog（dispatcher，合入 `main` 后）：`for tag in v0.1.0 v0.1.1; do body="$(gh release view "$tag" -R SutraHsing/bonsai --json body --jq .body)" && [ "$(printf '%s\n' "$body" | head -1)" = "## Highlights" ] && printf '%s\n' "$body" | grep -q '^## Changelog$' || exit 1; done && echo releases-backfilled` 输出 `releases-backfilled`。
8. 发布 `v0.1.2` 验收（dispatcher，合入 `main`、CI 全绿、推 `v0.1.2` tag 且 Release 工作流成功后）：
   - `gh release view v0.1.2 -R SutraHsing/bonsai --json body --jq .body | head -1` 输出 `## Highlights`；
   - `body="$(gh release view v0.1.2 -R SutraHsing/bonsai --json body --jq .body)" && printf '%s\n' "$body" | grep -q '^## Changelog$' && ! printf '%s\n' "$body" | grep -q 'chore(task):' && echo release-v0.1.2-notes` 输出 `release-v0.1.2-notes`；
   - `gh release view v0.1.2 -R SutraHsing/bonsai --json assets --jq '.assets | length'` 输出 `7`；
   - 对 `bonsai-do`、`bonsai-do-darwin-arm64`、`bonsai-do-darwin-x64`、`bonsai-do-linux-arm64`、`bonsai-do-linux-x64`、`bonsai-do-windows-arm64`、`bonsai-do-windows-x64` 逐个 `npm view <pkg> dist-tags.latest --registry https://registry.npmjs.org` 均输出 `0.1.2`；
   - `npm view bonsai-do@0.1.2 readme --registry https://registry.npmjs.org | grep -q 'npm install --global bonsai-do' && echo npm-readme-live` 输出 `npm-readme-live`。
