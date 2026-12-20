package assets

import (
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	skillsDir  = ".agents/skills"
	advanceCmd = "bonsai task advance"
	newCmd     = "bonsai task new"
)

// phaseSkills are the skills that move a task; each runs bonsai task advance.
var phaseSkills = []string{"bonsai-plan", "bonsai-code", "bonsai-review", "bonsai-finish"}

func skillPath(name string) string { return skillsDir + "/" + name + "/SKILL.md" }

// taskJSONWriters lists the ways the assets under fsys or the harness block
// still write task.json by hand; a clean set returns nil. Checked in order:
// every phase skill runs bonsai task advance; bonsai-start runs bonsai task
// new and no other bonsai-* skill does (the entry skill is where a task
// opens); no bonsai-* skill carries a "status": literal (other skills under
// .agents/skills are imported, not ours); the harness block names both
// commands. The literal is all a test can see of a hand edit — prose that
// says "set the status" without the JSON is review's to catch.
func taskJSONWriters(fsys fs.FS, harness string) []string {
	var problems []string
	for _, name := range phaseSkills {
		path := skillPath(name)
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			problems = append(problems, path+": "+err.Error())
			continue
		}
		if !strings.Contains(string(data), advanceCmd) {
			problems = append(problems, path+": no "+advanceCmd)
		}
	}
	if p := lacks(fsys, skillPath("bonsai-start"), newCmd); p != "" {
		problems = append(problems, p)
	}
	entries, err := fs.ReadDir(fsys, skillsDir)
	if err != nil {
		problems = append(problems, skillsDir+": "+err.Error())
	} else {
		for _, e := range entries {
			if !e.IsDir() || !strings.HasPrefix(e.Name(), "bonsai-") {
				continue
			}
			path := skillPath(e.Name())
			data, err := fs.ReadFile(fsys, path)
			if err != nil {
				problems = append(problems, path+": "+err.Error())
				continue
			}
			skill := string(data)
			if e.Name() != "bonsai-start" && strings.Contains(skill, newCmd) {
				problems = append(problems, path+": opens the task")
			}
			if strings.Contains(skill, `"status":`) {
				problems = append(problems, path+`: hand-edits "status":`)
			}
		}
	}
	for _, cmd := range []string{newCmd, advanceCmd} {
		if !strings.Contains(harness, cmd) {
			problems = append(problems, "harness block: no "+cmd)
		}
	}
	return problems
}

// TestSkillsWriteTaskJSONViaCLI runs the guard against the embedded assets
// as shipped, then against fixtures that break a rule each on an otherwise
// clean set: a check reading the wrong path would pass silently, so only the
// counterexamples show every rule bites.
func TestSkillsWriteTaskJSONViaCLI(t *testing.T) {
	t.Run("embedded assets", func(t *testing.T) {
		wantProblems(t, FS(), HarnessBlock(), nil)
	})

	t.Run("phase skills skip the CLI", func(t *testing.T) {
		set := cleanSet()
		set[skillPath("bonsai-plan")] = mapFile(strings.Replace(cleanSkill("bonsai-plan"), advanceCmd, "edit task.json", 1))
		set[skillPath("bonsai-finish")] = mapFile(strings.Replace(cleanSkill("bonsai-finish"), advanceCmd, "edit task.json", 1))
		wantProblems(t, set, cleanHarness, []string{
			skillPath("bonsai-plan") + ": no " + advanceCmd,
			skillPath("bonsai-finish") + ": no " + advanceCmd,
		})
	})

	t.Run("start skill skips task new", func(t *testing.T) {
		set := cleanSet()
		set[skillPath("bonsai-start")] = mapFile(strings.Replace(cleanSkill("bonsai-start"), newCmd, "mkdir", 1))
		wantProblems(t, set, cleanHarness, []string{
			skillPath("bonsai-start") + ": no " + newCmd,
		})
	})

	t.Run("another skill opens the task", func(t *testing.T) {
		set := cleanSet()
		set[skillPath("bonsai-plan")] = mapFile(cleanSkill("bonsai-start") + cleanSkill("bonsai-plan"))
		wantProblems(t, set, cleanHarness, []string{
			skillPath("bonsai-plan") + ": opens the task",
		})
	})

	t.Run("a skill hand-edits status", func(t *testing.T) {
		set := cleanSet()
		set[skillPath("bonsai-start")] = mapFile(cleanSkill("bonsai-start") + "2. set \"status\": \"coding\" in task.json.\n")
		wantProblems(t, set, cleanHarness, []string{
			skillPath("bonsai-start") + `: hand-edits "status":`,
		})
	})

	t.Run("harness omits the commands", func(t *testing.T) {
		wantProblems(t, cleanSet(), "task.json holds the status.\n", []string{
			"harness block: no " + newCmd,
			"harness block: no " + advanceCmd,
		})
	})
}

// cleanSkill is a SKILL.md body that moves the task through the CLI:
// bonsai-start opens the task, a phase skill advances it.
func cleanSkill(name string) string {
	if name == "bonsai-start" {
		return "1. run `" + newCmd + " <slug> <title>`.\n"
	}
	return "3. only on approval run `" + advanceCmd + " <slug>`.\n"
}

const cleanHarness = "run `" + newCmd + "` and `" + advanceCmd + "`.\n"

// cleanSet is an asset set that satisfies every rule: the four phase skills
// plus bonsai-start, and an imported skill carrying the "status": literal
// the rule must leave alone.
func cleanSet() fstest.MapFS {
	set := fstest.MapFS{}
	for _, name := range append([]string{"bonsai-start"}, phaseSkills...) {
		set[skillPath(name)] = mapFile(cleanSkill(name))
	}
	set[skillPath("writing-for-agents")] = mapFile("see `{\"status\": \"planning\"}`\n")
	return set
}

func mapFile(content string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(content)} }

// wantProblems fails unless taskJSONWriters reports exactly want.
func wantProblems(t *testing.T, fsys fs.FS, harness string, want []string) {
	t.Helper()
	if got := taskJSONWriters(fsys, harness); !reflect.DeepEqual(got, want) {
		t.Errorf("taskJSONWriters = %q, want %q", got, want)
	}
}
