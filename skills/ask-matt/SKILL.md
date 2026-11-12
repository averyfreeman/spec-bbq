---
name: ask-matt
description: Ask which skill or flow fits your situation. Central router over the 18 consolidated skills in spec-bbq.
---

# `spec-bbq` Workflow Router (`ask-matt`)

`spec-bbq` unifies **Spec Kit** (formal specifications & brownfield adoption), **Git BBQ** (Matt Pocock architecture records, deep modules, & dual-axis reviews), and **Superpowers** (strict TDD, systematic debugging, worktrees, & subagent execution) into a 6-phase lifecycle across **18 non-overlapping skills**.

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
- **Tracer-Bullet Task Slicing**: Use **`to-tickets`** to break the specification or plan into small, dependency-aware tracer-bullet tickets with explicit blocking edges and verification steps.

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
| "Which skill or workflow should I use?" | `ask-matt` |
| "Understand or adopt specs in an existing repo" | `brownfield-adoption` |
| "Create or update formal `.specify/` specs" | `spec-driven-development` |
| "Clarify domain terms, `GLOSSARY.md`, or write an ADR" | `domain-modeling` |
| "Design deep module interfaces and test seams" | `codebase-design` |
| "Find shallow modules and generate an HTML deepening report" | `improve-codebase-architecture` |
| "Explore a rough idea or wireframe UI options" | `brainstorming` |
| "Build a quick throwaway spike to test a state/UI idea" | `prototype` |
| "Stress-test a plan or design via structured interview" | `grilling` |
| "Break a spec or plan into dependency-ordered tickets" | `to-tickets` |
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
