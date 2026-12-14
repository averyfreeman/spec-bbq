---
name: verification-before-completion
description: Use before claiming work is complete, fixed, or passing, and before commits or PRs. Run verification and confirm output first.
---

<skill name="verification-before-completion">
<overview>Evidence before claims, always. Violating the letter of this rule violates its spirit.</overview>
<iron-law>
<law><![CDATA[NO COMPLETION CLAIMS WITHOUT FRESH VERIFICATION EVIDENCE]]></law>
<p>Never claim a check passes unless you ran its command in this turn.</p>
</iron-law>
<gate><![CDATA[BEFORE claiming status or expressing satisfaction:
1. IDENTIFY: What command proves this claim?
2. RUN: Execute the FULL command (fresh, complete)
3. READ: Full output, exit code, failure count
4. VERIFY: Output confirms claim? NO: state actual status with evidence. YES: state claim WITH evidence.
5. ONLY THEN: Make the claim
Skip any step = lying, not verifying]]></gate>
<failures>
<failure claim="Tests pass" requires="0 failures in output" insufficient="Previous run or 'should pass'"/>
<failure claim="Linter clean" requires="0 errors in output" insufficient="Partial check or extrapolation"/>
<failure claim="Build succeeds" requires="Build exits 0" insufficient="Linter pass or clean logs"/>
<failure claim="Bug fixed" requires="Symptom test passes" insufficient="Code changed, assumed fixed"/>
<failure claim="Regression test works" requires="Red-green verified" insufficient="Test passes once"/>
<failure claim="Agent completed" requires="VCS diff shows changes" insufficient="Agent reports 'success'"/>
<failure claim="Requirements met" requires="Line-by-line checklist" insufficient="Tests passing alone"/>
</failures>
<red-flags action="STOP and verify.">
<flag>Using "should", "probably", or "seems to"</flag>
<flag>Satisfaction before verification ("Great!", "Perfect!", "Done!")</flag>
<flag>Committing, pushing, or opening a PR unverified</flag>
<flag>Trusting agent success reports or partial verification</flag>
<flag>Thinking "just this once" or rushing while tired</flag>
<flag>Any wording implying success without fresh verification</flag>
</red-flags>
<rationalizations>
<excuse claim="Should work now" reality="Run verification."/>
<excuse claim="I am confident" reality="Confidence is not evidence."/>
<excuse claim="Just this once" reality="No exceptions."/>
<excuse claim="Linter passed" reality="Linter is not a compiler."/>
<excuse claim="Agent said success" reality="Verify independently."/>
<excuse claim="I am tired" reality="Exhaustion is not an excuse."/>
<excuse claim="Partial check is enough" reality="Partial proves nothing."/>
<excuse claim="Different words avoid rule" reality="Follow spirit over letter."/>
</rationalizations>
<patterns>
<pat name="Tests" good="Run test command, see 34/34 pass, say 'All tests pass'" bad="'Should pass now' / 'Looks correct'"/>
<pat name="Regression (Red-Green)" good="Write, run (pass), revert fix, run (MUST FAIL), restore, run (pass)" bad="Claiming a regression test without red-green verification"/>
<pat name="Build" good="Run build, see exit 0, say 'Build passes'" bad="'Linter passed' (linter does not compile)"/>
<pat name="Requirements" good="Re-read plan, checklist each item, report gaps or completion" bad="'Tests pass, phase complete'"/>
<pat name="Agent delegation" good="Check VCS diff, verify changes, report actual state" bad="Trusting agent report"/>
</patterns>
<when-to-apply>Apply before any completion claim, satisfaction remark, positive state statement, commit, PR, next task, or agent delegation. Covers exact phrases, paraphrases, synonyms, and any implied success.</when-to-apply>
</skill>
