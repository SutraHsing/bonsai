# Implement — commit 检查点与 pointer 式 dispatch

按序执行;每项后面是完成判据。全部为工作流资产编辑,不触 Go 代码。

1. **`.agents/skills/bonsai-implement/SKILL.md`**:step 1 改为 pointer 式组装
   (dispatch = 任务目录路径 + 编排说明);step 3 返回处理加入 commit 检查点
   (checklist 完成 → 提议 commit,推荐 message,确认/跳过 → 流转 reviewing;
   blocked 分支不变)。判据:文件内容含提议 commit 步骤,无 "in full" 表述。
2. **`.agents/skills/bonsai-review/SKILL.md`**:step 1 同为 pointer 式;step 3
   在「修复后复审」与「干净通过」两分支间插入 commit 提议(修复产生变更时)。
   判据:同上,且 redispatch 逻辑未被破坏。
3. **`.agents/skills/bonsai-finish/SKILL.md`**:删除分组提交计划;改为剩余变更
   收尾 commit(确认/跳过);归档步骤改为「advance finished → 移动目录 → 单个
   归档 commit(含任务文档首次入库)」。判据:无 "grouped commits" 表述,归档
   commit 描述含任务文档入库。
4. **`.claude/agents/bonsai-implement.md` 与 `.claude/agents/bonsai-check.md`**:
   dispatch 描述改为任务目录路径 + 编排说明;新增第 0 步读取协议
   (AGENTS.md → 任务文档 → ref 文件,开工前完成);返回格式加所读 ref 文件
   列表;删除 inlined 式表述。判据:两文件无 "inlined",含读取协议与返回确认。
5. **一致性核对**:AGENTS.md harness block 逐字不动(git diff 为空);三个 skill
   与两个 worker 定义间的指代互相吻合(dispatch 描述、commit 提议措辞)。
   判据:`git diff AGENTS.md` 无输出;通读五文件无相互矛盾。
6. **Verification + 自举**:Go 侧全绿;本任务自己的 dispatch(由 orchestrator
   执行)为 pointer 式,由 review 阶段核对。判据:命令输出。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal
```

## Rollback

- 全部资产:`git checkout -- .agents/ .claude/agents/ AGENTS.md`
