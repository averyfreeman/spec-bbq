<document>
<section><title>Deepening</title>
<p>How to deepen a cluster of shallow modules safely, given its dependencies. Assumes the vocabulary in <link href="SKILL.md">SKILL.md</link>: <strong>module</strong>, <strong>interface</strong>, <strong>seam</strong>, <strong>adapter</strong>.</p>
<section><title>Dependency categories</title>
<p>When assessing a candidate for deepening, classify its dependencies. The category determines how the deepened module is tested across its seam.</p>
<section><title>1. In-process</title>
<p>Pure computation, in-memory state, no I/O. Always deepenable: merge the modules and test through the new interface directly. No adapter needed.</p>
</section>
<section><title>2. Local-substitutable</title>
<p>Dependencies that have local test stand-ins (PGLite for Postgres, in-memory filesystem). Deepenable if the stand-in exists. The deepened module is tested with the stand-in running in the test suite. The seam is internal; no port at the module's external interface.</p>
</section>
<section><title>3. Remote but owned (Ports &amp; Adapters)</title>
<p>Your own services across a network boundary (microservices, internal APIs). Define a <strong>port</strong> (interface) at the seam. The deep module owns the logic; the transport is injected as an <strong>adapter</strong>. Tests use an in-memory adapter. Production uses an HTTP/gRPC/queue adapter.</p>
<p>Recommendation shape: <em>"Define a port at the seam, implement an HTTP adapter for production and an in-memory adapter for testing, so the logic sits in one deep module even though it's deployed across a network."</em></p>
</section>
<section><title>4. True external (Mock)</title>
<p>Third-party services (Stripe, Twilio, etc.) you don't control. The deepened module takes the external dependency as an injected port; tests provide a mock adapter.</p>
</section>
</section>
<section><title>Seam discipline</title>
<list><item><strong>One adapter means a hypothetical seam. Two adapters means a real one.</strong> Don't introduce a port unless at least two adapters are justified (typically production + test). A single-adapter seam is just indirection.
</item>
<item><strong>Internal seams vs external seams.</strong> A deep module can have internal seams (private to its implementation, used by its own tests) as well as the external seam at its interface. Don't expose internal seams through the interface just because tests use them.
</item>
</list>
</section>
<section><title>Testing strategy: replace, don't layer</title>
<list><item>Old unit tests on shallow modules become waste once tests at the deepened module's interface exist; delete them.
</item>
<item>Write new tests at the deepened module's interface. The <strong>interface is the test surface</strong>.
</item>
<item>Tests assert on observable outcomes through the interface, not internal state.
</item>
<item>Tests should survive internal refactors, since they describe behavior, not implementation. If a test has to change when the implementation changes, it's testing past the interface.
</item>
</list>

</section>
</section>
</document>
