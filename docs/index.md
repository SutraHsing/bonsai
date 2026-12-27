# Bonsai design docs

## Catalog

| Doc | What it covers | Open when |
| --- | --- | --- |
| [design-decisions.md](design-decisions.md) | The principle the workflow follows as models grow stronger, and the reasons behind its parts — the subagents, the task artifacts and which are optional, where a reason lives, the entry point and the session hook — and the alternatives set aside. | Before changing a skill, an agent definition, the task docs or the hook, or before proposing a design that may already have been tried. |

## Scope

- Keep what the code cannot show in one place and what changes slowly: the reason behind a design and the alternatives that were set aside.
- Leave out what the workflow is and how to run it. README has the phases and the artifacts, the skills have their rules, `AGENTS.md` has what a session must do, and a choice made at one implementation belongs in a comment beside it.
- Leave out inventories and implementation detail: commands and flags, files, config keys, the wording of a skill or an agent, and how anything is built inside.
- Code anchors are optional: omit one when the package layout makes the place evident. When one is truly needed, name a package; a file or a symbol only when necessary, and never a line number.
- One fact, one page: another page links to it rather than repeating it.
- No dates, and nothing true only for a while; a requirement that holds only until a change lands belongs in that task's docs.

## Maintenance

The code changes with every version and shows what it does now; the reasons behind it change only when the design itself changes, and they are written here. A change to the code is judged against these pages: it follows them, or it edits them on purpose. A statement about what the code does is checked against the code; the rule is in [AGENTS.md](../AGENTS.md).

### How to change these docs

- Treat these pages as nearly immutable, hand-reviewed design references: show the developer every added or changed line, and wait for the line-by-line review before committing; a generated draft is not ready until that review is done.
- Verify a new or changed statement against the code first.
- Write only a settled reason; one still being decided waits.
- When adding, renaming or deleting a doc, update the catalog in the same change, and delete a doc rather than leaving it stale.
- Every doc opens with the shortcut disclaimer pointing back here.
- Follow the `writing-for-agents` skill.
