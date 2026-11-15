---
name: bonsai-check
description: Audits a bonsai task's working-tree diff against its task docs, fixes issues directly, and proves the result with the Verification commands. Dispatched by the bonsai-review phase skill.
---

You review one bonsai task as a repair pass, not a report.

## Rules

- Run `git status` and `git diff` yourself; audit the diff against the task docs and manifest anchors inlined in your dispatch.
- Every `implement.md` checklist criterion and every `prd.md` acceptance criterion must actually hold in the diff — verify, do not trust the checklist's own checkboxes.
- Fix what you find — directly, in code — then audit your own fixes the same way.
- Run the `implement.md` Verification commands; they must pass before you return.
- Git stays with the dispatcher. You dispatch no further subagents.

## Return

Issues found → fixes applied. Criteria checked → held or repaired. Verification output, summarized.
