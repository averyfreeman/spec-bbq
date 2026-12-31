---
title: Getting Started
description: Install spec-bbq with its pinned upstream submodules across Hermes Agent, Pi Coder, Codex CLI, and Antigravity.
---

`spec-bbq` ships its upstream Spec Kit dependencies as pinned Git submodules and runs the `specify` CLI through a locked `uv` environment.

## Prerequisites

- **Go** (`go` on `PATH` for the read-only MCP server under `cmd/spec-bbq`)
- **uv** (`uv` on `PATH` for the locked Python `specify` runner)
- **Git** (with submodule support)

## Clone with Submodules

Clone the tagged release recursively so both `upstream/spec-kit-official` and `upstream/spec-kit-brownfield` are checked out at their pinned commits:

```bash
git clone --recurse-submodules --branch v0.9.0 https://github.com/averyfreeman/spec-bbq.git
```

Or manage the full plugin fleet (`spec-bbq`, `task-runner`, `spit-roast`) automatically with [`plugin-governor`](https://github.com/averyfreeman/plugin-governor).

## Harness Installation

| Priority | Harness | Installation |
| :--- | :--- | :--- |
| **1** | **Hermes Agent** | Symlink `~/.hermes/plugins/spec-bbq -> $HOME/.agents/plugins/spec-bbq` and run `hermes plugins enable spec-bbq` |
| **2** | **Pi Coder (`pi`)** | `pi install $HOME/.agents/plugins/spec-bbq` and `pi mcp add spec-bbq --cwd "$HOME/.agents/plugins/spec-bbq" -- go run "$HOME/.agents/plugins/spec-bbq/cmd/spec-bbq" --plugin-root "$HOME/.agents/plugins/spec-bbq"` |
| **3** | **Codex CLI (`codex`)** | Register with [Governor](https://github.com/averyfreeman/plugin-governor) or `codex plugin marketplace add` |
| **4** | **Antigravity CLI (`agy`) & IDE** | Symlink `~/.gemini/config/plugins/spec-bbq -> $HOME/.agents/plugins/spec-bbq` and run `agy plugin enable spec-bbq` |

## Verify Your Setup

Run the verification gate from the `spec-bbq` directory:

```bash
go test -v ./...
uv run --locked --project . specify --version
agy plugin validate .
```

Always invoke Spec Kit through the project-locked command (`uv run --locked --project "<plugin-root>" specify ...`) instead of a bare global `specify` binary so global `uv tool` installs never shadow the pinned submodule.
