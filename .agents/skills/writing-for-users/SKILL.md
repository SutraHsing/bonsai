---
name: writing-for-users
description: Writing Bonsai's user-facing docs — the README and the manual. Use when creating or editing README.md, writing a manual page, or deciding where a feature's user-facing documentation belongs.
---

Reference for the documents a user reads: the README and, once it exists, the
manual. Their criterion is the opposite of writing-for-agents'. An agent
document is judged by whether a run gets the task right: every branch covered, nothing left out. A user document is judged by a first-time reader's
first look: they skim, stop once they have enough, and leave. Leaving things out is normal; putting everything in is what goes wrong.

## README

Answer three questions, in order:

1. What is this?
2. Is it for me?
3. How do I get my first success fastest?

Then stop. Keep a line only if it passes the **first-success test**:
delete it — can a newcomer still reach first success? If yes, it is not README
material. The supported-platform list, the tagline, the bonsai metaphor, and
the Philosophy section pass because they answer "is it for me" and "why";
operational detail — per-platform mechanics, flag tables, update and conflict
semantics — fails.

- **Default path first.** One install command, one init, one entry command.
  Alternative install methods get one sentence with a link; the differences between platforms belong in the manual, not beside the default path at the top of the README.
- **Describe behaviour, not mechanism.** Say what the user gets ("a hook names
  the session's task"); the files, switches, and trust prompts behind it are for the tool itself to explain, through `--help`, interactive prompts, init output, and error text. When a README passage has to work around an awkward behaviour of the tool, the tool is what should be changed.
- **A feature's reason and design go to `docs/`, not the README.** Most people who read the README have come to use Bonsai, and few of them will change it, so the README says what they get, and the documents under `docs/` say why it was built that way. One reason belongs in both places: a principle that says what Bonsai itself is a judgement about. It can be a reason to use Bonsai, so it also goes under Philosophy.
- **The quick start is run, not only read.** When an install or init flow changes, follow the README's steps from a clean start. Following them shows whether they work; reading them does not.

A README change that adds lines names the first-success test each added
passage passes.

## Manual

The manual holds the operational detail the README leaves out: deeper
operations, platform differences, troubleshooting, complete flags. It documents usage and troubleshooting, not the reasons behind the design: the codebase is the spec, and the manual does not describe the design.

Until the manual exists, each detail goes where it will stay — `--help`, prompts, error text, code comments — and not into the README for the time being.
Release matrices (packages, platforms) live in release notes or the package
page. Each meaning is written once, where it will stay. Then the manual has nothing to move when it is written, and the README does not have to be cut a second time.
