<document>
<section><title>Handling a Report That Isn't DONE</title>
<p>Part of superpowers:subagent-driven-development.</p>
<p><strong>DONE_WITH_CONCERNS:</strong> The implementer completed the work but flagged doubts. Read the concerns before proceeding. If the concerns are about correctness or scope, address them before review. If they're observations (e.g., "this file is getting large"), note them and proceed to review.</p>
<p><strong>NEEDS_CONTEXT:</strong> The implementer needs information that wasn't provided. Provide the missing context and re-dispatch.</p>
<p><strong>BLOCKED:</strong> The implementer cannot complete the task. Assess the blocker:</p>
<steps><item>If it's a context problem, provide more context and re-dispatch with the same model
</item>
<item>If the task requires more reasoning, re-dispatch with a more capable model
</item>
<item>If the task is too large, break it into smaller pieces
</item>
<item>If the plan itself is wrong, rule on the correction, ledger it, and re-dispatch with the ruling carried in the dispatch
</item>
</steps>
<p><strong>Never</strong> ignore an escalation or force the same model to retry without changes. If the implementer said it's stuck, something needs to change.</p>

</section>
</document>
