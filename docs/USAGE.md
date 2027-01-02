# `spec-bbq` Usage Guide, Workflows, Pipelines & Shortcuts

`spec-bbq` (`v0.9.1`) unifies three developer methodologies into a single, zero-overlap plugin:
1. **GitHub Spec Kit + Brownfield (`upstream-pins.json`: currently `v1.5.1` + `v1.0.0`)** — Formal `.specify/` constitutions, specifications, plans, and read-only brownfield codebase discovery. Governor can refresh these latest-tag pins automatically.
2. **Git BBQ (Matt Pocock Architecture & Review Suite)** — Domain modeling (`GLOSSARY.md`), Architecture Decision Records (`docs/adr/`), John Ousterhout deep-module analysis, Socratic design grilling, tracer-bullet task slicing, and dual-axis code reviews.
3. **Superpowers (`v5.0.7` Execution & Quality Engine)** — Optional Git worktree isolation, strict Red-Green-Refactor TDD, 4-phase systematic debugging, and fresh-context subagent execution ledgers.

**Companion plugins:** `task-runner` owns `to-tickets` and `run-tasks` (a worktree-free local queue in `.task-runner/queue.json`). `spit-roast` exposes `spit-roast:spit-roast`, whose optional blueprint stage (`references/stages/blueprint.md`) writes `docs/blueprints/README.md`. Current checkout is the default; worktrees are used only for explicit branch plus PR isolation or parallel work.

---

## 1. General Usage & Resource Catalog

### 1.1 How Invocation Works Across Harnesses

`spec-bbq` is designed for **slash-free, natural-language chaining** across **Hermes Agent**, **Pi Coder (`pi`)**, **OpenAI Codex CLI (`codex`)**, **Antigravity CLI (`agy`)**, and **Claude Code (`claude`)**. Because all 17 skills allow implicit model invocation and expose `agents/openai.yaml` metadata, you never have to memorize or manually type `/skill-name` between steps.

| Invocation Style | How to Trigger It | Example |
| :--- | :--- | :--- |
| **1. Pipeline Shortcut (Recommended)** | Start your prompt with `bbq <shortcut>` to trigger an end-to-end multi-skill pipeline managed by `ask-matt`. | `bbq ship Add OAuth2 PKCE login for CLI clients` |
| **2. Natural Language Intent** | Describe what you want in plain English; the harness matches the relevant skill description automatically. | `"Scan this codebase for shallow modules and propose deep interfaces"` |
| **3. Explicit Skill Name** | Name the skill directly in prose (or via `/skill-name` / `$skill-name` if your harness UI supports it). | `"Use grilling to stress-test docs/specs/2026-11-12-oauth-design.md"` |
| **4. Direct MCP Tool / Script Call** | The agent invokes the Go MCP server tools or bash companion scripts automatically during skill execution. | `spec_kit_project_status`, `scripts/task-brief PLAN.md 1` |

---

### 1.2 Go MCP Server Tools (`cmd/spec-bbq`)

The bundled Go MCP server (`spec-bbq`) exposes **4 read-only tools** (`readOnlyHint: true`, `destructiveHint: false`). They inspect repository state, verify toolchain readiness, and serve pinned upstream Spec Kit prompts on demand so zero prompt tokens are wasted when Spec Kit is idle.

| MCP Tool Name | Purpose & When to Use | Input Parameters | Output / Return Payload |
| :--- | :--- | :--- | :--- |
| **`spec_kit_project_status`** | Inspects a repository to determine whether `.specify/` is initialized, whether the repo is greenfield or brownfield, and which workflow (`brownfield-adoption` vs. `spec-driven-development`) fits best. | `repo_path` (optional string, defaults to `.`) | JSON status report: git branch/cleanliness, `.specify/` presence, existing `specs/` count, language/framework markers, and recommended entry skill. |
| **`spec_kit_check_environment`** | Audits local developer tooling required by `spec-bbq` and Spec Kit (`git`, `uv`, `python3`, `specify`, `gh`, `go`, and pinned upstream submodules). | `repo_path` (optional string, defaults to `.`) | JSON readiness checklist with version strings, binary paths, and upstream submodule commit verification against `upstream-pins.json`. |
| **`spec_kit_plugin_info`** | Reports plugin version, pinned upstream Spec Kit and Brownfield tags from `upstream-pins.json` (currently `v1.5.1` and `v1.0.0`), available workflow names across both suites, and `specify init` command shapes. |*(none)* | JSON metadata containing plugin version, upstream commit/tag pins, workflow catalogs (`official` and `brownfield`), and initialization syntax. |
| **`spec_kit_workflow_source`** | Loads the exact upstream markdown prompt or template for a single requested Spec Kit workflow stage on demand. | `suite` (`"official"` or `"brownfield"`), `workflow` (e.g., `"specify"`, `"discover"`, `"migrate-feature"`) | Full markdown instructions and template structure for that specific workflow stage, read directly from `upstream/spec-kit-official` or `upstream/spec-kit-brownfield`. |

Run Spec Kit through the project-pinned command, for example `uv run --locked --project "<plugin-root>" specify ...`. Do not invoke a bare global `specify` executable from `PATH`; a global `uv tool` install or an inherited `PYTHONPATH` can shadow the locked `spec-kit-official` submodule. If your shell exports a foreign `PYTHONPATH`, use `env -u PYTHONPATH uv run --locked --project "<plugin-root>" specify ...` or let `governor verify` run it with an isolated environment.

---

### 1.3 All 17 Consolidated Skills (Grouped by Lifecycle Phase)

Every skill lives under `skills/<name>/SKILL.md` with companion prompt templates, references, and scripts.

#### Phase 1: Discovery & Orientation

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`ask-matt`** | Central workflow router and dispatcher for `bbq <shortcut>` pipelines across all 17 skills. | Reads repo state via `spec_kit_project_status`; routes to Phase 1–6 skills. | `"Which skill fits my situation?"` or any `bbq <shortcut>` phrase (`bbq discover`, `bbq ship`, `bbq revise`, etc.) |
| **`brownfield-adoption`** | Understands an existing/legacy codebase without mutating source code, extracts conventions into `.specify/`, audits feature completeness, and migrates undocumented features into formal specs. | Calls `spec_kit_project_status` & `spec_kit_workflow_source("brownfield", ...)`; writes `.specify/memory/constitution.md` and `specs/<feature>/`. | `bbq adopt` or `"Run brownfield-adoption to scan this repository and extract its architecture conventions."` |
| **`domain-modeling`** | Builds and sharpens the project's Ubiquitous Language glossary and records hard-to-reverse architectural choices as ADRs. | Reads/writes `GLOSSARY.md` (or `CONTEXT.md`) and `docs/adr/NNNN-<slug>.md`. | `"Use domain-modeling to define our core domain terms in GLOSSARY.md and record an ADR for..."` |
| **`codebase-design`** | Provides John Ousterhout's deep-module design vocabulary (module depth, interface vs. implementation size, seams, adapters, information hiding). | Consulted by `improve-codebase-architecture`, `grilling`, and `code-review`. | `"Use codebase-design to evaluate where the test seam and interface boundary should sit for..."` |
| **`improve-codebase-architecture`** | Scans a repository or package for shallow modules, pass-through layers, and leaky abstractions, then generates an interactive HTML deepening report and refactors approved boundaries. | Writes `.scratch/architecture-report.html` (or repo-specified report path) and ADRs via `domain-modeling`. | `bbq deepen` or `"Scan this codebase with improve-codebase-architecture and generate an HTML deepening report."` |

#### Phase 2: Ideation & Stress-Testing

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`brainstorming`** | Explores what you want to build and why before any code is written, lays out 2–3 concrete approaches with trade-offs, offers a live browser visual companion for UI/diagram mockups, and writes an approved design doc. | Writes `docs/specs/YYYY-MM-DD-<topic>-design.md` and optional mockups in `.bbq/brainstorm/`. Hands off to `spec-driven-development` or `task-runner:to-tickets`. | `bbq ideate <idea>` or `"Let's brainstorm approaches for adding real-time notifications."` |
| **`prototype`** | Builds a fast, disposable runnable spike on a `prototype/<name>` branch to answer a specific state-model or UI design question before committing to a spec. | Creates throwaway commits on `prototype/<name>`; findings feed back into `brainstorming` or `grilling`. | `"Use prototype to build a throwaway spike testing whether this state machine handles reconnects."` |
| **`grilling`** | Relentlessly interviews you in structured rounds across the design decision tree, surfacing unstated assumptions, failure modes, and edge cases, and locking settled decisions into `GLOSSARY.md` and `docs/adr/`. | Updates `docs/specs/*-design.md`, `GLOSSARY.md`, and `docs/adr/NNNN-*.md`. | `"Grill me on this design doc until every open architectural question is settled."` |

#### Phase 3: Formal Specification & Task Slicing

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`spec-driven-development`** | Runs the formal GitHub Spec Kit lifecycle (`constitution` → `specify` → `clarify` → optional `spit-roast:spit-roast` blueprint stage → `plan` → `tasks` → `analyze` → `checklist`) using the locked `specify` CLI and on-demand MCP prompts. | Reads/writes `.specify/`, `specs/<feature>/spec.md`, `specs/<feature>/plan.md`, and `specs/<feature>/tasks.md`; optional `docs/blueprints/README.md`. | `"Use spec-driven-development to create a formal specification and implementation plan for..."` |
| **`task-runner:to-tickets`** | Converts an approved design doc or Spec Kit specification into dependency-ordered tracer-bullet tasks. Supports **Mode A (`PLAN.md` with `### Task N:` blocks)** for immediate automated execution and **Mode B (Issue Tracker / `.scratch/<feature>/issues/`)** for team backlog export. | Writes `PLAN.md` (`### Task 1:`, `### Task 2:`, ...) or `.scratch/<feature>/issues/NNN-*.md`. | `"Break this specification into a tracer-bullet PLAN.md using task-runner:to-tickets."` |

#### Phase 4: Isolated TDD Implementation & Debugging

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`using-git-worktrees`** | Creates or inspects a linked Git worktree only when the user asks for branch plus PR isolation or parallel work. The default is the current checkout. | Optional `.worktrees/<branch>/` when requested. | Explicit request only, or `"Set up an isolated git worktree for this feature."` |
| **`subagent-driven-development`** | Executes `PLAN.md` by dispatching a fresh implementer subagent per task, a per-task reviewer (spec compliance + code quality) after each task, a bounded fix loop, and a final whole-branch review. | Uses `.bbq/sdd/<plan>/progress.md`, `task-N-brief.md`, `task-N-report.md`, and `review-<base>..<head>.diff`. | `"Execute PLAN.md using subagent-driven-development."` |
| **`executing-plans`** | Executes `PLAN.md` task-by-task inline within the current session using the same `.bbq/sdd/<plan>/progress.md` ledger and TDD completion contracts, followed by one fresh whole-branch review at the end. | Uses `.bbq/sdd/<plan>/progress.md`, `task-N-brief.md`, and `task-N-test.log`. | `"Execute PLAN.md inline in this session using executing-plans."` |
| **`test-driven-development`** | Enforces strict Red-Green-Refactor discipline on every task and bugfix: write the failing test first, watch it fail for the expected reason, write minimal passing code, and refactor. | Governs all test and implementation commits across Phase 4. | Loaded automatically by `subagent-driven-development` and `executing-plans`, or `"Implement this function using test-driven-development."` |
| **`systematic-debugging`** | 4-phase root-cause investigation protocol (Root Cause Investigation → Pattern Analysis → Hypothesis & Testing → TDD Fix) for bugs, test failures, build errors, and test-suite pollution. | Includes `find-polluter.sh` for bisecting test-state pollution; produces a failing regression test + minimal verified fix. | `bbq fix <symptom>` or `"Use systematic-debugging to find the root cause of this test failure."` |

#### Phase 5: Verification & Dual-Axis Code Review

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`verification-before-completion`** | Hard quality gate requiring fresh execution of verification commands (`go test`, `pytest`, `npm test`, linters, build) and inspection of full output before any claim of completion, commit, or PR. | Reads real command exit codes and stdout/stderr in the current turn. | Automatically invoked before completing any task or branch, or `"Run verification-before-completion on this branch."` |
| **`code-review`** | Reviews changes since a fixed commit along **two parallel axes** (**Standards** + Martin Fowler code smell baseline vs. **Spec** + ADR compliance), and evaluates incoming PR review feedback rigorously without blind compliance. | Reads `review-<base>..<head>.diff`, `specs/`, `docs/adr/`, and `GLOSSARY.md`. | `bbq review` or `"Run a dual-axis code-review on the current branch against main."` |

#### Phase 6: Integration & Delivery

| Skill | What It Is Used For | Key Artifacts Read / Written | How to Invoke |
| :--- | :--- | :--- | :--- |
| **`finishing-a-development-branch`** | Verifies the full test suite on the completed branch, collects all ledgered `Ruling:` and `Deferred minor:` entries, presents 4 structured integration options (local merge, structured PR with Summary/Evidence/Merge Danger, keep branch, or discard), and cleans up `.worktrees/` and `.bbq/sdd/`. | Cleans `.bbq/sdd/<plan>/` and `.worktrees/<branch>/`; merges or opens a GitHub PR via `gh pr create`. | Automatically invoked at the end of `subagent-driven-development` / `executing-plans`, or `"Finish this development branch."` |

---

### 1.4 Modular Companion Scripts

`spec-bbq` ships **8 deterministic bash/Node utilities** inside its skill directories so agents never dump huge plans or raw git diffs into the main conversation context.

| Script Path (relative to plugin root) | Used By | CLI Signature & Flags | What It Does |
| :--- | :--- | :--- | :--- |
| `skills/subagent-driven-development/scripts/sdd-repo` | `sdd-workspace`, `review-package` | `bash sdd-repo [--with-commit]` | Resolves the canonical Git repository top-level path (and optionally verifies `HEAD` exists). |
| `skills/subagent-driven-development/scripts/sdd-workspace` | `subagent-driven-development`, `executing-plans` | `bash sdd-workspace [-C DIR] PLAN_FILE` | Creates and prints the plan-scoped, self-ignored scratch workspace `<repo-root>/.bbq/sdd/<plan-slug>/` with collision-proof `plan-path` markers. |
| `skills/subagent-driven-development/scripts/task-brief` | `subagent-driven-development`, `task-start` | `bash task-brief [-C DIR] PLAN_FILE TASK_NUMBER [OUTFILE]` | Extracts only `### Task <N>:` (including nested `#### Task <N>a` subtasks and fence validation) into `<workspace>/task-<N>-brief.md`. |
| `skills/subagent-driven-development/scripts/review-package` | `subagent-driven-development`, `executing-plans`, `code-review` | `bash review-package [-C DIR] PLAN_FILE BASE HEAD [OUTFILE]` | Validates that `HEAD` descends from `BASE` and writes commit log, `--stat`, and `-U10` unified diff to `<workspace>/review-<base7>..<head7>.diff`. |
| `skills/executing-plans/scripts/task-start` | `executing-plans` | `bash task-start [-C DIR] PLAN_FILE TASK_NUMBER` | Extracts the task brief via `task-brief` and prints both `brief: <path>` and `base: <HEAD-sha>` in a single tool call. |
| `skills/executing-plans/scripts/task-done` | `executing-plans` | `bash task-done [-C DIR] PLAN_FILE TASK_NUMBER BASE -- <test-cmd...>` | Runs `<test-cmd...>`, saves full output to `<workspace>/task-<N>-test.log`, prints the last 25 lines, and—only on exit `0`—appends `Task <N>: complete (commits <base7>..<head7>, tests: <cmd> -> pass)` to `<workspace>/progress.md`. |
| `skills/systematic-debugging/find-polluter.sh` | `systematic-debugging` | `bash find-polluter.sh <file_or_dir_to_check> <test_pattern>` | Runs matching test files one by one and stops on the exact test file that creates or pollutes `<file_or_dir_to_check>`. |
| `skills/brainstorming/scripts/start-server.sh` & `stop-server.sh` | `brainstorming` | `bash start-server.sh [--project-dir <path>] [--open] [--foreground]` | Launches the local WebSocket/HTTP visual companion server (persisting screens in `<project>/.bbq/brainstorm/`) and records browser click selections to `state/events`. |

---

## 2. Common Development Workflows

Below are **8 practical runbooks** mapped to the most common engineering scenarios. Each runbook shows the **One-Liner Shortcut** (for slash-free execution) alongside the step-by-step skill progression and artifacts produced.

---

### Workflow 1: "Brainstorm what I should do" (Backlog & Roadmap Discovery)

**When to use**: You open an existing project (yours or inherited) and want an evidence-backed recommendation of the highest-leverage next steps—missing features, architectural bottlenecks, or undocumented behavior.

- **One-Liner Shortcut**:
  ```text
  bbq discover
  ```
- **Natural-Language Prompt**:
  > "Scan this repository, audit its feature completeness and module architecture, and help me brainstorm the top 3 things I should work on next."
- **Step-by-Step Progression**:
  1. **Repository & Toolchain Recon**: Agent calls `spec_kit_project_status` and runs `brownfield-adoption` (`discover` + `feature-audit` stages) in read-only mode to inventory existing modules, test coverage gaps, and undocumented features.
  2. **Architectural Friction Scan**: Agent runs `improve-codebase-architecture` to spot shallow pass-through modules, tight coupling, or missing test seams.
  3. **Prioritized Options Playback**: Agent transitions into `brainstorming` ("Lay out the approaches") and presents **3 concrete next-step initiatives** (e.g., *Option A: Close feature gap X*, *Option B: Deepen coupled module Y*, *Option C: Build high-value capability Z*) with trade-offs and a clear recommendation.
- **Artifacts Produced**:
  - Read-only discovery summary & feature gap inventory
  - `.scratch/architecture-report.html` (if architectural hotspots exist)
  - `docs/specs/YYYY-MM-DD-<chosen-initiative>-design.md` once you pick an option

---

### Workflow 2: "Brainstorm a new idea" (Greenfield or Feature Ideation)

**When to use**: You have a rough concept ("I want to build a local-first sync engine" or "Add webhook retry queues") and want to explore alternatives, optionally see UI/architecture mockups in your browser, and stress-test the design before committing to code.

- **One-Liner Shortcut**:
  ```text
  bbq ideate <your idea>
  ```
- **Natural-Language Prompt**:
  > "I have an idea for [X]. Help me brainstorm approaches, prototype any tricky parts, grill the design, and write up the spec."
- **Step-by-Step Progression**:
  1. **Socratic Exploration & Approaches (`brainstorming`)**: The agent checks existing repo context, asks one focused question at a time about *why* and *what changes*, lays out 2–3 concrete implementation approaches, and offers the browser visual companion (`start-server.sh --project-dir . --open`) if layouts or diagrams help.
  2. **Optional Throwaway Spike (`prototype`)**: If an approach hinges on an uncertain API or state model, the agent offers a throwaway spike on `prototype/<slug>` to test it in minutes before locking the design.
  3. **Design Doc & Builder Check (`brainstorming`)**: Writes `docs/specs/YYYY-MM-DD-<topic>-design.md` and runs the `builder-check-prompt.md` subagent review.
  4. **Decision-Tree Stress Test (`grilling`)**: Walks through remaining edge cases, concurrency hazards, and failure modes, recording permanent vocabulary in `GLOSSARY.md` and architectural choices in `docs/adr/NNNN-<decision>.md` via `domain-modeling`.
  5. **Formal Spec Generation (`spec-driven-development`)**: Converts the approved design into `.specify/` specifications (`specs/<feature>/spec.md`).

---

### Workflow 3: "Complete lifecycle: From undeveloped idea to published release"

**When to use**: You want to take a raw feature or product idea all the way from initial concept to an isolated, TDD-verified, dual-axis reviewed pull request or release merge.

- **One-Liner Shortcut**:
  ```text
  bbq ship <your idea>
  ```
- **Step-by-Step Progression across all 6 Phases**:
  1. **Phase 1–2 (Ideate & Grill)**: `brainstorming` → `docs/specs/YYYY-MM-DD-<topic>-design.md` (**Human Gate 1: Approve Design**) → `grilling` + `domain-modeling` (`GLOSSARY.md`, `docs/adr/`).
  2. **Phase 3 (Specify & Slice)**: `spec-driven-development` (`specs/<feature>/spec.md` + `plan.md`) → `task-runner:to-tickets` (Mode A) generates root `PLAN.md` with self-contained `### Task N:` blocks (**Human Gate 2: Approve Plan & Execution Mode**).
  3. **Phase 4 (TDD Execution)**:
     - The current checkout is the default. `using-git-worktrees` creates `.worktrees/<feature-branch>` only when the user explicitly asks for branch-plus-PR isolation or parallel work.
     - `subagent-driven-development` (or `executing-plans` for single-session inline execution) runs `sdd-workspace`, extracts per-task briefs via `task-brief`, enforces strict Red-Green-Refactor (`test-driven-development`), and records every completed task and ruling in `.bbq/sdd/<plan>/progress.md`.
  4. **Phase 5 (Verification & Dual-Axis Review)**:
     - `verification-before-completion` runs the full test suite and linters fresh.
     - `review-package` bundles `MERGE_BASE..HEAD` into a single diff file, and `code-review` dispatches parallel **Standards** and **Spec** reviewers. Critical/Important findings are fixed with RED→GREEN regression tests in a single fix wave.
  5. **Phase 6 (Release Integration)**:
     - `finishing-a-development-branch` reports all ledgered `Ruling:` and `Deferred minor:` items, presents the 4 integration options (**Human Gate 3: Merge locally or open structured GitHub PR**), and cleans up `.bbq/sdd/<plan>/` (plus the worktree only when one was created).

---

### Workflow 4: "Revise codebase" (Ambiguous / Multi-Focus Diagnostic Triage)

**When to use**: You know an existing codebase needs work ("Let's clean up and revise this repo"), but you haven't narrowed down whether the highest priority is fixing bugs/flaky tests, backfilling missing specs/features, adding new capabilities, or refactoring shallow architecture.

- **One-Liner Shortcut**:
  ```text
  bbq revise
  ```
- **Step-by-Step Diagnostic Triage**:
  1. **Automated 3-Way Health Check**:
     - **Spec & Feature Audit**: Calls `spec_kit_project_status` and `brownfield-adoption` (`discover`) to check `.specify/` coverage and undocumented subsystems.
     - **Functional Quality Check**: Runs the existing test suite and build under `verification-before-completion` to detect failing tests, flaky suites, or build warnings.
     - **Architecture Depth Scan**: Runs a quick module-boundary pass via `improve-codebase-architecture` + `code-review` (Fowler smell baseline).
  2. **Triage Scorecard & Routing**: Presents a concise diagnostic table rating the repo across **Functional Quality**, **Feature Completeness**, **Extensibility**, and **Architectural Depth**, then transitions directly into Workflow 5 (`bbq fix`), Workflow 6 (`bbq adopt`), Workflow 7 (`bbq extend`), or Workflow 8 (`bbq deepen`) based on your selection (or chains several in priority order).

---

### Workflow 5: "Revise existing codebase: functional quality" (Bugfixing & Test Reliability)

**When to use**: Tests are failing, a production bug was reported, a build is broken, or shared state is polluting the test suite.

- **One-Liner Shortcut**:
  ```text
  bbq fix <symptom or failing test>
  ```
- **Step-by-Step Progression**:
  1. **Phase 1–3 Root-Cause Investigation (`systematic-debugging`)**:
     - Reads full error output, reproduces the failure deterministically, and traces backward through the data/call flow to the source.
     - If a test fails only when run alongside other tests, runs `bash skills/systematic-debugging/find-polluter.sh <polluted-path> "<test-glob>"` to bisect the exact polluting test file.
     - Forms a single falsifiable hypothesis and verifies it with a minimal diagnostic check before touching production code.
  2. **Phase 4 Red-Green-Refactor Fix (`test-driven-development`)**:
     - Writes a minimal failing regression test that reproduces the exact root cause and watches it fail for the expected reason.
     - Implements the smallest root-cause fix (never a symptom workaround) and watches the test pass.
  3. **Verification & Scoped Review (`verification-before-completion` + `code-review`)**:
     - Runs the entire test suite fresh to prove zero regressions, then runs `code-review` on the fix commit range.

---

### Workflow 6: "Revise existing codebase: feature completeness" (Brownfield Spec Audit & Gap Closure)

**When to use**: An existing codebase has half-implemented features, undocumented legacy modules, or drift between what the docs claim and what the code actually does.

- **One-Liner Shortcut**:
  ```text
  bbq adopt [optional feature or module name]
  ```
- **Step-by-Step Progression**:
  1. **Brownfield Discovery & Constitution (`brownfield-adoption`)**:
     - Calls `spec_kit_workflow_source("brownfield", "discover")` and `"constitution"` to document the repo's real tech stack, testing conventions, and architectural boundaries in `.specify/memory/constitution.md`, then validates with `"validate"`.
  2. **Feature Audit & Spec Migration (`brownfield-adoption`)**:
     - Runs the `"feature-audit"` and `"migrate-feature"` stages to reverse-engineer existing behavior into `specs/<feature>/spec.md` and explicitly highlight **incomplete requirements, missing edge-case handling, and untested paths**.
  3. **Gap Slicing & TDD Completion (`task-runner:to-tickets` → `subagent-driven-development` / `executing-plans`)**:
     - Slices the identified completeness gaps into `PLAN.md` (`### Task N:` blocks) and implements every missing requirement with strict TDD in the current checkout (or an explicitly requested worktree).

---

### Workflow 7: "Revise existing codebase: extend with new feature(s)"

**When to use**: You are adding one or more new features to an established production repository and must respect its existing domain model, conventions, and module boundaries.

- **One-Liner Shortcut**:
  ```text
  bbq extend <new feature description>
  ```
- **Step-by-Step Progression**:
  1. **Context & Domain Alignment (`spec_kit_project_status` + `domain-modeling`)**:
     - Reads `.specify/memory/constitution.md`, `GLOSSARY.md`, and `docs/adr/` (bootstrapping them via `brownfield-adoption` if absent) so the new feature uses existing domain terms and seams.
  2. **Focused Grilling & Delta Specification (`grilling` + `spec-driven-development`)**:
     - Resolves how the new feature interacts with existing modules, updates `GLOSSARY.md` / `docs/adr/` if new architectural seams are introduced, and writes `specs/<new-feature>/spec.md` and `plan.md`.
  3. **Tracer-Bullet Slicing & TDD (`task-runner:to-tickets` → optional `using-git-worktrees` → `subagent-driven-development`)**:
     - Generates `PLAN.md` and executes each task test-first in the current checkout (or an explicitly requested `.worktrees/<feature-branch>`), with per-task spec/quality reviews.
  4. **Dual-Axis Review & PR (`code-review` → `finishing-a-development-branch`)**:
     - Verifies the extension neither violates existing ADRs/constitution nor introduces code smells, then opens a structured PR.

---

### Workflow 8: "Revise existing codebase: architectural deepening"

**When to use**: A codebase feels brittle, over-abstracted, or hard to test because logic is scattered across many shallow modules, pass-through services, or leaky interfaces.

- **One-Liner Shortcut**:
  ```text
  bbq deepen [optional directory or subsystem]
  ```
- **Step-by-Step Progression**:
  1. **Deepening Scan & Visual HTML Report (`improve-codebase-architecture` + `codebase-design`)**:
     - Analyzes module depth (interface complexity vs. hidden implementation) using John Ousterhout's deep-module principles and generates `.scratch/architecture-report.html` ranking shallow/coupled modules and proposing consolidated interfaces.
  2. **Boundary Selection & ADR (`domain-modeling`)**:
     - Once you pick which module cluster to deepen, records the new boundary contract and test seam in `docs/adr/NNNN-deepen-<module>.md`.
  3. **Seam-First Refactoring (`task-runner:to-tickets` → optional `using-git-worktrees` → `test-driven-development`)**:
     - Slices the refactoring into `PLAN.md` tasks that write boundary tests at the new deep interface seam *first* (replacing brittle internal mock-heavy tests), consolidates the implementation behind the interface, and verifies with `verification-before-completion` and `code-review`.

---

## 3. Pipelines: How Tools, Skills & Scripts Chain Together

In `spec-bbq`, skills do not pass state through fragile conversational memory. Instead, each stage writes a **deterministic on-disk artifact** that the next stage's skill or companion script consumes directly.

### 3.1 Master End-to-End Lifecycle Pipeline

```mermaid
flowchart TD
    subgraph P1["Phase 1: Discovery & Architecture"]
        MCP["Go MCP Server<br/>spec_kit_project_status<br/>spec_kit_workflow_source"] --> BA["brownfield-adoption"]
        BA --> CONST[".specify/memory/constitution.md"]
        DM["domain-modeling"] --> GL["GLOSSARY.md + docs/adr/"]
        ICA["improve-codebase-architecture"] --> HTML[".scratch/architecture-report.html"]
    end

    subgraph P2["Phase 2: Ideation & Stress-Testing"]
        BR["brainstorming<br/>(+ scripts/start-server.sh)"] --> DD["docs/specs/YYYY-MM-DD-design.md"]
        PR["prototype<br/>(prototype/* branch)"] -.-> BR
        DD --> GR["grilling"]
        GR --> GL
    end

    subgraph P3["Phase 3: Specification & Slicing"]
        CONST --> SDD_SPEC["spec-driven-development"]
        DD --> SDD_SPEC
        GL --> SDD_SPEC
        SDD_SPEC --> SPECS["specs/<feature>/spec.md + plan.md"]
        SPECS --> TT["task-runner:to-tickets (Mode A)"]
        TT --> PLAN["PLAN.md (### Task N: blocks)"]
    end

    subgraph P4["Phase 4: TDD Execution"]
        PLAN --> WT["current checkout<br/>(optional using-git-worktrees)"]
        WT --> WS["scripts/sdd-workspace PLAN.md<br/>(.bbq/sdd/<plan-slug>/)"]
        WS --> EXEC{"Execution Mode"}
        EXEC -->|"Parallel / Fresh Context"| SUB["subagent-driven-development<br/>scripts/task-brief + review-package"]
        EXEC -->|"Single Session Inline"| INL["executing-plans<br/>scripts/task-start + task-done"]
        SUB --> LEDGER[".bbq/sdd/<plan>/progress.md"]
        INL --> LEDGER
    end

    subgraph P5_6["Phase 5 & 6: Verification, Review & Ship"]
        LEDGER --> VBC["verification-before-completion"]
        VBC --> RPKG["scripts/review-package<br/>PLAN.md MERGE_BASE HEAD"]
        RPKG --> CR["code-review<br/>(Parallel Standards + Spec Subagents)"]
        CR --> FIN["finishing-a-development-branch<br/>(Merge / Structured PR + Cleanup)"]
    end
```

---

### 3.2 Detailed Chained Sub-Pipelines & Artifact Contracts

#### Pipeline A: Discovery & Brownfield Onboarding Pipeline (`bbq discover` / `bbq adopt`)

```mermaid
sequenceDiagram
    participant U as Developer
    participant A as Agent (ask-matt / brownfield-adoption)
    participant M as Go MCP Server (cmd/spec-bbq)
    participant FS as Repository Filesystem

    U->>A: "bbq adopt" (or "bbq discover")
    A->>M: spec_kit_project_status(repo_path=".")
    M-->>A: {has_specify_dir: false, recommended_entry: "brownfield-adoption"}
    A->>M: spec_kit_workflow_source(suite="brownfield", workflow="discover")
    M-->>A: Upstream brownfield discovery prompt
    A->>FS: Read-only scan of manifests, routes, schemas, tests
    A->>M: spec_kit_workflow_source(suite="brownfield", workflow="constitution")
    M-->>A: Upstream brownfield constitution template
    A->>FS: Write .specify/memory/constitution.md
    A->>M: spec_kit_workflow_source(suite="brownfield", workflow="feature-audit")
    M-->>A: Upstream feature-audit rubric
    A->>FS: Write specs/<feature>/spec.md + completeness gap list
```

#### Pipeline B: Ideation, Grilling & Spec Pipeline (`bbq ideate`)

| Step | Active Skill / Script | Input Artifact | Output Artifact | Next Handoff |
| :--- | :--- | :--- | :--- | :--- |
| **1** | `brainstorming` (+ optional `scripts/start-server.sh`) | User prompt + repo recon | `.bbq/brainstorm/<session>/` mockups + `docs/specs/YYYY-MM-DD-<topic>-design.md` | Waits for user approval of design doc, then invokes `grilling` or `spec-driven-development`. |
| **2** | `prototype` *(optional)* | Open technical question from Step 1 | Disposable commits on `prototype/<slug>` branch | Returns empirical findings to `brainstorming` / `grilling`. |
| **3** | `grilling` + `domain-modeling` | `docs/specs/YYYY-MM-DD-<topic>-design.md` | Updated `GLOSSARY.md` + `docs/adr/NNNN-<decision>.md` | Invokes `spec-driven-development` or `task-runner:to-tickets`. |
| **4** | `spec-driven-development` + `task-runner:to-tickets` | Design doc + `GLOSSARY.md` + `docs/adr/` | `specs/<feature>/spec.md`, `specs/<feature>/plan.md`, and root `PLAN.md` (`### Task N:`) | Uses the current checkout by default; invokes optional `using-git-worktrees` → `subagent-driven-development` or `executing-plans`. |

#### Pipeline C: Autonomous Subagent TDD Execution Pipeline (`subagent-driven-development`)

```mermaid
sequenceDiagram
    participant C as Controller Agent
    participant S as Companion Scripts (.bbq/sdd/)
    participant I as Fresh Implementer Subagent
    participant R as Task Reviewer Subagent
    participant F as Final Whole-Branch Reviewer (code-review)

    C->>S: bash scripts/sdd-workspace PLAN.md
    S-->>C: /repo/.bbq/sdd/PLAN (creates progress.md + preflight scan)
    loop For each Task N in PLAN.md
        C->>S: bash scripts/task-brief PLAN.md N
        S-->>C: wrote /repo/.bbq/sdd/PLAN/task-N-brief.md
        C->>I: Dispatch with task-N-brief.md (NO session history pasted)
        I->>I: test-driven-development (RED -> GREEN -> Refactor + Commit)
        I-->>C: Writes task-N-report.md; returns status DONE + commit range
        C->>S: bash scripts/review-package PLAN.md BASE HEAD
        S-->>C: wrote /repo/.bbq/sdd/PLAN/review-base..head.diff
        C->>R: Dispatch with task-N-brief.md + task-N-report.md + review.diff
        R-->>C: Verdict: Spec ✅ + Quality Approved (or triggers references/fix-loop.md)
        C->>S: Append "Task N: complete" to progress.md
    end
    C->>S: bash scripts/review-package PLAN.md MERGE_BASE HEAD
    C->>F: Dispatch parallel Standards + Spec review (skills/code-review/SKILL.md)
    F-->>C: Whole-branch findings -> 1 TDD fix wave -> finishing-a-development-branch
```

#### Pipeline D: Single-Session Inline TDD Execution Pipeline (`executing-plans`)

When you want lower token cost (one session context + one final reviewer instead of 2 subagents per task) or your harness has no subagent tool, `executing-plans` uses the exact same `.bbq/sdd/<plan>/` workspace and ledger:
1. `bash skills/subagent-driven-development/scripts/sdd-workspace PLAN.md` initializes `.bbq/sdd/PLAN/progress.md`.
2. For each task `N`:
   - `bash skills/executing-plans/scripts/task-start PLAN.md N` writes `task-N-brief.md` and prints `brief: ...` and `base: <sha>` in one call.
   - The agent executes the brief's RED→GREEN steps under `test-driven-development`.
   - `bash skills/executing-plans/scripts/task-done PLAN.md N BASE -- <test-cmd>` runs the task's test command, logs full output to `task-N-test.log`, prints the tail, and appends the completion line to `progress.md` **only if the tests exit 0**.
3. Because both Pipeline C (`subagent-driven-development`) and Pipeline D (`executing-plans`) share the exact same `.bbq/sdd/<plan>/progress.md` format, you can switch between subagent execution and inline execution mid-plan without losing progress.

#### Pipeline E: Root-Cause Debugging & Regression Pipeline (`bbq fix`)

1. **Reproduce & Trace (`systematic-debugging`)**: Captures exact failure output; if caused by test-order pollution, runs `bash skills/systematic-debugging/find-polluter.sh <polluted_resource> "<test_glob>"` to isolate the offending test file.
2. **Lock in RED Test (`test-driven-development`)**: Writes a standalone failing test reproducing the root cause and watches it fail.
3. **Minimal Fix & Fresh Suite Proof (`verification-before-completion`)**: Applies the root-cause fix, runs the full test suite fresh, and cites the passing output.

#### Pipeline F: Dual-Axis Verification & Release Pipeline (`bbq review`)

1. **`verification-before-completion`**: Runs full project test/build/lint suite fresh.
2. **`scripts/review-package PLAN.md MERGE_BASE HEAD`**: Generates a single unified diff file (`-U10` context, commit log, and diffstat) in `.bbq/sdd/`.
3. **`code-review`**: Spawns two parallel review passes over the package:
   - **Axis 1 (Standards + Fowler Smell Baseline)**: Checks naming, deep-module boundaries (`codebase-design`), test quality, and code smells.
   - **Axis 2 (Spec + ADR Compliance)**: Checks `specs/<feature>/spec.md`, `.specify/memory/constitution.md`, `GLOSSARY.md`, and `docs/adr/`.
4. **`finishing-a-development-branch`**: Surfaces all ledgered `Ruling:` and `Deferred minor:` items, deletes `.bbq/sdd/<plan>/`, merges or creates a structured GitHub PR, and removes `.worktrees/<branch>`.

---

## 4. Shortcuts & Slash-Free Automation

### 4.1 How `spec-bbq` Eliminates `/forward-slash` Overhead with Zero Token Bloat

Previously, multi-skill workflows required users to manually type `/brainstorming`, `/grilling`, `/task-runner:to-tickets`, `/improve-codebase-architecture`, etc. at every transition because several upstream skills set `disable-model-invocation: true` or pointed to legacy skill names (`superpowers:writing-plans`, `superpowers:requesting-code-review`).

`spec-bbq` eliminates interactive slash-command friction through three architectural mechanisms—**without** adding an `always_on` `rules/AGENTS.md` file (preserving **0 baseline prompt token overhead** when idle):
1. **All 17 Skills Are Model-Invocable**: Every skill has `disable-model-invocation` removed and includes a tuned `agents/openai.yaml` (`allow_implicit_invocation: true`) so `agy`, `codex`, and `claude` can load any skill mid-turn or across turns automatically.
2. **Closed-Loop Handoff Pointers**: Every skill explicitly names the next consolidated `spec-bbq` skill in its completion section (`brainstorming` → `spec-driven-development` / `task-runner:to-tickets` → optional `using-git-worktrees` → `subagent-driven-development` / `executing-plans` → `code-review` → `finishing-a-development-branch`).
3. **`bbq <shortcut>` Triggers in `ask-matt`**: Typing any two-word `bbq <shortcut>` phrase loads `ask-matt` and instructs the agent to chain the entire pipeline automatically, pausing **only** at mandatory human decision gates.

---

### 4.2 Quick Reference: All 9 `bbq` Pipeline Shortcuts

| Shortcut Command | What It Does | Skills Chained Automatically | Human Decision Gates (Where It Pauses) |
| :--- | :--- | :--- | :--- |
| **`bbq discover`** | Scans an existing repo and recommends the top 3 things to build or fix next. | `spec_kit_project_status` → `brownfield-adoption` (`discover` + `feature-audit`) → `improve-codebase-architecture` → `brainstorming` | Pauses after presenting the 3 prioritized roadmap options for you to pick one. |
| **`bbq ideate <idea>`** | Explores a new idea, prototypes if needed, grills edge cases, and writes the formal spec. | `brainstorming` (+ optional `prototype`) → `grilling` → `domain-modeling` → `spec-driven-development` | **Gate 1**: Approach & design doc approval (`docs/specs/*-design.md`). **Gate 2**: Grilling questions. |
| **`bbq ship <idea>`** | Runs the complete lifecycle from raw idea to TDD implementation, dual-axis review, and PR. | `brainstorming` → `grilling` → `spec-driven-development` → `task-runner:to-tickets` → optional `using-git-worktrees` → `subagent-driven-development` + `test-driven-development` → `verification-before-completion` → `code-review` → `finishing-a-development-branch` | **Gate 1**: Design doc approval. **Gate 2**: `PLAN.md` approval (subagent vs. inline choice). **Gate 3**: Final merge/PR option. |
| **`bbq revise`** | Ambiguous/multi-focus diagnostic audit of an existing codebase across quality, completeness, and architecture. | `spec_kit_project_status` → `brownfield-adoption` (`discover`) → `verification-before-completion` → `improve-codebase-architecture` → `code-review` | Pauses after presenting the 4-axis health scorecard to let you choose `fix`, `adopt`, `extend`, or `deepen`. |
| **`bbq fix <symptom>`** | Reproduces a bug or test failure, bisects polluters, writes a RED regression test, and fixes it. | `systematic-debugging` (+ `find-polluter.sh`) → `test-driven-development` → `verification-before-completion` → `code-review` | Runs continuously from reproduction to verified fix unless a destructive/external action is needed. |
| **`bbq adopt [feature]`** | Audits an existing codebase for undocumented/incomplete features, migrates specs, and closes gaps via TDD. | `brownfield-adoption` (`discover` → `constitution` → `validate` → `feature-audit` → `migrate-feature`) → `task-runner:to-tickets` → `subagent-driven-development` / `executing-plans` → `verification-before-completion` | **Gate 1**: Approve extracted constitution & feature-gap `PLAN.md`. |
| **`bbq extend <feature>`** | Adds a new feature to an existing repo while honoring its constitution, glossary, and ADRs. | `spec_kit_project_status` → `domain-modeling` → `grilling` → `spec-driven-development` → `task-runner:to-tickets` → optional `using-git-worktrees` → `subagent-driven-development` → `code-review` → `finishing-a-development-branch` | **Gate 1**: Spec & `PLAN.md` approval. **Gate 2**: Final merge/PR option. |
| **`bbq deepen [scope]`** | Generates an HTML module-deepening report, records an ADR, and refactors shallow modules behind deep interfaces. | `improve-codebase-architecture` → `codebase-design` → `domain-modeling` → `task-runner:to-tickets` → optional `using-git-worktrees` → `test-driven-development` → `verification-before-completion` | **Gate 1**: Pick which module boundary candidate from the HTML report to deepen. |
| **`bbq review [base]`** | Runs fresh verification, packages the branch diff, executes parallel Standards + Spec reviews, and finishes the branch. | `verification-before-completion` → `review-package` → `code-review` → `finishing-a-development-branch` | Pauses at `finishing-a-development-branch` to confirm local merge vs. GitHub PR. |

---

### 4.3 Optional Shell Wrappers (`~/.bashrc` / `~/.zshrc`)

If you want to launch `spec-bbq` pipelines directly from your terminal prompt without opening an interactive chat first, add these lightweight shell functions to your `~/.bashrc` or `~/.zshrc` (works with `agy`, `codex`, or `claude`):

```bash
# Set your preferred harness binary (agy, codex, or claude)
export BBQ_HARNESS="${BBQ_HARNESS:-agy}"

bbq() {
  local subcmd="${1:-discover}"
  shift || true
  "$BBQ_HARNESS" "bbq ${subcmd} $*"
}
```

With that 6-line function installed, you can run any workflow from your shell in a single command:

```bash
bbq discover
bbq ideate "Add WebSocket multiplexing to the gateway"
bbq ship "Support exporting audit logs as signed Parquet files"
bbq revise
bbq fix "TestOrderCheckout fails intermittently when run after TestCart"
bbq adopt "billing-webhooks"
bbq extend "Add rate-limiting middleware per tenant API key"
bbq deepen "internal/services"
bbq review main
```
