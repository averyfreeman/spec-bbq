---
name: code-review
description: Review changes since a fixed point on two parallel axes (Standards and Spec) and verify incoming code review feedback before acting. Use for branches, PRs, commit ranges, or review comments.
---

# Code Review

## Overview

Review the diff between HEAD and a user-supplied fixed point on two parallel axes, then aggregate their findings without mixing contexts.

## Axes

- **Standards:** Check conformance to documented repo coding standards and the Fowler smell baseline.
- **Spec:** Check faithful implementation of the originating issue or spec.
## Process

### 1.

Use the user's fixed point (commit SHA, branch, tag, main, HEAD~5). If omitted, default to git merge-base main HEAD, or ask if ambiguous.

Confirm the fixed point resolves with git rev-parse <fixed-point> and the diff is non-empty. If a plan file is active, run ../subagent-driven-development/scripts/review-package <plan-file> <fixed-point> HEAD to write the commit list, stat summary, and full diff into one file under .bbq/sdd/ for both sub-agents. Otherwise capture git diff <fixed-point>...HEAD and git log <fixed-point>..HEAD --oneline.

### 2.

#### Order

### 3.

Collect repo coding standard files such as CODING_STANDARDS.md, AGENTS.md, or CONTRIBUTING.md. Always add the Fowler smell baseline (Refactoring, ch.3), even when the repo documents nothing.

#### Rules

##### Rule: Repo overrides

A documented repo standard always wins. Suppress any baseline smell it endorses.

##### Rule: Judgment call

Label each smell as a heuristic ("possible Feature Envy"), never a hard violation. Skip anything tooling enforces.

#### Smells

- **Mysterious Name:** Name does not reveal what the function, variable, or type does or holds. (fix: Rename it. If no honest name fits, the design is murky.)
- **Duplicated Code:** Same logic shape appears in multiple hunks or files in the change. (fix: Extract the shared logic and call it from both sites.)
- **Feature Envy:** Method reaches into another object's data more than its own. (fix: Move the method onto the data it uses.)
- **Data Clumps:** Same fields or parameters keep traveling together. (fix: Bundle them into one type and pass that.)
- **Primitive Obsession:** Primitive or string stands in for a domain concept. (fix: Give the concept its own small type.)
- **Repeated Switches:** Same switch or if-cascade on one type repeats across the change. (fix: Replace with polymorphism or one shared map.)
- **Shotgun Surgery:** One logical change forces scattered edits across many files. (fix: Gather what changes together into one module.)
- **Divergent Change:** One file or module changes for several unrelated reasons. (fix: Split so each module changes for one reason.)
- **Speculative Generality:** Abstraction, parameters, or hooks added for needs outside the spec. (fix: Delete it and inline until a real need appears.)
- **Message Chains:** Long a.b().c().d() navigation the caller should not depend on. (fix: Hide the walk behind one method on the first object.)
- **Middle Man:** Class or function mostly delegates onward. (fix: Remove it and call the real target directly.)
- **Refused Bequest:** Subclass or implementer ignores or overrides most inherited behavior. (fix: Drop inheritance and use composition.)
### 4.

#### Prompt

Review package path (or diff command and commit list).

Standards files from step 3 plus the full smell baseline.

Report, per file/hunk where relevant: (a) every place the diff violates a documented standard, citing file and rule, and (b) any baseline smell you spot, naming it and quoting the hunk. Distinguish hard violations from judgment calls. Skip anything tooling enforces. Under 400 words.

#### Prompt

Review package path (or diff command and commit list).

Path or contents of the spec.

Report: (a) spec requirements that are missing or partial, (b) unrequested behavior in the diff (scope creep), and (c) implemented requirements that look wrong. Quote the spec line for each finding. Under 400 words.

### 5.

Present both reports under "## Standards" and "## Spec" headings, verbatim or lightly cleaned. Never merge or rerank across axes. End with one summary line: total findings per axis and the worst issue in each axis, if any.

## Feedback Handling

### 1.

Check the code, callers, and spec first. Never performatively agree ("You're absolutely right!") or blindly apply suggestions.

### 2.

If a reviewer misread code, missed a spec constraint, or proposed a change that breaks tests or YAGNI, explain why with file and line evidence.

### 3.

Write a failing test that reproduces the gap (test-driven-development), watch it fail, apply the minimal fix, and run verification-before-completion.
