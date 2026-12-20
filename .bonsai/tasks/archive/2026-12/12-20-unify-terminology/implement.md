# Implement — 术语统一

按顺序逐项完成；每项的完成判据成立才算完成。

1. **重命名 task 状态常量与状态链**（`internal/task/task.go`）：
   `StatusExecuting = "executing"` → `StatusImplementing = "implementing"`，
   `next` 表的键与值同步改成 `StatusImplementing`。
   {"ref": "internal/task/task.go", "reason": "status 常量与 next 链"}
   判据：`grep -n "executing\|StatusExecuting" internal/task/task.go` 无输出。

2. **更新 task 包测试**（`internal/task/task_test.go`）：把 `StatusExecuting`
   引用改成 `StatusImplementing`，测试名与注释里的 "executing" 改为
   "implementing"（含 `gateFiles` 注释、`TestAdvanceLifecycle` 表项、
   `TestPlanningGate` 期望、`TestResolve`/`TestListSkipsArchive` 夹具）。
   {"ref": "internal/task/task_test.go", "reason": "引用旧常量的测试夹具与断言"}
   判据：`go test ./internal/task/...` 通过。

3. **改 AGENTS.md 生命周期行**：`planning → executing → reviewing → finishing → finished`
   改为 `planning → implementing → reviewing → finishing → finished`。
   判据：`grep -n "implementing" AGENTS.md` 命中该行且 `grep -n "executing" AGENTS.md` 无输出。

4. **重命名两个 subagent 文件**：`git mv .claude/agents/bonsai-code.md
   .claude/agents/bonsai-implementer.md` 并把 frontmatter `name:` 改为
   `bonsai-implementer`；`git mv .claude/agents/bonsai-check.md
   .claude/agents/bonsai-reviewer.md` 并把 `name:` 改为 `bonsai-reviewer`。
   {"ref": ".claude/agents/bonsai-code.md", "reason": "重命名为 bonsai-implementer 的源文件"}
   {"ref": ".claude/agents/bonsai-check.md", "reason": "重命名为 bonsai-reviewer 的源文件"}
   判据：新文件存在且 `name:` 正确，旧文件不存在，`grep -rn "bonsai-code\|bonsai-check" .claude/agents` 无输出。

5. **更新 4 个 phase/entry skill 文档**（`.agents/skills/` 下）：
   - `bonsai-start/SKILL.md` 路由表 `executing` → `implementing`；
   - `bonsai-plan/SKILL.md` step 6 `"status": "executing"` → `"status": "implementing"`；
   - `bonsai-implement/SKILL.md` description 的 "Executing phase" → "Implementing phase"、
     "bonsai-code subagent" → "bonsai-implementer subagent"、"Use when task status is
     executing" → `implementing`；step 2 `bonsai-code` → `bonsai-implementer`；
   - `bonsai-review/SKILL.md` description 与 step 2 的 `bonsai-check` → `bonsai-reviewer`。
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "status→skill 路由表"}
   判据：`grep -rnE "executing|bonsai-code|bonsai-check" .agents` 无输出，且新名在对应 skill 中出现。

6. **重新生成嵌入副本**：运行 `go generate ./internal/assets`，让
   `internal/assets/tree/`（新 agent 文件、去掉旧文件）与 `internal/assets/harness.md`
   与根部权威副本一致。
   {"ref": "internal/assets/assets.go", "reason": "go generate 同步约定与嵌入清单"}
   判据：再跑一次 `go generate ./internal/assets` 无任何 diff；`go test ./internal/assets -run TestSync` 通过（或整个包通过）。

7. **更新 init 测试的 agent 路径断言并新增改名升级烟测**：
   - `internal/assets/init_test.go`：清单断言路径改为
     `.claude/agents/bonsai-implementer.md`、`.claude/agents/bonsai-reviewer.md`；
   - `internal/assets/update_test.go`：新增测试，用真实嵌入集
     （`Manifest()`/`FS()`/`HarnessBlock()`）在临时目录构造旧安装——基线含旧
     `.claude/agents/bonsai-code.md`、`bonsai-check.md` 条目（旧内容哈希）及当前
     嵌入文件的基线，磁盘放入对应内容与当前 harness 块——执行 `Update` 后断言：
     旧两个文件被删除（`res.Removed` 含之）、新两个文件写入且内容等于嵌入副本、
     无冲突。测试 helper 参考同文件 `writeDisk` / `writeBaseline` / `readDisk`。
   {"ref": "internal/assets/init_test.go", "reason": "硬编码嵌入 agent 路径断言"}
   {"ref": "internal/assets/update_test.go", "reason": "既有测试 helper 与退役资产测试模式"}
   判据：`go test ./internal/assets/...` 全部通过（含新增测试）。

8. **旧术语清零与全套验证**：按 Verification 节逐条跑完并全部通过。
   判据：所有命令退出码为 0，grep 命令无输出。

## Dispatcher notes（subagent 不执行）

- 本任务自身的 `.bonsai/tasks/12-20-unify-terminology/task.json` 若仍是旧值
  `"executing"`，dispatcher 将其改为 `"implementing"`（保留 title），保证新二进制
  `bonsai task advance` 可继续推进。
- 完成后由 dispatcher 汇总、确认提交，再进入 review 阶段。

## Verification

```sh
go build ./... && go vet ./... && go test ./... && test -z "$(gofmt -l cmd internal)"
go generate ./internal/assets && test -z "$(git status --porcelain internal/assets/tree internal/assets/harness.md | grep -v '^[AMDR]')"
grep -rnE "executing|bonsai-code|bonsai-check" cmd internal .agents .claude AGENTS.md
git diff --name-only -- .bonsai/tasks/archive   # 必须为空
```

（`go generate` 幂等性：generate 后 `git diff --stat` 在复位后再跑一次应无变化；实现者可在
提交前至少跑两遍 generate 并确认第二遍无改动。）

## Rollback

- 未提交时：`git checkout -- internal .agents .claude AGENTS.md` 恢复已跟踪文件，
  `git clean -fd internal/assets/tree .claude/agents` 清掉重命名/生成产生的新未跟踪
  文件；本任务 `task.json` 的状态值改回 `executing` 即回到改动前。
- 已提交后：`git revert <commit>`（改名与内容改动在同一提交内可整体回退）。
