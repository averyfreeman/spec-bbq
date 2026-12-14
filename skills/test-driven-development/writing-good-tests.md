<document id="writing-good-tests">
<when-to-load>Load when writing or changing tests, adding mocks, or adding test cleanup and helpers.</when-to-load>
<overview>
<p>A test exists to catch a specific break. Two principles govern every test:</p>
<law><![CDATA[1. Every test names the break it catches
2. Every test exercises the real thing]]></law>
<p>Strict TDD produces both. A test written first and watched failing against real code proves it can fail, and uses a mock only when the real dependency is slow or external.</p>
</overview>
<principle n="1" name="Name the Break">
<p>Before writing the test body, answer: what production change should make this test fail, and is that change a bug or an intentional decision? A good test catches a wrong branch, missing side effect, wrong argument, boundary case, or broken contract.</p>
<rule name="Derive expectations independently">Use literals and hand-checked fixtures. Prefer table-driven tests with literal want values. Expectations computed by the code under test or its helpers pass no matter what the code does.
<src lang="ts"><![CDATA[// ❌ Mirror assertion: the same builder computes both sides — always true
const expected = buildSearchQuery({ tag: 'urgent' });
expect(buildSearchQuery({ tag: 'urgent' })).toBe(expected);

// ✅ Hand-derived literal
expect(buildSearchQuery({ tag: 'urgent' })).toBe('tag:"urgent"');]]></src></rule>
<rule name="No change detectors">If only intentional decisions can fail a test (a constant value, exact wording, or private structure), it breaks on redesign and sleeps through bugs. Test behavior that depends on the decision: instead of expect(MAX_RETRIES).toBe(5), test that a failing call retries 5 times and never tries a 6th time.</rule>
<rule name="Behavior, not text">Asserting a script, skill, or config contains an exact line proves only that the source is the source. Run scripts with controlled inputs and assert outputs, side effects, or exit codes. Test agent instruction documents via consuming agent behavior (superpowers:writing-skills). Prose for humans earns no test.</rule>
<rule name="Your code, not the framework">Test your code's boundary contracts: routes registered, queries emitted, payloads produced. Upstream mechanics are the framework's tests (such as asserting a router calls a registered handler). When upstream behavior surprises you, add one narrow characterization test. Inside your code, constructors, getters, constants, and trivial forwarders earn tests only when they validate, normalize, default, derive, enforce, or cause side effects. Otherwise assert the first consumer-visible result.</rule>
<gate><![CDATA[BEFORE writing the test body:
  Name the production change that would make this test fail.
  Cannot name one            → redesign around an observable behavior
  "The source text changed"  → run the artifact and assert its effects
  Only intentional decisions → change detector; test the behavior
                               that depends on the decision
  Confirm the expected value is derived without the code under test.
  IF it reuses the code's logic or helpers:
    Replace it with a literal or hand-checked fixture]]></gate>
</principle>
<principle n="2" name="Exercise the Real Thing">
<rule name="The mock earns no assertions">A mock assertion passes when the mock exists and fails when absent. It says nothing about the real component. Assert real behavior. If you are checking the mock, unmock it or delete the assertion.
<src lang="ts"><![CDATA[// ✅ Real behavior
expect(screen.getByRole('navigation')).toBeInTheDocument();

// ❌ Mock existence
expect(screen.getByTestId('sidebar-mock')).toBeInTheDocument();]]></src>
Partner correction: "Are we testing the behavior of a mock?"</rule>
<rule name="Mock at the right level">Learn every side effect of the real method before replacing it. Mock the slow or external operation and keep what the test depends on real. When unsure, run against the real implementation first.
<src lang="ts"><![CDATA[// ❌ The mock swallows the config write that duplicate detection reads
vi.mock('ToolCatalog', () => ({
  discoverAndCacheTools: vi.fn().mockResolvedValue(undefined)
}));

// ✅ Mock only the slow server startup; the config write stays real
vi.mock('MCPServerManager');]]></src></rule>
<rule name="Make doubles specific">Assert arguments, call counts, or ordering when they are part of the contract. A fake accepting anything verifies nothing. Give each branch (success, error, malformed) its own fixture or spy so the wrong branch cannot pass.</rule>
<rule name="Mirror real data completely">Mock the complete real structure with all documented fields, not just the fields your test reads. Partial mocks hide failures when downstream code reads an omitted field.</rule>
<rule name="Production classes carry production methods only">Put test-only cleanup in test utilities, never as destroy() on a production class. If only tests call it or the class does not own the resource lifecycle, move it to a test utility.</rule>
<rule name="Prefer real components over complex mocks">Switch to an integration test with real components when mock setup outgrows test logic, mocks miss real methods, or tests break on mock changes. Partner question: "Do we need to be using a mock here?"</rule>
<gate><![CDATA[BEFORE adding a mock or test helper:
  List the real method's side effects; keep the ones the test
  depends on real — mock the slow/external level below them.
  Mock responses mirror the complete real structure.
  A method only tests call lives in test utilities, not production.
  About to assert on the mock itself?
    Unmock it or delete the assertion.]]></gate>
</principle>
<shipping>Complete means the TDD cycle: failing test, minimal implementation, refactor. Ship only the tests behavior needs. Trivial code and human prose earn none, and process-only tests cost maintenance forever.</shipping>
<mutation-check>
<p>Before finishing, mentally mutate production code. At least one test should fail for each mutation: wrong constant or argument, wrong branch handler, missing state change or side effect, empty or default return, or missing validation for zero, empty, nil, unauthorized, or malformed input. An uncaught mutation means unprotected behavior or a tautological test.</p>
</mutation-check>
<quick-ref>
<act when="Write any test" do="Name the break it catches: a bug, not a decision."/>
<act when="Build expected value" do="Derive by hand, never with code under test."/>
<act when="Test script or doc" do="Run it or test its consumer, never grep text."/>
<act when="Dependency test" do="Test your boundary contract, not framework mechanics."/>
<act when="Assert mocked element" do="Test the real component or unmock it."/>
<act when="Mock a method" do="Learn side effects and mock the slow or external level."/>
<act when="Build mock response" do="Mirror the complete real structure."/>
<act when="Test-only cleanup" do="Put it in test utilities."/>
<act when="Mock setup balloons" do="Switch to an integration test with real components."/>
<act when="Finish test file" do="Run the mutation check."/>
</quick-ref>
<warning-signs>
<flag>Setup and assertion share the same object, guaranteeing equality.</flag>
<flag>Test fails only via panic, crash, or missing selector.</flag>
<flag>Test fails on every intentional change, never on accidental breakage.</flag>
<flag>Expected values hide behind loops, builders, or helpers.</flag>
<flag>Test greps source text or asserts a removed symbol stays removed.</flag>
<flag>Test would still matter if only the framework remained.</flag>
<flag>Test exists for coverage, checking no side effect or outcome.</flag>
<flag>Assertion checks a *-mock test ID or fails when mock is removed.</flag>
<flag>Production method is called only from test files.</flag>
<flag>Mock setup exceeds half the test, or you cannot explain why the mock is needed.</flag>
<flag>Mocking "just to be safe".</flag>
</warning-signs>
</document>
