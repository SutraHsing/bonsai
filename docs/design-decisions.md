# Design decisions behind the workflow

> Shortcut, not the source of truth (see [index.md](index.md#maintenance)).

## Why a subagent writes the code

- The coder works from a clean context holding only the written task docs. The main session's context is spent on the discussion with the user and on exploring the code; coding from a clean one means no compaction in the middle and better code.
- Each role can be given its own model tier: a subagent's model is set in its definition, which makes splitting models by role easier than inside one session.
- The coder is dispatched with the task directory, never the conversation, so a run of it shows whether the docs alone are enough to build from: an item it cannot complete is a gap in the docs, found before any review.
- The coder's definition bounds what the coding step may do, so those bounds hold by the role the agent was given, not by its self-restraint while it works.
- Each agent is a shipped definition carrying its own instructions, so a skill dispatches it by name and its dispatch carries only what cannot be fixed in advance.

## Why these task artifacts, and which are optional

- `prd.md` and `implement.md` are always written: the diff is reviewed against every acceptance criterion and every checklist criterion in them.
- `design.md` only at a boundary. All three documents for every task was the earlier practice, and small tasks came out long. One merged document was tried next: the same content as the pair, and one more layout for the CLI gate, the agents and the skills to recognise. What remained is the rule in bonsai-plan.
- The checks that apply to the whole project are in one command, not in the task docs. When every task wrote them out again, the copies differed in wording and fell behind CI. Now the command is written once and `AGENTS.md` names it, so CI and every task run the same checks, and a task's docs list only the checks for that task.

## Why one entry point, one hook line, and no inline mode

- One entry point rather than a command per phase. The status routes, so the user has nothing to remember about phases:
  - `/bonsai-start` does it when a session takes up a task.
  - The session hook does it when a bound session starts again, naming the skill to run.
  - Inside a session, the running skill names the next at its end.
- The hook stays light: it fires only at session boundaries, never on every turn. A line on every turn would be repeated with every prompt, for a status that changes only a few times in a task.
- The hook line is a pointer, not an instruction: what to do is written once, in the phase skills.
- There is no mode in which the main session writes the code. The coder is dispatched on every platform; a user who wants the main session to write something itself says so in the conversation. A need that small is left to the developer, not made a workflow variant.

## Boundaries

- The scope rules, what these pages leave out, are in [index.md](index.md#scope); this page adds none of its own.
