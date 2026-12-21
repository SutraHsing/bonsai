package task

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeDocs creates a task directory holding the given doc files and returns
// its path.
func writeDocs(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "11-15-refs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for fn, content := range files {
		if err := os.WriteFile(filepath.Join(dir, fn), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestExtractRefs(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		want    []Ref
		wantErr string // substring expected in the error; empty means want refs
	}{
		{
			"ref with fragment and reason",
			map[string]string{"prd.md": "goal prose\n{\"ref\": \"internal/task/store.go#Store.Save\", \"reason\": \"writer of task.json\"}\n"},
			[]Ref{{Doc: "prd.md", Line: 2, Ref: "internal/task/store.go", Fragment: "Store.Save", Reason: "writer of task.json"}},
			"",
		},
		{
			"reason optional, no fragment",
			map[string]string{"prd.md": "{\"ref\": \"AGENTS.md\"}\n"},
			[]Ref{{Doc: "prd.md", Line: 1, Ref: "AGENTS.md"}},
			"",
		},
		{
			"leading whitespace tolerated",
			map[string]string{"design.md": "  \t{\"ref\": \"AGENTS.md\", \"reason\": \"harness block\"}\n"},
			[]Ref{{Doc: "design.md", Line: 1, Ref: "AGENTS.md", Reason: "harness block"}},
			"",
		},
		{
			"refs across docs in prd design implement order",
			map[string]string{
				"prd.md":       "{\"ref\": \"a.md\"}\n",
				"design.md":    "{\"ref\": \"b.md\"}\n",
				"implement.md": "{\"ref\": \"c.md\"}\n",
			},
			[]Ref{
				{Doc: "prd.md", Line: 1, Ref: "a.md"},
				{Doc: "design.md", Line: 1, Ref: "b.md"},
				{Doc: "implement.md", Line: 1, Ref: "c.md"},
			},
			"",
		},
		{
			"design.md absent scans prd and implement",
			map[string]string{
				"prd.md":       "{\"ref\": \"a.md\"}\n",
				"implement.md": "{\"ref\": \"c.md\"}\n",
			},
			[]Ref{
				{Doc: "prd.md", Line: 1, Ref: "a.md"},
				{Doc: "implement.md", Line: 1, Ref: "c.md"},
			},
			"",
		},
		{
			"fenced example lines are not refs",
			map[string]string{"design.md": "grammar:\n\n```json\n{\"ref\": \"fenced.md#Inside\"}\n```\n\n{\"ref\": \"live.md\"}\n"},
			[]Ref{{Doc: "design.md", Line: 7, Ref: "live.md"}},
			"",
		},
		{
			"non-ref lines are ignored",
			map[string]string{"prd.md": "# PRD\n{\"file\": \"old-manifest.md\"}\nplain {\"ref\": \"mid-line.md\"} prose\n"},
			nil,
			"",
		},
		{
			"malformed ref line names doc:line",
			map[string]string{"prd.md": "# PRD\n{\"ref\": \"a.md\"\n"},
			nil,
			"prd.md:2",
		},
		{
			"ref without file part names doc:line",
			map[string]string{"prd.md": "{\"ref\": \"#fragment\"}\n"},
			nil,
			"prd.md:1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractRefs(writeDocs(t, tt.files))
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("ExtractRefs = %+v, want error mentioning %q", got, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error %q should mention %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ExtractRefs: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractRefs = %+v, want %+v", got, tt.want)
			}
		})
	}
}
