---
name: bonsai-plan
description: Planning a task — interview the user and write the task docs later phases execute. Use when the session task is in planning.
bonsai-distribute: true
---

Phase 1 of the workflow, entered with the session task open in `planning` — without one, run bonsai-start first. The task docs written here are the contract the coding and review phases execute; every gap in them is a defect found late.

## Steps

1. **Build on the project's verification.** A task verifies its own change on top of the checks the project already has, so its acceptance criteria add only what the change brings. Look for those checks before writing the criteria.

2. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable: goal, non-goals, acceptance criteria — the project's verification first, where the project has one, then each a command with the result it must print, one per thing this task's change must hold — and, as its first line, the process line. Then pause: present `prd.md` and the process line to the user and ask whether to proceed — proceeding means writing the rest of the docs; the user may overrule any part of the line; a user who wants to keep discussing returns to the interview.

3. **Design only at boundaries.** If the task introduces a package boundary, an external contract, or a real trade-off, write `design.md`: chosen approach, rejected alternatives and why, the contracts others code against. Otherwise skip the file — simple tasks carry their design in the checklist.

4. **Write `implement.md`.** Write each check, and each verbatim text, once: an ordered checklist whose items say what to change — the verbatim text lives here when there is no `design.md` — and name as their completion criterion the acceptance criterion or Verification line they fulfil, with a check of their own only where neither covers it; a **Verification** section holding this task's own multi-step probes, each of which must work on its own in a fresh shell, and ending with a line that sends the reader to each acceptance criterion of `prd.md`; the project's checks are not repeated here; a **Rollback** section with how to undo each step; a **Dispatcher notes** section for what the dispatcher decides and does along the way.

5. **Embed refs beside the prose.** Where the docs lean on knowledge that already exists, anchor it with a ref block next to that prose:

   ```ref
   {"ref": "internal/task/store.go#Store.Resolve", "reason": "task store the new command extends"}
   {"ref": "cmd/bonsai/main.go#runRefs"}
   ```

   A live ref lives only inside a fenced block opened by a line reading ```` ```ref ```` and closed by ```` ``` ````; each non-empty line is one JSON object (leading whitespace allowed, blank lines ignored) and must be a valid ref, while other fences and text outside a ref block are not extracted. `ref` is a repo-relative path plus optional `#fragment`; `reason` only when the prose alone doesn't carry why. A fragment names a symbol for code or a heading anchor for markdown; `#L23` line numbers are a discouraged fallback — they drift. Only the file part is machine-checked. Refs feed both workers — the coder builds against them, the reviewer checks against them — so a file neither consumes is a ref to delete.

6. **Review the docs where the process line says so.** `doc review` at `dispatch`: dispatch the `bonsai-doc-reviewer` agent with the pointer dispatch, the task directory path plus at most a sentence or two of session notes; weigh each finding it returns, fix what holds, and read the edited docs once more yourself. At `skipped`, carry on.

7. **Settle where the work lands.** Read the branch state: the current branch, HEAD, what is uncommitted. Ask one question, with your recommendation, whenever:

   - AGENTS.md states no branch convention → a branch, named by the user (recommend the slug); a convention line settles it for later tasks;
   - on another branch → switch back to an updated main branch, unless this task builds on its unmerged work; a branch still owned by an unfinished task → resolve that task first;
   - unrelated changes are uncommitted → commit or stash them first: they would enter the review;
   - HEAD is detached → a branch.

   Then follow the convention where AGENTS.md states one — asking only for the branch name where it leaves naming to the developer — and run the agreed git commands yourself, before advancing. Where the convention puts the task's code in a linked worktree, create it as the convention says and leave the checkout where it is: sessions and bonsai commands keep running here.

8. **Advance on approval.** Present the task docs and where the work lands, and ask for approval to start; only on approval run `bonsai task advance <slug>` — with `--worktree <dir>` first when the code is in a linked worktree, the one transition that records it — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill.

## The process line

`prd.md`'s first line, before the title, is where a task's process is decided once: `Process: <docs> · doc review: <level> · code review: <level>`. Later phases read it and act on it.

- `<docs>`: `prd.md + implement.md`, plus `+ design.md` when step 3 writes one.
- `doc review`: `skipped (<reason>)`, `ask (<reason>)` — the question put to the user at the `prd.md` pause, the line then rewritten to the level chosen — or `dispatch`.
- `code review`: `self-check (<reason>)` or `dispatch`; bonsai-code reads it at the coding → reviewing pause.

Judge the two apart, by what getting it wrong would cost — a wrong doc is coded from; a missed defect lands on `main`. Size is no guide: a small change in a delicate place takes few docs and a full review. Unsure, take the heavier level; a lighter one, or `ask`, states its reason in the brackets.
