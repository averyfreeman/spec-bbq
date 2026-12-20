# Logic

## Root

### Document

#### Overview

Build one self-contained HTML file (a shareable demo) so anyone can drive a state model by clicking buttons. Use this for business logic, state transitions, or data shapes that look fine on paper but break under real cases. Zero install lets a non-developer (designer, PM, domain expert) open and test the model directly. Write all labels in domain language, not code terms.

#### When

- "Does this state machine handle edge case X then Y?"
- "Can this data model represent case Z?"
- "How should this API feel before I write it?"
- Any question answered by pressing buttons and watching state change.
- **ref: UI.md:** For visual design questions ("what should this look like?"), use UI.md instead.
#### Process

##### 1. State the question

Write one visible intro paragraph at the top of the demo naming the state model and the question. Do not hide it in a code comment. Anyone returning to the demo later must see what question it answers.

##### 2. Isolate logic in a portable module

Put the core logic in one <script> block as a small, pure module that lifts into production later. The page around it is throwaway. The module is not.

###### Shapes

- **Pure reducer:** (state, action) => state. Best for discrete events over one state value.
- **State machine:** Explicit states and transitions. Best when legal actions per state are part of the question.
- **Pure functions:** Small functions over plain data. Best for transformations with no implicit current state.
- **Class or module:** Clear method surface. Best when logic owns ongoing internal state.
Pick the shape that fits the question, not the page. Keep it pure: no DOM, no document, no button handlers inside it. The page calls the module, never the reverse. Once validated, lift the module directly into real code.

##### 3. Build the shareable HTML file

Use one plain HTML/CSS/JS file with everything inline. No framework, no bundler, no server. It must open by double-click and survive email. Write every label in domain language, not reducer or code terms.

###### Layout

- **n: 1; name: Title and intro:** One-line explanation of the question from Step 1.
- **n: 2; name: Current state:** Full relevant state in a readable panel with labeled fields, not raw JSON. Re-render after every click and call out what just changed.
- **n: 3; name: Free-play buttons:** One button per action, always available, so anyone can test actions in any order. Each click dispatches its action and re-renders state.
- **n: 4; name: Guided walkthroughs:** One scenario per tab. Each tab shows a short plain-language description (setup and what to watch) above ordered step buttons. Each button runs that action and advances. Starting a walkthrough resets to a known initial state.
Pick awkward scenarios: the happy path, a tricky edge case, and an illegal action attempt. Keep styling restrained: clean typography, generous spacing, one accent color, no animations or gimmicks.

##### 4. Hand it over

Send or open the file. Watch for reactions like "wait, that should not be possible" or "I assumed X would differ". Those expose bugs in the idea. Add new actions or scenarios as feedback arrives.

##### 5. Capture answer and prototype

Record the settled answer and follow SKILL.md. Lift the validated reducer, machine, or function set into the real module. Commit the self-contained HTML shell to the throwaway branch as a re-runnable primary source.

#### Anti Patterns

- **No tests:** A prototype that needs tests is no longer a prototype.
- **No real database:** Keep state in memory unless persistence is the question.
- **No generalizing:** Answer one question. Skip "what if we support X later".
- **No DOM in logic:** If the pure module touches the DOM, document, or button handlers, it cannot lift cleanly. Keep the page as a thin shell.
- **No framework, bundler, or server:** A React app or dev server breaks double-click sharing.
- **Never ship the HTML shell:** The page exists for manual clicking. Only the logic module moves to production.
