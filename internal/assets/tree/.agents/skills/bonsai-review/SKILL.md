---
name: bonsai-review
description: Reviewing phase of an active task — dispatch the bonsai-reviewer subagent to audit the diff against the task docs and fix what it finds, or, after a self-check, ask whether to finish. Use when task status is reviewing.
bonsai-distribute: true
---

Phase 3. Review is a repair pass, not a report: the reviewer agent fixes what it finds and proves the fixes.

## Steps

1. **Check for a self-check first.** `code-reviewer: self-check` on the process line means no dispatch: ask the user whether to finish; only on approval run `bonsai task advance <slug>` and continue with the bonsai-finish skill. `dispatch` goes on to step 2.

2. **Assemble the dispatch.** The task directory path plus at most a sentence or two of session notes and no file contents; persistent information lives in the task docs and `AGENTS.md`. The agent reads the docs, their refs, and the diff itself. When `task.json` records a `worktree`, the code is there: say so in the notes, and commit there.

3. **Dispatch the `bonsai-reviewer` agent.** It audits the task's diff — everything since the base commit, committed or not — against the task docs and their refs, fixes issues directly, and runs the Verification commands where there is an `implement.md`.

4. **Adjudicate, then redispatch or advance.** On the reviewer agent's return, present each finding with its fix, and each decision it added under Decisions and reasons in `prd.md`, one by one, each with your recommendation and why; the user accepts or rejects each. Then handle each part of the return:

   - A verdict it only reported, on a directory-level `AGENTS.md` or a page under `docs/` → apply it yourself, after showing the user a page the change made false line by line.
   - A code change it only reported, one beyond the enclosing function → the user's call; on a yes it goes back to the reviewer agent.
   - A question the code raises, one the task docs do not answer → answer it from the discussion or by asking the user; an answer that a comment will be based on goes under Decisions and reasons in `prd.md` first; then resume the reviewer agent's conversation (SendMessage) with the answers.
   - A rejected fix → resume the reviewer agent and have it revert the fix and re-verify — the dispatcher never edits code itself.
   - Accepted fixes → propose a commit of the fixes with a recommended message (commit on confirmation, skip on refusal), then redispatch once against the repaired diff, since a fix is itself a change.
   - A clean pass with every Verification command succeeding → ask the user whether to finish; only on approval run `bonsai task advance <slug>` and continue with the bonsai-finish skill.
