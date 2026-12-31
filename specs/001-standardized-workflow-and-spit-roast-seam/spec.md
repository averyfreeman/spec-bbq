# Specification 001: Standardized Workflow Directives & `spit-roast` v0.4.0 Blueprint Seam (`v0.8.3`)

## Overview

Standardize `spec-bbq`'s `AGENTS.md` and `.gitignore` on the fleet-wide spec/worktree/task-runner/semver workflow, and update all five `spec-bbq` companion references to align with `spit-roast` `v0.4.0`, which gated `blueprint` under `references/stages/blueprint.md` and exposed `spit-roast:spit-roast` as its flagship single-stage/end-to-end entrypoint.

## Functional Requirements

- **FR-1 (`AGENTS.md` & `.gitignore`):** Standardize `AGENTS.md` with Core Architecture, Toolchain & Verification Gates, and the 6-step release workflow while preserving `upstream-pins.json`, read-only Go MCP, 20 KB SKILL.md budget, and `uv run --locked` constraints; ignore `.task-runner/`.
- **FR-2 (`spit-roast` Companion Seam):** Replace all stale `spit-roast:blueprint` references across `skills/spec-driven-development/SKILL.md`, `skills/ask-matt/SKILL.md`, `README.md`, `docs/USAGE.md`, and `extensions/spec-bbq-pi.ts` with `spit-roast:spit-roast` (invoking its optional single-stage blueprint pass via `references/stages/blueprint.md`).
- **FR-3 (Version Parity `v0.8.3`):** Bump version cleanly from `0.8.2` to `0.8.3` across all manifests, `cmd/spec-bbq/main.go`, `extensions/spec-bbq-pi.ts`, `README.md`, `docs/USAGE.md`, `THIRD_PARTY_NOTICES.md`, and `changelog.md`.

## Acceptance Criteria

- Zero stale `spit-roast:blueprint` references remain in active `spec-bbq` skills, docs, or extensions.
- `go test -v ./... && uv run --locked --project . specify --version && agy plugin validate .` exits `0`.
