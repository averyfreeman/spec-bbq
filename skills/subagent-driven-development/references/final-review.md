<document>
<section><title>Final Review and Finish</title>
<p>Part of superpowers:subagent-driven-development. Every task in the plan is
complete.</p>
<p>The final whole-branch review gets a package too: run
<code>bash scripts/review-package PLAN_FILE MERGE_BASE HEAD</code> by its absolute path,
from the working tree you're executing in (MERGE_BASE = the commit the
branch started from, e.g. <code>git merge-base main HEAD</code>) and include the
printed path in the final review dispatch, so the final reviewer reads
one file instead of re-deriving the branch diff with git commands. Dispatch
on the most capable available model (see SKILL.md's Model Selection), using
<link href="../../code-review/SKILL.md"><code>code-review</code></link> (Standards + Spec compliance). Point it at
the ledger's deferred-minor and parked lines so it can triage which must be
fixed before merge.</p>
<p>If the final whole-branch review returns findings, dispatch ONE fix subagent
with the complete findings list — not one fixer per finding.
Per-finding fixers each rebuild context and re-run suites; a real
session's final-review fix wave cost more than all its tasks combined.
Then run exactly one scoped re-review of the fix wave
(<code>bash scripts/review-package PLAN_FILE FIX_BASE HEAD</code> by its absolute path,
from the working tree you're executing in, over the fix range,
<link href="../re-review-prompt.md">re-review-prompt.md</link>).
Adjudicate any residual findings as in the fix loop's breaker
(references/fix-loop.md): park with rulings, or rule on the load-bearing
ones and ledger what you decided. Only the four things that stop a running
plan (top of SKILL.md) stop you here. There is no second fix wave —
residual load-bearing findings surface to your human partner when
finishing-a-development-branch presents the options.</p>
<section><title>Finish</title>
<p>Before you delete anything, collect every ledger line containing <code>Ruling:</code> —
preflight rulings, parked findings, breaker adjudications, all of them — into
your final message under "Rulings I made", in the order you made them, each
with what it costs if wrong. The list is exhaustive: if the ledger holds a
ruling, the list holds it. That list is the only place the decisions you
took on your human partner's behalf reach them — they read it and rework
whatever you got wrong. A ruling that dies with the workspace was a decision
made in secret.</p>
<p>When the final whole-branch review is clean and its fixes are merged,
delete this plan's workspace (<code>rm -rf &lt;workspace&gt;</code>) — the git history is
the record now. Sibling directories belong to other plans; leave them
alone.</p>
<p>Use superpowers:finishing-a-development-branch.</p>

</section>
</section>
</document>
