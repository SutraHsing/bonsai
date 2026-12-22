package assets

import (
	"fmt"
	"strings"
)

// Platform is one coding-agent harness bonsai installs assets for.
type Platform string

const (
	PlatformClaude   Platform = "claude"
	PlatformOpenCode Platform = "opencode"
	PlatformCodex    Platform = "codex"
	PlatformZCode    Platform = "zcode"
	PlatformMCode    Platform = "mcode"
)

// AllPlatforms are the supported platforms in canonical order.
var AllPlatforms = []Platform{PlatformClaude, PlatformOpenCode, PlatformCodex, PlatformZCode, PlatformMCode}

func knownPlatform(p Platform) bool {
	for _, q := range AllPlatforms {
		if p == q {
			return true
		}
	}
	return false
}

func platformIDs() string {
	ids := make([]string, len(AllPlatforms))
	for i, p := range AllPlatforms {
		ids[i] = string(p)
	}
	return strings.Join(ids, ", ")
}

// ParsePlatforms expands "all", comma-separated parts, and duplicates into
// the canonical platform list. Unknown names and an empty selection error.
func ParsePlatforms(values []string) ([]Platform, error) {
	selected := map[Platform]bool{}
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			name := strings.ToLower(part)
			if name == "all" {
				for _, p := range AllPlatforms {
					selected[p] = true
				}
				continue
			}
			p := Platform(name)
			if !knownPlatform(p) {
				return nil, fmt.Errorf("unknown platform %q (valid: %s, or all)", part, platformIDs())
			}
			selected[p] = true
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("at least one platform is required (valid: %s, or all)", platformIDs())
	}
	out := make([]Platform, 0, len(selected))
	for _, p := range AllPlatforms {
		if selected[p] {
			out = append(out, p)
		}
	}
	return out, nil
}

// canonicalPlatforms validates and orders platform values without treating an
// empty list as an error; callers decide whether a selection is required.
func canonicalPlatforms(platforms []Platform) ([]Platform, error) {
	selected := map[Platform]bool{}
	for _, p := range platforms {
		if !knownPlatform(p) {
			return nil, fmt.Errorf("unknown platform %q (valid: %s)", string(p), platformIDs())
		}
		selected[p] = true
	}
	out := make([]Platform, 0, len(selected))
	for _, p := range AllPlatforms {
		if selected[p] {
			out = append(out, p)
		}
	}
	return out, nil
}

func hasPlatform(platforms []Platform, p Platform) bool {
	for _, q := range platforms {
		if q == p {
			return true
		}
	}
	return false
}

// PlatformOf reports which platform owns path, by its top-level prefix.
// Shared assets match no platform.
func PlatformOf(path string) (Platform, bool) {
	switch {
	case strings.HasPrefix(path, ".claude/"):
		return PlatformClaude, true
	case strings.HasPrefix(path, ".opencode/"):
		return PlatformOpenCode, true
	case strings.HasPrefix(path, ".codex/"):
		return PlatformCodex, true
	case strings.HasPrefix(path, ".zcode/"):
		return PlatformZCode, true
	case strings.HasPrefix(path, ".minimax/"):
		return PlatformMCode, true
	}
	return "", false
}

// FilterFiles keeps shared assets and files of the selected platforms. An
// empty or nil selection filters nothing.
func FilterFiles(files []File, platforms []Platform) []File {
	if len(platforms) == 0 {
		return files
	}
	selected := map[Platform]bool{}
	for _, p := range platforms {
		selected[p] = true
	}
	out := make([]File, 0, len(files))
	for _, f := range files {
		if p, ok := PlatformOf(f.Path); ok && !selected[p] {
			continue
		}
		out = append(out, f)
	}
	return out
}
