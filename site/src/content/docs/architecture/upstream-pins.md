---
title: Upstream Pins & Submodules
description: How spec-bbq tracks, locks, and verifies upstream GitHub Spec Kit and Brownfield submodules.
---

`spec-bbq` treats upstream Spec Kit repositories as immutable Git submodules tracked by `upstream-pins.json`.

## Pin Contract (`upstream-pins.json`)

| Submodule | Upstream Repository | Pinned Ref | Commit SHA |
| :--- | :--- | :--- | :--- |
| `upstream/spec-kit-official` | `github/spec-kit` | `v1.5.1` | `76b80b5f439b7413978c2b28c752a09f92918b3e` |
| `upstream/spec-kit-brownfield` | `Quratulain-bilal/spec-kit-brownfield` | `v1.0.0` | `7479c5206a573e95890cbc252dd30806121a44bb` |

## Runtime & Test Verification

1. **Submodule SHA verification:** `spec_kit_check_environment` runs `git -C upstream/<name> rev-parse --verify HEAD^{commit}` and compares the result against `upstream-pins.json`.
2. **Cross-submodule compatibility:** `cmd/spec-bbq/compatibility.go` parses the `[project] version` in `upstream/spec-kit-official/pyproject.toml` and verifies it satisfies the `speckit_version: ">=<min>"` requirement in `upstream/spec-kit-brownfield/extension.yml`.
3. **Locked Python runner:** Root `pyproject.toml` and `uv.lock` lock the `specify` CLI to the local `upstream/spec-kit-official` checkout so `uv run --locked --project . specify ...` runs reproducibly without drifting against global installs.

## Rules for Contributors

- Never edit files inside `upstream/` submodules directly.
- Refresh pins deliberately through `plugin-governor`'s `latest-tag` sync or an explicit submodule update accompanied by `upstream-pins.json` and `uv.lock` updates.
- When working in Git worktrees, initialize submodules locally with `--reference` against the parent checkout to avoid redundant network clones.
