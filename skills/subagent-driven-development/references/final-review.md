<document id="final-review" part-of="superpowers:subagent-driven-development">
  <when>Every task in the plan is complete.</when>
  <step n="1" name="Run whole-branch review">
    <command><![CDATA[bash scripts/review-package PLAN_FILE MERGE_BASE HEAD]]></command>
    <p>Run the command by its absolute path from your active working tree. Set MERGE_BASE to the branch start commit (for example, git merge-base main HEAD). Pass the printed path to the final reviewer so it reads one file instead of running git commands.</p>
    <p>Dispatch the review on the most capable available model (see SKILL.md Model Selection) using code-review (../../code-review/SKILL.md, Standards + Spec compliance). Point the reviewer at the ledger's deferred-minor and parked lines so it can triage what must be fixed before merge.</p>
  </step>
  <step n="2" name="Fix wave and scoped re-review">
    <p>If the final review returns findings, dispatch one fix subagent with the complete findings list. Never dispatch one fixer per finding. Per-finding fixers each rebuild context and re-run test suites, which can cost more than all tasks combined.</p>
    <command><![CDATA[bash scripts/review-package PLAN_FILE FIX_BASE HEAD]]></command>
    <p>Run one scoped re-review over the fix range using the command above by its absolute path from your active working tree, with ../re-review-prompt.md. Adjudicate any residual findings using the fix-loop breaker rules (references/fix-loop.md): park with rulings, or rule on load-bearing items and record the rulings in the ledger.</p>
    <p>Only the four stop conditions in SKILL.md stop you here. Do not run a second fix wave. Surface residual load-bearing findings to your human partner when finishing-a-development-branch presents options.</p>
  </step>
  <step n="3" name="Finish">
    <p>Before deleting anything, collect every ledger line containing "Ruling:" into your final message under "Rulings I made". Include preflight rulings, parked findings, and breaker adjudications in chronological order, each with its cost if wrong. Keep this list exhaustive so your human partner can review and rework any wrong decision. A ruling deleted with the workspace is a hidden decision.</p>
    <p>After the final review is clean and its fixes are merged, delete only this plan's workspace (rm -rf &lt;workspace&gt;). Git history holds the record now. Leave sibling plan directories alone.</p>
    <p>Finish with superpowers:finishing-a-development-branch.</p>
  </step>
</document>
