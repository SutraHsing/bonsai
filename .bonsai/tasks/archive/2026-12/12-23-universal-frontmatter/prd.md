Process: prd.md + implement.md · doc review: skipped (test-only guard, no new contract) · code review: dispatch

# PRD — Universal frontmatter guard for skills and agents

## Goal

The five bonsai phase skill descriptions used a colon followed by a space in their
YAML frontmatter (e.g. `Planning a task: interview the user`), which strict YAML
parsers reject — MCode dropped all five skills for that reason. Those descriptions
were already converted to an em dash (` — `) in commit 00b357c (landed with the
12-22-mcode-hooks task), keeping the meaning and leaving one plain-scalar form
every coding agent parses. No further prose change is needed.

This task adds the regression guard: a test that keeps every shipped Markdown
asset's frontmatter inside that universal YAML subset, so a future edit cannot
reintroduce `: ` or another parser-specific construct without failing the suite.

## Non-goals

- No edits to skill or agent prose.
- No new platform assets, no runtime code, no YAML dependency in Go (stdlib only).

```ref
{"ref": "internal/assets/assets.go#FS", "reason": "embedded asset tree the guard walks"}
{"ref": "internal/assets/skills_test.go#TestSkillsWriteTaskJSONViaCLI", "reason": "existing test style: shipped assets plus counterexample fixtures"}
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "why OpenCode/ZCode agent markdown copies carry frontmatter too"}
```

## Acceptance criteria

1. A new test in `internal/assets` passes against the shipped embedded assets:
   every `SKILL.md` and every Markdown file under an `agents/` directory in `FS()`
   has frontmatter whose every non-empty line is a single-line `key: value` plain
   scalar with `name` and `description` present.
2. The same test proves each rule bites through failing fixtures: a `: ` inside a
   value, a ` #` comment marker, a value starting with a YAML indicator character,
   a missing closing `---`, a missing `description`, and a continuation line.
3. `go test ./internal/assets` passes; `go build ./... && go vet ./... && go test
   -count=1 ./...` passes; `gofmt -l cmd internal` is empty; `go generate
   ./internal/assets` leaves no diff.
4. No shipped prose changes: `git diff --name-only main -- .agents .claude .opencode
   .zcode internal/assets/tree` is empty.
