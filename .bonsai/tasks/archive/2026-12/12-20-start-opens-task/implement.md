# Implement — 建任务移到 bonsai-start

按顺序逐项完成；每项的完成判据成立才算完成。目标措辞写在条目里，逐字采用。
`cmd/` 与 `internal/task/` 不改。`<base>` 取本任务 `task.json` 的 `base`。

1. **bonsai-start 第 1 步加上建任务**：在 step 1 的第三条（`No argument, no session task` 开头）
   之后新增一条，其余不动。
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "step 1 的改写对象"}
   新增的一条：

   ```markdown
      - New work: run `bonsai task new <slug> <title>` — slug and title from the request; work that cannot yet be named, ask about first. It creates `.bonsai/tasks/{MM-DD-slug}/` with a `planning` `task.json`, prints the directory, and that new task is the session task. The command fails → say why, then fall through to the list.
   ```

   判据：`grep -n "bonsai task new" .agents/skills/bonsai-start/SKILL.md` 恰好一行，行号在 step 1
   与 step 2 之间；`grep -n "bonsai-plan" .agents/skills/bonsai-start/SKILL.md` 命中路由表；
   `git diff --numstat <base> -- .agents/skills/bonsai-start/SKILL.md` 只有 1 行新增。

2. **bonsai-plan 不再建任务**：description 换成目标措辞；首段换成目标措辞；删除 step 1
   （**Open the task.** 那一行连同其后的空行）；原 step 2–7 的编号依次改为 1–6，正文一字不动。
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "description、首段与步骤编号"}
   目标 description：

   ```yaml
   description: Planning a task: interview the user and write the task docs later phases execute. Use when the session task is in planning.
   ```

   目标首段（替换 `Phase 1 of the workflow. The task docs written here …` 整段）：

   ```markdown
   Phase 1 of the workflow, entered with the session task open in `planning` — without one, run bonsai-start first. The task docs written here are the contract the coding and review phases execute; every gap in them is a defect found late.
   ```

   判据：`grep -c "bonsai task new" .agents/skills/bonsai-plan/SKILL.md` 输出 0；
   `grep -n "^[0-9]\." .agents/skills/bonsai-plan/SKILL.md` 恰好六行，编号 1–6；
   `grep -n "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md` 命中第 6 步，且该行里
   `branch convention` 所在的第 5 步在它之前；
   `git diff -U0 <base> -- .agents/skills/bonsai-plan/SKILL.md | grep -cE '^[-+][0-9]\.'` 输出 13
   （六行只改了行首编号，加上被删的旧第 1 步）。

3. **守卫测试把规则搬到 bonsai-start**：`internal/assets/skills_test.go` 的 `taskJSONWriters`
   规则改为——四个 phase skill 各含 `bonsai task advance`（不变）；`bonsai-start` 含
   `bonsai task new`；除 `bonsai-start` 外的 `bonsai-*` skill 都不含 `bonsai task new`；
   `"status":` 字面量与 harness block 两条不变。函数注释同步改。
   {"ref": "internal/assets/skills_test.go", "reason": "taskJSONWriters 与它的夹具"}
   {"ref": "internal/assets/update_test.go#newTestSet", "reason": "fstest.MapFS 夹具的写法"}
   - `cleanSkill`：`bonsai-start` 的夹具带 `newCmd` 一行，phase skill 只带 `advanceCmd` 一行。
   - `phase skills skip the CLI`：只替换 plan 与 finish 的 `advanceCmd`，期望仍是两条。
   - `a skill hand-edits status`：`bonsai-start` 的夹具先保留 `newCmd` 行，再放手改 `"status":`
     的那行，期望仍只有 hand-edits 一条。
   - 新增反例 `start skill skips task new`（`bonsai-start` 的夹具换成不带 `newCmd` 的正文）与
     `another skill opens the task`（`bonsai-plan` 的夹具前面加上 `newCmd` 行），各期望恰好一条
     对应的问题。

   判据：`go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI -v` 全部子测试 PASS
   （含两个新反例）；`gofmt -l internal/assets/skills_test.go` 为空。

4. **README 一处措辞**：Install 一节里 `The phase skills run them for you` 改为
   `The skills run them for you`，其余不动。
   {"ref": "README.md", "reason": "Install 一节末段"}
   判据：`grep -n "The skills run them for you" README.md` 有输出；
   `git diff --numstat <base> -- README.md` 为 `1 1`。

5. **重新生成嵌入副本**：`go generate ./internal/assets`。
   {"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
   {"ref": "internal/assets/sync/main.go", "reason": "生成器：从根目录正本重建 tree/"}
   判据：
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过；第二次运行 `go generate ./internal/assets` 无 diff。

6. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Dispatcher notes（subagent 不执行）

- subagent 不运行 bonsai 命令，本任务自身的流转由 dispatcher 执行。
- 编码完成后由 dispatcher 做 dogfood（PRD 验收 11）：**先** `go install ./cmd/bonsai`，**再**在
  仓库根目录运行 `bonsai update`，预期退出码 0、输出不含 `conflict`，`ls .zcode/agents` 仍是 2 个
  文件。顺序不能反：PATH 上的二进制构建于 `66f88e1`，早于多平台支持，用它跑 `update` 会把
  `.zcode/agents/` 下两个文件当成退役文件删掉。`.bonsai/assets.json` 被 gitignore，不进提交。
- 根目录的两份 skill 同时是本仓库已安装的资产，所以第 1、2 项改完后 `bonsai update` 才能把
  安装清单刷新到新哈希。
- 本任务只有 prd.md 与 implement.md：改动小，设计落在条目 1、2 的目标措辞里。
- 编码期间的更正（dispatcher，2026-12-20）：条目 2 的 diff 计数原写 12；被删的旧第 1 步也匹配
  `^-[0-9]\.`，实测 13。判据改为 13，目标措辞不变。
- 审查（用户决定，2026-12-20）：改动是 dispatcher 逐字给出的 skill 文本加一处守卫测试，
  不派发 reviewer。代替它的是 dispatcher 自查：通读守卫测试的 diff，并在提交 `ded3ab9` 上重跑
  build、vet、test、gofmt、`go generate` 幂等，以及验收 2–4、8–10 的 grep，全部符合。

## Verification

每行末尾或下一行的注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets
a="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
go generate ./internal/assets
b="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
test "$a" = "$b" && echo idempotent   # 输出 idempotent
grep -l "bonsai task new" .agents/skills/bonsai-*/SKILL.md   # 只列出 .agents/skills/bonsai-start/SKILL.md
grep -n "bonsai task new" .agents/skills/bonsai-start/SKILL.md   # 恰好一行，在 step 1 内
grep -n "bonsai-plan" .agents/skills/bonsai-start/SKILL.md   # 命中路由表
grep -c "bonsai task new" .agents/skills/bonsai-plan/SKILL.md   # 0
grep -n "^[0-9]\." .agents/skills/bonsai-plan/SKILL.md   # 恰好六行，编号 1–6
grep -n "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md   # 命中第 6 步
grep -n "^description:" .agents/skills/bonsai-plan/SKILL.md   # Use when the session task is in planning.
git diff -U0 <base> -- .agents/skills/bonsai-plan/SKILL.md | grep -cE '^[-+][0-9]\.'   # 13
go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI -v   # 全部子测试 PASS
go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"   # 通过
grep -n "The skills run them for you" README.md   # 有输出
git diff --name-only <base> -- cmd internal/task .bonsai/tasks/archive   # 无输出
git diff --name-only <base> -- internal/assets/harness.md AGENTS.md   # 无输出
```

## Rollback

- 未提交时：`git checkout -- .agents/skills/bonsai-start/SKILL.md .agents/skills/bonsai-plan/SKILL.md README.md internal/assets/skills_test.go internal/assets/tree`。
- 已提交后：`git revert <commit>`（skill、守卫测试与嵌入副本在同一提交里，可整体回退）。
- dogfood 装上的二进制：回退后再 `go install ./cmd/bonsai` 一次即恢复；`.bonsai/assets.json`
  被 gitignore，下一次 `bonsai update` 会自行刷新。
