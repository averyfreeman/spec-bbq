---
name: systematic-debugging
description: Use before proposing any fix for a bug, test failure, or unexpected behavior.
---

# Systematic Debugging

## Overview

Always find the root cause before you attempt a fix. Symptom fixes fail. Violating the letter of this process violates the spirit of debugging.

## Rule: Iron Law

### Rule: Law

NO FIXES WITHOUT ROOT CAUSE INVESTIGATION FIRST

Do not propose fixes before completing Phase 1.

## When To Use

Use for any technical issue: test failures, production bugs, unexpected behavior, performance problems, build failures, and integration issues.

Use especially under time pressure, when one quick fix seems obvious, when previous fixes failed, or when you do not fully understand the issue.

Never skip for simple issues (they have root causes too), when hurried (rushing causes rework), or when someone wants a fix now (systematic beats thrashing).

## Phases

### Root Cause Investigation

#### 1.

Read every error, warning, and full stack trace. Note line numbers, file paths, and error codes. Errors often contain the exact solution.

#### 2.

Trigger the issue reliably and record exact steps. Check if it happens every time. If not reproducible, gather more data instead of guessing.

#### 3.

Inspect git diff, recent commits, new dependencies, config changes, and environment differences.

#### 4.

When a system spans multiple components (CI, build, signing, or API, service, database), add diagnostic instrumentation before proposing fixes.

For EACH component boundary: - Log what data enters component - Log what data exits component - Verify environment/config propagation - Check state at each layer Run once to gather evidence showing WHERE it breaks, THEN analyze and investigate that component.

- **lang: bash:** # Layer 1: Workflow echo "=== Secrets available in workflow: ===" echo "IDENTITY: $([ -n "${IDENTITY:-}" ] && echo SET || echo UNSET)" # Layer 2: Build script echo "=== Env vars in build script: ===" printenv IDENTITY >/dev/null 2>&1 && echo "IDENTITY in environment" || echo "IDENTITY not in environment" # Layer 3: Signing script echo "=== Keychain state: ===" security list-keychains security find-identity -v # Layer 4: Actual signing codesign --sign "$IDENTITY" --verbose=4 "$APP"
This reveals which boundary fails (secrets to workflow succeeds, workflow to build fails).

#### 5.

When an error occurs deep in the call stack, read root-cause-tracing.md in this directory. Find where the bad value starts and what passed it. Trace up to the source and fix there, not at the symptom.

### Pattern Analysis

#### 1.

Locate similar working code in the same codebase.

#### 2.

Read reference implementations completely. Read every line instead of skimming.

#### 3.

List every difference between working and broken code. Never assume a small difference cannot matter.

#### 4.

List required components, settings, config, environment state, and assumptions.

### Hypothesis and Testing

#### 1.

State specifically: "I think X is the root cause because Y."

#### 2.

Make the smallest change to test one variable at a time.

#### 3.

If it works, go to Phase 4. If not, form a new hypothesis. Never stack fixes.

#### 4.

Say "I do not understand X." Ask for help or research more instead of guessing.

### Implementation

#### 1.

Write the simplest reproduction before fixing (automated test or one-off script). Use test-driven-development.

#### 2.

Address the root cause with one change. Skip unrelated improvements and bundled refactoring.

#### 3.

Confirm the test passes, no other tests break, and the issue is resolved. Use verification-before-completion before claiming success.

#### 4.

Stop and count attempts. If fewer than 3, return to Phase 1 with the new data. If 3 or more, stop and question the architecture (Step 5). Never try Fix #4 without architectural discussion.

#### 5.

Architectural failure signs: each fix exposes new shared state or coupling elsewhere, requires massive refactoring, or creates new symptoms. Ask whether the pattern is sound, whether you keep it only from inertia, and whether to refactor architecture instead of fixing symptoms. Discuss with your human partner first. This is a wrong architecture, not a failed hypothesis.

- **action: STOP and return to Phase 1. After 3+ failed fixes, question architecture (Phase 4.5).:** "Quick fix for now, investigate later" "Just try changing X and see if it works" "Add multiple changes, run tests" "Skip the test, I will manually verify" "It is probably X, let me fix that" "I do not fully understand, but this might work" "Pattern says X, but I will adapt it differently" "Here are the main problems: [fixes without investigation]" Proposing solutions before tracing data flow "One more fix attempt" after 2+ failures Each fix reveals a new problem elsewhere
## Partner Signals

- quote: Is that not happening?; meaning: You assumed without verifying.
- quote: Will it show us...?; meaning: You needed evidence gathering.
- quote: Stop guessing; meaning: You proposed fixes without understanding.
- quote: Ultra-think this; meaning: Question fundamentals, not symptoms.
- quote: We're stuck?; meaning: Your approach is not working.
## Rationalizations

| Excuse | Reality |
| :--- | :--- |

## Quick Ref

- phase: 1. Root Cause; activities: Read errors, reproduce, check changes, gather evidence; criteria: Understand what fails and why
- phase: 2. Pattern; activities: Find working examples, compare; criteria: Identify differences
- phase: 3. Hypothesis; activities: Form theory, test minimally; criteria: Confirmed or new hypothesis
- phase: 4. Implementation; activities: Create test, fix, verify; criteria: Bug resolved, tests pass
## No Root Cause

If investigation proves the issue is environmental, timing-dependent, or external: record completed steps, document findings, add handling (retry, timeout, clear error), and add monitoring. Note: 95% of "no root cause" cases are incomplete investigations.

## Supporting Techniques

- **file: root-cause-tracing.md:** Trace bugs backward through the call stack to the original trigger.
- **file: defense-in-depth.md:** Add validation at multiple layers after finding root cause.
- **file: condition-based-waiting.md:** Replace arbitrary timeouts with condition polling.
