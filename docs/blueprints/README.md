# `spec-bbq` Core Component Blueprint

Architectural blueprint of the `spec-bbq` multi-harness engineering lifecycle plugin.

## System Overview

`spec-bbq` packages three engineering methodologies behind a single plugin layout with zero runtime overlap:

1. **Read-only Go MCP server (`cmd/spec-bbq`)** — inspects project state, verifies local prerequisites and submodule pins, and serves allowlisted upstream Spec Kit / Brownfield Markdown workflows on demand.
2. **17 Markdown lifecycle skills (`skills/*/SKILL.md`)** — gated skills under 20 KB each, organized into a 6-phase workflow routed by `ask-matt` and `bbq <shortcut>` phrases.
3. **Deterministic companion scripts (`skills/*/scripts/`, `skills/systematic-debugging/find-polluter.sh`)** — handle scratch workspace creation, single-task brief extraction, diff packaging, test pollution bisection, and visual brainstorming sessions without bloating agent context.
4. **Multi-harness connectors** — manifest and extension shims for Hermes Agent, Pi Coder (`extensions/spec-bbq-pi.ts`), OpenAI Codex CLI (`.codex-plugin/plugin.json`), Antigravity CLI/IDE (`plugin.json`), and Claude Code (`.claude-plugin/plugin.json`).
5. **Pinned upstream submodules (`upstream/`)** — untouched Git submodules tracked by `upstream-pins.json` and executed through the project-locked `uv run --locked --project . specify ...` runner.

```mermaid
flowchart TB
  User["Developer / Coding Agent"] --> Router["ask-matt Router & bbq Shortcuts"]
  Router --> Skills["17 Markdown Skills (6 Lifecycle Phases)"]
  Router --> MCP["Go MCP Server (cmd/spec-bbq, read-only)"]
  Skills --> Scripts["Companion Scripts (sdd-workspace, task-brief, review-package, visual companion)"]
  Skills --> Companion["Companion Plugins (task-runner, spit-roast)"]
  MCP --> Pins["upstream-pins.json + upstream/ Submodules"]
  Skills --> Specify["Locked Spec Kit CLI (uv run --locked --project . specify)"]
  Specify --> Pins
```

## Component Boundaries

| Component | Path | Responsibility | Safety & Invariants |
| :--- | :--- | :--- | :--- |
| **MCP Server** | `cmd/spec-bbq/{main.go,tools.go,compatibility.go}` | Exposes 4 read-only MCP tools over stdio (`spec_kit_plugin_info`, `spec_kit_check_environment`, `spec_kit_project_status`, `spec_kit_workflow_source`). | Strictly read-only; rejects relative paths, `..` traversal, and symlinks escaping root; caps workflow reads at 64 KB. |
| **Skill Corpus** | `skills/<name>/SKILL.md` + `agents/openai.yaml` | Defines the 17 curated lifecycle skills across Phases 0–6. | Every `SKILL.md` stays under 20,000 bytes, uses Markdown + YAML frontmatter, allows implicit model invocation, and gates project writes behind user approval. |
| **Harness Shims** | `plugin.json`, `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`, `package.json`, `extensions/spec-bbq-pi.ts`, `mcp.json`, `mcp_config.json` | Registers the plugin, MCP server command, and Pi `/bbq-info` command across harnesses. | All manifests share a single synchronized SemVer string; zero invasive session-start hooks exist. |
| **Companion Scripts** | `skills/subagent-driven-development/scripts/*`, `skills/executing-plans/scripts/*`, `skills/brainstorming/scripts/*`, `skills/systematic-debugging/find-polluter.sh` | Isolates per-task briefs, review diffs, progress logs, polluter bisection, and local browser wireframes under `.bbq/`. | Scripts operate within repository boundaries and keep scratch state out of Git history via `.gitignore`. |
| **Upstream Submodules** | `upstream/spec-kit-official`, `upstream/spec-kit-brownfield`, `upstream-pins.json`, `pyproject.toml`, `uv.lock` | Supplies pinned GitHub Spec Kit workflows and Brownfield adoption commands. | Never edited in place; refreshed through `upstream-pins.json` and checked by `spec_kit_check_environment` + `go test`. |
| **Docs & Reference Site** | `docs/`, `scripts/gen_docs_reference.py`, `site/` | Publishes Astro Starlight documentation and generated skill/MCP references to GitHub Pages. | Zero `SKILL.md` files inside `site/` so plugin discovery always counts exactly 17 skills. |

## Companion Ecosystem Handoffs

- **`task-runner`** (`to-tickets`, `run-tasks`): receives approved specifications from `spec-driven-development`, slices them into `PLAN.md` (`### Task N:`) or GitHub Issues, and runs tasks sequentially via `.task-runner/queue.json`.
- **`spit-roast`** (`spit-roast:spit-roast`): optionally invoked after clarify and before plan for its single-stage blueprint pass (`references/stages/blueprint.md`), or end-to-end for docstrings, Starlight docs, and demos.
- **`plugin-governor`**: installs, synchronizes, verifies, and updates `spec-bbq`, `task-runner`, and `spit-roast` across all supported harnesses.
