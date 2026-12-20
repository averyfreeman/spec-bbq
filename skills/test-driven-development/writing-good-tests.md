# Writing Good Tests

## Root

### Document

Load when writing or changing tests, adding mocks, or adding test cleanup and helpers.

#### Overview

A test exists to catch a specific break. Two principles govern every test:

##### Rule: Law

1. Every test names the break it catches 2. Every test exercises the real thing

Strict TDD produces both. A test written first and watched failing against real code proves it can fail, and uses a mock only when the real dependency is slow or external.

#### Rule: Name the Break

Before writing the test body, answer: what production change should make this test fail, and is that change a bug or an intentional decision? A good test catches a wrong branch, missing side effect, wrong argument, boundary case, or broken contract.

##### Rule: Derive expectations independently

Use literals and hand-checked fixtures. Prefer table-driven tests with literal want values. Expectations computed by the code under test or its helpers pass no matter what the code does.

- **lang: ts:** // ❌ Mirror assertion: the same builder computes both sides — always true const expected = buildSearchQuery({ tag: 'urgent' }); expect(buildSearchQuery({ tag: 'urgent' })).toBe(expected); // ✅ Hand-derived literal expect(buildSearchQuery({ tag: 'urgent' })).toBe('tag:"urgent"');
##### Rule: No change detectors

If only intentional decisions can fail a test (a constant value, exact wording, or private structure), it breaks on redesign and sleeps through bugs. Test behavior that depends on the decision: instead of expect(MAX_RETRIES).toBe(5), test that a failing call retries 5 times and never tries a 6th time.

##### Rule: Behavior, not text

Asserting a script, skill, or config contains an exact line proves only that the source is the source. Run scripts with controlled inputs and assert outputs, side effects, or exit codes. Test agent instruction documents via consuming agent behavior (superpowers:writing-skills). Prose for humans earns no test.

##### Rule: Your code, not the framework

Test your code's boundary contracts: routes registered, queries emitted, payloads produced. Upstream mechanics are the framework's tests (such as asserting a router calls a registered handler). When upstream behavior surprises you, add one narrow characterization test. Inside your code, constructors, getters, constants, and trivial forwarders earn tests only when they validate, normalize, default, derive, enforce, or cause side effects. Otherwise assert the first consumer-visible result.

##### Gate

BEFORE writing the test body: Name the production change that would make this test fail. Cannot name one → redesign around an observable behavior "The source text changed" → run the artifact and assert its effects Only intentional decisions → change detector; test the behavior that depends on the decision Confirm the expected value is derived without the code under test. IF it reuses the code's logic or helpers: Replace it with a literal or hand-checked fixture

#### Rule: Exercise the Real Thing

##### Rule: The mock earns no assertions

A mock assertion passes when the mock exists and fails when absent. It says nothing about the real component. Assert real behavior. If you are checking the mock, unmock it or delete the assertion.

- **lang: ts:** // ✅ Real behavior expect(screen.getByRole('navigation')).toBeInTheDocument(); // ❌ Mock existence expect(screen.getByTestId('sidebar-mock')).toBeInTheDocument();
Partner correction: "Are we testing the behavior of a mock?"

##### Rule: Mock at the right level

Learn every side effect of the real method before replacing it. Mock the slow or external operation and keep what the test depends on real. When unsure, run against the real implementation first.

- **lang: ts:** // ❌ The mock swallows the config write that duplicate detection reads vi.mock('ToolCatalog', () => ({ discoverAndCacheTools: vi.fn().mockResolvedValue(undefined) })); // ✅ Mock only the slow server startup; the config write stays real vi.mock('MCPServerManager');
##### Rule: Make doubles specific

Assert arguments, call counts, or ordering when they are part of the contract. A fake accepting anything verifies nothing. Give each branch (success, error, malformed) its own fixture or spy so the wrong branch cannot pass.

##### Rule: Mirror real data completely

Mock the complete real structure with all documented fields, not just the fields your test reads. Partial mocks hide failures when downstream code reads an omitted field.

##### Rule: Production classes carry production methods only

Put test-only cleanup in test utilities, never as destroy() on a production class. If only tests call it or the class does not own the resource lifecycle, move it to a test utility.

##### Rule: Prefer real components over complex mocks

Switch to an integration test with real components when mock setup outgrows test logic, mocks miss real methods, or tests break on mock changes. Partner question: "Do we need to be using a mock here?"

##### Gate

BEFORE adding a mock or test helper: List the real method's side effects; keep the ones the test depends on real — mock the slow/external level below them. Mock responses mirror the complete real structure. A method only tests call lives in test utilities, not production. About to assert on the mock itself? Unmock it or delete the assertion.

Complete means the TDD cycle: failing test, minimal implementation, refactor. Ship only the tests behavior needs. Trivial code and human prose earn none, and process-only tests cost maintenance forever.

#### Mutation Check

Before finishing, mentally mutate production code. At least one test should fail for each mutation: wrong constant or argument, wrong branch handler, missing state change or side effect, empty or default return, or missing validation for zero, empty, nil, unauthorized, or malformed input. An uncaught mutation means unprotected behavior or a tautological test.

#### Quick Ref

- when: Write any test; do: Name the break it catches: a bug, not a decision.
- when: Build expected value; do: Derive by hand, never with code under test.
- when: Test script or doc; do: Run it or test its consumer, never grep text.
- when: Dependency test; do: Test your boundary contract, not framework mechanics.
- when: Assert mocked element; do: Test the real component or unmock it.
- when: Mock a method; do: Learn side effects and mock the slow or external level.
- when: Build mock response; do: Mirror the complete real structure.
- when: Test-only cleanup; do: Put it in test utilities.
- when: Mock setup balloons; do: Switch to an integration test with real components.
- when: Finish test file; do: Run the mutation check.
#### Warning Signs

- Setup and assertion share the same object, guaranteeing equality.
- Test fails only via panic, crash, or missing selector.
- Test fails on every intentional change, never on accidental breakage.
- Expected values hide behind loops, builders, or helpers.
- Test greps source text or asserts a removed symbol stays removed.
- Test would still matter if only the framework remained.
- Test exists for coverage, checking no side effect or outcome.
- Assertion checks a *-mock test ID or fails when mock is removed.
- Production method is called only from test files.
- Mock setup exceeds half the test, or you cannot explain why the mock is needed.
- Mocking "just to be safe".
