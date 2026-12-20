---
name: bonsai-plan
description: Planning a task: interview the user and write the task docs later phases execute. Use when new work arrives and this session has no task, or the session task is in planning.
---

Phase 1 of the workflow. The task docs written here are the contract the implement and review phases execute; every gap in them is a defect found late.

## Steps

1. **Open the task.** Create `.bonsai/tasks/{MM-DD-slug}/` and write `task.json`:

   ```json
   {"status": "planning", "title": "<one line>"}
   ```

2. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable: goal, non-goals, acceptance criteria — each criterion checkable by a command or a file's content. Then pause: present `prd.md` to the user and ask whether to proceed — proceeding means writing the design and the checklist; a user who wants to keep discussing returns to the interview.

3. **Design only at boundaries.** If the task introduces a package boundary, an external contract, or a real trade-off, write `design.md`: chosen approach, rejected alternatives and why, the contracts others code against. Otherwise skip the file — simple tasks carry their design in the checklist.

4. **Write `implement.md`**: an ordered checklist where every item names its completion criterion (a command passing, a file existing, a behavior observable); a **Verification** section with the commands that prove the whole task done; a **Rollback** section with how to undo each step.

5. **Embed refs beside the prose.** Where the docs lean on knowledge that already exists, anchor it with a ref line next to that prose:

   ```json
   {"ref": "internal/task/store.go#Store.Resolve", "reason": "task store the new command extends"}
   ```

   The line stands alone (leading whitespace allowed) and must parse as JSON. `ref` is a repo-relative path plus optional `#fragment`; `reason` only when the prose alone doesn't carry why. A fragment names a symbol for code or a heading anchor for markdown; `#L23` line numbers are a discouraged fallback — they drift. Only the file part is machine-checked. Refs feed both workers — the implementer builds against them, the reviewer checks against them — so a file neither consumes is a ref to delete.

6. **Pass the gate, then advance on approval.** Gate: `prd.md` and `implement.md` written, the docs holding at least one ref, and every ref's file present at the project root. Then present all the task docs to the user and ask for approval to start; only on approval set `"status": "implementing"` in `task.json` and continue with the bonsai-implement skill.
