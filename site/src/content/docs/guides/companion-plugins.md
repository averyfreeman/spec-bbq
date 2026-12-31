---
title: Companion Plugins
description: How spec-bbq hands off work to task-runner, spit-roast, and plugin-governor.
---

`spec-bbq` focuses on specification, architecture, TDD execution, and verification. Two companion plugins handle ticket queues and documentation publishing, while a third manages installation and updates across every harness.

## `task-runner` (Ticket Slicing & Sequential Queues)

Repository: [averyfreeman/task-runner](https://github.com/averyfreeman/task-runner)

- **`task-runner:to-tickets`** converts an approved design doc or Spec Kit specification into dependency-ordered vertical slices in `PLAN.md` (`### Task N:` blocks) or published GitHub Issues.
- **`task-runner:run-tasks`** executes the queue one task at a time via `.task-runner/queue.json` with crash recovery, evidence logging, and retry support.
- Current checkout is the default; `using-git-worktrees` is invoked only when you want branch-plus-PR isolation or parallel work.

## `spit-roast` (Blueprints, Docstrings & Documentation Sites)

Repository: [averyfreeman/spit-roast](https://github.com/averyfreeman/spit-roast)

- **`spit-roast:spit-roast`** provides an optional single-stage blueprint pass (`references/stages/blueprint.md`) that writes `docs/blueprints/README.md`. `spec-bbq:spec-driven-development` offers this pass after clarify and before plan.
- End-to-end, `spit-roast` adds idiomatic docstrings across languages, builds an Astro Starlight GitHub Pages site, and captures deterministic terminal or browser demos.
- Works standalone or through `ask-matt` handoffs.

## `plugin-governor` (Fleet Management)

Repository: [averyfreeman/plugin-governor](https://github.com/averyfreeman/plugin-governor)

- Downloads, installs, links, verifies, and self-updates `spec-bbq`, `task-runner`, and `spit-roast` across Hermes Agent, Pi Coder, OpenAI Codex CLI, and Antigravity.
- Refreshes `upstream-pins.json` tags and verifies locked environments with isolated `PYTHONPATH` handling.
