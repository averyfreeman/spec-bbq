# Agent Directives (`spec-bbq`)

Project-wide conventions for coding agents working in this repository.

## Core Architecture & Vocabulary
- Canonical plugin overview and workflow reference live in [README.md](README.md) and [docs/USAGE.md](docs/USAGE.md).
- Formal feature specifications live in `specs/`.
- Curated lifecycle skills live under `skills/`; shared harness mappings live in `references/harness-mappings/`.
- `upstream-pins.json` is the source of truth for pinned upstream Spec Kit and Brownfield tags and commits. Never edit files under `upstream/` submodules directly; update pins through Governor's `latest-tag` sync or a deliberate pin refresh.
- Companion plugins: `task-runner` (`to-tickets`, `run-tasks`) and `spit-roast` (`spit-roast` single-stage blueprint pass via `references/stages/blueprint.md`).

## Toolchain & Verification Gates
- Keep the Go MCP server (`cmd/spec-bbq`) strictly read-only and preserve project-root path boundaries.
- Keep every `skills/*/SKILL.md` file under the 20 KB compaction budget.
- Always invoke Spec Kit via the project-pinned `uv run --locked --project . specify ...` command rather than a bare global `specify` binary.
- Before claiming any task complete, run and confirm zero errors:
  ```bash
  go test -v ./... && uv run --locked --project . specify --version && agy plugin validate .
  ```

## Mandatory Task, Worktree, Merge & Semver Release Workflow
All feature work, skill/MCP changes, seam updates, and bug fixes in this repository MUST follow this workflow:
1. **Plan & Ticket (`/task-runner:to-tickets`):** Slice approved work into dependency-ordered vertical-slice tasks in `specs/<NNN>-<slug>/tasks.md` (`### Task N:` blocks) and publish matching GitHub issues (`gh issue create`) in dependency order for a complete public audit trail.
2. **Isolate (Git Worktree):** Create a dedicated git worktree and branch before editing code:
   ```bash
   git worktree add .worktrees/feat-<slug> -b feat/<slug>
   ```
3. **Execute (`/task-runner:run-tasks`):** Initialize and execute the queue task-by-task inside the worktree using `task_queue.py` with TDD verification (`go test -v ./... && uv run --locked --project . specify --version && agy plugin validate .`) and atomic commits per task.
4. **Merge & Clean Up:** Once all tasks and verification gates pass, fast-forward merge the feature branch back into `main` and remove the temporary worktree and feature branch.
5. **Release Tagging (Conventional Semver):** Tag releases on `main` using annotated conventional semver (`vMAJOR.MINOR.PATCH` — `PATCH` for bugfixes/small polish, `MINOR` for new features):
   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z: <concise summary>"
   git push origin main --tags
   ```
6. **Close Audit Trail:** Close all corresponding GitHub issues referencing the merged commit and release tag.
