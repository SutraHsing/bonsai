# Design — 阶段流转用户闸门与 dispatch 最小化

一次真实取舍(速度 vs 可控性)加一套信息归位规则,记录于此。

## 闸门:每个流转处停顿,总结 → 待审 → 同意

- 已选:全闸门。每个 phase skill 的流转点都改为「总结上轮产物 → 呈现给用户 →
  获得同意 → 流转」。理由:agent 单轮可以走出很远,方向偏离的代价远大于每次
  停顿的摩擦;用户经验表明停顿风格的可控性在长期使用中胜出。
- 已否决:仅 commit 处设闸(今天的状态)——commit 只是产物落点,不拦方向;
  事后审查(hook/事后汇报)——偏移已经发生,返工成本高。
- 被拒修复的回退机制:用户逐条拒绝 check 修复时,dispatcher 不自己动手改代码,
  而是恢复 check agent 对话(SendMessage),令其回退被拒项并重新验证——worker
  可恢复是已有事实,dispatcher 始终不碰代码。

## 信息归位:三个去处,dispatch 最空

| 信息类别 | 去处 |
|---|---|
| 每个任务恒定的约束(任务目录只读、不碰 task.json、git 归 dispatcher) | worker 定义 standing rules |
| 任务特定的持久要求 | task docs(planning 阶段写入,PRD/Non-goals/清单判据) |
| 会话性事实(如「某 AC 由 orchestrator 已确认」) | dispatch,至多一两句 |

{"ref": ".claude/agents/bonsai-implement.md", "reason": "standing rules 的另一落点;dispatch 携带内容的表述要同步收紧"}

## 任务前的讨论行为

无任务时,主 session 参与用户的想法讨论;在回答末尾适时提议「是否建个 task」,
仅在明确确认时创建,被忽视或拒绝则继续讨论。归 AGENTS.md harness block——它是
会话级行为约定,不是某个 phase 的职责。

{"ref": "AGENTS.md", "reason": "harness block 是会话级行为约定的所在地,新增两行"}
