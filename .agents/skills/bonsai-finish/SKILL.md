---
name: bonsai-finish
description: Finishing phase of an active task: land the commits, archive the task, append the journal. Use when task status is finishing.
---

Phase 4. Land the work and leave a trail.

## Steps

1. **Propose the commit plan**: grouped commits with messages — working changes first, then `chore(task): archive <slug>`. Present the plan for one user confirmation.

2. **Commit on approval.**

3. **Archive.** Set `"status": "finished"` and `"finishedAt"` in `task.json`, then move the task directory to `.bonsai/tasks/archive/{YYYY-MM}/` and commit the move.

4. **Journal.** Append one line to `.bonsai/journal.md` — date, slug, one-sentence outcome, commit range — and commit as `chore: record journal`.
