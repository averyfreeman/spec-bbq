# Unified Developer Plugin Implementation Plan (`spec-bbq`)
---

## Project name: spec-bbq
## Toolchain: Go for anything other portions only supported in Python (e.g. Codex plugin wrapper)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Unify `spec-kit-codex`, `git-bbq`, and `superpowers` into a single, consolidated, multi-harness developer super-plugin named **`spec-bbq`** in `/home/avery/build/projects/averyfreeman/spec-bbq`, featuring 18 curated skills, the compiled Go MCP server (`cmd/spec-bbq`), modular companion scripts, native multi-harness manifests, and an automated Go verification test suite.

**Architecture:** The unified plugin initializes `/home/avery/build/projects/averyfreeman/spec-bbq` as the canonical Git repository. It combines the Go MCP server (`cmd/spec-bbq`) and locked Python Spec Kit runner (`pyproject.toml` + `uv.lock` + git submodules) from `spec-kit-codex`, the architecture/ADR/dual-review skills from `git-bbq`, and the disciplined TDD/debugging/subagent skills and companion utilities (`task-brief`, `review-package`, `find-polluter.sh`, `server.cjs`) from `superpowers`. All validation and test harnesses are written natively in Go (`go test ./...`), with native manifests for Antigravity CLI (`.antigravity-plugin`), OpenAI Codex CLI (`.codex-plugin`), Claude Code (`.claude-plugin`), and Agent Plugins 1.0.0 (`plugin.json`).

**Tech Stack:** Go 1.25+ (MCP server & test suite), Python 3.11+ / `uv` (locked `specify-cli` wrapper), POSIX Bash (portable skill companion scripts), Markdown/YAML (Agent Skills), JSON (Plugin manifests & MCP configs).

**Spec:** [`/home/avery/DEVELOPER_PLUGINS.md`](file:///home/avery/DEVELOPER_PLUGINS.md)

---

## Global Constraints

- Target repository: `/home/avery/build/projects/averyfreeman/spec-bbq`.
- Plugin & binary name: `spec-bbq`.
- Version baseline: Release `0.5.0` synchronized across all manifests (`plugin.json`, `.antigravity-plugin/plugin.json`, `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`).
- Skill byte budget: Every skill `SKILL.md` must be strictly under 20,000 bytes (Claude Code / Antigravity compaction safe).
- Plugin validation: Must pass `agy plugin validate /home/avery/build/projects/averyfreeman/spec-bbq` with 0 errors.
- MCP server declarations: Declared in both `mcp.json` (Agent Plugins 1.0.0 standard) and `mcp_config.json` (Antigravity CLI native) invoking `./cmd/spec-bbq`.
- Invasive prompt hooks: Prompt-hijacking components (`using-superpowers/SKILL.md` and `hooks/session-start`) must NOT be ported.

---

## Review Focus

1. **Antigravity CLI Manifest Validation**: `agy plugin validate` requires a square logo PNG >= 128x128, a description <= 160 characters, and `suggestedPrompts` containing 1-3 strings.
2. **Go MCP Server Compilation & Resolution**: The MCP server must compile and pass `go test ./...` and run cleanly via `go run ./cmd/spec-bbq --plugin-root <root>` without broken module dependencies.
3. **Subagent Script Executability**: Vendored bash scripts (`task-brief`, `review-package`, `find-polluter.sh`) must have execute permissions (`chmod +x`), parse arguments portably on Linux x86_64, and create isolated directories under `.bbq/sdd/`.
4. **Skill Frontmatter YAML Conformity**: Every skill `SKILL.md` must have valid YAML frontmatter with `name` matching the directory name and a concise `description`.
5. **Clean Elimination of Redundant Skills**: Only the 18 curated skills (plus `writing-skills` and `writing-for-agents` merged or organized cleanly) are included; no micro-stubs (`grill-me`, `wait-what`, `implement`, BBQ `tdd`, BBQ `diagnosing-bugs`) exist.

---

## Implementation Tasks

### Task 1: Repository Initialization, Multi-Harness Manifests & Assets

**Files:**
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.gitignore`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/LICENSE`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/README.md`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/plugin.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.antigravity-plugin/plugin.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.codex-plugin/plugin.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.claude-plugin/plugin.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.agents/plugins/marketplace.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/mcp.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/mcp_config.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/assets/logo.png`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/assets/logo.svg`

**Interfaces:**
- Consumes: Manifest templates and asset formats from `DEVELOPER_PLUGINS.md`.
- Produces: Initialized Git repository with first-class manifest discovery for Antigravity, Codex, and Claude Code.

- [ ] **Step 1: Run `agy plugin validate` before scaffolding to observe failure**
  Run: `agy plugin validate /home/avery/build/projects/averyfreeman/spec-bbq`
  Expected: FAIL with `no plugin.json found`

- [ ] **Step 2: Initialize git repo, generate assets, and create manifests**
  - Run `git init -b main` in `/home/avery/build/projects/averyfreeman/spec-bbq`.
  - Create `assets/logo.png` (square PNG >= 128x128) and `assets/logo.svg`.
  - Write `plugin.json`, `.antigravity-plugin/plugin.json`, `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`, and `.agents/plugins/marketplace.json` with `name: "spec-bbq"` and `version: "0.5.0"`.
  - Write `mcp.json` and `mcp_config.json` declaring the `spec-bbq` Go MCP server.
  - Write `.gitignore`, `LICENSE`, and `README.md`.

- [ ] **Step 3: Run validation to verify manifests pass**
  Run: `agy plugin validate /home/avery/build/projects/averyfreeman/spec-bbq`
  Expected: PASS with `✔ Validation passed`

- [ ] **Step 4: Commit manifest scaffolding**
  ```bash
  git -C /home/avery/build/projects/averyfreeman/spec-bbq add .
  git -C /home/avery/build/projects/averyfreeman/spec-bbq commit -m "feat: initialize spec-bbq v0.5.0 multi-harness manifests and assets"
  ```

---

### Task 2: Vendoring the Go MCP Server & Spec Kit Runtime (`cmd/spec-bbq`)

**Files:**
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/go.mod`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/go.sum`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/pyproject.toml`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/uv.lock`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/upstream-pins.json`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/.gitmodules`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/upstream/spec-kit-official`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/upstream/spec-kit-brownfield`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/main.go`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/tools.go`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/compatibility.go`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/tools_test.go`

**Interfaces:**
- Consumes: Source files and upstream submodules from `/home/avery/build/for-agents/spec-driven/spec-kit-codex-plugin/plugins/spec-kit-codex`.
- Produces: Go MCP server `./cmd/spec-bbq` providing 4 read-only tools (`spec_kit_plugin_info`, `spec_kit_check_environment`, `spec_kit_project_status`, `spec_kit_workflow_source`).

- [ ] **Step 1: Verify absence of Go MCP entry point**
  Run: `test -f /home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/main.go`
  Expected: FAIL (exit code 1)

- [ ] **Step 2: Copy Go source, Python lockfiles, and upstream submodules**
  - Copy `go.mod`, `go.sum`, `pyproject.toml`, `uv.lock`, and `upstream-pins.json`, updating module name to `github.com/averyfreeman/spec-bbq` and version to `0.5.0`.
  - Copy `upstream/spec-kit-official` and `upstream/spec-kit-brownfield` and configure `.gitmodules`.
  - Copy `main.go`, `tools.go`, `compatibility.go`, and `tools_test.go` into `cmd/spec-bbq/`, updating server identity to `spec-bbq` (`v0.5.0`).

- [ ] **Step 3: Run Go unit tests for the MCP server**
  Run: `cd /home/avery/build/projects/averyfreeman/spec-bbq && go test -v ./cmd/spec-bbq -run "TestProjectRoot|TestWorkflow|TestPinnedBrownfield"`
  Expected: PASS

- [ ] **Step 4: Commit Go MCP server and upstream workflows**
  ```bash
  git -C /home/avery/build/projects/averyfreeman/spec-bbq add go.mod go.sum pyproject.toml uv.lock upstream-pins.json .gitmodules upstream cmd/spec-bbq
  git -C /home/avery/build/projects/averyfreeman/spec-bbq commit -m "feat: integrate spec-bbq Go MCP server and locked Spec Kit runtime"
  ```

---

### Task 3: Porting the 18 Curated Skills & Modular Companion Scripts

**Files:**
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/ask-matt/` (Central workflow router)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/brownfield-adoption/` (Spec Kit)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/spec-driven-development/` (Spec Kit)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/domain-modeling/` (Git BBQ)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/codebase-design/` (Git BBQ)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/improve-codebase-architecture/` (Git BBQ)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/brainstorming/` + `scripts/` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/prototype/` (Git BBQ)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/grilling/` (Git BBQ, absorbing `grill-me` and `grill-with-docs`)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/to-tickets/` (Git BBQ, absorbing `writing-plans` structure)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/using-git-worktrees/` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/test-driven-development/` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/systematic-debugging/` + `find-polluter.sh` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/subagent-driven-development/` + `scripts/` (Superpowers, absorbing `dispatching-parallel-agents`)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/executing-plans/` + `scripts/` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/verification-before-completion/` (Superpowers)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/code-review/` (Git BBQ, absorbing `requesting-code-review` & `receiving-code-review`)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/skills/finishing-a-development-branch/` (Superpowers, absorbing `pr`)
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/references/harness-mappings/` (`antigravity-tools.md`, `codex-tools.md`)

**Interfaces:**
- Consumes: Skills and scripts from `spec-kit-codex`, `git-bbq-matt-skills`, and `superpowers`.
- Produces: Exactly 18 elite, non-overlapping skills under `skills/<name>/SKILL.md`, each < 20,000 bytes, with executable companion scripts.

- [ ] **Step 1: Verify skills folder is empty**
  Run: `test ! -d /home/avery/build/projects/averyfreeman/spec-bbq/skills`
  Expected: PASS (does not exist yet)

- [ ] **Step 2: Port, merge, and adapt the 18 curated skills and their modular scripts**
  - Copy the 2 Spec Kit skills (`brownfield-adoption`, `spec-driven-development`).
  - Copy and enrich the 8 Git BBQ core skills (`ask-matt`, `domain-modeling`, `codebase-design`, `improve-codebase-architecture`, `prototype`, `grilling`, `to-tickets`, `code-review`).
  - Copy and adapt the 8 Superpowers core skills (`brainstorming`, `using-git-worktrees`, `test-driven-development`, `systematic-debugging`, `subagent-driven-development`, `executing-plans`, `verification-before-completion`, `finishing-a-development-branch`) and their companion scripts (`task-brief`, `review-package`, `sdd-workspace`, `sdd-repo`, `task-start`, `task-done`, `find-polluter.sh`, `server.cjs`).
  - Merge `pr` guidance into `finishing-a-development-branch` (or keep `pr` as a reference/sub-step) so total skill count is strictly 18.
  - Copy harness tool mappings (`antigravity-tools.md`, `codex-tools.md`) to `references/harness-mappings/`.
  - Update `sdd-workspace` default scratch path to `.bbq/sdd`.
  - Ensure `chmod +x` on all companion scripts.

- [ ] **Step 3: Verify skill count and script executability**
  Run: `find /home/avery/build/projects/averyfreeman/spec-bbq/skills -mindepth 1 -maxdepth 1 -type d | wc -l && bash /home/avery/build/projects/averyfreeman/spec-bbq/skills/subagent-driven-development/scripts/task-brief 2>&1 | grep -q "usage"`
  Expected: `18` skills and usage output confirmed.

- [ ] **Step 4: Commit the 18 consolidated skills and scripts**
  ```bash
  git -C /home/avery/build/projects/averyfreeman/spec-bbq add skills/ references/
  git -C /home/avery/build/projects/averyfreeman/spec-bbq commit -m "feat: port and consolidate 18 elite skills and companion scripts"
  ```

---

### Task 4: Comprehensive Go Verification & Plugin Test Suite (`cmd/spec-bbq/plugin_test.go`)

**Files:**
- Modify: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/tools_test.go`
- Create: `/home/avery/build/projects/averyfreeman/spec-bbq/cmd/spec-bbq/plugin_test.go`

**Interfaces:**
- Consumes: All manifests, skills, scripts, and Go MCP server in `/home/avery/build/projects/averyfreeman/spec-bbq`.
- Produces: Native Go test suite validating:
  1. Multi-harness manifests (`plugin.json`, `.antigravity-plugin/plugin.json`, `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`, `mcp.json`, `mcp_config.json`).
  2. Logo PNG binary header and dimensions (square >= 128x128).
  3. Exact skill count (18 skills), YAML frontmatter validity, and < 20,000 byte compaction limit.
  4. Absence of pruned/hijacker skills (`using-superpowers`, `diagnosing-superpowers`, `grill-me`, `wait-what`, `implement`).
  5. Subagent script execution (`sdd-workspace`, `task-brief`, `review-package`).
  6. Live stdio MCP server initialization, tool listing, and read-only execution.
  7. Live `agy plugin validate` execution.

- [ ] **Step 1: Write `plugin_test.go` and update `tools_test.go` for `spec-bbq`**
  - Update `tools_test.go` to check for `name: "spec-bbq"`, `version: "0.5.0"`, and `./cmd/spec-bbq`.
  - Write `plugin_test.go` in Go testing all 7 verification axes above.

- [ ] **Step 2: Run full Go test suite and `agy plugin validate`**
  Run: `cd /home/avery/build/projects/averyfreeman/spec-bbq && go test -v ./... && agy plugin validate /home/avery/build/projects/averyfreeman/spec-bbq`
  Expected: All Go tests PASS and `agy plugin validate` reports `✔ Validation passed`.

- [ ] **Step 3: Commit Go test suite**
  ```bash
  git -C /home/avery/build/projects/averyfreeman/spec-bbq add cmd/spec-bbq/
  git -C /home/avery/build/projects/averyfreeman/spec-bbq commit -m "test: add comprehensive Go verification suite for manifests, skills, scripts, and MCP"
  ```

---

### Task 5: Global Registration & Antigravity/Codex Environment Switch

**Files:**
- Create: `~/.gemini/config/plugins/spec-bbq` (symlink -> `/home/avery/build/projects/averyfreeman/spec-bbq`)
- Remove: `~/.gemini/config/plugins/git-bbq`
- Remove: `~/.gemini/config/plugins/spec-kit-codex`
- Remove: `~/.gemini/config/plugins/superpowers`

**Interfaces:**
- Consumes: Validated `/home/avery/build/projects/averyfreeman/spec-bbq` repository.
- Produces: Active `spec-bbq` plugin in Antigravity with 18 skills and 1 MCP server, replacing the 3 redundant plugins.

- [ ] **Step 1: Inspect active plugins before switch**
  Run: `agy plugin list`
  Expected: Shows `git-bbq`, `spec-kit-codex`, and `superpowers` separately.

- [ ] **Step 2: Replace symlinks in `~/.gemini/config/plugins/`**
  - Remove `git-bbq`, `spec-kit-codex`, and `superpowers` from `~/.gemini/config/plugins/`.
  - Symlink `ln -s /home/avery/build/projects/averyfreeman/spec-bbq ~/.gemini/config/plugins/spec-bbq`.

- [ ] **Step 3: Validate and list active plugins**
  Run: `agy plugin validate ~/.gemini/config/plugins/spec-bbq && agy plugin list`
  Expected: `spec-bbq` passes validation with 18 skills and 1 MCP server (`spec-bbq`), with zero duplicate plugins loaded.
