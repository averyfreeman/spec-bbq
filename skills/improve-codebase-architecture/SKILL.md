---
name: improve-codebase-architecture
description: Scan a codebase for shallow modules and deepening opportunities, present them as a visual HTML report, and grill through the chosen candidate. Use when refactoring, auditing architecture health, or deciding what to improve next (`bbq deepen`).
---

<skill name="improve-codebase-architecture">
<platforms><platform os="macos"/><platform os="linux"/><platform os="windows"/></platforms>
<section><title>Improve Codebase Architecture</title>
<p>Surface architectural friction and propose <strong>deepening opportunities</strong>: refactors that turn shallow modules into deep ones. The aim is testability and AI-navigability.</p>
<p>This command is <em>informed</em> by the project's domain model and built on a shared design vocabulary:</p>
<list><item>Call the Skill tool with "codebase-design" for the architecture vocabulary (<strong>module</strong>, <strong>interface</strong>, <strong>depth</strong>, <strong>seam</strong>, <strong>adapter</strong>, <strong>leverage</strong>, <strong>locality</strong>) and its principles (the deletion test, "the interface is the test surface", "one adapter = hypothetical seam, two = real"). Use these terms exactly in every suggestion, and don't drift into "component," "service," "API," or "boundary."
</item>
<item>The domain language in <code>CONTEXT.md</code> gives names to good seams; ADRs in <code>docs/adr/</code> record decisions this command should not re-litigate.
</item>
</list>
<section><title>Process</title>
<section><title>1. Explore</title>
<p><strong>Scope before you scan: YAGNI.</strong> Deepening a module pays off by making future changes to it easier, so put extra weight on the parts of the codebase that have recently changed. Decide <em>where</em> to look before you look:</p>
<list><item>If the user named a direction (a module, a subsystem, a pain point), take it, and skip the inference below.
</item>
<item>Otherwise, walk back a good stretch of the commit history (<code>git log --oneline</code>) to find the codebase's hot spots, the files and areas that keep coming up, and let those paths pull your attention first. If the changes are scattered with no clear hot spot, widen the net.
</item>
</list>
<p>Read the project's domain glossary (<code>CONTEXT.md</code>) and any ADRs in the area you're touching first.</p>
<p>Then spawn a sub-agent to walk the codebase. Don't follow rigid heuristics; explore organically and note where you experience friction:</p>
<list><item>Where does understanding one concept require bouncing between many small modules?
</item>
<item>Where are modules <strong>shallow</strong>, with an interface nearly as complex as the implementation?
</item>
<item>Where have pure functions been extracted just for testability, but the real bugs hide in how they're called (no <strong>locality</strong>)?
</item>
<item>Where do tightly-coupled modules leak across their seams?
</item>
<item>Which parts of the codebase are untested, or hard to test through their current interface?
</item>
</list>
<p>Apply the <strong>deletion test</strong> to anything you suspect is shallow: would deleting it concentrate complexity, or just move it? A "yes, concentrates" is the signal you want.</p>
</section>
<section><title>2. Present candidates as an HTML report</title>
<p>Write a self-contained HTML file named <code>architecture-review-&lt;timestamp&gt;.html</code> in the OS temp directory. Tell the user its absolute path.</p>
<platform os="macos"><p>Use <code>${TMPDIR:-/tmp}</code> for the directory. Open the report with <code>open "$report_path"</code>.</p></platform>
<platform os="linux"><p>Use <code>${TMPDIR:-/tmp}</code> for the directory. Open the report with <code>xdg-open "$report_path"</code> when a desktop session is available.</p></platform>
<platform os="windows"><p>Use <code>%TEMP%</code> for the directory. In Command Prompt, run <code>start "" "%REPORT_PATH%"</code>.</p></platform>
<p>The report uses <strong>Tailwind via CDN</strong> for layout and styling, and <strong>Mermaid via CDN</strong> for diagrams where a graph/flow/sequence reliably communicates the structure. Mix Mermaid with hand-crafted CSS/SVG visuals: use Mermaid when relationships are graph-shaped (call graphs, dependencies, sequences), and hand-built divs/SVG when you want something more editorial (mass diagrams, cross-sections, collapse animations). Each candidate gets a <strong>before/after visualization</strong>. Be visual.</p>
<p>For each candidate, render a card with:</p>
<list><item><strong>Files</strong>: which files/modules are involved
</item>
<item><strong>Problem</strong>: why the current architecture is causing friction
</item>
<item><strong>Solution</strong>: plain English description of what would change
</item>
<item><strong>Benefits</strong>: explained in terms of locality and leverage, and how tests would improve
</item>
<item><strong>Before / After diagram</strong>: side-by-side, custom-drawn, illustrating the shallowness and the deepening
</item>
<item><strong>Recommendation strength</strong>: one of <code>Strong</code>, <code>Worth exploring</code>, <code>Speculative</code>, rendered as a badge
</item>
</list>
<p>End the report with a <strong>Top recommendation</strong> section: which candidate you'd tackle first and why.</p>
<p><strong>Use CONTEXT.md vocabulary for the domain, and the <code>/codebase-design</code> vocabulary for the architecture.</strong> If <code>CONTEXT.md</code> defines "Order," talk about "the Order intake module," not "the FooBarHandler," and not "the Order service."</p>
<p><strong>ADR conflicts</strong>: if a candidate contradicts an existing ADR, only surface it when the friction is real enough to warrant revisiting the ADR. Mark it clearly in the card (e.g. a warning callout: <em>"contradicts ADR-0007, but worth reopening because…"</em>). Don't list every theoretical refactor an ADR forbids.</p>
<p>See <link href="HTML-REPORT.md">HTML-REPORT.md</link> for the full HTML scaffold, diagram patterns, and styling guidance.</p>
<p>Do NOT propose interfaces yet. After the file is written, ask the user: "Which of these would you like to explore?"</p>
</section>
<section><title>3. Grilling loop</title>
<p>Once the user picks a candidate, call the Skill tool with "grilling" to walk the decision tree with them: constraints, dependencies, the shape of the deepened module, what sits behind the seam, what tests survive.</p>
<p>Side effects happen inline as decisions crystallize; call the Skill tool with "domain-modeling" to keep the domain model current as you go:</p>
<list><item><strong>Naming a deepened module after a concept not in <code>CONTEXT.md</code>?</strong> Add the term to <code>CONTEXT.md</code>. Create the file lazily if it doesn't exist.
</item>
<item><strong>Sharpening a fuzzy term during the conversation?</strong> Update <code>CONTEXT.md</code> right there.
</item>
<item><strong>User rejects the candidate with a load-bearing reason?</strong> Offer an ADR, framed as: <em>"Want me to record this as an ADR so future architecture reviews don't re-suggest it?"</em> Only offer when the reason would actually be needed by a future explorer to avoid re-suggesting the same thing; skip ephemeral reasons ("not worth it right now") and self-evident ones.
</item>
<item><strong>Want to explore alternative interfaces for the deepened module?</strong> Call the Skill tool with "codebase-design" and use its design-it-twice parallel sub-agent pattern.
</item>
</list>

</section>
</section>
</section>
</skill>
