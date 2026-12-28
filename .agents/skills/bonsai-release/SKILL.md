---
name: bonsai-release
description: Publishing a Bonsai release — prepare the version and highlights, use the repository release flow, and confirm the GitHub Release and npm packages are live. Use when cutting or publishing a Bonsai version.
---

Publish a Bonsai version (a `vX.Y.Z` tag) so users can install it from the
GitHub Release and npm, while every earlier version stays untouched.

## What the maintainer decides

- Whether to release, and the version number.
- The release highlights: a short, user-facing summary of what changed since
  the previous tag. Draft them from the commits when asked, but the
  maintainer confirms them; the automatic commit list is not the summary.
- The highlights live in `.github/release-notes/<tag>.md` and must be
  committed on `main` before the tag is created. The release flow refuses a
  tag without them.

## Invariants

- A pushed tag and a published npm version never move: never force-push,
  delete, or reuse a tag; never publish the same version twice. Fix a bad
  release by shipping the next version.
- A GitHub Release body can be corrected after publishing, or filled in later;
  that never changes the tag. Published npm metadata and READMEs cannot be
  changed, only a new version can carry a fix.
- Publish only from a clean, up-to-date `main` whose latest CI run succeeded. The
  repository release tool in `scripts/release` owns the mechanical steps
  (preflight, tag, waiting, verification); let it run to its verdict instead
  of reproducing its steps by hand.
- A failure stops the release at that stage. Inspect the reported tag and run
  URL before deciding anything; do not retry a tag push, a failed workflow, or an npm publish without having looked. Waiting for CI, the release workflow, or registry
  propagation is expected.
- Credentials stay out of chat, commands, and shell history; CI publishes
  npm with the repository's stored secret.

## Done

The release tool reports `verified <tag>`, which means:

- the GitHub Release `<tag>` has all seven assets, opens with the
  hand-written `## Highlights`, and keeps a filtered `## Changelog`;
- all seven npm packages (`bonsai-do` and the six platform packages) point
  their `latest` tag at the new version, the `bonsai-do` README is present,
  and an installed `bonsai` reports that version.

If the tool has not reached that verdict, say what stage failed; do not
describe the release as shipped.
