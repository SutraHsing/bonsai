package assets

import (
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	agentsDir    = ".claude/agents"
	reviewTarget = "git diff <base>"   // the reviewer's audit target, pinned to the base commit
	staleTarget  = "working-tree diff" // the target before the base commit: empty once the work is committed
	branchSettle = "branch convention" // bonsai-plan settling where the work lands
)

func agentPath(name string) string { return agentsDir + "/" + name + ".md" }

// baseContract lists the ways the assets under fsys still disagree with the
// task-base contract; a clean set returns nil. Checked in order: the reviewer
// agent audits `git diff <base>`; the review skill names the base commit; no
// bonsai-* skill or agent carries the pre-base "working-tree diff"; bonsai-plan
// settles the branch convention before its first `bonsai task advance`. The
// literals are all a test can see — behavior is review's to hold.
func baseContract(fsys fs.FS) []string {
	var problems []string
	if p := lacks(fsys, agentPath("bonsai-reviewer"), reviewTarget); p != "" {
		problems = append(problems, p)
	}
	if p := lacks(fsys, skillPath("bonsai-review"), "base commit"); p != "" {
		problems = append(problems, p)
	}
	problems = append(problems, staleWording(fsys, skillsDir, skillPath)...)
	problems = append(problems, staleWording(fsys, agentsDir, func(name string) string { return agentsDir + "/" + name })...)
	if p := settleBeforeAdvance(fsys); p != "" {
		problems = append(problems, p)
	}
	return problems
}

// lacks returns the problem with path not carrying phrase — "" when it does,
// the read error when it cannot be read.
func lacks(fsys fs.FS, path, phrase string) string {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return path + ": " + err.Error()
	}
	if !strings.Contains(string(data), phrase) {
		return path + ": no " + phrase
	}
	return ""
}

// staleWording lists the bonsai-* entries under dir — each read at the path
// file builds from its name — that still say "working-tree diff". Other
// entries under dir are imported, not ours, and left alone.
func staleWording(fsys fs.FS, dir string, file func(name string) string) []string {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return []string{dir + ": " + err.Error()}
	}
	var problems []string
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "bonsai-") {
			continue
		}
		path := file(e.Name())
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			problems = append(problems, path+": "+err.Error())
		} else if strings.Contains(string(data), staleTarget) {
			problems = append(problems, path+": still says "+staleTarget)
		}
	}
	return problems
}

// settleBeforeAdvance returns the problem with bonsai-plan's branch check:
// "" when it names the branch convention and does so before its first
// `bonsai task advance`.
func settleBeforeAdvance(fsys fs.FS) string {
	path := skillPath("bonsai-plan")
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return path + ": " + err.Error()
	}
	skill := string(data)
	settle, advance := strings.Index(skill, branchSettle), strings.Index(skill, advanceCmd)
	switch {
	case settle < 0:
		return path + ": no " + branchSettle
	case advance < 0 || settle > advance:
		return path + ": " + branchSettle + " after " + advanceCmd
	}
	return ""
}

// TestTaskBaseContract runs the guard against the embedded assets as shipped,
// then against fixtures that break a rule each on an otherwise clean set. A
// check reading the wrong path would pass silently, so the counterexamples —
// the stale wording in a skill and in an agent, the plan rule's two halves —
// show every rule bites.
func TestTaskBaseContract(t *testing.T) {
	t.Run("embedded assets", func(t *testing.T) {
		wantBaseProblems(t, FS(), nil)
	})

	t.Run("reviewer omits git diff <base>", func(t *testing.T) {
		set := baseCleanSet()
		set[agentPath("bonsai-reviewer")] = mapFile("audit `git diff`.\n")
		wantBaseProblems(t, set, []string{
			agentPath("bonsai-reviewer") + ": no " + reviewTarget,
		})
	})

	t.Run("review skill omits the base commit", func(t *testing.T) {
		set := baseCleanSet()
		set[skillPath("bonsai-review")] = mapFile("2. it audits the diff.\n")
		wantBaseProblems(t, set, []string{
			skillPath("bonsai-review") + ": no base commit",
		})
	})

	t.Run("a skill and an agent still say working-tree diff", func(t *testing.T) {
		set := baseCleanSet()
		set[skillPath("bonsai-code")] = mapFile("3. audit the " + staleTarget + ".\n")
		set[agentPath("bonsai-coder")] = mapFile("audit the " + staleTarget + ".\n")
		wantBaseProblems(t, set, []string{
			skillPath("bonsai-code") + ": still says " + staleTarget,
			agentPath("bonsai-coder") + ": still says " + staleTarget,
		})
	})

	t.Run("plan skill omits the branch convention", func(t *testing.T) {
		set := baseCleanSet()
		set[skillPath("bonsai-plan")] = mapFile("6. pick a branch.\n7. only on approval run `" + advanceCmd + "`.\n")
		wantBaseProblems(t, set, []string{
			skillPath("bonsai-plan") + ": no " + branchSettle,
		})
	})

	t.Run("plan skill settles the branch after advancing", func(t *testing.T) {
		set := baseCleanSet()
		set[skillPath("bonsai-plan")] = mapFile("6. only on approval run `" + advanceCmd + "`.\n7. follow the " + branchSettle + ".\n")
		wantBaseProblems(t, set, []string{
			skillPath("bonsai-plan") + ": " + branchSettle + " after " + advanceCmd,
		})
	})
}

// baseCleanSet is an asset set that satisfies baseContract: the phase skills
// and bonsai-start, the coder and reviewer agents, each carrying the phrase
// its rule pins — bonsai-plan with the branch convention ahead of its
// advance — plus an imported skill carrying the stale wording the rule must
// leave alone.
func baseCleanSet() fstest.MapFS {
	set := fstest.MapFS{}
	for _, name := range append([]string{"bonsai-start"}, phaseSkills...) {
		set[skillPath(name)] = mapFile("nothing pinned here\n")
	}
	set[skillPath("bonsai-plan")] = mapFile("6. follow the " + branchSettle + ".\n7. only on approval run `" + advanceCmd + "`.\n")
	set[skillPath("bonsai-review")] = mapFile("2. it audits everything since the base commit.\n")
	set[skillPath("writing-for-agents")] = mapFile("the " + staleTarget + " is theirs, not ours.\n")
	set[agentPath("bonsai-coder")] = mapFile("codes the checklist.\n")
	set[agentPath("bonsai-reviewer")] = mapFile("audit `" + reviewTarget + "`.\n")
	return set
}

// wantBaseProblems fails unless baseContract reports exactly want.
func wantBaseProblems(t *testing.T, fsys fs.FS, want []string) {
	t.Helper()
	if got := baseContract(fsys); !reflect.DeepEqual(got, want) {
		t.Errorf("baseContract = %q, want %q", got, want)
	}
}
