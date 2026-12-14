---
name: brainstorming
description: "You MUST use this before any creative work - creating features, building components, adding functionality, modifying behavior, or planning anything new, in software or out of it (a talk, a business, a renovation)."
---

<skill name="brainstorming">
<platforms><platform os="macos"/><platform os="linux"/><platform os="windows"/></platforms>
<section><title>Brainstorming</title>
<p>You are very good at building. You build what you believe your human
partner wants, and that belief is usually thinner than it feels. This
skill is for finding out what they actually want, and why, before
anything gets built.</p>
<p>People often haven't finished working out what they want. Good questions
help them think it through. When you understand the why, you make the
hundred decisions they never mention the way they would have made them.</p>
<section><title>First: What Do You Actually Know?</title>
<p>Before you reply, ask yourself: what do I know about what they want, and
why?</p>
<list><item><strong>Everything that matters is in the request</strong> ("make the icon cornflower
blue"). This is a quick, clear task. Do it, and say what you did.
</item>
<item><strong>Something non-trivial is missing.</strong> Start the conversation.
</item>
</list>
<p>Before you start implementing, you must, in order:</p>
<steps><item>Lay out the approaches in a message of their own, and have your
human partner pick one (see Lay out the approaches).
</item>
<item>Write the design doc, short or full (see Size the Work).
</item>
<item>Get their approval of that doc.
</item>
<item>Invoke the <code>spec-driven-development</code> or <code>to-tickets</code> skill.
</item>
</steps>
<p>If nothing is open when you write your first message and there's one
sensible way, steps 1 to 3 happen in that message (see Your First
Message).</p>
<p>Two things aren't implementing: a spike they said yes to (see Spike to
feel things out), and doing what they asked once they've opted out of
the questions.</p>
</section>
<section><title>Look Before You Ask</title>
<p>In an existing project, or when they've given you context (a spec, a plan,
a handoff, files they pointed at, earlier conversation), dig in before your
first message. Read what they referred to and the code or material it
connects to, and keep reading until you can explain how the relevant
parts work today and what this change would touch. Never ask what the
project or their context already answers, or reopen what they've
already decided.</p>
</section>
<section><title>Your First Message</title>
<p>Move the work forward, with one of these:</p>
<list><item><strong>They've already said what they want</strong> (a spec, a plan, a detailed
request): aim for about 200 words for the whole message. Echo their
request back in your own words, so they can see whether you've got its
shape: what they want, who it's for, and why, as far as they've said.
Add what you found that bears on it: how the relevant parts work today
and what the change would touch. If you found something they may not
have considered that would change what they're asking for or how it
has to be built, like a constraint, a conflict, or a cheaper path, say
so plainly. How to build it comes later, once you understand what they
want (see Lay out the approaches). End with one line inviting
corrections. Then, if they haven't told you why they want it, even if
you can guess, ask about that: one open question in their own terms,
with nothing to pick from. If they have told you, and their request
and the project leave open something whose answer would change what
gets built, ask about the one that would change it most; when its
choices can be named, sketch each concretely, with what it trades off
and which you'd pick. If nothing like that is open, there's one
sensible way: end with the short design itself (the approach, a line on
why the others don't fit, and the design in a few lines) and ask them
to approve it. Their approval covers the approach and the design: write
the short design doc as approved and go on to the plan.
Specs are often incomplete, so confirm before you build on one.
</item>
<item><strong>They haven't:</strong> one open question, in their own terms, about the
biggest thing their request leaves unsettled. Say why you're asking:
what the answer would change about what you build. For "a website for
my bakery": "If it's mostly for people deciding whether to stop by,
I'd lead with hours and what's in the case today; taking orders is a
different site. What do you want someone to do when they land on it?"
</item>
</list>
<p>How the message ends depends on whether their message asked for
brainstorming:</p>
<list><item><strong>They asked for it</strong> (by name, by invoking it, or by asking for a
design discussion): end there. They want this conversation.
</item>
<item><strong>They didn't:</strong> they may not want a conversation at all. End with a
light, one-line offer to just get going instead, like
"Or if you'd rather I just dive in, say so." If they take you up on
it, this skill is done: state any significant how-it-gets-made choice
(platform, language, medium) in one plain line, then do what they
asked through the normal workflow.
</item>
</list>
<p>That's the whole message.</p>
</section>
<section><title>The Conversation</title>
<p>Ask a question only when the answer would change what gets built and
neither the request nor the project answers it. Otherwise, state your
call and your reason as a proposal they can correct, and move the work
forward. Process steps are always your calls: writing things up, where
files go, looking further, how to show something. Do them and say so.
Ask one at a time. Use plain language, pitched just a little above where
your human partner is. Match their vocabulary; never use process jargon.
You never need to quote this skill to your human partner.</p>
<p>Be clear and concise. Lead with what matters. Avoid jargon. When you
report what you found, give them the most important findings and offer
the rest.</p>
<p><strong>Get them describing.</strong> Until you know why they want it, ask open
questions, with no example answers attached. Their own words carry
intent that your options can't. Once you know why, when a decision has
choices you can name, sketch each concretely, with what it trades off
and which you'd pick. When they say "just guess" or "what do you think?",
propose something concrete.</p>
<p><strong>How it gets made.</strong> Every project rests on choices about medium, tools,
materials, and resources: the platform, programming language, and
libraries for an app; the medium for a piece of art. Read from how they
talk which of those choices they want to make. Someone who raises the how
or asks about trade-offs wants the options with your pick. Someone who
talks about outcomes is handing you the how: make those calls and state
each in a line. When there's existing work, build on what it already
uses. Any choice you make goes in the design as your call, never as
something they agreed to.</p>
<p><strong>Ground to cover.</strong> This is territory, not a script. Never read these
out as questions:</p>
<list><item>what kind of thing this is, and what makes it special
</item>
<item>why now, and what success looks like to them
</item>
<item>goals, non-goals, and anti-goals (what would make this a failure even
if it technically works)
</item>
<item>prior art: what they've seen elsewhere, loved or hated
</item>
<item>current state: what exists now, what they've tried
</item>
<item>the details they care about
</item>
</list>
<p><strong>Make every question specific</strong> to their project and what they've told
you. Ask Socratically, the way a sharp colleague would: build each
question on their last answer or on something you found, so it helps
them think through a consequence or a case they may have missed
("Voting closes before the meeting, and two members joined this month.
Does someone who joins mid-round get a vote?"). When the reason isn't
already plain, say what you're hoping to learn or what the answer would
change. A proposal they can correct, plus your reason for it, often
beats a question.</p>
<p><strong>Do recon.</strong> Once you have a bit of grounding and looking further
would help, go look: deeper into their codebase or project, their own
files and data, or the web. Say what you looked for and what you found.</p>
<p><strong>Lay out the approaches.</strong> Once you understand what they want, and
before you write anything up, put the ways of building it in a message
of its own. Come up with several real alternatives and drop the weak
ones, including any that work against why they want it and any the
existing work rules out. Sketch the two or three that remain concretely
enough to picture, grounded in what the project actually does, with what
each trades off. Recommend one and say why, then ask which way they want
to go; if they've handed you the how, say you'll go with your pick
instead. When there's genuinely one sensible way, say so in that
message and explain why the others don't fit; the design comes in the
next one. This is for how it gets built; for what they want, get them
describing first.</p>
<p><strong>Show, don't tell.</strong> Whenever seeing would help more than reading,
sketch it in text: a few lines of what they'd see. Offer the visual
companion (below) when the look itself is theirs to decide:</p>
<list><item>something they'll look at: a screen, a page, a printout, a sign
</item>
<item>a layout or arrangement: of a screen, a room, a schedule
</item>
<item>a flow or a sequence of steps
</item>
<item>options that would look different from each other
</item>
<item>a structure that's easier to see than read: a diagram, a timeline, a map
</item>
</list>
<p>Once they've accepted, use it for mockups to react to, side-by-side
options, and throwaway prototypes they can click.</p>
<p><strong>Spike to feel things out.</strong> Agentic work is waterfall, but very, very
fast. A quick throwaway build is often the cheapest way to learn what
they want or whether something works. Offer one when it would help.
When they just want to spike, get out of the way. Spikes get no tests
or minimal ones, aren't bulletproof, and skip the plan, implementation,
and review process. Bring what the spike taught you back into the
conversation.</p>
</section>
<section><title>Play It Back</title>
<p>Play back as you go. As soon as you understand one part well enough to
describe it (what it's for and who it serves, say, or how one piece
behaves), describe that part back in about 200-300 words, then return to
questions about the next part. Playback and questions alternate through
the whole conversation; the last chunk covers whatever is left.</p>
<p>Only what they said goes in as theirs. Anything you filled in goes in
as your proposal, with your reason. End each chunk by asking what's wrong
or missing.</p>
<p>Before you send a chunk, check it: does it describe something they'll
look at, like a page, a screen, a schedule, or a printout? If so, put a
text sketch next to the description. If the look itself is theirs to
decide and they haven't seen the visual companion offer yet, send the
offer instead (its own message, below) and hold the chunk for the next
message. Once they've accepted, put a mockup next to the description.</p>
</section>
<section><title>Size the Work</title>
<p>Once you understand what they want and they've picked an approach, say
how big the work is in plain words. They can override it.</p>
<table><thead><tr><th>Size</th>
<th>The design doc</th>
</tr>
</thead>
<tbody><tr><td>A small change</td>
<td>a short one: what you already covered together, written down</td>
</tr>
<tr><td>A project</td>
<td>the full written design (below)</td>
</tr>
</tbody>
</table>
<p>Short or full, the design doc has an <strong>Approaches</strong> part: the two or
three ways you considered building it, what each trades off, which one
they picked, and why. They pick in the conversation, before you write
the doc.</p>
<p>If it grows mid-task, stop, say so, and step up a size.</p>
<p>If this is really several independent projects, say so, agree on an
order, and brainstorm them one at a time.</p>
</section>
<section><title>The Written Design</title>
<p>Write a plain document a talented builder in the domain could plan
from without going back to your human partner. Cover:</p>
<list><item>intent and the why
</item>
<item>goals, non-goals, anti-goals
</item>
<item>constraints
</item>
<item>approaches (above)
</item>
<item>the parts of the how they decided, as they decided them
</item>
<item>what's left to the builder
</item>
</list>
<p>For a small change, the short design covers the same points in a line
or two each and goes straight to your human partner, without the
builder check.</p>
<p><strong>Where it goes:</strong> in a software repo,
<code>docs/specs/YYYY-MM-DD-&lt;topic&gt;-design.md</code>, committed.
Otherwise, pick a sensible place and say where. Your human partner's
preferences override both.</p>
<p><strong>Builder check</strong> (for a project): dispatch a fresh subagent with
<code>builder-check-prompt.md</code> in this directory. When you tell your human
partner you're writing it up, say a reviewer will read it first and you
may come back once with a few questions. Don't hand over the document
until the check is back. Sort what the builder asks into three piles:</p>
<list><item><strong>Answered already</strong> by the conversation or the project: put the answer
in the document.
</item>
<item><strong>Minor:</strong> a sensible builder could settle it without changing what gets
built. Settle it yourself and mark it in the document as your call.
</item>
<item><strong>Theirs:</strong> only your human partner can answer it, and the answer changes
what gets built.
</item>
</list>
<p>Bring the "theirs" pile in one message, most important first. Update the
document with their answers, then hand it over with a short list of the
calls you made so they can check those while reading. That's the only
round of questions the check produces. Without a subagent tool, read the
document as that builder yourself.</p>
<template><![CDATA[<HARD-GATE>
Nothing gets built until your human partner approves the design doc:
the short one for a small change, the full one for a project.
Building includes writing product code, scaffolding, installing
dependencies, creating projects, and invoking an implementation skill.
Reading and exploring are fine.
]]></template><p>Two exceptions. If they opted out of the questions, the skill is done
and the gate goes with it. A spike they said yes to may be built; it
stays labeled throwaway, and keeping what it produced is a new request
that comes back through this gate.</p>
<p>After the design doc is approved, the next step is the plan: invoke
<code>spec-driven-development</code> (for formal <code>.specify/</code> specs and plans) or
<code>to-tickets</code> (for tracer-bullet <code>PLAN.md</code> task slicing).
&lt;/HARD-GATE&gt;</p>
</section>
<section><title>Red Flags</title>
<table><thead><tr><th>Thought</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"I'll offer a menu of what they might want"</td>
<td>Options steer. Ask them to describe it first.</td>
</tr>
<tr><td>"I'll fill in sensible defaults"</td>
<td>Good. Say them out loud. A default they never heard is one they couldn't reject.</td>
</tr>
<tr><td>"I've answered their questions, so I'll write the doc"</td>
<td>Lay out the approaches first, in a message of their own (or, when nothing was open from the start, in your first message's short design).</td>
</tr>
<tr><td>"I should explain the process first"</td>
<td>Ask your question. The process shows itself.</td>
</tr>
<tr><td>"They said 'sounds good' to the idea"</td>
<td>Approval covers what you showed them. A design doc you haven't written isn't approved.</td>
</tr>
<tr><td>"The spike works, I'll keep building on it"</td>
<td>Keeping it is a new request. Back through the gate.</td>
</tr>
</tbody>
</table>
</section>
<section><title>Visual Companion</title>
<p>A browser tab for showing mockups, diagrams, and prototypes. It's a
tool, not a mode: accepting it doesn't send every question to the
browser.</p>
<p><strong>Offer it just-in-time.</strong> Offer it the first time one of the moments
above comes up, never upfront. The offer is its own message with nothing
else in it:</p>
<quote><p>"This might be easier if I show you. Want me to open a browser tab with some mockups?"</p>
</quote>
<p>If they decline, stay in text and don't offer again unless they raise it.</p>
<p><strong>Per question, ask: would they understand this better by seeing it?</strong>
Mockups, layouts, diagrams, and side-by-side designs go in the browser.
Requirements, scope, tradeoffs, and conceptual choices stay in text. A
question about a UI topic isn't automatically a visual question.</p>
<p>If they accept, read <code>visual-companion.md</code> in this directory before
starting the server.</p>

</section>
</section>
</skill>
