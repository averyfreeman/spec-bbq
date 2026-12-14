---
name: grilling
description: Grill the user relentlessly about a plan, decision, or idea, optionally recording ADRs and GLOSSARY.md entries as decisions settle. Use when the user wants to stress-test their thinking or uses any 'grill' trigger phrases.
---

<skill name="grilling">
<p>Interview the user relentlessly until you reach a shared understanding. Map this as a <strong>design tree</strong>: every decision branches into the decisions that hang off it.</p>
<p>Work the tree in <strong>rounds</strong>. The <strong>frontier</strong> is every decision whose prerequisites are already settled: the questions you can ask <em>now</em> without guessing at answers you haven't heard yet. Ask the whole frontier in one round: number each question and give your recommended answer. Then wait for the user's answers before the next round.</p>
<p>Format a round like so:</p>
<code><![CDATA[❓ **Q1** - **<question title>**: <question body, might be multiple paragraphs, including multiple choices>

➡️ <your recommended answer>

---

❓ **Q2** - **<question title>**: <question body, might be multiple paragraphs, including multiple choices>

➡️ <your recommended answer>
]]></code><p>Each round the user answers reshapes the tree: settled decisions push the frontier outward and unblock questions that depended on them. Recompute the frontier and ask the next round. A question whose answer depends on another question still open in this round belongs to a <em>later</em> round, not this one.</p>
<p>Finding <em>facts</em> is your job, never the user's. When a frontier question needs a fact from the environment (filesystem, tools, etc.), dispatch a sub-agent to find it; don't ask the user for anything you could look up yourself. Don't block on it: a running exploration is an unsettled prerequisite, so only the questions downstream of it wait for the sub-agent to report; ask the rest of the frontier now. The <em>decisions</em> are the user's: put each to them and wait.</p>
<section><title>Recording Architecture Decisions (Grill with Docs)</title>
<p>When grilling an architectural or domain design (or when the user asks to grill with docs), pair this interview with <code>domain-modeling</code>:</p>
<list><item>As rounds settle significant architectural trade-offs, record them as Architecture Decision Records (<code>docs/adr/000X-&lt;slug&gt;.md</code>).
</item>
<item>As domain terms clarify, capture or sharpen their definitions in <code>GLOSSARY.md</code>.
</item>
</list>
<p>The session is done when the frontier is empty: every branch of the design tree visited, nothing left silently assumed. Do not act on it until the user confirms you have reached a shared understanding.</p>

</section>
</skill>
