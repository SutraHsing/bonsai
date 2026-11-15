# Design — commit 检查点与 pointer 式 dispatch

两项协议各有一次真实的取舍,记录于此;本任务同时废止先前「dispatch 全文内嵌」
原则(见已归档任务 11-15-inline-refs 的 design「为什么保留 dispatch 组装」——
组装原则保留,内嵌方式废止)。

## commit 检查点:dispatcher 提议,不机械执行

- 触发点:每轮 worker 产出返回时(implement checklist 完成、check 修复完成)。
  dispatcher 组好推荐 message,向用户提议;确认即 commit,拒绝即跳过、下轮再提议。
- 已否决:worker 自己 commit——破坏 "Git stays with the dispatcher" 的纯粹性,
  message 风格也失控;每轮自动 commit 不经确认——用户失去对历史落点的控制。
- finish 相应简化:分组提交计划删除;收尾只处理「漏网的未提交变更」;任务文档
  改为归档 commit 时一次性入库(live 路径不再落档,少一个 commit,归档亦无需
  rename 检测)。

{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "分组提交计划与归档步骤是本任务改写的对象"}

## pointer 式 dispatch:协议承载渐进式披露

- dispatch 内容:任务目录路径 + 编排说明(阻塞项、注意事项),不内嵌文件内容。
- worker 第 0 步协议:Read AGENTS.md → 任务文档(prd → design 若在 → implement)
  → 文档中遇到的 ref 逐个 Read → 开始工作。ref 就在刚读过的文档里,无需第二个
  清单;`bonsai task refs` 可选用于自校验。
- 返回格式:逐清单项状态之外,列出所读的 ref 文件,证明披露完成。
- 已否决:hook 注入——重、且当前无必要;协议 + worker 的 Read 已等价达成渐进式
  披露。将来若做 hook,本协议即回退通道(与参考形态的双通道一致,细节不入库)。

{"ref": ".claude/agents/bonsai-check.md", "reason": "check worker 的 dispatch 语义与返回格式同步改写"}
