---
name: ask-matt
description: Ask which skill or flow fits your situation, or run a slash-free pipeline shortcut (bbq discover, bbq ideate, bbq ship, bbq revise, bbq fix, bbq adopt, bbq extend, bbq deepen, bbq review). Central router over the 18 consolidated skills in spec-bbq.
---

# `spec-bbq` Workflow Router & Pipeline Shortcuts (`ask-matt`)

`spec-bbq` unifies **Spec Kit** (formal specifications & brownfield adoption), **Git BBQ** (Matt Pocock architecture records, deep modules, & dual-axis reviews), and **Superpowers** (strict TDD, systematic debugging, worktrees, & subagent execution) into a 6-phase lifecycle across **18 non-overlapping skills**.

---

## Slash-Free Pipeline Shortcuts (`bbq <shortcut>`)

When the user invokes any `bbq <shortcut>` phrase in plain text (without `/forward-slash` commands), route directly to the chained pipeline below and advance automatically from skill to skill across turns, pausing **only** at explicit human decision gates (design approval, spec approval, or merge/PR confirmation):

| Shortcut Phrase | Target Scenario | Chained Pipeline Sequence |
| :--- | :--- | :--- |
| **`bbq discover`** | "Brainstorm what I should do next" (backlog / roadmap audit) | `spec_kit_project_status` → `brownfield-adoption` (`discover` + `feature-audit`) → `improve-codebase-architecture` → prioritized 3-option roadmap via `brainstorming` |
| **`bbq ideate <idea>`** | "Brainstorm & stress-test a new idea" | `brainstorming` (+ optional `prototype` spike) → `grilling` → `domain-modeling` (`GLOSSARY.md` + `docs/adr/`) → `spec-driven-development` (`specify`) |
| **`bbq ship <idea>`** | "Complete lifecycle: undeveloped idea to published PR" | `brainstorming` → `grilling` → `spec-driven-development` → `to-tickets` (Mode A `PLAN.md`) → `using-git-worktrees` → `subagent-driven-development` (or `executing-plans`) + `test-driven-development` → `verification-before-completion` → `code-review` → `finishing-a-development-branch` |
| **`bbq revise`** | "Revise codebase" (ambiguous / multi-focus diagnostic router) | `spec_kit_project_status` → `brownfield-adoption` (`discover`) → `improve-codebase-architecture` → `code-review` → routes into `bbq fix`, `bbq adopt`, `bbq extend`, or `bbq deepen` |
| **`bbq fix <symptom>`** | "Revise existing codebase: functional quality & bugfixing" | `systematic-debugging` (+ `find-polluter.sh` if test pollution) → `test-driven-development` (failing regression test → minimal fix) → `verification-before-completion` → `code-review` |
| **`bbq adopt [feature]`** | "Revise existing codebase: feature completeness & spec migration" | `brownfield-adoption` (`discover` → `constitution` → `validate` → `feature-audit` → `migrate-feature`) → `to-tickets` → `executing-plans` / `subagent-driven-development` → `verification-before-completion` |
| **`bbq extend <feature>`** | "Revise existing codebase: extend with new feature(s)" | `spec_kit_project_status` → `domain-modeling` → `spec-driven-development` → `to-tickets` → `using-git-worktrees` → `subagent-driven-development` → `code-review` → `finishing-a-development-branch` |
| **`bbq deepen [scope]`** | "Revise existing codebase: architectural deepening" | `improve-codebase-architecture` (HTML report) → `codebase-design` → `domain-modeling` (ADR) → `to-tickets` → `using-git-worktrees` → `test-driven-development` (boundary tests at seam) → `verification-before-completion` |
| **`bbq review [base]`** | "Verify, dual-axis review, and finish current branch" | `verification-before-completion` → `review-package` → `code-review` (Standards + Spec subagents) → `finishing-a-development-branch` |

---

## The 6-Phase Lifecycle: Discovery → Ship

### Phase 1: Discovery & Orientation
- **Existing / Legacy Codebase**: Start with **`brownfield-adoption`**. It uses the read-only `spec-bbq` Go MCP server (`spec_kit_project_status`, `spec_kit_check_environment`, `spec_kit_workflow_source`) to scan the codebase, extract conventions, and bootstrap `.specify/` safely without touching application code.
- **Domain Vocabulary & Architecture Records**: Use **`domain-modeling`** to build and sharpen `GLOSSARY.md` (`CONTEXT.md`) and record hard-to-reverse decisions as ADRs (`docs/adr/`).
- **Module Boundaries & Seams**: Use **`codebase-design`** for John Ousterhout's deep-module vocabulary (depth, seam, adapter, information hiding), and **`improve-codebase-architecture`** to scan a codebase for deepening opportunities and generate a visual HTML architecture report.

### Phase 2: Ideation & Stress-Testing
- **Divergent Design Exploration**: Use **`brainstorming`** (with its optional local visual companion server `scripts/start-server.sh`) to explore design options and wireframes before committing to code.
- **Runnable Spikes**: When a question needs a runnable answer (state model or UI), use **`prototype`** to build a throwaway spike on a `prototype/<name>` branch.
- **Relentless Design Interview**: Use **`grilling`** to map the design tree in rounds, resolve every open decision frontier, and record ADRs/glossary terms as decisions settle.

### Phase 3: Formal Specification & Task Slicing
- **Formal Specification**: Use **`spec-driven-development`** to initialize or update `.specify/` constitutions, specifications (`specs/`), and plans with explicit user approval gates.
- **Tracer-Bullet Task Slicing**: Use **`to-tickets`** to break the specification or plan into a task-indexed `PLAN.md` (`### Task N:` blocks consumed by `task-brief` and `task-start`) or dependency-aware issue tickets.

### Phase 4: Isolated TDD Implementation & Debugging
- **Workspace Isolation**: Use **`using-git-worktrees`** before touching code to create or verify an isolated Git worktree (`.worktrees/`).
- **Execution Mode**:
  - **Parallel / Fresh Context per Task**: Use **`subagent-driven-development`** (backed by `scripts/task-brief`, `scripts/review-package`, and `scripts/sdd-workspace` writing to `.bbq/sdd/`).
  - **Single-Session Inline Execution**: Use **`executing-plans`** (backed by `scripts/task-start` and `scripts/task-done`).
- **Strict Red-Green-Refactor**: Every implementation task runs under **`test-driven-development`** — write the failing test first, watch it fail for the expected reason, write minimal code to pass, and refactor.
- **When Something Breaks**: Use **`systematic-debugging`** (including `find-polluter.sh` for test-pollution bisection) to reproduce, trace root causes across 4 phases, and lock down a regression test before fixing.

### Phase 5: Verification & Dual-Axis Code Review
- **Mandatory Quality Gate**: Before claiming any task, bugfix, or branch is complete, run **`verification-before-completion`** — execute the full verification commands fresh and cite the output.
- **Parallel Dual-Axis Review**: Run **`code-review`** to spawn two parallel sub-agents (**Standards** + Fowler smell baseline vs. **Spec** compliance) against `review-package`, and evaluate incoming review comments rigorously without blind compliance.

### Phase 6: Integration & Delivery
- **Merge, PR, & Cleanup**: Use **`finishing-a-development-branch`** to verify the full test suite, present integration options (local merge, structured evidence PR with Summary/Evidence/Merge Danger, or keep as-is), and safely clean up `.worktrees/`.

---

## Quick Routing Table (All 18 Skills)

| Situation | Skill to Invoke |
| :--- | :--- |
| "Which skill or workflow should I use?" / `bbq <shortcut>` | `ask-matt` |
| "Understand or adopt specs in an existing repo" | `brownfield-adoption` |
| "Create or update formal `.specify/` specs" | `spec-driven-development` |
| "Clarify domain terms, `GLOSSARY.md`, or write an ADR" | `domain-modeling` |
| "Design deep module interfaces and test seams" | `codebase-design` |
| "Find shallow modules and generate an HTML deepening report" | `improve-codebase-architecture` |
| "Explore a rough idea or wireframe UI options" | `brainstorming` |
| "Build a quick throwaway spike to test a state/UI idea" | `prototype` |
| "Stress-test a plan or design via structured interview" | `grilling` |
| "Break a spec or plan into `PLAN.md` tasks or issue tickets" | `to-tickets` |
| "Set up an isolated Git worktree before coding" | `using-git-worktrees` |
| "Implement a feature or behavior test-first" | `test-driven-development` |
| "Diagnose a bug, test failure, or flaky test polluter" | `systematic-debugging` |
| "Execute a multi-task plan with fresh subagents per task" | `subagent-driven-development` |
| "Execute a multi-task plan inline in this session" | `executing-plans` |
| "Verify work is truly complete before claiming success" | `verification-before-completion` |
| "Review a branch/PR along Standards + Spec axes, or handle review feedback" | `code-review` |
| "Merge branch, open a structured PR, and clean up worktree" | `finishing-a-development-branch` |

## Harness Tool Mappings

For platform-specific subagent dispatch and task tracking conventions, consult:
- Antigravity CLI (`agy`): `../../references/harness-mappings/antigravity-tools.md`
- OpenAI Codex CLI (`codex`): `../../references/harness-mappings/codex-tools.md`
- Claude Code: `../../references/harness-mappings/claude-code-tools.md`
