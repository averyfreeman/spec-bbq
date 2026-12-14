<document>
<section><title>Antigravity CLI (<code>agy</code>) Tool Mapping</title>
<p>Skills speak in actions ("dispatch a subagent", "create a todo", "read a file"). On the Antigravity CLI (<code>agy</code>) these resolve to the tools below.</p>
<table><thead><tr><th>Action skills request</th>
<th>Antigravity CLI equivalent</th>
</tr>
</thead>
<tbody><tr><td>Dispatch a subagent (<code>Subagent (general-purpose):</code> template)</td>
<td><code>invoke_subagent</code> with a built-in <code>TypeName</code> — <code>self</code> for full-capability work, <code>research</code> for read-only</td>
</tr>
<tr><td>Task tracking ("create a todo", "mark complete")</td>
<td>a <strong>task artifact</strong> — <code>write_to_file</code> with <code>IsArtifact: true</code> and <code>ArtifactType: "task"</code> (see <link href="#task-tracking">Task tracking</link>). <strong>Not</strong> <code>manage_task</code>, which manages background processes.</td>
</tr>
</tbody>
</table>
<section><title>Task tracking</title>
<p>Antigravity has <strong>no todo tool</strong> (<code>manage_task</code> manages background
processes — <code>list</code>/<code>kill</code>/<code>status</code>/<code>send_input</code> — it is <em>not</em> a checklist). When a
skill says to create a todo list or track tasks, maintain a <strong>task artifact</strong>: a
markdown checklist saved with <code>write_to_file</code> (<code>IsArtifact: true</code>,
<code>ArtifactMetadata.ArtifactType: "task"</code>), edited with <code>replace_file_content</code> /
<code>multi_replace_file_content</code> as you go.</p>
<p>At the start of any multi-step task, create the task artifact listing every step of
your plan. As you complete each step, edit the artifact to mark it done (<code>- [x]</code>).
If the plan changes, update the checklist. Keep it current — it is your source of
truth for what remains; once the conversation gets long, re-read it before starting
each step.</p>

</section>
</section>
</document>
