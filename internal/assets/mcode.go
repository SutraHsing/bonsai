package assets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MCodeAgentsPrefix is the logical path prefix of MCode's custom agents in
// the embedded tree and the manifest. MCode reads custom agents only from
// its user-level data directory, so init and update map this prefix to
// <dataDir>/agents/ while the manifest keeps the logical path for
// platform ownership and cross-machine baselines.
const MCodeAgentsPrefix = ".minimax/agents/"

// mcodeDataDir resolves MCode's user-level data directory: a non-blank
// MINIMAX_DATA_DIR, then a non-blank MAVIS_DATA_DIR (the legacy variable
// name), then ~/.minimax.
func mcodeDataDir() (string, error) {
	for _, key := range []string{"MINIMAX_DATA_DIR", "MAVIS_DATA_DIR"} {
		if dir := strings.TrimSpace(os.Getenv(key)); dir != "" {
			return dir, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating MCode data directory: %w", err)
	}
	return filepath.Join(home, ".minimax"), nil
}

// isMCodeAgent reports whether path is a logical MCode custom agent asset.
func isMCodeAgent(path string) bool {
	return strings.HasPrefix(path, MCodeAgentsPrefix)
}

// assetPath maps a logical asset path to where it is installed for a project
// rooted at dir: MCode custom agents resolve inside MCode's user-level data
// directory, every other asset under dir. Only the .minimax/agents/ prefix
// is mapped, not all of .minimax/, so project-level config assets stay in
// the project.
func assetPath(dir, path string) (string, error) {
	if !isMCodeAgent(path) {
		return filepath.Join(dir, filepath.FromSlash(path)), nil
	}
	dataDir, err := mcodeDataDir()
	if err != nil {
		return "", err
	}
	rest := strings.TrimPrefix(path, MCodeAgentsPrefix)
	return filepath.Join(dataDir, "agents", filepath.FromSlash(rest)), nil
}
