---
name: code-review
description: "Review changes since a fixed point along two parallel axes (Standards and Spec), and rigorously evaluate incoming code review feedback without blind compliance. Use when reviewing a branch, PR, or commit range, or when acting on review comments."
---

Two-axis review of the diff between `HEAD` and a fixed point the user supplies:

- **Standards**: does the code conform to this repo's documented coding standards and Fowler smell baseline?
- **Spec**: does the code faithfully implement the originating issue / spec?

Both axes run as **parallel sub-agents** so they don't pollute each other's context, then this skill aggregates their findings.

## Process

### 1. Pin the fixed point & package the diff

Whatever the user said is the fixed point (a commit SHA, branch name, tag, `main`, `HEAD~5`, etc.). If they didn't specify one, default to `git merge-base main HEAD` (or ask if ambiguous).

Before going further, confirm the fixed point resolves (`git rev-parse <fixed-point>`) and the diff is non-empty. When a plan file is active, you may run `../subagent-driven-development/scripts/review-package <plan-file> <fixed-point> HEAD` to write the commit list, stat summary, and full diff to a single review package file in `.bbq/sdd/` that both sub-agents read in one call. Otherwise capture `git diff <fixed-point>...HEAD` and `git log <fixed-point>..HEAD --oneline`.

### 2. Identify the spec source

Look for the originating spec, in this order:

1. A Spec Kit specification under `.specify/` or `specs/` matching the branch name or feature.
2. A path the user passed as an argument (`PLAN.md`, `SPEC.md`, etc.).
3. Issue references in the commit messages (`#123`, `Closes #45`, etc.).
4. If nothing is found, ask the user where the spec is. If they say there isn't one, the **Spec** sub-agent will skip and report "no spec available".

### 3. Identify the standards sources

Anything in the repo that documents how code should be written, such as `CODING_STANDARDS.md`, `AGENTS.md`, or `CONTRIBUTING.md`.

On top of whatever the repo documents, the Standards axis always carries the **smell baseline** below: a fixed set of Fowler code smells (_Refactoring_, ch.3) that applies even when a repo documents nothing. Two rules bind it:

- **The repo overrides.** A documented repo standard always wins; where it endorses something the baseline would flag, suppress the smell.
- **Always a judgment call.** Each smell is a labeled heuristic ("possible Feature Envy"), never a hard violation. Like any standard here, skip anything tooling already enforces.

Each smell reads *what it is* → *how to fix*; match it against the diff:

- **Mysterious Name**: a function, variable, or type whose name doesn't reveal what it does or holds. → rename it; if no honest name comes, the design's murky.
- **Duplicated Code**: the same logic shape appears in more than one hunk or file in the change. → extract the shared shape, call it from both.
- **Feature Envy**: a method that reaches into another object's data more than its own. → move the method onto the data it envies.
- **Data Clumps**: the same few fields or params keep traveling together (a type wanting to be born). → bundle them into one type, pass that.
- **Primitive Obsession**: a primitive or string standing in for a domain concept that deserves its own type. → give the concept its own small type.
- **Repeated Switches**: the same `switch`/`if`-cascade on the same type recurs across the change. → replace with polymorphism, or one map both sites share.
- **Shotgun Surgery**: one logical change forces scattered edits across many files in the diff. → gather what changes together into one module.
- **Divergent Change**: one file or module is edited for several unrelated reasons. → split so each module changes for one reason.
- **Speculative Generality**: abstraction, parameters, or hooks added for needs the spec doesn't have. → delete it; inline back until a real need shows.
- **Message Chains**: long `a.b().c().d()` navigation the caller shouldn't depend on. → hide the walk behind one method on the first object.
- **Middle Man**: a class or function that mostly just delegates onward. → cut it, call the real target direct.
- **Refused Bequest**: a subclass or implementer that ignores or overrides most of what it inherits. → drop the inheritance, use composition.

### 4. Spawn both sub-agents in parallel

**Standards sub-agent prompt** should include:

- The review package path (or diff command and commit list).
- The list of standards-source files you found in step 3, **plus the smell baseline from step 3** pasted in full.
- The brief: "Report, per file/hunk where relevant, (a) every place the diff violates a documented standard: cite the standard (file + the rule); and (b) any baseline smell you spot: name it and quote the hunk. Distinguish hard violations from judgment calls. Skip anything tooling enforces. Under 400 words."

**Spec sub-agent prompt** should include:

- The review package path (or diff command and commit list).
- The path or fetched contents of the spec.
- The brief: "Report: (a) requirements the spec asked for that are missing or partial; (b) behavior in the diff that wasn't asked for (scope creep); (c) requirements that look implemented but where the implementation looks wrong. Quote the spec line for each finding. Under 400 words."

### 5. Aggregate

Present the two reports under `## Standards` and `## Spec` headings, verbatim or lightly cleaned. Do **not** merge or rerank findings, because the two axes are deliberately separate. End with a one-line summary: total findings per axis, and the worst issue _within each axis_ (if any).

## Receiving & Acting on Code Review Feedback

When acting on findings from this review or external reviewer comments:
1. **Verify before agreeing**: Never performatively agree ("You're absolutely right!") or blindly implement suggestions. Check the actual code, callers, and spec first.
2. **Push back on false positives**: If a reviewer misread the code, missed a constraint in the spec, or proposed a change that breaks existing tests or YAGNI, explain why with concrete file/line evidence.
3. **Fix real defects with TDD**: For every valid finding, write a failing test that reproduces the gap first (`test-driven-development`), watch it fail, apply the minimal fix, and run `verification-before-completion`.
