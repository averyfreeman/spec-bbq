# `spec-bbq` - Unified Developer Lifecycle Plugin

![Spec BBQ hero](assets/hero.png)

**`spec-bbq`** (`v0.8.3`) is a unified, multi-harness software engineering plugin maintained by **Avery Freeman** for **Hermes Agent**, **Pi Coder (`pi`)**, **OpenAI Codex CLI (`codex`)**, and **Antigravity CLI (`agy`) / Antigravity IDE**. It combines Spec Kit formal specs, Matt Pocock architecture records, and Superpowers TDD and debugging discipline. Ticket slicing and queued execution live in the companion [`task-runner`](https://github.com/averyfreeman/task-runner) plugin.

## Supported Harnesses

| Priority | Harness | Installation |
| :--- | :--- | :--- |
| **1** | **Hermes Agent** | Symlink `~/.hermes/plugins/spec-bbq -> $HOME/.agents/plugins/spec-bbq` and run `hermes plugins enable spec-bbq` |
| **2** | **Pi Coder (`pi`)** | `pi install $HOME/.agents/plugins/spec-bbq` (loads 17 Markdown skills + `/bbq-info` extension shim) and `pi mcp add spec-bbq --cwd "$HOME/.agents/plugins/spec-bbq" -- go run "$HOME/.agents/plugins/spec-bbq/cmd/spec-bbq" --plugin-root "$HOME/.agents/plugins/spec-bbq"` |
| **3** | **Codex CLI (`codex`)** | Register via [Governor](https://github.com/averyfreeman/plugin-governor) or `codex plugin marketplace add` |
| **4** | **Antigravity CLI (`agy`) & IDE** | Symlink `~/.gemini/config/plugins/spec-bbq -> $HOME/.agents/plugins/spec-bbq` and run `agy plugin enable spec-bbq` |

## Core Architecture

1. **Read-Only Go MCP Server (`cmd/spec-bbq`)**:
   - `spec_kit_project_status`: inspects `.git`, `.specify/`, constitution, skills, and `specs/` presence safely.
   - `spec_kit_check_environment`: verifies `go`, `uv`, `git`, locked Python Spec Kit runner, and upstream submodule pins.
   - `spec_kit_workflow_source`: delivers pinned upstream Spec Kit and Brownfield workflow definitions without arbitrary path reads.
   - `spec_kit_plugin_info`: reports plugin version, compatibility, and initialization command shapes.
2. **17 Curated Markdown Skills (< 20 KB each)**: each `SKILL.md` uses YAML frontmatter for discovery and a Markdown body for instructions.
3. **Modular Companion Tooling**:
   - `task-brief` and `review-package`: isolate single task briefs and git diffs into `.bbq/sdd/` files so subagents do not inherit full-plan context bloat.
   - `find-polluter.sh`: bisects test suites to isolate global state pollution.
   - Visual Brainstorming Companion (`server.cjs`): renders live HTML wireframes during design ideation.

## The 6-Phase Developer Lifecycle

| Phase | Skills | Purpose |
| :--- | :--- | :--- |
| **0. Router** | `ask-matt` | Central workflow router across all phases |
| **1. Discovery & Orientation** | `brownfield-adoption`, `domain-modeling`, `codebase-design`, `improve-codebase-architecture` | Read-only legacy scanning, `GLOSSARY.md`, ADRs, and deep-module analysis |
| **2. Ideation & Stress-Testing** | `brainstorming`, `prototype`, `grilling` | Divergent exploration, visual wireframing, disposable spikes, and design interviews |
| **3. Specification & Slicing** | `spec-driven-development` (with `spit-roast:spit-roast` blueprint stage optional), `task-runner:to-tickets` | Formal `.specify/` specifications, optional `docs/blueprints/README.md`, and dependency-aware PLAN.md task slices |
| **4. TDD Execution & Debugging** | `test-driven-development`, `systematic-debugging`, `subagent-driven-development`, `executing-plans`, optional `using-git-worktrees` | Current-checkout execution by default, strict Red-Green-Refactor TDD, 4-phase debugging, and optional branch/PR worktree isolation |
| **5. Verification & Review** | `verification-before-completion`, `code-review` | Fresh command verification and parallel dual-axis (Standards + Spec) code review |
| **6. Integration & Delivery** | `finishing-a-development-branch` | Branch merge/rebase, optional worktree cleanup, and structured PR generation with verification evidence |

## Companion Plugins

- **`task-runner:to-tickets`** writes `PLAN.md` with `### Task N:` blocks; **`task-runner:run-tasks`** queues and runs those tasks one at a time in the current checkout.
- **`spit-roast:spit-roast`** (single-stage blueprint pass via `references/stages/blueprint.md`) optionally writes `docs/blueprints/README.md`; `spec-bbq:spec-driven-development` offers it after clarify and before plan.
- **`using-git-worktrees`** is used only when the user asks for branch plus PR isolation or parallel work. Normal plan execution and commits to main stay in the current checkout.

## Quick Start & Usage Guide

Clone the tagged release with both required upstream submodules.

```bash
git clone --recurse-submodules --branch v0.8.3 https://github.com/averyfreeman/spec-bbq.git
```

See [`docs/USAGE.md`](docs/USAGE.md) for the complete reference covering MCP tools, all 17 skills, companion scripts, workflows, pipelines, and shortcuts.

Shortcuts: `bbq discover`, `bbq ideate`, `bbq ship`, `bbq revise`, `bbq fix`, `bbq adopt`, `bbq extend`, `bbq deepen`, `bbq review`.

## Verification & Testing

```bash
go test -v ./...
uv run --locked --project . specify --version
hermes plugins validate .
agy plugin validate .
```

## License & Attribution

Released under the [MIT License](LICENSE), copyright (c) 2026 Avery Freeman.
All upstream projects and submodules (`Git BBQ`, `github/spec-kit`, `spec-kit-brownfield`, `mattpocock/skills`, `obra/superpowers`) are MIT-licensed; see [`NOTICE`](NOTICE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
