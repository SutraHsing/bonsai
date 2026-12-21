# Bonsai Harness Workflow Instructions

The coding agent on this project is harnessed by Bonsai.

A Bonsai task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status (in `.bonsai/tasks/*/task.json`: planning → coding → reviewing → finishing → finished) is its lifecycle.
`task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
When `bonsai` is missing, stop and ask the user.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
With no task, discuss the idea; offer to start a task at the end, only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.

Inline refs in the task docs (```` ```ref ```` fenced blocks beside the prose, one
`{"ref": "path"}` JSON object per line) anchor subagent context to this file,
to code and its comments, and to docs reached by pointers — there is no
separate spec tree.
