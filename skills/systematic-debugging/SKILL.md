---
name: systematic-debugging
description: Use when encountering any bug, test failure, or unexpected behavior, before proposing fixes
---

<skill name="systematic-debugging">
<section><title>Systematic Debugging</title>
<section><title>Overview</title>
<p><strong>Core principle:</strong> ALWAYS find root cause before attempting fixes. Symptom fixes are failure.</p>
<p><strong>Violating the letter of this process is violating the spirit of debugging.</strong></p>
</section>
<section><title>The Iron Law</title>
<code><![CDATA[NO FIXES WITHOUT ROOT CAUSE INVESTIGATION FIRST
]]></code><p>If you haven't completed Phase 1, you cannot propose fixes.</p>
</section>
<section><title>When to use</title>
<p>Use for ANY technical issue:</p>
<list><item>Test failures
</item>
<item>Bugs in production
</item>
<item>Unexpected behavior
</item>
<item>Performance problems
</item>
<item>Build failures
</item>
<item>Integration issues
</item>
</list>
<p><strong>Use this ESPECIALLY when:</strong></p>
<list><item>Under time pressure (emergencies make guessing tempting)
</item>
<item>"Just one quick fix" seems obvious
</item>
<item>You've already tried multiple fixes
</item>
<item>Previous fix didn't work
</item>
<item>You don't fully understand the issue
</item>
</list>
<p><strong>Don't skip when:</strong></p>
<list><item>Issue seems simple (simple bugs have root causes too)
</item>
<item>You're in a hurry (rushing guarantees rework)
</item>
<item>Manager wants it fixed NOW (systematic is faster than thrashing)
</item>
</list>
</section>
<section><title>The Four Phases</title>
<p>You MUST complete each phase before proceeding to the next.</p>
<section><title>Phase 1: Root Cause Investigation</title>
<p><strong>BEFORE attempting ANY fix:</strong></p>
<steps><item><p><strong>Read Error Messages Carefully</strong></p>
<list><item>Don't skip past errors or warnings
</item>
<item>They often contain the exact solution
</item>
<item>Read stack traces completely
</item>
<item>Note line numbers, file paths, error codes
</item>
</list>
</item>
<item><p><strong>Reproduce Consistently</strong></p>
<list><item>Can you trigger it reliably?
</item>
<item>What are the exact steps?
</item>
<item>Does it happen every time?
</item>
<item>If not reproducible → gather more data, don't guess
</item>
</list>
</item>
<item><p><strong>Check Recent Changes</strong></p>
<list><item>What changed that could cause this?
</item>
<item>Git diff, recent commits
</item>
<item>New dependencies, config changes
</item>
<item>Environmental differences
</item>
</list>
</item>
<item><p><strong>Gather Evidence in Multi-Component Systems</strong></p>
<p><strong>WHEN system has multiple components (CI → build → signing, API → service → database):</strong></p>
<p><strong>BEFORE proposing fixes, add diagnostic instrumentation:</strong></p>
<code><![CDATA[For EACH component boundary:
  - Log what data enters component
  - Log what data exits component
  - Verify environment/config propagation
  - Check state at each layer

Run once to gather evidence showing WHERE it breaks
THEN analyze evidence to identify failing component
THEN investigate that specific component
]]></code><p><strong>Example (multi-layer system):</strong></p>
<code lang="bash"><![CDATA[# Layer 1: Workflow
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
codesign --sign "$IDENTITY" --verbose=4 "$APP"
]]></code><p><strong>This reveals:</strong> Which layer fails (secrets → workflow ✓, workflow → build ✗)</p>
</item>
<item><p><strong>Trace Data Flow</strong></p>
<p><strong>WHEN error is deep in call stack:</strong></p>
<p>See <code>root-cause-tracing.md</code> in this directory for the complete backward tracing technique.</p>
<p><strong>Quick version:</strong></p>
<list><item>Where does bad value originate?
</item>
<item>What called this with bad value?
</item>
<item>Keep tracing up until you find the source
</item>
<item>Fix at source, not at symptom
</item>
</list>
</item>
</steps>
</section>
<section><title>Phase 2: Pattern Analysis</title>
<p><strong>Find the pattern before fixing:</strong></p>
<steps><item><p><strong>Find Working Examples</strong></p>
<list><item>Locate similar working code in same codebase
</item>
<item>What works that's similar to what's broken?
</item>
</list>
</item>
<item><p><strong>Compare Against References</strong></p>
<list><item>If implementing pattern, read reference implementation COMPLETELY
</item>
<item>Don't skim - read every line
</item>
<item>Understand the pattern fully before applying
</item>
</list>
</item>
<item><p><strong>Identify Differences</strong></p>
<list><item>What's different between working and broken?
</item>
<item>List every difference, however small
</item>
<item>Don't assume "that can't matter"
</item>
</list>
</item>
<item><p><strong>Understand Dependencies</strong></p>
<list><item>What other components does this need?
</item>
<item>What settings, config, environment?
</item>
<item>What assumptions does it make?
</item>
</list>
</item>
</steps>
</section>
<section><title>Phase 3: Hypothesis and Testing</title>
<p><strong>Scientific method:</strong></p>
<steps><item><p><strong>Form Single Hypothesis</strong></p>
<list><item>State clearly: "I think X is the root cause because Y"
</item>
<item>Write it down
</item>
<item>Be specific, not vague
</item>
</list>
</item>
<item><p><strong>Test Minimally</strong></p>
<list><item>Make the SMALLEST possible change to test hypothesis
</item>
<item>One variable at a time
</item>
<item>Don't fix multiple things at once
</item>
</list>
</item>
<item><p><strong>Verify Before Continuing</strong></p>
<list><item>Did it work? Yes → Phase 4
</item>
<item>Didn't work? Form NEW hypothesis
</item>
<item>DON'T add more fixes on top
</item>
</list>
</item>
<item><p><strong>When You Don't Know</strong></p>
<list><item>Say "I don't understand X"
</item>
<item>Don't pretend to know
</item>
<item>Ask for help
</item>
<item>Research more
</item>
</list>
</item>
</steps>
</section>
<section><title>Phase 4: Implementation</title>
<p><strong>Fix the root cause, not the symptom:</strong></p>
<steps><item><p><strong>Create Failing Test Case</strong></p>
<list><item>Simplest possible reproduction
</item>
<item>Automated test if possible
</item>
<item>One-off test script if no framework
</item>
<item>MUST have before fixing
</item>
<item>Use the <code>superpowers:test-driven-development</code> skill for writing proper failing tests
</item>
</list>
</item>
<item><p><strong>Implement Single Fix</strong></p>
<list><item>Address the root cause identified
</item>
<item>ONE change at a time
</item>
<item>No "while I'm here" improvements
</item>
<item>No bundled refactoring
</item>
</list>
</item>
<item><p><strong>Verify Fix</strong></p>
<list><item>Test passes now?
</item>
<item>No other tests broken?
</item>
<item>Issue actually resolved?
</item>
<item>Use the <code>superpowers:verification-before-completion</code> skill before claiming success
</item>
</list>
</item>
<item><p><strong>If Fix Doesn't Work</strong></p>
<list><item>STOP
</item>
<item>Count: How many fixes have you tried?
</item>
<item>If &lt; 3: Return to Phase 1, re-analyze with new information
</item>
<item><strong>If ≥ 3: STOP and question the architecture (step 5 below)</strong>
</item>
<item>DON'T attempt Fix #4 without architectural discussion
</item>
</list>
</item>
<item><p><strong>If 3+ Fixes Failed: Question Architecture</strong></p>
<p><strong>Pattern indicating architectural problem:</strong></p>
<list><item>Each fix reveals new shared state/coupling/problem in different place
</item>
<item>Fixes require "massive refactoring" to implement
</item>
<item>Each fix creates new symptoms elsewhere
</item>
</list>
<p><strong>STOP and question fundamentals:</strong></p>
<list><item>Is this pattern fundamentally sound?
</item>
<item>Are we "sticking with it through sheer inertia"?
</item>
<item>Should we refactor architecture vs. continue fixing symptoms?
</item>
</list>
<p><strong>Discuss with your human partner before attempting more fixes</strong></p>
<p>This is NOT a failed hypothesis - this is a wrong architecture.</p>
</item>
</steps>
</section>
</section>
<section><title>Red Flags - STOP and Follow Process</title>
<p>If you catch yourself thinking:</p>
<list><item>"Quick fix for now, investigate later"
</item>
<item>"Just try changing X and see if it works"
</item>
<item>"Add multiple changes, run tests"
</item>
<item>"Skip the test, I'll manually verify"
</item>
<item>"It's probably X, let me fix that"
</item>
<item>"I don't fully understand but this might work"
</item>
<item>"Pattern says X but I'll adapt it differently"
</item>
<item>"Here are the main problems: [lists fixes without investigation]"
</item>
<item>Proposing solutions before tracing data flow
</item>
<item><strong>"One more fix attempt" (when already tried 2+)</strong>
</item>
<item><strong>Each fix reveals new problem in different place</strong>
</item>
</list>
<p><strong>ALL of these mean: STOP. Return to Phase 1.</strong></p>
<p><strong>If 3+ fixes failed:</strong> Question the architecture (see Phase 4.5)</p>
</section>
<section><title>your human partner's Signals You're Doing It Wrong</title>
<p><strong>Watch for these redirections:</strong></p>
<list><item>"Is that not happening?" - You assumed without verifying
</item>
<item>"Will it show us...?" - You should have added evidence gathering
</item>
<item>"Stop guessing" - You're proposing fixes without understanding
</item>
<item>"Ultra-think this" - Question fundamentals, not just symptoms
</item>
<item>"We're stuck?" (frustrated) - Your approach isn't working
</item>
</list>
<p><strong>When you see these:</strong> STOP. Return to Phase 1.</p>
</section>
<section><title>Common Rationalizations</title>
<table><thead><tr><th>Excuse</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"Issue is simple, don't need process"</td>
<td>Simple issues have root causes too. Process is fast for simple bugs.</td>
</tr>
<tr><td>"Emergency, no time for process"</td>
<td>Systematic debugging is FASTER than guess-and-check thrashing.</td>
</tr>
<tr><td>"Just try this first, then investigate"</td>
<td>First fix sets the pattern. Do it right from the start.</td>
</tr>
<tr><td>"I'll write test after confirming fix works"</td>
<td>Untested fixes don't stick. Test first proves it.</td>
</tr>
<tr><td>"Multiple fixes at once saves time"</td>
<td>Can't isolate what worked. Causes new bugs.</td>
</tr>
<tr><td>"Reference too long, I'll adapt the pattern"</td>
<td>Partial understanding guarantees bugs. Read it completely.</td>
</tr>
<tr><td>"I see the problem, let me fix it"</td>
<td>Seeing symptoms ≠ understanding root cause.</td>
</tr>
<tr><td>"One more fix attempt" (after 2+ failures)</td>
<td>3+ failures = architectural problem. Question pattern, don't fix again.</td>
</tr>
</tbody>
</table>
</section>
<section><title>Quick Reference</title>
<table><thead><tr><th>Phase</th>
<th>Key Activities</th>
<th>Success Criteria</th>
</tr>
</thead>
<tbody><tr><td><strong>1. Root Cause</strong></td>
<td>Read errors, reproduce, check changes, gather evidence</td>
<td>Understand WHAT and WHY</td>
</tr>
<tr><td><strong>2. Pattern</strong></td>
<td>Find working examples, compare</td>
<td>Identify differences</td>
</tr>
<tr><td><strong>3. Hypothesis</strong></td>
<td>Form theory, test minimally</td>
<td>Confirmed or new hypothesis</td>
</tr>
<tr><td><strong>4. Implementation</strong></td>
<td>Create test, fix, verify</td>
<td>Bug resolved, tests pass</td>
</tr>
</tbody>
</table>
</section>
<section><title>When Process Reveals "No Root Cause"</title>
<p>If systematic investigation reveals issue is truly environmental, timing-dependent, or external:</p>
<steps><item>You've completed the process
</item>
<item>Document what you investigated
</item>
<item>Implement appropriate handling (retry, timeout, error message)
</item>
<item>Add monitoring/logging for future investigation
</item>
</steps>
<p><strong>But:</strong> 95% of "no root cause" cases are incomplete investigation.</p>
</section>
<section><title>Supporting Techniques</title>
<p>These techniques are part of systematic debugging and available in this directory:</p>
<list><item><strong><code>root-cause-tracing.md</code></strong> - Trace bugs backward through call stack to find original trigger
</item>
<item><strong><code>defense-in-depth.md</code></strong> - Add validation at multiple layers after finding root cause
</item>
<item><strong><code>condition-based-waiting.md</code></strong> - Replace arbitrary timeouts with condition polling
</item>
</list>

</section>
</section>
</skill>
