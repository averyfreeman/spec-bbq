---
name: codebase-design
description: Shared vocabulary for designing deep modules. Use when shaping a module interface, finding deepening opportunities, placing seams, improving testability, or referencing deep-module terms.
---

<skill name="codebase-design">
  <overview>Design deep modules: put substantial behavior behind a small interface at a clean seam, and test through that interface. This gives callers leverage, maintainers locality, and everyone testability.</overview>

  <glossary rule="Use these terms exactly. Never substitute component, service, API, or boundary.">
    <term name="Module" avoid="unit, component, service">Anything with an interface and an implementation. Scale-agnostic: a function, class, package, or tier-spanning slice.</term>
    <term name="Interface" avoid="API, signature">Everything a caller must know to use the module: type signature, invariants, ordering constraints, error modes, required configuration, and performance characteristics.</term>
    <term name="Implementation">The code inside a module. Distinct from Adapter: a small adapter can have a large implementation (Postgres repo), and a large adapter can have a small implementation (in-memory fake). Use adapter when the seam is the topic, implementation otherwise.</term>
    <term name="Depth">Leverage at the interface: how much behavior a caller or test exercises per unit of interface learned. Deep modules hide lots of behavior behind a small interface. Shallow modules have an interface nearly as complex as the implementation.</term>
    <term name="Seam" source="Michael Feathers" avoid="boundary">A location where you can alter behavior without editing in that place. Where to place the seam is its own design decision, separate from what sits behind it.</term>
    <term name="Adapter">A concrete thing that satisfies an interface at a seam. Describes role (slot filled), not substance (what is inside).</term>
    <term name="Leverage">What callers gain from depth: more capability per unit of interface learned. One implementation pays back across N call sites and M tests.</term>
    <term name="Locality">What maintainers gain from depth: change, bugs, knowledge, and verification stay in one place instead of spreading across callers.</term>
  </glossary>

  <comparison>
    <diagram name="deep" summary="Small interface + lots of implementation"><![CDATA[┌─────────────────────┐
│   Small Interface   │  ← Few methods, simple params
├─────────────────────┤
│                     │
│  Deep Implementation│  ← Complex logic hidden
│                     │
└─────────────────────┘]]></diagram>
    <diagram name="shallow" summary="Large interface + little implementation (avoid)"><![CDATA[┌─────────────────────────────────┐
│       Large Interface           │  ← Many methods, complex params
├─────────────────────────────────┤
│  Thin Implementation            │  ← Just passes through
└─────────────────────────────────┘]]></diagram>
    <checklist prompt="When designing an interface, ask:">
      <item>Can I reduce the number of methods?</item>
      <item>Can I simplify the parameters?</item>
      <item>Can I hide more complexity inside?</item>
    </checklist>
  </comparison>

  <principles>
    <principle name="Depth belongs to the interface">A deep module can contain small, swappable internal parts behind internal seams for its own tests while keeping its external seam small.</principle>
    <principle name="Deletion test">Imagine deleting the module. If complexity vanishes, it was a pass-through. If complexity reappears across N callers, it earns its keep.</principle>
    <principle name="Interface is the test surface">Callers and tests cross the same seam. If you want to test past the interface, the module has the wrong shape.</principle>
    <principle name="Two adapters make a real seam">One adapter means a hypothetical seam. Only add a seam when something varies across it.</principle>
  </principles>

  <testability>
    <rule n="1" name="Accept dependencies, do not create them">
      <example lang="typescript"><![CDATA[// Testable
function processOrder(order, paymentGateway) {}

// Hard to test
function processOrder(order) {
  const gateway = new StripeGateway();
}]]></example>
    </rule>
    <rule n="2" name="Return results, do not produce side effects">
      <example lang="typescript"><![CDATA[// Testable
function calculateDiscount(cart): Discount {}

// Hard to test
function applyDiscount(cart): void {
  cart.total -= discount;
}]]></example>
    </rule>
    <rule n="3" name="Keep surface area small">Fewer methods need fewer tests. Fewer parameters simplify test setup.</rule>
  </testability>

  <relationships>
    <rel>A Module has one Interface (the surface for callers and tests).</rel>
    <rel>Depth is a property of a Module, measured against its Interface.</rel>
    <rel>A Seam is where a Module's Interface lives.</rel>
    <rel>An Adapter sits at a Seam and satisfies the Interface.</rel>
    <rel>Depth produces Leverage for callers and Locality for maintainers.</rel>
  </relationships>

  <rejected-framings>
    <item name="Implementation-to-interface line ratio (Ousterhout)">Rewards padding code. Use depth-as-leverage instead.</item>
    <item name="Interface as TypeScript interface or public methods">Too narrow. Interface includes every fact a caller must know.</item>
    <item name="Boundary">Overloaded with DDD's bounded context. Say seam or interface.</item>
  </rejected-framings>

  <references>
    <ref href="DEEPENING.md">Deepening a cluster given its dependencies: dependency categories, seam discipline, and replace-not-layer testing.</ref>
    <ref href="DESIGN-IT-TWICE.md">Exploring alternative interfaces with parallel sub-agents, compared on depth, locality, and seam placement.</ref>
  </references>
</skill>
