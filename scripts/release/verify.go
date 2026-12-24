package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// npmPackages are the seven published npm packages: the entry package plus
// one per release target.
var npmPackages = []string{
	"bonsai-do",
	"bonsai-do-darwin-arm64",
	"bonsai-do-darwin-x64",
	"bonsai-do-linux-arm64",
	"bonsai-do-linux-x64",
	"bonsai-do-windows-arm64",
	"bonsai-do-windows-x64",
}

const (
	entryPackage  = "bonsai-do"
	installLine   = "npm install --global bonsai-do"
	checksumFile  = "checksums.txt"
	releaseAssets = 7
)

// verify checks the published release after the workflow: the GitHub
// Release, the npm packages and a temporary install.
func (r *releaser) verify() error {
	if err := r.verifyRelease(); err != nil {
		return err
	}
	if err := r.verifyNpm(); err != nil {
		return err
	}
	if err := r.verifyInstall(); err != nil {
		return err
	}
	fmt.Fprintf(r.d.stdout, "verified %s\n", r.tag)
	return nil
}

type releaseAsset struct {
	Name string `json:"name"`
}

type releaseView struct {
	Body    string         `json:"body"`
	IsDraft bool           `json:"isDraft"`
	URL     string         `json:"url"`
	Assets  []releaseAsset `json:"assets"`
}

// verifyRelease checks the GitHub Release body and assets.
func (r *releaser) verifyRelease() error {
	out, err := r.d.run("", "gh", "release", "view", r.tag, "--json", "body,assets,isDraft,url")
	if err != nil {
		return r.fail("release", "viewing release %s: %v", r.tag, err)
	}
	var rel releaseView
	if err := json.Unmarshal([]byte(out), &rel); err != nil {
		return r.fail("release", "parsing gh release view output: %v", err)
	}
	if rel.IsDraft {
		return r.fail("release", "release %s is still a draft", r.tag)
	}
	if err := checkReleaseBody(rel.Body); err != nil {
		return r.fail("release", "release %s body: %v", r.tag, err)
	}
	names := make([]string, 0, len(rel.Assets))
	for _, asset := range rel.Assets {
		names = append(names, asset.Name)
	}
	if err := checkReleaseAssets(names); err != nil {
		return r.fail("release", "release %s assets: %v", r.tag, err)
	}
	fmt.Fprintf(r.d.stdout, "release: ok %s\n", rel.URL)
	return nil
}

// checkHighlights reports whether release notes are non-empty and open with
// the "## Highlights" heading.
func checkHighlights(notes string) error {
	if strings.TrimSpace(notes) == "" {
		return errors.New("release notes are empty")
	}
	first := strings.TrimSpace(strings.Split(notes, "\n")[0])
	if first != "## Highlights" {
		return fmt.Errorf("first line is %q, want %q", first, "## Highlights")
	}
	return nil
}

// checkReleaseBody validates the published release body: after any leading
// blank lines the first non-empty line is the Highlights heading, a
// Changelog heading is present, and no leaked chore(task): line appears.
func checkReleaseBody(body string) error {
	lines := strings.Split(body, "\n")
	first := ""
	for _, line := range lines {
		if t := strings.TrimSpace(line); t != "" {
			first = t
			break
		}
	}
	if first != "## Highlights" {
		return fmt.Errorf("first non-empty line is %q, want %q", first, "## Highlights")
	}
	hasChangelog := false
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "## Changelog" {
			hasChangelog = true
		}
		if strings.Contains(line, "chore(task):") {
			return fmt.Errorf("contains a chore(task): line: %q", t)
		}
	}
	if !hasChangelog {
		return errors.New("missing a ## Changelog heading")
	}
	return nil
}

// checkReleaseAssets requires exactly seven assets including checksums.txt.
func checkReleaseAssets(names []string) error {
	if len(names) != releaseAssets {
		return fmt.Errorf("%d assets, want %d (%s)", len(names), releaseAssets, strings.Join(names, ", "))
	}
	for _, name := range names {
		if name == checksumFile {
			return nil
		}
	}
	return fmt.Errorf("missing %s", checksumFile)
}

// verifyNpm polls the npm registry until all seven packages point latest at
// the new version and the entry package README carries the install line.
// Registry propagation is the only reason to wait here; a timeout names
// what was still not ready.
func (r *releaser) verifyNpm() error {
	var pending []string
	err := r.wait(npmTimeout, func() (bool, error) {
		pending = r.npmPending()
		return len(pending) == 0, nil
	})
	if errors.Is(err, errTimeout) {
		return r.fail("npm", "timed out after %s waiting for the registry; not ready: %s",
			npmTimeout, strings.Join(pending, "; "))
	}
	if err != nil {
		return r.fail("npm", "%v", err)
	}
	fmt.Fprintf(r.d.stdout, "npm: all %d packages at %s\n", len(npmPackages), r.version)
	return nil
}

// npmPending lists what the registry still lacks: per package a latest tag
// not at the target version (or a failed query), and the entry README.
func (r *releaser) npmPending() []string {
	var pending []string
	for _, pkg := range npmPackages {
		out, err := r.d.run("", "npm", "view", pkg, "dist-tags.latest", "--registry", npmRegistry)
		if err != nil {
			pending = append(pending, fmt.Sprintf("%s latest: %v", pkg, err))
			continue
		}
		if got := strings.TrimSpace(out); got != r.version {
			pending = append(pending, fmt.Sprintf("%s latest is %q, want %q", pkg, got, r.version))
		}
	}
	readme := entryPackage + "@" + r.version
	out, err := r.d.run("", "npm", "view", readme, "readme", "--registry", npmRegistry)
	switch {
	case err != nil:
		pending = append(pending, fmt.Sprintf("%s readme: %v", readme, err))
	case !strings.Contains(out, installLine):
		pending = append(pending, fmt.Sprintf("%s readme lacks %q", readme, installLine))
	}
	return pending
}

// verifyInstall installs the entry package into a temporary prefix and
// checks the installed bonsai reports the tag version.
func (r *releaser) verifyInstall() error {
	tmp, err := r.d.tempDir()
	if err != nil {
		return r.fail("install", "creating temporary directory: %v", err)
	}
	defer r.d.removeAll(tmp)
	if _, err := r.d.run(tmp, "npm", "install", "--prefix", tmp, entryPackage+"@"+r.version, "--registry", npmRegistry); err != nil {
		return r.fail("install", "installing %s@%s: %v", entryPackage, r.version, err)
	}
	out, err := r.d.run(tmp, installedBin(tmp, r.d.goos), "--version")
	if err != nil {
		return r.fail("install", "running installed bonsai: %v", err)
	}
	want := "bonsai " + r.tag
	if got := strings.TrimSpace(out); got != want {
		return r.fail("install", "installed bonsai --version reported %q, want %q", got, want)
	}
	fmt.Fprintf(r.d.stdout, "install: ok (%s)\n", want)
	return nil
}
