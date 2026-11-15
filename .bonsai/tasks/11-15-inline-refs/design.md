# Design — 内嵌 ref 取代 context.jsonl

本任务定下一个长期契约(ref 语法)并改写 gate 语义,故留 design。

## ref 语法(契约)

```
{"ref": "internal/task/advance.go#planningGate", "reason": "散文不自明时才写"}
```

- 独立成行,允许行首空白;以 `{"ref":` 起、为合法 JSON 对象。
- `ref` 必填:repo 相对路径 + 可选 `#fragment`。fragment 语义按文件类型由 agent
  解释——代码用 symbol(`#Store.Resolve`)、markdown 用 heading anchor、`#L23` 行号是
  不鼓励的 fallback(行号易漂移,仅非符号目标如 struct tag、配置块时使用)。
  **gate 与 `task refs` 只校验/输出 file 部分,从不解释 fragment。**
- `reason` 可选:ref 紧邻的散文即上下文,散文自明则不写。
- 提取器跳过 fenced code block(``` 围栏):语法示例展示不会被提取。
- 使用位置:prd/design 的散文段锚定既有知识;implement.md 清单项命名的文件是
  工作项而非锚点,不用 ref 语法。

{"ref": "internal/task/store.go#Store.Save", "reason": "canonical 写文件口径,refs 命令的输出沿用同一格式纪律"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 5 将从 curate manifest 改为内嵌 ref 的写作指引"}

## 为什么保留 dispatch 组装

inline ref 消灭的是「文档 ↔ manifest」交叉对照,不改变组装原则:子代理不继承会话
上下文,orchestrator 仍需把 ref 指向的文件全文内嵌进 dispatch prompt。改变的只是
清单来源:从第二个文件变为文档自身。

{"ref": ".claude/agents/bonsai-implement.md", "reason": "worker 的上下文获取方式,组装原则的依据"}

## gate 与 refs 共用一个提取器

`internal/task` 内一个提取函数,`planningGate` 与 `task refs` 都调用,错误口径一致
(都是 `missing ref path <path>` 这类点名式)。

## 过渡

本任务 advance 时旧 gate 仍在(要求 context.jsonl),故本任务目录暂留一条最小的
context.jsonl;新 gate 落地后由实现清单最后一项删除它——这同时是「新 gate 不再
要求 context.jsonl」的活证明。

## 已否决的替代

- 保留 manifest 并加路径校验:仍在维护第二个文件,漂移面没有减小。
- markdown 链接式(`[x](path)`):无结构化字段,机器提取只能靠正则猜。
- gate 校验 fragment:机器解析 symbol 需要语言感知,成本高且易错;交给 agent 解释。
