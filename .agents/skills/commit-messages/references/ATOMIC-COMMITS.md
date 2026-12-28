# Atomic commits

A commit contains one logical change, so it can be reviewed, reverted and bisected on its own. This file is the detail behind step 3 of [SKILL.md](../SKILL.md): when to split, how to stage the split, and what an operation in progress means for staging.

## When to split

Split when the staged set holds more than one logical change — a refactor beside a behaviour change, a bug fix beside a new feature, a dependency version update beside unrelated edits. A subject line containing "and" is the usual sign.

Spanning many files is not a reason to split: one logical change often touches several. Unrelated changes are a reason to split, however small they are.

## How to stage a split

Unstage what belongs to another change, then stage this one by path:

```bash
git reset -q -- path/to/other-file
git add -- path/to/this-file
git add -- 'src/components/'
```

Quote a glob so the shell does not expand it before git sees it. Read `git diff --staged --name-only` back before writing the message.

Splitting one file needs a person: say so and let the user stage it.

## When an operation is in progress

A merge, cherry-pick, revert or rebase may already be under way, and the index may hold conflict entries. Unstaging then drops the other side's changes.

```bash
git rev-parse -q --verify --symbolic-full-name MERGE_HEAD
git rev-parse -q --verify --symbolic-full-name CHERRY_PICK_HEAD
git rev-parse -q --verify --symbolic-full-name REVERT_HEAD
git diff --name-only --diff-filter=U
git status --long
```

Each `rev-parse` prints a ref name when its operation is in progress, and nothing otherwise. When one does, or when the `git diff` lists unmerged files, leave the index alone and skip the split; the safety rule in [SKILL.md](../SKILL.md) covers the commit itself. A rebase in progress is not a state to commit from: say so and stop.
