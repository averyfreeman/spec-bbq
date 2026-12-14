<document>
<section><title>UI Prototype</title>
<p>Generate <strong>several radically different UI variations</strong> on a single route, switchable from a floating bottom bar. The user flips between variants in the browser, picks one (or steals bits from each), then throws the rest away.</p>
<p>If the question is about logic/state rather than what something looks like, this is the wrong branch. Use <link href="LOGIC.md">LOGIC.md</link>.</p>
<section><title>When this is the right shape</title>
<list><item>"What should this page look like?"
</item>
<item>"I want to see a few options for this dashboard before committing."
</item>
<item>"Try a different layout for the settings screen."
</item>
<item>Any time the user would otherwise spend a day picking between three vague mockups in their head.
</item>
</list>
</section>
<section><title>Two sub-shapes: strongly prefer sub-shape A</title>
<p>A UI prototype is much easier to judge when it's <strong>butting up against the rest of the app</strong>: real header, real sidebar, real data, real density. A throwaway route on its own is a vacuum: every variant looks fine in isolation. Default to sub-shape A whenever there's a plausible existing page to host the variants. Only reach for sub-shape B if the prototype genuinely has no nearby home.</p>
<section><title>Sub-shape A: adjustment to an existing page (preferred)</title>
<p>The route already exists. Variants are rendered <strong>on the same route</strong>, gated by a <code>?variant=</code> URL search param. The existing data fetching, params, and auth all stay. Only the rendering swaps. This is the default; pick it unless there's a specific reason not to.</p>
<p>If the prototype is for something that doesn't yet have a page but <em>would naturally live inside one</em> (a new section of the dashboard, a new card on the settings screen, a new step in an existing flow), it's still sub-shape A. Mount the variants inside the host page.</p>
</section>
<section><title>Sub-shape B: a new page (last resort)</title>
<p>Only use this when the thing being prototyped genuinely has no existing page to live inside (e.g. an entirely new top-level surface, or a flow that can't be embedded anywhere sensible).</p>
<p>Create a <strong>throwaway route</strong> following whatever routing convention the project already uses. Don't invent a new top-level structure. Name it so it's obviously a prototype (e.g. include the word <code>prototype</code> in the path or filename). Same <code>?variant=</code> pattern.</p>
<p>Before committing to sub-shape B, sanity-check: is there really no existing page this could be embedded in? An empty route hides design problems that a populated one would expose.</p>
<p>In both sub-shapes the floating bottom bar is identical.</p>
</section>
</section>
<section><title>Process</title>
<section><title>1. State the question and pick N</title>
<p>Default to <strong>3 variants</strong>. More than 5 stops being radically different and starts being noise, so cap there.</p>
<p>Write down the plan in one line, in the prototype's location or a top-of-file comment:</p>
<quote><p>"Three variants of the settings page, switchable via <code>?variant=</code>, on the existing <code>/settings</code> route."</p>
</quote>
<p>This works whether the user is here to push back or not.</p>
</section>
<section><title>2. Generate radically different variants</title>
<p>Draft each variant. Hold each one to:</p>
<list><item>The page's purpose and the data it has access to.
</item>
<item>The project's component library / styling system (TailwindCSS, shadcn, MUI, plain CSS, whatever).
</item>
<item>A clear exported component name, e.g. <code>VariantA</code>, <code>VariantB</code>, <code>VariantC</code>.
</item>
</list>
<p>Variants must be <strong>structurally different</strong>: different layout, different information hierarchy, different primary affordance, not just different colors. Three slightly-tweaked card grids isn't a UI prototype, it's wallpaper. If two drafts come out too similar, redo one with explicit "do not use a card grid" guidance.</p>
</section>
<section><title>3. Wire them together</title>
<p>Create a single switcher component on the route:</p>
<code lang="tsx"><![CDATA[// pseudo-code, adapt to the project's framework
const variant = searchParams.get('variant') ?? 'A';
return (
  <>
    {variant === 'A' && <VariantA {...data} />}
    {variant === 'B' && <VariantB {...data} />}
    {variant === 'C' && <VariantC {...data} />}
    <PrototypeSwitcher variants={['A','B','C']} current={variant} />
  </>
);
]]></code><p>For sub-shape A (existing page): keep all the existing data fetching above the switcher; only the rendered subtree changes per variant.</p>
<p>For sub-shape B (new page): the throwaway route under <code>/prototype/&lt;name&gt;</code> mounts the same switcher.</p>
</section>
<section><title>4. Build the floating switcher</title>
<p>A small fixed-position bar at the bottom-center of the screen with three pieces:</p>
<list><item><strong>Left arrow</strong>: cycles to the previous variant (wraps around).
</item>
<item><strong>Variant label</strong>: shows the current variant key and, if the variant exports a name, that name too. e.g. <code>B (Sidebar layout)</code>.
</item>
<item><strong>Right arrow</strong>: cycles forward (wraps around).
</item>
</list>
<p>Behavior:</p>
<list><item>Clicking an arrow updates the URL search param (use the framework's router, e.g. <code>router.replace</code> on Next, <code>navigate</code> on React Router, etc) so the variant is shareable and reload-stable.
</item>
<item>Keyboard: <code>←</code> and <code>→</code> arrow keys also cycle. Don't intercept arrow keys when an <code>&lt;input&gt;</code>, <code>&lt;textarea&gt;</code>, or <code>[contenteditable]</code> is focused.
</item>
<item>Visually distinct from the page (e.g. high-contrast pill, subtle shadow) so it's obviously not part of the design being evaluated.
</item>
<item>Hidden in production builds: gate on <code>process.env.NODE_ENV !== 'production'</code> or an equivalent check, so a stray prototype merge can't ship the bar to users.
</item>
</list>
<p>Put the switcher in a single shared component so both sub-shapes can reuse it. Locate it wherever shared UI lives in the project.</p>
</section>
<section><title>5. Hand it over</title>
<p>Surface the URL (and the <code>?variant=</code> keys). The user will flip through whenever they get to it. The interesting feedback is usually <strong>"I want the header from B with the sidebar from C"</strong>, which is the actual design they want.</p>
</section>
<section><title>6. Capture the answer and clean up</title>
<p>Once a variant has won, capture the answer (which variant and why), then capture the prototype the way the <link href="SKILL.md">SKILL</link> describes. Fold the winner into the real code and move the rest onto the throwaway branch, not into main:</p>
<list><item><strong>Sub-shape A</strong>: fold the winner into the existing page; drop the losing variants and the switcher from main.
</item>
<item><strong>Sub-shape B</strong>: promote the winning variant to a real route; drop the throwaway route and the switcher from main.
</item>
</list>
<p>The full set of variants is the primary source, so it lands on the throwaway branch, not the bin, since variant components and the switcher left in the main branch rot fast and confuse the next reader.</p>
</section>
</section>
<section><title>Anti-patterns</title>
<list><item><strong>Variants that differ only in color or copy.</strong> That's a tweak, not a prototype. Real variants disagree about structure.
</item>
<item><strong>Sharing too much code between variants.</strong> A shared <code>&lt;Header&gt;</code> is fine; a shared <code>&lt;Layout&gt;</code> defeats the point. Each variant should be free to throw out the layout.
</item>
<item><strong>Wiring variants to real mutations.</strong> Read-only prototypes are fine. If a variant needs to mutate, point it at a stub: the question is "what should this look like", not "does the backend work".
</item>
<item><strong>Promoting the prototype directly to production.</strong> The variant code was written under prototype constraints (no tests, minimal error handling). Rewrite it properly when you fold it in.
</item>
</list>

</section>
</section>
</document>
