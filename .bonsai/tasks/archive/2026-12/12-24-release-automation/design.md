# Design — release-automation

## 1. 工具形态与边界：独立的 Go `scripts/release`

工具放在 `scripts/release/`（`package main`），用 `go run ./scripts/release` 调用，**不**放进 `cmd/`，因此不会成为安装给用户的 `bonsai` CLI 命令。仓库已有同样的先例：`internal/assets/sync/main.go` 是独立的 `package main`，由 `go run ./sync` 调用。它只使用 Go 标准库；运行期调用维护者本来就会用到的 `git`、`gh`、`npm`，不自己实现 GitHub 认证或 npm 协议。

命令行契约：

```text
go run ./scripts/release [--verify-only] <tag>
```

- 恰好一个位置参数 `tag`，格式为 `v` + 与 `npm/publish.mjs` 相同的 semver（`^v\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$`）。
- 参数/用法错误（缺 tag、多个 tag、未知 flag）与非法 tag 格式：stderr 打印用法/原因，退出码 2，不带阶段前缀，不执行任何 git/gh/npm。
- 全量模式（无 `--verify-only`）执行完整发布编排；`--verify-only` 只做发布后的只读验证，不检查本地 git 状态、不打 tag、不等待工作流。
- 成功退出码 0，最后一行 stdout 为 `verified <tag>`；任何失败非零退出，stderr 以阶段前缀开头：`preflight:`、`ci:`、`tag:`、`workflow:`、`release:`、`npm:`、`install:`。
- 所有 `npm` 命令显式加 `--registry https://registry.npmjs.org`，不依赖本机 npm 配置（开发机默认 registry 可能是只读的 npmmirror 镜像）。
- 工具不读取、不打印、不传递任何 token：GitHub 认证由 `gh` 自己的登录态负责，npm 发布仍由 CI 的 `NPM_TOKEN` 完成；本地只做公开 npm registry 查询与安装。

可测试性契约：外部命令执行、睡眠/时钟与输出写入都经注入（如 `deps` 结构里的 runner、sleep、clock、stdout/stderr），业务函数不直接调用 `os/exec` 与 `time.Sleep`；测试用 fake runner 与瞬时空睡/假时钟，`go test ./...` 离线、秒级完成，不接触真实 GitHub/npm/git。`main` 只负责解析命令行、组装真实 deps、把错误写到 stderr 并设置退出码。

## 2. 全量发布流程

### preflight（不改动任何东西）

1. 当前分支为 `main`；`git status --porcelain --untracked-files=no` 为空（只禁止已跟踪文件的暂存/未暂存改动；其他未完成任务目录是未跟踪文件，允许存在）。
2. `git fetch origin` 后，`HEAD` 与 `origin/main` 指向同一提交（待发布提交已经推到远端）。
3. notes 文件确实提交在 `HEAD`：读取 `git show HEAD:.github/release-notes/<tag>.md`，内容非空（`TrimSpace`）且首行等于 `## Highlights`。用 `git show` 而不是读工作区文件，避免未提交的 notes 被漏进 tag。
4. tag `<tag>` 在本地（`refs/tags/<tag>`）与远端（`git ls-remote --tags origin refs/tags/<tag>`）都不存在。

全部通过才进入下一步；任一不满足立即失败，不执行任何写操作。

### ci：等待 HEAD 的 CI 成功

用 `gh run list --workflow ci.yml --commit <HEAD> --limit 1 --json databaseId,status,conclusion,headSha,url` 查找该提交的 CI 运行；若运行还未出现在列表里，或 `status` 不是 `completed`，按间隔轮询（默认 10 秒，最长 30 分钟）。`conclusion` 不是 `success`（失败/取消/超时）时立即失败并带运行 URL；成功才继续。轮询只用于等待，不是失败后的重试。

### tag：创建并推送 annotated tag

`git tag -a <tag> -m <tag>`，随后 `git push origin <tag>`。推送失败即 `tag:` 失败，工具不删本地 tag、不重试、不强推；报告里说明本地/远端 tag 状态，交给人判断。推送成功之后任何失败，错误信息都要带上已推的 tag 与已知的 Release 运行 URL，提醒该版本已不可复用。

### workflow：等待该 tag 的 Release 工作流成功

轮询 `gh run list --workflow release.yml --limit 20 --json databaseId,status,conclusion,headSha,headBranch,url`，取 `headBranch == <tag>` 且 `headSha == <HEAD>` 的运行（tag push 触发的运行在 GitHub 上 `headBranch` 是 tag 名，已用 v0.1.2 的运行核实）；未出现或未完成时按 10 秒轮询，最长 15 分钟。`conclusion` 非 `success` 时失败并输出运行 URL，不重新推送 tag。

### 验证（全量模式与 `--verify-only` 共用）

详见第 3 节。全量模式在 `workflow` 成功后自动执行；`--verify-only` 直接进入这一步。

## 3. 验证逻辑（共享）

按顺序执行，任一失败即失败：

1. **GitHub Release**：`gh release view <tag> --json body,assets,isDraft,url`。
   - 非 draft；
   - `body` 按行切分并去掉开头空行后，首个非空行经 `TrimSpace` 等于 `## Highlights`；
   - 存在一行经 `TrimSpace` 后等于 `## Changelog`；
   - 没有任何行包含 `chore(task):`；
   - 资产恰好 7 个，且其中一个名称是 `checksums.txt`。
2. **npm 包**：包集合固定为入口包 `bonsai-do` 与六个平台包 `bonsai-do-darwin-arm64`、`bonsai-do-darwin-x64`、`bonsai-do-linux-arm64`、`bonsai-do-linux-x64`、`bonsai-do-windows-arm64`、`bonsai-do-windows-x64`。
   - 对每个包执行 `npm view <pkg> dist-tags.latest --registry https://registry.npmjs.org`，输出去掉首尾空白后必须等于去掉 `v` 的版本；
   - `npm view bonsai-do@<version> readme --registry https://registry.npmjs.org` 输出必须包含 `npm install --global bonsai-do`；
   - registry 传播可能延迟：以上两项合在一起轮询，任一未就绪（包括 `npm view` 报错）都按 10 秒重试，总等待上限 5 分钟；超时失败信息要列出仍未就绪的包/README，而不是只说超时。
3. **安装验证**：在临时目录执行 `npm install --prefix <tmp> bonsai-do@<version> --registry https://registry.npmjs.org`，运行 `<tmp>/node_modules/.bin/bonsai`（Windows 上为 `bonsai.cmd`）的 `--version`，去掉首尾空白后必须等于 `bonsai <tag>`（如 `bonsai v0.1.2`）；结束后清理临时目录。

默认等待时间/间隔以常量集中定义；测试通过注入 sleep/clock 驱动超时与重试，不需要真实等待。成功时输出最终行 `verified <tag>`。

## 4. Release 工作流预检

`.github/workflows/release.yml` 在 `actions/checkout` 之后、GoReleaser 步骤之前增加名为 `Check release highlights` 的步骤（完整 YAML 见 implement.md）。它检查 `.github/release-notes/$GITHUB_REF_NAME.md` 存在（非空）且首行精确为 `## Highlights`，否则以 `::error::` 输出并退出 1。因为排在 GoReleaser 与 npm 发布之前，失败时既不创建 GitHub Release，也不发布 npm 包。这是防止“忘记写 Highlights 却静默发布成功”的硬闸门；工具侧 preflight 也做同样检查，用于在打 tag 前更早失败。

## 5. Repo-local 发版 skill

`.agents/skills/bonsai-release/SKILL.md` 不加 `bonsai-distribute: true`。按 `internal/assets` 的规则，sync 会跳过没有该 tag 的 skill，所以它不进入 `internal/assets/tree`、不随 `bonsai init` 分发，嵌入资产仍为 26 个文件；它是给本仓库维护者/agent 看的 repo-local skill。按现有约定与 `TestLocalSkillsStayInRepo` 的要求，`.claude/skills/bonsai-release` 还要有指向 `../../.agents/skills/bonsai-release` 的相对符号链接（tracked symlink），这样本仓库 Claude Code 也能发现它，否则 `go test ./...` 会失败。

内容原则（完整原文见 implement.md 第 3 项）：

- **Goal-driven**：先写目标——发布 `vX.Y.Z`，让 GitHub Release 与 7 个 npm 包对用户可用且可验证，同时不破坏任何旧版本。
- **只写无法自动化的部分**：是否发版、版本号、Highlights 的内容与确认是人决定的；agent 可以起草 Highlights，但必须由维护者确认。其余机械步骤由 `scripts/release` 自动完成，skill 只用一句话指向它，不写 `git`/`gh`/`npm` 的具体命令、参数或循环。
- **不变量**：已推的 tag 与已发布的 npm 版本不可变，不重打/删除/复用 tag、不重复发布同一版本，出错发新版本；GitHub Release 正文可事后修正/回填但不改 tag，npm 已发布元数据/README 不可改；失败时停在失败阶段、看工具给出的 tag 与运行 URL，不盲目重试；仅在等待 CI/工作流/registry 传播时等待是正常的；凭据不进聊天、命令或历史。
- **完成标准**：工具报告 `verified <tag>`（GitHub Release 7 个资产、Highlights 开头、过滤后的 Changelog；7 个 npm 包 `latest` 指向新版本、README 可读、安装后 `bonsai --version` 正确）；没到这个结论就不能说已发布。

Frontmatter 遵守现有 shipped/agent 文档的 plain-scalar 约束：`description` 单行、值里没有 `: ` 或 ` #`、不以 YAML 指示符开头。

## 6. CI 格式检查

`.github/workflows/ci.yml` 的 Linux `gofmt` 步骤改为 `test -z "$(gofmt -l cmd internal scripts)"`，让新目录里的 Go 代码也受格式检查；`go vet ./...`、`go build ./...`、`go test -count=1 ./...` 自动覆盖新包。本地 Verification 使用同一命令。

## 7. 被否决的方案

- **Node/JS 脚本**：维护者明确不熟悉 JS/TS，且现有 `npm/publish.mjs` 只需继续在 CI 的 Node 环境里负责 npm 打包发布；发布编排改用仓库主语言 Go 更易维护、能写单测，也不需要新增运行时依赖。
- **Shell 脚本**：更短且直接调用 CLI，但重试、超时、JSON 解析、阶段化错误处理和假命令单测都更脆弱，macOS 自带 bash 3.2 还有兼容陷阱；对一个会推 tag/触发发布的工具，可测性比行数更重要。
- **新增 `bonsai release` CLI 子命令**：会把维护者工具暴露成用户命令，扩大 CLI 表面并进入分发物；仓库已有 `go run ./scripts/...` 的独立 `package main` 先例。
- **`workflow_dispatch` 一键发布工作流**：会改写现有 tag 触发链，且工作流用 `GITHUB_TOKEN` 创建的 tag 默认不再触发其他工作流，需要 PAT 或重构整个发布 job；本地 Go 工具复用现有 tag 触发流程，仍保留工作流内预检。
- **在 Go 里直接实现 GitHub/npm HTTP 客户端**：要自己处理认证、分页、token 读取与错误格式，代码量与泄密面都更大；调用 `gh`/`npm` 既复用现有认证，又能被 fake runner 完整测试。
- **自动决定版本号/自动生成 Highlights/自动重试失败发布**：前者是人的判断，后者会掩盖不可逆错误或撞上已发布版本；工具只做被请求的发布与验证，失败就停下报告。
