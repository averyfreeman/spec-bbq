<document>
<section><title>Design It Twice</title>
<p>When the user wants to explore alternative interfaces for a chosen deepening candidate, use this parallel sub-agent pattern. Based on "Design It Twice" (Ousterhout): your first idea is unlikely to be the best.</p>
<p>Uses the vocabulary in <link href="SKILL.md">SKILL.md</link>: <strong>module</strong>, <strong>interface</strong>, <strong>seam</strong>, <strong>adapter</strong>, <strong>leverage</strong>.</p>
<section><title>Process</title>
<section><title>1. Frame the problem space</title>
<p>Before spawning sub-agents, write a user-facing explanation of the problem space for the chosen candidate:</p>
<list><item>The constraints any new interface would need to satisfy
</item>
<item>The dependencies it would rely on, and which category they fall into (see <link href="DEEPENING.md">DEEPENING.md</link>)
</item>
<item>A rough illustrative code sketch to ground the constraints, not a proposal, just a way to make the constraints concrete
</item>
</list>
<p>Show this to the user, then immediately proceed to Step 2. The user reads and thinks while the sub-agents work in parallel.</p>
</section>
<section><title>2. Spawn sub-agents</title>
<p>Spawn 3+ sub-agents in parallel. Each must produce a <strong>radically different</strong> interface for the deepened module.</p>
<p>Prompt each sub-agent with a separate technical brief (file paths, coupling details, dependency category from <link href="DEEPENING.md">DEEPENING.md</link>, what sits behind the seam). The brief is independent of the user-facing problem-space explanation in Step 1. Give each agent a different design constraint:</p>
<list><item>Agent 1: "Minimize the interface: aim for 1–3 entry points max. Maximize leverage per entry point."
</item>
<item>Agent 2: "Maximize flexibility: support many use cases and extension."
</item>
<item>Agent 3: "Optimize for the most common caller: make the default case trivial."
</item>
<item>Agent 4 (if applicable): "Design around ports &amp; adapters for cross-seam dependencies."
</item>
</list>
<p>Include both <link href="SKILL.md">SKILL.md</link> vocabulary and CONTEXT.md vocabulary in the brief so each sub-agent names things consistently with the architecture language and the project's domain language.</p>
<p>Each sub-agent outputs:</p>
<steps><item>Interface (types, methods, params, plus invariants, ordering, error modes)
</item>
<item>Usage example showing how callers use it
</item>
<item>What the implementation hides behind the seam
</item>
<item>Dependency strategy and adapters (see <link href="DEEPENING.md">DEEPENING.md</link>)
</item>
<item>Trade-offs: where leverage is high, where it's thin
</item>
</steps>
</section>
<section><title>3. Present and compare</title>
<p>Present designs sequentially so the user can absorb each one, then compare them in prose. Contrast by <strong>depth</strong> (leverage at the interface), <strong>locality</strong> (where change concentrates), and <strong>seam placement</strong>.</p>
<p>After comparing, give your own recommendation: which design you think is strongest and why. If elements from different designs would combine well, propose a hybrid. Be opinionated: the user wants a strong read, not a menu.</p>

</section>
</section>
</section>
</document>
