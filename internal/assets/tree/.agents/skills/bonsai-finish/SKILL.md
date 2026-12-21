---
name: bonsai-finish
description: Finishing phase of an active task — land the commits, archive the task. Use when task status is finishing.
---

Phase 4. Land the work and leave a trail.

## Steps

1. **Close out the working tree** — the task's `worktree` when `task.json` records one, otherwise this checkout. If changes remain uncommitted — besides the task directory, which waits for the archive — propose one closing commit with a recommended message (commit on confirmation, skip on refusal).

2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` (it stamps `finished` and `finishedAt`), then move the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, and commit the move — `chore(task): archive <slug>` — staging that directory alone, since the directories of other unfinished tasks stay untracked until their own archive; this single commit brings the task docs into the repo.
