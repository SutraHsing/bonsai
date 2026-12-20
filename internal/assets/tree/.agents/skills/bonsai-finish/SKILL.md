---
name: bonsai-finish
description: Finishing phase of an active task: land the commits, archive the task. Use when task status is finishing.
---

Phase 4. Land the work and leave a trail.

## Steps

1. **Close out the working tree.** If changes remain uncommitted — besides the task directory, which waits for the archive — propose one closing commit with a recommended message (commit on confirmation, skip on refusal).

2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` (it stamps `finished` and `finishedAt`), then move the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, and commit the move — `chore(task): archive <slug>` — bringing the task docs into the repo with this single commit.
