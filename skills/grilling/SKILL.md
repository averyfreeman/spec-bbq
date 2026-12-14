---
name: grilling
description: Interview the user relentlessly about a plan, decision, or idea, and record ADRs and GLOSSARY.md entries as decisions settle. Use when the user wants to stress-test thinking or uses any 'grill' trigger phrase.
---

<skill name="grilling">
<overview>
<p>Interview the user until you reach a shared understanding. Map the work as a design tree where each decision branches into dependent decisions.</p>
<p>Work the tree in rounds. The frontier holds every decision whose prerequisites are settled. Ask the entire frontier in one round, number each question, and state your recommended answer. Wait for the user's replies before starting the next round.</p>
</overview>
<format>
<snippet lang="markdown"><![CDATA[❓ **Q1** - **<question title>**: <question body, might be multiple paragraphs, including multiple choices>

➡️ <your recommended answer>

---

❓ **Q2** - **<question title>**: <question body, might be multiple paragraphs, including multiple choices>

➡️ <your recommended answer>
]]></snippet>
</format>
<rules>
<rule name="Recompute frontier">Each round reshapes the tree and unblocks downstream questions. Keep any question that depends on an open question in this round for a later round.</rule>
<rule name="Look up facts yourself">Finding facts is your job, not the user's. When a frontier question needs facts from the filesystem or tools, dispatch a sub-agent to look them up. Do not block the round: only questions downstream of that lookup wait, while you ask the rest of the frontier now. Put every decision to the user and wait.</rule>
</rules>
<section id="grill-with-docs" title="Recording architecture decisions (Grill with Docs)">
<p>When grilling an architectural or domain design, or when the user asks to grill with docs, pair this interview with domain-modeling:</p>
<actions>
<action>Record settled architectural trade-offs as Architecture Decision Records in docs/adr/000X-&lt;slug&gt;.md.</action>
<action>Capture or sharpen clarified domain terms in GLOSSARY.md.</action>
</actions>
<p>Stop when the frontier is empty and every branch is settled. Do not act on the design until the user confirms shared understanding.</p>
</section>
</skill>
