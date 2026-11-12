---
name: to-tickets
description: Slice a specification, design, or conversation into dependency-ordered vertical-slice tickets or an executable TDD implementation plan (`PLAN.md` with `### Task N:` blocks consumed by `subagent-driven-development` and `executing-plans`). Use when planning implementation steps or breaking down a spec.
---

# To Tickets & Execution Plans

Break a specification, design, or conversation into **tracer-bullet vertical slices**, each declaring its dependencies, exact interfaces, and TDD verification steps.

## Process

### 1. Gather context & explore the codebase

Work from the active specification (`.specify/`, `specs/`, `ADR`, or conversation context). If you have not already explored the codebase, inspect the modules being touched so ticket titles, file paths, and signatures use the project's `CONTEXT.md` (`GLOSSARY.md`) domain vocabulary and respect existing ADRs in `docs/adr/`.

Look for opportunities to prefactor ("Make the change easy, then make the easy change").

### 2. Draft vertical slices

Break the work into **tracer bullet** tasks/tickets:

- Each slice cuts a narrow, **complete** path through the relevant layers and ends with an independently runnable test cycle.
- Each slice is sized to fit comfortably in a single fresh subagent context window.
- Give each task its **blocking edges** (`Blocked by`) and **interface contract** (`Consumes` / `Produces`).
- **Wide refactors (expand-contract)**: When a mechanical change spans many call sites, sequence it as: (1) **Expand** (add new interface beside old), (2) **Migrate** (in bounded batches that keep tests green), and (3) **Contract** (remove old form once zero callers remain).

### 3. Confirm breakdown with the user

Present the proposed numbered breakdown (`Title`, `Blocked by`, `Files`, and `What it delivers / verifies`). Ask if the granularity and dependency edges look right, and adjust if needed. (When running inside an autonomous `bbq ship` or `bbq extend` pipeline after the user already approved the spec, write the plan directly and present it for execution handoff.)

### 4. Write the Output (Execution Plan or Tracker Tickets)

Choose the output format that matches how the work will be executed:

#### Mode A: Executable TDD Plan (`PLAN.md` or `specs/<feature>/tasks.md` — Default)

Use this mode whenever the tasks will be executed by `subagent-driven-development` (`scripts/task-brief`) or `executing-plans` (`scripts/task-start` / `scripts/task-done`). Both scripts parse `### Task N:` headings directly:

````markdown
# <Feature Name> Implementation Plan

> **For agentic workers:** Use `subagent-driven-development` (fresh subagent per task) or `executing-plans` (inline execution) to implement this plan task-by-task.

**Goal:** <One sentence describing what this builds>
**Spec:** <Path to spec or ADR>

## Global Constraints
- <Project-wide constraints, version floors, naming rules>

## Review Focus
- <Top edge cases or failure modes to verify during review>

---

### Task 1: <Vertical Slice Title>

**Blocked by:** None (can start immediately)

**Files:**
- Create: `exact/path/to/file`
- Modify: `exact/path/to/existing`
- Test: `exact/path/to/test`

**Interfaces:**
- Consumes: <exact signatures from existing modules or earlier tasks>
- Produces: <exact function/type signatures later tasks rely on>

- [ ] **Step 1: Write the failing test**
- [ ] **Step 2: Run test to verify it fails for the expected reason**
- [ ] **Step 3: Implement minimal code to make the test pass**
- [ ] **Step 4: Run test to verify it passes**
- [ ] **Step 5: Commit**
````

#### Mode B: Tracker Tickets (`.scratch/<feature-slug>/issues/<NN>-<slug>.md` or Issue Tracker)

Use this mode when decomposing a multi-session epic for an issue tracker (GitHub, Linear, or local `.scratch/` files):
- **Local files**: Write one file per ticket under `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order (blockers first):
  ```markdown
  # <NN>: <Ticket title>

  **What to build:** <end-to-end user-observable behavior>
  **Blocked by:** <blocking ticket numbers/titles, or "None (can start immediately)">
  **Status:** ready-for-agent

  - [ ] Acceptance criterion 1
  - [ ] Acceptance criterion 2
  ```
- **Issue tracker (GitHub / Linear)**: Publish one issue per ticket in dependency order (blockers first) with native blocking links and acceptance criteria.

### 5. Execution Handoff

Once `PLAN.md` (or the ticket set) is written:
1. Ensure work runs in an isolated workspace by calling the `using-git-worktrees` skill.
2. Execute the tasks using **`subagent-driven-development`** (recommended when subagents are available) or **`executing-plans`** (for single-session inline execution).
