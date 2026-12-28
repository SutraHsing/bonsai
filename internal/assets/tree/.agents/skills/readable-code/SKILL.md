---
name: readable-code
description: Writing and judging code comments, and deciding what belongs in a comment, in a directory's AGENTS.md or in the project's documents. Use when writing or changing code, when writing a comment or judging one, when auditing the comments around a change, and when a reason, a contract or a surprise has to be recorded somewhere.
bonsai-distribute: true
---

# Readable code

The standard for what gets written down beside code, and where. It has two uses. While you write code, it decides whether a comment should be written and what goes into it. When you audit a change, it says what to look at and what verdict to give each item.

## The code comes first

The codebase is the source of truth. A comment is updated by hand when the code changes, so it can drift from what it describes, and a reader who trusts it is misled. Code that explains itself is therefore preferred over a comment that explains it. Before you write a comment that says how the code works, change the code: rename the function or the variable so that the name says what it does, change the type so that the bad state cannot be built, or move the logic to where the reader looks for it. A comment is for why. It names a constraint that is not obvious, an alternative that was set aside, or a workaround the design cannot remove. A change that needs several comments to explain how it works has a design problem. Report the problem instead of documenting it.

## What is worth writing down

Write a fact down only when both of these hold: it is not in the code, and a reader who lacks the context of this change would be misled or puzzled without it. Three kinds of fact pass that test.

- **Intent.** Why the code is this way, and which alternative was set aside.
- **Contract.** A dependency on another service, another repository, or a runtime configuration that lives somewhere else.
- **Surprise.** The code shows how it works, yet it behaves differently from what a reader would expect.

Most changes record nothing. That is the normal result, not a gap.

## What to leave out

- What the code already says: restated names, steps, branches, types, field lists, the values of an enumeration.
- Pointers into documents that get archived or renumbered. Name the ticket or the function instead of a section number.
- Values that drift: counts, thresholds, durations, configuration values. Name the key or the constant.
- History and narration, such as "added for X", "we now", or "previously".
- Test comments that repeat the test name or the assertion.
- The narrative of the task, meaning what was done and why. That stays in the documents the task was planned with, and those are archived with the task.

## Where a reason lives

Pick the smallest place that fits the fact.

1. One function or one call site. A comment beside it is the default.
2. A principle that several files of one directory share, or a fact about another repository or the outside world that the code cannot show. That goes in the directory's `AGENTS.md`, and only when a comment is not enough for it.
3. A few files in a large directory that nesting cannot separate out. Use a rule file scoped by path only when the two places above do not work, because only some harnesses read it.

When a surprise concerns two places, write it once at the primary place and name that function at the other.

## A directory's AGENTS.md

A directory's `AGENTS.md` applies to every file under that directory. An agent reads it whenever it touches any file there, so it adds to the context on every such read. Before writing one, count two numbers: how many files would trigger it, and in how many files the surprise you want to record really occurs. The two numbers should be close.

- The surprise occurs in more than five files. Then it is not a fact about a few files but a principle for the whole directory. Write it as one principle, or as the documentation comment of the package, not as a warning and what to do about it.
- Far more files trigger it than contain the surprise. Then the file is at too high a directory level. Move it one level down, into the subdirectory that contains exactly those files.
- The files are scattered, and no subdirectory holds exactly them. Then do not use a directory's `AGENTS.md`. Write the comment at the primary place and name that function at the others.
- Keep it to one screen, with the surprise and the rule that prevents the error, and no history.
- Name the variable or the configuration key, never its value.
- Point at the file that holds a list of names, keys or versions, instead of copying the list.

## Instruction files

`AGENTS.md` is the real file. Where a directory's `CLAUDE.md` is a link to it, edit `AGENTS.md`. Every line of an instruction file must pass the no-op test: it changes what an agent does, or it points at something that exists. A line that does neither is removed, whatever it explains. An instruction file leaves out what the code shows, such as signatures, the directory layout, test matrices and line numbers.

## The project's documents

The documents that describe a whole project, such as its design notes, do not follow individual tasks. They change when the design or the architecture changes. A task touches them in one case only, when its change made a statement on one of their pages false. The reasons behind a task are not added to them. Those stay in the task's own documents.

## Markers

Two forms record a decision or a deferral so that a later task finds it.

- A decision gets a marker on the declaration it governs, written in the same edit as the declaration. The line starts with `ADR:` and states the decision and the option that was set aside. Write it in the comment syntax of the language.
- Deferred work gets `TODO(<ticket>)`, saying what is deferred and why.

## Writing a comment

Verify the claim against the code before you write it. A note that cannot be verified stays out. Write the comment in the same edit as the declaration it describes. The one who writes the code writes its comments. A review checks them afterwards, and it is only a check, not the way comments come to exist. When a constant, a name or a neighbouring function changes and a comment stops being true, rewrite the comment so that it points at the name, not the value.

## Auditing a change

The audit is best done by someone who did not write the change, because its author cannot judge well what the code already shows.

1. **Set the scope.** The files to audit are every file the change touched. In scope are the comments in each changed hunk and in its enclosing function or block, new and existing, and the directory's `AGENTS.md` files on the path from the repository root to each changed file. A file that was only read is out of scope.
2. **Design before comment.** For each comment that explains how the code works, ask whether a rename, a type change or a move would make it unnecessary. If it would, the verdict is that code change, and the comment goes. Keep such a comment only when it names a constraint the code cannot express.
3. **One verdict per item,** including the items that look fine: keep, trim, update or delete, each with a one-line reason. For trim and for update, give the replacement text.
4. **A false claim is deleted, not updated.** A change that made a comment or an instruction file false must fix it, even when the change itself adds nothing.
5. **Instruction files take the no-op test** as their verdict.

Done when every item in scope has a verdict, and every kept comment that explains how the code works names its constraint.
