---
name: codebase-design
description: Shared vocabulary for designing deep modules. Use when the user wants to design or improve a module's interface, find deepening opportunities, decide where a seam goes, make code more testable or AI-navigable, or when another skill needs the deep-module vocabulary.
---

<skill name="codebase-design">
<section><title>Codebase Design</title>
<p>Design <strong>deep modules</strong>: a lot of behavior behind a small interface, placed at a clean seam, testable through that interface. Use this language and these principles wherever code is being designed or restructured. The aim is leverage for callers, locality for maintainers, and testability for everyone.</p>
<section><title>Glossary</title>
<p>Use these terms exactly: don't substitute "component," "service," "API," or "boundary." Consistent language is the whole point.</p>
<p><strong>Module</strong>: anything with an interface and an implementation. Deliberately scale-agnostic: a function, class, package, or tier-spanning slice. <em>Avoid</em>: unit, component, service.</p>
<p><strong>Interface</strong>: everything a caller must know to use the module correctly: the type signature, but also invariants, ordering constraints, error modes, required configuration, and performance characteristics. <em>Avoid</em>: API, signature (too narrow, they refer only to the type-level surface).</p>
<p><strong>Implementation</strong>: what's inside a module, its body of code. Distinct from <strong>Adapter</strong>: a thing can be a small adapter with a large implementation (a Postgres repo) or a large adapter with a small implementation (an in-memory fake). Reach for "adapter" when the seam is the topic; "implementation" otherwise.</p>
<p><strong>Depth</strong>: leverage at the interface. The amount of behavior a caller (or test) can exercise per unit of interface they have to learn. A module is <strong>deep</strong> when a large amount of behavior sits behind a small interface, <strong>shallow</strong> when the interface is nearly as complex as the implementation.</p>
<p><strong>Seam</strong> <em>(Michael Feathers)</em>: a place where you can alter behavior without editing in that place; the <em>location</em> at which a module's interface lives. Where to put the seam is its own design decision, distinct from what goes behind it. <em>Avoid</em>: boundary (overloaded with DDD's bounded context).</p>
<p><strong>Adapter</strong>: a concrete thing that satisfies an interface at a seam. Describes <em>role</em> (what slot it fills), not substance (what's inside).</p>
<p><strong>Leverage</strong>: what callers get from depth. More capability per unit of interface they learn. One implementation pays back across N call sites and M tests.</p>
<p><strong>Locality</strong>: what maintainers get from depth. Change, bugs, knowledge, and verification concentrate in one place rather than spreading across callers. Fix once, fixed everywhere.</p>
</section>
<section><title>Deep vs shallow</title>
<p><strong>Deep module</strong> = small interface + lots of implementation:</p>
<code><![CDATA[┌─────────────────────┐
│   Small Interface   │  ← Few methods, simple params
├─────────────────────┤
│                     │
│  Deep Implementation│  ← Complex logic hidden
│                     │
└─────────────────────┘
]]></code><p><strong>Shallow module</strong> = large interface + little implementation (avoid):</p>
<code><![CDATA[┌─────────────────────────────────┐
│       Large Interface           │  ← Many methods, complex params
├─────────────────────────────────┤
│  Thin Implementation            │  ← Just passes through
└─────────────────────────────────┘
]]></code><p>When designing an interface, ask:</p>
<list><item>Can I reduce the number of methods?
</item>
<item>Can I simplify the parameters?
</item>
<item>Can I hide more complexity inside?
</item>
</list>
</section>
<section><title>Principles</title>
<list><item><strong>Depth is a property of the interface, not the implementation.</strong> A deep module can be internally composed of small, mockable, swappable parts; they just aren't part of the interface. A module can have <strong>internal seams</strong> (private to its implementation, used by its own tests) as well as the <strong>external seam</strong> at its interface.
</item>
<item><strong>The deletion test.</strong> Imagine deleting the module. If complexity vanishes, it was a pass-through. If complexity reappears across N callers, it was earning its keep.
</item>
<item><strong>The interface is the test surface.</strong> Callers and tests cross the same seam. If you want to test <em>past</em> the interface, the module is probably the wrong shape.
</item>
<item><strong>One adapter means a hypothetical seam. Two adapters means a real one.</strong> Don't introduce a seam unless something actually varies across it.
</item>
</list>
</section>
<section><title>Designing for testability</title>
<p>Good interfaces make testing natural:</p>
<steps><item><p><strong>Accept dependencies, don't create them.</strong></p>
<code lang="typescript"><![CDATA[// Testable
function processOrder(order, paymentGateway) {}

// Hard to test
function processOrder(order) {
  const gateway = new StripeGateway();
}
]]></code></item>
<item><p><strong>Return results, don't produce side effects.</strong></p>
<code lang="typescript"><![CDATA[// Testable
function calculateDiscount(cart): Discount {}

// Hard to test
function applyDiscount(cart): void {
  cart.total -= discount;
}
]]></code></item>
<item><p><strong>Small surface area.</strong> Fewer methods = fewer tests needed. Fewer params = simpler test setup.</p>
</item>
</steps>
</section>
<section><title>Relationships</title>
<list><item>A <strong>Module</strong> has exactly one <strong>Interface</strong> (the surface it presents to callers and tests).
</item>
<item><strong>Depth</strong> is a property of a <strong>Module</strong>, measured against its <strong>Interface</strong>.
</item>
<item>A <strong>Seam</strong> is where a <strong>Module</strong>'s <strong>Interface</strong> lives.
</item>
<item>An <strong>Adapter</strong> sits at a <strong>Seam</strong> and satisfies the <strong>Interface</strong>.
</item>
<item><strong>Depth</strong> produces <strong>Leverage</strong> for callers and <strong>Locality</strong> for maintainers.
</item>
</list>
</section>
<section><title>Rejected framings</title>
<list><item><strong>Depth as ratio of implementation-lines to interface-lines</strong> (Ousterhout): rewards padding the implementation. We use depth-as-leverage instead.
</item>
<item><strong>"Interface" as the TypeScript <code>interface</code> keyword or a class's public methods</strong>: too narrow: interface here includes every fact a caller must know.
</item>
<item><strong>"Boundary"</strong>: overloaded with DDD's bounded context. Say <strong>seam</strong> or <strong>interface</strong>.
</item>
</list>
</section>
<section><title>Going deeper</title>
<list><item><strong>Deepening a cluster given its dependencies</strong>, see <link href="DEEPENING.md">DEEPENING.md</link>: dependency categories, seam discipline, and replace-don't-layer testing.
</item>
<item><strong>Exploring alternative interfaces</strong>, see <link href="DESIGN-IT-TWICE.md">DESIGN-IT-TWICE.md</link>: spin up parallel sub-agents to design the interface several radically different ways, then compare on depth, locality, and seam placement.
</item>
</list>

</section>
</section>
</skill>
