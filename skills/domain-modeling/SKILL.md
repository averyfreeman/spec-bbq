---
name: domain-modeling
description: Build and sharpen a project's domain model. Use when discussing codebase terminology, writing or editing a CONTEXT.md, or recording or editing an ADR.
---

<skill name="domain-modeling">
<section><title>Domain Modeling</title>
<p>Actively build and sharpen the project's domain model as you design. This is the <em>active</em> discipline: challenging terms, inventing edge-case scenarios, and writing the glossary and decisions down the moment they crystallise. (Merely <em>reading</em> <code>CONTEXT.md</code> for vocabulary is not this skill: that's a one-line habit any skill can do. This skill is for when you're changing the model, not just consuming it.)</p>
<section><title>File structure</title>
<p>Most repos have a single context:</p>
<code><![CDATA[/
├── CONTEXT.md
├── docs/
│   └── adr/
│       ├── 0001-event-sourced-orders.md
│       └── 0002-postgres-for-write-model.md
└── src/
]]></code><p>If a <code>CONTEXT-MAP.md</code> exists at the root, the repo has multiple contexts. The map points to where each one lives:</p>
<code><![CDATA[/
├── CONTEXT-MAP.md
├── docs/
│   └── adr/                          ← system-wide decisions
├── src/
│   ├── ordering/
│   │   ├── CONTEXT.md
│   │   └── docs/adr/                 ← context-specific decisions
│   └── billing/
│       ├── CONTEXT.md
│       └── docs/adr/
]]></code><p>Create files lazily: only when you have something to write. If no <code>CONTEXT.md</code> exists, create one when the first term is resolved. If no <code>docs/adr/</code> exists, create it when the first ADR is needed.</p>
</section>
<section><title>During the session</title>
<section><title>Challenge against the glossary</title>
<p>When the user uses a term that conflicts with the existing language in <code>CONTEXT.md</code>, call it out immediately. "Your glossary defines 'cancellation' as X, but you seem to mean Y. Which is it?"</p>
</section>
<section><title>Sharpen fuzzy language</title>
<p>When the user uses vague or overloaded terms, propose a precise canonical term. "You're saying 'account': do you mean the Customer or the User? Those are different things."</p>
</section>
<section><title>Discuss concrete scenarios</title>
<p>When domain relationships are being discussed, stress-test them with specific scenarios. Invent scenarios that probe edge cases and force the user to be precise about the boundaries between concepts.</p>
</section>
<section><title>Cross-reference with code</title>
<p>When the user states how something works, check whether the code agrees. If you find a contradiction, surface it: "Your code cancels entire Orders, but you just said partial cancellation is possible. Which is right?"</p>
</section>
<section><title>Update CONTEXT.md inline</title>
<p>When a term is resolved, update <code>CONTEXT.md</code> right there. Don't batch these up: capture them as they happen. Use the format in <link href="./CONTEXT-FORMAT.md">CONTEXT-FORMAT.md</link>.</p>
<p><code>CONTEXT.md</code> should be totally devoid of implementation details. Do not treat <code>CONTEXT.md</code> as a spec, a scratch pad, or a repository for implementation decisions. It is a glossary and nothing else.</p>
</section>
<section><title>Offer ADRs sparingly</title>
<p>Only offer to create an ADR when all three are true:</p>
<steps><item><strong>Hard to reverse</strong>: the cost of changing your mind later is meaningful
</item>
<item><strong>Surprising without context</strong>: a future reader will wonder "why did they do it this way?"
</item>
<item><strong>The result of a real trade-off</strong>: there were genuine alternatives and you picked one for specific reasons
</item>
</steps>
<p>If any of the three is missing, skip the ADR. Use the format in <link href="./ADR-FORMAT.md">ADR-FORMAT.md</link>.</p>

</section>
</section>
</section>
</skill>
