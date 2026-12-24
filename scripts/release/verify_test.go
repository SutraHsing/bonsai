package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestVerifyInstallWindowsShim(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	f.goos = "windows"
	scriptVerifyOK(f, tag)
	if code := runRelease(f, "--verify-only", tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	last := f.calls[len(f.calls)-1]
	if want := installedBin(f.tmp, "windows") + " --version"; last != want {
		t.Errorf("last command = %q, want %q", last, want)
	}
	if !strings.HasSuffix(last, "bonsai.cmd --version") {
		t.Errorf("last command = %q, want the bonsai.cmd shim on windows", last)
	}
}

func TestVerifyAllowsLeadingBlankLines(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptVerifyOK(f, tag)
	body := "\n\n## Highlights\n\n- Shiny new thing.\n\n## Changelog\n\n* fix stuff\n"
	f.on(releaseViewKey(tag), resp{out: releaseViewJSON(body, false, goodAssets(tag))})
	if code := runRelease(f, "--verify-only", tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
}

func TestVerifyReleaseFailures(t *testing.T) {
	const tag = "v0.3.0"
	assets := goodAssets(tag)
	noChecksums := slices.Clone(assets)
	noChecksums[len(noChecksums)-1] = "other.txt"
	tests := []struct {
		name   string
		mutate func(f *fake)
		want   string
	}{
		{"draft", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody, true, assets)})
		}, "still a draft"},
		{"missing highlights heading", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON("## Changelog\n\n* fix\n", false, assets)})
		}, `first non-empty line is "## Changelog"`},
		{"missing changelog", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON("## Highlights\n\n- thing\n", false, assets)})
		}, "missing a ## Changelog heading"},
		{"chore task line", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody+"\n* chore(task): archive 12-24-release-docs\n", false, assets)})
		}, "chore(task):"},
		{"too few assets", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody, false, assets[:6])})
		}, "6 assets, want 7"},
		{"too many assets", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody, false, append(slices.Clone(assets), "extra.zip"))})
		}, "8 assets, want 7"},
		{"missing checksums", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody, false, noChecksums)})
		}, "missing checksums.txt"},
		{"gh fails", func(f *fake) {
			f.on(releaseViewKey(tag), resp{err: errors.New("release not found")})
		}, "viewing release"},
		{"bad json", func(f *fake) {
			f.on(releaseViewKey(tag), resp{out: "not json"})
		}, "parsing gh release view"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			scriptVerifyOK(f, tag)
			tt.mutate(f)
			code := runRelease(f, "--verify-only", tag)
			if code != 1 {
				t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, f.stdout.String(), f.stderr.String())
			}
			errOut := f.stderr.String()
			if !strings.HasPrefix(errOut, "release: ") {
				t.Errorf("stderr = %q, want release: prefix", errOut)
			}
			if !strings.Contains(errOut, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tt.want)
			}
			if f.stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing before the failure", f.stdout.String())
			}
			for _, call := range f.calls {
				if strings.HasPrefix(call, "npm ") {
					t.Errorf("npm ran after the release check failed: %s", call)
				}
			}
		})
	}
}

func TestNpmRetryThenSuccess(t *testing.T) {
	const tag = "v0.3.0"
	const version = "0.3.0"
	f := newFake()
	scriptVerifyOK(f, tag)
	f.on(npmLatestKey("bonsai-do-linux-x64"),
		resp{out: "0.2.0\n"},
		resp{out: version + "\n"},
	)
	f.on(npmReadmeKey(tag),
		resp{err: errors.New("404 not found")},
		resp{out: "# Bonsai\n\n" + installLine + "\n"},
	)
	if code := runRelease(f, "--verify-only", tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	if len(f.slept) != 1 || f.slept[0] != waitInterval {
		t.Errorf("slept %v, want one %s wait", f.slept, waitInterval)
	}
	if got := countCall(f, npmLatestKey("bonsai-do-linux-x64")); got != 2 {
		t.Errorf("lagging package queried %d times, want 2", got)
	}
	if got := countCall(f, npmReadmeKey(tag)); got != 2 {
		t.Errorf("readme queried %d times, want 2", got)
	}
	if got := lastLine(f.stdout.String()); got != "verified "+tag {
		t.Errorf("last stdout line = %q, want %q", got, "verified "+tag)
	}
}

func TestNpmTimeout(t *testing.T) {
	const tag = "v0.3.0"
	tests := []struct {
		name   string
		mutate func(f *fake)
		want   string
	}{
		{"lagging package", func(f *fake) {
			f.on(npmLatestKey("bonsai-do-windows-arm64"), resp{out: "0.2.0\n"})
		}, `bonsai-do-windows-arm64 latest is "0.2.0", want "0.3.0"`},
		{"failed query", func(f *fake) {
			f.on(npmLatestKey("bonsai-do"), resp{err: errors.New("E404")})
		}, "bonsai-do latest: E404"},
		{"readme missing install line", func(f *fake) {
			f.on(npmReadmeKey(tag), resp{out: "# Bonsai\n"})
		}, `bonsai-do@0.3.0 readme lacks "npm install --global bonsai-do"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			scriptVerifyOK(f, tag)
			tt.mutate(f)
			code := runRelease(f, "--verify-only", tag)
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			errOut := f.stderr.String()
			if !strings.HasPrefix(errOut, "npm: ") {
				t.Errorf("stderr = %q, want npm: prefix", errOut)
			}
			if !strings.Contains(errOut, "timed out") {
				t.Errorf("stderr = %q, want a timeout", errOut)
			}
			if !strings.Contains(errOut, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tt.want)
			}
			if want := int(npmTimeout / waitInterval); len(f.slept) != want {
				t.Errorf("slept %d times, want %d", len(f.slept), want)
			}
			if countCall(f, npmInstallKey(f.tmp, tag)) != 0 {
				t.Errorf("install ran after npm verification failed")
			}
			if strings.Contains(f.stdout.String(), "verified") {
				t.Errorf("stdout = %q, want no verified line", f.stdout.String())
			}
		})
	}
}

func TestInstallFailures(t *testing.T) {
	const tag = "v0.3.0"
	tests := []struct {
		name        string
		mutate      func(f *fake)
		want        string
		wantRemoved bool
	}{
		{"temp dir fails", func(f *fake) { f.tmpErr = errors.New("no space left") }, "creating temporary directory", false},
		{"npm install fails", func(f *fake) {
			f.on(npmInstallKey(f.tmp, tag), resp{err: errors.New("E404")})
		}, "installing bonsai-do@0.3.0", true},
		{"version mismatch", func(f *fake) {
			f.on(installedBin(f.tmp, f.goos)+" --version", resp{out: "bonsai v0.2.9\n"})
		}, `installed bonsai --version reported "bonsai v0.2.9", want "bonsai v0.3.0"`, true},
		{"binary fails", func(f *fake) {
			f.on(installedBin(f.tmp, f.goos)+" --version", resp{err: errors.New("exit status 1")})
		}, "running installed bonsai", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			scriptVerifyOK(f, tag)
			tt.mutate(f)
			code := runRelease(f, "--verify-only", tag)
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			errOut := f.stderr.String()
			if !strings.HasPrefix(errOut, "install: ") {
				t.Errorf("stderr = %q, want install: prefix", errOut)
			}
			if !strings.Contains(errOut, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tt.want)
			}
			if tt.wantRemoved {
				if !slices.Equal(f.removed, []string{f.tmp}) {
					t.Errorf("removed = %v, want [%s] cleaned up even on failure", f.removed, f.tmp)
				}
			} else if len(f.removed) != 0 {
				t.Errorf("removed %v, want nothing when the temp dir was never created", f.removed)
			}
			if strings.Contains(f.stdout.String(), "verified") {
				t.Errorf("stdout = %q, want no verified line", f.stdout.String())
			}
		})
	}
}

func TestCheckHighlights(t *testing.T) {
	tests := []struct {
		name  string
		notes string
		ok    bool
	}{
		{"good", "## Highlights\n\n- x\n", true},
		{"crlf", "## Highlights\r\n\r\n- x\r\n", true},
		{"empty", "", false},
		{"whitespace only", " \n\t\n", false},
		{"wrong heading", "## Notes\n- x\n", false},
		{"leading blank line", "\n## Highlights\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkHighlights(tt.notes); (err == nil) != tt.ok {
				t.Errorf("checkHighlights(%q) err = %v, want ok %v", tt.notes, err, tt.ok)
			}
		})
	}
}

func TestCheckReleaseBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		ok   bool
	}{
		{"good", goodBody, true},
		{"leading blank lines", "\n\n## Highlights\n\n- x\n\n## Changelog\n\n* fix\n", true},
		{"padded headings", "  ## Highlights  \n\n- x\n  ## Changelog\n", true},
		{"highlights not first", "## Changelog\n\n## Highlights\n", false},
		{"missing changelog", "## Highlights\n\n- x\n", false},
		{"changelog only in prose", "## Highlights\n\nsee ## Changelog\n", false},
		{"chore task leaked", "## Highlights\n\n* chore(task): archive x\n\n## Changelog\n", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkReleaseBody(tt.body); (err == nil) != tt.ok {
				t.Errorf("checkReleaseBody(%q) err = %v, want ok %v", tt.body, err, tt.ok)
			}
		})
	}
}

func TestCheckReleaseAssets(t *testing.T) {
	assets := goodAssets("v0.3.0")
	noChecksums := slices.Clone(assets)
	noChecksums[len(noChecksums)-1] = "other.txt"
	tests := []struct {
		name   string
		assets []string
		ok     bool
	}{
		{"seven with checksums", assets, true},
		{"six", assets[:6], false},
		{"eight", append(slices.Clone(assets), "extra.zip"), false},
		{"no checksums", noChecksums, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkReleaseAssets(tt.assets); (err == nil) != tt.ok {
				t.Errorf("checkReleaseAssets(%v) err = %v, want ok %v", tt.assets, err, tt.ok)
			}
		})
	}
}

func TestBinName(t *testing.T) {
	if got := binName("windows"); got != "bonsai.cmd" {
		t.Errorf("binName(windows) = %q, want bonsai.cmd", got)
	}
	for _, goos := range []string{"darwin", "linux"} {
		if got := binName(goos); got != "bonsai" {
			t.Errorf("binName(%s) = %q, want bonsai", goos, got)
		}
	}
}
