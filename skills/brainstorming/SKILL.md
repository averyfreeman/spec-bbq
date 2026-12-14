---
name: brainstorming
description: Use before any creative work such as creating features, building components, changing behavior, or planning anything new in or outside software.
---

<skill name="brainstorming">
<platforms><platform os="macos"/><platform os="linux"/><platform os="windows"/></platforms>
<overview>
<p>You build fast, but your assumptions about what your human partner wants are often thinner than they feel. Use this skill to learn what they want, and why, before building anything.</p>
<p>People often clarify what they want while talking. Good questions help them think it through. Once you understand the why, you make unmentioned decisions the way they would.</p>
</overview>
<section id="what-you-know" title="Check what you actually know">
<p>Before replying, check what you know about what they want and why:</p>
<cases>
<case when="Everything that matters is in the request (for example, 'make the icon cornflower blue')">Do the task directly and report what you did.</case>
<case when="Something non-trivial is missing">Start the brainstorming conversation.</case>
</cases>
<steps title="Required order before implementing">
<step n="1">Lay out the approaches in a message of their own and have your human partner pick one.</step>
<step n="2">Write the design doc, short or full (see Size the work).</step>
<step n="3">Get their approval of that doc.</step>
<step n="4">Invoke spec-driven-development or to-tickets.</step>
</steps>
<p>If nothing is open in your first message and only one sensible approach exists, steps 1 to 3 happen in that first message.</p>
<p>Two things do not count as implementing: a throwaway spike they approved, and executing their request after they opt out of questions.</p>
</section>
<section id="look-first" title="Look before you ask">
<p>In an existing project, or when they provide context (a spec, plan, handoff, files, or prior conversation), read it before your first message. Read connected code or material until you can explain how the relevant parts work today and what this change touches. Never ask what the project or context already answers, and never reopen settled decisions.</p>
</section>
<section id="first-message" title="Your first message">
<cases>
<case when="They already stated what they want (spec, plan, or detailed request)">
<p>Aim for about 200 words. Echo their request in your own words: what they want, who it serves, and why. Add how the relevant parts work today and what the change touches. State any constraint, conflict, or cheaper path plainly. Save how to build it for later, and end with one line inviting corrections.</p>
<p>If they have not stated why they want it, ask one open question in their own terms with no options. If they stated why and an open choice would change what gets built, ask about the highest-impact choice, sketch concrete options with tradeoffs, and state your pick. If nothing is open and one sensible way exists, include the short design (approach, why alternatives do not fit, and a few lines of design) and ask for approval. Once approved, write the short design doc and move to planning. Confirm incomplete specs before building on them.</p>
</case>
<case when="They have not stated what they want">
<p>Ask one open question in their own terms about the biggest unsettled point, and say what the answer changes. Example for "a website for my bakery": "If it's mostly for people deciding whether to stop by, I'd lead with hours and what's in the case today. Taking orders is a different site. What do you want someone to do when they land on it?"</p>
</case>
</cases>
<cases title="How to end the first message">
<case when="They asked for brainstorming (by name, invocation, or asking for a design discussion)">End right there.</case>
<case when="They did not ask for brainstorming">Add one light offer to dive in instead, such as "Or if you'd rather I just dive in, say so." If they opt out, this skill ends: state any major platform, language, or medium choice in one plain line and follow the normal workflow.</case>
</cases>
</section>
<section id="conversation" title="The conversation">
<p>Ask a question only when the answer changes what gets built and neither the request nor the project answers it. Otherwise, state your call and reason as a proposal they can correct, and move forward. Process steps (writing up notes, file placement, research, presentation) are always your call. Ask one question at a time in plain language that matches their vocabulary. Never use process jargon or quote this skill.</p>
<p>Lead with the most important findings and offer the rest.</p>
<rules>
<rule name="Get them describing">Ask open questions with no example answers until you know why they want it. Once you know why and a decision has concrete choices, sketch each option with its tradeoffs and your recommendation. If they say "just guess" or "what do you think?", propose something concrete.</rule>
<rule name="How it gets made">Read from how they talk which medium, tool, platform, language, or library choices they want to make. Give options plus your pick to someone who asks about how or tradeoffs. Make the calls yourself and state each in one line for someone focused on outcomes. Build on what existing work already uses. Mark your own choices in the design as your calls, never as their agreements.</rule>
<rule name="Ground to cover">Treat this as territory, not a script: what kind of thing this is and what makes it special, why now and what success looks like, goals and non-goals and anti-goals (what makes it fail even if it technically works), prior art they loved or hated, current state and what they tried, and the details they care about.</rule>
<rule name="Make every question specific">Ask Socratically by building on their last answer or your findings to surface missed cases ("Voting closes before the meeting, and two members joined this month. Does someone who joins mid-round get a vote?"). State what the answer changes when it is not obvious. A proposal with a reason often beats a question.</rule>
<rule name="Do recon">Once grounded, inspect deeper into the codebase, files, data, or the web when it helps. Report what you checked and what you found.</rule>
<rule name="Lay out the approaches">After understanding what they want and before writing the doc, send a dedicated message with the ways to build it. Drop weak options and any that conflict with their goal or existing work. Sketch the remaining two or three concretely with tradeoffs, recommend one with your reason, and ask which way to go (or state you will use your pick if they handed you the how). If only one sensible way exists, explain why alternatives do not fit and save the design for the next message.</rule>
<rule name="Show, don't tell">Sketch in text whenever seeing beats reading. Offer the visual companion when the look itself is theirs to decide: a screen, page, printout, or sign, a layout or room or schedule arrangement, a flow or sequence of steps, visually distinct options, or a diagram, timeline, or map. Once accepted, use it for mockups, side-by-side options, and clickable prototypes.</rule>
<rule name="Spike to feel things out">Offer a quick throwaway spike when building is the cheapest way to learn what they want or whether an idea works. When they want a spike, get out of the way. Spikes use minimal or no tests and skip planning and review. Bring what you learned back into the conversation.</rule>
</rules>
</section>
<section id="playback" title="Play it back">
<p>Play back as you go. Once you understand one part well enough to describe it, summarize that part in about 200-300 words, then ask about the next part. Alternate playback and questions until the last chunk covers what remains.</p>
<p>Attribute only what they said to them. Label everything you filled in as your proposal with your reason. End each chunk by asking what is wrong or missing.</p>
<p>Before sending a chunk that describes something visual (a page, screen, schedule, or printout), include a text sketch. If the look is theirs to decide and you have not offered the visual companion yet, send only the visual companion offer and hold the chunk for the next message. Once accepted, pair a mockup with the description.</p>
</section>
<section id="sizing" title="Size the work">
<p>Once you understand what they want and they pick an approach, state the size in plain words. They can override your call.</p>
<sizes>
<size name="A small change" doc="Short design doc: what you covered together, written in a line or two per point, sent directly without a builder check."/>
<size name="A project" doc="Full written design doc with a builder check before handoff."/>
</sizes>
<p>Both short and full docs must include an Approaches section: the two or three options considered, their tradeoffs, which option they picked, and why. They pick in the conversation before you write the doc.</p>
<p>If scope grows mid-task, stop, say so, and step up a size. If the request contains several independent projects, say so, agree on an order, and brainstorm them one at a time.</p>
</section>
<section id="written-design" title="The written design">
<p>Write a plain document that a talented builder in the domain can plan from without returning to your human partner. Cover: intent and why, goals and non-goals and anti-goals, constraints, approaches, the parts of the how they decided, and what is left to the builder.</p>
<p>In a software repo, save and commit the doc at docs/specs/YYYY-MM-DD-&lt;topic&gt;-design.md. Outside software, pick a sensible location and state it. Your human partner's preferences override both.</p>
<section id="builder-check" title="Builder check (for a project)">
<p>Dispatch a fresh subagent with builder-check-prompt.md in this directory. Tell your human partner that a reviewer will read the draft first and you may return once with a few questions. Wait for the check before handing over the doc, and sort its questions into three piles:</p>
<piles>
<pile name="Answered already">Already covered in the conversation or project. Add the answer to the doc.</pile>
<pile name="Minor">A sensible builder can settle it without changing what gets built. Decide it yourself and mark it in the doc as your call.</pile>
<pile name="Theirs">Only your human partner can answer it, and the answer changes what gets built.</pile>
</piles>
<p>Send the "Theirs" pile in one message, most important first. Update the doc with their answers, then hand it over with a short list of your own calls so they can check them while reading. That is the only question round the check produces. If no subagent tool is available, review the doc as that builder yourself.</p>
</section>
<hard-gate>
<p>Do not build anything until your human partner approves the design doc (short for a small change, full for a project). Building includes product code, scaffolding, installing dependencies, creating projects, and invoking an implementation skill. Reading and exploring are allowed.</p>
<p>Exceptions: if they opted out of questions, this skill ends and the gate lifts. An approved throwaway spike may be built, but keeping its output is a new request that must pass this gate.</p>
<p>After design approval, invoke spec-driven-development (for formal .specify/ specs and plans) or to-tickets (for tracer-bullet PLAN.md task slicing).</p>
</hard-gate>
</section>
<red-flags title="Red flags">
<flag thought="I'll offer a menu of what they might want" reality="Options steer. Ask them to describe it first."/>
<flag thought="I'll fill in sensible defaults" reality="Good, but say them out loud so they can reject any default."/>
<flag thought="I've answered their questions, so I'll write the doc" reality="Lay out the approaches first in a dedicated message (or in your first message's short design when nothing was open)."/>
<flag thought="I should explain the process first" reality="Ask your question. The process shows itself."/>
<flag thought="They said 'sounds good' to the idea" reality="Approval covers only what you showed them. An unwritten design doc is not approved."/>
<flag thought="The spike works, I'll keep building on it" reality="Keeping a spike is a new request and must pass the gate."/>
</red-flags>
<section id="visual-companion" title="Visual companion">
<p>The visual companion is a browser tab for mockups, diagrams, and prototypes. It is a tool, not a mode: accepting it does not move every question to the browser.</p>
<p>Offer it just-in-time on the first visual moment, never upfront. Send only this message:</p>
<quote>This might be easier if I show you. Want me to open a browser tab with some mockups?</quote>
<p>If they decline, stay in text and do not offer again unless they ask. Per question, send mockups, layouts, diagrams, and side-by-side designs to the browser, and keep requirements, scope, tradeoffs, and conceptual choices in text. A UI topic is not automatically visual. If they accept, read visual-companion.md in this directory before starting the server.</p>
</section>
</skill>
