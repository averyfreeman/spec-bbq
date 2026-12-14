<document id="html-report">
<overview>Render the architecture review as one self-contained HTML file in the OS temp directory using Tailwind and Mermaid via CDN. Use Mermaid for graph-shaped diagrams and hand-built divs or inline SVG for editorial visuals (mass diagrams, cross-sections). Mix both so the report avoids a generic look.</overview>

<scaffold>
<snippet lang="html"><![CDATA[<!doctype html>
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
]]></snippet>
</scaffold>

<header-spec>Include repo name, date, and a compact legend: solid box = module, dashed line = seam, red arrow = leakage, thick dark box = deep module. Omit any intro paragraph and go straight to candidates.</header-spec>

<candidate-card>
<note>Let diagrams carry the weight. Keep prose sparse, plain, and aligned to /codebase-design terms. Render each candidate as one &lt;article&gt; with no explanatory paragraphs. If a diagram needs a paragraph, redraw it.</note>
<field name="Title">Short name of the deepening (e.g. "Collapse the Order intake pipeline").</field>
<field name="Badge row">Strength badge (Strong = emerald, Worth exploring = amber, Speculative = slate) plus dependency category tag (in-process, local-substitutable, ports &amp; adapters, mock).</field>
<field name="Files">Monospaced list using font-mono text-sm.</field>
<field name="Before / After diagram">Two-column side-by-side centerpiece using the patterns below.</field>
<field name="Problem">One sentence stating what hurts.</field>
<field name="Solution">One sentence stating what changes.</field>
<field name="Wins">Bullets of 6 words or fewer (e.g. "Tests hit one interface", "Pricing logic stops leaking", "Delete 4 shallow wrappers").</field>
<field name="ADR callout">Optional one-line amber-tinted box when contradicting an ADR.</field>
</candidate-card>

<diagram-patterns>
<note>Pick the pattern that fits each candidate and mix them for visual variety.</note>
<pattern name="Mermaid graph">Use flowchart, graph, or sequence diagrams for dependencies, call flow, or round-trip reduction. Wrap in a Tailwind card and use classDef to mark leakage red and deep modules dark:
<snippet lang="html"><![CDATA[<div class="rounded-lg border border-slate-200 bg-white p-4">
  <pre class="mermaid">
    flowchart LR
      A[OrderHandler] --> B[OrderValidator]
      B --> C[OrderRepo]
      C -.leak.-> D[PricingClient]
      classDef leak stroke:#dc2626,stroke-width:2px;
      class C,D leak
  </pre>
</div>
]]></snippet>
</pattern>
<pattern name="Hand-built boxes and arrows">Render modules as bordered &lt;div&gt; boxes and arrows as absolute inline SVG &lt;line&gt; or &lt;path&gt; elements. Use when the "after" view should look like one thick-bordered deep module with faded internals.</pattern>
<pattern name="Cross-section">Use for layered shallowness. Stack horizontal bands (h-12 border-l-4). Before: 6 thin pass-through layers. After: 1 thick band with the consolidated responsibility.</pattern>
<pattern name="Mass diagram">Use when interface width matches implementation. Draw two rectangles per module (interface vs implementation). Before: tall interface, shallow implementation. After: short interface, tall implementation.</pattern>
<pattern name="Call-graph collapse">Before: nested boxes for a call tree. After: one box with now-internal calls faded inside.</pattern>
</diagram-patterns>

<style-guidance>
<item>Use an editorial layout with generous whitespace, not a dashboard. Serif headings (font-serif) pair well with stone/slate.</item>
<item>Use color sparingly: one accent (emerald or indigo), red for leakage, amber for warnings.</item>
<item>Keep diagrams around 320px tall so before and after sit side by side without scrolling.</item>
<item>Style diagram module labels with text-xs uppercase tracking-wider so they read as schematics.</item>
<item>Include only the Tailwind CDN and Mermaid ESM scripts. Keep the report static with no custom app JS.</item>
</style-guidance>

<top-recommendation>One larger card with candidate name, one sentence explaining why, and an anchor link to its card.</top-recommendation>

<tone>
<rule name="Exact terms">Use: module, interface, implementation, depth, deep, shallow, seam, adapter, leverage, locality.</rule>
<rule name="Forbidden substitutes">Never replace module with component, service, unit, layer, or wrapper. Never replace interface with API or signature. Never replace seam with boundary.</rule>
<examples>
<item>"Order intake module is shallow: interface nearly matches implementation."</item>
<item>"Pricing leaks across the seam."</item>
<item>"Deepen: one interface, one place to test."</item>
<item>"Two adapters justify the seam: HTTP in prod, in-memory in tests."</item>
</examples>
<rule name="Wins phrasing">State gains in glossary terms ("locality: bugs concentrate in one module", "leverage: one interface, N call sites", "interface shrinks, implementation absorbs wrappers"). Avoid vague labels like "easier to maintain" or "cleaner code".</rule>
<rule name="Concision">Cut hedging and filler ("it is worth noting"). Prefer bullets over sentences and cut unneeded bullets.</rule>
</tone>
</document>
