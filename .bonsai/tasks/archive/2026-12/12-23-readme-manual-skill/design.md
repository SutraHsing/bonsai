# Design — README / manual 规则 skill（本仓库自用，frontmatter tag 分发）与 README Install 精简

## 1. 分发约定：frontmatter tag

`.agents/skills/<name>/SKILL.md` 的 frontmatter 出现一行 `bonsai-distribute: true`，该 skill 目录才随包分发；
没有这一行的 skill 目录默认只留在本仓库，供本仓库的 agent 使用。

- 解析（`internal/assets/assets.go`）：`DistributeTag = "bonsai-distribute: true"`；
  `SkillDistributed(skillMD []byte) bool` 只看 frontmatter 块——首行 `---` 到下一个 `---`。先找闭合行；
  找不到闭合 `---` 为假（即使块内已出现 tag 行）。块内任意一行去掉首尾空白后等于 `DistributeTag` 即真；
  正文里的同名行不算；首行不是 `---` 为假。
- 生成（`internal/assets/sync/main.go`）：遍历 `SyncedDirs` 时，遇到 `.agents/skills/` 的一级子目录就读它的
  `SKILL.md`：文件缺失或 `SkillDistributed` 为假 → `fs.SkipDir` 整目录跳过（连同目录里的配套文件都不复制）；
  为真则照旧把目录内所有普通文件复制进 `tree/`。
- 守卫测试（`internal/assets/sync_test.go`）：
  - `TestEveryCanonicalAssetIsEmbedded` 的根目录遍历套用同一规则：未打 tag 的 skill 目录跳过，不再要求它
    出现在嵌入树。
  - `TestLocalSkillsStayInRepo` 遍历根 `.agents/skills/*` 的一级目录：未打 tag 的 skill 必须有合法
    frontmatter（复用 `frontmatterFileProblems`）、不在 `FS()` 中（`fs.Stat` 返回的错误满足
    `errors.Is(err, fs.ErrNotExist)`）、`.claude/skills/<name>` 指回 `../../.agents/skills/<name>`（symlink
    目标经 `filepath.ToSlash` 后比较；Windows 无 symlink 检出时接受内容为同一目标的普通文件）；未打 tag 的
    skill 至少有一个，否则测试失败。
  - `TestSkillDistributed` 表驱动覆盖解析边界：frontmatter 内 tag、CRLF、带首尾空白、只在正文、
    `bonsai-distribute: false`、无 frontmatter、frontmatter 未闭合（含 tag 行，期望 false）。
- 约定写进 `AGENTS.md` 的 Conventions 一节（在 harness marker 之前，不进嵌入的 `harness.md`）。

## 2. 分发集合与第三方 `writing-for-agents`

- 分发集合保持 26 个文件、6 个 skill：5 个 `bonsai-*` + `writing-for-agents` 的 `SKILL.md` frontmatter
  都在 `description:` 行之后、闭合 `---` 之前补一行 `bonsai-distribute: true`。
- 第三方 skill 加 tag 是修改了第三方文件：`THIRD_PARTY_LICENSES.md` 的来源句改为逐字一行（implement.md 第 5 项）；
  `go generate` 同步嵌入副本 `internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md`。
- `skills-lock.json` 的 `writing-for-agents.computedHash` 更新为
  `617d4e5467b581280af8caff89b11e49a29253532183fdb9ff970ab4bd04e1b6`。
  算法依据（本机 skills CLI 1.8.1，`~/.npm/_npx/ac0ed6aa23b37c1e/node_modules/skills`）：
  `computeSkillFolderHash` 收集目录内文件（排除 `metadata.json` 与 `.git` / `__pycache__` / `__pypackages__`
  目录；文本行尾 CRLF 归一为 LF），按 path 字节序排序，逐个 update `path`、`\0`、内容字节长度
  的十进制字符串、`\0`、内容，取 sha256。用该算法复算未改动的目录得到原值
  `e79a2476b2417b228922453478d9505a6b9af19f3a412e560728ce62ed3555ca`（与锁一致），只加一行 tag 后得到新值。
- 不改 `writing-for-agents` 的正文、`SKILL-MECHANICS.md`、`agents/openai.yaml`；不改锁文件其他字段。

## 3. 本仓库自用 skill 的可见性

- `.agents/skills/writing-for-users/SKILL.md` 不带 tag → 不进 `tree/`、不进 manifest，`bonsai init` /
  `bonsai update` 不安装也不建链。
- 本仓库的 Claude Code 通过 `.claude/skills/writing-for-users` symlink 发现它；`init.linkSkills` 只按 `FS()`
  里的嵌入 skill 建链，所以这条链作为仓库文件提交。MCode 等直接读 `.agents/skills` 的 harness 直接可见。
- 现有 shipped skill 的 `.claude/skills` 链接不动。
- `.bonsai/THIRD_PARTY_LICENSES.md` 是本仓库的已安装副本（git 跟踪），不在本任务改动范围：落地后按既有流程由
  dogfood `bonsai update` 刷新并单独提交（与 LICENSE 安装副本同一处理）。

## 4. 被否决的方案

- **`.repo-local` 旁标记（opt-out）**：默认分发，漏放标记就会把本地 skill 带出去；用户选择默认不嵌入的
  opt-in，且标记写在 skill 文件自身。
- **Go 里维护本地 skill 名单**：约定与 skill 文件分离，新增/删除要改两处。
- **本地 skill 放独立目录再 symlink 进 `.agents/skills`**：各 harness 对目录内 symlink 的发现行为不一致，
  偏离现有布局。
- **YAML 注释作标记**：要放宽现有 frontmatter 守卫（它只接受 `key: value` 行），显式键值更直白。

## 5. README Install 精简边界

- 判据是 first-success test（见新 skill 与 PRD Goal 第 5 点）：只留 Go 安装代码块、npm/预编译一句话、
  `bonsai init` + 平台清单、`/bonsai-start`。逐字新文本在 implement.md 第 7 项。
- 删掉内容的最终归属：`init --help` 与 init 交互输出已自述平台 ID、`--platform`、hook 信任/开关提示、
  MCode 用户级 agents 目录（`cmd/bonsai/main.go` 的 usage 与 HookNotes/信任行）；其余操作细节与发布矩阵
  留给未来的 manual、release notes 与包页。
