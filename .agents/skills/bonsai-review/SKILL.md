---
name: bonsai-review
description: Reviewing phase of an active task — dispatch the bonsai-reviewer subagent to audit the diff against the task docs and fix what it finds, or, after a self-check, ask whether to finish. Use when task status is reviewing.
bonsai-distribute: true
---

Phase 3. Review is a repair pass, not a report: the reviewer agent fixes what it finds and proves the fixes.

## Steps

1. **Check for a self-check first.** `code-reviewer: self-check` on the process line means no dispatch: ask the user whether to finish; only on approval run `bonsai task advance <slug>` and continue with the bonsai-finish skill. `dispatch` goes on to step 2.

2. **Assemble the dispatch.** The task directory path plus at most a sentence or two of session notes — no file contents; persistent information lives in the task docs and `AGENTS.md`. The agent reads the docs, their refs, and the diff itself. When `task.json` records a `worktree`, the code is there: say so in the notes, and commit there.

3. **Dispatch the `bonsai-reviewer` agent.** It audits the task's diff — everything since the base commit, committed or not — against the task docs and their refs, fixes issues directly, and runs the Verification commands where there is an `implement.md`.

4. **Adjudicate, then loop or advance.** On the reviewer agent's return, present each finding with its fix, one by one, each with your recommendation and why; the user accepts or rejects each. Its return also names the verdicts it only reports, on a directory-level `AGENTS.md` and on a page under `docs/`, and the questions the code raises that the task docs do not answer. Apply the reported verdicts yourself, after showing the user a page the change made false line by line, and answer each question from the discussion or by asking the user, then hand the answers to the reviewer agent to write beside the code. Rejected fix → resume the reviewer agent's conversation (SendMessage) and have it revert the fix and re-verify — the dispatcher never edits code itself. Accepted fixes → propose a commit of the fixes with a recommended message (commit on confirmation, skip on refusal), then redispatch once against the repaired diff, since a fix is itself a change. Clean pass with Verification green → ask the user whether to finish; only on approval run `bonsai task advance <slug>` and continue with the bonsai-finish skill.
