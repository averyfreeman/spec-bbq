# Spec BBQ skill XML migration

## Format and verification

All five personal skill entry points under `$HOME/.agents/skills` had YAML front matter and a well-formed XML body. The installed Codex app server discovered all 18 converted Spec BBQ skills. I read the discovered brainstorming entry point and its visual companion from their installed paths.

Converted 45 documents: 18 skill entry points, 24 supporting documents under `skills/`, and three shared harness mappings. The rewrite used ste80-humanizer rules §4 and §20 for framing and headings, and S1, S2, S6, and S10 for sentence length, active voice, and plain words. The review compared front matter, literal blocks, and link destinations against the originals. All relative Markdown link destinations resolved.

The Go tests now parse each document’s XML body and check the expected root. Approval checks read decoded text so XML tags can surround command names without changing what the test verifies. The existing size limit and discovery metadata checks still apply. The full Go suite and Antigravity validation passed. Shell scripts, JavaScript, TypeScript, HTML assets, and agent YAML kept their native formats.

## References that target another host

| File | Reference | Behavior on this Mac |
| --- | --- | --- |
| [Architecture skill](skills/improve-codebase-architecture/SKILL.md#L40) | Windows `%TEMP%`, `%REPORT_PATH%`, and `start`. Linux `xdg-open`. | The labeled macOS branch uses `$TMPDIR` or `/tmp` and `open`. |
| [Visual companion](skills/brainstorming/visual-companion.md#L56) | Windows foreground mode, Git Bash `bash.exe`, and PowerShell. | Use the regular Bash launch, `open` for URLs, and `ps` or `lsof` for process and listener checks. |
| [Brainstorm server](skills/brainstorming/scripts/server.cjs#L295) | Windows and WSL browser launch, Linux display variables and `xdg-open`, and a WSL process-monitoring comment near line 647. | The Darwin branch uses `open`. |
| [Server launcher](skills/brainstorming/scripts/start-server.sh#L84) | MSYS, Cygwin, MinGW, Git Bash, and Windows-specific process handling. See lines 84–102 and 168–171. | Platform checks gate the Windows branches. |
| [Server shutdown](skills/brainstorming/scripts/stop-server.sh#L36) | Linux `/proc/$pid/cmdline` at lines 36–51. | Falls back to `ps` when that file is absent. |
| [Workspace script](skills/subagent-driven-development/scripts/sdd-workspace#L58) | Drive-letter paths, Git Bash, MSYS2, Cygwin, and PowerShell. See lines 58 and 104–106. | Comments describe path handling for those shells. |
| [Task brief script](skills/subagent-driven-development/scripts/task-brief#L60) | Windows path backslashes. | The comment explains why the escaping logic handles those paths. |

The scan found no `.cmd`, `.bat`, or `.ps1` script references in the skill documents, dedicated scripts, or shared harness mappings. The percent-delimited references are `%TEMP%` and the example variable `%REPORT_PATH%`. The skills and shared harness mappings contain no hard-coded Unix user-home paths.

[Historical implementation plan](PLAN.md#L9) uses `/home/avery/...` paths from a Linux checkout. Treat the paths as release history. The installed checkout lives under `/Users/avery/`.
