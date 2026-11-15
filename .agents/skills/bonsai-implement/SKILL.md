---
name: bonsai-implement
description: Executing phase of an active task: dispatch the bonsai-implement subagent to work the implement.md checklist. Use when task status is executing.
---

Phase 2. The main session orchestrates and stays out of the code; the subagent writes it.

## Steps

1. **Assemble the dispatch.** Read the task docs — `prd.md`, `design.md` if present, `implement.md` — and every file named by an inline ref in them, in full.

2. **Dispatch the `bonsai-implement` agent** with the assembled context inlined in the prompt, plus the task directory path. The agent works the checklist in order and stops at the first item it cannot complete.

3. **Handle the return.** Blocked item → resolve with the user: a requirements gap goes back to bonsai-plan; a code-level obstacle stays here, answered in a redispatch. Checklist complete → set `"status": "reviewing"` and continue with the bonsai-review skill.
