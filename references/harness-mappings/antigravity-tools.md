<document id="antigravity-tools">
<overview>
<p>Skills request actions such as dispatching a subagent, creating a todo, or reading a file. On the Antigravity CLI (agy), map those actions to the tools below.</p>
</overview>
<mappings>
<mapping action="Dispatch a subagent (Subagent (general-purpose): template)" tool="invoke_subagent">Use a built-in TypeName: self for full-capability work, or research for read-only work.</mapping>
<mapping action="Task tracking (create a todo, mark complete)" tool="write_to_file">Save a task artifact with IsArtifact: true and ArtifactType: "task". Do not use manage_task, which controls background processes.</mapping>
</mappings>
<section id="task-tracking" title="Task tracking">
<p>Antigravity has no todo tool. The manage_task tool controls background processes (list, kill, status, send_input) and is not a checklist. When a skill asks for a todo list, maintain a task artifact instead.</p>
<p>Save a markdown checklist with write_to_file using IsArtifact: true and ArtifactMetadata.ArtifactType: "task". Update it with replace_file_content or multi_replace_file_content as you work.</p>
<p>Create the task artifact at the start of any multi-step task and list every step. Mark each completed step with - [x]. Update the list when the plan changes. Re-read the artifact before each step once the conversation grows long.</p>
</section>
</document>
