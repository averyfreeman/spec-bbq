<document>
<section><title>Phase boundaries</title>
<p>A <strong>phase</strong> is a chunk of work inside a session: the grilling, the implementation, the QA. The definition is fuzzy on purpose: a phase ends when you think <em>"ok, we're done with that"</em>.</p>
<p>The <strong>phase boundary</strong> is the gap between two phases, and it is the only place this decision belongs. Mid-phase there is no decision to make: continue, or split the work that's left into subagents. Compacting mid-phase makes the agent lose the thread.</p>
<section><title>The five options</title>
<table><thead><tr><th>Option</th>
<th>What it does</th>
</tr>
</thead>
<tbody><tr><td><strong>Continue</strong></td>
<td>Stay in the session. No context switch at all.</td>
</tr>
<tr><td><strong><code>/clear</code></strong></td>
<td>Empty the context window and start from nothing.</td>
</tr>
<tr><td><strong><code>/handoff</code></strong></td>
<td>Write a portable markdown file and seed a session anywhere with it.</td>
</tr>
<tr><td><strong>Subagent</strong></td>
<td>Send the task to its own context window and get a report back.</td>
</tr>
<tr><td><strong><code>/compact</code></strong></td>
<td>Compress this context and seed a fresh session with the summary.</td>
</tr>
</tbody>
</table>
</section>
<section><title>The tree</title>
<p>Work top to bottom at the boundary. The first <strong>yes</strong> wins.</p>
<p><strong>1. Can you continue in this session?</strong> Two things make the answer yes: the next phase needs this phase as a <strong>primary source</strong>, or you have enough <link href="https://www.aihero.dev/ai-coding-dictionary/smart-zone">smart zone</link> left (~150k tokens) for the next phase to fit. Grilling → implementation is the standard yes: the implementation wants the reasoning verbatim, not a summary of it. Continue costs nothing and loses nothing, so rule it out before anything else.</p>
<p><strong>2. Is the context irrelevant to what comes next?</strong> Is everything in this session (the exploration, the decisions, the dead ends) disposable? If so, <strong><code>/clear</code></strong>. It is the cheapest move on the board: it takes no time and hands back the whole window. <code>/clear</code> also isn't terminal: the old session stays resumable.</p>
<p>The cost of getting this wrong is one-way. Clear a <em>relevant</em> context and you lose the <strong>why</strong> behind what you built, and no amount of reading the diff back gets it returned.</p>
<p><strong>3. Do you need to hand off?</strong> <code>/handoff</code> is narrow. You need it only when you are:</p>
<list><item>swapping to a <strong>new harness</strong> (Claude → Codex),
</item>
<item>moving to a <strong>new directory</strong> or repo,
</item>
<item>sending the work to a <strong>colleague</strong>,
</item>
<item>or forking a side task you found <strong>mid-phase</strong> without derailing what you're doing.
</item>
</list>
<p>That list is the whole clause. What <code>/handoff</code> buys is <strong>portability</strong>: a file that travels. If nothing is traveling, you don't need it.</p>
<p><strong>4. Can the task be done AFK?</strong> Is it scoped tightly enough to run with you away from the keyboard, no steering? Then send it to a <strong>subagent</strong> and leave this session untouched. Automated review is the standard case: the agent reads the diff and reports, and you aren't needed while it does.</p>
<p><strong>5. Otherwise, <code>/compact</code>.</strong> Relevant context, same harness, same directory, and you need to stay in the loop: this is where the tree lands, and it lands here often. Pass it an instruction (<code>/compact we're going to QA this area</code>) so the summary keeps what the next phase needs.</p>
<p><code>/compact</code> is the <strong>default, not the first reach</strong>. It sits at the bottom because the four questions above it are all cheaper or more precise. The failure mode when people start here is a fresh session that is confidently wrong about a decision the summary flattened.</p>
</section>
<section><title>Primary and secondary sources</title>
<p>Every move except <strong>Continue</strong> turns a <strong>primary source</strong> into a <strong>secondary source</strong>: the session as it happened, replaced by a summary of it. The trade is always the same shape:</p>
<table><thead><tr><th>Source</th>
<th>Information</th>
<th>Noise</th>
<th>Room to move</th>
</tr>
</thead>
<tbody><tr><td>Primary (Continue)</td>
<td>Full</td>
<td>Lots</td>
<td>Little</td>
</tr>
<tr><td>Secondary (<code>/compact</code>, <code>/handoff</code>)</td>
<td>Lossy</td>
<td>Less</td>
<td>Lots</td>
</tr>
</tbody>
</table>
<p>This is why question 1 comes first. You only pay the lossiness when staying costs more than it saves.</p>
</section>
<section><title>These are judgment calls</title>
<p>The questions are not objective: each has taste in it, and the same boundary can go two ways on two days. The value is in asking them <strong>in order</strong>, at the boundary rather than in the middle of the work.</p>

</section>
</section>
</document>
