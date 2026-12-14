---
name: test-driven-development
description: Use when implementing any feature or bugfix, before writing implementation code
---

<skill name="test-driven-development">
<section><title>Test-Driven Development (TDD)</title>
<section><title>Overview</title>
<p>Write the test first. Watch it fail. Write minimal code to pass.</p>
<p><strong>Core principle:</strong> If you didn't watch the test fail, you don't know if it tests the right thing.</p>
<p><strong>Violating the letter of the rules is violating the spirit of the rules.</strong></p>
</section>
<section><title>When to use</title>
<p><strong>Always:</strong></p>
<list><item>New features
</item>
<item>Bug fixes
</item>
<item>Refactoring
</item>
<item>Behavior changes
</item>
</list>
<p><strong>Exceptions (ask your human partner):</strong></p>
<list><item>Throwaway prototypes
</item>
<item>Generated code
</item>
<item>Configuration files
</item>
</list>
<p>Thinking "skip TDD just this once"? Stop. That's rationalization.</p>
</section>
<section><title>The Iron Law</title>
<code><![CDATA[NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST
]]></code><p>Write code before the test? Delete it. Start over.</p>
<p><strong>No exceptions:</strong></p>
<list><item>Don't keep it as "reference"
</item>
<item>Don't "adapt" it while writing tests
</item>
<item>Don't look at it
</item>
<item>Delete means delete
</item>
</list>
<p>Implement fresh from tests. Period.</p>
</section>
<section><title>Red-Green-Refactor</title>
<code lang="dot"><![CDATA[digraph tdd_cycle {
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
}
]]></code><section><title>RED - Write Failing Test</title>
<p>Write one minimal test showing what should happen.</p>
<template><![CDATA[<Good>
```typescript
test('retries failed operations 3 times', async () => {
  let attempts = 0;
  const operation = () => {
    attempts++;
    if (attempts < 3) throw new Error('fail');
    return 'success';
  };
]]></template><p>const result = await retryOperation(operation);</p>
<p>expect(result).toBe('success');
expect(attempts).toBe(3);
});</p>
<code><![CDATA[Clear name, tests real behavior, one thing
</Good>

<Bad>
```typescript
test('retry works', async () => {
  const mock = jest.fn()
    .mockRejectedValueOnce(new Error())
    .mockRejectedValueOnce(new Error())
    .mockResolvedValueOnce('success');
  await retryOperation(mock);
  expect(mock).toHaveBeenCalledTimes(3);
});
]]></code><p>Vague name, tests mock not code
&lt;/Bad&gt;</p>
<p><strong>Requirements:</strong></p>
<list><item>One behavior
</item>
<item>Clear name
</item>
<item>Real code (no mocks unless unavoidable)
</item>
</list>
</section>
<section><title>Verify RED - Watch It Fail</title>
<p><strong>MANDATORY. Never skip.</strong></p>
<code lang="bash"><![CDATA[npm test path/to/test.test.ts
]]></code><p>Confirm:</p>
<list><item>Test fails (not errors)
</item>
<item>Failure message is expected
</item>
<item>Fails because feature missing (not typos)
</item>
</list>
<p><strong>Test passes?</strong> You're testing existing behavior. Fix test.</p>
<p><strong>Test errors?</strong> Fix error, re-run until it fails correctly.</p>
</section>
<section><title>GREEN - Minimal Code</title>
<p>Write simplest code to pass the test.</p>
<template><![CDATA[<Good>
```typescript
async function retryOperation<T>(fn: () => Promise<T>): Promise<T> {
  for (let i = 0; i < 3; i++) {
    try {
      return await fn();
    } catch (e) {
      if (i === 2) throw e;
    }
  }
  throw new Error('unreachable');
}
```
Just enough to pass
</Good>
]]></template><template><![CDATA[<Bad>
```typescript
async function retryOperation<T>(
  fn: () => Promise<T>,
  options?: {
    maxRetries?: number;
    backoff?: 'linear' | 'exponential';
    onRetry?: (attempt: number) => void;
  }
): Promise<T> {
  // YAGNI
}
```
Over-engineered
</Bad>
]]></template><p>Don't add features, refactor other code, or "improve" beyond the test.</p>
</section>
<section><title>Verify GREEN - Watch It Pass</title>
<p><strong>MANDATORY.</strong></p>
<code lang="bash"><![CDATA[npm test path/to/test.test.ts
]]></code><p>Confirm:</p>
<list><item>Test passes
</item>
<item>Other tests still pass
</item>
<item>Output pristine (no errors, warnings)
</item>
</list>
<p><strong>Test fails?</strong> Fix code, not test.</p>
<p><strong>Other tests fail?</strong> Fix now.</p>
<p><strong>"Other tests" means the project's suite, not just your file.</strong> A
green run of the test you wrote is not a green suite. Before you call
the change done, run the project's test command (bare <code>pytest</code>,
<code>npm test</code>, <code>cargo test</code> — whatever the repo uses) even when your task
named only one test file. A scope statement in your task bounds the
deliverable, not your verification. Any failure that run shows —
including one you didn't cause — goes in your report by name; a red
test you watched scroll past and didn't mention is a report falsified
by omission.</p>
</section>
<section><title>REFACTOR - Clean Up</title>
<p>After green only:</p>
<list><item>Remove duplication
</item>
<item>Improve names
</item>
<item>Extract helpers
</item>
</list>
<p>Keep tests green. Don't add behavior.</p>
</section>
<section><title>Repeat</title>
<p>Next failing test for next feature.</p>
</section>
</section>
<section><title>Good Tests</title>
<table><thead><tr><th>Quality</th>
<th>Good</th>
<th>Bad</th>
</tr>
</thead>
<tbody><tr><td><strong>Minimal</strong></td>
<td>One thing. "and" in name? Split it.</td>
<td><code>test('validates email and domain and whitespace')</code></td>
</tr>
<tr><td><strong>Clear</strong></td>
<td>Name describes behavior</td>
<td><code>test('test1')</code></td>
</tr>
<tr><td><strong>Shows intent</strong></td>
<td>Demonstrates desired API</td>
<td>Obscures what code should do</td>
</tr>
</tbody>
</table>
<p>When writing or changing any test, read <link href="writing-good-tests.md">writing-good-tests.md</link> for the rules that keep tests honest:</p>
<list><item>Name the production change that would make the test fail — before writing it
</item>
<item>Assert on real behavior, never on mock behavior
</item>
<item>Keep test-only code in test utilities, out of production classes
</item>
<item>Understand a dependency's side effects before mocking it
</item>
</list>
</section>
<section><title>Common Rationalizations</title>
<table><thead><tr><th>Excuse</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"Too simple to test"</td>
<td>Simple code breaks. Test takes 30 seconds.</td>
</tr>
<tr><td>"I'll test after"</td>
<td>Tests written after pass immediately — which proves nothing. They may test the wrong thing, test the implementation instead of the behavior, or miss the edge case you forgot. You never watched it fail, so you never proved it can catch the bug. Test-first forces that failure.</td>
</tr>
<tr><td>"Tests after achieve same goals (spirit not ritual)"</td>
<td>Tests-after answer "what does this do?"; tests-first answer "what should this do?" Tests written after are biased by the code you already wrote — you verify the cases you remembered, not the ones you'd have discovered. Coverage without proof the tests work.</td>
</tr>
<tr><td>"Already manually tested"</td>
<td>Manual testing is ad-hoc: no record of what you covered, no way to re-run it when the code changes, easy to forget cases under pressure. "Worked when I tried it" ≠ comprehensive. Automated tests run the same way every time.</td>
</tr>
<tr><td>"Deleting X hours is wasteful"</td>
<td>Sunk cost fallacy — that time is already spent either way. The real choice: rewrite with TDD (high confidence) vs. keep it and bolt tests on after (low confidence, likely bugs). Keeping code you can't trust is the waste.</td>
</tr>
<tr><td>"Keep as reference, write tests first"</td>
<td>You'll adapt it. That's testing after. Delete means delete.</td>
</tr>
<tr><td>"Need to explore first"</td>
<td>Fine. Throw away exploration, start with TDD.</td>
</tr>
<tr><td>"Test hard = design unclear"</td>
<td>Listen to test. Hard to test = hard to use.</td>
</tr>
<tr><td>"TDD will slow me down"</td>
<td>TDD IS the pragmatic path: catches bugs before commit, prevents regressions, lets you refactor without fear. "Pragmatic" shortcuts mean debugging in production — slower, not faster.</td>
</tr>
<tr><td>"Manual test faster"</td>
<td>Manual doesn't prove edge cases. You'll re-test every change.</td>
</tr>
<tr><td>"Existing code has no tests"</td>
<td>You're improving it. Add tests for existing code.</td>
</tr>
</tbody>
</table>
</section>
<section><title>Red Flags - STOP and Start Over</title>
<list><item>Code before test
</item>
<item>Test after implementation
</item>
<item>Test passes immediately
</item>
<item>Can't explain why test failed
</item>
<item>Tests added "later"
</item>
<item>Rationalizing "just this once"
</item>
<item>"I already manually tested it"
</item>
<item>"Tests after achieve the same purpose"
</item>
<item>"It's about spirit not ritual"
</item>
<item>"Keep as reference" or "adapt existing code"
</item>
<item>"Already spent X hours, deleting is wasteful"
</item>
<item>"TDD is dogmatic, I'm being pragmatic"
</item>
<item>"This is different because..."
</item>
</list>
<p><strong>All of these mean: Delete code. Start over with TDD.</strong></p>
</section>
<section><title>Example: Bug Fix</title>
<p><strong>Bug:</strong> Empty email accepted</p>
<p><strong>RED</strong></p>
<code lang="typescript"><![CDATA[test('rejects empty email', async () => {
  const result = await submitForm({ email: '' });
  expect(result.error).toBe('Email required');
});
]]></code><p><strong>Verify RED</strong></p>
<code lang="bash"><![CDATA[$ npm test
FAIL: expected 'Email required', got undefined
]]></code><p><strong>GREEN</strong></p>
<code lang="typescript"><![CDATA[function submitForm(data: FormData) {
  if (!data.email?.trim()) {
    return { error: 'Email required' };
  }
  // ...
}
]]></code><p><strong>Verify GREEN</strong></p>
<code lang="bash"><![CDATA[$ npm test
PASS
]]></code><p><strong>REFACTOR</strong>
Extract validation for multiple fields if needed.</p>
</section>
<section><title>Verification Checklist</title>
<p>Before marking work complete:</p>
<list><item>[ ] Every new function/method has a test
</item>
<item>[ ] Watched each test fail before implementing
</item>
<item>[ ] Each test failed for expected reason (feature missing, not typo)
</item>
<item>[ ] Wrote minimal code to pass each test
</item>
<item>[ ] All tests pass
</item>
<item>[ ] Output pristine (no errors, warnings)
</item>
<item>[ ] Tests use real code (mocks only if unavoidable)
</item>
<item>[ ] Edge cases and errors covered
</item>
</list>
<p>Can't check all boxes? You skipped TDD. Start over.</p>
</section>
<section><title>When Stuck</title>
<table><thead><tr><th>Problem</th>
<th>Solution</th>
</tr>
</thead>
<tbody><tr><td>Don't know how to test</td>
<td>Write wished-for API. Write assertion first. Ask your human partner.</td>
</tr>
<tr><td>Test too complicated</td>
<td>Design too complicated. Simplify interface.</td>
</tr>
<tr><td>Must mock everything</td>
<td>Code too coupled. Use dependency injection.</td>
</tr>
<tr><td>Test setup huge</td>
<td>Extract helpers. Still complex? Simplify design.</td>
</tr>
</tbody>
</table>
</section>
<section><title>Debugging Integration</title>
<p>Bug found? Write failing test reproducing it. Follow TDD cycle. Test proves fix and prevents regression.</p>
<p>Never fix bugs without a test.</p>
</section>
<section><title>Final Rule</title>
<code><![CDATA[Production code → test exists and failed first
Otherwise → not TDD
]]></code><p>No exceptions without your human partner's permission.</p>

</section>
</section>
</skill>
