# Spec BBQ Standardized Workflow & `spit-roast` Seam Update (`v0.8.3`) Tasks

> **For agentic workers:** Use `task-runner:run-tasks` to implement this plan task-by-task.

**Goal:** Standardize `spec-bbq` on the fleet-wide `AGENTS.md` workflow, update all 5 `spit-roast` blueprint seam references for `spit-roast` `v0.4.0`, and release `v0.8.3`.
**Spec:** [specs/001-standardized-workflow-and-spit-roast-seam/spec.md](./spec.md) (GitHub Issues `#1`–`#3`)

---

### Task 1: Standardize `AGENTS.md`, `.gitignore`, and workflow spec

**Blocked by:** None (can start immediately)
**GitHub Issue:** #1

- [x] **Step 1: Update `AGENTS.md` with Core Architecture, Verification Gates, and 6-step release workflow**
- [x] **Step 2: Add `.task-runner/` to `.gitignore`**
- [x] **Step 3: Create `specs/001-standardized-workflow-and-spit-roast-seam/{spec.md,tasks.md}`**
- [x] **Step 4: Run verification and commit atomically referencing `#1`**

---

### Task 2: Update `spit-roast` companion seam from `spit-roast:blueprint` to `spit-roast:spit-roast`

**Blocked by:** Task 1
**GitHub Issue:** #2

- [x] **Step 1: Update `skills/spec-driven-development/SKILL.md`, `skills/ask-matt/SKILL.md`, `README.md`, `docs/USAGE.md`, and `extensions/spec-bbq-pi.ts`**
- [x] **Step 2: Verify zero stale `spit-roast:blueprint` references remain in active files**
- [x] **Step 3: Run verification and commit atomically referencing `#2`**

---

### Task 3: Bump `spec-bbq` to `v0.8.3` and run full verification gate

**Blocked by:** Task 2
**GitHub Issue:** #3

- [x] **Step 1: Bump `0.8.2` -> `0.8.3` across manifests, `cmd/spec-bbq/main.go`, `extensions/spec-bbq-pi.ts`, `README.md`, `docs/USAGE.md`, `THIRD_PARTY_NOTICES.md`, and `changelog.md`**
- [x] **Step 2: Run `go test -v ./... && uv run --locked --project . specify --version && agy plugin validate .`**
- [x] **Step 3: Commit atomically referencing `#3`**
