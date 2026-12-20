---
name: subagent-driven-development
description: Execute an implementation plan with independent tasks in the current session by dispatching a fresh subagent per task.
---

# Subagent Driven Development

## Overview

Dispatch a fresh implementer for each task. Review spec compliance and code quality after each task. Review the full branch at the end.

Give each implementer only the instructions and context for its task. Keep session history in the controller so workers stay focused and the controller retains context to coordinate.

Narrate at most one short line between tool calls. Record progress in the ledger and tool results. Execute all tasks without pausing to ask whether to continue.

Use the spec to resolve conflicts. Use your judgment when the spec and plan give no answer, including cap exceptions. Record every decision in the ledger as "Ruling: <what you decided> | <why> | <what it costs if wrong>" and continue. The ledger keeps decisions visible and reversible.

### Stop Conditions

Stop and ask only before: (1) an irreversible or destructive operation, (2) a security-sensitive action, (3) a side effect outside this worktree that requires approval (merging, pushing to a shared branch, publishing), or (4) a plan that leaves no way forward without guessing.

## When To Use

### Diagram

digraph when_to_use { "Have implementation plan?" [shape=diamond]; "Tasks mostly independent?" [shape=diamond]; "Partner chose inline, or no subagent tool?" [shape=diamond]; "subagent-driven-development" [shape=box]; "executing-plans" [shape=box]; "Manual execution or brainstorm first" [shape=box]; "Have implementation plan?" -> "Tasks mostly independent?" [label="yes"]; "Have implementation plan?" -> "Manual execution or brainstorm first" [label="no"]; "Tasks mostly independent?" -> "Partner chose inline, or no subagent tool?" [label="yes"]; "Tasks mostly independent?" -> "Manual execution or brainstorm first" [label="no - tightly coupled"]; "Partner chose inline, or no subagent tool?" -> "executing-plans" [label="yes"]; "Partner chose inline, or no subagent tool?" -> "subagent-driven-development" [label="no"]; }

### Comparison

Dispatches a fresh subagent per task to avoid context pollution instead of running all tasks in one context.

Reviews spec compliance and code quality after every task instead of only at the end.

Costs a fresh context per task and per review, whereas inline costs one context plus one final reviewer.

Both run in this session, share the same plan workspace and ledger, and never pause between tasks.

## Process

### Diagram

digraph process { rankdir=TB; subgraph cluster_per_task { label="Per Task"; "Dispatch implementer subagent (./implementer-prompt.md)" [shape=box]; "Implementer asks questions?" [shape=diamond]; "Answer questions, provide context" [shape=box]; "Implementer implements, tests, commits, self-reviews" [shape=box]; "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)" [shape=box]; "Spec ✅ and quality approved?" [shape=diamond]; "Fix loop: read references/fix-loop.md before every round" [shape=box]; "Append completion to ledger, mark todo complete" [shape=box]; } "Setup: workspace, ledger check, read plan, pre-flight review" [shape=box]; "More tasks remain?" [shape=diamond]; "Final review and finish: read references/final-review.md" [shape=box]; "Final review clean: delete this plan's workspace" [shape=box]; "Use finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen]; "Setup: workspace, ledger check, read plan, pre-flight review" -> "Dispatch implementer subagent (./implementer-prompt.md)"; "Dispatch implementer subagent (./implementer-prompt.md)" -> "Implementer asks questions?"; "Implementer asks questions?" -> "Answer questions, provide context" [label="yes"]; "Answer questions, provide context" -> "Implementer implements, tests, commits, self-reviews"; "Implementer asks questions?" -> "Implementer implements, tests, commits, self-reviews" [label="no"]; "Implementer implements, tests, commits, self-reviews" -> "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)"; "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)" -> "Spec ✅ and quality approved?"; "Spec ✅ and quality approved?" -> "Append completion to ledger, mark todo complete" [label="yes"]; "Spec ✅ and quality approved?" -> "Fix loop: read references/fix-loop.md before every round" [label="no"]; "Fix loop: read references/fix-loop.md before every round" -> "Append completion to ledger, mark todo complete" [label="addressed, or parked at the cap"]; "Append completion to ledger, mark todo complete" -> "More tasks remain?"; "More tasks remain?" -> "Dispatch implementer subagent (./implementer-prompt.md)" [label="yes"]; "More tasks remain?" -> "Final review and finish: read references/final-review.md" [label="no"]; "Final review and finish: read references/final-review.md" -> "Final review clean: delete this plan's workspace"; "Final review clean: delete this plan's workspace" -> "Use finishing-a-development-branch"; }

## Setup

Default to the current checkout. Use `using-git-worktrees` only when the user asks for branch plus PR isolation or parallel work. Never implement on main or master without explicit consent from your human partner.

Conversation memory does not survive compaction. Controllers that lose track re-dispatch completed task sequences. Track progress in a ledger file, not only in todos.

### 1.

Run `bash scripts/sdd-workspace PLAN_FILE` by its absolute path from your active working tree. It prints this plan's git-ignored directory under `<repo-root>/.bbq/sdd/`, which holds its ledger, briefs, reports, and review packages. Never read or write another plan's directory.

### 2.

Check `<workspace>/progress.md`. If it exists, read references/resuming.md first to verify ownership and find where to resume.

### 3.

Create the ledger with the first line `# SDD ledger - plan: <plan file path>`. After compaction, trust the ledger and `git log` over your memory. If `git clean -fdx` removes the scratch workspace, recover from `git log`.

### 4.

Read the plan once, note its context and Global Constraints, and create one todo per task. If the plan names a Spec, read it too because conflicts resolve against the spec. If no spec is reachable, note that in the ledger because rulings without a spec are provisional.

### 5.

Before dispatching Task 1, read references/preflight.md and run the conflict scan. Write its table and rulings to the ledger.

## Model Selection

Specify the model for every dispatch. Omitting it inherits the session model, which may cost more than the role needs.

- **Fast, low-cost:** One- or two-file tasks with a complete spec, full code to transcribe, or a mechanical single-file fix.
- **Standard:** Integration, pattern matching, debugging, and implementation from prose. A cheaper model can take two to three times as many turns and cost more overall.
- **Most capable:** Architecture, design, and the final whole-branch review.
- **Task reviews:** Scale to the diff. Use at least a mid-tier model for initial reviews. Use a low- or mid-tier model for focused re-reviews of small fixes.
- **Fix rounds 4-5:** Use a model at least one tier above the stuck implementer.
## Task Loop

**name: Batching:** When the plan lists several small, same-shape edits across files, read references/batching.md before dispatching.

**name: Context discipline:** Everything pasted into a dispatch or printed by a subagent stays in controller context for the rest of the session. Pass artifacts as file paths.

**name: Waiting:** Never poll with short timeouts, and never sit in an open-ended silent wait. Keep doing local work (ledger updates, review packages, reading reports) while subagents run. When idle, wait in bounded five- to ten-minute stretches where supported. Between stretches, post one status line, list live children, and chase any that finished without reporting.

### 1.

Record BASE (`git rev-parse HEAD`) before dispatching so review packages and fix diffs cover the full task.

#### Rule: Task brief

Run `bash scripts/task-brief PLAN_FILE N` by its absolute path from your active working tree. It writes the full task text to a unique file and prints the path. Keep the brief as the single source of exact values (numbers, magic strings, signatures, test cases). Never make a subagent read the whole plan file.

#### Rule: Dispatch contents

Include only: (1) one line on where this task fits, (2) the brief path ("read this first, it holds your exact requirements"), (3) interfaces and decisions from prior tasks not in the brief, (4) your resolution of any ambiguity in the brief, and (5) the report-file path and contract. Never paste accumulated prior-task history into later dispatches.

#### Rule: Report file

Name the report file after the brief (`.../task-N-brief.md` to `.../task-N-report.md`). The implementer writes the full report there and returns only status, commits, a one-line test summary, and concerns.

#### Rule: No subagents

Keep the no-subagents contract from implementer-prompt.md. Implementers never spawn helpers or reviewers because you dispatch the task review after their report.

#### Rule: Parked findings

If a prior task parked a finding in code this task touches, include a pointer to that ledger entry.

#### Rule: Tracking and sequencing

Record the implementer's agent ID so fix rounds 1-3 can resume it. Never run multiple implementation subagents in parallel.

### 2.

#### DONE

Run `bash scripts/review-package PLAN_FILE BASE HEAD` by its absolute path from your active working tree using the recorded BASE (never `HEAD~1`, which drops earlier commits in multi-commit tasks). Dispatch the task reviewer with the printed path.

#### DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED

Read references/handling-reports.md and follow it every time.

#### Rule: Questions

If an implementer asks questions before starting or mid-task, answer clearly with full context and do not rush it.

### 3.

Per-task reviews are task-scoped gates. Broad review happens once at the final whole-branch review. Never skip task review, and require both verdicts (spec compliance and task quality). Self-review never replaces task review.

#### Rule: Review package

Run `bash scripts/review-package PLAN_FILE BASE HEAD` by its absolute path from your active working tree and pass the printed path to the reviewer. Without bash, redirect `git log --oneline`, `git diff --stat`, and `git diff -U10` for BASE..HEAD to one uniquely named file. Use recorded BASE, never `HEAD~1`. Never dispatch a reviewer without a diff file.

#### Rule: Reviewer inputs

Pass three paths (brief file, report file, review package) plus the binding Global Constraints copied verbatim from the plan or spec (exact values, formats, and component relationships). Omit process rules already in task-reviewer-prompt.md.

#### Rule: Scope limits

Do not add open-ended directives like "check all uses" or "run race tests if useful" without a concrete task-specific reason. Do not ask reviewers to re-run tests already evidenced in the report.

#### Rule: No pre-judging

Never tell a reviewer to ignore or downgrade a specific issue. Phrases like "do not flag", "don't treat X as a defect", "at most Minor", or "the plan chose" mean you are pre-judging. Let the reviewer raise findings and adjudicate in the loop.

#### Rule: Cannot verify

If the reviewer reports "⚠️ Cannot verify from diff" items, read references/cannot-verify.md before marking the task complete.

### 4.

Trigger the fix loop when review reports spec ❌, any Critical or Important finding, or a ⚠️ item you confirmed as a real gap. Read references/fix-loop.md before every round, even if you read it earlier, because it holds the round cap, breaker rules, and ledger format that compaction can erase.

### 5.

When review is clean or every open finding is parked with a ruling at the cap, append one completion line to the ledger:

#### clean

Task <N>: complete (commits <base7>..<head7>, review clean)

#### breaker

Task <N>: complete (commits <base7>..<head7>, <K> parked)

Mark the todo complete and move to the next task. Never move on while Critical or Important issues remain unfixed and unparked.

## Final Review

When every task is complete, read references/final-review.md and follow it for the whole-branch review, its single fix wave, and workspace cleanup.

## Rationalizations

| Excuse | Reality |
| :--- | :--- |
