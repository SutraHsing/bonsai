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
			"ref block with fragment, reason and blank line",
			map[string]string{"prd.md": "# Goal\nprose\n\n```ref\n{\"ref\": \"internal/task/store.go#Store.Save\", \"reason\": \"writer of task.json\"}\n\n{\"ref\": \"AGENTS.md\"}\n```\n"},
			[]Ref{
				{Doc: "prd.md", Line: 5, Ref: "internal/task/store.go", Fragment: "Store.Save", Reason: "writer of task.json"},
				{Doc: "prd.md", Line: 7, Ref: "AGENTS.md"},
			},
			"",
		},
		{
			"list-indented ref block",
			map[string]string{"design.md": "- prose\n\n  ```ref\n  {\"ref\": \"AGENTS.md\", \"reason\": \"harness block\"}\n  ```\n"},
			[]Ref{{Doc: "design.md", Line: 4, Ref: "AGENTS.md", Reason: "harness block"}},
			"",
		},
		{
			"unlabeled and json fences hold no refs",
			map[string]string{"design.md": "grammar:\n\n```\n{\"ref\": \"unlabeled.md\"}\n```\n\n```json\n{\"ref\": \"json.md#Inside\"}\n```\n\n```ref\n{\"ref\": \"live.md\"}\n```\n{\"ref\": \"after.md\"}\n"},
			[]Ref{{Doc: "design.md", Line: 12, Ref: "live.md"}},
			"",
		},
		{
			"bare ref line outside a fence is not a ref",
			map[string]string{"prd.md": "# PRD\n{\"ref\": \"bare.md\"}\nplain {\"ref\": \"mid-line.md\"} prose\n{\"file\": \"old-manifest.md\"}\n"},
			nil,
			"",
		},
		{
			"unclosed ref block runs to end of file",
			map[string]string{"prd.md": "# PRD\n\n```ref\n{\"ref\": \"a.md\"}\n{\"ref\": \"b.md#B\"}\n"},
			[]Ref{
				{Doc: "prd.md", Line: 4, Ref: "a.md"},
				{Doc: "prd.md", Line: 5, Ref: "b.md", Fragment: "B"},
			},
			"",
		},
		{
			"refs across docs in prd design implement order",
			map[string]string{
				"prd.md":       "```ref\n{\"ref\": \"a.md\"}\n```\n",
				"design.md":    "```ref\n{\"ref\": \"b.md\"}\n```\n",
				"implement.md": "```ref\n{\"ref\": \"c.md\"}\n```\n",
			},
			[]Ref{
				{Doc: "prd.md", Line: 2, Ref: "a.md"},
				{Doc: "design.md", Line: 2, Ref: "b.md"},
				{Doc: "implement.md", Line: 2, Ref: "c.md"},
			},
			"",
		},
		{
			"design.md absent scans prd and implement",
			map[string]string{
				"prd.md":       "```ref\n{\"ref\": \"a.md\"}\n```\n",
				"implement.md": "```ref\n{\"ref\": \"c.md\"}\n```\n",
			},
			[]Ref{
				{Doc: "prd.md", Line: 2, Ref: "a.md"},
				{Doc: "implement.md", Line: 2, Ref: "c.md"},
			},
			"",
		},
		{
			"malformed JSON in ref block names doc:line",
			map[string]string{"prd.md": "# PRD\n\n```ref\n{\"ref\": \"a.md\"\n```\n"},
			nil,
			"prd.md:4",
		},
		{
			"ref without file part names doc:line",
			map[string]string{"prd.md": "# PRD\n```ref\n{\"ref\": \"#fragment\"}\n```\n"},
			nil,
			"prd.md:3",
		},
		{
			"non-ref line in ref block names doc:line",
			map[string]string{"prd.md": "# PRD\n```ref\n{\"file\": \"old-manifest.md\"}\n```\n"},
			nil,
			"prd.md:3",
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
