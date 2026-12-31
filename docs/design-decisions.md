# Design decisions behind the workflow

> Shortcut, not the source of truth (see [index.md](index.md#maintenance)).

## Why the constraints stay few

- The workflow is built on the expectation that models keep getting stronger, and the stronger they get, the less it should tell them how to work.
- One kind of rule keeps the result answerable to a person: the goal and the scope, the decisions a person made and the options set aside, the approval before any code, and acceptance criteria written as commands. A stronger model needs these as much as a weaker one does, because none of them is something it can work out for itself.
- The other kind makes up for what a model cannot yet do well: telling it the steps, writing its text for it in advance, requiring a document whatever the task. These are the constraints. They are kept few, each is left out where the model no longer needs it, and they are what is removed as models improve.

## Why a subagent writes the code

- The coder works from a clean context holding only the written task docs. The main session's context is used by the discussion with the user and by exploring the code; coding from a clean one means no compaction in the middle and better code.
- Each role can be given its own model tier: a subagent's model is set in its definition, which makes splitting models by role easier than inside one session.
- The coder is dispatched with the task directory, never the conversation, so a run of it shows whether the docs alone are enough to build from: an item it cannot complete is a gap in the docs, found before any review.
- The coder's definition bounds what the coding step may do, so those bounds hold by the role the agent was given, not by its self-restraint while it works.
- Each agent is a shipped definition carrying its own instructions, so a skill dispatches it by name and its dispatch carries only what cannot be fixed in advance.
- The coder is dispatched where its clean context helps: work whose way from the plan to the result takes reading and judgment. Documents of every kind — a skill, an agent definition, a docs page — are written by the main session, because their wording comes from its discussion with the user, which a subagent does not have. A change small enough to write directly stays with the main session as well, because a subagent's clean context would not help there. The process line records the choice for each task.
- A subagent fixes what it finds in code and never commits; every commit is the main session's, on the user's confirmation. It asks its questions in its return, and the main session answers by resuming the same agent. A decision it makes itself, one the task docs do not already hold, it writes under Decisions and reasons in `prd.md`. The task docs keep what is worth keeping; what matters to one run only is passed as a message.

## Why these task artifacts, and which are optional

- `prd.md` is of the first kind, and every task has it: the diff is reviewed against every acceptance criterion in it, and it carries the current state the planning explored and the decisions made with their reasons, so a reason is still there after the discussion has ended, whether or not any other document is written. It records the environment and the goal and leaves the method open.
- The three documents answer separate questions, so a task decides each one separately. `prd.md` says what the change is for, what was found and what was decided. `design.md` keeps a decision or a contract that needs a record of its own, with any string or format that has to be exact. `implement.md` gives the order of the work where the order is a constraint or a step is hard to undo, and leaves what each step looks like in code to the coder. How complex the task is decides whether the last two are worth writing.
- A task can be planned with `prd.md` alone. It qualifies when the order of its steps is not a constraint, undoing it is reverting the commit, nothing in it is worth its own record, and the project's verification already covers its checks. The acceptance criteria are then the whole contract, and the coder works from them.
- The checks that apply to the whole project are in one command, not in the task docs. When every task wrote them out again, the copies differed in wording and became different from what CI ran. Now the command is written once and `AGENTS.md` names it, so CI and every task run the same checks, and a task's docs list only the checks for that task.

## Where a reason lives

- The codebase is the source of truth. A comment is updated by hand when the code changes, so it can drift from what it describes. Code that explains itself is therefore preferred over a comment that explains it: before such a comment is written, the code is changed, by a name, a type or a move, until it says the thing itself.
- What the code cannot show is the reason: why it is this way, what was set aside, a constraint or a dependency that is defined elsewhere. That is written beside the code it is about, in the same edit, and only when a reader without the task's context would otherwise be misled.
- The reasons behind a task are in its task docs and stay there when it is archived. The project's documents do not follow individual tasks; they change when the design or the architecture changes, and a task touches them when its change makes a statement in them false.
- The reviewer reads the task docs together with the diff. It writes a reason only where the task docs state it and the code cannot show it; a question the docs leave open it reports, because it did not take part in the discussion.

## Why principle skills are named in AGENTS.md

- The workflow skills hold the process and the task docs. How to write code and documents is a separate choice that differs between projects and people, so those skills are named by the project.
- `bonsai init` writes a default list and the one skill it names, so a new install works without setup. Both are written once and then belong to the project: a skill that `update` managed could not be removed without a conflict at every update.
- `AGENTS.md` carries the names because the main session and every subagent already read it, the same way a project states its verification command and its branch convention.
- Set aside: a Bonsai config file, which adds a format and code to read it for what one line of prose says; and a pointer written into each step that could use a skill, which is more places to keep in step.
- The workflow keeps no short version of a principle skill's rules: an instruction is written in one place.

## Why one entry point and one hook line

- One entry point rather than a command per phase. The status decides which skill runs next, so the user has nothing to remember about phases:
  - `/bonsai-start` does it when a session takes up a task.
  - The session hook does it when a bound session starts again, naming the skill to run.
  - Inside a session, the running skill names the next at its end.
- The hook does little: it fires only at session boundaries, never on every turn. A line on every turn would be repeated with every prompt, for a status that changes only a few times in a task.
- The hook line is an instruction when a session has no task and a pointer when it has one: the question is asked from the line, and what to do once a task exists is written once, in the phase skills.

## Boundaries

- The scope rules, what these pages leave out, are in [index.md](index.md#scope); this page adds none of its own.
