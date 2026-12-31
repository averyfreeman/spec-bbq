---
title: Component Blueprint
description: Core architectural boundaries, safety invariants, and runtime data flow of spec-bbq.
---

`spec-bbq` is structured as five tightly scoped components with strict read-only boundaries and zero overlapping skill triggers.

## Component Map

| Component | Path | Responsibility | Invariants |
| :--- | :--- | :--- | :--- |
| **Go MCP Server** | `cmd/spec-bbq/` | Serves 4 read-only MCP tools over stdio (`plugin_info`, `check_environment`, `project_status`, `workflow_source`). | Rejects relative paths, `..` traversal, and escaping symlinks; caps workflow reads at 64 KB. |
| **Skill Corpus** | `skills/*/SKILL.md` | 17 Markdown lifecycle skills across Phases 0–6 plus `agents/openai.yaml` discovery metadata. | Every `SKILL.md` is strictly `< 20,000` bytes and allows implicit model routing. |
| **Harness Shims** | `plugin.json`, `.codex-plugin/`, `.claude-plugin/`, `package.json`, `extensions/spec-bbq-pi.ts`, `mcp.json`, `mcp_config.json` | Registers the plugin, MCP binary, and Pi `/bbq-info` command across harnesses. | All manifests share one SemVer string; zero invasive session-start hooks exist. |
| **Companion Scripts** | `skills/*/scripts/`, `skills/systematic-debugging/find-polluter.sh` | Extracts task briefs, review diffs, polluter bisection runs, and local visual mockups under `.bbq/`. | Scratch state stays ignored via `.gitignore` and never leaks into commits. |
| **Upstream Submodules** | `upstream/spec-kit-official`, `upstream/spec-kit-brownfield`, `upstream-pins.json`, `pyproject.toml`, `uv.lock` | Provides pinned GitHub Spec Kit workflows and locked `specify` CLI execution. | Submodules are never edited in place; exact commit SHAs are checked at runtime and in `go test`. |

## Security & Isolation Boundaries

1. **Read-only MCP surface:** Every tool declares `readOnlyHint: true`, `destructiveHint: false`, and `openWorldHint: false`.
2. **Symlink-safe path resolution:** `resolveInside()` walks each path segment and verifies that symlink targets stay within the approved plugin root or project root.
3. **Static workflow allowlist:** `spec_kit_workflow_source` only reads the 13 allowlisted upstream Markdown files mapped in `cmd/spec-bbq/tools.go`.
4. **Approval-gated mutations:** Skill bodies require explicit user approval before running `specify init` or modifying repository files.

See [`docs/blueprints/README.md`](https://github.com/averyfreeman/spec-bbq/blob/main/docs/blueprints/README.md) in the repository for the source blueprint document.
