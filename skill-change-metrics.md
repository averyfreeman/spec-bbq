# Spec BBQ v0.6.0 skill change metrics

Baseline is the published `v0.5.2` tag. Scope includes `skills/` and the shared harness mappings. Line counts come from Git. Sizes are UTF-8 bytes on disk.

## Totals

- 3 shared harness mappings changed.
- 24 skill support documents changed.
- 18 skill entry points changed.
- 45 files changed, with 4,050 lines added and 3,630 removed.
- Total byte change is +47,372.
- 3 documents declare supported hosts. Host-specific instructions contain 3 macOS, 3 Linux, and 4 Windows blocks.
- 0 concrete Unix user-home paths in the audited scope and 0 replacements. Existing portable home references remain portable.
- Largest entry point is 19,989 bytes. All 18 entry points fit the 20,000-byte limit.

## Per-file changes

| File | Lines added | Lines removed | Before bytes | After bytes | Change in bytes |
| --- | ---: | ---: | ---: | ---: | ---: |
| [references/harness-mappings/antigravity-tools.md](references/harness-mappings/antigravity-tools.md) | 29 | 21 | 1495 | 1984 | +489 |
| [references/harness-mappings/claude-code-tools.md](references/harness-mappings/claude-code-tools.md) | 16 | 16 | 1469 | 1614 | +145 |
| [references/harness-mappings/codex-tools.md](references/harness-mappings/codex-tools.md) | 91 | 94 | 4762 | 5582 | +820 |
| [skills/ask-matt/PHASE-BOUNDARIES.md](skills/ask-matt/PHASE-BOUNDARIES.md) | 75 | 55 | 4247 | 5094 | +847 |
| [skills/ask-matt/SKILL.md](skills/ask-matt/SKILL.md) | 179 | 86 | 9291 | 14146 | +4855 |
| [skills/brainstorming/SKILL.md](skills/brainstorming/SKILL.md) | 247 | 231 | 15275 | 17058 | +1783 |
| [skills/brainstorming/builder-check-prompt.md](skills/brainstorming/builder-check-prompt.md) | 8 | 8 | 881 | 960 | +79 |
| [skills/brainstorming/visual-companion.md](skills/brainstorming/visual-companion.md) | 205 | 226 | 13365 | 17602 | +4237 |
| [skills/brownfield-adoption/SKILL.md](skills/brownfield-adoption/SKILL.md) | 49 | 29 | 3465 | 4107 | +642 |
| [skills/code-review/SKILL.md](skills/code-review/SKILL.md) | 94 | 72 | 6434 | 7872 | +1438 |
| [skills/codebase-design/DEEPENING.md](skills/codebase-design/DEEPENING.md) | 40 | 37 | 2552 | 3107 | +555 |
| [skills/codebase-design/DESIGN-IT-TWICE.md](skills/codebase-design/DESIGN-IT-TWICE.md) | 50 | 44 | 2664 | 3288 | +624 |
| [skills/codebase-design/SKILL.md](skills/codebase-design/SKILL.md) | 95 | 99 | 6442 | 7851 | +1409 |
| [skills/domain-modeling/ADR-FORMAT.md](skills/domain-modeling/ADR-FORMAT.md) | 52 | 45 | 2733 | 3453 | +720 |
| [skills/domain-modeling/CONTEXT-FORMAT.md](skills/domain-modeling/CONTEXT-FORMAT.md) | 33 | 32 | 2290 | 2766 | +476 |
| [skills/domain-modeling/SKILL.md](skills/domain-modeling/SKILL.md) | 42 | 53 | 3331 | 3974 | +643 |
| [skills/executing-plans/SKILL.md](skills/executing-plans/SKILL.md) | 218 | 219 | 18361 | 19989 | +1628 |
| [skills/finishing-a-development-branch/SKILL.md](skills/finishing-a-development-branch/SKILL.md) | 171 | 171 | 8143 | 10076 | +1933 |
| [skills/grilling/SKILL.md](skills/grilling/SKILL.md) | 18 | 21 | 2462 | 2730 | +268 |
| [skills/improve-codebase-architecture/HTML-REPORT.md](skills/improve-codebase-architecture/HTML-REPORT.md) | 86 | 89 | 6638 | 7900 | +1262 |
| [skills/improve-codebase-architecture/SKILL.md](skills/improve-codebase-architecture/SKILL.md) | 76 | 65 | 6080 | 7543 | +1463 |
| [skills/prototype/LOGIC.md](skills/prototype/LOGIC.md) | 75 | 67 | 6034 | 7045 | +1011 |
| [skills/prototype/SKILL.md](skills/prototype/SKILL.md) | 30 | 21 | 2931 | 3426 | +495 |
| [skills/prototype/UI.md](skills/prototype/UI.md) | 101 | 103 | 6910 | 8341 | +1431 |
| [skills/spec-driven-development/SKILL.md](skills/spec-driven-development/SKILL.md) | 47 | 32 | 3448 | 4071 | +623 |
| [skills/subagent-driven-development/SKILL.md](skills/subagent-driven-development/SKILL.md) | 237 | 257 | 19732 | 19524 | -208 |
| [skills/subagent-driven-development/implementer-prompt.md](skills/subagent-driven-development/implementer-prompt.md) | 7 | 7 | 6335 | 6414 | +79 |
| [skills/subagent-driven-development/re-review-prompt.md](skills/subagent-driven-development/re-review-prompt.md) | 31 | 26 | 4833 | 5149 | +316 |
| [skills/subagent-driven-development/references/batching.md](skills/subagent-driven-development/references/batching.md) | 8 | 6 | 583 | 665 | +82 |
| [skills/subagent-driven-development/references/cannot-verify.md](skills/subagent-driven-development/references/cannot-verify.md) | 8 | 6 | 513 | 582 | +69 |
| [skills/subagent-driven-development/references/final-review.md](skills/subagent-driven-development/references/final-review.md) | 23 | 25 | 2547 | 2776 | +229 |
| [skills/subagent-driven-development/references/fix-loop.md](skills/subagent-driven-development/references/fix-loop.md) | 54 | 55 | 4314 | 4762 | +448 |
| [skills/subagent-driven-development/references/handling-reports.md](skills/subagent-driven-development/references/handling-reports.md) | 18 | 14 | 1062 | 1261 | +199 |
| [skills/subagent-driven-development/references/preflight.md](skills/subagent-driven-development/references/preflight.md) | 19 | 17 | 1353 | 1469 | +116 |
| [skills/subagent-driven-development/references/resuming.md](skills/subagent-driven-development/references/resuming.md) | 10 | 9 | 606 | 720 | +114 |
| [skills/subagent-driven-development/task-reviewer-prompt.md](skills/subagent-driven-development/task-reviewer-prompt.md) | 37 | 32 | 9175 | 9490 | +315 |
| [skills/systematic-debugging/SKILL.md](skills/systematic-debugging/SKILL.md) | 408 | 278 | 9530 | 12998 | +3468 |
| [skills/systematic-debugging/condition-based-waiting.md](skills/systematic-debugging/condition-based-waiting.md) | 90 | 78 | 3516 | 4656 | +1140 |
| [skills/systematic-debugging/defense-in-depth.md](skills/systematic-debugging/defense-in-depth.md) | 90 | 85 | 3650 | 4776 | +1126 |
| [skills/systematic-debugging/root-cause-tracing.md](skills/systematic-debugging/root-cause-tracing.md) | 118 | 125 | 5321 | 6883 | +1562 |
| [skills/test-driven-development/SKILL.md](skills/test-driven-development/SKILL.md) | 283 | 242 | 9578 | 12423 | +2845 |
| [skills/test-driven-development/writing-good-tests.md](skills/test-driven-development/writing-good-tests.md) | 140 | 133 | 8268 | 9541 | +1273 |
| [skills/to-tickets/SKILL.md](skills/to-tickets/SKILL.md) | 58 | 58 | 4747 | 5837 | +1090 |
| [skills/using-git-worktrees/SKILL.md](skills/using-git-worktrees/SKILL.md) | 142 | 141 | 6813 | 8680 | +1867 |
| [skills/verification-before-completion/SKILL.md](skills/verification-before-completion/SKILL.md) | 142 | 100 | 3646 | 5012 | +1366 |
