---
name: bonsai-review
description: Reviewing phase of an active task: dispatch the bonsai-check subagent to audit the diff against the task docs and fix what it finds. Use when task status is reviewing.
---

Phase 3. Review is a repair pass, not a report: the check agent fixes what it finds and proves the fixes.

## Steps

1. **Assemble the dispatch.** Task docs, and every file listed in `context.jsonl`, in full. Tell the agent the task directory path; it reads the diff itself.

2. **Dispatch the `bonsai-check` agent.** It audits the working-tree diff against the task docs and manifest anchors, fixes issues directly, and runs the implement.md Verification commands.

3. **Loop or advance.** Issues found and fixed → redispatch once against the repaired diff, since a fix is itself a change. Clean pass with Verification green → set `"status": "finishing"` and continue with the bonsai-finish skill.
