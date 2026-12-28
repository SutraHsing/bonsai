---
name: bonsai-finish
description: Finishing phase of an active task — land the commits, archive the task. Use when task status is finishing.
bonsai-distribute: true
---

Phase 4. Land the work and archive the task.

## Steps

1. **Close out the working tree** — the task's `worktree` when `task.json` records one, otherwise this checkout. If changes remain uncommitted — other than the task directory, which is committed after the archive — propose one closing commit with a recommended message (commit on confirmation, skip on refusal).

2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` — it records `finished` and `finishedAt` and moves the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, printing the archived path. Then propose a commit of the archived directory — `chore(task): archive <task dir>` — staging that directory alone, since the directories of other unfinished tasks stay untracked until their own archive; commit on confirmation, skip on refusal. This single commit brings the task docs into the repo.
