# `spec-bbq` — Unified Developer Lifecycle Plugin

**`spec-bbq`** (`v0.6.1`) is a unified, multi-harness software engineering plugin maintained by **Avery Freeman** that consolidates the best capabilities of **`spec-kit-codex`**, **`git-bbq`**, and **`superpowers`** into a single, zero-bloat developer suite for **Antigravity CLI (`agy`)**, **OpenAI Codex CLI (`codex`)**, and **Claude Code**.

---

## Core Architecture

1. **Read-Only Go MCP Server (`cmd/spec-bbq`)**:
   - `spec_kit_project_status`: Inspects `.git`, `.specify/`, constitution, skills, and `specs/` presence safely.
   - `spec_kit_check_environment`: Verifies `go`, `uv`, `git`, locked Python Spec Kit runner, and upstream submodule pins.
   - `spec_kit_workflow_source`: Delivers pinned upstream Spec Kit and Brownfield workflow definitions without arbitrary path reads.
   - `spec_kit_plugin_info`: Reports plugin version, compatibility, and initialization command shapes.
2. **18 Curated, Non-Overlapping Skills (< 20 KB each)**:
   - Eliminates 27 redundant micro-stubs and prompt-hijacking hooks, cutting baseline prompt overhead by ~60% (~1,500+ tokens saved per turn).
3. **Modular Companion Tooling**:
   - `task-brief` & `review-package`: Isolates single task briefs and git diffs into `.bbq/sdd/` files so subagents never inherit full-plan context bloat.
   - `find-polluter.sh`: Bisects test suites to isolate global state pollution.
   - Visual Brainstorming Companion (`server.cjs`): Renders live HTML wireframes during design ideation.

---

## The 6-Phase Developer Lifecycle

| Phase | Skills | Purpose |
| :--- | :--- | :--- |
| **0. Router** | `ask-matt` | Central workflow router across all 6 phases |
| **1. Discovery & Orientation** | `brownfield-adoption`, `domain-modeling`, `codebase-design`, `improve-codebase-architecture` | Read-only legacy scanning, `GLOSSARY.md`, ADRs, and Ousterhout deep-module analysis |
| **2. Ideation & Stress-Testing** | `brainstorming`, `prototype`, `grilling` | Divergent exploration, visual wireframing, disposable spikes, and relentless design interviews |
| **3. Specification & Slicing** | `spec-driven-development`, `to-tickets` | Formal `.specify/` specifications and dependency-aware tracer-bullet tickets |
| **4. Isolated TDD Execution** | `using-git-worktrees`, `test-driven-development`, `systematic-debugging`, `subagent-driven-development`, `executing-plans` | Isolated Git worktrees, strict Red-Green-Refactor TDD, 4-phase root-cause debugging, and subagent/inline execution |
| **5. Verification & Review** | `verification-before-completion`, `code-review` | Mandatory fresh command verification gate and parallel dual-axis (Standards + Spec) code review |
| **6. Integration & Delivery** | `finishing-a-development-branch` | Clean branch merge/rebase, worktree cleanup, and structured PR generation with verification evidence |

---

## Quick Start & Usage Guide

Clone the tagged release with both required upstream submodules.

```bash
git clone --recurse-submodules --branch v0.6.1 https://github.com/averyfreeman/spec-bbq.git
```

See [**`docs/USAGE.md`**](docs/USAGE.md) for the complete reference covering:
- **All 4 Go MCP Tools, 18 Skills, and 8 Companion Scripts** with invocation examples across `agy`, `codex`, and `claude`.
- **8 Common Development Workflows** ("Brainstorm what I should do", "Brainstorm a new idea", "Complete lifecycle: Idea to PR", "Revise codebase" diagnostic triage, "Functional quality / bugfixing", "Feature completeness / brownfield migration", "Extend with new features", and "Architectural deepening").
- **6 Deterministic Pipelines** showing how MCP tools, skills, and `.bbq/sdd/` scripts chain together via on-disk artifacts.
- **9 Slash-Free Pipeline Shortcuts**:
  - `bbq discover` — Backlog & roadmap discovery on an existing repo
  - `bbq ideate <idea>` — Brainstorm, prototype, grill, and specify a new idea
  - `bbq ship <idea>` — End-to-end lifecycle from idea to TDD worktree, dual-axis review, and PR
  - `bbq revise` — Multi-focus diagnostic triage of an existing codebase
  - `bbq fix <symptom>` — 4-phase root-cause debugging + RED→GREEN regression fix
  - `bbq adopt [feature]` — Brownfield spec audit, migration, and completeness gap closure
  - `bbq extend <feature>` — Add new capabilities respecting existing constitution, glossary, and ADRs
  - `bbq deepen [scope]` — HTML module-deepening report, ADR, and seam-first refactoring
  - `bbq review [base]` — Fresh verification, diff packaging, parallel Standards + Spec review, and branch finish

---

## Verification & Testing

Run the full Go test suite and Antigravity plugin validator:

```bash
go test -v ./...
agy plugin validate .
```
