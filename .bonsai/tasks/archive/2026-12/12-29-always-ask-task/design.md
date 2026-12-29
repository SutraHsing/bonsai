# 设计：无任务时的提示行与入口措辞

本文件记录必须逐字成立的字符串，以及被放弃的写法。措辞本身就是这次改动的交付物。

## 提示行

`internal/task/session.go#Store.SessionLine` 无绑定时的输出。

有未完成任务时：

```
[bonsai] no session task · <N> unfinished · ask whether to start a task to track this work → /bonsai-start
```

没有未完成任务时：

```
[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start
```

已绑定时不变：

```
[bonsai] session task: <dir> (<status>) → <phase skill>
```

## SessionLine 的文档注释

注释开头列着上面三种输出，跟着改。

注释正文里这一段：

```
A session bound to a live task hears the task and its phase skill; a
status outside phaseSkill prints without the arrow. A session bound to
none hears the anchor line steering it to the workflow instructions and
/bonsai-start: with the count of unfinished tasks when there are any, and
without a count — but not silently — when none is waiting. The count is
not a list: a long list would spend context and attention at every
session boundary, and /bonsai-start lists them all when it runs anyway.
```

换成：

```
A session bound to a live task hears the task and its phase skill; a
status outside phaseSkill prints without the arrow. A session bound to
none is told to ask whether to start a task to track the work, and where
to start one: with the count of unfinished tasks when there are any, and
without a count — but not silently — when none is waiting. The count is
not a list: a long list would spend context and attention at every
session boundary, and /bonsai-start lists them all when it runs anyway.
```

## 测试里的注释与子测试名

指这条行的说法改成直白的，不再说它指向 workflow。

`internal/task/session_test.go` 的两个子测试名：

- `no unfinished task: anchor without a count` 换成 `no unfinished task: the question without a count`。
- `no tasks directory: anchor without a count` 换成 `no tasks directory: the question without a count`。

`cmd/bonsai/hook_test.go` 第 268 到 270 行的注释：

```
// TestHookSessionStartAnchorWhenNothingToSay: a session with no unfinished
// task to name — none at all, or bound to one that just finished — hears the
// anchor line pointing to the workflow, without a count.
```

换成：

```
// TestHookSessionStartAnchorWhenNothingToSay: a session with no unfinished
// task to name — none at all, or bound to one that just finished — hears the
// line ask whether to start a task, without a count.
```

`cmd/bonsai/hook_test.go` 第 940 到 943 行的注释结尾 `and a project with no tasks gets the plain-text anchor line.` 换成 `and a project with no tasks gets the plain-text line asking whether to start a task.`。第 971 行的子测试名 `no tasks: plain-text anchor line` 换成 `no tasks: plain-text question line`。

函数名 `TestHookSessionStartAnchorWhenNothingToSay` 不改：它说的是没有任务可点名的情形，不是这条行的内容。第 275 行和第 889 行把期望的提示行存进名为 `anchor` 的变量，也不要求改；`anchor` 单个词在 `cmd/bonsai/hook_test.go` 里还指项目根锚点。

## AGENTS.md 的块

`AGENTS.md` 里 `# Bonsai Workflow Instructions` 一节最后两句现在是：

```
Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.
```

改成一句：

```
With no session task, ask whether to start one to track the work; start one only on a clear yes.
```

同一段里其余的句子不变。`internal/assets/harness.md` 由 `go generate ./internal/assets` 生成，不要手改。

## bonsai-start 的 description

现在这一行：

```
description: Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.
```

换成：

```
description: Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work.
```

逗号和句点一起去掉，只删引号里那一段会留下 `, .`。正文不改：skill 只在用户同意之后进入，第 1 步直接建任务是对的。

## docs/design-decisions.md

`Why one entry point and one hook line` 一节里的这一句：

```
The hook line is a pointer, not an instruction: what to do is written once, in the phase skills.
```

换成：

```
The hook line is an instruction when a session has no task and a pointer when it has one: the question is asked from the line, and what to do once a task exists is written once, in the phase skills.
```

同一节里 `The hook does little: it fires only at session boundaries, never on every turn.` 保持不变，它仍然成立。hook 本身只在会话边界触发；某些平台每轮把这一行重新放进上下文是平台的行为，未绑定期间重复这句提问是有意保留的。

## 放弃的写法

- `on a no, carry on without one`：`one` 要回指 task，`carry on` 指继续干活，两件事压在一句里；而且它在解释模型本来就会处理的情况。
- `offer /bonsai-start before the first change to the project`：把提问的时刻绑在第一次改动上，条件又回到由模型判断。
- 把 `AGENTS.md` 写成一段更长的规则：用户明确不要这种写法。
