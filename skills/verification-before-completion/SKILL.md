---
name: verification-before-completion
description: Use when about to claim work is complete, fixed, or passing, before committing or creating PRs - requires running verification commands and confirming output before making any success claims; evidence before assertions always
---

<skill name="verification-before-completion">
<section><title>Verification Before Completion</title>
<section><title>Overview</title>
<p><strong>Core principle:</strong> Evidence before claims, always.</p>
<p><strong>Violating the letter of this rule is violating the spirit of this rule.</strong></p>
</section>
<section><title>The Iron Law</title>
<code><![CDATA[NO COMPLETION CLAIMS WITHOUT FRESH VERIFICATION EVIDENCE
]]></code><p>If you haven't run the verification command in this message, you cannot claim it passes.</p>
</section>
<section><title>The Gate Function</title>
<code><![CDATA[BEFORE claiming any status or expressing satisfaction:

1. IDENTIFY: What command proves this claim?
2. RUN: Execute the FULL command (fresh, complete)
3. READ: Full output, check exit code, count failures
4. VERIFY: Does output confirm the claim?
   - If NO: State actual status with evidence
   - If YES: State claim WITH evidence
5. ONLY THEN: Make the claim

Skip any step = lying, not verifying
]]></code></section>
<section><title>Common Failures</title>
<table><thead><tr><th>Claim</th>
<th>Requires</th>
<th>Not Sufficient</th>
</tr>
</thead>
<tbody><tr><td>Tests pass</td>
<td>Test command output: 0 failures</td>
<td>Previous run, "should pass"</td>
</tr>
<tr><td>Linter clean</td>
<td>Linter output: 0 errors</td>
<td>Partial check, extrapolation</td>
</tr>
<tr><td>Build succeeds</td>
<td>Build command: exit 0</td>
<td>Linter passing, logs look good</td>
</tr>
<tr><td>Bug fixed</td>
<td>Test original symptom: passes</td>
<td>Code changed, assumed fixed</td>
</tr>
<tr><td>Regression test works</td>
<td>Red-green cycle verified</td>
<td>Test passes once</td>
</tr>
<tr><td>Agent completed</td>
<td>VCS diff shows changes</td>
<td>Agent reports "success"</td>
</tr>
<tr><td>Requirements met</td>
<td>Line-by-line checklist</td>
<td>Tests passing</td>
</tr>
</tbody>
</table>
</section>
<section><title>Red Flags - STOP</title>
<list><item>Using "should", "probably", "seems to"
</item>
<item>Expressing satisfaction before verification ("Great!", "Perfect!", "Done!", etc.)
</item>
<item>About to commit/push/PR without verification
</item>
<item>Trusting agent success reports
</item>
<item>Relying on partial verification
</item>
<item>Thinking "just this once"
</item>
<item>Tired and wanting work over
</item>
<item><strong>ANY wording implying success without having run verification</strong>
</item>
</list>
</section>
<section><title>Rationalization Prevention</title>
<table><thead><tr><th>Excuse</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"Should work now"</td>
<td>RUN the verification</td>
</tr>
<tr><td>"I'm confident"</td>
<td>Confidence ≠ evidence</td>
</tr>
<tr><td>"Just this once"</td>
<td>No exceptions</td>
</tr>
<tr><td>"Linter passed"</td>
<td>Linter ≠ compiler</td>
</tr>
<tr><td>"Agent said success"</td>
<td>Verify independently</td>
</tr>
<tr><td>"I'm tired"</td>
<td>Exhaustion ≠ excuse</td>
</tr>
<tr><td>"Partial check is enough"</td>
<td>Partial proves nothing</td>
</tr>
<tr><td>"Different words so rule doesn't apply"</td>
<td>Spirit over letter</td>
</tr>
</tbody>
</table>
</section>
<section><title>Key Patterns</title>
<p><strong>Tests:</strong></p>
<code><![CDATA[✅ [Run test command] [See: 34/34 pass] "All tests pass"
❌ "Should pass now" / "Looks correct"
]]></code><p><strong>Regression tests (TDD Red-Green):</strong></p>
<code><![CDATA[✅ Write → Run (pass) → Revert fix → Run (MUST FAIL) → Restore → Run (pass)
❌ "I've written a regression test" (without red-green verification)
]]></code><p><strong>Build:</strong></p>
<code><![CDATA[✅ [Run build] [See: exit 0] "Build passes"
❌ "Linter passed" (linter doesn't check compilation)
]]></code><p><strong>Requirements:</strong></p>
<code><![CDATA[✅ Re-read plan → Create checklist → Verify each → Report gaps or completion
❌ "Tests pass, phase complete"
]]></code><p><strong>Agent delegation:</strong></p>
<code><![CDATA[✅ Agent reports success → Check VCS diff → Verify changes → Report actual state
❌ Trust agent report
]]></code></section>
<section><title>When To Apply</title>
<p><strong>ALWAYS before:</strong></p>
<list><item>ANY variation of success/completion claims
</item>
<item>ANY expression of satisfaction
</item>
<item>ANY positive statement about work state
</item>
<item>Committing, PR creation, task completion
</item>
<item>Moving to next task
</item>
<item>Delegating to agents
</item>
</list>
<p><strong>Rule applies to:</strong></p>
<list><item>Exact phrases
</item>
<item>Paraphrases and synonyms
</item>
<item>Implications of success
</item>
<item>ANY communication suggesting completion/correctness
</item>
</list>

</section>
</section>
</skill>
