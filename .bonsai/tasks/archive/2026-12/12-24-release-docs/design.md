# Design — release-docs

## 1. Release Highlights：按 tag 文件 + GoReleaser `release.header`

每个版本的 Highlights 写在 `.github/release-notes/<tag>.md`（文件内容只有一个 `## Highlights` 段，不写 changelog）。`.goreleaser.yaml` 增加：

```yaml
release:
  header: '{{ with readFile (printf ".github/release-notes/%s.md" .Tag) }}{{ . }}{{ "\n" }}{{ end }}'
```

依据（GoReleaser v2.20.7 源码）：`internal/pipe/release/body.go` 的正文模板把 `release.header` 渲染结果放在 `.ReleaseNotes`（自动 changelog）之前，格式为 `header + "\n" + ReleaseNotes`；`internal/tmpl/tmpl.go` 的 `New` 提供 `.Tag`，`readFile` 是标准模板函数，文件不存在时返回空字符串，`mustReadFile` 会 `strings.TrimSpace` 掉文件首尾空白。模板在文件存在时用 `{{ "\n" }}` 补一个换行，GoReleaser 再补一个换行，所以 Release 正文为 `## Highlights` 段 + 空行 + 自动 `## Changelog`；没有对应文件时 `with` 不输出，正文直接从 `## Changelog` 开始，无前导空行、不会失败。作者无需改 YAML，只需在打 tag 前把该版本 Highlights 文件提交到 `main`，内容随代码评审、可追溯到 tag。`release.header` 模板失败（如语法错）会让 GoReleaser 在创建 Release 前失败，npm 发布步骤不会执行，属安全失败。

被否决的方案：

- **GoReleaser `release.draft: true` + 人工在 GitHub UI 补总结再发布**：每个 tag 都要手工点一次，且 npm 步骤仍会自动发布，GitHub Release 与 npm 版本进度可能脱节；回填历史 Release 也仍要手工编辑。
- **Release 工作流在 GoReleaser 之后加一步 `gh release edit` 拼接 body**：需要新脚本/步骤拉取原正文、拼接临时文件，功能与 `release.header` 重复；工作流只在 GitHub Actions 里可测。
- **单一 `CHANGELOG.md` 的 Unreleased 段**：发布时要抽取小节并重置文件，需额外脚本；分 tag 文件更直接。
- **用 git log 或模型生成总结**：不是人工总结，偏离需求。

自动 changelog 噪音：`changelog.filters.exclude` 加 `'^chore\(task\):'`，过滤每次任务归档提交 `chore(task): archive ...`；其余提交与 SHA 格式保持不变（不在本任务范围）。`v0.1.0`/`v0.1.1` 已生成的正文不重写，只用 `gh release edit` 把对应 Highlights 插到原正文之前，保留原有 changelog。

## 2. npm README：单独面向 npm 用户，不复用根 README

根 `README.md` 含相对链接（`LICENSE`、`THIRD_PARTY_LICENSES.md`），在 npm 页面会失效；还包含 Workflow 图、Task artifacts 等贡献者/代理流程内容，不是 npm 用户第一眼需要的信息（见 `writing-for-users`：先回答是什么、是否适合我、如何最快跑通）。因此新增 `npm/bonsai-do/README.md`：安装、快捷开始、命令概览与绝对链接；平台覆盖矩阵放在这里（该 skill 指定 release notes 或 package page 是矩阵的归处）。六个平台包只是入口包 `optionalDependencies` 拉取的内部包，不加 README。

发布路径：`npm/publish.mjs` 用 `cpSync(path.join(npmDir, ENTRY), entryDest, {recursive:true})` 复制整个 `npm/bonsai-do/`，所以 `README.md` 自动进入暂存目录；npm 也总是把包根 `README.md` 打进 tarball，`package.json` 的 `files` 无需修改。`npm/test/publish.test.mjs` 的 dry-run 用例增加断言：暂存入口包的 `README.md` 与源文件一致，防止以后复制逻辑或文件被误删。已发布的 `0.1.1` 元数据里的 README 不能改，需在合入后打 `v0.1.2` 发布新版本。

被否决的方案：

- **复用根 README**：相对链接失效、含内部工作流内容、受众不对。
- **给六个平台包各写 README**：它们不被用户直接安装，增加维护面；npm 页面空白也不影响入口包使用。
- **只加文件不补测试**：`publish.mjs` 以后若改成只复制 `files` 里的路径，README 会静默丢失；测试锁住暂存行为。

## 3. 版本与发布：`v0.1.2`，回填 `v0.1.0` / `v0.1.1`

合入 `main`、三系统 CI 绿后推 `v0.1.2` tag：Release 工作流构建六个二进制、用 `release.header` 生成带 Highlights 的 GitHub Release `v0.1.2`，并发布 7 个 npm 包 `0.1.2`（入口包 `bonsai-do@0.1.2` 首次带 README）。`.github/release-notes/v0.1.2.md` 先按本任务内容写；若打 tag 前有其他未完成任务（`12-23-workflow-polish` 等）先合入 `main`，dispatcher 在打 tag 前对照 `git log v0.1.1..HEAD --oneline` 补充它们的用户可见改动。

历史回填：`.github/release-notes/v0.1.0.md` 与 `v0.1.1.md` 随本任务合入 `main` 作为存档；dispatcher 用 `gh release edit <tag> --notes-file <合并文件>` 把文件内容插到现有正文前（先检查首行不是 `## Highlights` 防重复）。这里改的是 GitHub Release 的正文（挂在 tag 上、发布后仍可编辑的 release 记录，UI 或 `gh release edit` 均可修改），不是 git tag 本身：GoReleaser 只在创建 Release 时把自动 changelog 写入正文，之后修改正文不影响 tag 指向的提交与已上传资产；当前方案只前置 Highlights、保留原 changelog 原文，不重写历史内容。`v0.1.0` 的 Highlights 不能写 npm 安装（入口包当时未发布，`v0.1.1` 才首次发布）；`v0.1.1` 写 npm 入口包与 Windows 包名上线。

风险：`v0.1.2` 发布若因 GoReleaser 模板或 npm 发布失败，按失败步骤记录并修复后重新走发布（必要时 `v0.1.3`）；已发布 npm 版本不可覆盖。npm 新版本上架后 registry 元数据可能延迟数分钟，期间不重复发布。
