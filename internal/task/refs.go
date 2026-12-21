package task

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Ref is one inline ref line extracted from a task doc. Ref holds the file
// part of the ref; Fragment rides along verbatim — it names a symbol or
// heading for the reader and is never machine-interpreted.
type Ref struct {
	Doc      string `json:"doc"`                // doc file name, e.g. prd.md
	Line     int    `json:"line"`               // 1-based line within Doc
	Ref      string `json:"ref"`                // repo-relative file path
	Fragment string `json:"fragment,omitempty"` // the part after #, if any
	Reason   string `json:"reason,omitempty"`
}

// docs are the task docs scanned for refs, in read order; absent ones are
// skipped.
var docs = []string{"prd.md", "design.md", "implement.md"}

// ExtractRefs collects the inline refs from a task directory's docs. Live
// refs sit inside ```ref fenced blocks: a block opens with a line whose
// trimmed text is ```ref and closes at the next line starting with ```
// (or runs to end of file). Each non-empty line in the block is one JSON
// object starting with `{"ref":`; leading whitespace is allowed, blank
// lines are ignored, and any other line is an error naming doc:line. Every
// other fence and everything outside a ref block is skipped, so grammar
// examples stay examples.
func ExtractRefs(dir string) ([]Ref, error) {
	var refs []Ref
	for _, doc := range docs {
		f, err := os.Open(filepath.Join(dir, doc))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		rs, err := scanDoc(doc, f)
		f.Close()
		if err != nil {
			return nil, err
		}
		refs = append(refs, rs...)
	}
	return refs, nil
}

// scanDoc extracts one doc's refs from its ```ref blocks, toggling fence
// state on lines starting with ```.
func scanDoc(doc string, r io.Reader) ([]Ref, error) {
	var refs []Ref
	inFence, inRef := false, false
	sc := bufio.NewScanner(r)
	for lineno := 1; sc.Scan(); lineno++ {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "```") {
			if inFence {
				inFence, inRef = false, false
			} else {
				inFence = true
				inRef = line == "```ref"
			}
			continue
		}
		if !inRef || line == "" {
			continue
		}
		if !strings.HasPrefix(line, `{"ref":`) {
			return nil, fmt.Errorf("%s:%d: not a ref object: %s", doc, lineno, line)
		}
		var obj struct {
			Ref    string `json:"ref"`
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", doc, lineno, err)
		}
		file, fragment, _ := strings.Cut(obj.Ref, "#")
		if file == "" {
			return nil, fmt.Errorf("%s:%d: ref %q has no file part", doc, lineno, obj.Ref)
		}
		refs = append(refs, Ref{Doc: doc, Line: lineno, Ref: file, Fragment: fragment, Reason: obj.Reason})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", doc, err)
	}
	return refs, nil
}

// Refs extracts a task's inline refs and requires every file part to exist
// under the project root.
func (s *Store) Refs(name string) ([]Ref, error) {
	refs, err := ExtractRefs(s.dir(name))
	if err != nil {
		return nil, err
	}
	if err := checkRefPaths(s.root, refs); err != nil {
		return nil, err
	}
	return refs, nil
}

// checkRefPaths requires every ref's file part to exist under root.
func checkRefPaths(root string, refs []Ref) error {
	for _, r := range refs {
		if _, err := os.Stat(filepath.Join(root, r.Ref)); err != nil {
			return fmt.Errorf("missing ref path %s", r.Ref)
		}
	}
	return nil
}
