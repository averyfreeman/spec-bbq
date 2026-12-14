---
name: test-driven-development
description: Use before writing implementation code for any feature or bugfix.
---

<skill name="test-driven-development">
<overview>
<p>Write the test first. Watch it fail. Write minimal code to pass. If you did not watch the test fail, you do not know whether it tests the right thing. Violating the letter of these rules violates their spirit.</p>
</overview>
<when-to-use>
<p>Always use TDD for new features, bug fixes, refactoring, and behavior changes. Ask your human partner before skipping TDD for throwaway prototypes, generated code, or configuration files. Thinking "skip TDD just this once" is rationalization.</p>
</when-to-use>
<iron-law>
<law><![CDATA[NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST]]></law>
<p>Wrote code before the test? Delete it and start over. Do not keep it as reference, adapt it, or look at it. Delete means delete. Implement fresh from tests.</p>
</iron-law>
<cycle name="Red-Green-Refactor">
<dot><![CDATA[digraph tdd_cycle {
    rankdir=LR;
    red [label="RED\nWrite failing test", shape=box, style=filled, fillcolor="#ffcccc"];
    verify_red [label="Verify fails\ncorrectly", shape=diamond];
    green [label="GREEN\nMinimal code", shape=box, style=filled, fillcolor="#ccffcc"];
    verify_green [label="Verify passes\nAll green", shape=diamond];
    refactor [label="REFACTOR\nClean up", shape=box, style=filled, fillcolor="#ccccff"];
    next [label="Next", shape=ellipse];
    red -> verify_red;
    verify_red -> green [label="yes"];
    verify_red -> red [label="wrong\nfailure"];
    green -> verify_green;
    verify_green -> refactor [label="yes"];
    verify_green -> green [label="no"];
    refactor -> verify_green [label="stay\ngreen"];
    verify_green -> next;
    next -> red;
}]]></dot>
<phase name="RED" goal="Write one minimal failing test showing expected behavior.">
<ex quality="good" lang="ts" note="Clear name, tests real behavior, one thing."><![CDATA[test('retries failed operations 3 times', async () => {
  let attempts = 0;
  const operation = () => {
    attempts++;
    if (attempts < 3) throw new Error('fail');
    return 'success';
  };
  const result = await retryOperation(operation);
  expect(result).toBe('success');
  expect(attempts).toBe(3);
});]]></ex>
<ex quality="bad" lang="ts" note="Vague name, tests mock not real code."><![CDATA[test('retry works', async () => {
  const mock = jest.fn()
    .mockRejectedValueOnce(new Error())
    .mockRejectedValueOnce(new Error())
    .mockResolvedValueOnce('success');
  await retryOperation(mock);
  expect(mock).toHaveBeenCalledTimes(3);
});]]></ex>
<p>Requirements: one behavior, clear name, real code (mocks only when unavoidable).</p>
</phase>
<phase name="Verify RED" goal="Mandatory. Never skip.">
<src lang="bash"><![CDATA[npm test path/to/test.test.ts]]></src>
<p>Confirm the test fails (not errors), shows the expected failure message, and fails because the feature is missing (not a typo). If it passes, you are testing existing behavior: fix the test. If it errors, fix the error and re-run.</p>
</phase>
<phase name="GREEN" goal="Write the simplest code that passes.">
<ex quality="good" lang="ts" note="Just enough to pass."><![CDATA[async function retryOperation<T>(fn: () => Promise<T>): Promise<T> {
  for (let i = 0; i < 3; i++) {
    try {
      return await fn();
    } catch (e) {
      if (i === 2) throw e;
    }
  }
  throw new Error('unreachable');
}]]></ex>
<ex quality="bad" lang="ts" note="Over-engineered."><![CDATA[async function retryOperation<T>(
  fn: () => Promise<T>,
  options?: {
    maxRetries?: number;
    backoff?: 'linear' | 'exponential';
    onRetry?: (attempt: number) => void;
  }
): Promise<T> {
  // YAGNI
}]]></ex>
<p>Do not add extra features, refactor other code, or improve beyond the test.</p>
</phase>
<phase name="Verify GREEN" goal="Mandatory.">
<src lang="bash"><![CDATA[npm test path/to/test.test.ts]]></src>
<p>Confirm the test passes, all other tests pass, and output has no errors or warnings. If the test fails, fix code, not the test. If other tests fail, fix them now.</p>
<p>Run the project's full test suite (bare pytest, npm test, cargo test) before calling work done, even if your task named one file. Task scope bounds the deliverable, not verification. Report every failure by name, even failures you did not cause. Omitting a red test falsifies your report.</p>
</phase>
<phase name="REFACTOR" goal="Clean up only after green.">Remove duplication, improve names, and extract helpers. Keep tests green and add no behavior.</phase>
<phase name="Repeat" goal="Write the next failing test for the next behavior."/>
</cycle>
<good-tests>
<quality name="Minimal" good="One thing. Split if name contains 'and'." bad="test('validates email and domain and whitespace')"/>
<quality name="Clear" good="Name describes behavior." bad="test('test1')"/>
<quality name="Shows intent" good="Demonstrates desired API." bad="Obscures what code should do."/>
<ref file="writing-good-tests.md">Read when writing or changing any test: name the production break before writing, assert real behavior (never mocks), keep test-only code in test utilities, and learn side effects before mocking.</ref>
</good-tests>
<rationalizations>
<excuse claim="Too simple to test" reality="Simple code breaks. Writing a test takes 30 seconds."/>
<excuse claim="I will test after" reality="Tests written after pass immediately and prove nothing. They may test implementation or miss edge cases. Test-first proves the test catches the bug."/>
<excuse claim="Tests after achieve same goal (spirit not ritual)" reality="Tests-after ask what code does. Tests-first ask what code should do. Tests-after are biased by existing code and give coverage without proof."/>
<excuse claim="Already manually tested" reality="Manual testing is ad-hoc, unrecorded, non-repeatable, and drops edge cases under pressure. Automated tests run identically every time."/>
<excuse claim="Deleting X hours is wasteful" reality="Sunk cost fallacy. Time is already spent. Rewriting with TDD gives high confidence. Keeping untrusted code is the waste."/>
<excuse claim="Keep as reference, write tests first" reality="You will adapt it, which is testing after. Delete means delete."/>
<excuse claim="Need to explore first" reality="Explore, then discard exploration and start with TDD."/>
<excuse claim="Test hard to write" reality="Listen to the test. Hard to test means hard to use."/>
<excuse claim="TDD slows me down" reality="TDD catches bugs before commit, prevents regressions, and enables safe refactoring. Shortcuts cause slower production debugging."/>
<excuse claim="Manual test is faster" reality="Manual tests miss edge cases and must be repeated after every change."/>
<excuse claim="Existing code has no tests" reality="You are improving it. Add tests for existing code."/>
</rationalizations>
<red-flags action="STOP. Delete code and start over with TDD.">
<flag>Code before test</flag>
<flag>Test after implementation</flag>
<flag>Test passes immediately</flag>
<flag>Cannot explain why test failed</flag>
<flag>Tests added "later"</flag>
<flag>Rationalizing "just this once"</flag>
<flag>"Already manually tested it"</flag>
<flag>"Tests after achieve the same purpose"</flag>
<flag>"Spirit not ritual"</flag>
<flag>"Keep as reference" or "adapt existing code"</flag>
<flag>"Spent X hours, deleting is wasteful"</flag>
<flag>"TDD is dogmatic, I am pragmatic"</flag>
<flag>"This is different because..."</flag>
</red-flags>
<bugfix-example bug="Empty email accepted">
<src lang="ts" stage="RED"><![CDATA[test('rejects empty email', async () => {
  const result = await submitForm({ email: '' });
  expect(result.error).toBe('Email required');
});]]></src>
<src lang="bash" stage="Verify RED"><![CDATA[$ npm test
FAIL: expected 'Email required', got undefined]]></src>
<src lang="ts" stage="GREEN"><![CDATA[function submitForm(data: FormData) {
  if (!data.email?.trim()) {
    return { error: 'Email required' };
  }
  // ...
}]]></src>
<src lang="bash" stage="Verify GREEN"><![CDATA[$ npm test
PASS]]></src>
<p>REFACTOR: Extract validation for multiple fields if needed.</p>
</bugfix-example>
<checklist rule="Check all boxes before completion. Any unchecked box means you skipped TDD and must start over.">
<check>Every new function or method has a test.</check>
<check>Watched each test fail before implementing.</check>
<check>Each test failed for the expected reason (missing feature, not typo).</check>
<check>Wrote minimal code to pass each test.</check>
<check>All tests pass with clean output (no errors or warnings).</check>
<check>Tests use real code (mocks only if unavoidable) and cover edge cases and errors.</check>
</checklist>
<when-stuck>
<stuck problem="Do not know how to test" solution="Write wished-for API, write assertion first, or ask your human partner."/>
<stuck problem="Test too complicated" solution="Design is too complicated. Simplify the interface."/>
<stuck problem="Must mock everything" solution="Code is too coupled. Use dependency injection."/>
<stuck problem="Test setup huge" solution="Extract helpers. If still complex, simplify design."/>
</when-stuck>
<debugging>When you find a bug, write a failing test reproducing it and follow TDD. Never fix bugs without a test.</debugging>
<final-rule>
<law><![CDATA[Production code → test exists and failed first
Otherwise → not TDD]]></law>
<p>No exceptions without your human partner's permission.</p>
</final-rule>
</skill>
