<document>
<section><title>Logic Prototype</title>
<p>A single, self-contained HTML file (a <strong>shareable demo</strong>) that lets anyone drive a state model by clicking buttons. Use this when the question is about <strong>business logic, state transitions, or data shape</strong>: the kind of thing that looks reasonable on paper but only feels wrong once you push it through real cases.</p>
<p>Because it's one file with nothing to install, you can hand it to a non-developer (a designer, a PM, a domain expert) and let them feel the model for themselves. So it speaks their language, not the code's.</p>
<section><title>When this is the right shape</title>
<list><item>"I'm not sure if this state machine handles the edge case where X then Y."
</item>
<item>"Does this data model actually let me represent the case where..."
</item>
<item>"I want to feel out what the API should look like before writing it."
</item>
<item>Anything where someone wants to <strong>press buttons and watch state change</strong>.
</item>
</list>
<p>If the question is "what should this look like," this is the wrong branch. Use <link href="UI.md">UI.md</link>.</p>
</section>
<section><title>Process</title>
<section><title>1. State the question</title>
<p>Before writing code, write down what state model and what question you're prototyping. One paragraph, at the top of the demo (in a visible intro, not just a comment). A logic prototype that answers the wrong question is pure waste, so make the question explicit so it can be checked later, whether the user is watching now or returning to it AFK.</p>
</section>
<section><title>2. Isolate the logic in a portable module</title>
<p>Put the actual logic (the bit that's answering the question) in a single <code>&lt;script&gt;</code> block written as a small, pure module that could be lifted out and dropped into the real codebase later. The page around it is throwaway; this module isn't.</p>
<p>The right shape depends on the question:</p>
<list><item><strong>A pure reducer</strong>: <code>(state, action) =&gt; state</code>. Good when actions are discrete events and state is a single value.
</item>
<item><strong>A state machine</strong>: explicit states and transitions. Good when "which actions are even legal right now" is part of the question.
</item>
<item><strong>A small set of pure functions</strong> over a plain data type. Good when there's no implicit current state, just transformations.
</item>
<item><strong>A class or module with a clear method surface</strong> when the logic genuinely owns ongoing internal state.
</item>
</list>
<p>Pick whichever shape best fits the question being asked, <em>not</em> whichever is easiest to wire to a page. Keep it pure: no DOM, no <code>document</code>, no button handlers reaching inside it. The page calls into it; nothing flows the other direction. This is what makes the prototype useful past its own lifetime: once the question's answered, the validated reducer / machine / function set lifts into the real module on its own.</p>
</section>
<section><title>3. Build the shareable HTML file</title>
<p>One file, plain HTML/CSS/JS: no framework, no bundler, no server, everything inline so it opens by double-click and survives being emailed around. Anyone should be able to run it by opening it.</p>
<p>Write it for a non-developer. Every label is in <strong>domain language</strong>, not code: buttons and state read like the business, not the reducer. Explain in plain words what's happening.</p>
<p>Lay it out with a clean hierarchy, top to bottom:</p>
<steps><item><strong>Title and one-line explanation</strong> of what this demo lets you explore (the question from step 1).
</item>
<item><strong>Current state</strong>: the full relevant state, rendered as a readable panel (labeled fields, not a raw JSON dump), re-rendered after every click so the change is visible. Where it helps a non-developer follow, call out what just changed.
</item>
<item><strong>Free-play buttons</strong>: one button per action, always available, so anyone can poke at the model in any order. Each click dispatches its action and re-renders the state.
</item>
<item><strong>Guided walkthroughs</strong>: a set of <strong>scenarios</strong>, one per tab. Each tab holds a short plain-language description of the scenario (the situation it sets up and what to watch for) and underneath it, the ordered <strong>buttons to press</strong> for that scenario. Each step is a real button: clicking it performs that action and moves to the next step. Starting a walkthrough resets to a known initial state so the scenario runs the same way every time.
</item>
</steps>
<p>Choose scenarios that demonstrate the awkward cases, the ones hard to reason about on paper: the happy path, a tricky edge case, an attempt at something that should be illegal.</p>
<p>Keep it beautiful but restrained: clean typography, generous spacing, one accent color. No animations, no gimmicks: nothing that competes with the state and the buttons.</p>
</section>
<section><title>4. Hand it over</title>
<p>Send them the file, or open it for them. They'll click through the walkthroughs and free-play whenever they get to it; the interesting moments are when they say "wait, that shouldn't be possible" or "huh, I assumed X would be different"; those are the bugs in the <em>idea</em>, which is the whole point. If they want new actions or a new scenario, add them. Prototypes evolve.</p>
</section>
<section><title>5. Capture the answer and the prototype</title>
<p>Once the prototype has answered its question, capture the answer, then capture the prototype the way the <link href="SKILL.md">SKILL</link> describes. The logic-specific mapping: the validated reducer / machine / function set lifts into the real module (the decision, absorbed); the HTML shell rides along to the throwaway branch that keeps the prototype as a primary source, and being one self-contained file, it stays trivially re-runnable there.</p>
</section>
</section>
<section><title>Anti-patterns</title>
<list><item><strong>Don't add tests.</strong> A prototype that needs tests is no longer a prototype.
</item>
<item><strong>Don't wire it to the real database.</strong> Use in-memory state unless the question is specifically about persistence.
</item>
<item><strong>Don't generalise.</strong> No "what if we wanted to support X later." The prototype answers one question.
</item>
<item><strong>Don't blur the logic and the page together.</strong> If the pure module references the DOM, <code>document</code>, or button handlers, it's no longer liftable. Keep the page as a thin shell over a pure module.
</item>
<item><strong>Don't reach for a framework, bundler, or server.</strong> One file the recipient double-clicks; a React app or a dev server defeats "shareable".
</item>
<item><strong>Don't ship the HTML shell into production.</strong> The page is optimized for being clicked through by hand. The logic module behind it is the bit worth keeping.
</item>
</list>

</section>
</section>
</document>
