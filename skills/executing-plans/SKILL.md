---
name: executing-plans
description: Execute an implementation plan inline in the current session when your human partner chose inline execution or no subagent tool is available.
---

# Executing Plans

## Overview

Implement each task yourself in this session, review each task yourself, and run one fresh whole-branch review at the end. Inline execution trades per-task isolated context for lower cost. Use the brief as the spec and the ledger as the record. Run TDD for every task and verify every step with a failing then passing test.

### Rule: Narration

Write at most one short line between tool calls. The ledger and tool outputs carry the record.

### Rule: Continuous execution

Do not pause between tasks to ask whether to continue. Execute every task in the plan without stopping.

### Rule: Decisions

Resolve conflicts, ambiguities, and plan defects yourself. The spec is binding authority, the plan is its argument, and your judgment settles gaps. Record every decision in the ledger as: Ruling: <what you decided> - <why> - <what it costs if wrong>. Deviating without a ledgered ruling is a secret decision.

### Rule: Four stops

Stop and ask only for: (1) an irreversible or destructive operation, (2) a security-sensitive action, (3) an external side effect norms require asking about (merge, push to shared branch, publish), or (4) a plan so broken that every path forward is a guess.

## When

- You have a plan from task-runner:to-tickets or spec-driven-development and your human partner chose inline execution.
- Your harness lacks a subagent tool (see ../../references/harness-mappings/). Never fabricate a dispatch. Run the plan inline.
- Tasks are mostly independent (same precondition as subagent-driven-development).
A fully specified plan runs well on a mid-tier session model. Reserve the most capable model for the separate final review and tell your human partner when they pick inline. Prefer subagent-driven-development for per-task review gates or long plans where later tasks would run on compacted context.

## Process

### Diagram

digraph process { rankdir=TB; subgraph cluster_per_task { label="Per Task"; "task-start: brief + BASE; read the brief" [shape=box]; "Work the steps in order: TDD, run every verification, read every output" [shape=box]; "Step output matches plan's Expected?" [shape=diamond]; "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" [shape=box]; "Commit as the plan's commit steps say" [shape=box]; "Completion contract met?" [shape=diamond]; "task-done: run tests, ledger the result; mark todo complete" [shape=box]; } "Setup: workspace, workspace + ledger, read plan + spec, pre-flight scan" [shape=box]; "More tasks remain?" [shape=diamond]; "Final whole-branch review (fresh reviewer if you have one)" [shape=box]; "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger" [shape=box]; "Final review clean: delete this plan's workspace" [shape=box]; "Use finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen]; "Setup: workspace, workspace + ledger, read plan + spec, pre-flight scan" -> "task-start: brief + BASE; read the brief"; "task-start: brief + BASE; read the brief" -> "Work the steps in order: TDD, run every verification, read every output"; "Work the steps in order: TDD, run every verification, read every output" -> "Step output matches plan's Expected?"; "Step output matches plan's Expected?" -> "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" [label="no"]; "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" -> "Work the steps in order: TDD, run every verification, read every output"; "Step output matches plan's Expected?" -> "Commit as the plan's commit steps say" [label="yes, last step"]; "Commit as the plan's commit steps say" -> "Completion contract met?"; "Completion contract met?" -> "Work the steps in order: TDD, run every verification, read every output" [label="no - finish the task"]; "Completion contract met?" -> "task-done: run tests, ledger the result; mark todo complete" [label="yes"]; "task-done: run tests, ledger the result; mark todo complete" -> "More tasks remain?"; "More tasks remain?" -> "task-start: brief + BASE; read the brief" [label="yes"]; "More tasks remain?" -> "Final whole-branch review (fresh reviewer if you have one)" [label="no"]; "Final whole-branch review (fresh reviewer if you have one)" -> "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger"; "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger" -> "Final review clean: delete this plan's workspace"; "Final review clean: delete this plan's workspace" -> "Use finishing-a-development-branch"; }

## Setup

### Rule: Workspace choice

Default to the current checkout. Use `using-git-worktrees` only when the user asks for branch plus PR isolation or parallel work. If the user chooses a worktree, load `using-git-worktrees` and work there. Otherwise stay in the current checkout. Never start on main or master without explicit consent.

### Rule: Shared workspace and ledger

Conversation memory does not survive compaction, so track progress in the ledger, not just todos. The workspace format matches subagent-driven-development so executors can hand off mid-flight.

- Run ../subagent-driven-development/scripts/sdd-workspace PLAN_FILE by its absolute path from the execution working tree. It prints this plan's git-ignored directory (<repo-root>/.bbq/sdd/<plan-basename>/) for its ledger, briefs, and review packages. Never touch another plan's directory.
- Check <workspace>/progress.md. If line 1 names your plan file, skip tasks marked "Task <N>: complete" and resume at the first incomplete task. After compaction, trust the ledger and git log over memory. If line 1 names a different plan, leave it alone and start your own.
- Create the ledger with line 1: # SDD ledger - plan: <plan file path>.
- If git clean -fdx wipes the workspace, recover progress from git log.
### Rule: Read plan and spec

Read the plan once, note Global Constraints, and create a todo per task. If the plan names a Spec, read it as binding authority. If no spec is reachable, note that in the ledger so rulings are marked provisional.

### Rule: Required sub-skill

Load test-driven-development before Task 1. Plan steps mentioning failing tests do not exempt you from loading it.

### Rule: Pre-flight scan

Before Task 1, scan Interfaces blocks for conflicts between earlier Produces and later Consumes. Log one ledger row per shared interface pair (tasks, produces vs consumes, finding). If no tasks share interfaces, log: Pre-flight: no shared interfaces. Rule conflicts against the spec, record each ruling beside its row, and start Task 1.

## Task Loop

### Rule: Context hygiene

Redirect long test output to a workspace file and read its tail. Read each task's brief, not the full plan.

### 1. Take the task

- Run scripts/task-start PLAN_FILE N by absolute path from the execution working tree. It prints the brief path and BASE commit. Read every brief even if you remember setup because the brief holds exact values, signatures, and test cases.
- Mark the task todo in_progress. Piggyback bookkeeping (such as ledger appends) onto work calls like commits rather than spending a separate turn.
### 2. Work the steps

Follow steps in RED-GREEN order under test-driven-development. Write and run each test first. A test that passes before implementation is a defect in the test.

Compare every command's output against its Expected: line:

**name: Matches:** Move to the next step.

**name: Code is wrong:** Use systematic-debugging. Fix the root cause, never patch the symptom.

**name: Plan is wrong:** For spec contradictions, mismatched interfaces, or broken commands, choose the smallest spec-compliant fix. Ledger it as: Task <N>: Ruling: <finding> - <what you decided and why>. Later tasks read this from the ledger.

Commit per the plan's commit steps. Multiple commits per task are fine. BASE is always the review range start, never HEAD~1.

### 3. Completion contract

Verify all four items with direct evidence in this session before logging completion. Governed by required sub-skill verification-before-completion. If anything is missing, finish it first.

- Every test named in the brief exists, ran in this task, and had its output read.
- The final test run passed via task-done, which writes the command and result into the ledger.
- Every Expected: line in the brief was compared against real output.
- Every deviation from the brief has a Ruling: line in the ledger.
### 4. Complete the task

Run scripts/task-done PLAN_FILE N BASE -- <test command> by absolute path from the execution working tree using the task's full test command. It stores full output in the workspace, prints the tail, and appends the completion line only if tests pass:

#### Format

Task <N>: complete (commits <base7>..<head7>, tests: <command> -> <result>)

A failing run records nothing and leaves the task incomplete. When it records, mark the todo complete and take the next task.

## Final Review

Run ../subagent-driven-development/scripts/review-package PLAN_FILE MERGE_BASE HEAD by absolute path from the execution working tree (MERGE_BASE is the branch fork commit, e.g. git merge-base main HEAD) and review from the printed file.

### With a subagent tool

Dispatch the reviewer explicitly on the most capable available model (do not omit the model and inherit a weaker session model). Use code-review (Standards + Spec compliance) with the package path, plan and spec paths, verbatim Review Focus section if present, and a pointer to ledger Ruling: lines. Never skip this fresh review or replace it with your own diff read.

### Without a subagent tool

Read ../code-review/SKILL.md and self-review the package in a separate pass after the last task's ledger line. Ledger: Final review: self-review (no subagent tool), and note this in your final message so your human partner knows.

### Triage

Re-grade all findings by real user effect before acting. Reviewer labels are advice. A Minor label given only because the spec was silent grades the spec, not the user effect. Turn every "Declined to judge" item into a ruling: Final: Ruling: <behavior> - <user effect and why it stands or becomes a finding> - <cost if wrong>.

- **Critical and Important:** Enter ONE fix pass.
- **Minor:** Ledger as: Final: minor (deferred): <one-liner> and include under "Deferred minors". Never fix minors and never turn them into rulings.
Fix Critical and Important findings yourself in ONE pass using TDD: write a reproducing failing test, make it pass, then run the full suite. Ledger each fix as: Final: fixed <finding> - <test name> RED->GREEN, suite <N>/<N>. Do not dispatch a re-review because the covering tests and green suite already prove the fix. Any finding you decline to fix becomes a ruling: Final: Ruling: <finding> - <why the code stands> - <cost if wrong>. Never run a second fix pass.

## Finish

- **n: 1:** Before deleting anything, copy every Ruling: line (in order, with cost if wrong) into your final message under "Rulings I made" and every minor (deferred) line under "Deferred minors". Both lists must be exhaustive.
- **n: 2:** After the final review is clean and fixes are committed, delete this plan's workspace directory. Leave sibling plan directories untouched.
- **n: 3:** Run finishing-a-development-branch.
## Rationalizations

| Excuse | Reality |
| :--- | :--- |
| I remember what Task N says | You remember a summary. Read the brief for exact values. |
| Plan code is right, skip watching the test fail | A test you never saw fail proves nothing. Run it. |
| Run the full suite at the end instead of per step | Per-step runs isolate which step broke. End-of-task runs are not a substitute. |
| Plan is wrong, I will just do the right thing | Do the right thing and ledger the ruling. Unledgered deviations are secret decisions. |
| Write ledger lines after a few tasks | Compaction hits without warning. Log one line per task with the commit. |
| Check in before the next task | Inline was chosen to save turns and time. Only the four stops pause execution. |
| I read my own diff, final reviewer is redundant | Same author means same blind spots. Keep the one fresh context. |
| Tests should pass, the change was trivial | Should is not evidence. The contract requires the command and output. |
| Subagents are slow, skip final review too | One whole-branch review is the floor, not the ceiling. |
| Reviewer said Minor, so it is Minor | Re-grade by user effect, not spec silence, then gate. |
| Fix is obvious, skip failing test first | The failing test proves the finding was real and is now fixed. |
| Fix the minors while I am in there | Unrequested minor fixes add churn and risk. Ledger them for your partner. |
