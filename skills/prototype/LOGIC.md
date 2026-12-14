<document id="prototype-logic">
<overview>Build one self-contained HTML file (a shareable demo) so anyone can drive a state model by clicking buttons. Use this for business logic, state transitions, or data shapes that look fine on paper but break under real cases. Zero install lets a non-developer (designer, PM, domain expert) open and test the model directly. Write all labels in domain language, not code terms.</overview>

<when>
<item>"Does this state machine handle edge case X then Y?"</item>
<item>"Can this data model represent case Z?"</item>
<item>"How should this API feel before I write it?"</item>
<item>Any question answered by pressing buttons and watching state change.</item>
<redirect ref="UI.md">For visual design questions ("what should this look like?"), use UI.md instead.</redirect>
</when>

<process>
<step n="1" title="State the question">Write one visible intro paragraph at the top of the demo naming the state model and the question. Do not hide it in a code comment. Anyone returning to the demo later must see what question it answers.</step>

<step n="2" title="Isolate logic in a portable module">
<note>Put the core logic in one &lt;script&gt; block as a small, pure module that lifts into production later. The page around it is throwaway. The module is not.</note>
<shapes>
<shape name="Pure reducer">(state, action) =&gt; state. Best for discrete events over one state value.</shape>
<shape name="State machine">Explicit states and transitions. Best when legal actions per state are part of the question.</shape>
<shape name="Pure functions">Small functions over plain data. Best for transformations with no implicit current state.</shape>
<shape name="Class or module">Clear method surface. Best when logic owns ongoing internal state.</shape>
</shapes>
<note>Pick the shape that fits the question, not the page. Keep it pure: no DOM, no document, no button handlers inside it. The page calls the module, never the reverse. Once validated, lift the module directly into real code.</note>
</step>

<step n="3" title="Build the shareable HTML file">
<note>Use one plain HTML/CSS/JS file with everything inline. No framework, no bundler, no server. It must open by double-click and survive email. Write every label in domain language, not reducer or code terms.</note>
<layout>
<part n="1" name="Title and intro">One-line explanation of the question from Step 1.</part>
<part n="2" name="Current state">Full relevant state in a readable panel with labeled fields, not raw JSON. Re-render after every click and call out what just changed.</part>
<part n="3" name="Free-play buttons">One button per action, always available, so anyone can test actions in any order. Each click dispatches its action and re-renders state.</part>
<part n="4" name="Guided walkthroughs">One scenario per tab. Each tab shows a short plain-language description (setup and what to watch) above ordered step buttons. Each button runs that action and advances. Starting a walkthrough resets to a known initial state.</part>
</layout>
<note>Pick awkward scenarios: the happy path, a tricky edge case, and an illegal action attempt. Keep styling restrained: clean typography, generous spacing, one accent color, no animations or gimmicks.</note>
</step>

<step n="4" title="Hand it over">Send or open the file. Watch for reactions like "wait, that should not be possible" or "I assumed X would differ". Those expose bugs in the idea. Add new actions or scenarios as feedback arrives.</step>

<step n="5" title="Capture answer and prototype" ref="SKILL.md">Record the settled answer and follow SKILL.md. Lift the validated reducer, machine, or function set into the real module. Commit the self-contained HTML shell to the throwaway branch as a re-runnable primary source.</step>
</process>

<anti-patterns>
<avoid name="No tests">A prototype that needs tests is no longer a prototype.</avoid>
<avoid name="No real database">Keep state in memory unless persistence is the question.</avoid>
<avoid name="No generalizing">Answer one question. Skip "what if we support X later".</avoid>
<avoid name="No DOM in logic">If the pure module touches the DOM, document, or button handlers, it cannot lift cleanly. Keep the page as a thin shell.</avoid>
<avoid name="No framework, bundler, or server">A React app or dev server breaks double-click sharing.</avoid>
<avoid name="Never ship the HTML shell">The page exists for manual clicking. Only the logic module moves to production.</avoid>
</anti-patterns>
</document>
