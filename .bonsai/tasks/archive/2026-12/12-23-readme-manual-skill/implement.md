# Implement — README / manual 规则 skill（本仓库自用，frontmatter tag 分发）与 README Install 精简

按顺序逐项完成；每项完成判据成立才算完成。任务 worktree 在 `../bonsai-worktrees/12-23-readme-manual-skill`，分支
`readme-manual-skill`，从 `main` 切出；所有代码修改与提交都在该 worktree 里，任务文档与 `bonsai` 命令留在主 checkout。
目标文本以本文件为准，契约见 design.md，验收以 prd.md 为准。

1. **Tag 助手与约定**（`internal/assets/assets.go`、`AGENTS.md`）：
   - `assets.go` 增加：

     ```go
     // DistributeTag is the SKILL.md frontmatter line that marks a skill
     // directory under .agents/skills as distributed: sync embeds it into
     // tree/, so bonsai init ships it. A skill without the line stays in this
     // repository for its own agents.
     const DistributeTag = "bonsai-distribute: true"

     // SkillDistributed reports whether a SKILL.md's frontmatter carries
     // DistributeTag. Only the block from a first --- line to the next ---
     // counts.
     func SkillDistributed(skillMD []byte) bool {
     	lines := strings.Split(string(skillMD), "\n")
     	if len(lines) == 0 || strings.TrimSuffix(lines[0], "\r") != "---" {
     		return false
     	}
     	end := -1
     	for i := 1; i < len(lines); i++ {
     		if strings.TrimSpace(lines[i]) == "---" {
     			end = i
     			break
     		}
     	}
     	if end < 0 {
     		return false
     	}
     	for _, line := range lines[1:end] {
     		if strings.TrimSpace(line) == DistributeTag {
     			return true
     		}
     	}
     	return false
     }
     ```
   - 更新 `assets.go` 包注释：说明 `.agents/skills` 下只有 `SKILL.md` frontmatter 带 `DistributeTag` 的 skill 会被
     sync 嵌入，其余留在本仓库。
   - `AGENTS.md` 的 Conventions 一节在 "Documentation lives inline..." 那条之后插入逐字一行：

     ```
     - A skill under `.agents/skills/` ships only when its `SKILL.md` frontmatter has `bonsai-distribute: true`; untagged skills stay in this repository.
     ```
   ```ref
   {"ref": "internal/assets/assets.go#SyncedDirs", "reason": "同步目录清单；tag 常量与解析函数放它旁边"}
   {"ref": "internal/assets/frontmatter_test.go#frontmatterFileProblems", "reason": "新 frontmatter 行必须仍在通用 YAML 子集内"}
   ```
   判据：`gofmt -l internal/assets/assets.go` 无输出；`go test ./internal/assets -run 'TestShippedFrontmatterUniversalYAML' -count=1` 通过；
   `grep -c 'bonsai-distribute: true' AGENTS.md` 输出 1（PRD 验收 5）；PRD 验收 3 的 tag 计数在 4 完成后成立。

2. **sync 跳过未打 tag 的 skill**（`internal/assets/sync/main.go`）：
   - `SyncedDirs` 的 `WalkDir` 回调先算 `rel`，再加：若 `d.IsDir()` 且 `filepath.Dir(rel) == filepath.Join(".agents", "skills")`，
     读 `filepath.Join(path, "SKILL.md")`；读取失败或 `!assets.SkillDistributed(data)` 时 `return fs.SkipDir`；
     之后才走原有的 `!d.Type().IsRegular()` 判断与复制逻辑。
   ```ref
   {"ref": "internal/assets/sync/main.go", "reason": "go generate 的同步器"}
   {"ref": "internal/assets/assets.go#SyncedDirs", "reason": "遍历的根目录清单"}
   ```
   判据：PRD 验收 5；在 4–7 与 `go generate ./internal/assets` 后成立。

3. **同步测试与本地 skill 守卫**（`internal/assets/sync_test.go`）：
   - `TestEveryCanonicalAssetIsEmbedded`：算 `rel` 后，遇到 `.agents/skills/` 下一级目录读 `SKILL.md`，缺失或未打
     tag 则 `fs.SkipDir`；随后照旧检查其余根资产都在 `FS()` 里。
   - 新增 `TestSkillDistributed`：表驱动覆盖 design 第 1 节列出的解析边界（frontmatter 内、CRLF、首尾空白、
     只在正文、值为 false、无 frontmatter、未闭合；未闭合夹具内含 tag 行且期望 false）。
   - 新增 `TestLocalSkillsStayInRepo`：遍历根 `.agents/skills` 一级目录读 `SKILL.md`，跳过带 tag 的；对每个未打
     tag 的 skill：`frontmatterFileProblems` 返回空；`fs.Stat(FS(), ".agents/skills/"+name)` 的错误满足
     `errors.Is(err, fs.ErrNotExist)`；`.claude/skills/<name>` 是 symlink 时 `filepath.ToSlash(os.Readlink(...))`
     等于 `../../.agents/skills/<name>`，不是 symlink（Windows 无 symlink 检出）时其 trim 后内容等于同一目标，
     其他情况 `t.Error`；最后若一个未打 tag 的 skill 都没找到则 `t.Error`。
   ```ref
   {"ref": "internal/assets/sync_test.go#TestEveryCanonicalAssetIsEmbedded", "reason": "要改为跳过未打 tag 的 skill"}
   {"ref": "internal/assets/sync_test.go#TestTreeMatchesCanonicalCopies", "reason": "嵌入树与正本比对，tag 改动后仍须通过"}
   {"ref": "internal/assets/frontmatter_test.go#frontmatterFileProblems", "reason": "本地 skill 的 frontmatter 校验复用"}
   ```
   判据：PRD 验收 2 的测试命令通过（在 4–7 与 `go generate` 后）。

4. **6 个分发 skill 加 tag**：在以下文件的 frontmatter 里，`description:` 行之后、闭合 `---` 之前各插入一行
   `bonsai-distribute: true`，不改其他任何字节：
   `.agents/skills/bonsai-start/SKILL.md`、`.agents/skills/bonsai-plan/SKILL.md`、
   `.agents/skills/bonsai-code/SKILL.md`、`.agents/skills/bonsai-review/SKILL.md`、
   `.agents/skills/bonsai-finish/SKILL.md`、`.agents/skills/writing-for-agents/SKILL.md`。
   判据：PRD 验收 5 的 `grep -l '^bonsai-distribute: true$' .agents/skills/*/SKILL.md | wc -l` 输出 6。

5. **第三方声明与锁哈希**（`THIRD_PARTY_LICENSES.md`、`skills-lock.json`）：
   - `THIRD_PARTY_LICENSES.md` 第 10 行 `From https://github.com/mattpocock/skills, unmodified.` 整行替换为逐字：

     ```
     From https://github.com/mattpocock/skills, modified only by adding `bonsai-distribute: true` to the `SKILL.md` frontmatter.
     ```
   - `skills-lock.json` 中 `writing-for-agents` 的 `computedHash` 值改为
     `617d4e5467b581280af8caff89b11e49a29253532183fdb9ff970ab4bd04e1b6`，其余字节不动。
   ```ref
   {"ref": "THIRD_PARTY_LICENSES.md", "reason": "第三方来源句"}
   {"ref": "skills-lock.json", "reason": "computedHash 字段"}
   ```
   判据：PRD 验收 6（`cmp` 两条在 `go generate` 后成立）。

6. **新本地 skill `writing-for-users`**：
   - 新建 `.agents/skills/writing-for-users/SKILL.md`，逐字内容如下（**不带** `bonsai-distribute` 行）：

     ````markdown
     ---
     name: writing-for-users
     description: Writing Bonsai's user-facing docs — the README and the manual. Use when creating or editing README.md, writing a manual page, or deciding where a feature's user-facing documentation belongs.
     ---

     Reference for the documents a user reads: the README and, once it exists, the
     manual. Their criterion is the opposite of writing-for-agents'. An agent
     document is judged by whether a run gets the task right: every branch covered,
     completeness rewarded. A user document is judged by a first-time reader's
     first look: they skim, stop once they have enough, and leave. Omission is
     normal; completeness is the failure mode.

     ## README

     Answer three questions, in order:

     1. What is this?
     2. Is it for me?
     3. How do I get my first success fastest?

     Then stop. A line earns its place only through the **first-success test**:
     delete it — can a newcomer still reach first success? If yes, it is not README
     material. The supported-platform list, the tagline, the bonsai metaphor, and
     the Philosophy section pass because they answer "is it for me" and "why";
     operational detail — per-platform mechanics, flag tables, update and conflict
     semantics — fails.

     - **Default path first.** One install command, one init, one entry command.
       Alternative install methods compress to a sentence with a link; branches
       belong to the manual, not beside the default on the first screen.
     - **Promise behaviour, not mechanism.** Say what the user gets ("a hook names
       the session's task"); the files, switches, and trust prompts that make it
       happen are the tool's own job to tell through `--help`, interactive
       prompts, init output, and error text. A README passage patching over an
       awkward tool behaviour points at the tool to change.
     - **The quick start is walked.** When an install or init flow changes, run
       the README's path from zero. That walk validates it, not a read-through.

     A README change that adds lines names the first-success test each added
     passage passes.

     ## Manual

     The manual holds the operational detail the README rejects: deeper
     operations, platform differences, troubleshooting, complete flags. It
     documents usage and troubleshooting, not design truth; the codebase is the spec,
     and the manual never competes with it.

     Until the manual exists, each detail goes to its final home now — `--help`,
     prompts, error text, code comments — instead of parking in the README.
     Release matrices (packages, platforms) live in release notes or the package
     page. Each meaning written once in its final home lets the manual grow fresh
     and spares the README a second trim.
     ````
   - 在仓库根创建相对 symlink `.claude/skills/writing-for-users -> ../../.agents/skills/writing-for-users`
     （`ln -s ../../.agents/skills/writing-for-users .claude/skills/writing-for-users`），提交时把 symlink 一并纳入。
   ```ref
   {"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "对照：面向 agent 文档的写法与 frontmatter 风格"}
   {"ref": "internal/assets/init.go#linkSkills", "reason": "现有 .claude/skills symlink 的目标格式"}
   ```
   判据：PRD 验收 3、4 与 item 3 的 `TestLocalSkillsStayInRepo` 通过。

7. **精简 README 的 Install 一节**：`README.md` 把第 15–112 行（当前 `## Install` 整节，止于 `## Philosophy` 前的空行
   之前；保留第 113 行的空行分隔）替换为下面 17 行逐字内容：

   ````markdown
   ## Install

   The command is `bonsai`. Install it with Go:

   ```sh
   go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
   ```

   Or install the npm package, `npm install --global bonsai-do`, or download a
   prebuilt archive from the
   [latest release](https://github.com/SutraHsing/bonsai/releases/latest).

   Then run `bonsai init` in your project's root and choose the coding-agent
   platforms to install for — Claude Code (`claude`), OpenCode (`opencode`), Codex
   (`codex`), ZCode (`zcode`), and MiniMax Code (`mcode`).

   Restart your agent session and run `/bonsai-start`.
   ````
   顶部、Status、Philosophy、License 不动。
   ```ref
   {"ref": "README.md", "reason": "只改 Install 一节"}
   ```
   判据：PRD 验收 7 的三条命令分别输出 18、0、5。

8. **生成嵌入树、全套验证与提交**：在 worktree 运行 `go generate ./internal/assets`；确认 `git status --short`
   只出现 PRD 验收 8 的 22 个文件（其中生成文件为 6 个 tree 下的 SKILL.md 与
   `internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md`，无其他 tree 改动）；跑 Verification 与 PRD 验收 1–8，
   在返回里给出结果摘要与命令输出要点（由调度者写入主 checkout 任务目录的 `implement.md` Dispatcher notes，
   coder 不改任务文档）；提交（含生成树与
   `.claude/skills/writing-for-users` symlink，建议信息 `Add the writing-for-users skill, distribution tag and trimmed README`），
   提交后再跑一遍 `go generate` 确认无 diff。
   判据：PRD 验收 1、8 成立。

## Verification

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md
go test ./internal/assets -run 'TestSkillDistributed|TestLocalSkillsStayInRepo|TestEveryCanonicalAssetIsEmbedded|TestInitFreshProject' -count=1 -v
```

每条验收判据见 `prd.md` 的 "Acceptance criteria" 1–8，逐条按其命令与预期结果执行。

## Rollback

- 未提交：在 worktree `git checkout -- .agents README.md AGENTS.md THIRD_PARTY_LICENSES.md skills-lock.json internal`，
  删除 `.agents/skills/writing-for-users/` 与 `.claude/skills/writing-for-users`，再 `go generate ./internal/assets`
  恢复嵌入树。
- 已提交：`git revert <commit>`（生成树、symlink、锁哈希随同一提交回退）。
- 本任务不触碰 `~/.minimax/agents` 等用户级目录，无需额外清理。

## Dispatcher notes

- 会话：MCode 会话 id `mvs_9a32e68e93c249639086528ad85f3d54`，已用
  `bonsai task bind --session ... 12-23-readme-manual-skill` 绑定。
- 任务文档在主 checkout `.bonsai/tasks/12-23-readme-manual-skill/`；代码在 worktree
  `../bonsai-worktrees/12-23-readme-manual-skill`（分支 `readme-manual-skill`，从更新后的 `main` 切出）。
- 用户决策（planning 面试）：(1) skill 只给本仓库用，不随 `bonsai init` 分发；(2) 分发标记采用
  frontmatter tag `bonsai-distribute: true`（opt-in），第三方 `writing-for-agents` 也加 tag，并同步更新
  `THIRD_PARTY_LICENSES.md` 与 `skills-lock.json` 的 `computedHash`；(3) 流程线 doc review: dispatch、
  code review: dispatch。
- 落点已定：主 checkout 从已合入的 `fix/windows-ci` 切回 `main` 并快进到 `origin/main` 的 `070c601`（含 PR #1
  Windows CI 修复）；worktree 从该 `main` 切出，分支 `readme-manual-skill`。
- `.bonsai/THIRD_PARTY_LICENSES.md`（已跟踪的安装副本）不在本任务 diff；落地后由 dogfood `bonsai update`
  刷新并单独提交。
- doc review 已 dispatch（`bonsai-doc-reviewer`，只读）：5 条发现全部成立并已修订文档——(1) AC4 锚点短语跨行 →
  重排 skill 文本使 `the codebase is the spec` 在同一行；(2) README 替换范围明确为第 15–112 行、保留第 113 行
  空行（awk 计数 18）；(3) `SkillDistributed` 改为先找闭合 `---`、找不到即 false，未闭合夹具含 tag 行且期望
  false；(4) `TestLocalSkillsStayInRepo` 的链接检查兼容 Windows（`filepath.ToSlash`；非 symlink 检出时接受内容为
  同一目标的普通文件），`fs.ErrNotExist` 改为 `errors.Is`；(5) AGENTS.md 行补 `grep -c` 判据，item 8 的结果由 coder
  在返回里给出、调度者写 Dispatcher notes。修订后已重读全文并模拟 AC4（6 个锚点）与 AC7（18 / 0 / 5）。
- 编码：`bonsai-coder` 完成 checklist 1–8，在 worktree 提交 `6418cf2 Add the writing-for-users skill, distribution
  tag and trimmed README`（基于 `070c601`）；diff 恰为 PRD 验收 8 的 22 个文件（`.claude/skills/writing-for-users`
  为 mode 120000 symlink）。Verification 全绿：`go build ./... && go vet ./... && go test -count=1 ./...` 通过、
  `gofmt -l cmd internal` 空；提交后 `go generate ./internal/assets && git diff --exit-code internal/assets/tree
  internal/assets/harness.md` 无输出；`TestLocalSkillsStayInRepo`、`TestEveryCanonicalAssetIsEmbedded`、
  `TestInitFreshProject`（仍 26 文件 / 6 链接）、`TestSkillDistributed` 均 PASS；AC 2–8 自跑通过（AC5 标签计数 6、
  AC6 声明与锁哈希一致、AC7 输出 18/0/5）。调度者抽查 commit：改动与计划一致，无越界文件。
- code review 已 dispatch（`bonsai-reviewer`，用户选择 dispatch）：无发现、未改代码；复跑 Verification 全绿
  （build/vet/test/gofmt、提交后 `go generate` 无 diff），PRD 验收 1–8 逐条通过（AC4 6 锚点、AC5 6 tag +
  AGENTS 1、AC6 声明与锁 cmp 同步、AC7 18/0/5、AC8 22 文件），新 skill 与 implement.md 逐字块字节一致；
  worktree 干净停在 `6418cf2`。
- 收尾（finishing）：worktree 干净无未提交改动；分支 `readme-manual-skill`（`6418cf2`）已快进合入 `main`，
  删除 worktree `../bonsai-worktrees/12-23-readme-manual-skill` 与分支；在 `main` 复跑
  `go build ./... && go vet ./... && go test -count=1 ./...` 全绿、`gofmt -l cmd internal` 空。
  落地 dogfood：`go install ./cmd/bonsai` 后在仓库根执行 `bonsai update --platform claude,opencode,zcode,mcode`，
  退出 0，仅刷新 `.bonsai/THIRD_PARTY_LICENSES.md`（与 `internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md` 的
  `cmp` 一致），`.claude/skills/writing-for-users` symlink 保留；tag 计数 6 个 skill、`writing-for-users` 为 0。
  用户确认后归档并提交：dogfood 刷新单独一个 commit，归档目录按 `chore(task): archive 12-23-readme-manual-skill`
  单独一个 commit。
