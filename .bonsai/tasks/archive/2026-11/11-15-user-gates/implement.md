# Implement — 阶段流转用户闸门与 dispatch 最小化

按序执行;每项后面是完成判据。全部为工作流资产编辑,不触 Go 代码。

1. **`.agents/skills/bonsai-plan/SKILL.md`**:step 2 增加停顿——prd.md 写完后呈现
   给用户、询问继续/再讨论;step 6 改为「gate 通过后向用户呈现全部 task docs,
   获得批准才设 `executing`」。判据:无 gate 过即自动 advance 的表述;两处停顿
   可 grep("present"/"approval" 类措辞)。
2. **`.agents/skills/bonsai-implement/SKILL.md`**:step 3 改为「逐项总结 → 提议
   commit(既有)→ 询问是否派 check agent → 批准才设 `reviewing`」。
   判据:存在询问用户是否进入 review 的步骤。
3. **`.agents/skills/bonsai-review/SKILL.md`**:step 3 改为「逐条呈现发现与修复 →
   用户逐条接受/拒绝,被拒项恢复 check agent 回退并重验 → 修复 commit 提议 →
   干净通过后询问是否 finish,批准才设 `finishing`」。判据:接受/拒绝与恢复
   回退的机制均有表述。
4. **`.agents/skills/bonsai-finish/SKILL.md`**:归档步骤前加用户确认。
   判据:archive 执行以 approval 为前提。
5. **`AGENTS.md` harness block**:加两行——无任务时的讨论/建任务提议行为;
   每个阶段流转以用户确认为准。判据:`git diff AGENTS.md` 恰为这两行新增。
6. **`.claude/agents/bonsai-implement.md` 与 `.claude/agents/bonsai-check.md`**:
   standing rules 增「任务目录只读、永不改 task.json(状态流转归 dispatcher)」;
   dispatch 表述收紧为「任务目录路径 + 至多一两句会话性说明;持久信息一律在
   task docs 与 AGENTS.md」。判据:两文件含只读规则与收紧后的 dispatch 表述。
7. **Verification + 自举**:Go 侧绿;本任务 planning 已示范停顿(会话内由
   review 核对)。判据:命令输出。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal
```

## Rollback

- 全部资产:`git checkout -- .agents/ .claude/agents/ AGENTS.md`
