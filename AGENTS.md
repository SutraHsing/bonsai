# Bonsai — Agent Guide

Bonsai is an agent-native workflow toolkit (Go CLI + agent assets). It is shaped by
light intervention: skills / commands / subagents / AGENTS.md as the interface, and
workflow knowledge kept inline in the codebase rather than in external spec trees.

## Working on this repo

- Build: `go build ./...`
- Test: `go test ./...`
- Vet: `go vet ./...`
- CLI entrypoint: `cmd/bonsai`

## Conventions

- Keep dependencies minimal; stdlib first.
- Documentation lives inline: code comments and this file, not separate spec trees.
- Hooks are a last resort; prefer native agent mechanisms.
- Match the surrounding code style; comment density follows the code, not a template.
