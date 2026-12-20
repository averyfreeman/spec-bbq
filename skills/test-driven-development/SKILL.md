---
name: test-driven-development
description: Use before writing implementation code for any feature or bugfix.
---

# Test Driven Development

## Overview

Write the test first. Watch it fail. Write minimal code to pass. If you did not watch the test fail, you do not know whether it tests the right thing. Violating the letter of these rules violates their spirit.

## When To Use

Always use TDD for new features, bug fixes, refactoring, and behavior changes. Ask your human partner before skipping TDD for throwaway prototypes, generated code, or configuration files. Thinking "skip TDD just this once" is rationalization.

## Rule: Iron Law

### Rule: Law

NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST

Wrote code before the test? Delete it and start over. Do not keep it as reference, adapt it, or look at it. Delete means delete. Implement fresh from tests.

## Red-Green-Refactor

digraph tdd_cycle { rankdir=LR; red [label="RED\nWrite failing test", shape=box, style=filled, fillcolor="#ffcccc"]; verify_red [label="Verify fails\ncorrectly", shape=diamond]; green [label="GREEN\nMinimal code", shape=box, style=filled, fillcolor="#ccffcc"]; verify_green [label="Verify passes\nAll green", shape=diamond]; refactor [label="REFACTOR\nClean up", shape=box, style=filled, fillcolor="#ccccff"]; next [label="Next", shape=ellipse]; red -> verify_red; verify_red -> green [label="yes"]; verify_red -> red [label="wrong\nfailure"]; green -> verify_green; verify_green -> refactor [label="yes"]; verify_green -> green [label="no"]; refactor -> verify_green [label="stay\ngreen"]; verify_green -> next; next -> red; }

### RED

- **quality: good; lang: ts; note: Clear name, tests real behavior, one thing.:** test('retries failed operations 3 times', async () => { let attempts = 0; const operation = () => { attempts++; if (attempts < 3) throw new Error('fail'); return 'success'; }; const result = await retryOperation(operation); expect(result).toBe('success'); expect(attempts).toBe(3); });
- **quality: bad; lang: ts; note: Vague name, tests mock not real code.:** test('retry works', async () => { const mock = jest.fn() .mockRejectedValueOnce(new Error()) .mockRejectedValueOnce(new Error()) .mockResolvedValueOnce('success'); await retryOperation(mock); expect(mock).toHaveBeenCalledTimes(3); });
Requirements: one behavior, clear name, real code (mocks only when unavoidable).

### Verify RED

- **lang: bash:** npm test path/to/test.test.ts
Confirm the test fails (not errors), shows the expected failure message, and fails because the feature is missing (not a typo). If it passes, you are testing existing behavior: fix the test. If it errors, fix the error and re-run.

### GREEN

- **quality: good; lang: ts; note: Just enough to pass.:** async function retryOperation<T>(fn: () => Promise<T>): Promise<T> { for (let i = 0; i < 3; i++) { try { return await fn(); } catch (e) { if (i === 2) throw e; } } throw new Error('unreachable'); }
- **quality: bad; lang: ts; note: Over-engineered.:** async function retryOperation<T>( fn: () => Promise<T>, options?: { maxRetries?: number; backoff?: 'linear' | 'exponential'; onRetry?: (attempt: number) => void; } ): Promise<T> { // YAGNI }
Do not add extra features, refactor other code, or improve beyond the test.

### Verify GREEN

- **lang: bash:** npm test path/to/test.test.ts
Confirm the test passes, all other tests pass, and output has no errors or warnings. If the test fails, fix code, not the test. If other tests fail, fix them now.

Run the project's full test suite (bare pytest, npm test, cargo test) before calling work done, even if your task named one file. Task scope bounds the deliverable, not verification. Report every failure by name, even failures you did not cause. Omitting a red test falsifies your report.

### REFACTOR

Remove duplication, improve names, and extract helpers. Keep tests green and add no behavior.

### Repeat

## Good Tests

### Minimal

### Clear

### Shows intent

- **file: writing-good-tests.md:** Read when writing or changing any test: name the production break before writing, assert real behavior (never mocks), keep test-only code in test utilities, and learn side effects before mocking.
## Rationalizations

| Excuse | Reality |
| :--- | :--- |

- **action: STOP. Delete code and start over with TDD.:** Code before test Test after implementation Test passes immediately Cannot explain why test failed Tests added "later" Rationalizing "just this once" "Already manually tested it" "Tests after achieve the same purpose" "Spirit not ritual" "Keep as reference" or "adapt existing code" "Spent X hours, deleting is wasteful" "TDD is dogmatic, I am pragmatic" "This is different because..."
## Bugfix Example

- **lang: ts; stage: RED:** test('rejects empty email', async () => { const result = await submitForm({ email: '' }); expect(result.error).toBe('Email required'); });
- **lang: bash; stage: Verify RED:** $ npm test FAIL: expected 'Email required', got undefined
- **lang: ts; stage: GREEN:** function submitForm(data: FormData) { if (!data.email?.trim()) { return { error: 'Email required' }; } // ... }
- **lang: bash; stage: Verify GREEN:** $ npm test PASS
REFACTOR: Extract validation for multiple fields if needed.

## When Stuck

- problem: Do not know how to test; solution: Write wished-for API, write assertion first, or ask your human partner.
- problem: Test too complicated; solution: Design is too complicated. Simplify the interface.
- problem: Must mock everything; solution: Code is too coupled. Use dependency injection.
- problem: Test setup huge; solution: Extract helpers. If still complex, simplify design.
## Debugging

When you find a bug, write a failing test reproducing it and follow TDD. Never fix bugs without a test.

## Rule: Final Rule

### Rule: Law

Production code → test exists and failed first Otherwise → not TDD

No exceptions without your human partner's permission.
