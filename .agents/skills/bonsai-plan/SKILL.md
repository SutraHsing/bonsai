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

2. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable: goal, non-goals, acceptance criteria — each criterion checkable by a command or a file's content.

3. **Design only at boundaries.** If the task introduces a package boundary, an external contract, or a real trade-off, write `design.md`: chosen approach, rejected alternatives and why, the contracts others code against. Otherwise skip the file — simple tasks carry their design in the checklist.

4. **Write `implement.md`**: an ordered checklist where every item names its completion criterion (a command passing, a file existing, a behavior observable); a **Verification** section with the commands that prove the whole task done; a **Rollback** section with how to undo each step.

5. **Curate the manifests** `implement.jsonl` and `check.jsonl` — one JSON object per line:

   ```json
   {"file": "internal/task/store.go", "reason": "task store the new command extends"}
   ```

   Anchor to knowledge that already exists: `AGENTS.md` sections, code (the func/var and its comments), docs reached by pointers. `implement.jsonl` is what the coder needs in hand; `check.jsonl` is what the reviewer checks against. An entry its phase never consumes is a line to delete.

6. **Pass the gate, then advance.** Gate: `prd.md` and `implement.md` written, both manifests hold at least one real entry. Set `"status": "executing"` in `task.json` and continue with the bonsai-implement skill.
