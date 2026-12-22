# Implement — finishing → finished 的 advance 顺带归档任务目录

目标、边界与验收判据在 `prd.md`，选定做法、契约与逐字文本在 `design.md`。按顺序逐项完成，
每项的完成判据成立才算完成。

```ref
{"ref": "internal/task/advance.go#Store.Advance", "reason": "第 1 项的实现位置"}
{"ref": "internal/task/task_test.go#TestAdvanceLifecycle", "reason": "第 2 项要更新的现有测试"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "第 3 项的实现位置"}
{"ref": "cmd/bonsai/advance_test.go#TestAdvanceUsageText", "reason": "第 4 项要更新的现有测试"}
{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "第 5 项的改写位置"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "第 5 项后必须继续通过的守卫"}
{"ref": "README.md", "reason": "第 6 项的改写位置"}
```

1. **`internal/task/advance.go`：归档移动与失败回滚。** 按 design §1 的顺序在 `Advance` 的
   `nextStatus == StatusFinished` 分支实现：同一个 `now` 写 `finishedAt` 与月份；读原字节；
   `MkdirAll` 月份目录；`Lstat` 目的路径；`Save`；`Rename`；失败写回原字节；成功后才 `unbind`。
   错误文本按 design §3.1；进入函数时的 `t.Status` 先留一份，错误都写 `finishing -> finished`。
   更新 `Advance` 的 doc comment（design §3.1 最后一条）。其它状态的路径不动。
   判据：`go build ./... && go vet ./...` 通过；`grep -c "archive destination already exists" internal/task/advance.go`、`grep -c "creating archive directory" internal/task/advance.go`、`grep -c "checking archive destination" internal/task/advance.go` 各为 1；`grep -c "moving task directory" internal/task/advance.go` 为 2（回滚成功与回滚也失败两条错误文本）。
2. **`internal/task/task_test.go`：归档相关测试。** 按 design §3.5 改 `TestAdvanceLifecycle`
   的 finished 读取路径，新增 `TestAdvanceArchivesTask`、`TestAdvanceArchiveRefusals`、
   `TestAdvanceArchiveRenameFailureRestores`。
   判据：`go test -count=1 -run 'TestAdvance' ./internal/task -v` 全部 PASS；`go test -count=1 ./internal/task` 通过（含已有的 `TestAdvanceClearsSessionBindings`）。
3. **`cmd/bonsai/main.go`：`archived:` 行与 usage。** 按 design §3.2 在 `runAdvance` 末尾仅对
   finished 追加 `archived:` 行，新增 `archivePath` 辅助函数，改 `taskUsage` 的 `advance` 描述；
   `advanceUsage` 不变。
   判据：`go build ./cmd/bonsai` 通过；`grep -c "finished archives the task directory" cmd/bonsai/main.go` 为 1；输出行为由第 4 项测试覆盖。
4. **`cmd/bonsai/advance_test.go`：CLI 测试。** 按 design §3.5 更新 `TestAdvanceUsageText`，新增
   `TestAdvanceToFinishedArchives`、`TestAdvanceToFinishedOutputOrderWithWorktree`、
   `TestAdvanceToFinishedBare`；沿用 `gitProject`、`planTask`、`worktreeDir`、`runGit`。
   判据：`go test -count=1 -run 'TestAdvance' ./cmd/bonsai -v` 全部 PASS（覆盖 prd.md 验收 2、6 的 CLI 行为）。
5. **`bonsai-finish` 技能。** 把 `.agents/skills/bonsai-finish/SKILL.md` 第 2 步整行换成
   design §3.3 的逐字文本，然后运行 `go generate ./internal/assets`。
   判据：prd.md 验收 7 的 grep 成立；`go test ./internal/assets -run "TestSkillsWriteTaskJSONViaCLI|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded"` 通过；再次运行 `go generate ./internal/assets` 不改变 `internal/assets/tree` 下任何文件（前后各算一次 `find internal/assets/tree -type f -exec shasum {} + | sort | shasum`，值相同）。
6. **`README.md`。** 把 `bonsai task` 段落换成 design §3.4 的逐字文本。
   判据：prd.md 验收 8 的 grep 成立。
7. **全套验证。** 逐条运行下方 Verification，再逐条运行 `prd.md` 的验收标准 1–9（10 是落地后的
   dogfood）。
   判据：Verification 全部通过；验收标准 1–9 各自符合预期。

## Verification

在代码所在的 worktree 里运行：

- `go build ./... && go vet ./... && go test -count=1 ./...` 通过。
- `gofmt -l cmd internal` 无输出。
- `go generate ./internal/assets` 幂等：记下 `find internal/assets/tree -type f -exec shasum {} + | sort | shasum` 的值，再跑一次后重算，值不变（本任务改动未提交，不能拿 `git diff --exit-code` 当判据）。
- 再逐条运行 `prd.md` 的验收标准 1–9，每条确认写下时的预期结果。

## Rollback

- 第 1–4 项（代码与测试）一起 `git revert` 该提交即恢复旧的 `advance`；第 5–6 项（技能、
  README、嵌入副本）可一起或单独 revert；改了根技能后 `go generate ./internal/assets` 可重建
  嵌入副本。
- 没有改 `task.json` 结构或其它状态的行为；回滚代码不影响已经按新行为归档的目录（旧的
  `List` 本来就跳过 `archive/`）。

## Dispatcher notes（subagent 不执行）

- 本任务按 AGENTS.md Conventions 在 worktree 里做：`../bonsai-worktrees/12-21-advance-archive`，
  分支 `advance-archive`，从更新后的 `main` 切；会话与 bonsai 命令留在主 checkout。
- 仓库里还有两个未完成任务（`12-21-transcript-trail`、`12-21-write-once-rules`，都未跟踪）；
  归档提交只暂存本任务目录。
- 文档审核按流程行 dispatch `bonsai-doc-reviewer`；发现逐条判断、修文档。
- 落地后：`go install ./cmd/bonsai`，在仓库根目录 `bonsai update`（`bonsai-finish` 技能文本
  变了），再按 prd 验收 10 dogfood，结果记在这里。
- 不自动提交：`bonsai task advance` 只移动；归档提交由 dispatcher 在用户确认后做
  （`chore(task): archive 12-21-advance-archive`，只暂存归档目录）。
- 文档审核返回 8 条发现，全部成立并已修（AC7 grep 锚定到第 2 步、generate 幂等改比 tree 哈希、
  `moving task directory` grep 数改为 2、README 行号 54–60、AC1 补提交消息与身份、AC5 与
  design 的重命名失败测试补 setup 与绑定检查等）。
- 编码提交：`be33dbe Archive a task directory when advance reaches finished`（worktree
  `advance-archive`）。
- `bonsai-reviewer`：无发现、无修改，Verification 全绿；AC1 的黑盒 setup 按实际行为补了
  `mkdir -p .bonsai/tasks`（`FindRoot` 要求 `.bonsai/` 已存在，`bonsai task new` 不变）。
- 归档与落地 dogfood（2026-12-22，验收 10）：归档用 worktree 构建的新二进制
  （`go build -o /tmp/bonsai-adv-archive ./cmd/bonsai`）在仓库根目录跑
  `task advance advance-archive`：输出以
  `archived: .bonsai/tasks/archive/2026-12/12-21-advance-archive` 结尾，活动目录消失，
  归档 `task.json` 为 `finished`，`bonsai task list` 只剩其它任务。归档提交 `3acb26d`；
  期间 `12-22-mcode-hooks` 的提交也进了 main，worktree 里 `git rebase main` 无冲突重放为
  `c7e302b`，主 checkout `merge --ff-only`、删 worktree 与分支，合并后
  build/vet/test/gofmt/generate 复验通过。
- `go install ./cmd/bonsai`（main `c7e302b`）后在仓库根目录 `bonsai update`：退出 0，输出
  `AGENTS.md: harness block unchanged`、`platforms: claude, zcode`；
  `.claude/skills/bonsai-finish/SKILL.md` 已是新的第 2 步。无冲突、无卡住；下一个真实任务
  的收尾用已安装二进制走 `advance` 归档。
