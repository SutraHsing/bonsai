# Implement — skill 对 task.json 的写入改走 CLI

按顺序逐项完成；每项的完成判据成立才算完成。文字改动以 design.md「目标措辞」为准，逐字采用。
`cmd/` 与 `internal/task/` 不改。

1. **bonsai-plan 改走 CLI**：step 1 换成目标措辞并删掉其下的 json 代码块；step 6 换成目标
   措辞，标题改为 **Advance on approval.**，去掉复述 gate 条件的那句。step 2–5 不动。
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 1 与 step 6"}
   判据：`grep -n "bonsai task" .agents/skills/bonsai-plan/SKILL.md` 恰好两行（step 1 的
   `bonsai task new`、step 6 的 `bonsai task advance`）；`grep -c '"status":'` 输出 0；
   文件里不再有 `Gate:` 一词，也不再有条目 1 的 json 代码块。

2. **bonsai-code 与 bonsai-review 改走 CLI**：各自的 step 3 只替换句尾（见 design「目标措辞」），
   其余不动。
   {"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "step 3 句尾"}
   {"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "step 3 句尾"}
   判据：两个文件各 `grep -n "bonsai task advance"` 命中 step 3，`grep -c '"status":'` 输出 0。

3. **bonsai-finish 先 advance 再归档**：step 2 换成目标措辞，其余不动。
   {"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "step 2"}
   判据：`grep -n "bonsai task advance" .agents/skills/bonsai-finish/SKILL.md` 命中 step 2，
   且该步里 advance 先于 move 出现；`grep -c '"status":'` 输出 0。

4. **harness block 加两行**：在 `AGENTS.md` 的 lifecycle 一行（`A task's status` 开头）之后
   插入目标措辞的两行；marker 之前的内容和其余各行不动。
   {"ref": "AGENTS.md", "reason": "harness block"}
   判据：`grep -o "bonsai task" AGENTS.md | wc -l` 输出 2（两个命令同在一行），该行在
   marker 之后；`git diff 277f661 -- AGENTS.md` 只有新增的两行。

5. **重新生成嵌入副本**：`go generate ./internal/assets`。
   {"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
   判据：
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过；`grep -o "bonsai task" internal/assets/harness.md | wc -l` 输出 2。

6. **守卫测试**：新文件 `internal/assets/skills_test.go`，按 design「守卫测试」实现
   `taskJSONWriters` 与 `TestSkillsWriteTaskJSONViaCLI`，四个子测试。
   {"ref": "internal/assets/sync_test.go", "reason": "现有测试的风格"}
   {"ref": "internal/assets/update_test.go#newTestSet", "reason": "fstest.MapFS 夹具的写法"}
   判据：`go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI -v` 通过，四个子测试
   各自 PASS；`gofmt -l internal/assets/skills_test.go` 为空。

7. **README 补一段**：在 update 一段（`Commit` `.bonsai/assets.json` 开头）之后插入目标措辞的
   段落；其余不动。
   {"ref": "README.md", "reason": "Install 一节"}
   判据：`grep -n "bonsai task" README.md` 有输出；`git diff --numstat 277f661 -- README.md`
   只有新增行。

8. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Dispatcher notes（subagent 不执行）

- 本机没有安装 `bonsai`。本任务自身的流转由 dispatcher 用
  `go run ./cmd/bonsai task advance advance-via-cli` 执行。
- subagent 不运行 bonsai 命令：coder 与 reviewer 对任务目录只读。
- 编码期间的更正（dispatcher）：条目 4、5 与 Verification 里 harness block 的判据原写
  「恰好两行 / 输出 2」，但批准的措辞里两个命令同在一行。判据改为按出现次数计
  （`grep -o … | wc -l`），措辞不变。
- 审查期间的更正（用户裁决 2026-12-20）：措辞精简。AGENTS.md harness block 第二行改为
  ``When `bonsai` is missing, stop and ask the user.``；README 段落去掉 PATH 的说明。
  两者以 design.md「目标措辞」为准，由 reviewer 应用并重新验证。

## Verification

每行末尾或下一行的注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets
a="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
go generate ./internal/assets
b="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
test "$a" = "$b" && echo idempotent   # 输出 idempotent
grep -l "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md .agents/skills/bonsai-code/SKILL.md .agents/skills/bonsai-review/SKILL.md .agents/skills/bonsai-finish/SKILL.md   # 列出 4 个文件
grep -n "bonsai task new" .agents/skills/bonsai-plan/SKILL.md   # 命中 step 1
grep -rn '"status":' .agents/skills/bonsai-start .agents/skills/bonsai-plan .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish   # 无输出
grep -o "bonsai task" internal/assets/harness.md | wc -l   # 2
go test ./internal/assets -run TestSkillsWriteTaskJSONViaCLI -v   # 四个子测试 PASS
grep -n "bonsai task" README.md   # 有输出，并提到 bonsai 缺失时停下询问
git diff --name-only 277f661 -- cmd internal/task .bonsai/tasks/archive   # 无输出
git diff 277f661 -- AGENTS.md   # 仅 marker 之后新增两行
```

## Rollback

- 未提交时：`git checkout -- .agents AGENTS.md README.md internal/assets/tree internal/assets/harness.md`，
  再删掉未跟踪的 `internal/assets/skills_test.go`。
- 已提交后：`git revert <commit>`（文字改动与守卫测试在同一个提交里，可整体回退）。
