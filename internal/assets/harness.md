# Bonsai Workflow Instructions

Work that changes this project is managed by a Bonsai task.
A task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status is its lifecycle: planning → coding → reviewing → finishing → finished.
Task files live in `.bonsai/tasks/<dir>/`; `task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
`bonsai task list` shows unfinished tasks.
When `bonsai` is missing, stop and ask the user.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.
