---
name: bonsai-code
description: Coding phase of an active task — dispatch the bonsai-coder subagent to work the implement.md checklist. Use when task status is coding.
bonsai-distribute: true
---

Phase 2. The main session orchestrates and stays out of the code; the subagent writes it.

## Steps

1. **Assemble the dispatch.** The task directory path plus at most a sentence or two of session notes — no file contents; persistent information lives in the task docs and `AGENTS.md`. The agent reads the docs and their refs itself. When `task.json` records a `worktree`, the code is there: say so in the notes, and commit there.

2. **Dispatch the `bonsai-coder` agent** with the pointer dispatch. The agent works the checklist in order and stops at the first item it cannot complete.

3. **Handle the return.** Blocked item → resolve with the user: a requirements gap goes back to bonsai-plan; a code-level obstacle stays here, answered in a redispatch. Checklist complete → summarize the results item by item and propose a commit with a recommended message (commit on confirmation, skip on refusal). Then read `code review` on the process line and compare the diff with what the plan described: name what landed within it and what went beyond, and recommend a level with your reason — a diff that outgrew the plan calls for `dispatch` whatever the line says. Ask the user, and act on their word: `dispatch` → the reviewer agent; `self-check` → self-check what nobody has read yet, and record the decision and the self-check in the Dispatcher notes. Only on the user's decision run `bonsai task advance <slug>` and continue with the bonsai-review skill.
