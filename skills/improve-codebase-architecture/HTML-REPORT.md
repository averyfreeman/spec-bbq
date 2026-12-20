# Html Report

## Root

### Document

#### Overview

Render the architecture review as one self-contained HTML file in the OS temp directory using Tailwind and Mermaid via CDN. Use Mermaid for graph-shaped diagrams and hand-built divs or inline SVG for editorial visuals (mass diagrams, cross-sections). Mix both so the report avoids a generic look.

#### Scaffold

- **lang: html:** <!doctype html> <html lang="en"> <head> <meta charset="utf-8" /> <title>Architecture review for {{repo name}}</title> <script src="https://cdn.tailwindcss.com"></script> <script type="module"> import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs"; mermaid.initialize({ startOnLoad: true, theme: "neutral", securityLevel: "loose" }); </script> <style> /* small custom layer for things Tailwind doesn't cover cleanly: dashed seam lines, hand-drawn-feeling arrow heads, etc. */ .seam { stroke-dasharray: 4 4; } .leak { stroke: #dc2626; } .deep { background: linear-gradient(135deg, #0f172a, #1e293b); } </style> </head> <body class="bg-stone-50 text-slate-900 font-sans"> <main class="max-w-5xl mx-auto px-6 py-12 space-y-12"> <header>...</header> <section id="candidates" class="space-y-10">...</section> <section id="top-recommendation">...</section> </main> </body> </html>
Include repo name, date, and a compact legend: solid box = module, dashed line = seam, red arrow = leakage, thick dark box = deep module. Omit any intro paragraph and go straight to candidates.

#### Candidate Card

Let diagrams carry the weight. Keep prose sparse, plain, and aligned to /codebase-design terms. Render each candidate as one <article> with no explanatory paragraphs. If a diagram needs a paragraph, redraw it.

- **Title:** Short name of the deepening (e.g. "Collapse the Order intake pipeline").
- **Badge row:** Strength badge (Strong = emerald, Worth exploring = amber, Speculative = slate) plus dependency category tag (in-process, local-substitutable, ports & adapters, mock).
- **Files:** Monospaced list using font-mono text-sm.
- **Before / After diagram:** Two-column side-by-side centerpiece using the patterns below.
- **Problem:** One sentence stating what hurts.
- **Solution:** One sentence stating what changes.
- **Wins:** Bullets of 6 words or fewer (e.g. "Tests hit one interface", "Pricing logic stops leaking", "Delete 4 shallow wrappers").
- **ADR callout:** Optional one-line amber-tinted box when contradicting an ADR.
#### Diagram Patterns

Pick the pattern that fits each candidate and mix them for visual variety.

- **Mermaid graph:** Use flowchart, graph, or sequence diagrams for dependencies, call flow, or round-trip reduction. Wrap in a Tailwind card and use classDef to mark leakage red and deep modules dark: <div class="rounded-lg border border-slate-200 bg-white p-4"> <pre class="mermaid"> flowchart LR A[OrderHandler] --> B[OrderValidator] B --> C[OrderRepo] C -.leak.-> D[PricingClient] classDef leak stroke:#dc2626,stroke-width:2px; class C,D leak </pre> </div>
- **Hand-built boxes and arrows:** Render modules as bordered <div> boxes and arrows as absolute inline SVG <line> or <path> elements. Use when the "after" view should look like one thick-bordered deep module with faded internals.
- **Cross-section:** Use for layered shallowness. Stack horizontal bands (h-12 border-l-4). Before: 6 thin pass-through layers. After: 1 thick band with the consolidated responsibility.
- **Mass diagram:** Use when interface width matches implementation. Draw two rectangles per module (interface vs implementation). Before: tall interface, shallow implementation. After: short interface, tall implementation.
- **Call-graph collapse:** Before: nested boxes for a call tree. After: one box with now-internal calls faded inside.
#### Style Guidance

- Use an editorial layout with generous whitespace, not a dashboard. Serif headings (font-serif) pair well with stone/slate.
- Use color sparingly: one accent (emerald or indigo), red for leakage, amber for warnings.
- Keep diagrams around 320px tall so before and after sit side by side without scrolling.
- Style diagram module labels with text-xs uppercase tracking-wider so they read as schematics.
- Include only the Tailwind CDN and Mermaid ESM scripts. Keep the report static with no custom app JS.
One larger card with candidate name, one sentence explaining why, and an anchor link to its card.

#### Tone

##### Rule: Exact terms

Use: module, interface, implementation, depth, deep, shallow, seam, adapter, leverage, locality.

##### Rule: Forbidden substitutes

Never replace module with component, service, unit, layer, or wrapper. Never replace interface with API or signature. Never replace seam with boundary.

##### Examples

- "Order intake module is shallow: interface nearly matches implementation."
- "Pricing leaks across the seam."
- "Deepen: one interface, one place to test."
- "Two adapters justify the seam: HTTP in prod, in-memory in tests."
##### Rule: Wins phrasing

State gains in glossary terms ("locality: bugs concentrate in one module", "leverage: one interface, N call sites", "interface shrinks, implementation absorbs wrappers"). Avoid vague labels like "easier to maintain" or "cleaner code".

##### Rule: Concision

Cut hedging and filler ("it is worth noting"). Prefer bullets over sentences and cut unneeded bullets.
