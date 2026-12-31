# Specification 002: Documentation Cleanup, Docstrings, README Polish, Astro Starlight Site, and `v0.9.0` Release

## Overview

Address remaining documentation tech debt across `spec-bbq`, add idiomatic Go/TypeScript/Bash docstrings with an automated documentation reference generator, polish `README.md` while preserving the maintainer's personal introduction, publish an Astro Starlight documentation site to GitHub Pages, and release `v0.9.0`.

## Functional Requirements

- **FR-1 (Tech Debt & Blueprint):**
  - Clean `skills/ask-matt/PHASE-BOUNDARIES.md` to remove XML-conversion heading artifacts (`## Root` / `### Document`) and the literal `**title: Judgment calls:**` line while preserving every fact and keeping the file under 20 KB.
  - Replace the dead relative link to `../skills/to-tickets/SKILL.md` in `docs/skill-change-metrics.md` with inline code noting its v0.8.0 move to `task-runner`.
  - Update `docs/USAGE.md` section 1.1 to include Hermes Agent and Pi Coder alongside Antigravity CLI, Codex, and Claude Code.
  - Normalize stray `+x` permissions on non-script tracked files to `0644` while keeping executable bits on scripts and leaving `upstream/` untouched.
  - Ignore `site/node_modules/`, `site/dist/`, and `site/.astro/` in `.gitignore`.
  - Create `docs/blueprints/README.md` documenting `spec-bbq` core components and boundaries.
- **FR-2 (Polyglot Docstrings & Reference Generator):**
  - Add Go doc comments across `cmd/spec-bbq/{main.go,tools.go,compatibility.go}` passing `gofmt`, `go vet`, and `go test`.
  - Add TSDoc comments to `extensions/spec-bbq-pi.ts`.
  - Add Bash header and function documentation comments (preserving shebangs and strict mode) to `skills/brainstorming/scripts/start-server.sh`, `skills/brainstorming/scripts/stop-server.sh`, and `skills/systematic-debugging/find-polluter.sh` passing `bash -n`.
  - Add zero-dependency stdlib Python script `scripts/gen_docs_reference.py` generating `site/src/content/docs/reference/skills.md` and `site/src/content/docs/reference/mcp-server.md`.
- **FR-3 (README Polish & 3-Pass STE80):**
  - Keep the maintainer's new introduction and personal story in `README.md`, fixing only minor typos and clarifying harness counts.
  - Below `Core Architecture`, remove the broken `hermes plugins validate .` command, harmonize `## Companion Plugins` with the introduction, and link to `https://averyfreeman.github.io/spec-bbq/`.
  - Run 3 STE80 (`Humanize`, 80% strictness) passes verified with `ste_check.py`.
- **FR-4 (Astro Starlight Documentation Site):**
  - Scaffold `site/` with `pnpm`, Astro (`^7.5.5`), and Starlight (`^0.43.4`), configured for `https://averyfreeman.github.io/spec-bbq` with `passthroughImageService()`.
  - Ship a splash landing page using `site/src/assets/hero.png`, guides (`getting-started`, `six-phase-lifecycle`, `bbq-shortcuts`, `companion-plugins`), architecture docs (`blueprint`, `upstream-pins`), and generated reference pages (`reference/skills.md`, `reference/mcp-server.md`).
  - Ensure zero `SKILL.md` files exist inside `site/` so plugin validation stays at exactly 17 skills.
- **FR-5 (GitHub Pages CI & `v0.9.0` Release):**
  - Add least-privilege `.github/workflows/pages.yml` building and deploying `site/dist` via GitHub Actions Pages.
  - Bump version from `0.8.3` to `0.9.0` across all manifests, Go/TS sources, docs, notices, and `changelog.md`.
  - Merge `feat/docs-site-and-pages` fast-forward into `main`, remove worktree and feature branch, tag `v0.9.0`, and push `origin main --tags`.
- **FR-6 (Pages Enablement & Issue Closure):**
  - Enable GitHub Pages (`build_type=workflow`), verify Pages workflow execution, set the repository homepage URL to `https://averyfreeman.github.io/spec-bbq/`, and close issues `#4`–`#9`.

## Acceptance Criteria

- `go test -v ./... && agy plugin validate . && pnpm --dir site build` exits `0`.
- `uv run --locked --project . specify --version` exits `0` on `main`.
- `https://averyfreeman.github.io/spec-bbq/` is configured as the repository homepage and backed by `.github/workflows/pages.yml`.
