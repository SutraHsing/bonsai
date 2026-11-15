---
name: bonsai-review
description: Reviewing phase of an active task: dispatch the bonsai-check subagent to audit the diff against the task docs and fix what it finds. Use when task status is reviewing.
---

Phase 3. Review is a repair pass, not a report: the check agent fixes what it finds and proves the fixes.

## Steps

1. **Assemble the dispatch.** The task directory path plus orchestration notes (blockers, cautions) — no file contents; the agent reads the docs, their refs, and the diff itself.

2. **Dispatch the `bonsai-check` agent.** It audits the working-tree diff against the task docs and their refs, fixes issues directly, and runs the implement.md Verification commands.

3. **Loop or advance.** Issues found and fixed → propose a commit of the fixes with a recommended message (commit on confirmation, skip on refusal), then redispatch once against the repaired diff, since a fix is itself a change. Clean pass with Verification green → set `"status": "finishing"` and continue with the bonsai-finish skill.
