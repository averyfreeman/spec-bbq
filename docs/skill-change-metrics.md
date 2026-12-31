# Spec BBQ v0.6.1 skill change metrics

> **Historical snapshot:** These metrics describe the v0.6.1 corpus. The current plugin ships 17 skills (`to-tickets` moved to `task-runner` in v0.8.0) and Markdown skill documents (converted in v0.8.0); do not read the 18-skill / XML counts below as current state.

Baseline is the published `v0.5.2` tag (original Markdown), compared alongside `v0.6.0` (initial XHTML-style XML) and `v0.6.1` (compact semantic XML + STE-80). Scope includes `skills/` and `references/harness-mappings/`. Line counts come from Git (`git diff --numstat v0.5.2`). Sizes are UTF-8 bytes on disk.

## Totals

- 3 shared harness mappings changed.
- 24 skill support documents changed.
- 18 skill entry points changed.
- 45 files changed vs `v0.5.2`, with 2,155 lines added and 4,343 removed (net -2,188 lines).
- Total bytes: `247,825` (`v0.5.2`) → `295,197` (`v0.6.0`, `+47,372` B / `+19.1%`) → **`220,943` (`v0.6.1`, `-26,882` B / `-10.8%` vs `v0.5.2`; `-74,254` B / `-25.2%` vs `v0.6.0`)**.
- Zero HTML-style tags (`<strong>`, `<code>`, `<table>`, `<thead>`, `<tbody>`, `<tr>`, `<td>`, `<th>`, `<divider/>`) remain across all 45 files.
- Cross-platform macOS, Linux, and Windows blocks remain intact and portable.
- Largest entry point is 15,570 bytes (`skills/subagent-driven-development/SKILL.md`). All 18 entry points fit comfortably under the 20,000-byte limit.

## Per-file changes

| File | Lines added | Lines removed | `v0.5.2` bytes | `v0.6.0` bytes | `v0.6.1` bytes | Delta vs `v0.5.2` |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [references/harness-mappings/antigravity-tools.md](../references/harness-mappings/antigravity-tools.md) | 14 | 23 | 1495 | 1984 | 1390 | -105 |
| [references/harness-mappings/claude-code-tools.md](../references/harness-mappings/claude-code-tools.md) | 11 | 29 | 1469 | 1614 | 1451 | -18 |
| [references/harness-mappings/codex-tools.md](../references/harness-mappings/codex-tools.md) | 46 | 103 | 4762 | 5582 | 4583 | -179 |
| [skills/ask-matt/PHASE-BOUNDARIES.md](../skills/ask-matt/PHASE-BOUNDARIES.md) | 41 | 55 | 4247 | 5094 | 3563 | -684 |
| [skills/ask-matt/SKILL.md](../skills/ask-matt/SKILL.md) | 72 | 87 | 9291 | 14146 | 8752 | -539 |
| [skills/brainstorming/SKILL.md](../skills/brainstorming/SKILL.md) | 101 | 313 | 15275 | 17058 | 13060 | -2215 |
| [skills/brainstorming/builder-check-prompt.md](../skills/brainstorming/builder-check-prompt.md) | 7 | 18 | 881 | 960 | 752 | -129 |
| [skills/brainstorming/visual-companion.md](../skills/brainstorming/visual-companion.md) | 128 | 245 | 13365 | 17602 | 12400 | -965 |
| [skills/brownfield-adoption/SKILL.md](../skills/brownfield-adoption/SKILL.md) | 30 | 30 | 3465 | 4107 | 3403 | -62 |
| [skills/code-review/SKILL.md](../skills/code-review/SKILL.md) | 69 | 73 | 6434 | 7872 | 6279 | -155 |
| [skills/codebase-design/DEEPENING.md](../skills/codebase-design/DEEPENING.md) | 22 | 37 | 2552 | 3107 | 2401 | -151 |
| [skills/codebase-design/DESIGN-IT-TWICE.md](../skills/codebase-design/DESIGN-IT-TWICE.md) | 34 | 44 | 2664 | 3288 | 2611 | -53 |
| [skills/codebase-design/SKILL.md](../skills/codebase-design/SKILL.md) | 75 | 102 | 6442 | 7851 | 6205 | -237 |
| [skills/domain-modeling/ADR-FORMAT.md](../skills/domain-modeling/ADR-FORMAT.md) | 29 | 47 | 2733 | 3453 | 2550 | -183 |
| [skills/domain-modeling/CONTEXT-FORMAT.md](../skills/domain-modeling/CONTEXT-FORMAT.md) | 20 | 32 | 2290 | 2766 | 2241 | -49 |
| [skills/domain-modeling/SKILL.md](../skills/domain-modeling/SKILL.md) | 28 | 55 | 3331 | 3974 | 3163 | -168 |
| [skills/executing-plans/SKILL.md](../skills/executing-plans/SKILL.md) | 102 | 285 | 18361 | 19989 | 14205 | -4156 |
| [skills/finishing-a-development-branch/SKILL.md](../skills/finishing-a-development-branch/SKILL.md) | 100 | 184 | 8143 | 10076 | 7078 | -1065 |
| [skills/grilling/SKILL.md](../skills/grilling/SKILL.md) | 23 | 22 | 2462 | 2730 | 2218 | -244 |
| [skills/improve-codebase-architecture/HTML-REPORT.md](../skills/improve-codebase-architecture/HTML-REPORT.md) | 56 | 88 | 6638 | 7900 | 6098 | -540 |
| [skills/improve-codebase-architecture/SKILL.md](../skills/improve-codebase-architecture/SKILL.md) | 56 | 66 | 6080 | 7543 | 5166 | -914 |
| [skills/prototype/LOGIC.md](../skills/prototype/LOGIC.md) | 50 | 67 | 6034 | 7045 | 4517 | -1517 |
| [skills/prototype/SKILL.md](../skills/prototype/SKILL.md) | 19 | 22 | 2931 | 3426 | 2545 | -386 |
| [skills/prototype/UI.md](../skills/prototype/UI.md) | 65 | 103 | 6910 | 8341 | 5372 | -1538 |
| [skills/spec-driven-development/SKILL.md](../skills/spec-driven-development/SKILL.md) | 31 | 33 | 3448 | 4071 | 3378 | -70 |
| [skills/subagent-driven-development/SKILL.md](../skills/subagent-driven-development/SKILL.md) | 103 | 287 | 19732 | 19524 | 15570 | -4162 |
| [skills/subagent-driven-development/implementer-prompt.md](../skills/subagent-driven-development/implementer-prompt.md) | 56 | 105 | 6335 | 6414 | 5359 | -976 |
| [skills/subagent-driven-development/re-review-prompt.md](../skills/subagent-driven-development/re-review-prompt.md) | 31 | 75 | 4833 | 5149 | 4357 | -476 |
| [skills/subagent-driven-development/references/batching.md](../skills/subagent-driven-development/references/batching.md) | 5 | 11 | 583 | 665 | 521 | -62 |
| [skills/subagent-driven-development/references/cannot-verify.md](../skills/subagent-driven-development/references/cannot-verify.md) | 5 | 10 | 513 | 582 | 515 | +2 |
| [skills/subagent-driven-development/references/final-review.md](../skills/subagent-driven-development/references/final-review.md) | 19 | 48 | 2547 | 2776 | 2507 | -40 |
| [skills/subagent-driven-development/references/fix-loop.md](../skills/subagent-driven-development/references/fix-loop.md) | 31 | 77 | 4314 | 4762 | 4184 | -130 |
| [skills/subagent-driven-development/references/handling-reports.md](../skills/subagent-driven-development/references/handling-reports.md) | 11 | 15 | 1062 | 1261 | 1016 | -46 |
| [skills/subagent-driven-development/references/preflight.md](../skills/subagent-driven-development/references/preflight.md) | 9 | 26 | 1353 | 1469 | 1153 | -200 |
| [skills/subagent-driven-development/references/resuming.md](../skills/subagent-driven-development/references/resuming.md) | 5 | 12 | 606 | 720 | 551 | -55 |
| [skills/subagent-driven-development/task-reviewer-prompt.md](../skills/subagent-driven-development/task-reviewer-prompt.md) | 67 | 156 | 9175 | 9490 | 7347 | -1828 |
| [skills/systematic-debugging/SKILL.md](../skills/systematic-debugging/SKILL.md) | 106 | 279 | 9530 | 12998 | 8631 | -899 |
| [skills/systematic-debugging/condition-based-waiting.md](../skills/systematic-debugging/condition-based-waiting.md) | 38 | 86 | 3516 | 4656 | 3427 | -89 |
| [skills/systematic-debugging/defense-in-depth.md](../skills/systematic-debugging/defense-in-depth.md) | 41 | 98 | 3650 | 4776 | 3623 | -27 |
| [skills/systematic-debugging/root-cause-tracing.md](../skills/systematic-debugging/root-cause-tracing.md) | 57 | 140 | 5321 | 6883 | 5243 | -78 |
| [skills/test-driven-development/SKILL.md](../skills/test-driven-development/SKILL.md) | 107 | 273 | 9578 | 12423 | 9498 | -80 |
| [skills/test-driven-development/writing-good-tests.md](../skills/test-driven-development/writing-good-tests.md) | 64 | 174 | 8268 | 9541 | 7992 | -276 |
| `skills/to-tickets/SKILL.md` (moved to `task-runner` in v0.8.0) | 42 | 55 | 4747 | 5837 | 4313 | -434 |
| [skills/using-git-worktrees/SKILL.md](../skills/using-git-worktrees/SKILL.md) | 82 | 140 | 6813 | 8680 | 6129 | -684 |
| [skills/verification-before-completion/SKILL.md](../skills/verification-before-completion/SKILL.md) | 47 | 113 | 3646 | 5012 | 3626 | -20 |
