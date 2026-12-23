package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	cases := []struct {
		name     string
		override string
		info     *debug.BuildInfo
		want     string
	}{
		{"ldflags override wins", "v9.9.9", &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, "v9.9.9"},
		{"module version fills the dev default", "dev", &debug.BuildInfo{Main: debug.Module{Version: "v0.4.2"}}, "v0.4.2"},
		{"empty override falls back to build info", "", &debug.BuildInfo{Main: debug.Module{Version: "v0.4.2"}}, "v0.4.2"},
		{"devel build info is dev", "dev", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "dev"},
		{"empty module version is dev", "dev", &debug.BuildInfo{}, "dev"},
		{"no build info is dev", "dev", nil, "dev"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.override, tc.info); got != tc.want {
				t.Errorf("resolveVersion(%q, %+v) = %q, want %q", tc.override, tc.info, got, tc.want)
			}
		})
	}
}
