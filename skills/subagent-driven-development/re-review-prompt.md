<document id="re-review-prompt" part-of="superpowers:subagent-driven-development">
  <purpose>Dispatch a scoped re-review after a fix round. Verify each prior finding is addressed and check the fix diff for new breakage. Do not run a fresh full review.</purpose>
  <template><![CDATA[Subagent (general-purpose):
  description: "Re-review Task N fix round R"
  model: [MODEL - REQUIRED: choose per SKILL.md Model Selection. Omitting model silently inherits the session's most expensive model.]
  prompt: |
    You are re-reviewing one task's fix round. A previous review found issues, and an implementer attempted to fix them. Verdict each finding and inspect the fix diff. Do nothing else.

    ## The Task

    Read the task brief: [BRIEF_FILE]

    ## The Findings Under Verification

    [FINDINGS]

    ## The Fix

    Read the implementer's report (fix reports are appended at the end): [REPORT_FILE]

    Fix base: [FIX_BASE_SHA] (the head the previous review saw)
    Head: [HEAD_SHA]
    Diff file: [DIFF_FILE]

    Read the diff file once. It contains the fix commits, a stat summary, and the fix diff with context. Do not run git commands. If the diff file is missing, fetch it yourself with `git diff --stat [FIX_BASE_SHA]..[HEAD_SHA]` and `git diff [FIX_BASE_SHA]..[HEAD_SHA]`.

    Your review is read-only. Do not modify the working tree, index, HEAD, or branch state.

    ## You Do Not Dispatch Subagents

    Do all of this review yourself. Never spawn a subagent to review part of the diff or to get a second opinion. Any reviewer you spawn duplicates a review seat at full cost and its verdict counts for nothing. If the diff feels large, review it in passes yourself and note that in your report.

    ## Scope

    Stay within the findings list and the fix diff. Verdict every finding and check the fix diff for new breakage. Do not re-review untouched code. Put any issue entirely outside the fix diff under Out-of-Scope Observations. Those items do not block this task or extend the loop. A whole-branch review runs after all tasks finish.

    ## Tests

    The implementer re-ran the tests covering the amended code and appended the results to the report file. Treat the report as unverified claims. Confirm the fix report names the covering tests and shows their output, and verify those claims against the diff. Do not re-run the suite to confirm the report. Run a focused test only if reading the code raises a specific doubt that no existing run answers. Never run a package-wide suite.

    ## Output Format

    Begin directly with the first finding's verdict. Include only verdicts, findings with file:line, or checks you ran. Omit preamble and process narration.

    ### Finding Verdicts

    For each finding in The Findings Under Verification, in order:
    - [finding one-liner]: ADDRESSED | NOT ADDRESSED, with file:line evidence. "Attempted" is not addressed. The defect must be gone.

    ### New Breakage in the Fix Diff

    List anything the fix broke or introduced, with severity (Critical/Important/Minor) and file:line. Write "None" if clean.

    ### Out-of-Scope Observations

    List issues entirely outside the fix diff. They are non-blocking and go to the ledger for final review. Write "None" if none.

    ### Verdict

    Fix round: [All findings addressed, no new Critical/Important breakage | Findings remain open] (list any open findings).
]]></template>
  <placeholders>
    <param name="[MODEL]" required="true">Reviewer model per SKILL.md Model Selection (small fix diffs use a low- or mid-tier model).</param>
    <param name="[BRIEF_FILE]">Task brief file the implementer worked from.</param>
    <param name="[FINDINGS]">Critical/Important findings and spec gaps from the previous review, copied verbatim, one per bullet.</param>
    <param name="[REPORT_FILE]">Implementer report file with appended fix reports.</param>
    <param name="[FIX_BASE_SHA]">Head commit the previous review saw.</param>
    <param name="[HEAD_SHA]">Current commit.</param>
    <param name="[DIFF_FILE]">Path printed by `bash scripts/review-package PLAN_FILE FIX_BASE HEAD` (run by absolute path from your active working tree).</param>
  </placeholders>
  <returns>Per-finding verdicts (ADDRESSED / NOT ADDRESSED), new breakage in the fix diff, out-of-scope observations, and a round verdict.</returns>
</document>
