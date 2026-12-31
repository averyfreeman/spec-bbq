# Spec BBQ Documentation Site, Docstrings & `v0.9.0` Release Tasks

> **For agentic workers:** Use `task-runner:run-tasks` to implement this plan task-by-task.

**Goal:** Clean up documentation tech debt, add Go/TS/Bash docstrings and reference generation, humanize `README.md`, build and deploy an Astro Starlight GitHub Pages site, and release `v0.9.0`.
**Spec:** [specs/002-docs-site-and-pages/spec.md](./spec.md) (GitHub Issues `#4`–`#9`)

---

### Task 1: Tech Debt & Ancillary `.md` Cleanup + Blueprint

**Blocked by:** None
**GitHub Issue:** #4

- [x] **Step 1: Clean `skills/ask-matt/PHASE-BOUNDARIES.md` removing `## Root / ### Document` nesting and literal `**title: Judgment calls:**` line**
- [x] **Step 2: Fix dead `../skills/to-tickets/SKILL.md` link in `docs/skill-change-metrics.md`**
- [x] **Step 3: Update `docs/USAGE.md` section 1.1 to include Hermes Agent and Pi Coder**
- [x] **Step 4: Normalize stray `+x` permissions on non-script tracked files to `0644` (preserving script `+x` and leaving `upstream/` untouched)**
- [x] **Step 5: Add `site/node_modules/`, `site/dist/`, and `site/.astro/` to `.gitignore`**
- [x] **Step 6: Create `docs/blueprints/README.md` core component blueprint**
- [x] **Step 7: Verify `go test -v ./... && agy plugin validate .` and commit atomically**

---

### Task 2: Go, TypeScript & Bash Docstrings + Reference Generator

**Blocked by:** Task 1
**GitHub Issue:** #5

- [x] **Step 1: Add Go doc comments across `cmd/spec-bbq/{main.go,tools.go,compatibility.go}`**
- [x] **Step 2: Add TSDoc comments to `extensions/spec-bbq-pi.ts`**
- [x] **Step 3: Add Bash header/function comments to `start-server.sh`, `stop-server.sh`, and `find-polluter.sh`**
- [x] **Step 4: Create `scripts/gen_docs_reference.py` generating `reference/skills.md` and `reference/mcp-server.md`**
- [x] **Step 5: Verify `gofmt`, `go vet`, `go test`, and `bash -n`, then commit atomically**

---

### Task 3: README Polish (Preserve User's New Intro + Fix Below Core Architecture + 3-Pass STE80)

**Blocked by:** Task 2
**GitHub Issue:** #6

- [ ] **Step 1: Preserve the user's new intro while fixing the two typos and clarifying harness counts**
- [ ] **Step 2: Below `Core Architecture`, remove `hermes plugins validate .`, harmonize `## Companion Plugins`, and add a link to `https://averyfreeman.github.io/spec-bbq/`**
- [ ] **Step 3: Run 3 STE80 (`Humanize`, 80%) passes verified with `ste_check.py`**
- [ ] **Step 4: Verify `go test -v ./... && agy plugin validate .` and commit atomically**

---

### Task 4: Astro Starlight Site under `site/`

**Blocked by:** Task 3
**GitHub Issue:** #7

- [ ] **Step 1: Scaffold `site/` (`package.json`, `tsconfig.json`, `astro.config.mjs`, `src/content.config.ts`) and copy `assets/hero.png` to `site/src/assets/hero.png`**
- [ ] **Step 2: Create splash `index.mdx`, guides (`getting-started`, `six-phase-lifecycle`, `bbq-shortcuts`, `companion-plugins`), and architecture pages (`blueprint`, `upstream-pins`)**
- [ ] **Step 3: Run `python3 scripts/gen_docs_reference.py` to generate `reference/skills.md` and `reference/mcp-server.md`**
- [ ] **Step 4: Run `pnpm --dir site install`, `pnpm --dir site build`, `go test -v ./...`, and `agy plugin validate .` and commit atomically**

---

### Task 5: GitHub Pages Workflow, `v0.9.0` Bump, Verification & Release

**Blocked by:** Task 4
**GitHub Issue:** #8

- [ ] **Step 1: Add least-privilege `.github/workflows/pages.yml`**
- [ ] **Step 2: Bump version `0.8.3` -> `0.9.0` across manifests, Go/TS sources, README, USAGE, THIRD_PARTY_NOTICES, and `changelog.md`**
- [ ] **Step 3: Run full gate (`go test -v ./... && agy plugin validate . && pnpm --dir site build`) and commit atomically**
- [ ] **Step 4: Fast-forward merge `feat/docs-site-and-pages` into `main`, remove worktree and branch, re-run full gate on `main` including `uv run --locked --project . specify --version`, create annotated tag `v0.9.0`, and push `origin main --tags`**

---

### Task 6: GitHub Pages Enablement, Homepage Metadata & Issue Closure

**Blocked by:** Task 5
**GitHub Issue:** #9

- [ ] **Step 1: Enable GitHub Pages with `build_type=workflow` and trigger `pages.yml` if needed**
- [ ] **Step 2: Set repository homepage URL to `https://averyfreeman.github.io/spec-bbq/`**
- [ ] **Step 3: Close GitHub issues `#4`–`#9` citing merged commit SHA, `v0.9.0`, and `https://averyfreeman.github.io/spec-bbq/`**
