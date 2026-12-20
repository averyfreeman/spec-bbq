---
name: verification-before-completion
description: Use before claiming work is complete, fixed, or passing, and before commits or PRs. Run verification and confirm output first.
---

# Verification Before Completion

## Overview

Evidence before claims, always. Violating the letter of this rule violates its spirit.

## Rule: Iron Law

### Rule: Law

NO COMPLETION CLAIMS WITHOUT FRESH VERIFICATION EVIDENCE

Never claim a check passes unless you ran its command in this turn.

## Gate

BEFORE claiming status or expressing satisfaction: 1. IDENTIFY: What command proves this claim? 2. RUN: Execute the FULL command (fresh, complete) 3. READ: Full output, exit code, failure count 4. VERIFY: Output confirms claim? NO: state actual status with evidence. YES: state claim WITH evidence. 5. ONLY THEN: Make the claim Skip any step = lying, not verifying

## Failures

- claim: Tests pass; requires: 0 failures in output; insufficient: Previous run or 'should pass'
- claim: Linter clean; requires: 0 errors in output; insufficient: Partial check or extrapolation
- claim: Build succeeds; requires: Build exits 0; insufficient: Linter pass or clean logs
- claim: Bug fixed; requires: Symptom test passes; insufficient: Code changed, assumed fixed
- claim: Regression test works; requires: Red-green verified; insufficient: Test passes once
- claim: Agent completed; requires: VCS diff shows changes; insufficient: Agent reports 'success'
- claim: Requirements met; requires: Line-by-line checklist; insufficient: Tests passing alone
- **action: STOP and verify.:** Using "should", "probably", or "seems to" Satisfaction before verification ("Great!", "Perfect!", "Done!") Committing, pushing, or opening a PR unverified Trusting agent success reports or partial verification Thinking "just this once" or rushing while tired Any wording implying success without fresh verification
## Rationalizations

| Excuse | Reality |
| :--- | :--- |

## Patterns

- name: Tests; good: Run test command, see 34/34 pass, say 'All tests pass'; bad: 'Should pass now' / 'Looks correct'
- name: Regression (Red-Green); good: Write, run (pass), revert fix, run (MUST FAIL), restore, run (pass); bad: Claiming a regression test without red-green verification
- name: Build; good: Run build, see exit 0, say 'Build passes'; bad: 'Linter passed' (linter does not compile)
- name: Requirements; good: Re-read plan, checklist each item, report gaps or completion; bad: 'Tests pass, phase complete'
- name: Agent delegation; good: Check VCS diff, verify changes, report actual state; bad: Trusting agent report
Apply before any completion claim, satisfaction remark, positive state statement, commit, PR, next task, or agent delegation. Covers exact phrases, paraphrases, synonyms, and any implied success.
