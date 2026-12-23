package main

import "runtime/debug"

// buildVersion is the version this binary reports: the ldflags override, else
// the module version go install stamps into build info, else "dev".
func buildVersion() string {
	info, _ := debug.ReadBuildInfo()
	return resolveVersion(version, info)
}

// resolveVersion treats "dev" as unset so build info can fill it.
func resolveVersion(override string, info *debug.BuildInfo) string {
	if override != "" && override != "dev" {
		return override
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
