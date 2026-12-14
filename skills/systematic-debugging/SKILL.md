---
name: systematic-debugging
description: Use before proposing any fix for a bug, test failure, or unexpected behavior.
---

<skill name="systematic-debugging">
<overview>
<p>Always find the root cause before you attempt a fix. Symptom fixes fail. Violating the letter of this process violates the spirit of debugging.</p>
</overview>
<iron-law>
<law><![CDATA[NO FIXES WITHOUT ROOT CAUSE INVESTIGATION FIRST]]></law>
<p>Do not propose fixes before completing Phase 1.</p>
</iron-law>
<when-to-use>
<p>Use for any technical issue: test failures, production bugs, unexpected behavior, performance problems, build failures, and integration issues.</p>
<p>Use especially under time pressure, when one quick fix seems obvious, when previous fixes failed, or when you do not fully understand the issue.</p>
<p>Never skip for simple issues (they have root causes too), when hurried (rushing causes rework), or when someone wants a fix now (systematic beats thrashing).</p>
</when-to-use>
<phases rule="Complete each phase before moving to the next.">
<phase n="1" name="Root Cause Investigation">
<step n="1" name="Read error messages carefully">Read every error, warning, and full stack trace. Note line numbers, file paths, and error codes. Errors often contain the exact solution.</step>
<step n="2" name="Reproduce consistently">Trigger the issue reliably and record exact steps. Check if it happens every time. If not reproducible, gather more data instead of guessing.</step>
<step n="3" name="Check recent changes">Inspect git diff, recent commits, new dependencies, config changes, and environment differences.</step>
<step n="4" name="Gather evidence in multi-component systems">When a system spans multiple components (CI, build, signing, or API, service, database), add diagnostic instrumentation before proposing fixes.
<src><![CDATA[For EACH component boundary:
  - Log what data enters component
  - Log what data exits component
  - Verify environment/config propagation
  - Check state at each layer
Run once to gather evidence showing WHERE it breaks, THEN analyze and investigate that component.]]></src>
<src lang="bash"><![CDATA[# Layer 1: Workflow
echo "=== Secrets available in workflow: ==="
echo "IDENTITY: $([ -n "${IDENTITY:-}" ] && echo SET || echo UNSET)"
# Layer 2: Build script
echo "=== Env vars in build script: ==="
printenv IDENTITY >/dev/null 2>&1 && echo "IDENTITY in environment" || echo "IDENTITY not in environment"
# Layer 3: Signing script
echo "=== Keychain state: ==="
security list-keychains
security find-identity -v
# Layer 4: Actual signing
codesign --sign "$IDENTITY" --verbose=4 "$APP"]]></src>
This reveals which boundary fails (secrets to workflow succeeds, workflow to build fails).</step>
<step n="5" name="Trace data flow">When an error occurs deep in the call stack, read root-cause-tracing.md in this directory. Find where the bad value starts and what passed it. Trace up to the source and fix there, not at the symptom.</step>
</phase>
<phase n="2" name="Pattern Analysis">
<step n="1" name="Find working examples">Locate similar working code in the same codebase.</step>
<step n="2" name="Compare against references">Read reference implementations completely. Read every line instead of skimming.</step>
<step n="3" name="Identify differences">List every difference between working and broken code. Never assume a small difference cannot matter.</step>
<step n="4" name="Understand dependencies">List required components, settings, config, environment state, and assumptions.</step>
</phase>
<phase n="3" name="Hypothesis and Testing">
<step n="1" name="Form single hypothesis">State specifically: "I think X is the root cause because Y."</step>
<step n="2" name="Test minimally">Make the smallest change to test one variable at a time.</step>
<step n="3" name="Verify before continuing">If it works, go to Phase 4. If not, form a new hypothesis. Never stack fixes.</step>
<step n="4" name="When you do not know">Say "I do not understand X." Ask for help or research more instead of guessing.</step>
</phase>
<phase n="4" name="Implementation">
<step n="1" name="Create failing test case">Write the simplest reproduction before fixing (automated test or one-off script). Use superpowers:test-driven-development.</step>
<step n="2" name="Implement single fix">Address the root cause with one change. Skip unrelated improvements and bundled refactoring.</step>
<step n="3" name="Verify fix">Confirm the test passes, no other tests break, and the issue is resolved. Use superpowers:verification-before-completion before claiming success.</step>
<step n="4" name="If fix fails">Stop and count attempts. If fewer than 3, return to Phase 1 with the new data. If 3 or more, stop and question the architecture (Step 5). Never try Fix #4 without architectural discussion.</step>
<step n="5" name="If 3+ fixes failed: question architecture">Architectural failure signs: each fix exposes new shared state or coupling elsewhere, requires massive refactoring, or creates new symptoms. Ask whether the pattern is sound, whether you keep it only from inertia, and whether to refactor architecture instead of fixing symptoms. Discuss with your human partner first. This is a wrong architecture, not a failed hypothesis.</step>
</phase>
</phases>
<red-flags action="STOP and return to Phase 1. After 3+ failed fixes, question architecture (Phase 4.5).">
<flag>"Quick fix for now, investigate later"</flag>
<flag>"Just try changing X and see if it works"</flag>
<flag>"Add multiple changes, run tests"</flag>
<flag>"Skip the test, I will manually verify"</flag>
<flag>"It is probably X, let me fix that"</flag>
<flag>"I do not fully understand, but this might work"</flag>
<flag>"Pattern says X, but I will adapt it differently"</flag>
<flag>"Here are the main problems: [fixes without investigation]"</flag>
<flag>Proposing solutions before tracing data flow</flag>
<flag>"One more fix attempt" after 2+ failures</flag>
<flag>Each fix reveals a new problem elsewhere</flag>
</red-flags>
<partner-signals action="STOP and return to Phase 1.">
<signal quote="Is that not happening?" meaning="You assumed without verifying."/>
<signal quote="Will it show us...?" meaning="You needed evidence gathering."/>
<signal quote="Stop guessing" meaning="You proposed fixes without understanding."/>
<signal quote="Ultra-think this" meaning="Question fundamentals, not symptoms."/>
<signal quote="We're stuck?" meaning="Your approach is not working."/>
</partner-signals>
<rationalizations>
<excuse claim="Issue is simple, no need for process" reality="Simple issues have root causes too. Process is fast for simple bugs."/>
<excuse claim="Emergency, no time for process" reality="Systematic debugging is faster than guess-and-check thrashing."/>
<excuse claim="Just try this first, then investigate" reality="The first fix sets the pattern. Do it right first."/>
<excuse claim="Write test after confirming fix" reality="Untested fixes do not stick. Test first proves it."/>
<excuse claim="Multiple fixes save time" reality="You cannot isolate what worked and you add new bugs."/>
<excuse claim="Reference too long, I will adapt it" reality="Partial understanding guarantees bugs. Read it completely."/>
<excuse claim="I see the problem, let me fix it" reality="Seeing symptoms is not understanding root cause."/>
<excuse claim="One more fix attempt (after 2+ failures)" reality="3+ failures signal an architectural problem. Question the pattern."/>
</rationalizations>
<quick-ref>
<row phase="1. Root Cause" activities="Read errors, reproduce, check changes, gather evidence" criteria="Understand what fails and why"/>
<row phase="2. Pattern" activities="Find working examples, compare" criteria="Identify differences"/>
<row phase="3. Hypothesis" activities="Form theory, test minimally" criteria="Confirmed or new hypothesis"/>
<row phase="4. Implementation" activities="Create test, fix, verify" criteria="Bug resolved, tests pass"/>
</quick-ref>
<no-root-cause>
<p>If investigation proves the issue is environmental, timing-dependent, or external: record completed steps, document findings, add handling (retry, timeout, clear error), and add monitoring. Note: 95% of "no root cause" cases are incomplete investigations.</p>
</no-root-cause>
<supporting-techniques>
<ref file="root-cause-tracing.md">Trace bugs backward through the call stack to the original trigger.</ref>
<ref file="defense-in-depth.md">Add validation at multiple layers after finding root cause.</ref>
<ref file="condition-based-waiting.md">Replace arbitrary timeouts with condition polling.</ref>
</supporting-techniques>
</skill>
