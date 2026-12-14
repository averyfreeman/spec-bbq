<document id="phase-boundaries">
<overview>
<p>A phase is a chunk of work inside a session, such as grilling, implementation, or QA. A phase ends when you feel done with that chunk.</p>
<p>The phase boundary is the gap between two phases. Make context transition choices only at a boundary. Mid-phase, either continue or split remaining work into subagents. Compacting mid-phase makes the agent lose the thread.</p>
</overview>
<options>
<option name="Continue">Stay in this session with no context switch.</option>
<option name="/clear">Empty the context window and start from nothing.</option>
<option name="/handoff">Write a portable markdown file and seed another session with it.</option>
<option name="Subagent">Send the task to its own context window and receive a report.</option>
<option name="/compact">Compress this context and seed a fresh session with the summary.</option>
</options>
<decision-tree rule="Work top to bottom at the boundary. The first yes wins.">
<step n="1" question="Can you continue in this session?">
<p>Answer yes if the next phase needs this phase as a primary source, or if you have enough smart zone (https://www.aihero.dev/ai-coding-dictionary/smart-zone, about 150k tokens) for the next phase to fit. Grilling to implementation is the standard yes because implementation needs the reasoning verbatim. Continue costs nothing and loses nothing, so rule it out first.</p>
</step>
<step n="2" question="Is the context irrelevant to what comes next?">
<p>If the exploration, decisions, and dead ends are disposable, run /clear. It takes no time, returns the whole window, and leaves the old session resumable.</p>
<p>Clearing relevant context is a one-way mistake. You lose the why behind what you built, and reading the diff back will not restore it.</p>
</step>
<step n="3" question="Do you need to hand off?">
<p>Use /handoff only for portability when you are swapping to a new harness (Claude to Codex), moving to a new directory or repo, sending work to a colleague, or forking a side task found mid-phase. If nothing is traveling, skip /handoff.</p>
</step>
<step n="4" question="Can the task run AFK?">
<p>If the task is tightly scoped and needs no steering, send it to a subagent and leave this session untouched. Automated review is the standard case because the agent reads the diff and reports back without your input.</p>
</step>
<step n="5" question="Otherwise, run /compact.">
<p>When context is relevant, the harness and directory stay the same, and you must stay in the loop, run /compact with an instruction (such as "/compact we're going to QA this area") so the summary keeps what the next phase needs.</p>
<p>Treat /compact as the default fallback, not the first choice. The four questions above it are cheaper or more precise. Starting with /compact risks a fresh session that is confidently wrong about a flattened decision.</p>
</step>
</decision-tree>
<sources>
<p>Every move except Continue turns a primary source into a secondary source by replacing the session with a summary:</p>
<source type="Primary" moves="Continue" information="Full" noise="Lots" room="Little"/>
<source type="Secondary" moves="/compact, /handoff" information="Lossy" noise="Less" room="Lots"/>
<p>Question 1 comes first because you should pay that lossiness only when staying costs more than it saves.</p>
</sources>
<note title="Judgment calls">
<p>These questions require judgment, and the same boundary can go different ways on different days. Ask them in order at the boundary rather than mid-work.</p>
</note>
</document>
