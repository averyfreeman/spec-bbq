# `spec-bbq` - Unified Developer Lifecycle Plugin

![Spec BBQ hero](assets/hero.png)

**`spec-bbq`** (`v0.8.3`) is a unified, multi-harness software engineering plugin maintained by **Avery Freeman**. Browse the full guides, architecture blueprint, and generated skill/MCP reference on the [Spec BBQ Documentation Site](https://averyfreeman.github.io/spec-bbq/).

I loved using this plugin so much after I made it, I made sure to port it to every platform I use. Right now, the same plugin connects to four CLI platforms and two desktop counterparts:

- **Hermes Agent**
- **Pi Coder (`pi extension`)**
- **OpenAI Codex CLI (`codex`)**
- **ChatGPT Desktop**
- **Antigravity CLI (`agy`)**
- **Antigravity IDE**

`spec-bbq` drives **GitHub's Spec Kit** _Unified Engineering Lifecycle framework_. It loads Spec Kit and the **Spec Kit Brownfield Codebase Adoption** extension as standalone, untouched submodules. On top of those submodules, it ships a curated set of scoped skills from Matt Pocock's engineering suite (_famous for "grill me"_) and Superpowers' TDD and systematic-debugging tools. Each skill earned its spot through efficacy testing, with overlapping skills pruned out. The MCP server runs in Go, and every skill stays gated so it does not pollute context until you invoke the plugin. Together, these four tools form a focused, best-practices workflow you really have to try to appreciate.

`spec-bbq` hands work off cleanly to my other two multi-platform plugins:

- [`task-runner`](https://github.com/averyfreeman/task-runner) takes the `/spec-bbq:spec-driven-development` codebase architecture and slices it into tickets with Matt Pocock's `to-tickets` skill. It writes a detailed Markdown `PLAN.md` task sheet (like a built-in `/plan` feature, only longer and more complete) or published GitHub Issues. You can run tasks in isolated git worktrees, split them onto feature branches, or merge them straight back to `main` with or without a PR. Then `run-tasks` works through long task queues in exact order without manual intervention.
- [`spit-roast`](https://github.com/averyfreeman/spit-roast) writes integrated source docstrings, publishes a GitHub Pages site connected to your repo, and records terminal sessions, screenshots, screen recordings, or live browser demos. It accepts handoffs from `/spec-bbq:spec-driven-development`, runs through `ask-matt` when you ask for a `spit-roast` stage, and also works standalone.

Use `governor` to manage all three plugins across all four plugin architectures. _I definitely suggest trying them all at the same time:_

- [`plugin-governor`](https://github.com/averyfreeman/plugin-governor) downloads, installs, updates, and self-updates the entire ecosystem so managing plugins individually is not a chore.

## Supported Harnesses

| Priority | Harness | Installation |
| :--- | :--- | :--- |
| **1** | **Hermes Agent** | Symlink `~/.hermes/plugins/spec-bbq -> $HOME/.agents/plugins/spec-bbq` and run `hermes plugins enable spec-bbq` |
| **2** | **Pi Coder (`pi`)** | `pi install $HOME/.agents/plugins/spec-bbq` (loads 17 Markdown skills + `/bbq-info` extension shim) and `pi mcp add spec-bbq --cwd "$HOME/.agents/plugins/spec-bbq" -- go run "$HOME/.agents/plugins/spec-bbq/cmd/spec-bbq" --plugin-root "$HOME/.agents/plugins/spec-bbq"` |
| **3** | **Codex CLI (`codex`)** | Register with [Governor](https://github.com/averyfreeman/plugin-governor) or `codex plugin marketplace add` |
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

- **`task-runner:to-tickets`** writes `PLAN.md` with `### Task N:` blocks. **`task-runner:run-tasks`** queues and executes those tasks one at a time in the current checkout.
- **`spit-roast:spit-roast`** runs an optional single-stage blueprint pass from `references/stages/blueprint.md` to write `docs/blueprints/README.md`. `spec-bbq:spec-driven-development` offers that stage after clarify and before plan.
- **`using-git-worktrees`** runs only when you ask for branch plus PR isolation or parallel work. Normal plan execution and commits to `main` stay in the current checkout.

## Documentation & Quick Start

Read the full documentation on the live [Spec BBQ Starlight Site](https://averyfreeman.github.io/spec-bbq/). For an offline reference, open [`docs/USAGE.md`](docs/USAGE.md) for MCP tools, all 17 skills, companion scripts, workflows, pipelines, and shortcuts.

Clone the tagged release with both required upstream submodules:

```bash
git clone --recurse-submodules --branch v0.8.3 https://github.com/averyfreeman/spec-bbq.git
```

Shortcuts: `bbq discover`, `bbq ideate`, `bbq ship`, `bbq revise`, `bbq fix`, `bbq adopt`, `bbq extend`, `bbq deepen`, `bbq review`.

## Verification & Testing

```bash
go test -v ./...
uv run --locked --project . specify --version
agy plugin validate .
```

## License & Attribution

Released under the [MIT License](LICENSE), copyright (c) 2026 Avery Freeman.
All upstream projects and submodules (`Git BBQ`, `github/spec-kit`, `spec-kit-brownfield`, `mattpocock/skills`, `obra/superpowers`) use the MIT License. See [`NOTICE`](NOTICE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for full notices.
