---
name: bonsai-code
description: Coding phase of an active task — the bonsai-coder subagent writes the code where the process line dispatches it, and the main session writes the text. Use when task status is coding.
bonsai-distribute: true
---

Phase 2. Who writes is decided by what is written; the main session orchestrates throughout.

## Steps

1. **Read `coder` on the process line.** `coder: dispatch` means the code goes to the `bonsai-coder` subagent. `coder: skip (<reason>)` means the change is small enough that a subagent's clean context would not help, and the main session writes it. Text whose wording the user judges — a document of any kind, such as a skill, an agent definition, a docs page or the README — is written by the main session under either level, because its wording comes from the discussion the main session had with the user, and a subagent does not have that discussion.

2. **Dispatch the `bonsai-coder` agent** where `coder` says `dispatch`, with the task directory path plus at most a sentence or two of session notes and no file contents; persistent information lives in the task docs and `AGENTS.md`. The agent reads the docs and their refs itself. Where there is an `implement.md`, it does the checklist items in order and stops at the first it cannot complete; where there is none, it works from the acceptance criteria. When `task.json` records a `worktree`, the code is there: say so in the notes.

3. **Write the main session's part yourself.** The change lives in the worktree `task.json` records, otherwise in the checkout, whoever writes it; commit there.

4. **Handle the return.**

   - A blocked item → resolve it with the user: a requirements gap goes back to bonsai-plan; a code-level obstacle stays here, answered in a redispatch.
   - Checklist complete, or the main session's own writing finished → summarize the results item by item and propose a commit with a recommended message (commit on confirmation, skip on refusal).
   - Then read `code-reviewer` on the process line and compare the diff with the plan: name which parts of it the plan covers and which go beyond, and recommend a level with your reason — a diff larger than the plan needs `dispatch` whatever the line says. Ask the user, and act on their word:
     - `dispatch` → the reviewer agent;
     - `self-check` → self-check what nobody has read yet, and check the comments this diff added through the `readable-code` skill.
   - A level changed at this pause is changed on the line; where there is an `implement.md`, the decision and the self-check are also recorded in its Dispatcher notes.
   - A decision made while the code was written goes under Decisions and reasons in `prd.md`, with its reason, so the reviewer finds it.
   - Only on the user's decision run `bonsai task advance <slug>` and continue with the bonsai-review skill.
