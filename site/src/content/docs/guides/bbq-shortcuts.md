---
title: BBQ Pipeline Shortcuts
description: Slash-free natural-language shortcuts routed by ask-matt across all supported harnesses.
---

Because all 17 skills allow implicit model invocation and ship `agents/openai.yaml` metadata, you do not need harness-specific `/slash` syntax to chain workflows. Start any prompt with a `bbq` shortcut and `ask-matt` routes the full pipeline.

## Shortcut Catalog

| Shortcut | Pipeline Goal | Primary Skills Chained |
| :--- | :--- | :--- |
| `bbq discover` | Audit an existing repository and propose top next initiatives | `brownfield-adoption` → `improve-codebase-architecture` → `brainstorming` |
| `bbq ideate <idea>` | Explore a new idea, prototype risky assumptions, and grill the design | `brainstorming` → optional `prototype` → `grilling` → `domain-modeling` → `spec-driven-development` |
| `bbq ship <idea>` | Full end-to-end delivery from rough idea to verified merge or PR | Phases 1–6 (`brainstorming` through `finishing-a-development-branch`) |
| `bbq revise` | Triage an existing codebase across quality, completeness, and architecture | `ask-matt` diagnostic routing into `fix`, `adopt`, `extend`, or `deepen` |
| `bbq fix <symptom>` | Root-cause a bug, flaky test, or build failure with a regression test | `systematic-debugging` → `test-driven-development` → `verification-before-completion` |
| `bbq adopt [feature]` | Scan a legacy codebase and bring undocumented features under Spec Kit | `brownfield-adoption` → `domain-modeling` → `spec-driven-development` |
| `bbq extend <feature>` | Add a new feature to an existing specified repository | `spec-driven-development` → `task-runner:to-tickets` → Phase 4–6 execution |
| `bbq deepen [scope]` | Identify shallow modules and refactor toward deeper interfaces | `codebase-design` → `improve-codebase-architecture` → `grilling` → `domain-modeling` |
| `bbq review` | Run parallel dual-axis Standards + Spec review on branch changes | `review-package` → `code-review` → `verification-before-completion` |

## Human Approval Gates

Every destructive or state-changing boundary pauses for explicit confirmation:

- Before running `specify init` or modifying `.specify/` metadata.
- After `brainstorming` produces a design doc (`docs/specs/`).
- After `task-runner:to-tickets` produces a `PLAN.md` execution plan.
- Before `finishing-a-development-branch` merges, opens a PR, or discards work.
