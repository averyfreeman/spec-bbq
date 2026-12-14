<document>
<section><title>HTML Report Format</title>
<p>The architectural review is rendered as a single self-contained HTML file in the OS temp directory. Tailwind and Mermaid both come from CDNs. Mermaid handles graph-shaped diagrams reliably; hand-built divs and inline SVG handle the more editorial visuals (mass diagrams, cross-sections). Mix the two: don't lean on Mermaid for everything, it'll start to look generic.</p>
<section><title>Scaffold</title>
<code lang="html"><![CDATA[<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>Architecture review for {{repo name}}</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script type="module">
      import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs";
      mermaid.initialize({ startOnLoad: true, theme: "neutral", securityLevel: "loose" });
    </script>
    <style>
      /* small custom layer for things Tailwind doesn't cover cleanly:
         dashed seam lines, hand-drawn-feeling arrow heads, etc. */
      .seam { stroke-dasharray: 4 4; }
      .leak { stroke: #dc2626; }
      .deep { background: linear-gradient(135deg, #0f172a, #1e293b); }
    </style>
  </head>
  <body class="bg-stone-50 text-slate-900 font-sans">
    <main class="max-w-5xl mx-auto px-6 py-12 space-y-12">
      <header>...</header>
      <section id="candidates" class="space-y-10">...</section>
      <section id="top-recommendation">...</section>
    </main>
  </body>
</html>
]]></code></section>
<section><title>Header</title>
<p>Repo name, date, and a compact legend: solid box = module, dashed line = seam, red arrow = leakage, thick dark box = deep module. No introduction paragraph. Straight into the candidates.</p>
</section>
<section><title>Candidate card</title>
<p>The diagrams carry the weight. Prose is sparse, plain, and uses the glossary terms (from the <code>/codebase-design</code> skill) without ceremony.</p>
<p>Each candidate is one <code>&lt;article&gt;</code>:</p>
<list><item><strong>Title</strong>: short, names the deepening (e.g. "Collapse the Order intake pipeline").
</item>
<item><strong>Badge row</strong>: recommendation strength (<code>Strong</code> = emerald, <code>Worth exploring</code> = amber, <code>Speculative</code> = slate), plus a tag for the dependency category (<code>in-process</code>, <code>local-substitutable</code>, <code>ports &amp; adapters</code>, <code>mock</code>).
</item>
<item><strong>Files</strong>: monospaced list, <code>font-mono text-sm</code>.
</item>
<item><strong>Before / After diagram</strong>: the centrepiece. Two columns, side by side. See patterns below.
</item>
<item><strong>Problem</strong>: one sentence. What hurts.
</item>
<item><strong>Solution</strong>: one sentence. What changes.
</item>
<item><strong>Wins</strong>: bullets, ≤6 words each. e.g. "Tests hit one interface", "Pricing logic stops leaking", "Delete 4 shallow wrappers".
</item>
<item><strong>ADR callout</strong> (if applicable): one line in an amber-tinted box.
</item>
</list>
<p>No paragraphs of explanation. If the diagram needs a paragraph to be understood, redraw the diagram.</p>
</section>
<section><title>Diagram patterns</title>
<p>Pick the pattern that fits the candidate. Mix them. Don't make every diagram look the same. Variety is part of the point.</p>
<section><title>Mermaid graph (the workhorse for dependencies / call flow)</title>
<p>Use a Mermaid <code>flowchart</code> or <code>graph</code> when the point is "X calls Y calls Z, and look at the mess." Wrap it in a Tailwind-styled card so it doesn't feel parachuted in. Style with classDef to color leakage edges red and the deep module dark. Sequence diagrams work well for "before: 6 round-trips; after: 1."</p>
<code lang="html"><![CDATA[<div class="rounded-lg border border-slate-200 bg-white p-4">
  <pre class="mermaid">
    flowchart LR
      A[OrderHandler] --> B[OrderValidator]
      B --> C[OrderRepo]
      C -.leak.-> D[PricingClient]
      classDef leak stroke:#dc2626,stroke-width:2px;
      class C,D leak
  </pre>
</div>
]]></code></section>
<section><title>Hand-built boxes-and-arrows (when Mermaid's layout fights you)</title>
<p>Modules as <code>&lt;div&gt;</code>s with borders and labels. Arrows as inline SVG <code>&lt;line&gt;</code> or <code>&lt;path&gt;</code> elements positioned absolutely over a relative container. Reach for this when you want the "after" diagram to feel like one thick-bordered deep module with greyed-out internals, since Mermaid won't render that with the right weight.</p>
</section>
<section><title>Cross-section (good for layered shallowness)</title>
<p>Stack horizontal bands (<code>h-12 border-l-4</code>) to show layers a call passes through. Before: 6 thin layers each doing nothing. After: 1 thick band labeled with the consolidated responsibility.</p>
</section>
<section><title>Mass diagram (good for "interface as wide as implementation")</title>
<p>Two rectangles per module: one for interface surface area, one for implementation. Before: interface rectangle is nearly as tall as the implementation rectangle (shallow). After: interface rectangle is short, implementation rectangle is tall (deep).</p>
</section>
<section><title>Call-graph collapse</title>
<p>Before: a tree of function calls rendered as nested boxes. After: the same tree collapsed into one box, with the now-internal calls shown faded inside it.</p>
</section>
</section>
<section><title>Style guidance</title>
<list><item>Lean editorial, not corporate-dashboard. Generous whitespace. Serif optional for headings (<code>font-serif</code> works well with stone/slate).
</item>
<item>Color sparingly: one accent (emerald or indigo) plus red for leakage and amber for warnings.
</item>
<item>Keep diagrams ~320px tall so before/after sits comfortably side by side without scrolling.
</item>
<item>Use <code>text-xs uppercase tracking-wider</code> for module labels inside diagrams, so they read as schematic, not as UI.
</item>
<item>The only scripts are the Tailwind CDN and the Mermaid ESM import. The report is otherwise static: no app code, no interactivity beyond Mermaid's own rendering.
</item>
</list>
</section>
<section><title>Top recommendation section</title>
<p>One larger card. Candidate name, one sentence on why, anchor link to its card. That's it.</p>
</section>
<section><title>Tone</title>
<p>Plain English, concise, but the architectural nouns and verbs come straight from the <code>/codebase-design</code> skill. Concision is not an excuse to drift.</p>
<p><strong>Use exactly:</strong> module, interface, implementation, depth, deep, shallow, seam, adapter, leverage, locality.</p>
<p><strong>Never substitute:</strong> component, service, unit (for module) · API, signature (for interface) · boundary (for seam) · layer, wrapper (for module, when you mean module).</p>
<p><strong>Phrasings that fit the style:</strong></p>
<list><item>"Order intake module is shallow: interface nearly matches the implementation."
</item>
<item>"Pricing leaks across the seam."
</item>
<item>"Deepen: one interface, one place to test."
</item>
<item>"Two adapters justify the seam: HTTP in prod, in-memory in tests."
</item>
</list>
<p><strong>Wins bullets</strong> name the gain in glossary terms: <em>"locality: bugs concentrate in one module"</em>, <em>"leverage: one interface, N call sites"</em>, <em>"interface shrinks; implementation absorbs the wrappers"</em>. Don't write <em>"easier to maintain"</em> or <em>"cleaner code"</em>, because those terms aren't in the glossary and don't earn their place.</p>
<p>No hedging, no throat-clearing, no "it's worth noting that…". If a sentence could be a bullet, make it a bullet. If a bullet could be cut, cut it. If a term isn't in the <code>/codebase-design</code> glossary, reach for one that is before inventing a new one.</p>

</section>
</section>
</document>
