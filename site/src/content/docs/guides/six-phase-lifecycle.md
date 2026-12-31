---
title: The 6-Phase Developer Lifecycle
description: How spec-bbq sequences discovery, ideation, formal specification, TDD execution, verification, and integration.
---

`spec-bbq` organizes its 17 curated Markdown skills into a router (`ask-matt`) plus six sequential engineering phases. Every phase leaves concrete artifacts on disk so later sessions and subagents never depend on chat memory.

## Phase Overview

| Phase | Skills | Primary Artifacts |
| :--- | :--- | :--- |
| **0. Router** | `ask-matt` | Routes natural language and `bbq <shortcut>` phrases to the right workflow |
| **1. Discovery & Orientation** | `brownfield-adoption`, `domain-modeling`, `codebase-design`, `improve-codebase-architecture` | `.specify/memory/constitution.md`, `GLOSSARY.md`, `docs/adr/`, architecture reports |
| **2. Ideation & Stress-Testing** | `brainstorming`, `prototype`, `grilling` | `docs/specs/YYYY-MM-DD-<topic>-design.md`, `.bbq/brainstorm/`, throwaway `prototype/*` spikes |
| **3. Specification & Slicing** | `spec-driven-development` (+ optional `spit-roast:spit-roast` blueprint stage, `task-runner:to-tickets`) | `specs/<feature>/spec.md`, `docs/blueprints/README.md`, `PLAN.md` (`### Task N:`) |
| **4. TDD Execution & Debugging** | `test-driven-development`, `systematic-debugging`, `subagent-driven-development`, `executing-plans`, optional `using-git-worktrees` | `.bbq/sdd/<plan>/progress.md`, `task-N-brief.md`, failing regression tests + minimal fixes |
| **5. Verification & Review** | `verification-before-completion`, `code-review` | Fresh command verification output, `review-<base>..<head>.diff`, dual-axis Standards + Spec findings |
| **6. Integration & Delivery** | `finishing-a-development-branch` | Clean fast-forward merge or structured GitHub PR, cleanup of `.bbq/sdd/` and optional `.worktrees/` |

## Context-Saving Companion Scripts

Rather than pasting entire plans or raw diffs into chat context, Phase 4 and Phase 5 skills delegate deterministic extraction to companion scripts:

- `sdd-workspace`: creates a self-ignored `<repo>/.bbq/sdd/<plan-slug>/` scratch directory.
- `task-brief`: extracts only `### Task N:` into `task-N-brief.md`.
- `task-start` and `task-done`: pair task extraction with gated test-log recording in `progress.md`.
- `review-package`: writes commit log, `--stat`, and `-U10` unified diff for `MERGE_BASE..HEAD`.
- `find-polluter.sh`: bisects test suites to pinpoint whichever test pollutes global workspace state.
- `start-server.sh` / `stop-server.sh`: runs the local visual companion during `brainstorming`.

## Phase Boundaries

Between phases, consult `skills/ask-matt/PHASE-BOUNDARIES.md` before changing context:

1. **Continue** if the next phase needs the current reasoning verbatim and fits in the smart zone.
2. **`/clear`** when exploration and dead ends are disposable.
3. **`/handoff`** only when moving across harnesses, directories, or colleagues.
4. **Subagent** for tightly scoped work such as automated code review.
5. **`/compact`** as a targeted fallback with an explicit retention instruction.
