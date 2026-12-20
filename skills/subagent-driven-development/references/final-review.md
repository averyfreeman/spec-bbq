# Final Review

## Root

### Document

Every task in the plan is complete.

#### 1.

bash scripts/review-package PLAN_FILE MERGE_BASE HEAD

Run the command by its absolute path from your active working tree. Set MERGE_BASE to the branch start commit (for example, git merge-base main HEAD). Pass the printed path to the final reviewer so it reads one file instead of running git commands.

Dispatch the review on the most capable available model (see SKILL.md Model Selection) using code-review (../../code-review/SKILL.md, Standards + Spec compliance). Point the reviewer at the ledger's deferred-minor and parked lines so it can triage what must be fixed before merge.

#### 2.

If the final review returns findings, dispatch one fix subagent with the complete findings list. Never dispatch one fixer per finding. Per-finding fixers each rebuild context and re-run test suites, which can cost more than all tasks combined.

bash scripts/review-package PLAN_FILE FIX_BASE HEAD

Run one scoped re-review over the fix range using the command above by its absolute path from your active working tree, with ../re-review-prompt.md. Adjudicate any residual findings using the fix-loop breaker rules (references/fix-loop.md): park with rulings, or rule on load-bearing items and record the rulings in the ledger.

Only the four stop conditions in SKILL.md stop you here. Do not run a second fix wave. Surface residual load-bearing findings to your human partner when finishing-a-development-branch presents options.

#### 3.

Before deleting anything, collect every ledger line containing "Ruling:" into your final message under "Rulings I made". Include preflight rulings, parked findings, and breaker adjudications in chronological order, each with its cost if wrong. Keep this list exhaustive so your human partner can review and rework any wrong decision. A ruling deleted with the workspace is a hidden decision.

After the final review is clean and its fixes are merged, delete only this plan's workspace (rm -rf <workspace>). Git history holds the record now. Leave sibling plan directories alone.

Finish with finishing-a-development-branch.
