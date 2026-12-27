package assets

import (
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	docReviewer   = "bonsai-doc-reviewer" // the read-only second reader bonsai-plan dispatches
	readOnlyRule  = "Change nothing"      // what the doc reviewer's definition must say of itself
	processFormat = "Process: coder: <"   // how prd.md's first line begins
)

// processContract lists the ways the assets under fsys still disagree with the
// process-line contract; a clean set returns nil. Checked in order: the doc
// reviewer's definition says it changes nothing; bonsai-plan spells out the
// process line; bonsai-plan dispatches the doc reviewer before its first
// `bonsai task advance`. The literals are all a test can see — behavior is
// review's to hold.
func processContract(fsys fs.FS) []string {
	var problems []string
	if p := lacks(fsys, agentPath(docReviewer), readOnlyRule); p != "" {
		problems = append(problems, p)
	}
	if p := lacks(fsys, skillPath("bonsai-plan"), processFormat); p != "" {
		problems = append(problems, p)
	}
	if p := docReviewBeforeAdvance(fsys); p != "" {
		problems = append(problems, p)
	}
	return problems
}

// docReviewBeforeAdvance returns the problem with bonsai-plan's doc review:
// "" when it names the doc reviewer and does so before its first
// `bonsai task advance`.
func docReviewBeforeAdvance(fsys fs.FS) string {
	path := skillPath("bonsai-plan")
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return path + ": " + err.Error()
	}
	skill := string(data)
	review, advance := strings.Index(skill, docReviewer), strings.Index(skill, advanceCmd)
	switch {
	case review < 0:
		return path + ": no " + docReviewer
	case advance < 0 || review > advance:
		return path + ": " + docReviewer + " after " + advanceCmd
	}
	return ""
}

// TestProcessContract runs the guard against the embedded assets as shipped,
// then against fixtures that break a rule each on an otherwise clean set. A
// check reading the wrong path would pass silently, so the counterexamples —
// a doc reviewer that edits, a plan skill without the process line, one that
// reviews the docs after advancing — show every rule bites.
func TestProcessContract(t *testing.T) {
	t.Run("embedded assets", func(t *testing.T) {
		wantProcessProblems(t, FS(), nil)
	})

	t.Run("doc reviewer edits", func(t *testing.T) {
		set := processCleanSet()
		set[agentPath(docReviewer)] = mapFile("fix the docs where they fall short.\n")
		wantProcessProblems(t, set, []string{
			agentPath(docReviewer) + ": no " + readOnlyRule,
		})
	})

	t.Run("plan skill omits the process line", func(t *testing.T) {
		set := processCleanSet()
		set[skillPath("bonsai-plan")] = mapFile("5. dispatch the `" + docReviewer + "`.\n7. only on approval run `" + advanceCmd + "`.\n")
		wantProcessProblems(t, set, []string{
			skillPath("bonsai-plan") + ": no " + processFormat,
		})
	})

	t.Run("plan skill reviews the docs after advancing", func(t *testing.T) {
		set := processCleanSet()
		set[skillPath("bonsai-plan")] = mapFile("## The process line\n\nfirst line: `" + processFormat + " · doc-reviewer: dispatch`.\n7. only on approval run `" + advanceCmd + "`.\n8. dispatch the `" + docReviewer + "`.\n")
		wantProcessProblems(t, set, []string{
			skillPath("bonsai-plan") + ": " + docReviewer + " after " + advanceCmd,
		})
	})
}

// processCleanSet is an asset set that satisfies processContract: bonsai-plan
// with the process line spelled out and the doc reviewer dispatched ahead of
// its advance, and the doc reviewer's definition saying it changes nothing.
func processCleanSet() fstest.MapFS {
	return fstest.MapFS{
		skillPath("bonsai-plan"): mapFile("## The process line\n\nfirst line: `" + processFormat + " · doc-reviewer: dispatch`.\n5. dispatch the `" + docReviewer + "`.\n7. only on approval run `" + advanceCmd + "`.\n"),
		agentPath(docReviewer):   mapFile("- " + readOnlyRule + ": no file written.\n"),
	}
}

// wantProcessProblems fails unless processContract reports exactly want.
func wantProcessProblems(t *testing.T, fsys fs.FS, want []string) {
	t.Helper()
	if got := processContract(fsys); !reflect.DeepEqual(got, want) {
		t.Errorf("processContract = %q, want %q", got, want)
	}
}
