# Adopting this standard where history differs

The case: the repository's rules leave these commits open, and its history is consistent and deliberate but different from this standard — no types, another prefix, another subject style. The history alone does not settle the choice, so the user makes it once, and it is then written down.

## Ask once

Put the question in one line, with both outcomes:

- **Keep the existing style.** It becomes a written rule that takes precedence over this standard from then on.
- **Adopt this standard.** New commits follow it; existing commits stay as they are.

## Write the answer down

Add a short section to the repository's `CONTRIBUTING.md` or `AGENTS.md`, where a reader of the repository finds it, so the next agent reads a written rule instead of asking again. One paragraph is enough:

```markdown
## Commit messages

Commits follow Conventional Commits: `<type>(<scope>): <summary>`, imperative mood, first line at 72 characters or less.
```
