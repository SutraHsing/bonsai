# Implement — commit-message skill

1. **写 `.agents/skills/commit-messages/SKILL.md`。** 逐字采用 design.md §5.1：四行 frontmatter（`---`、`name: commit-messages`、`description: …`、`---`，**不带** `bonsai-distribute: true`）加正文。完成标准：prd.md AC 1、AC 2。

2. **写 `.agents/skills/commit-messages/references/ATOMIC-COMMITS.md`。** 逐字采用 design.md §5.2。完成标准：AC 3。

3. **写 `.agents/skills/commit-messages/references/ADOPTING.md`。** 逐字采用 design.md §5.3。完成标准：AC 3。

4. **建链接 `.claude/skills/commit-messages` → `../../.agents/skills/commit-messages`。** 与现有九条链接同形。完成标准：AC 4、AC 5。

5. **跑 Verification 一节的命令**，并逐条对照 prd.md 的 AC 1–9。完成标准：AC 5、AC 6、AC 7、AC 8、AC 9。

## Verification

- `go build ./... && go vet ./... && gofmt -l . && go test ./...` —— 全绿，`gofmt -l .` 无输出。
- `go test ./internal/assets -run 'TestLocalSkillsStayInRepo|TestShippedFrontmatterUniversalYAML|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded' -v` —— 全 PASS。
- `git status --porcelain internal/assets` —— 无输出。
- `git diff --name-only <base>` —— 只有 `.agents/skills/commit-messages/` 与 `.claude/skills/commit-messages` 两个路径下的文件。
- 逐字比对（在主检出根目录跑，worktree 路径以 `bonsai task status` 的输出为准）—— 无输出、退出码 0：

~~~sh
for s in "5.1 .agents/skills/commit-messages/SKILL.md" "5.2 .agents/skills/commit-messages/references/ATOMIC-COMMITS.md" "5.3 .agents/skills/commit-messages/references/ADOPTING.md"; do
  set -- $s
  awk -v h="### $1 " 'index($0,h)==1{f=1;next} /^### 5\./{f=0} f' .bonsai/tasks/12-26-commit-message-skill/design.md \
    | awk '/^````markdown$/{p=1;next} /^````$/{p=0} p' \
    | diff - "../bonsai-worktrees/12-26-commit-message-skill/$2"
done
~~~

- 逐条对照 prd.md 的 AC 1–9。

## Rollback

- `rm -rf .agents/skills/commit-messages .claude/skills/commit-messages` —— 三个新文件与链接都没了，仓库回到只剩任务目录的状态。
- 本任务没有碰 `internal/assets`、`AGENTS.md`、四个 phase skill、`README.md`、`docs/`、`THIRD_PARTY_LICENSES.md`、`skills-lock.json`，无需还原。

## Dispatcher notes

- **落在哪**：按 AGENTS.md 的约定，代码落在 `../bonsai-worktrees/12-26-commit-message-skill` 的 worktree，分支 `commit-message-skill`，从更新后的 main 切出；主检出留在 main，`bonsai` 命令在主检出跑。
- **主检出的无关改动**：`.zcode/agents/*.md` 三个文件有未提交修改，`.workbuddy/` 与其它任务目录未跟踪。它们不进 worktree，也不进审查范围（审查是 worktree 分支相对 base 的 diff）；不暂存、不提交、不 stash。
- **`go generate ./internal/assets` 不需要跑**：sync 按 `SkillDistributed` 跳过不带 tag 的 skill，跑它也不会把新 skill 嵌进 `tree/`；跑不跑都不该产生 `internal/assets` 的差异（AC 6）。
- **任务标题是旧的**：`task.json` 的 title 还是收窄范围前的 "ships with Bonsai"，`bonsai task` 没有改标题的命令；各阶段引用任务名一律以 prd.md 为准，不改 `task.json`。
- **本任务自己的提交消息**：仓库还没有成文约定（prd 的 non-goal），建议按新 skill 的规范写 `feat(skills): add a local commit-message skill`；用户可改。归档提交仍是 `chore(task): archive 12-26-commit-message-skill`。

### Dispatcher notes — coding 阶段补记（2026-12-26）

- **审查级别**：`self-check`（过程行）。diff 与计划完全一致——只有 `.agents/skills/commit-messages/` 下三个文件与 `.claude/skills/commit-messages` 一个 symlink；没有 Go 代码、`AGENTS.md`、phase skill 或嵌入资产的改动，没有超出计划的地方。
- **提交**：`d6d73fa`，消息 `feat(skills): add a repo-local commit-message skill`（按新 skill 自己的规范写，标题 51 字符）。
- **自查（没人读过的部分）**：
  - 提交进 git 的 blob 与 design.md §5 逐字节一致（`git show HEAD:<file>` 对 §5 抽取做 `diff`，退出 0）——AC 9 比的是工作区文件，这一项比的是提交对象。
  - 发现布局与 `writing-for-users` 先例一致（`.agents/skills/<name>/SKILL.md` + `.claude/skills/<name>` symlink）；本会话的 skill 列表里 `writing-for-users` 在列，说明不带 tag 的本地 skill 会被 MCode 发现。
  - 用新 skill 的规则回看这次提交本身：类型与作用域、祈使句、小写开头、无句号、51 字符、空行、正文写为什么、一次一个逻辑变更、未绕过 hook、未 push —— 全部满足。
- **自查发现（低，留给 review 阶段裁决）**：tier 2 的措辞 "applies when the repository states no rule" 在"仓库只对个别提交有成文规则"时显得过窄——本仓库就是这种情况（`bonsai-finish` 只写死了归档提交的消息）。建议改为 "applies to whatever those rules leave open"，step 1 的 "Settle which of the three levels applies" 改为 "Settle which level applies to this commit"，`ADOPTING.md` 首句的 "states no rule about commits" 同步改为 "the repository's rules leave these commits open"。这是对已批准逐字文本的改动（design.md §5.1、§5.3 需同步，AC 9 才会继续成立），属于需求层变更，不在 coding 阶段自行决定。

### Dispatcher notes — reviewing 阶段补记（2026-12-26）

- **自查发现的裁决**：用户选择先修措辞再收尾。design.md §5.1/§5.3 同步三处（tier 2 改为 "applies to whatever those rules leave open"，step 1 末句改为 "Settle which level applies to this commit"，`ADOPTING.md` 首句改为 "the repository's rules leave these commits open"），派 `bonsai-coder` 落地。
- **修复后的复核**：改动正好三行；AC 2 仍为 `15`，AC 9 逐字比对退出 0，`internal/assets` 干净，`go build` / `vet` / `gofmt` / `go test ./...` 全绿；AC 8 在提交后只列出四个路径。
- **修复提交**：`2b9f099`，消息 `fix(skills): scope the fallback to commits no rule covers`。分支上两个提交，历史线性，未推送。
- **归档与落地后的记录**：归档后任务目录移到 `.bonsai/tasks/archive/2026-12/`，prd.md AC 9 与本节里的任务目录路径随之失效（它们记录的是任务期间执行的命令）；落地时 worktree 会 `git rebase main`，`d6d73fa` 与 `2b9f099` 两个 SHA 会变，落地后的 SHA 以 `git log` 为准。
