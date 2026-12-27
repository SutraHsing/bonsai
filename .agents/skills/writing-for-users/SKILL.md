---
name: writing-for-users
description: Writing Bonsai's user-facing docs — the README and the manual. Use when creating or editing README.md, writing a manual page, or deciding where a feature's user-facing documentation belongs.
---

Reference for the documents a user reads: the README and, once it exists, the
manual. Their criterion is the opposite of writing-for-agents'. An agent
document is judged by whether a run gets the task right: every branch covered,
completeness rewarded. A user document is judged by a first-time reader's
first look: they skim, stop once they have enough, and leave. Omission is
normal; completeness is the failure mode.

## README

Answer three questions, in order:

1. What is this?
2. Is it for me?
3. How do I get my first success fastest?

Then stop. A line earns its place only through the **first-success test**:
delete it — can a newcomer still reach first success? If yes, it is not README
material. The supported-platform list, the tagline, the bonsai metaphor, and
the Philosophy section pass because they answer "is it for me" and "why";
operational detail — per-platform mechanics, flag tables, update and conflict
semantics — fails.

- **Default path first.** One install command, one init, one entry command.
  Alternative install methods compress to a sentence with a link; branches
  belong to the manual, not beside the default on the first screen.
- **Promise behaviour, not mechanism.** Say what the user gets ("a hook names
  the session's task"); the files, switches, and trust prompts that make it
  happen are the tool's own job to tell through `--help`, interactive
  prompts, init output, and error text. A README passage patching over an
  awkward tool behaviour points at the tool to change.
- **A feature's reason and design go to `docs/`, not the README.** Most people who read the README have come to use Bonsai, and few of them will change it, so the README says what they get, and the documents under `docs/` say why it was built that way. One reason belongs in both places: a principle that says what Bonsai itself is a judgement about. It can be a reason to use Bonsai, so it also goes under Philosophy.
- **The quick start is walked.** When an install or init flow changes, run
  the README's path from zero. That walk validates it, not a read-through.

A README change that adds lines names the first-success test each added
passage passes.

## Manual

The manual holds the operational detail the README rejects: deeper
operations, platform differences, troubleshooting, complete flags. It
documents usage and troubleshooting, not design truth; the codebase is the spec,
and the manual never competes with it.

Until the manual exists, each detail goes to its final home now — `--help`,
prompts, error text, code comments — instead of parking in the README.
Release matrices (packages, platforms) live in release notes or the package
page. Each meaning written once in its final home lets the manual grow fresh
and spares the README a second trim.
