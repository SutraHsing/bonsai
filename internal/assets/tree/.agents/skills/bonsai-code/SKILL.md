---
name: bonsai-code
description: Coding phase of an active task: dispatch the bonsai-coder subagent to work the implement.md checklist. Use when task status is coding.
---

Phase 2. The main session orchestrates and stays out of the code; the subagent writes it.

## Steps

1. **Assemble the dispatch.** The task directory path plus at most a sentence or two of session notes — no file contents; persistent information lives in the task docs and `AGENTS.md`. The agent reads the docs and their refs itself. When `task.json` records a `worktree`, the code is there: say so in the notes, and commit there.

2. **Dispatch the `bonsai-coder` agent** with the pointer dispatch. The agent works the checklist in order and stops at the first item it cannot complete.

3. **Handle the return.** Blocked item → resolve with the user: a requirements gap goes back to bonsai-plan; a code-level obstacle stays here, answered in a redispatch. Checklist complete → summarize the results item by item, propose a commit with a recommended message (commit on confirmation, skip on refusal), and ask the user whether to dispatch the reviewer agent; only on approval run `bonsai task advance <slug>` and continue with the bonsai-review skill.
