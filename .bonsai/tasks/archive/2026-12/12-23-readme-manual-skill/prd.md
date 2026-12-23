Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — README / manual 规则 skill（本仓库自用，frontmatter tag 分发）与 README Install 精简

## Goal

把上一轮讨论定下的 README 与 manual 维护规则写成一个**只给本仓库用**的 agent skill；skill 是否嵌入分发由
frontmatter tag 决定；并按第 2 条（删行判据）精简 `README.md` 的 Install 一节。

1. **分发标记（本任务确立的约定）**：`.agents/skills/<name>/SKILL.md` 的 frontmatter 带一行
   `bonsai-distribute: true` 的 skill，才会在 `go generate ./internal/assets` 时被嵌入
   `internal/assets/tree/`、随 `bonsai init` / `bonsai update` 分发；没带这一行的 skill 目录整目录跳过，
   留在仓库里只供本仓库 agent 使用。默认不嵌入（opt-in）。
2. **新 skill `writing-for-users`**（`.agents/skills/writing-for-users/SKILL.md`，**不带** tag）：
   - 面向用户的文档与 `writing-for-agents` 的面向 agent 文档判据相反：受阅读行为（扫读、够了就停）
     支配，允许且应当省略，完备是失败模式。README 可以保留 why（tagline、bonsai 隐喻、Philosophy）。
   - README 按顺序回答三个问题：这是什么 / 适不适合我 / 怎样最快拿到第一次成功（first success）。
   - **first-success test**：删掉这一行，全新用户还能不能拿到第一次成功？能则不属于 README。平台列表、
     Philosophy 算"适不适合我 / 为什么"而通过；平台机制、flag 表、update 与冲突语义等操作细节不通过。
   - **默认路径优先**：一条安装命令、一次 init、一个入口命令；其他安装方式压成一句带链接的话；分支归 manual。
   - **承诺行为，不写机制**：README 说用户得到什么；文件、开关、信任提示由工具自己说（`--help`、交互
     提示、init 输出、报错）。README 替工具的别扭补丁，说明该改工具。
   - **quick start 靠走通验证**：安装或 init 流程改动后从零按 README 走一遍。
   - **增行要说清**：只增不减的 README 改动，要为每段新增内容说明它通过 first-success test。
   - **manual 的位置**：承载 README 拒绝的操作细节、平台差异、排障、完整 flag；只写用法与排障，不写设计
     真相（the codebase is the spec），不与哲学冲突。manual 出现之前，细节现在就落到最终的家
     （`--help`、提示、报错、代码注释；发布矩阵进 release notes 或包页），不在 README 寄存；一次写对，
     manual 从零长出，README 无需二次删减。
3. **现有 6 个分发 skill 补 tag**：5 个 `bonsai-*` skill 加上第三方 `writing-for-agents`（用户决定也给
   它加 tag），并同步：
   - `THIRD_PARTY_LICENSES.md` 把 "unmodified" 一句改为说明 Bonsai 在 `SKILL.md` frontmatter 加了一行
     `bonsai-distribute: true`；`go generate` 顺带把根声明同步为
     `internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md`；
   - `skills-lock.json` 的 `writing-for-agents.computedHash` 由
     `e79a2476b2417b228922453478d9505a6b9af19f3a412e560728ce62ed3555ca` 更新为
     `617d4e5467b581280af8caff89b11e49a29253532183fdb9ff970ab4bd04e1b6`（已用本机 skills CLI 1.8.1
     的目录哈希算法核对：原值复算相等，新值对应加 tag 后的目录）。
   分发集合不变：manifest 仍 26 个文件、6 个 skill；其中 6 个 shipped SKILL.md 与第三方声明嵌入副本内容更新。
4. **只给本仓库用的衔接**：`writing-for-users` 沿用现有发现布局——提交
   `.claude/skills/writing-for-users` → `../../.agents/skills/writing-for-users` 的 symlink，让本仓库
   Claude Code 也能发现它（`bonsai init` 只给嵌入的 6 个建链，这条链随仓库提交）。`AGENTS.md` 的
   Conventions 补一条约定说明 tag 规则。新增守卫测试 `TestLocalSkillsStayInRepo` 钉住：未打 tag 的 skill
   有合法 frontmatter、不在嵌入树、symlink 指向正确，且至少存在一个未打 tag 的本仓库 skill。
5. **精简 `README.md` 的 Install 一节**（现为第 15–113 行，约 99 行）：只保留
   - 一句安装命令：`go install github.com/SutraHsing/bonsai/cmd/bonsai@latest`（一个代码块）；
   - 另外两种安装方式压成一句带链接：npm `bonsai-do`、[latest release] 预编译包；
   - `bonsai init` 在项目根运行并选择平台（列出 claude / opencode / codex / zcode / mcode 五个平台）；
   - 结尾 `Restart your agent session and run /bonsai-start.`。
   删去：六平台 npm 表与平台/版本说明、`--platform` 四个示例与 flag 说明、init 写入细节、四个平台的
   hook 注册/信任/关闭机制、MCode custom agents 整段、manifest 提交与 `bonsai update` 语义、
   `bonsai task` 子命令罗列。其他章节（顶部、Status、Philosophy、License）不动。

## Non-goals

- 不创建 manual 文档本身；不为被删的细节新建存放文件或占位（手册尚不存在；必要信息已由 `--help` 与
  init 输出自述，`init --help` 列出平台 ID 与 `--platform`）。
- 不改 `init` / `update` / CLI / hook / 平台逻辑；不改分发格式（只有 frontmatter 这一行 tag）。
- 不改 `writing-for-agents` 的正文或其他 frontmatter、不动 `SKILL-MECHANICS.md` 与 `agents/openai.yaml`；
  不动 `skills-lock.json` 除 `computedHash` 外的字段；不加新的 license 声明。
- 不改现有 `bonsai-*` skill 与 agent 的文案（只加一行 tag）；不改 `README.md` 其他章节。
- 不改变受控资产集合（26 文件 / 6 skill）与现有 dogfood 安装的 platforms/hooks。

```ref
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "同步目录清单；tag 解析与 `bonsai-distribute` 约定放这里"}
{"ref": "internal/assets/sync/main.go", "reason": "go generate 遍历根资产生成 tree/ 的逻辑，要按 tag 跳过 skill 目录"}
{"ref": "internal/assets/sync_test.go#TestEveryCanonicalAssetIsEmbedded", "reason": "根资产必须全部嵌入的守卫，要跳过未打 tag 的 skill"}
{"ref": "internal/assets/init.go#linkSkills", "reason": ".claude/skills 链接按嵌入 skill 建立；本地 skill 的链随仓库提交"}
{"ref": "internal/assets/frontmatter_test.go#frontmatterFileProblems", "reason": "可复用于本地 skill 的 frontmatter 校验"}
{"ref": "THIRD_PARTY_LICENSES.md", "reason": "第三方 unmodified 说明需随 tag 更新"}
{"ref": "skills-lock.json", "reason": "writing-for-agents 的 computedHash 需更新"}
{"ref": "README.md", "reason": "待精简的 Install 一节"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "第三方 skill 正本，只加一行 tag"}
```

## Acceptance criteria

命令在任务 worktree 根目录运行；改动范围相对 `git merge-base main HEAD`。

1. 全套验证通过：`go build ./... && go vet ./... && go test -count=1 ./...` 成功，`test -z "$(gofmt -l cmd internal)"`
   成功；提交生成树后 `go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md`
   无输出；`go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestInitFreshProject' -count=1`
   输出 `ok`。
2. 守卫测试与不分发：`go test ./internal/assets -run 'TestLocalSkillsStayInRepo|TestEveryCanonicalAssetIsEmbedded|TestInitFreshProject' -count=1 -v`
   输出包含 `--- PASS: TestLocalSkillsStayInRepo`、`--- PASS: TestEveryCanonicalAssetIsEmbedded`、
   `--- PASS: TestInitFreshProject` 并以 `ok` 结束；`TestInitFreshProject` 仍断言 manifest 26 个文件、
   6 个 skill 链接。
3. 本地 skill 形态与链接：
   `test -f .agents/skills/writing-for-users/SKILL.md && test "$(readlink .claude/skills/writing-for-users)" = ../../.agents/skills/writing-for-users && test "$(grep -c '^bonsai-distribute: true$' .agents/skills/writing-for-users/SKILL.md)" = 0 && echo local-skill-linked`
   输出 `local-skill-linked`；`head -1 .agents/skills/writing-for-users/SKILL.md` 输出 `---`；
   `grep -c '^name: writing-for-users$' .agents/skills/writing-for-users/SKILL.md` 输出 `1`。
4. 规则内容齐全：
   `grep -o -e 'first-success test' -e 'Default path first' -e 'Promise behaviour, not mechanism' -e 'The quick start is walked' -e 'the codebase is the spec' -e 'Until the manual exists' .agents/skills/writing-for-users/SKILL.md | sort -u | wc -l`
   输出 `6`。
5. Tag 覆盖与嵌入树：`grep -l '^bonsai-distribute: true$' .agents/skills/*/SKILL.md | wc -l` 输出 `6`；
   `grep -c 'bonsai-distribute: true' AGENTS.md` 输出 `1`；
   `ls internal/assets/tree/.agents/skills` 输出恰好六行，依次为 `bonsai-code`、`bonsai-finish`、
   `bonsai-plan`、`bonsai-review`、`bonsai-start`、`writing-for-agents`；
   `test ! -e internal/assets/tree/.agents/skills/writing-for-users && echo no-local-skill-in-tree`
   输出 `no-local-skill-in-tree`。
6. 第三方声明与锁哈希：`grep -c 'bonsai-distribute: true' THIRD_PARTY_LICENSES.md` 输出 `1`；
   `grep -c ', unmodified\.' THIRD_PARTY_LICENSES.md` 输出 `0`；
   `grep -c '617d4e5467b581280af8caff89b11e49a29253532183fdb9ff970ab4bd04e1b6' skills-lock.json` 输出 `1`；
   `cmp THIRD_PARTY_LICENSES.md internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md && cmp .agents/skills/writing-for-agents/SKILL.md internal/assets/tree/.agents/skills/writing-for-agents/SKILL.md && echo third-party-in-sync`
   输出 `third-party-in-sync`。
7. README Install 精简：
   `awk '/^## Install/{f=1} /^## Philosophy/{f=0} f' README.md | wc -l` 输出 `18`；
   `awk '/^## Install/{f=1} /^## Philosophy/{f=0} f' README.md | grep -Ec 'settings\.json|hooks\.json|config\.json|plugins/bonsai\.js|assets\.json|--force|bonsai task|--platform|^\||trust'`
   输出 `0`；
   `awk '/^## Install/{f=1} /^## Philosophy/{f=0} f' README.md | grep -Ec 'go install github\.com/SutraHsing/bonsai/cmd/bonsai@latest|npm install --global bonsai-do|releases/latest|bonsai init|/bonsai-start'`
   输出 `5`。
8. 改动范围只有这 22 个文件：
   `{ git diff --name-only "$(git merge-base main HEAD)"; git ls-files --others --exclude-standard; } | LC_ALL=C sort`
   输出恰好是
   ```
   .agents/skills/bonsai-code/SKILL.md
   .agents/skills/bonsai-finish/SKILL.md
   .agents/skills/bonsai-plan/SKILL.md
   .agents/skills/bonsai-review/SKILL.md
   .agents/skills/bonsai-start/SKILL.md
   .agents/skills/writing-for-agents/SKILL.md
   .agents/skills/writing-for-users/SKILL.md
   .claude/skills/writing-for-users
   AGENTS.md
   README.md
   THIRD_PARTY_LICENSES.md
   internal/assets/assets.go
   internal/assets/sync/main.go
   internal/assets/sync_test.go
   internal/assets/tree/.agents/skills/bonsai-code/SKILL.md
   internal/assets/tree/.agents/skills/bonsai-finish/SKILL.md
   internal/assets/tree/.agents/skills/bonsai-plan/SKILL.md
   internal/assets/tree/.agents/skills/bonsai-review/SKILL.md
   internal/assets/tree/.agents/skills/bonsai-start/SKILL.md
   internal/assets/tree/.agents/skills/writing-for-agents/SKILL.md
   internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md
   skills-lock.json
   ```
