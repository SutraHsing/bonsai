#!/bin/sh
# Applies implement.md's labelled verbatim blocks to a fresh clone of the repository, then prints
# what each locally checkable acceptance criterion of prd.md sees. AC8 and AC9 are simulated here;
# AC10 needs the landed GitHub run. A failed step prints FAILED rather than ending the run. Reads the task directory;
# writes only inside a throwaway clone. Usage: dry-run.sh <repo root> <task dir>
set -eu
repo=$1; task=$2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone -q --no-hardlinks "$repo" "$tmp/wt"
cd "$tmp/wt"
python3 - "$task/implement.md" <<'PY'
import pathlib, re, sys
imp = pathlib.Path(sys.argv[1]).read_text()
blocks = {m.group(1): m.group(2) for m in re.finditer(r"^ {3}```\w+ (\S.*?)\n(.*?)^ {3}```$", imp, re.S | re.M)}
need = ["scripts/verify.sh", "bonsai-plan step 1", ".claude/agents/bonsai-coder.md", ".claude/agents/bonsai-reviewer.md", "AGENTS.md", "docs/design-decisions.md", ".github/workflows/ci.yml"]
missing = [n for n in need if n not in blocks]
assert not missing, f"blocks not found: {missing}"
B = {k: "\n".join(l[3:] if l.startswith("   ") else l for l in v.split("\n")) for k, v in blocks.items()}
pathlib.Path("scripts").mkdir(exist_ok=True)
pathlib.Path("scripts/verify.sh").write_text(B["scripts/verify.sh"])
s = pathlib.Path(".agents/skills/bonsai-plan/SKILL.md").read_text()
s = s.replace("1. **Interview one question at a time.**", B["bonsai-plan step 1"].rstrip("\n") + "\n\n2. **Interview one question at a time.**", 1)
item3 = imp[imp.index("3. **bonsai-plan"):imp.index("判据：验收 4。")]
for old, new in re.findall(r"^\s*- [^`\n]+：`(.*?)` → `(.*?)`$", item3, re.S | re.M):
    old, new = old.replace("\\`", "`"), new.replace("\\`", "`")
    assert s.count(old) == 1, old[:50]
    s = s.replace(old, new, 1)
for a, b in (("2. **Design only at boundaries.**", "3. **Design only at boundaries.**"), ("3. **Write `implement.md`.**", "4. **Write `implement.md`.**"), ("4. **Embed refs beside the prose.**", "5. **Embed refs beside the prose.**"), ("5. **Review the docs where the process line says so.**", "6. **Review the docs where the process line says so.**"), ("6. **Settle where the work lands.**", "7. **Settle where the work lands.**"), ("7. **Advance on approval.**", "8. **Advance on approval.**")):
    assert a in s, a
    s = s.replace(a, b, 1)
pathlib.Path(".agents/skills/bonsai-plan/SKILL.md").write_text(s)
p = pathlib.Path(".claude/agents/bonsai-coder.md"); s = p.read_text(); anchor = "- The task directory is read-only:"
assert anchor in s; p.write_text(s.replace(anchor, B[".claude/agents/bonsai-coder.md"].rstrip("\n") + "\n" + anchor, 1))
p = pathlib.Path(".claude/agents/bonsai-reviewer.md"); s = p.read_text()
old = "- Run the `implement.md` Verification commands; they must pass before you return."
assert old in s
s = s.replace(old, B[".claude/agents/bonsai-reviewer.md"].rstrip("\n"), 1).replace("proves the result with the Verification commands", "proves the result with the project's verification and the Verification commands", 1)
p.write_text(s)
p = pathlib.Path("AGENTS.md"); s = p.read_text(); anchor = "- Match the surrounding code style; comment density follows the code, not a template.\n"
assert anchor in s; p.write_text(s.replace(anchor, anchor + B["AGENTS.md"], 1))
p = pathlib.Path("docs/design-decisions.md"); s = p.read_text(); anchor = "What remained is the rule in bonsai-plan.\n"
assert anchor in s; p.write_text(s.replace(anchor, anchor + B["docs/design-decisions.md"], 1))
p = pathlib.Path(".github/workflows/ci.yml"); s = p.read_text(); i = s.index("      - name: Check formatting")
p.write_text(s[:i] + B[".github/workflows/ci.yml"])
print("applied 7 labelled blocks")
PY
chmod +x scripts/verify.sh
git add -A >/dev/null; git -c user.email=dry@run -c user.name=dryrun commit -q -m dry-run
echo "== AC2"; sh "$task/scripts/scratch-fail.sh" "$tmp/wt" || echo "(scenario script failed)"
echo "== AC3"; grep -nE 'run:|shell:' .github/workflows/ci.yml; grep -nE 'go (vet|build|test)|gofmt|node --test' .github/workflows/ci.yml || echo "no commands left in ci.yml"
echo "== AC4"; echo "old wording count: $(grep -c 'build, tests, format, generated files' .agents/skills/bonsai-plan/SKILL.md)"; echo "steps:"; grep -nE '^[0-9]\. \*\*' .agents/skills/bonsai-plan/SKILL.md | cut -c1-50
for phrase in "verifies its own change on top of the checks the project already has" "Look for those checks before writing the criteria" "where the project has one" "must work on its own in a fresh shell" "the project's checks are not repeated here" "when step 3 writes one"; do echo "[$phrase] $(grep -c "$phrase" .agents/skills/bonsai-plan/SKILL.md)"; done; echo "[when step 2 writes one] (want 0) $(grep -c 'when step 2 writes one' .agents/skills/bonsai-plan/SKILL.md)"
echo "== AC5"; for phrase in "run the project's verification" "do not repair that file" "If the project has no such command"; do echo "[$phrase] $(grep -c "$phrase" .claude/agents/bonsai-coder.md) $(grep -c "$phrase" .claude/agents/bonsai-reviewer.md)"; done; echo "description: $(grep -c "proves the result with the project's verification" .claude/agents/bonsai-reviewer.md)"; echo "old line left: $(grep -c 'Run the .implement.md. Verification commands;' .claude/agents/bonsai-reviewer.md)"
echo "added lines naming AGENTS.md in the three shipped texts (want 0): $(git diff HEAD~1 -- .agents/skills/bonsai-plan/SKILL.md .claude/agents/bonsai-coder.md .claude/agents/bonsai-reviewer.md | grep '^+' | grep -c 'AGENTS.md')"
echo "== AC6"; git diff HEAD~1 --numstat -- AGENTS.md; grep -n 'scripts/verify.sh' AGENTS.md | cut -c1-140; echo "whole-project phrase: $(grep -c 'runs the checks for the whole project' AGENTS.md)"; echo "lists the five checks (want 0): $(grep -c 'formatting, .go vet' AGENTS.md)"
echo "== AC7"; git diff HEAD~1 --numstat -- docs/design-decisions.md; echo "index.md diff lines: $(git diff HEAD~1 -- docs/index.md | wc -l | tr -d ' ')"; echo "README diff lines (want 0): $(git diff HEAD~1 -- README.md | wc -l | tr -d ' ')"
echo "== AC8 (installed copies untouched before generate)"; git status --short -- .zcode .opencode .codex .minimax || true; echo "(end AC8)"
echo "== AC9 scope, changed files outside the plan:"; git diff HEAD~1 --name-only | grep -vE '^(scripts/verify.sh|\.github/workflows/ci\.yml|\.agents/skills/bonsai-plan/SKILL\.md|\.claude/agents/bonsai-(coder|reviewer)\.md|AGENTS\.md|docs/design-decisions\.md)$' || echo "none"
echo "== AC1 (after go generate)"; go generate ./internal/assets || echo "go generate FAILED"; if sh scripts/verify.sh > o 2>&1; then status=0; else status=$?; fi; echo "exit $status"; grep '^verify\.sh: gofmt .* · ' o; echo "headings: $(grep -c '^== ' o)"; rm o
