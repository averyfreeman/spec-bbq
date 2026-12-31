---
name: ask-matt
description: Route to the right spec-bbq skill or run a slash-free pipeline shortcut (bbq discover, bbq ideate, bbq ship, bbq revise, bbq fix, bbq adopt, bbq extend, bbq deepen, bbq review) across 17 skills.
---

# Ask Matt

## Overview

spec-bbq combines Spec Kit (formal specs and brownfield adoption), Matt Pocock architecture records and reviews, and Superpowers discipline (strict TDD, systematic debugging, optional worktree isolation, subagent execution) into a 6-phase lifecycle with 17 non-overlapping skills. Ticket slicing lives in `task-runner:to-tickets`; queued execution lives in `task-runner:run-tasks`.

## Shortcuts

When the user writes any bbq shortcut in plain text without slash commands, run the pipeline across turns. Pause only at human decision gates (design approval, spec approval, or merge/PR confirmation).

- `bbq discover` (Backlog or roadmap audit): spec_kit_project_status -> brownfield-adoption (discover + feature-audit) -> improve-codebase-architecture -> prioritized 3-option roadmap via brainstorming
- `bbq ideate <idea>` (Brainstorm and stress-test a new idea): brainstorming (+ optional prototype spike) -> grilling -> domain-modeling (GLOSSARY.md + docs/adr/) -> spec-driven-development (specify)
- `bbq ship <idea>` (Undeveloped idea to published PR): brainstorming -> grilling -> spec-driven-development -> task-runner:to-tickets (PLAN.md) -> task-runner:run-tasks + test-driven-development -> verification-before-completion -> code-review -> finishing-a-development-branch
- `bbq revise` (Multi-focus codebase diagnostic router): spec_kit_project_status -> brownfield-adoption (discover) -> improve-codebase-architecture -> code-review -> routes into bbq fix, bbq adopt, bbq extend, or bbq deepen
- `bbq fix <symptom>` (Bugfixing and functional quality): systematic-debugging (+ find-polluter.sh if test pollution) -> test-driven-development (failing regression test -> minimal fix) -> verification-before-completion -> code-review
- `bbq adopt [feature]` (Feature completeness and spec migration): brownfield-adoption (discover -> constitution -> validate -> feature-audit -> migrate-feature) -> task-runner:to-tickets -> task-runner:run-tasks -> verification-before-completion
- `bbq extend <feature>` (Add new features to existing codebase): spec_kit_project_status -> domain-modeling -> spec-driven-development -> task-runner:to-tickets -> task-runner:run-tasks -> code-review -> finishing-a-development-branch
- `bbq deepen [scope]` (Architectural deepening): improve-codebase-architecture (HTML report) -> codebase-design -> domain-modeling (ADR) -> task-runner:to-tickets -> task-runner:run-tasks + test-driven-development (boundary tests at seam) -> verification-before-completion
- `bbq review [base]` (Verify, dual-axis review, and finish branch): verification-before-completion -> review-package -> code-review (Standards + Spec subagents) -> finishing-a-development-branch

Use `using-git-worktrees` only when the user asks for branch plus PR isolation or parallel work. The default task flow runs in the current checkout.

## 6-phase lifecycle: discovery to ship

### Discovery and orientation

- `brownfield-adoption` (Existing or legacy codebase): Uses the read-only spec-bbq Go MCP server (spec_kit_project_status, spec_kit_check_environment, spec_kit_workflow_source) to scan the repo, extract conventions, and bootstrap .specify/ without editing app code.
- `domain-modeling` (Vocabulary and ADRs): Builds GLOSSARY.md (CONTEXT.md) and records hard-to-reverse decisions in docs/adr/.
- `codebase-design` (Module boundaries and seams): Applies John Ousterhout's deep-module vocabulary (depth, seam, adapter, information hiding). Pair with improve-codebase-architecture to find deepening opportunities and generate a visual HTML report.

### Ideation and stress-testing

- `brainstorming` (Design exploration): Explores options and wireframes before coding, with optional visual companion server scripts/start-server.sh.
- `prototype` (Runnable spikes): Builds a throwaway spike on prototype/<name> for state-model or UI questions.
- `grilling` (Design interview): Maps the design tree in rounds, resolves every frontier, and records ADRs and glossary terms.

### Formal specification and task slicing

- `spec-driven-development` (Formal specs): Initializes or updates .specify/ constitutions, specs/, and plans with user approval gates.
- `task-runner:to-tickets` (Tracer-bullet slicing): Splits specs into task-indexed PLAN.md (`### Task N:` blocks for `task-runner:run-tasks`) or dependency-aware tickets.

### Execution, TDD, and debugging

- `using-git-worktrees` (Optional isolation): Creates or inspects a linked Git worktree only when the user asks for branch plus PR isolation or parallel work.
- `subagent-driven-development` (Fresh context per task): Runs tasks via scripts/task-brief, scripts/review-package, and scripts/sdd-workspace writing to .bbq/sdd/.
- `executing-plans` (Inline single-session execution): Runs tasks inline via scripts/task-start and scripts/task-done.
- `test-driven-development` (Strict red-green-refactor): Writes a failing test first, watches it fail for the right reason, writes minimal code to pass, and refactors.
- `systematic-debugging` (Bugs or test pollution): Traces root causes across 4 phases, uses find-polluter.sh for test-pollution bisection, and adds a regression test before fixing.

### Verification and dual-axis code review

- `verification-before-completion` (Mandatory quality gate): Runs full verification commands fresh and cites output before claiming completion.
- `code-review` (Parallel dual-axis review): Spawns Standards (+ Fowler smell baseline) and Spec sub-agents against review-package, and evaluates review feedback rigorously.

### Integration and delivery

- `finishing-a-development-branch` (Merge, PR, and cleanup): Verifies full tests, offers local merge, structured evidence PR (Summary, Evidence, Merge Danger), or keep as-is. It cleans up a worktree only when the flow created one.

## Quick routing (17 skills)

- `ask-matt`
- `brownfield-adoption`
- `spec-driven-development`
- `domain-modeling`
- `codebase-design`
- `improve-codebase-architecture`
- `brainstorming`
- `prototype`
- `grilling`
- `using-git-worktrees`
- `test-driven-development`
- `systematic-debugging`
- `subagent-driven-development`
- `executing-plans`
- `verification-before-completion`
- `code-review`
- `finishing-a-development-branch`

## Companion handoff

- `task-runner:to-tickets` owns `PLAN.md`.
- `task-runner:run-tasks` runs queued tasks in the current checkout.
- `spit-roast:spit-roast` (blueprint stage via `references/stages/blueprint.md`) optionally writes `docs/blueprints/README.md` before planning or docstring work.
