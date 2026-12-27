---
name: bonsai-plan
description: Planning a task — interview the user and write the task docs later phases execute. Use when the session task is in planning.
bonsai-distribute: true
---

Phase 1 of the workflow, entered with the session task open in `planning` — without one, run bonsai-start first. The task docs written here are the contract the coding and review phases execute; every gap in them is a defect found late.

## Steps

1. **Build on the project's verification.** A task verifies its own change on top of the checks the project already has, so its acceptance criteria add only what the change brings. Look for those checks before writing the criteria.

2. **Interview one question at a time.** Each round, ask the single question that unblocks the most decisions. Write `prd.md` once goal and acceptance criteria are stable, with five parts:

   - **Goal.** What the change is for.
   - **Non-goals.** What this task leaves alone.
   - **Current state and facts.** What the exploration found, with refs.
   - **Decisions and reasons.** Each choice with its reason, and each option set aside with the reason it was set aside.
   - **Acceptance criteria.** The project's verification first, where the project has one, then each a command with the result it must print, one per thing this task's change must hold.

   The process line is its first line. Then pause: present `prd.md` and the process line to the user and ask whether to proceed — proceeding means writing the rest of the docs; the user may overrule any part of the line; a user who wants to keep discussing returns to the interview.

3. **Write `design.md` only when something is worth its own record.** That is a decision or a contract the task should keep on its own, or a string or an on-disk format that has to be exact. The document holds the decision, the options set aside and why, the contracts others code against, and those strings and formats. A document that is itself the deliverable — a skill, an agent definition, a docs page — is not written here in advance; it is written when the task is coded.

4. **Write `implement.md` only where order is a constraint.** That is when the order of the steps matters, or when one step is hard to undo. The document holds four sections and nothing else — no code, no contracts, no verbatim text:

   - **Checklist.** An ordered list whose items say what to change. Each item names as its completion criterion the acceptance criterion or Verification line it fulfils, and adds a check of its own only where neither covers it.
   - **Verification.** This task's own multi-step probes, each of which must work on its own in a fresh shell, ending with a line that sends the reader to each acceptance criterion of `prd.md`. The project's checks are not repeated here.
   - **Rollback.** How to undo each step.
   - **Dispatcher notes.** What the dispatcher decides and does along the way.

5. **Write only `prd.md` where that is enough.** A task needs no more than `prd.md` when all four of these hold:

   - The order of its steps does not matter.
   - Undoing the change is reverting the commit.
   - Nothing in it is worth its own record.
   - The project's verification already covers the checks this change needs.

   Record the decision, with those four reasons, under Decisions and reasons.

6. **Embed refs beside the prose.** Where the docs lean on knowledge that already exists, anchor it with a ref block next to that prose:

   ```ref
   {"ref": "internal/task/store.go#Store.Resolve", "reason": "task store the new command extends"}
   {"ref": "cmd/bonsai/main.go#runRefs"}
   ```

   A live ref lives only inside a fenced block opened by a line reading ```` ```ref ```` and closed by ```` ``` ````; each non-empty line is one JSON object (leading whitespace allowed, blank lines ignored) and must be a valid ref, while other fences and text outside a ref block are not extracted. `ref` is a repo-relative path plus optional `#fragment`; `reason` only when the prose alone doesn't carry why. A fragment names a symbol for code or a heading anchor for markdown; `#L23` line numbers are a discouraged fallback — they drift. Only the file part is machine-checked. Refs feed both workers — the coder builds against them, the reviewer checks against them — so a file neither consumes is a ref to delete.

7. **Review the docs where the process line says so.** `doc-reviewer` at `dispatch`: dispatch the `bonsai-doc-reviewer` agent with the pointer dispatch, the task directory path plus at most a sentence or two of session notes; weigh each finding it returns, fix what holds, and read the edited docs once more yourself. At `skip`, carry on.

8. **Settle where the work lands.** Read the branch state: the current branch, HEAD, what is uncommitted. Ask one question, with your recommendation, whenever:

   - AGENTS.md states no branch convention → a branch, named by the user (recommend the slug); a convention line settles it for later tasks;
   - on another branch → switch back to an updated main branch, unless this task builds on its unmerged work; a branch still owned by an unfinished task → resolve that task first;
   - unrelated changes are uncommitted → commit or stash them first: they would enter the review;
   - HEAD is detached → a branch.

   Then follow the convention where AGENTS.md states one — asking only for the branch name where it leaves naming to the developer — and run the agreed git commands yourself, before advancing. Where the convention puts the task's code in a linked worktree, create it as the convention says and leave the checkout where it is: sessions and bonsai commands keep running here.

9. **Rewrite `prd.md` whole before you ask to start.** Read it against the whole discussion and rewrite it so that nothing decided is missing. An assumption the discussion confirmed goes under Current state and facts; every choice made since `prd.md` was first written, with its reason, goes under Decisions and reasons.

10. **Advance on approval.** Present the task docs and where the work lands, and ask for approval to start; only on approval run `bonsai task advance <slug>` — with `--worktree <dir>` first when the code is in a linked worktree, the one transition that records it — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill.

## The process line

`prd.md`'s first line, before the title, is where a task's process is decided once, one item per agent: `Process: coder: <level> · doc-reviewer: <level> · code-reviewer: <level>`. Later phases read it and act on it.

- `coder`: `dispatch`, or `skip (<reason>)` when the code is small enough that dispatching buys nothing and the main session writes it.
- `doc-reviewer`: `dispatch`; `ask` — the question put to the user at the `prd.md` pause, the line then rewritten to the level chosen; or `skip (<reason>)`.
- `code-reviewer`: `dispatch`, or `self-check (<reason>)`; bonsai-code reads it at the coding → reviewing pause.

The coder is judged by what a dispatch buys: its clean context pays where the way from the plan to the code takes reading and judgment, and a change small enough to write outright needs none. The two review levels are judged apart from each other, by what getting it wrong would cost — a wrong doc is coded from; a missed defect lands on `main`. Size is no guide to them: a small change in a delicate place takes few docs and a full review. Unsure, take the heavier level; `skip` and `self-check` state their reason in the brackets.
