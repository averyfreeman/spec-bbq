<document>
<section><title>Writing Good Tests</title>
<p><strong>Load this reference when:</strong> writing or changing tests, adding mocks, or
adding cleanup/helper methods for tests.</p>
<section><title>Overview</title>
<p>A test exists to catch a specific break. Two principles govern everything
here:</p>
<code><![CDATA[1. Every test names the break it catches
2. Every test exercises the real thing
]]></code><p>Strict TDD produces both naturally: a test written first and watched
failing against real code has already proven it can fail, and only earns
a mock when the real dependency proves slow or external.</p>
</section>
<section><title>Principle 1: Name the Break</title>
<p>Before writing the test body, answer: <strong>what production change should
make this test fail — and is that change a bug or a decision?</strong> A test
earns its place by catching a wrong branch, missing side effect, wrong
argument, boundary case, or broken contract.</p>
<p><strong>Derive expectations independently.</strong> Use literals and hand-checked
fixtures; table-driven tests with literal <code>want</code> values are the preferred
shape. An expectation computed by the code under test — or its helpers —
passes no matter what that code does:</p>
<code lang="typescript"><![CDATA[// ❌ Mirror assertion: the same builder computes both sides — always true
const expected = buildSearchQuery({ tag: 'urgent' });
expect(buildSearchQuery({ tag: 'urgent' })).toBe(expected);

// ✅ Hand-derived literal
expect(buildSearchQuery({ tag: 'urgent' })).toBe('tag:"urgent"');
]]></code><p><strong>No change detectors.</strong> If only intentional decisions can fail a test —
a constant's value, exact message wording, private structure — it fires
on redesign and sleeps through bugs. Test the behavior that depends on
the decision: not <code>expect(MAX_RETRIES).toBe(5)</code> but "a failing call is
retried 5 times and the 6th attempt never happens."</p>
<p><strong>Behavior, not text.</strong> Asserting that a script, skill, or config
contains an exact line proves only that the source is the source. Run
scripts against controlled inputs and assert outputs, side effects, or
exit codes. Documents that instruct agents are tested by the consuming
agent's behavior (superpowers:writing-skills); prose for humans earns no
test at all.</p>
<p><strong>Your code, not the framework.</strong> Test the contract your code makes at
its boundaries — the route you register, the query you emit, the payload
you produce. Upstream mechanics are their maintainers' tests to write
(the classic: asserting your router invokes a registered handler — that
is the framework's test, not yours). When upstream behavior genuinely
surprised you, write one narrow characterization test naming the
assumption. The same boundary applies inside your code: constructors,
getters, constants, and trivial forwarding earn tests only when they
validate, normalize, default, derive, enforce, or cause side effects —
otherwise assert the first consumer-visible result that depends on them.</p>
<section><title>Gate Function</title>
<code><![CDATA[BEFORE writing the test body:
  Name the production change that would make this test fail.

  Cannot name one            → redesign around an observable behavior
  "The source text changed"  → run the artifact and assert its effects
  Only intentional decisions → change detector; test the behavior
                               that depends on the decision

  Confirm the expected value is derived without the code under test.
  IF it reuses the code's logic or helpers:
    Replace it with a literal or hand-checked fixture
]]></code></section>
</section>
<section><title>Principle 2: Exercise the Real Thing</title>
<p><strong>The mock earns no assertions.</strong> A mock assertion passes when the mock
is present and fails when it is absent — it says nothing about the
component. Assert the real component's behavior; if the mock is what you
are checking, unmock it or delete the assertion.</p>
<code lang="typescript"><![CDATA[// ✅ Real behavior
expect(screen.getByRole('navigation')).toBeInTheDocument();

// ❌ Mock existence
expect(screen.getByTestId('sidebar-mock')).toBeInTheDocument();
]]></code><p><strong>your human partner's correction:</strong> "Are we testing the behavior of a
mock?"</p>
<p><strong>Mock at the right level.</strong> Learn every side effect of the real method
before replacing it; mock the slow or external operation and keep what
the test depends on real. When unsure, run the test against the real
implementation first and observe what actually needs to happen.</p>
<code lang="typescript"><![CDATA[// ❌ The mock swallows the config write that duplicate detection reads
vi.mock('ToolCatalog', () => ({
  discoverAndCacheTools: vi.fn().mockResolvedValue(undefined)
}));

// ✅ Mock only the slow server startup; the config write stays real
vi.mock('MCPServerManager');
]]></code><p><strong>Make doubles specific.</strong> When arguments, call counts, or ordering are
part of the contract, assert them — a fake that accepts anything verifies
nothing. Give each branch (success, error, malformed) its own fixture or
spy, so the wrong branch cannot satisfy the expectation.</p>
<p><strong>Mirror real data completely.</strong> Mock the complete structure as it exists
in reality — all documented fields — not just the ones your test reads.
Partial mocks fail silently when downstream code reads an omitted field:
the test passes while integration breaks.</p>
<p><strong>Production classes carry production methods only.</strong> Cleanup that only
tests need lives in test utilities, never as a <code>destroy()</code> on the
production class. Ask: is this method called only from tests? Does this
class own this resource's lifecycle? Wrong answers → test utility.</p>
<p><strong>Prefer real components over complex mocks.</strong> When mock setup outgrows
the test logic, mocks miss methods the real components have, or tests
break when the mock changes, switch to an integration test with real
components. <strong>your human partner's question:</strong> "Do we need to be using a
mock here?"</p>
<section><title>Gate Function</title>
<code><![CDATA[BEFORE adding a mock or test helper:
  List the real method's side effects; keep the ones the test
  depends on real — mock the slow/external level below them.

  Mock responses mirror the complete real structure.

  A method only tests call lives in test utilities, not production.

  About to assert on the mock itself?
    Unmock it or delete the assertion.
]]></code></section>
</section>
<section><title>Tests Ship With the Implementation</title>
<p>The TDD cycle — failing test, minimal implementation, refactor — is what
"complete" means. Ship the tests the behavior needs and only those:
trivial code and human prose earn none, and a test written to satisfy
process costs maintenance forever.</p>
</section>
<section><title>The Mutation Check</title>
<p>Before finishing, mentally mutate the production code; at least one test
should fail for each realistic mutation:</p>
<list><item>Wrong constant or argument
</item>
<item>Wrong branch handler
</item>
<item>Missing state change or side effect
</item>
<item>Empty or default return
</item>
<item>Missing validation for zero, empty, nil, unauthorized, or malformed input
</item>
</list>
<p>A mutation nothing catches marks the behavior as unprotected — or the
test as tautological.</p>
</section>
<section><title>Quick Reference</title>
<table><thead><tr><th>When you...</th>
<th>Do</th>
</tr>
</thead>
<tbody><tr><td>Write any test</td>
<td>Name the break it catches — a bug, not a decision</td>
</tr>
<tr><td>Build an expected value</td>
<td>Derive it by hand; never with the code under test</td>
</tr>
<tr><td>Test a script or document</td>
<td>Run it / pressure-test its consumer; never grep its text</td>
</tr>
<tr><td>Reach for a dependency test</td>
<td>Test your boundary contract, not their documented mechanics</td>
</tr>
<tr><td>Want to assert on a mocked element</td>
<td>Test the real component, or unmock it</td>
</tr>
<tr><td>Are about to mock a method</td>
<td>Learn its side effects; mock the slow/external level</td>
</tr>
<tr><td>Build a mock response</td>
<td>Mirror the real structure completely</td>
</tr>
<tr><td>Need cleanup only tests use</td>
<td>Put it in test utilities</td>
</tr>
<tr><td>Watch mock setup balloon</td>
<td>Switch to an integration test with real components</td>
</tr>
<tr><td>Finish a test file</td>
<td>Run the mutation check</td>
</tr>
</tbody>
</table>
</section>
<section><title>Warning Signs</title>
<list><item>Setup and assertion share the same object, guaranteeing equality
</item>
<item>The test can fail only through a panic, crash, or missing selector
</item>
<item>The test fails on every intentional change, never on accidental breakage
</item>
<item>Expected values are hidden behind loops, builders, or helpers
</item>
<item>The test greps source text, or asserts a removed symbol stays removed
</item>
<item>The test would still matter if only the framework remained
</item>
<item>The test exists for coverage, checking no side effect or outcome
</item>
<item>An assertion checks a <code>*-mock</code> test ID, or fails if you remove the mock
</item>
<item>A method is called only from test files
</item>
<item>Mock setup is more than half the test, or you can't explain why the mock is needed
</item>
<item>Mocking "just to be safe"
</item>
</list>

</section>
</section>
</document>
