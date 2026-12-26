# Agent instructions

Read [README.md](./README.md) and [docs/USAGE.md](./docs/USAGE.md) before changing behavior. Skill documents live under `skills/`; shared harness mappings are in `references/harness-mappings/`.

- `upstream-pins.json` is the source of truth for pinned upstream Spec Kit and Brownfield tags and commits. Do not edit files under `upstream/` submodules directly; update pins through Governor's `latest-tag` sync or a deliberate pin refresh.
- Keep the Go MCP server read-only and preserve project-root boundaries.
- Keep skill `SKILL.md` files under the 20 KB compaction budget.

## Verification

```bash
go test ./...
uv run --locked --project . specify --version
```

Use the project-pinned `uv run --locked --project . specify ...` command rather than a global `specify` binary.
