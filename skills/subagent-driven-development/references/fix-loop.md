<document>
<section><title>The Fix Loop</title>
<p>Part of superpowers:subagent-driven-development. The task review reported
spec ❌, a Critical or Important finding, or a ⚠️ item you confirmed as a real
gap.</p>
<p>Before the loop starts, two routes leave it immediately:</p>
<list><item>Record Minor findings in the progress ledger as you go
(<code>Task &lt;N&gt;: minor (deferred): &lt;one-liner&gt;</code>), and point the final
whole-branch review at that list so it can triage which must be fixed
before merge. A roll-up nobody reads is a silent discard. Minor findings
never enter the loop.
</item>
<item>A finding labeled plan-mandated — or any finding that conflicts with
what the plan's text requires — is yours to rule on: weigh the finding
against the plan text, decide with the spec as the binding authority, and
ledger the ruling before you act on it. Do not dismiss the finding because
the plan mandates it, and do not dispatch a fix that contradicts the plan
without a recorded ruling.
Everything else enters the loop. A fix round is one fix dispatch plus one
scoped re-review. Five rounds maximum per task:
</item>
</list>
<p><strong>Rounds 1-3 — resume the original implementer.</strong> Send it the open findings
verbatim. Its context is intact: it knows the task, the code, and its own
choices. If your harness cannot send another message to a live subagent,
dispatch a fresh implementer carrying the brief path, the report-file path,
and the findings — the report file is the persistent memory either way.</p>
<p><strong>Rounds 4-5 — dispatch a fresh implementer on a more capable model</strong> (per
SKILL.md's Model Selection), with the brief path, the report-file path, the open
findings, and this framing: "A prior implementer attempted this task
[N] times; you own it now. Read the report file for what was tried." A loop
that survives three resumes usually means the implementer cannot see its
own problem — fresh eyes and a capability bump in one move.</p>
<p><strong>Every round, either way:</strong> the implementer fixes, re-runs the tests
covering the amended code, appends its fix report to the same report file,
and returns the short contract. Before re-dispatching the reviewer, confirm
the fix report contains the covering tests, the command run, and the
output; dispatch the re-review once all three are present. Name the
covering test files in the fix message — a one-line fix does not need the
whole suite.</p>
<p><strong>The re-review is scoped.</strong> Run <code>bash scripts/review-package PLAN_FILE FIX_BASE HEAD</code>
by its absolute path, from the working tree you're executing in, where FIX_BASE is the head the previous review saw, and dispatch
<link href="../re-review-prompt.md">re-review-prompt.md</link> with the findings list, the
brief, the report file, and the printed diff path. The re-reviewer verdicts
each finding ADDRESSED or NOT ADDRESSED and flags new breakage in the fix
diff only. New Critical/Important breakage in the fix diff joins the open
findings list. Out-of-scope observations go to the ledger as deferred
minors — they never extend the loop.</p>
<p><strong>After each round,</strong> append to the ledger:
<code>Task &lt;N&gt;: fix round &lt;R&gt;/5 (&lt;X&gt; addressed, &lt;Y&gt; open — &lt;finding one-liners&gt;; commits &lt;a7&gt;..&lt;b7&gt;)</code></p>
<p>Never fix findings yourself in the controller session — your context stays
clean for coordination, and controller fixes skip review.</p>
<p><strong>The breaker.</strong> When round 5's re-review still leaves findings open, stop
dispatching. Adjudicate each open finding yourself — you hold the plan and
the cross-task context the reviewer lacks:</p>
<list><item><strong>The reviewer is wrong, or the point is contestable:</strong> park it —
<code>Task &lt;N&gt;: parked — &lt;finding&gt; — Ruling: &lt;why the code stands&gt;</code>. The final
review sees both sides.
</item>
<item><strong>Real, but nothing downstream builds on it:</strong> park it the same way, with
a ruling that says it's real and deferred.
</item>
<item><strong>Real and load-bearing</strong> — a later task builds on it, or it reveals a
plan defect: rule on the smallest change that unblocks the dependent work,
ledger it as <code>Task &lt;N&gt;: Ruling: &lt;finding&gt; — &lt;what you decided and why&gt;</code>,
and carry it into the next task's dispatch. Parking a structural failure
silently lets every dependent task build on it. Stop only when the defect
leaves every path forward a guess.
</item>
</list>
<p>Adjudicate only at the cap. Adjudicating earlier to end a loop is
pre-judging with a different name. Every adjudication is a ledger entry —
a silent discard is forbidden.</p>

</section>
</document>
