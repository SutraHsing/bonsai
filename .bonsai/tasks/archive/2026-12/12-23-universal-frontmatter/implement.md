# Implement — Universal frontmatter guard for skills and agents

1. **Frontmatter guard test**: add `internal/assets/frontmatter_test.go`.
   - `frontmatterProblems(fsys fs.FS) []string` walks `fsys`; it inspects every
     `SKILL.md` and every `*.md` whose path contains `/agents/`. Each inspected
     file must start with `---`, end its frontmatter at a `---` line, and have
     each non-empty frontmatter line be `key: value` where `value` is a non-empty
     plain scalar with no `: `, no ` #`, and no leading YAML indicator character
     (`-?:,[]{}#&*!|>'"%@\``). `name` and `description` must both be present.
   - `TestShippedFrontmatterUniversalYAML` has a subtest running against `FS()`
     expecting no problems, and counterexample subtests using `fstest.MapFS` each
     introducing one violation and expecting the matching problem string.
   ```ref
   {"ref": "internal/assets/skills_test.go#TestSkillsWriteTaskJSONViaCLI", "reason": "counterexample fixture and wantProblems style to follow"}
   {"ref": "internal/assets/assets.go#FS", "reason": "the embedded tree the shipped-assets subtest uses"}
   ```
   判据：PRD 验收 1、2 的测试通过。

2. **Full verification**: run the commands in Verification below and confirm the
   emitted output matches.
   判据：PRD 验收 3、4。

## Verification

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # all pass
go generate ./internal/assets && git status --porcelain -- internal/assets/tree                     # no output
go test ./internal/assets -run TestShippedFrontmatterUniversalYAML -v                              # PASS
git diff --name-only main -- .agents .claude .opencode .zcode internal/assets/tree                 # no output
```

Success against PRD acceptance criteria 1–4 is verified by the four commands above.

## Rollback

- Remove `internal/assets/frontmatter_test.go` (the only new file); no generated or
  shipped files are touched.

## Dispatcher notes

- Worktree: `../bonsai-worktrees/12-23-universal-frontmatter` on branch `universal-frontmatter`.
- Code review is `dispatch` (process line); use a reviewer subagent on the diff.

- Landing: reviewer subagent found no issues; commit def285f fast-forwarded onto main; worktree and branch removed after archive.
