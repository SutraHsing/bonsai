// Command sync regenerates the embedded asset copies in internal/assets
// (tree/ and harness.md) from the canonical copies at the repository root.
// Run it via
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
	pkgDir := filepath.Join(root, "internal", "assets")

	// tree/ is fully generated: wipe it so root assets that went away do
	// not linger as embedded copies.
	if err := os.RemoveAll(filepath.Join(pkgDir, "tree")); err != nil {
		return err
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
			return err
		}
	}

	for src, rel := range assets.SyncedFiles {
		data, err := os.ReadFile(filepath.Join(root, src))
		if err != nil {
			return err
		}
		dst := filepath.Join(pkgDir, "tree", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		n++
	}

	rendered, err := assets.RenderAgentFiles(os.DirFS(root))
	if err != nil {
		return err
	}
	for rel, data := range rendered {
		dst := filepath.Join(pkgDir, "tree", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		n++
	}

	agentsMD, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return err
	}
	seg, ok := assets.HarnessSegment(agentsMD)
	if !ok {
		return fmt.Errorf("AGENTS.md lacks the %q marker", assets.HarnessMarker)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "harness.md"), []byte(seg), 0o644); err != nil {
		return err
	}
	fmt.Printf("synced %d files into internal/assets/tree, harness block into harness.md\n", n)
	return nil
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
