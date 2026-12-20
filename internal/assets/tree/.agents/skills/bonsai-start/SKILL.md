---
name: bonsai-start
description: Start this session's work on a bonsai task: establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.
---

The session's entry into the bonsai workflow.

1. **Establish the session task.**
   - Slug given (`/bonsai-start <slug>`): that task. Slug not found → say so, then fall through to the list.
   - No argument, and the session already names a task (hook line or conversation): that task.
   - No argument, no session task: list every unfinished task — slug, status, one-line title from `.bonsai/tasks/*/task.json` — alongside the option to start new work; wait for the choice.

2. **Route on the session task's status:**

   | status | phase skill |
   |---|---|
   | `planning` | bonsai-plan |
   | `implementing` | bonsai-implement |
   | `reviewing` | bonsai-review |
   | `finishing` | bonsai-finish |

3. State the route — task slug and phase — in one line, then proceed.
