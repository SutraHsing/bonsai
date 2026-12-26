Process: prd.md + design.md + implement.md · doc review: dispatch · code review: self-check (改动只有三份 markdown 与一个 symlink，没有可执行代码；全文在暂停处由用户读过)

# PRD — 给本仓库用的通用 commit-message skill

## Goal

在 `.agents/skills/commit-messages/` 交付一个只给本仓库用的通用 skill，覆盖写提交信息、拆分与暂存、提交、校验四件事。它吸收 Conventional Commits 1.0.0 与 GitLab、GitHub 两份官方 skill 的公认实践，并把规则优先级定为「成文规则 > 本规范 > 历史只作证据」。skill 不带分发 tag，不进入嵌入资产；本仓库的 Claude Code 通过 `.claude/skills/commit-messages` 链接发现它。

## Non-goals

- 不分发：SKILL.md 不带 `bonsai-distribute: true`，不进入 `internal/assets/tree/`，不跑 `go generate ./internal/assets`，不改 `internal/assets/init_test.go`、`internal/assets/mcode_test.go`、`cmd/bonsai/main_test.go` 里的分发集合与 manifest 文件数。
- 不改 Bonsai 自己的提交约定：`AGENTS.md` 与四个 phase skill 一行不动，不改写任何已有提交。
- 不改 `README.md`、`docs/`、`THIRD_PARTY_LICENSES.md`、`skills-lock.json`。新 skill 是本仓库原创文本，不登记第三方。
- 不引入 commitlint、git hook、Go 依赖或 CLI 改动；skill 只用 git。
- 不覆盖 push、PR、rebase、squash，以及改写已推送的提交。
- 不在 Bonsai 仓库之外另存一份副本。

## Acceptance criteria

1. `head -4 .agents/skills/commit-messages/SKILL.md` 输出四行，依次是 `---`、`name: commit-messages`、`description: …`、`---`；`grep -c '^bonsai-distribute: true$' .agents/skills/commit-messages/SKILL.md` 输出 `0`（零匹配时 `grep -c` 退出码为 1，判据是输出为 `0`）。
2. `grep -o -e 'Which rules win' -e 'Written rules in the repository' -e 'Observed history' -e 'write the answer into the repository' -e 'Never rewrite existing commits' -e '<type>(<scope>): <summary>' -e 'imperative mood' -e '72 characters' -e 'why, not what' -e 'BREAKING CHANGE' -e 'one logical change' -e '--no-verify' -e 'secrets' -e 'references/ATOMIC-COMMITS.md' -e 'references/ADOPTING.md' .agents/skills/commit-messages/SKILL.md | sort -u | wc -l` 输出 `15`。
3. `ls .agents/skills/commit-messages/references` 输出两行：`ATOMIC-COMMITS.md`、`ADOPTING.md`。
4. `readlink .claude/skills/commit-messages` 输出 `../../.agents/skills/commit-messages`。
5. `go test ./internal/assets -run 'TestLocalSkillsStayInRepo|TestShippedFrontmatterUniversalYAML|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded' -v` 全部 PASS：`TestLocalSkillsStayInRepo` 校验新 skill 的 frontmatter 合规、不在嵌入树里、`.claude/skills` 链接存在；其余三项是嵌入资产的回归护栏（改动前后都成立）。
6. `git status --porcelain internal/assets` 无输出：嵌入资产一个字节都没动。
7. `go build ./... && go vet ./... && gofmt -l . && go test ./...` 全部通过，`gofmt -l .` 无输出。
8. `git diff --name-only <base>` 只列出 `.agents/skills/commit-messages/` 与 `.claude/skills/commit-messages` 两个路径下的文件。

9. 在主检出根目录跑（worktree 路径以 `bonsai task status` 的输出为准），无输出、退出码 0 —— 三个文件与 design.md §5 的逐字文本字节一致：

~~~sh
for s in "5.1 .agents/skills/commit-messages/SKILL.md" "5.2 .agents/skills/commit-messages/references/ATOMIC-COMMITS.md" "5.3 .agents/skills/commit-messages/references/ADOPTING.md"; do
  set -- $s
  awk -v h="### $1 " 'index($0,h)==1{f=1;next} /^### 5\./{f=0} f' .bonsai/tasks/12-26-commit-message-skill/design.md \
    | awk '/^````markdown$/{p=1;next} /^````$/{p=0} p' \
    | diff - "../bonsai-worktrees/12-26-commit-message-skill/$2"
done
~~~
