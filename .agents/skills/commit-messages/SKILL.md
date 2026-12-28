---
name: commit-messages
description: Use when about to run git commit, when writing a commit message, or when splitting changes into commits — the repository's written rules first, then Conventional Commits with the staging, commit and verification steps.
---

# Commit messages

One format for every commit message, and one place that decides which rules apply: the repository's written rules when it has them, this standard when it does not.

## Which rules apply

1. **Written rules in the repository** take precedence over everything here — whatever the repository states about commits, in a config, a doc, a hook or a skill.
2. **This standard** applies to whatever those rules leave open.
3. **Observed history** — what `git log` shows — is evidence about rule 1, never a rule itself. History without types, or mixing two styles, means no convention was ever chosen: use this standard.

When history is consistent, deliberate and different from this standard, and nothing is written down, ask the user once which applies, then write the answer into the repository's rules — [references/ADOPTING.md](references/ADOPTING.md) has the question and the paragraph to add.

Never rewrite existing commits to fit a convention. It applies from the next commit on.

## Message format

```text
<type>(<scope>): <summary>

<body>

<footer>
```

The scope, the body and the footer are optional; without a scope write `<type>: <summary>`.

- Write the summary in the imperative mood, so the subject completes "If applied, this commit will …".
- Start the summary lowercase and leave the period off — it is a title, not a sentence.
- Keep the first line at 72 characters or less, prefix included.
- Leave one blank line between the summary and the body, and wrap the body at 72 characters.
- In the body, tell why, not what; the diff already shows what changed.
- Put issue references in the footer, never in the summary: `Refs: #456`, `Closes #123`, or the full URL when the reference should still read outside the hosting platform.

| Type | Use it for |
| --- | --- |
| `feat` | a new feature |
| `fix` | a bug fix |
| `docs` | documentation only |
| `style` | formatting only, no change to behaviour |
| `refactor` | a code change that is neither a feature nor a fix |
| `perf` | a performance improvement |
| `test` | new or changed tests |
| `build` | the build system or its dependencies |
| `ci` | the CI configuration |
| `chore` | other maintenance |
| `revert` | a revert of an earlier commit |

A breaking change takes `!` before the colon, or a `BREAKING CHANGE:` footer:

```text
feat(api)!: remove the v1 endpoints

BREAKING CHANGE: Clients must use the v2 endpoints.
```

## Steps

1. **Read the rules.** Look for a commitlint config, `CONTRIBUTING.md`, `AGENTS.md`, a commit template, a `commit-msg` hook and the repository's own skills; then read `git log --oneline -20` for the evidence. Settle which level applies to this commit.
2. **Read the changes.** `git status --porcelain`, `git diff --staged`, `git diff`. With nothing to commit, say so and stop.
3. **Stage one logical change.** A commit contains one logical change; when the staged set holds more, split it — [references/ATOMIC-COMMITS.md](references/ATOMIC-COMMITS.md) has the staging moves. Stage by path; `git add -p` and `git add -i` are interactive and need a person at the terminal.
4. **Write the message** from the staged diff: the type from the kind of change, the scope from the area it touches when the summary alone does not name it, the summary from what the change does.
5. **Commit** when the user asked for a commit; when they asked only for a message, stop here. Give each paragraph its own `-m`, or write a long message to a file and commit with `-F`.
6. **Check the result.** `git log -1 --stat` and `git status --porcelain`.

## Safety

- Keep hooks on: commit with the repository's hooks running, and fix what a failing hook reports rather than passing `--no-verify`.
- Leave pushed commits alone — no amend, rebase or reset on them.
- Push only when the user asks.
- Keep secrets out of commits: `.env` files, credentials, private keys.
- When a merge, cherry-pick or revert is in progress, commit with `--no-edit` so the message Git prepared survives.
