<document id="fix-loop" part-of="superpowers:subagent-driven-development">
  <trigger>Task review reported spec ❌, a Critical or Important finding, or a ⚠️ item you confirmed as a real gap.</trigger>
  <pre-loop>
    <route name="Minor findings">Record Minor findings in the ledger as "Task &lt;N&gt;: minor (deferred): &lt;one-liner&gt;". Point the final whole-branch review at this list to triage what must be fixed before merge. Minor findings never enter the fix loop.</route>
    <route name="Plan-mandated conflicts">If a finding is labeled plan-mandated or conflicts with the plan text, rule on it yourself. Weigh the finding against the plan text with the spec as binding authority. Record the ruling in the ledger before acting. Never dismiss a finding just because the plan mandates it, and never dispatch a fix that contradicts the plan without a recorded ruling.</route>
  </pre-loop>
  <loop max-rounds="5">
    <p>All other findings enter the loop. One round is one fix dispatch plus one scoped re-review. Never fix findings yourself in the controller session because controller fixes pollute your context and skip review.</p>
    <rounds range="1-3" action="Resume original implementer">
      <p>Send the open findings verbatim to the original implementer. Its context holds the task, code, and prior choices. If your harness cannot message a live subagent, dispatch a fresh implementer with the brief path, the report-file path, and the findings. The report file preserves memory in both cases.</p>
    </rounds>
    <rounds range="4-5" action="Dispatch fresh implementer on a more capable model">
      <p>Choose a higher-tier model per SKILL.md Model Selection. Pass the brief path, report-file path, open findings, and this framing: "A prior implementer attempted this task [N] times. You own it now. Read the report file for what was tried." A loop surviving three resumes usually means the first implementer cannot see its own bug.</p>
    </rounds>
    <every-round>
      <p>Name the covering test files in the fix message so a one-line fix does not run the whole suite. The implementer fixes the issues, re-runs the covering tests, appends a fix report to the same report file, and returns the short contract. Confirm the fix report includes covering tests, the command run, and its output before dispatching the re-review.</p>
    </every-round>
    <re-review>
      <command><![CDATA[bash scripts/review-package PLAN_FILE FIX_BASE HEAD]]></command>
      <p>Run the command by its absolute path from your active working tree, with FIX_BASE set to the head the previous review saw. Dispatch ../re-review-prompt.md with the findings list, brief path, report file, and printed diff path. The re-reviewer verdicts each finding ADDRESSED or NOT ADDRESSED and checks only the fix diff for new breakage. New Critical or Important breakage joins the open findings list. Record out-of-scope observations in the ledger as deferred minors. They never extend the loop.</p>
    </re-review>
    <ledger-entry><![CDATA[Task <N>: fix round <R>/5 (<X> addressed, <Y> open: <finding one-liners>, commits <a7>..<b7>)]]></ledger-entry>
  </loop>
  <breaker>
    <p>If round 5 still leaves findings open, stop dispatching and adjudicate each open finding yourself. You hold the plan and cross-task context the reviewer lacks:</p>
    <case name="Reviewer wrong or point contestable">Park it as "Task &lt;N&gt;: parked: &lt;finding&gt;. Ruling: &lt;why the code stands&gt;". The final review sees both sides.</case>
    <case name="Real, not load-bearing">Park it the same way with a ruling stating it is real and deferred.</case>
    <case name="Real and load-bearing">If a later task builds on it or it reveals a plan defect, rule on the smallest change that unblocks dependent work. Record "Task &lt;N&gt;: Ruling: &lt;finding&gt;. &lt;what you decided and why&gt;" and carry it into the next task's dispatch. Stop only when the defect leaves every path forward a guess.</case>
    <rule>Adjudicate only at the round-5 cap. Earlier adjudication is pre-judging. Record every adjudication in the ledger. Never discard a finding silently.</rule>
  </breaker>
</document>
