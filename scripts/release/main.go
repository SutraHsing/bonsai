// Command release publishes a Bonsai version and verifies the published
// result. Run it via
//
//	go run ./scripts/release [--verify-only] <tag>
//
// Full mode checks the checkout (preflight), waits for CI on HEAD, creates
// and pushes the annotated tag, waits for the Release workflow, then
// verifies the GitHub Release, the npm packages and a temporary install.
// --verify-only skips straight to the verification of an already published
// tag. Any failure exits non-zero with the failing stage as the prefix of
// the stderr line: preflight, ci, tag, workflow, release, npm or install.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Waiting for CI, the Release workflow and npm registry propagation polls
// every waitInterval; these are the total budgets per wait.
const (
	waitInterval    = 10 * time.Second
	ciTimeout       = 30 * time.Minute
	workflowTimeout = 15 * time.Minute
	npmTimeout      = 5 * time.Minute
)

// npmRegistry is passed to every npm command explicitly so a machine-wide
// mirror (a read-only npmmirror on development machines) cannot skew results.
const npmRegistry = "https://registry.npmjs.org"

const usage = `usage: release [--verify-only] <tag>

Publishes <tag> (like v0.1.2): preflight, waits for CI, pushes the
annotated tag, waits for the Release workflow, then verifies the GitHub
Release, the npm packages and a temporary install.

  --verify-only <tag>  only verify an already published <tag>`

// errTimeout is the sentinel wait returns when its budget runs out.
var errTimeout = errors.New("timed out")

// deps bundles every external effect of the release flow so tests can swap
// in a fake runner, clock and buffers. run executes name with args in dir
// (empty: the current directory) and returns its stdout; on failure the
// error carries the command's stderr.
type deps struct {
	run       func(dir, name string, args ...string) (string, error)
	sleep     func(time.Duration)
	now       func() time.Time
	tempDir   func() (string, error)
	removeAll func(string) error
	goos      string
	stdout    io.Writer
	stderr    io.Writer
}

func realDeps() deps {
	return deps{
		run: func(dir, name string, args ...string) (string, error) {
			cmd := exec.Command(name, args...)
			cmd.Dir = dir
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				cmdline := name + " " + strings.Join(args, " ")
				if msg := strings.TrimSpace(stderr.String()); msg != "" {
					return string(out), fmt.Errorf("%s: %w: %s", cmdline, err, msg)
				}
				return string(out), fmt.Errorf("%s: %w", cmdline, err)
			}
			return string(out), nil
		},
		sleep:     time.Sleep,
		now:       time.Now,
		tempDir:   func() (string, error) { return os.MkdirTemp("", "bonsai-release-") },
		removeAll: os.RemoveAll,
		goos:      runtime.GOOS,
		stdout:    os.Stdout,
		stderr:    os.Stderr,
	}
}

func main() {
	os.Exit(runMain(os.Args[1:], realDeps()))
}

// runMain parses the command line and runs the release. It returns 2 for
// usage or tag errors, 1 for a failed stage and 0 on success.
func runMain(args []string, d deps) int {
	verifyOnly, tag, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(d.stderr, err)
		fmt.Fprintln(d.stderr, usage)
		return 2
	}
	r := &releaser{d: d, tag: tag, version: strings.TrimPrefix(tag, "v")}
	if err := r.run(verifyOnly); err != nil {
		fmt.Fprintln(d.stderr, err)
		return 1
	}
	return 0
}

// tagPattern is the release tag shape: v plus the semver npm/publish.mjs
// accepts.
var tagPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$`)

func parseArgs(args []string) (verifyOnly bool, tag string, err error) {
	var positional []string
	for _, arg := range args {
		switch {
		case arg == "--verify-only":
			verifyOnly = true
		case strings.HasPrefix(arg, "-"):
			return false, "", fmt.Errorf("unknown flag: %s", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 1 {
		return false, "", fmt.Errorf("expected exactly one tag argument, got %d", len(positional))
	}
	tag = positional[0]
	if !tagPattern.MatchString(tag) {
		return false, "", fmt.Errorf("not a release tag of the form vX.Y.Z: %s", tag)
	}
	return verifyOnly, tag, nil
}

// releaser carries the state of one release run.
type releaser struct {
	d       deps
	tag     string // e.g. v0.1.2
	version string // e.g. 0.1.2
	pushed  bool   // the tag was pushed; the version is spent
	runURL  string // Release workflow run URL once known
}

func (r *releaser) run(verifyOnly bool) error {
	if !verifyOnly {
		head, err := r.preflight()
		if err != nil {
			return err
		}
		if err := r.waitCI(head); err != nil {
			return err
		}
		if err := r.pushTag(); err != nil {
			return err
		}
		if err := r.waitWorkflow(head); err != nil {
			return err
		}
	}
	return r.verify()
}

// fail builds a stage-prefixed error. Once the tag is pushed every failure
// names the pushed tag and the known Release run, because the version can
// no longer be reused.
func (r *releaser) fail(stage, format string, args ...any) error {
	msg := stage + ": " + fmt.Sprintf(format, args...)
	if r.pushed {
		msg += fmt.Sprintf(" (tag %s is already pushed; do not reuse this version", r.tag)
		if r.runURL != "" {
			msg += "; release run " + r.runURL
		}
		msg += ")"
	}
	return errors.New(msg)
}

func (r *releaser) git(args ...string) (string, error) {
	return r.d.run("", "git", args...)
}

// wait polls check every waitInterval until it reports done, check returns
// an error, or timeout elapses (returning errTimeout).
func (r *releaser) wait(timeout time.Duration, check func() (bool, error)) error {
	deadline := r.d.now().Add(timeout)
	for {
		done, err := check()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if !r.d.now().Before(deadline) {
			return errTimeout
		}
		r.d.sleep(waitInterval)
	}
}

// preflight checks the checkout without changing anything: on main, no
// tracked changes, HEAD equal to origin/main after a fetch, release notes
// committed at HEAD with the Highlights heading, and the tag absent locally
// and on origin. It returns the commit about to be tagged.
func (r *releaser) preflight() (string, error) {
	out, err := r.git("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", r.fail("preflight", "reading current branch: %v", err)
	}
	if branch := strings.TrimSpace(out); branch != "main" {
		return "", r.fail("preflight", "on branch %q, want main", branch)
	}
	if out, err = r.git("status", "--porcelain", "--untracked-files=no"); err != nil {
		return "", r.fail("preflight", "checking tracked changes: %v", err)
	} else if out != "" {
		return "", r.fail("preflight", "tracked files have uncommitted changes:\n%s", strings.TrimRight(out, "\n"))
	}
	if _, err := r.git("fetch", "origin"); err != nil {
		return "", r.fail("preflight", "fetching origin: %v", err)
	}
	out, err = r.git("rev-parse", "HEAD")
	if err != nil {
		return "", r.fail("preflight", "reading HEAD: %v", err)
	}
	head := strings.TrimSpace(out)
	out, err = r.git("rev-parse", "origin/main")
	if err != nil {
		return "", r.fail("preflight", "reading origin/main: %v", err)
	}
	if origin := strings.TrimSpace(out); origin != head {
		return "", r.fail("preflight", "HEAD %s is not origin/main %s; push main first", short(head), short(origin))
	}
	notes := fmt.Sprintf(".github/release-notes/%s.md", r.tag)
	out, err = r.git("show", "HEAD:"+notes)
	if err != nil {
		return "", r.fail("preflight", "release notes %s are not committed at HEAD: %v", notes, err)
	}
	if err := checkHighlights(out); err != nil {
		return "", r.fail("preflight", "release notes %s: %v", notes, err)
	}
	if out, err = r.git("tag", "--list", r.tag); err != nil {
		return "", r.fail("preflight", "listing local tags: %v", err)
	} else if strings.TrimSpace(out) != "" {
		return "", r.fail("preflight", "tag %s already exists locally", r.tag)
	}
	if out, err = r.git("ls-remote", "--tags", "origin", "refs/tags/"+r.tag); err != nil {
		return "", r.fail("preflight", "listing remote tags: %v", err)
	} else if strings.TrimSpace(out) != "" {
		return "", r.fail("preflight", "tag %s already exists on origin", r.tag)
	}
	fmt.Fprintf(r.d.stdout, "preflight: ok (%s on main at %s)\n", r.tag, short(head))
	return head, nil
}

type ciRun struct {
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	URL        string `json:"url"`
}

// waitCI waits for the CI run of sha to complete successfully.
func (r *releaser) waitCI(sha string) error {
	var lastStatus, lastURL string
	err := r.wait(ciTimeout, func() (bool, error) {
		out, err := r.d.run("", "gh", "run", "list", "--workflow", "ci.yml",
			"--commit", sha, "--limit", "1",
			"--json", "databaseId,status,conclusion,headSha,url")
		if err != nil {
			return false, fmt.Errorf("listing CI runs for %s: %v", short(sha), err)
		}
		var runs []ciRun
		if err := json.Unmarshal([]byte(out), &runs); err != nil {
			return false, fmt.Errorf("parsing gh run list output: %v", err)
		}
		if len(runs) == 0 {
			lastStatus, lastURL = "not started", ""
			return false, nil
		}
		run := runs[0]
		lastStatus, lastURL = run.Status, run.URL
		if run.Status != "completed" {
			return false, nil
		}
		if run.Conclusion != "success" {
			return false, fmt.Errorf("CI run %s finished %s", run.URL, run.Conclusion)
		}
		return true, nil
	})
	if errors.Is(err, errTimeout) {
		return r.fail("ci", "timed out after %s waiting for CI on %s (last seen: %s %s)",
			ciTimeout, short(sha), lastStatus, lastURL)
	}
	if err != nil {
		return r.fail("ci", "%v", err)
	}
	fmt.Fprintf(r.d.stdout, "ci: ok %s\n", lastURL)
	return nil
}

// pushTag creates the annotated tag and pushes it to origin. A failed push
// keeps the local tag and is never retried or forced.
func (r *releaser) pushTag() error {
	if _, err := r.git("tag", "-a", r.tag, "-m", r.tag); err != nil {
		return r.fail("tag", "creating annotated tag %s: %v", r.tag, err)
	}
	if _, err := r.git("push", "origin", r.tag); err != nil {
		return r.fail("tag", "pushing tag %s: %v (local tag %s exists, remote state unknown; inspect both before acting)",
			r.tag, err, r.tag)
	}
	r.pushed = true
	fmt.Fprintf(r.d.stdout, "tag: pushed %s\n", r.tag)
	return nil
}

type workflowRun struct {
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HeadSha    string `json:"headSha"`
	HeadBranch string `json:"headBranch"`
	URL        string `json:"url"`
}

// waitWorkflow waits for the Release workflow triggered by the tag push: a
// run whose headBranch is the tag and whose headSha is the tagged commit.
func (r *releaser) waitWorkflow(head string) error {
	lastStatus := "not started"
	err := r.wait(workflowTimeout, func() (bool, error) {
		out, err := r.d.run("", "gh", "run", "list", "--workflow", "release.yml", "--limit", "20",
			"--json", "databaseId,status,conclusion,headSha,headBranch,url")
		if err != nil {
			return false, fmt.Errorf("listing Release workflow runs: %v", err)
		}
		var runs []workflowRun
		if err := json.Unmarshal([]byte(out), &runs); err != nil {
			return false, fmt.Errorf("parsing gh run list output: %v", err)
		}
		lastStatus = "not started"
		for _, run := range runs {
			if run.HeadBranch != r.tag || run.HeadSha != head {
				continue
			}
			r.runURL = run.URL
			lastStatus = run.Status
			if run.Status != "completed" {
				return false, nil
			}
			if run.Conclusion != "success" {
				return false, fmt.Errorf("Release workflow run %s finished %s", run.URL, run.Conclusion)
			}
			return true, nil
		}
		return false, nil
	})
	if errors.Is(err, errTimeout) {
		return r.fail("workflow", "timed out after %s waiting for the Release workflow on %s (last status: %s)",
			workflowTimeout, r.tag, lastStatus)
	}
	if err != nil {
		return r.fail("workflow", "%v", err)
	}
	fmt.Fprintf(r.d.stdout, "workflow: ok %s\n", r.runURL)
	return nil
}

// short abbreviates a commit SHA for messages.
func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// binName is the npm bin shim name installed for a target OS.
func binName(goos string) string {
	if goos == "windows" {
		return "bonsai.cmd"
	}
	return "bonsai"
}

// installedBin is the path of the installed bonsai shim under prefix.
func installedBin(prefix, goos string) string {
	return filepath.Join(prefix, "node_modules", ".bin", binName(goos))
}
