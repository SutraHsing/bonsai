---
name: bonsai-plan
description: Planning a task: interview the user and write the task docs later phases execute. Use when the session task is in planning.
---

Phase 1 of the workflow, entered with the session task open in `planning` — without one, run bonsai-start first. The task docs written here are the contract the coding and review phases execute; every gap in them is a defect found late.

## Steps

1. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable: goal, non-goals, acceptance criteria — each criterion checkable by a command or a file's content. Then pause: present `prd.md` to the user and ask whether to proceed — proceeding means writing the design and the checklist; a user who wants to keep discussing returns to the interview.

2. **Design only at boundaries.** If the task introduces a package boundary, an external contract, or a real trade-off, write `design.md`: chosen approach, rejected alternatives and why, the contracts others code against. Otherwise skip the file — simple tasks carry their design in the checklist.

3. **Write `implement.md`**: an ordered checklist where every item names its completion criterion (a command passing, a file existing, a behavior observable); a **Verification** section with the commands that prove the whole task done; a **Rollback** section with how to undo each step.

4. **Embed refs beside the prose.** Where the docs lean on knowledge that already exists, anchor it with a ref line next to that prose:

   ```json
   {"ref": "internal/task/store.go#Store.Resolve", "reason": "task store the new command extends"}
   ```

   The line stands alone (leading whitespace allowed) and must parse as JSON. `ref` is a repo-relative path plus optional `#fragment`; `reason` only when the prose alone doesn't carry why. A fragment names a symbol for code or a heading anchor for markdown; `#L23` line numbers are a discouraged fallback — they drift. Only the file part is machine-checked. Refs feed both workers — the coder builds against them, the reviewer checks against them — so a file neither consumes is a ref to delete.

5. **Settle where the work lands.** Read the branch state: the current branch, HEAD, what is uncommitted. Ask one question, with your recommendation, whenever:

   - AGENTS.md states no branch convention → a branch, named by the user (recommend the slug); a convention line settles it for later tasks;
   - on another branch → switch back to an updated main branch, unless this task builds on its unmerged work; a branch still owned by an unfinished task → resolve that task first;
   - unrelated changes are uncommitted → commit or stash them first: they would enter the review;
   - HEAD is detached → a branch.

   Then follow the convention where AGENTS.md states one — asking only for the branch name where it leaves naming to the developer — and run the agreed git commands yourself, before advancing. Where the convention puts the task's code in a linked worktree, create it as the convention says and leave the checkout where it is: sessions and bonsai commands keep running here.

6. **Advance on approval.** Present the task docs and where the work lands, and ask for approval to start; only on approval run `bonsai task advance <slug>` — with `--worktree <dir>` first when the code is in a linked worktree, the one transition that records it — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill.
