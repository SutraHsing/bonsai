---
name: bonsai-start
description: Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.
bonsai-distribute: true
---

The session's entry into the bonsai workflow.

1. **Establish the session task.**
   - Slug given (`/bonsai-start <slug>`): find it in `bonsai task list`; not found or ambiguous → say so, then show the list and wait for the choice.
   - No argument, and the session already names a task (hook line or conversation): that task.
   - No argument, no session task: show `bonsai task list` output — directory, status, title — alongside the option to start new work; wait for the choice.
   - New work: run `bonsai task new <slug> <title>` — with the slug and the title taken from the request; when the work cannot yet be named, ask the user about it first. It opens the task in `planning` and prints its directory; that is the session task. The command fails → say why, then show the list and wait for the choice.

   With the task settled — new or picked — bind it: `bonsai task bind <task>`. In MCode there is no session id in the environment: pass the `sessionId` from your context with `bonsai task bind --session <sessionId> <task>`. If binding fails because no session id is available, say so and continue without a binding.

2. **Route on the session task's status** (from the hook line, the list row, or `planning` for a new task):

   | status | phase skill |
   |---|---|
   | `planning` | bonsai-plan |
   | `coding` | bonsai-code |
   | `reviewing` | bonsai-review |
   | `finishing` | bonsai-finish |

3. State the route — task slug and phase — in one line, then continue in that skill.
