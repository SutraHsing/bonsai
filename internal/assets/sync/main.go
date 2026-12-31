// Command sync regenerates the embedded asset copies in internal/assets
// (tree/, starter/ and harness.md) from the canonical copies at the repository root.
// Copies under .claude/agents are filtered to the name and description
// frontmatter fields, and the platform agent files render from the same
// filtered definitions. Run it via
//
//	go generate ./internal/assets
//
// after editing any root asset; the equality test in sync_test.go stays red
// until you do.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/SutraHsing/bonsai/internal/assets"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sync:", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	n, err := syncTree(root)
	if err != nil {
		return err
	}
	fmt.Printf("synced %d files into internal/assets/tree and starter, harness block into harness.md\n", n)
	return nil
}

// syncTree writes internal/assets/tree, starter/ and harness.md under root from the
// canonical copies at root. root is a parameter so tests can run the same
// generation against a temporary repository fixture.
func syncTree(root string) (int, error) {
	pkgDir := filepath.Join(root, "internal", "assets")

	// tree/ is fully generated: wipe it so root assets that went away do
	// not linger as embedded copies.
	if err := os.RemoveAll(filepath.Join(pkgDir, "tree")); err != nil {
		return 0, err
	}
	n := 0
	for _, dir := range assets.SyncedDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if d.IsDir() && filepath.Dir(rel) == filepath.Join(".agents", "skills") {
				data, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
				if err != nil || !assets.SkillDistributed(data) {
					return fs.SkipDir
				}
			}
			if !d.Type().IsRegular() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if isAgentCopy(rel) {
				data, err = assets.FilterAgentFile(data)
				if err != nil {
					return fmt.Errorf("%s: %w", filepath.ToSlash(rel), err)
				}
			}
			dst := filepath.Join(pkgDir, "tree", rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				return err
			}
			n++
			return nil
		})
		if err != nil {
			return 0, err
		}
	}

	for src, rel := range assets.SyncedFiles {
		data, err := os.ReadFile(filepath.Join(root, src))
		if err != nil {
			return 0, err
		}
		dst := filepath.Join(pkgDir, "tree", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return 0, err
		}
		n++
	}

	starterFiles, err := syncStarter(root, pkgDir)
	if err != nil {
		return 0, err
	}
	n += starterFiles

	rendered, err := assets.RenderAgentFiles(os.DirFS(root))
	if err != nil {
		return 0, err
	}
	for rel, data := range rendered {
		dst := filepath.Join(pkgDir, "tree", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return 0, err
		}
		n++
	}

	agentsMD, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return 0, err
	}
	seg, ok := assets.HarnessSegment(agentsMD)
	if !ok {
		return 0, fmt.Errorf("AGENTS.md lacks the %q marker", assets.HarnessMarker)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "harness.md"), []byte(seg), 0o644); err != nil {
		return 0, err
	}
	return n, nil
}

// syncStarter regenerates starter/ under pkgDir from assets.StarterSkill at
// root and returns how many files it wrote.
func syncStarter(root, pkgDir string) (int, error) {
	dst := filepath.Join(pkgDir, "starter")
	if err := os.RemoveAll(dst); err != nil {
		return 0, err
	}
	skill := filepath.FromSlash(assets.StarterSkill)
	if err := os.CopyFS(filepath.Join(dst, skill), os.DirFS(filepath.Join(root, skill))); err != nil {
		return 0, err
	}
	n := 0
	err := filepath.WalkDir(dst, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return err
	})
	return n, err
}

// isAgentCopy reports whether rel is a canonical agent file under
// .claude/agents whose embedded copy keeps only name and description.
func isAgentCopy(rel string) bool {
	rest, ok := strings.CutPrefix(filepath.ToSlash(rel), ".claude/agents/")
	return ok && strings.HasSuffix(rest, ".md")
}

// repoRoot walks up from the working directory to the nearest go.mod;
// go generate runs commands in the package directory, so that start is
// internal/assets.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found in this or any parent directory")
		}
		dir = parent
	}
}
