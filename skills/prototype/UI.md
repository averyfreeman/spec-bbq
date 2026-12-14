<document id="prototype-ui">
<overview>Build several radically different UI variations on one route, switchable from a floating bottom bar. The user flips between variants in the browser, picks one or combines parts, and discards the rest.</overview>
<redirect ref="LOGIC.md">For logic or state questions, use LOGIC.md instead.</redirect>

<when>
<item>"What should this page look like?"</item>
<item>"Show a few options for this dashboard before committing."</item>
<item>"Try a different layout for the settings screen."</item>
<item>Any time comparing real browser options beats guessing between vague mockups.</item>
</when>

<sub-shapes preference="Strongly prefer Sub-shape A. Variants are easier to judge beside the real header, sidebar, data, and density. An empty route hides design problems.">
<sub-shape id="A" status="preferred" title="Adjustment to an existing page">Render variants on the existing route, gated by a ?variant= URL search param. Keep existing data fetching, params, and auth intact. Swap only the rendered subtree. Use Sub-shape A for new features that naturally live inside an existing page (a dashboard section, settings card, or flow step).</sub-shape>
<sub-shape id="B" status="last-resort" title="A new page">Use only when no existing page can host the feature (a brand-new top-level surface or standalone flow). Create a throwaway route following the project's routing convention. Do not invent a new top-level structure. Include "prototype" in the path or filename and use the same ?variant= param. Double-check whether an existing page can host it first. Both sub-shapes use the same floating bottom bar.</sub-shape>
</sub-shapes>

<process>
<step n="1" title="State the question and pick N">Default to 3 variants. Cap at 5, since more creates noise. Write a one-line plan in the prototype location or a top comment, for example: "Three variants of the settings page, switchable via ?variant=, on the existing /settings route."</step>

<step n="2" title="Generate radically different variants">
<requirements>
<item>Match the page's purpose and available data.</item>
<item>Use the project's component library and styling system (TailwindCSS, shadcn, MUI, plain CSS).</item>
<item>Export clear component names: VariantA, VariantB, VariantC.</item>
</requirements>
<note>Make variants structurally different: different layout, information hierarchy, and primary affordance, not just color changes. Three similar card grids fail the goal. If two drafts look similar, redo one without a card grid.</note>
</step>

<step n="3" title="Wire them together">
<snippet lang="tsx"><![CDATA[// pseudo-code, adapt to the project's framework
const variant = searchParams.get('variant') ?? 'A';
return (
  <>
    {variant === 'A' && <VariantA {...data} />}
    {variant === 'B' && <VariantB {...data} />}
    {variant === 'C' && <VariantC {...data} />}
    <PrototypeSwitcher variants={['A','B','C']} current={variant} />
  </>
);
]]></snippet>
<note>Sub-shape A: keep existing data fetching above the switcher and swap only the subtree. Sub-shape B: mount the same switcher on /prototype/&lt;name&gt;.</note>
</step>

<step n="4" title="Build the floating switcher">
<note>Place a fixed bottom-center bar in one shared component inside the project's shared UI folder so both sub-shapes reuse it.</note>
<parts>
<part name="Left arrow">Cycles to previous variant and wraps around.</part>
<part name="Variant label">Shows current key and optional exported name, e.g. B (Sidebar layout).</part>
<part name="Right arrow">Cycles to next variant and wraps around.</part>
</parts>
<behavior>
<item>Arrows update the ?variant= URL param via the framework router (router.replace on Next, navigate on React Router) for shareable, reload-stable links.</item>
<item>Keyboard ← and → arrows also cycle. Do not intercept arrow keys when an &lt;input&gt;, &lt;textarea&gt;, or [contenteditable] has focus.</item>
<item>Style it distinctly from the page (high-contrast pill, subtle shadow) so it reads as tooling, not UI under test.</item>
<item>Hide in production builds via process.env.NODE_ENV !== 'production' or equivalent.</item>
</behavior>
</step>

<step n="5" title="Hand it over">Share the URL and ?variant= keys. Expect hybrid feedback like "header from B with sidebar from C".</step>

<step n="6" title="Capture answer and clean up" ref="SKILL.md">
<note>Record which variant won and why, then follow SKILL.md. Fold the winner into real code and move all variants and the switcher to the throwaway branch as primary source so dead prototypes do not rot on main.</note>
<item shape="A">Fold the winner into the existing page. Remove losing variants and switcher from main.</item>
<item shape="B">Promote the winner to a real route. Remove the throwaway route and switcher from main.</item>
</step>
</process>

<anti-patterns>
<avoid name="Color or copy tweaks">Real variants disagree on structure, not styling.</avoid>
<avoid name="Shared layout">A shared &lt;Header&gt; is fine. A shared &lt;Layout&gt; blocks structural variation.</avoid>
<avoid name="Real mutations">Read-only is fine. Stub any mutations. The question is visual, not backend behavior.</avoid>
<avoid name="Direct promotion to production">Prototype code skips tests and error handling. Rewrite the winning variant properly when folding it in.</avoid>
</anti-patterns>
</document>
