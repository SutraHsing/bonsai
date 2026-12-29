package assets

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"
)

// writeInstalled writes an asset at its resolved install path.
func writeInstalled(t *testing.T, dir, path, content string) {
	t.Helper()
	dst, err := assetPath(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	writeDiskAt(t, dst, content)
}

// readInstalled reads an asset from its resolved install path.
func readInstalled(t *testing.T, dir, path string) string {
	t.Helper()
	dst, err := assetPath(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// agentScenario sets up a fresh one-agent update project: the baseline
// records oldContent, disk holds diskContent, and the new embedded set holds
// newContent. A Claude selection also ships the keep skill so the link pass
// has a source.
func agentScenario(t *testing.T, path, oldContent, diskContent, newContent string, platforms []string) (string, fstest.MapFS, []File) {
	t.Helper()
	dir := t.TempDir()
	src := fstest.MapFS{path: mapFile(newContent)}
	files := []File{{Path: path, SHA256: sha256Hex([]byte(newContent))}}
	base := []File{{Path: path, SHA256: sha256Hex([]byte(oldContent))}}
	if slices.Contains(platforms, string(PlatformClaude)) {
		const skillPath = ".agents/skills/keep/SKILL.md"
		const skillData = "keep v1\n"
		skill := File{Path: skillPath, SHA256: sha256Hex([]byte(skillData))}
		src[skillPath] = mapFile(skillData)
		files = append(files, skill)
		base = append(base, skill)
		writeDisk(t, dir, skillPath, skillData)
	}
	writeInstalled(t, dir, path, diskContent)
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), platforms, base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	return dir, src, files
}

func manifestFileSHA(m manifest, path string) string {
	for _, f := range m.Files {
		if f.Path == path {
			return f.SHA256
		}
	}
	return ""
}

func TestUpdateAgentPreservesLocalFrontmatter(t *testing.T) {
	dataDir := isolateMCodeData(t)
	dir := t.TempDir()

	paths := []string{
		".claude/agents/worker.md",
		".opencode/agents/worker.md",
		".zcode/agents/worker.md",
		".minimax/agents/worker/agent.md",
	}
	v1 := map[string]string{
		".claude/agents/worker.md":        "---\nname: worker\ndescription: Worker v1.\n---\n\nOld body.\n",
		".opencode/agents/worker.md":      "---\nname: worker\ndescription: Worker v1.\nmode: subagent\n---\n\nOld body.\n",
		".zcode/agents/worker.md":         "---\nname: worker\ndescription: Worker v1.\n---\n\nOld body.\n",
		".minimax/agents/worker/agent.md": "---\nname: worker\ndescription: 'Worker v1.'\nx-mavis:\n  displayName: 'Worker'\n---\n\nOld body.\n",
	}
	v2 := map[string]string{
		".claude/agents/worker.md":        "---\nname: worker-v2\ndescription: Worker v2.\n---\n\nNew body line one.\nNew body line two.\n",
		".opencode/agents/worker.md":      "---\nname: worker-v2\ndescription: Worker v2.\nmode: subagent\n---\n\nNew body line one.\nNew body line two.\n",
		".zcode/agents/worker.md":         "---\nname: worker-v2\ndescription: Worker v2.\n---\n\nNew body line one.\nNew body line two.\n",
		".minimax/agents/worker/agent.md": "---\nname: worker-v2\ndescription: 'Worker v2.'\nx-mavis:\n  displayName: 'Worker'\n---\n\nNew body line one.\nNew body line two.\n",
	}
	disk := map[string]string{
		".claude/agents/worker.md":        "---\nname: worker\ndescription: Worker v1.\nmodel: local-model\nthoughtLevel: high\ncolor: blue\ninjectAgentsMd: true\nx-mavis:\n  displayName: local\ncustom-field: keep\n---\n\nOld body.\n",
		".opencode/agents/worker.md":      "---\nname: worker\ndescription: Worker v1.\nmode: subagent\nmodel: local-model\ncolor: blue\n---\n\nOld body.\n",
		".zcode/agents/worker.md":         "---\nname: worker\ndescription: Worker v1.\ncolor: blue\nmodel: local-model\nthoughtLevel: high\ninjectAgentsMd: true\n---\n\nOld body.\n",
		".minimax/agents/worker/agent.md": "---\nname: worker\ndescription: 'Worker v1.'\nmodel: local-model\nx-mavis:\n  displayName: 'Worker'\ncolor: blue\n---\n\nOld body.\n",
	}
	want := map[string]string{
		".claude/agents/worker.md":        "---\nname: worker-v2\ndescription: Worker v2.\nmodel: local-model\nthoughtLevel: high\ncolor: blue\ninjectAgentsMd: true\nx-mavis:\n  displayName: local\ncustom-field: keep\n---\n\nNew body line one.\nNew body line two.\n",
		".opencode/agents/worker.md":      "---\nname: worker-v2\ndescription: Worker v2.\nmode: subagent\nmodel: local-model\ncolor: blue\n---\n\nNew body line one.\nNew body line two.\n",
		".zcode/agents/worker.md":         "---\nname: worker-v2\ndescription: Worker v2.\ncolor: blue\nmodel: local-model\nthoughtLevel: high\ninjectAgentsMd: true\n---\n\nNew body line one.\nNew body line two.\n",
		".minimax/agents/worker/agent.md": "---\nname: worker-v2\ndescription: 'Worker v2.'\nmodel: local-model\nx-mavis:\n  displayName: 'Worker'\ncolor: blue\n---\n\nNew body line one.\nNew body line two.\n",
	}

	const skillPath = ".agents/skills/keep/SKILL.md"
	const skillData = "keep v1\n"
	skill := File{Path: skillPath, SHA256: sha256Hex([]byte(skillData))}
	src := fstest.MapFS{skillPath: mapFile(skillData)}
	files := []File{skill}
	base := []File{skill}
	writeDisk(t, dir, skillPath, skillData)
	for _, p := range paths {
		src[p] = mapFile(v2[p])
		files = append(files, File{Path: p, SHA256: sha256Hex([]byte(v2[p]))})
		base = append(base, File{Path: p, SHA256: sha256Hex([]byte(v1[p]))})
		writeInstalled(t, dir, p, disk[p])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"claude", "opencode", "zcode", "mcode"}, base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, paths) {
		t.Errorf("Files = %v, want %v", got, paths)
	}
	for _, f := range res.Files {
		if wantSHA := sha256Hex([]byte(v2[f.Path])); f.SHA256 != wantSHA {
			t.Errorf("%s SHA256 = %s, want embedded hash %s", f.Path, f.SHA256, wantSHA)
		}
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	for _, p := range paths {
		if got := readInstalled(t, dir, p); got != want[p] {
			t.Errorf("%s =\n%s\nwant\n%s", p, got, want[p])
		}
	}
	m := loadManifest(t, dir)
	if len(m.Files) != len(files) {
		t.Errorf("manifest lists %d files, want %d", len(m.Files), len(files))
	}
	for _, f := range files {
		if got := manifestFileSHA(m, f.Path); got != f.SHA256 {
			t.Errorf("manifest %s SHA256 = %s, want embedded hash %s", f.Path, got, f.SHA256)
		}
	}

	before := snapshotTree(t, dir)
	mcodeBefore := readInstalled(t, dir, ".minimax/agents/worker/agent.md")
	res, err = Update(dir, "v3", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("second Update: %v", err)
	}
	if len(res.Files) != 0 || len(res.Conflicts) != 0 || len(res.Removed) != 0 {
		t.Errorf("second pass reported Files=%v Conflicts=%v Removed=%v, want none", res.Files, res.Conflicts, res.Removed)
	}
	if res.MCodeAgentsDir != "" {
		t.Errorf("second pass MCodeAgentsDir = %q, want empty", res.MCodeAgentsDir)
	}
	after := snapshotTree(t, dir)
	before["file:.bonsai/assets.json"], after["file:.bonsai/assets.json"] = "", ""
	if !reflect.DeepEqual(before, after) {
		t.Errorf("second pass changed the tree:\nbefore %v\nafter  %v", before, after)
	}
	if got := readInstalled(t, dir, ".minimax/agents/worker/agent.md"); got != mcodeBefore {
		t.Errorf("second pass changed the MCode agent: %q, want %q", got, mcodeBefore)
	}

	res, err = Update(dir, "v4", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, paths) {
		t.Errorf("force Files = %v, want %v", got, paths)
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("force MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	for _, p := range paths {
		if got := readInstalled(t, dir, p); got != v2[p] {
			t.Errorf("forced %s =\n%s\nwant the full embedded definition\n%s", p, got, v2[p])
		}
	}

	t.Run("local managed field edits are replaced", func(t *testing.T) {
		const path = ".claude/agents/worker.md"
		const old = "---\nname: worker\ndescription: Worker v1.\n---\n\nOld body.\n"
		const newContent = "---\nname: worker-v2\ndescription: Worker v2.\n---\n\nNew body.\n"
		const diskContent = "---\nname: local-name\ndescription: Local description.\nmodel: local-model\n---\n\nLocal body.\n"
		const wantContent = "---\nname: worker-v2\ndescription: Worker v2.\nmodel: local-model\n---\n\nNew body.\n"
		dir, src, files := agentScenario(t, path, old, diskContent, newContent, []string{"claude"})
		res, err := Update(dir, "v2", src, files, newHarness, false, nil)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if len(res.Conflicts) != 0 {
			t.Errorf("Conflicts = %v, want none", res.Conflicts)
		}
		if got := readInstalled(t, dir, path); got != wantContent {
			t.Errorf("%s =\n%s\nwant\n%s", path, got, wantContent)
		}
	})

	t.Run("missing platform fields are not added", func(t *testing.T) {
		const path = ".opencode/agents/worker.md"
		const old = "---\nname: worker\ndescription: Worker v1.\nmode: subagent\n---\n\nOld body.\n"
		const newContent = "---\nname: worker-v2\ndescription: Worker v2.\nmode: subagent\n---\n\nNew body.\n"
		const diskContent = "---\nname: worker\ndescription: Worker v1.\ncolor: blue\n---\n\nOld body.\n"
		const wantContent = "---\nname: worker-v2\ndescription: Worker v2.\ncolor: blue\n---\n\nNew body.\n"
		dir, src, files := agentScenario(t, path, old, diskContent, newContent, []string{"opencode"})
		res, err := Update(dir, "v2", src, files, newHarness, false, nil)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if len(res.Conflicts) != 0 {
			t.Errorf("Conflicts = %v, want none", res.Conflicts)
		}
		if got := readInstalled(t, dir, path); got != wantContent {
			t.Errorf("%s =\n%s\nwant\n%s", path, got, wantContent)
		}
	})

	t.Run("malformed frontmatter falls back to conflict", func(t *testing.T) {
		const path = ".claude/agents/worker.md"
		const old = "---\nname: worker\ndescription: Worker v1.\n---\n\nOld body.\n"
		const newContent = "---\nname: worker-v2\ndescription: Worker v2.\n---\n\nNew body.\n"
		tests := []struct {
			name string
			disk string
		}{
			{"missing name", "---\ndescription: Worker v1.\nmodel: local\n---\n\nOld body.\n"},
			{"missing description", "---\nname: worker\nmodel: local\n---\n\nOld body.\n"},
			{"duplicate name", "---\nname: worker\nname: again\ndescription: Worker v1.\n---\n\nOld body.\n"},
			{"duplicate description", "---\nname: worker\ndescription: Worker v1.\ndescription: again\n---\n\nOld body.\n"},
			{"unclosed frontmatter", "---\nname: worker\ndescription: Worker v1.\n"},
			{"no frontmatter", "worker v1, locally edited\n"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				dir, src, files := agentScenario(t, path, old, tt.disk, newContent, []string{"claude"})
				res, err := Update(dir, "v2", src, files, newHarness, false, nil)
				if err != nil {
					t.Fatalf("Update: %v", err)
				}
				if want := []string{path}; !reflect.DeepEqual(res.Conflicts, want) {
					t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
				}
				if len(res.Files) != 0 {
					t.Errorf("Files = %v, want none", filePaths(res.Files))
				}
				if got := readInstalled(t, dir, path); got != tt.disk {
					t.Errorf("%s = %q, want it untouched", path, got)
				}
			})
		}
	})
}

func TestUpdateAgentPreservesLocalFrontmatterCodex(t *testing.T) {
	const path = ".codex/agents/worker.toml"
	const old = "name = \"worker\"\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"Old body.\\n\"\n"
	const newContent = "name = \"worker-v2\"\ndescription = \"Worker v2.\"\ndeveloper_instructions = \"New body.\\n\"\n"
	const diskContent = "# local writing\n" +
		"name = \"worker\"\n" +
		"description = \"Worker v1.\"\n" +
		"model = \"local-model\"\n" +
		"model_reasoning_effort = \"high\"\n" +
		"\n" +
		"developer_instructions = \"Old body.\\n\"\n" +
		"\n" +
		"[local]\n" +
		"color = \"blue\"\n"
	const wantContent = "# local writing\n" +
		"name = \"worker-v2\"\n" +
		"description = \"Worker v2.\"\n" +
		"model = \"local-model\"\n" +
		"model_reasoning_effort = \"high\"\n" +
		"\n" +
		"developer_instructions = \"New body.\\n\"\n" +
		"\n" +
		"[local]\n" +
		"color = \"blue\"\n"

	dir, src, files := agentScenario(t, path, old, diskContent, newContent, []string{"codex"})
	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, []string{path}) {
		t.Errorf("Files = %v, want [%s]", got, path)
	}
	if got := readInstalled(t, dir, path); got != wantContent {
		t.Errorf("%s =\n%s\nwant\n%s", path, got, wantContent)
	}
	if got := manifestFileSHA(loadManifest(t, dir), path); got != sha256Hex([]byte(newContent)) {
		t.Errorf("manifest %s SHA256 = %s, want embedded hash %s", path, got, sha256Hex([]byte(newContent)))
	}

	before := snapshotTree(t, dir)
	res, err = Update(dir, "v3", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("second Update: %v", err)
	}
	if len(res.Files) != 0 || len(res.Conflicts) != 0 || len(res.Removed) != 0 {
		t.Errorf("second pass reported Files=%v Conflicts=%v Removed=%v, want none", res.Files, res.Conflicts, res.Removed)
	}
	after := snapshotTree(t, dir)
	before["file:.bonsai/assets.json"], after["file:.bonsai/assets.json"] = "", ""
	if !reflect.DeepEqual(before, after) {
		t.Errorf("second pass changed the tree:\nbefore %v\nafter  %v", before, after)
	}

	res, err = Update(dir, "v4", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, []string{path}) {
		t.Errorf("force Files = %v, want [%s]", got, path)
	}
	if got := readInstalled(t, dir, path); got != newContent {
		t.Errorf("forced %s =\n%s\nwant the full embedded definition\n%s", path, got, newContent)
	}

	t.Run("malformed TOML falls back to conflict", func(t *testing.T) {
		tests := []struct {
			name string
			disk string
		}{
			{"non-assignment line", "name = \"worker\"\ndescription = \"Worker v1.\"\nforeign\ndeveloper_instructions = \"Old body.\\n\"\n"},
			{"missing managed key", "name = \"worker\"\ndescription = \"Worker v1.\"\n"},
			{"duplicate managed key", "name = \"worker\"\nname = \"again\"\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"Old body.\\n\"\n"},
			{"second assignment on one line", "name = \"worker\"\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"Old body.\\n\" local = \"x\"\n"},
			{"quoted key", "\"name\" = \"worker\"\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"Old body.\\n\"\n"},
			{"empty assignment value", "name =\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"Old body.\\n\"\n"},
			{"multiline string", "name = \"worker\"\ndescription = \"Worker v1.\"\ndeveloper_instructions = \"\"\"\nOld body.\n\"\"\"\n"},
			{"indented assignment", "name = \"worker\"\ndescription = \"Worker v1.\"\n  developer_instructions = \"Old body.\\n\"\n"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				dir, src, files := agentScenario(t, path, old, tt.disk, newContent, []string{"codex"})
				res, err := Update(dir, "v2", src, files, newHarness, false, nil)
				if err != nil {
					t.Fatalf("Update: %v", err)
				}
				if want := []string{path}; !reflect.DeepEqual(res.Conflicts, want) {
					t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
				}
				if len(res.Files) != 0 {
					t.Errorf("Files = %v, want none", filePaths(res.Files))
				}
				if got := readInstalled(t, dir, path); got != tt.disk {
					t.Errorf("%s = %q, want it untouched", path, got)
				}
			})
		}
	})
}
