# Ui

## Root

### Document

#### Overview

Build several radically different UI variations on one route, switchable from a floating bottom bar. The user flips between variants in the browser, picks one or combines parts, and discards the rest.

- **ref: LOGIC.md:** For logic or state questions, use LOGIC.md instead.
#### When

- "What should this page look like?"
- "Show a few options for this dashboard before committing."
- "Try a different layout for the settings screen."
- Any time comparing real browser options beats guessing between vague mockups.
#### Sub Shapes

- **status: preferred; title: Adjustment to an existing page:** Render variants on the existing route, gated by a ?variant= URL search param. Keep existing data fetching, params, and auth intact. Swap only the rendered subtree. Use Sub-shape A for new features that naturally live inside an existing page (a dashboard section, settings card, or flow step).
- **status: last-resort; title: A new page:** Use only when no existing page can host the feature (a brand-new top-level surface or standalone flow). Create a throwaway route following the project's routing convention. Do not invent a new top-level structure. Include "prototype" in the path or filename and use the same ?variant= param. Double-check whether an existing page can host it first. Both sub-shapes use the same floating bottom bar.
#### Process

##### 1. State the question and pick N

Default to 3 variants. Cap at 5, since more creates noise. Write a one-line plan in the prototype location or a top comment, for example: "Three variants of the settings page, switchable via ?variant=, on the existing /settings route."

##### 2. Generate radically different variants

###### Requirements

- Match the page's purpose and available data.
- Use the project's component library and styling system (TailwindCSS, shadcn, MUI, plain CSS).
- Export clear component names: VariantA, VariantB, VariantC.
Make variants structurally different: different layout, information hierarchy, and primary affordance, not just color changes. Three similar card grids fail the goal. If two drafts look similar, redo one without a card grid.

##### 3. Wire them together

- **lang: tsx:** // pseudo-code, adapt to the project's framework const variant = searchParams.get('variant') ?? 'A'; return ( <> {variant === 'A' && <VariantA {...data} />} {variant === 'B' && <VariantB {...data} />} {variant === 'C' && <VariantC {...data} />} <PrototypeSwitcher variants={['A','B','C']} current={variant} /> </> );
Sub-shape A: keep existing data fetching above the switcher and swap only the subtree. Sub-shape B: mount the same switcher on /prototype/<name>.

##### 4. Build the floating switcher

Place a fixed bottom-center bar in one shared component inside the project's shared UI folder so both sub-shapes reuse it.

###### Parts

- **Left arrow:** Cycles to previous variant and wraps around.
- **Variant label:** Shows current key and optional exported name, e.g. B (Sidebar layout).
- **Right arrow:** Cycles to next variant and wraps around.
###### Behavior

- Arrows update the ?variant= URL param via the framework router (router.replace on Next, navigate on React Router) for shareable, reload-stable links.
- Keyboard ← and → arrows also cycle. Do not intercept arrow keys when an <input>, <textarea>, or [contenteditable] has focus.
- Style it distinctly from the page (high-contrast pill, subtle shadow) so it reads as tooling, not UI under test.
- Hide in production builds via process.env.NODE_ENV !== 'production' or equivalent.
##### 5. Hand it over

Share the URL and ?variant= keys. Expect hybrid feedback like "header from B with sidebar from C".

##### 6. Capture answer and clean up

Record which variant won and why, then follow SKILL.md. Fold the winner into real code and move all variants and the switcher to the throwaway branch as primary source so dead prototypes do not rot on main.

- **shape: A:** Fold the winner into the existing page. Remove losing variants and switcher from main.
- **shape: B:** Promote the winner to a real route. Remove the throwaway route and switcher from main.
#### Anti Patterns

- **Color or copy tweaks:** Real variants disagree on structure, not styling.
- **Shared layout:** A shared <Header> is fine. A shared <Layout> blocks structural variation.
- **Real mutations:** Read-only is fine. Stub any mutations. The question is visual, not backend behavior.
- **Direct promotion to production:** Prototype code skips tests and error handling. Rewrite the winning variant properly when folding it in.
