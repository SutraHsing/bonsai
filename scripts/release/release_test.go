package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	sha       = "0123456789abcdef0123456789abcdef01234567"
	ciURL     = "https://github.com/SutraHsing/bonsai/actions/runs/1"
	runURL    = "https://github.com/SutraHsing/bonsai/actions/runs/2"
	notesBody = "## Highlights\n\n- Shiny new thing.\n"
	goodBody  = "## Highlights\n\n- Shiny new thing.\n\n## Changelog\n\n* fix stuff\n"
)

// resp is one scripted command result for the fake runner.
type resp struct {
	out string
	err error
}

// fake replaces deps in tests: scripted command responses, a fake clock
// that advances on sleep, and buffers for output.
type fake struct {
	calls   []string
	resps   map[string][]resp
	slept   []time.Duration
	nowT    time.Time
	stdout  bytes.Buffer
	stderr  bytes.Buffer
	tmp     string
	removed []string
	tmpErr  error
	goos    string
}

func newFake() *fake {
	return &fake{
		resps: map[string][]resp{},
		nowT:  time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
		tmp:   "/tmp/bonsai-release-fake",
		goos:  "linux",
	}
}

// on scripts the responses for a command key in order; the last one repeats
// for every later call of that key.
func (f *fake) on(key string, rs ...resp) {
	f.resps[key] = rs
}

func (f *fake) deps() deps {
	return deps{
		run: func(dir, name string, args ...string) (string, error) {
			key := name + " " + strings.Join(args, " ")
			f.calls = append(f.calls, key)
			rs := f.resps[key]
			if len(rs) == 0 {
				return "", fmt.Errorf("unexpected command: %s", key)
			}
			r := rs[0]
			if len(rs) > 1 {
				f.resps[key] = rs[1:]
			}
			return r.out, r.err
		},
		sleep:     func(d time.Duration) { f.slept = append(f.slept, d); f.nowT = f.nowT.Add(d) },
		now:       func() time.Time { return f.nowT },
		tempDir:   func() (string, error) { return f.tmp, f.tmpErr },
		removeAll: func(path string) error { f.removed = append(f.removed, path); return nil },
		goos:      f.goos,
		stdout:    &f.stdout,
		stderr:    &f.stderr,
	}
}

func runRelease(f *fake, args ...string) int {
	return runMain(args, f.deps())
}

func ciListKey(sha string) string {
	return "gh run list --workflow ci.yml --commit " + sha +
		" --limit 1 --json databaseId,status,conclusion,headSha,url"
}

func releaseListKey() string {
	return "gh run list --workflow release.yml --limit 20 --json databaseId,status,conclusion,headSha,headBranch,url"
}

func releaseViewKey(tag string) string {
	return "gh release view " + tag + " --json body,assets,isDraft,url"
}

func npmLatestKey(pkg string) string {
	return "npm view " + pkg + " dist-tags.latest --registry " + npmRegistry
}

func npmReadmeKey(tag string) string {
	return "npm view " + entryPackage + "@" + strings.TrimPrefix(tag, "v") + " readme --registry " + npmRegistry
}

func npmInstallKey(tmp, tag string) string {
	return "npm install --prefix " + tmp + " " + entryPackage + "@" + strings.TrimPrefix(tag, "v") +
		" --registry " + npmRegistry
}

func goodAssets(tag string) []string {
	version := strings.TrimPrefix(tag, "v")
	var assets []string
	for _, target := range []string{"darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64", "windows_amd64", "windows_arm64"} {
		assets = append(assets, fmt.Sprintf("bonsai_%s_%s.tar.gz", version, target))
	}
	return append(assets, checksumFile)
}

func releaseViewJSON(body string, draft bool, assets []string) string {
	v := releaseView{Body: body, IsDraft: draft, URL: "https://github.com/SutraHsing/bonsai/releases/tag/v0.3.0"}
	for _, name := range assets {
		v.Assets = append(v.Assets, releaseAsset{Name: name})
	}
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func ciRunJSON(status, conclusion, url string) string {
	return fmt.Sprintf(`[{"conclusion":%q,"status":%q,"url":%q}]`, conclusion, status, url)
}

func workflowRunsJSON(tag, head, status, conclusion, url string) string {
	return fmt.Sprintf(`[{"conclusion":%q,"status":%q,"headSha":%q,"headBranch":%q,"url":%q}]`,
		conclusion, status, head, tag, url)
}

func scriptPreflight(f *fake, tag string) {
	f.on("git rev-parse --abbrev-ref HEAD", resp{out: "main\n"})
	f.on("git status --porcelain --untracked-files=no", resp{})
	f.on("git fetch origin", resp{})
	f.on("git rev-parse HEAD", resp{out: sha + "\n"})
	f.on("git rev-parse origin/main", resp{out: sha + "\n"})
	f.on("git show HEAD:.github/release-notes/"+tag+".md", resp{out: notesBody})
	f.on("git tag --list "+tag, resp{})
	f.on("git ls-remote --tags origin refs/tags/"+tag, resp{})
}

func scriptVerifyOK(f *fake, tag string) {
	version := strings.TrimPrefix(tag, "v")
	f.on(releaseViewKey(tag), resp{out: releaseViewJSON(goodBody, false, goodAssets(tag))})
	for _, pkg := range npmPackages {
		f.on(npmLatestKey(pkg), resp{out: version + "\n"})
	}
	f.on(npmReadmeKey(tag), resp{out: "# Bonsai\n\n" + installLine + "\n"})
	f.on(npmInstallKey(f.tmp, tag), resp{out: "added 1 package\n"})
	f.on(installedBin(f.tmp, f.goos)+" --version", resp{out: "bonsai " + tag + "\n"})
}

func scriptFullOK(f *fake, tag string) {
	scriptPreflight(f, tag)
	f.on(ciListKey(sha), resp{out: ciRunJSON("completed", "success", ciURL)})
	f.on("git tag -a "+tag+" -m "+tag, resp{})
	f.on("git push origin "+tag, resp{})
	f.on(releaseListKey(), resp{out: workflowRunsJSON(tag, sha, "completed", "success", runURL)})
	scriptVerifyOK(f, tag)
}

func lastLine(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	return lines[len(lines)-1]
}

func countCall(f *fake, key string) int {
	n := 0
	for _, call := range f.calls {
		if call == key {
			n++
		}
	}
	return n
}

func verifyCalls(f *fake, tag string) []string {
	want := []string{releaseViewKey(tag)}
	for _, pkg := range npmPackages {
		want = append(want, npmLatestKey(pkg))
	}
	return append(want,
		npmReadmeKey(tag),
		npmInstallKey(f.tmp, tag),
		installedBin(f.tmp, f.goos)+" --version",
	)
}

// assertNoWriteCalls fails when a rejected preflight still reached a
// publishing, waiting or verification command.
func assertNoWriteCalls(t *testing.T, f *fake) {
	t.Helper()
	for _, call := range f.calls {
		for _, prefix := range []string{"git tag -a ", "git push ", "gh run", "gh release", "npm "} {
			if strings.HasPrefix(call, prefix) {
				t.Errorf("rejected preflight still ran %s", call)
			}
		}
	}
}

// assertStoppedBeforeTag fails when a failed CI wait still created a tag,
// pushed it, waited for the Release workflow or verified anything.
func assertStoppedBeforeTag(t *testing.T, f *fake) {
	t.Helper()
	for _, call := range f.calls {
		for _, prefix := range []string{"git tag -a ", "git push ", "gh run list --workflow release.yml", "gh release", "npm "} {
			if strings.HasPrefix(call, prefix) {
				t.Errorf("failed CI wait still ran %s", call)
			}
		}
	}
}

func TestArgErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, "expected exactly one tag"},
		{"two tags", []string{"v0.3.0", "v0.3.1"}, "expected exactly one tag"},
		{"verify only without tag", []string{"--verify-only"}, "expected exactly one tag"},
		{"unknown flag", []string{"--dry-run", "v0.3.0"}, "unknown flag: --dry-run"},
		{"missing v prefix", []string{"0.3.0"}, "not a release tag"},
		{"missing patch", []string{"v0.3"}, "not a release tag"},
		{"bad suffix", []string{"v0.3.0_beta"}, "not a release tag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			if code := runRelease(f, tt.args...); code != 2 {
				t.Fatalf("exit = %d, want 2", code)
			}
			if !strings.Contains(f.stderr.String(), tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", f.stderr.String(), tt.want)
			}
			if !strings.Contains(f.stderr.String(), "usage: release") {
				t.Errorf("stderr = %q, want the usage line", f.stderr.String())
			}
			if len(f.calls) != 0 {
				t.Errorf("commands ran on a usage error: %v", f.calls)
			}
			if f.stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", f.stdout.String())
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args       []string
		wantVerify bool
		wantTag    string
		wantErr    bool
	}{
		{args: []string{"v0.1.2"}, wantTag: "v0.1.2"},
		{args: []string{"--verify-only", "v0.1.2"}, wantVerify: true, wantTag: "v0.1.2"},
		{args: []string{"v0.1.2", "--verify-only"}, wantVerify: true, wantTag: "v0.1.2"},
		{args: []string{"v1.0.0-rc.1"}, wantTag: "v1.0.0-rc.1"},
		{args: []string{"v1.0.0+build.5"}, wantTag: "v1.0.0+build.5"},
		{args: nil, wantErr: true},
		{args: []string{"-verify-only", "v0.1.2"}, wantErr: true},
		{args: []string{"--draft", "v0.1.2"}, wantErr: true},
		{args: []string{"0.1.2"}, wantErr: true},
		{args: []string{"v0.1"}, wantErr: true},
		{args: []string{"v0.1.2.3"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			verifyOnly, tag, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs(%v) err = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if verifyOnly != tt.wantVerify || tag != tt.wantTag {
				t.Errorf("parseArgs(%v) = %v, %q; want %v, %q", tt.args, verifyOnly, tag, tt.wantVerify, tt.wantTag)
			}
		})
	}
}

func TestFullSuccess(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	if code := runRelease(f, tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	if got := lastLine(f.stdout.String()); got != "verified "+tag {
		t.Errorf("last stdout line = %q, want %q\n%s", got, "verified "+tag, f.stdout.String())
	}
	want := []string{
		"git rev-parse --abbrev-ref HEAD",
		"git status --porcelain --untracked-files=no",
		"git fetch origin",
		"git rev-parse HEAD",
		"git rev-parse origin/main",
		"git show HEAD:.github/release-notes/" + tag + ".md",
		"git tag --list " + tag,
		"git ls-remote --tags origin refs/tags/" + tag,
		ciListKey(sha),
		"git tag -a " + tag + " -m " + tag,
		"git push origin " + tag,
		releaseListKey(),
	}
	want = append(want, verifyCalls(f, tag)...)
	if !slices.Equal(f.calls, want) {
		t.Errorf("commands:\n got %v\nwant %v", f.calls, want)
	}
	if len(f.slept) != 0 {
		t.Errorf("slept %v, want no waiting", f.slept)
	}
	if !slices.Equal(f.removed, []string{f.tmp}) {
		t.Errorf("removed = %v, want [%s]", f.removed, f.tmp)
	}
	if f.stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", f.stderr.String())
	}
}

func TestVerifyOnlyDoesNotPublish(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptVerifyOK(f, tag)
	if code := runRelease(f, "--verify-only", tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	if got := lastLine(f.stdout.String()); got != "verified "+tag {
		t.Errorf("last stdout line = %q, want %q", got, "verified "+tag)
	}
	want := verifyCalls(f, tag)
	if !slices.Equal(f.calls, want) {
		t.Errorf("commands:\n got %v\nwant %v", f.calls, want)
	}
	for _, call := range f.calls {
		if strings.HasPrefix(call, "git ") || strings.HasPrefix(call, "gh run") {
			t.Errorf("verify-only ran a publishing or waiting command: %s", call)
		}
	}
	for _, line := range strings.Split(f.stdout.String(), "\n") {
		if strings.HasPrefix(line, "tag:") || strings.HasPrefix(line, "workflow:") || strings.HasPrefix(line, "ci:") || strings.HasPrefix(line, "preflight:") {
			t.Errorf("verify-only printed stage line %q", line)
		}
	}
	if len(f.slept) != 0 {
		t.Errorf("slept %v, want no waiting", f.slept)
	}
	if !slices.Equal(f.removed, []string{f.tmp}) {
		t.Errorf("removed = %v, want [%s]", f.removed, f.tmp)
	}
}

func TestPreflightRejections(t *testing.T) {
	const tag = "v0.3.0"
	tests := []struct {
		name   string
		mutate func(f *fake)
		want   string
	}{
		{
			"not on main",
			func(f *fake) { f.on("git rev-parse --abbrev-ref HEAD", resp{out: "feature\n"}) },
			`on branch "feature", want main`,
		},
		{
			"tracked changes",
			func(f *fake) {
				f.on("git status --porcelain --untracked-files=no", resp{out: " M scripts/release/main.go\n"})
			},
			"uncommitted changes",
		},
		{
			"fetch fails",
			func(f *fake) { f.on("git fetch origin", resp{err: errors.New("no network")}) },
			"fetching origin",
		},
		{
			"HEAD not on origin/main",
			func(f *fake) {
				f.on("git rev-parse origin/main", resp{out: "fedcba9876543210fedcba9876543210fedcba98\n"})
			},
			"push main first",
		},
		{
			"notes not committed",
			func(f *fake) {
				f.on("git show HEAD:.github/release-notes/"+tag+".md", resp{err: errors.New("path does not exist in HEAD")})
			},
			"not committed at HEAD",
		},
		{
			"notes empty",
			func(f *fake) {
				f.on("git show HEAD:.github/release-notes/"+tag+".md", resp{out: "\n  \n"})
			},
			"release notes are empty",
		},
		{
			"notes wrong first line",
			func(f *fake) {
				f.on("git show HEAD:.github/release-notes/"+tag+".md", resp{out: "## Notes\n\n- thing\n"})
			},
			`first line is "## Notes"`,
		},
		{
			"tag exists locally",
			func(f *fake) { f.on("git tag --list "+tag, resp{out: tag + "\n"}) },
			"already exists locally",
		},
		{
			"tag exists on origin",
			func(f *fake) {
				f.on("git ls-remote --tags origin refs/tags/"+tag, resp{out: sha + "\trefs/tags/" + tag + "\n"})
			},
			"already exists on origin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			scriptFullOK(f, tag)
			tt.mutate(f)
			code := runRelease(f, tag)
			if code != 1 {
				t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, f.stdout.String(), f.stderr.String())
			}
			errOut := f.stderr.String()
			if !strings.HasPrefix(errOut, "preflight: ") {
				t.Errorf("stderr = %q, want preflight: prefix", errOut)
			}
			if !strings.Contains(errOut, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tt.want)
			}
			assertNoWriteCalls(t, f)
			if f.stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing before the failure", f.stdout.String())
			}
		})
	}
}

func TestCIWaitsThenSucceeds(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(ciListKey(sha),
		resp{out: "[]"},
		resp{out: fmt.Sprintf(`[{"conclusion":null,"status":"in_progress","url":%q}]`, ciURL)},
		resp{out: ciRunJSON("completed", "success", ciURL)},
	)
	if code := runRelease(f, tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	if len(f.slept) != 2 || f.slept[0] != waitInterval || f.slept[1] != waitInterval {
		t.Errorf("slept %v, want two %s waits", f.slept, waitInterval)
	}
	if got := countCall(f, ciListKey(sha)); got != 3 {
		t.Errorf("CI polled %d times, want 3", got)
	}
	if got := lastLine(f.stdout.String()); got != "verified "+tag {
		t.Errorf("last stdout line = %q, want %q", got, "verified "+tag)
	}
}

func TestCIFailure(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(ciListKey(sha), resp{out: ciRunJSON("completed", "failure", ciURL)})
	if code := runRelease(f, tag); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	errOut := f.stderr.String()
	if !strings.HasPrefix(errOut, "ci: ") {
		t.Errorf("stderr = %q, want ci: prefix", errOut)
	}
	if !strings.Contains(errOut, ciURL) {
		t.Errorf("stderr = %q, want the run URL %s", errOut, ciURL)
	}
	if len(f.slept) != 0 {
		t.Errorf("slept %v, a failed CI run is not polled", f.slept)
	}
	assertStoppedBeforeTag(t, f)
}

func TestCITimeout(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(ciListKey(sha), resp{out: fmt.Sprintf(`[{"conclusion":null,"status":"in_progress","url":%q}]`, ciURL)})
	if code := runRelease(f, tag); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	errOut := f.stderr.String()
	if !strings.HasPrefix(errOut, "ci: ") || !strings.Contains(errOut, "timed out") || !strings.Contains(errOut, ciURL) {
		t.Errorf("stderr = %q, want ci: timeout naming %s", errOut, ciURL)
	}
	if want := int(ciTimeout / waitInterval); len(f.slept) != want {
		t.Errorf("slept %d times, want %d", len(f.slept), want)
	}
	assertStoppedBeforeTag(t, f)
}

func TestTagFailures(t *testing.T) {
	const tag = "v0.3.0"
	t.Run("create fails", func(t *testing.T) {
		f := newFake()
		scriptFullOK(f, tag)
		f.on("git tag -a "+tag+" -m "+tag, resp{err: errors.New("tag exists")})
		if code := runRelease(f, tag); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		errOut := f.stderr.String()
		if !strings.HasPrefix(errOut, "tag: ") || !strings.Contains(errOut, "creating annotated tag") {
			t.Errorf("stderr = %q, want tag: create failure", errOut)
		}
		if countCall(f, "git push origin "+tag) != 0 {
			t.Errorf("push ran after tag creation failed")
		}
	})
	t.Run("push fails", func(t *testing.T) {
		f := newFake()
		scriptFullOK(f, tag)
		f.on("git push origin "+tag, resp{err: errors.New("rejected")})
		if code := runRelease(f, tag); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		errOut := f.stderr.String()
		if !strings.HasPrefix(errOut, "tag: ") {
			t.Errorf("stderr = %q, want tag: prefix", errOut)
		}
		if !strings.Contains(errOut, "local tag "+tag+" exists") || !strings.Contains(errOut, "remote state unknown") {
			t.Errorf("stderr = %q, want local and remote tag state", errOut)
		}
		if got := countCall(f, "git push origin "+tag); got != 1 {
			t.Errorf("push ran %d times, want no retry", got)
		}
		if countCall(f, releaseListKey()) != 0 {
			t.Errorf("workflow wait ran after a failed push")
		}
		for _, call := range f.calls {
			if strings.Contains(call, "tag -d") || strings.Contains(call, "--force") {
				t.Errorf("failed push deleted or forced the tag: %s", call)
			}
		}
	})
}

func TestWorkflowWaitsAndMatchesTag(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	otherTag := workflowRunsJSON("v0.2.9", sha, "completed", "success", "https://example.test/old")
	inProgress := fmt.Sprintf(`[{"conclusion":null,"status":"in_progress","headSha":%q,"headBranch":%q,"url":%q}]`, sha, tag, runURL)
	f.on(releaseListKey(),
		resp{out: otherTag},
		resp{out: inProgress},
		resp{out: workflowRunsJSON(tag, sha, "completed", "success", runURL)},
	)
	if code := runRelease(f, tag); code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, f.stderr.String())
	}
	if len(f.slept) != 2 {
		t.Errorf("slept %v, want two waits", f.slept)
	}
	if got := countCall(f, releaseListKey()); got != 3 {
		t.Errorf("Release workflow polled %d times, want 3", got)
	}
}

func TestWorkflowFailure(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(releaseListKey(), resp{out: workflowRunsJSON(tag, sha, "completed", "failure", runURL)})
	if code := runRelease(f, tag); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	errOut := f.stderr.String()
	if !strings.HasPrefix(errOut, "workflow: ") {
		t.Errorf("stderr = %q, want workflow: prefix", errOut)
	}
	if !strings.Contains(errOut, runURL) {
		t.Errorf("stderr = %q, want the run URL %s", errOut, runURL)
	}
	if !strings.Contains(errOut, "tag "+tag+" is already pushed") || !strings.Contains(errOut, "do not reuse") {
		t.Errorf("stderr = %q, want the pushed-tag warning", errOut)
	}
	if got := countCall(f, "git push origin "+tag); got != 1 {
		t.Errorf("tag pushed %d times, want no retry", got)
	}
	if len(f.slept) != 0 {
		t.Errorf("slept %v, a failed workflow is not polled", f.slept)
	}
	if countCall(f, releaseViewKey(tag)) != 0 {
		t.Errorf("verification ran after the workflow failed")
	}
}

func TestWorkflowTimeout(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(releaseListKey(), resp{out: fmt.Sprintf(`[{"conclusion":null,"status":"in_progress","headSha":%q,"headBranch":%q,"url":%q}]`, sha, tag, runURL)})
	if code := runRelease(f, tag); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	errOut := f.stderr.String()
	if !strings.HasPrefix(errOut, "workflow: ") || !strings.Contains(errOut, "timed out") || !strings.Contains(errOut, runURL) {
		t.Errorf("stderr = %q, want workflow: timeout naming %s", errOut, runURL)
	}
	if want := int(workflowTimeout / waitInterval); len(f.slept) != want {
		t.Errorf("slept %d times, want %d", len(f.slept), want)
	}
}

func TestFailureAfterTagPushNamesTagAndRun(t *testing.T) {
	const tag = "v0.3.0"
	f := newFake()
	scriptFullOK(f, tag)
	f.on(releaseViewKey(tag), resp{out: releaseViewJSON("## Highlights\n\n- thing\n", false, goodAssets(tag))})
	if code := runRelease(f, tag); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	errOut := f.stderr.String()
	if !strings.HasPrefix(errOut, "release: ") {
		t.Errorf("stderr = %q, want release: prefix", errOut)
	}
	if !strings.Contains(errOut, "tag "+tag+" is already pushed") || !strings.Contains(errOut, "release run "+runURL) {
		t.Errorf("stderr = %q, want the pushed tag and release run URL", errOut)
	}
	if countCall(f, npmLatestKey("bonsai-do")) != 0 {
		t.Errorf("npm verification ran after the release check failed")
	}
	if len(f.removed) != 0 {
		t.Errorf("removed %v, no install ran", f.removed)
	}
}
