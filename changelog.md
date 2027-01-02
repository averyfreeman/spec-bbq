# `spec-bbq` Changelog

## v0.9.1

- Replace opaque dark background in `assets/logo.svg` and `site/src/assets/logo.svg` with a transparent kettle-grill SVG tuned for both light and dark modes.
- Generate multi-platform favicon bundle (`favicon.svg`, `favicon.ico`, `favicon-96x96.png`, `apple-touch-icon.png`, `manifest.json`, and PWA icons) via `@denkwerk/favicon-generator` and wire head links in `site/astro.config.mjs`.

## v0.9.0

- Publish an Astro Starlight documentation site under `site/` with splash landing page, lifecycle guides, BBQ shortcut catalog, component blueprint, upstream pins reference, and GitHub Pages workflow (`.github/workflows/pages.yml`).
- Add a zero-dependency Python reference generator (`scripts/gen_docs_reference.py`) that builds `site/src/content/docs/reference/skills.md` and `site/src/content/docs/reference/mcp-server.md` from skill frontmatter and `cmd/spec-bbq` sources.
- Add Go doc comments across `cmd/spec-bbq/{main.go,tools.go,compatibility.go}`, TSDoc comments in `extensions/spec-bbq-pi.ts`, and Bash documentation comments in `start-server.sh`, `stop-server.sh`, and `find-polluter.sh`.
- Refresh `README.md` with the maintainer's platform overview, live Starlight site links, cleaned verification commands, and 3-pass STE80 prose tightening.
- Clean documentation tech debt: normalize `skills/ask-matt/PHASE-BOUNDARIES.md` headings, fix the historical `to-tickets` link in `docs/skill-change-metrics.md`, list Hermes Agent and Pi Coder in `docs/USAGE.md`, add `docs/blueprints/README.md`, and ignore Starlight build outputs in `.gitignore`.

## v0.8.3

- Update companion blueprint handoff references from `spit-roast:blueprint` to `spit-roast:spit-roast` (single-stage blueprint pass via `references/stages/blueprint.md`) for `spit-roast` `v0.4.0`.
- Standardize `AGENTS.md` with fleet-wide spec, worktree, `/task-runner:run-tasks`, and semver release workflow directives; add `.task-runner/` to `.gitignore` and `specs/001-standardized-workflow-and-spit-roast-seam/`.

## v0.8.2

- Report the manifest version (`0.8.2`) from the MCP server instead of the stale `0.5.0` value.
- Make Go tests derive plugin and upstream pin versions from `plugin.json` and `upstream-pins.json` so latest-tag refreshes do not require literal test edits.
- Refresh current-state docs for the pinned submodule tags, optional worktree usage, and historical v0.6.1 metrics; add `AGENTS.md`.

## v0.8.1

- Pin official Spec Kit to `v1.5.1` (`76b80b5f`).
- Refresh locked CLI metadata for the `1.5.1` release.

## v0.8.0

- Move `to-tickets` to the companion `task-runner` plugin and hand off execution to `task-runner:run-tasks`.
- Convert all 17 skill documents and companion references from XML to Markdown with YAML frontmatter.
- Make Git worktrees optional in `executing-plans`, `subagent-driven-development`, and `using-git-worktrees`; the current checkout is the default.
- Add an optional `spit-roast:blueprint` handoff that writes `docs/blueprints/README.md` after clarify and before plan.
- Update manifests, extension status text, README, and docs for 17 skills and `v0.8.0`.

## v0.6.1

- Replace verbose XHTML-style XML tags (`<strong>`, inline `<code>`, HTML `<table>`/`<thead>`/`<tbody>`/`<tr>`/`<td align="left">`, `<divider/>`) across all 45 skill and harness-mapping documents with compact semantic XML and full STE-80 prose tightening:
  - Reduces total corpus size from `295,197 B` (`v0.6.0`) to `220,943 B` (`-26,882 B` / `-10.8%` and `-2,188` lines / `-43.1%` vs. `v0.5.2`; `-74,254 B` / `-25.2%` vs. `v0.6.0`).
  - Preserves all portable cross-platform macOS/Linux/Windows instructions, MCP tool names, script paths, and approval guardrails; restores the `v0.5.2` RED `<Good>`/`<Bad>` TypeScript example in `skills/test-driven-development/SKILL.md`.
- Organize non-essential root Markdown documentation (`PLAN.md`, `USAGE.md`, `skill-change-metrics.md`, `skill-xml-migration-report.md`) into [`docs/`](docs/) and refresh [`docs/skill-change-metrics.md`](docs/skill-change-metrics.md).

## v0.6.0

- Convert skill documents and shared harness mappings to XML while preserving skill discovery metadata.
- Label host-specific instructions and document macOS browser and process alternatives.
- Validate XML skill bodies and record size and portability metrics.

## v0.5.2

- Pin official Spec Kit to `1.5.1.dev0` and retain Brownfield Bootstrap `v1.0.0`.
- Refresh the locked Specify CLI runner and document recursive checkout.

## v0.5.0 — Phase 2: Usage Guide, Chained Pipelines, Slash-Free Shortcuts & Cross-Skill Alignment (2026-11-12)

### 1. Comprehensive `USAGE.md` & `README.md` Documentation
- Authored [`docs/USAGE.md`](docs/USAGE.md) covering:
  - **General Usage & Resource Catalog**: Complete reference tables for all **4 Go MCP tools** (`spec_kit_project_status`, `spec_kit_check_environment`, `spec_kit_workflow_source`, `spec_kit_plugin_info`), all **18 consolidated skills** across the 6-phase lifecycle, and all **8 companion scripts** (`sdd-repo`, `sdd-workspace`, `task-brief`, `review-package`, `task-start`, `task-done`, `find-polluter.sh`, `start-server.sh` / `stop-server.sh`).
  - **8 Common Development Workflows**: Step-by-step runbooks for:
    1. *"Brainstorm what I should do"* (`bbq discover`)
    2. *"Brainstorm a new idea"* (`bbq ideate <idea>`)
    3. *"Complete lifecycle: From undeveloped idea to published release"* (`bbq ship <idea>`)
    4. *"Revise codebase (ambiguous / multi-focus diagnostic triage)"* (`bbq revise`)
    5. *"Revise existing codebase: functional quality"* (`bbq fix <symptom>`)
    6. *"Revise existing codebase: feature completeness"* (`bbq adopt [feature]`)
    7. *"Revise existing codebase: extend with new feature(s)"* (`bbq extend <feature>`)
    8. *"Revise existing codebase: architectural deepening"* (`bbq deepen [scope]`)
  - **6 Chained Pipelines**: End-to-end architecture and sequence diagrams illustrating how on-disk artifacts (`.specify/`, `GLOSSARY.md`, `docs/adr/`, `PLAN.md`, `.bbq/sdd/<plan>/progress.md`, `task-N-brief.md`, `review-<base>..<head>.diff`) connect MCP tools, skills, and scripts without conversational memory loss.
  - **9 Slash-Free `bbq` Pipeline Shortcuts & Shell Function**: Single-phrase triggers routed by `ask-matt` (`bbq discover`, `bbq ideate`, `bbq ship`, `bbq revise`, `bbq fix`, `bbq adopt`, `bbq extend`, `bbq deepen`, `bbq review`) plus an optional `bbq()` shell wrapper for `agy`, `codex`, and `claude`.

### 2. Cross-Codebase Audit Fixes (Eliminating `/forward-slash` Bottlenecks)
- **Unblocked Implicit Model Invocation Across All 18 Skills**:
  - Removed `disable-model-invocation: true` from `skills/to-tickets/SKILL.md` and `skills/improve-codebase-architecture/SKILL.md` so the agent can chain into them automatically without forcing the human to type `/to-tickets` or `/improve-codebase-architecture`.
  - Removed `policy.allow_implicit_invocation: false` from `ask-matt`, `to-tickets`, and `improve-codebase-architecture` `agents/openai.yaml` files.
  - Added complete `agents/openai.yaml` UI and implicit-invocation metadata for all 10 skills ported from Spec Kit and Superpowers (`brainstorming`, `brownfield-adoption`, `executing-plans`, `finishing-a-development-branch`, `spec-driven-development`, `subagent-driven-development`, `systematic-debugging`, `test-driven-development`, `using-git-worktrees`, `verification-before-completion`).
- **Dual-Mode `to-tickets` Output Contract (Bridging Planning → SDD Execution)**:
  - Upgraded [`skills/to-tickets/SKILL.md`](skills/to-tickets/SKILL.md) to support **Mode A (In-Repo Execution Plan `PLAN.md` with `### Task N:` headings)** directly consumed by `scripts/task-brief`, `scripts/task-start`, `subagent-driven-development`, and `executing-plans`, as well as **Mode B (External Issue Tracker / `.scratch/<feature>/issues/`)**.
  - Removed stale references to the pruned `/setup-matt-pocock-skills` skill.
- **Repaired Stale Upstream Skill & Scratch-Path References**:
  - Updated `skills/brainstorming/SKILL.md` to hand off to `spec-driven-development` and `to-tickets` (replacing `superpowers:writing-plans`) and write design docs to `docs/specs/` (replacing `docs/superpowers/specs/`).
  - Updated `skills/brainstorming/visual-companion.md`, `scripts/start-server.sh`, and `scripts/stop-server.sh` to persist sessions under `.bbq/brainstorm/` instead of `.superpowers/brainstorm/`.
  - Updated `skills/executing-plans/SKILL.md` and `skills/subagent-driven-development/references/final-review.md` to reference `../../references/harness-mappings/` and `code-review` (`SKILL.md`) instead of pruned `using-superpowers` and `requesting-code-review`, and standardized all `.superpowers/sdd/` documentation references to `.bbq/sdd/`.
- **Extended Go Verification Suite (`cmd/spec-bbq/plugin_test.go`)**:
  - Added `TestNoDisabledModelInvocationAndOpenAIYAML`, `TestNoStaleOrBrokenSkillCrossReferences`, and `TestUsageDocumentation` (13 total automated Go tests passing alongside `agy plugin validate`).

---

## v0.5.0 — Phase 1: Initial Unified Plugin Implementation (2026-11-12)

### What Was Built & Verified
1. **Multi-Harness Plugin & Assets (`spec-bbq v0.5.0`)**:
   - `plugin.json`: Dual Agent Plugins 1.0.0 + Antigravity native manifest (validates with 0 errors and 0 warnings).
   - `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`, and `.agents/plugins/marketplace.json`.
   - `mcp.json` and `mcp_config.json` declaring the `spec-bbq` stdio Go MCP server.
   - `assets/logo.png` and `assets/logo.svg`.
2. **Go MCP Server & Locked Spec Kit Runtime (`cmd/spec-bbq`)**:
   - `cmd/spec-bbq/main.go`, `cmd/spec-bbq/tools.go`, and `cmd/spec-bbq/compatibility.go` exposing the 4 read-only MCP tools (`spec_kit_plugin_info`, `spec_kit_check_environment`, `spec_kit_project_status`, `spec_kit_workflow_source`).
   - Pinned git submodules at `upstream/spec-kit-official` (`v1.3.2`) and `upstream/spec-kit-brownfield` (`v1.0.0`), paired with `pyproject.toml` and `uv.lock` for the `specify-cli` wrapper.
3. **18 Consolidated Skills & Modular Companion Scripts**:
   - **Router**: `ask-matt` (updated to route through the 6-phase `spec-bbq` lifecycle).
   - **Discovery & Architecture**: `brownfield-adoption`, `domain-modeling`, `codebase-design`, `improve-codebase-architecture`.
   - **Ideation & Spec**: `brainstorming` (with visual companion server), `prototype`, `grilling` (absorbing `grill-me` and `grill-with-docs`), `spec-driven-development`, `to-tickets`.
   - **Execution, TDD, & Debugging**: `using-git-worktrees`, `test-driven-development`, `systematic-debugging` (with `skills/systematic-debugging/find-polluter.sh`), `subagent-driven-development` (with `task-brief`, `review-package`, and `sdd-workspace` configured for `.bbq/sdd/`), `executing-plans`.
   - **Verification, Review, & Delivery**: `verification-before-completion`, `code-review` (dual-axis Standards + Spec review plus feedback evaluation), `finishing-a-development-branch` (with structured PR evidence template).
   - **Harness Tool Mappings**: `references/harness-mappings/`.
4. **Pure-Go Verification Test Suite**:
   - `cmd/spec-bbq/plugin_test.go` & `cmd/spec-bbq/tools_test.go`: Automated Go tests verifying manifests, PNG headers, the 18-skill inventory, `< 20 KB` compaction budgets, absence of pruned/hijacker skills, SDD script execution (`sdd-workspace`, `task-brief`, `review-package`), stdio MCP round-trips, and `agy plugin validate`.
5. **Global Environment Switch**:
   - Replaced the separate `git-bbq`, `spec-kit-codex`, and `superpowers` symlinks in `~/.gemini/config/plugins/` with a single symlink to `~/.gemini/config/plugins/spec-bbq`.
   - `agy plugin list` reports `spec-bbq (enabled, 0.5.0) — Components: 18 skills, 1 MCP server`.
