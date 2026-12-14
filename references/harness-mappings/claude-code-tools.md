<document id="claude-code-tools">
<overview>
<p>Claude Code is the reference harness. Skills use its vocabulary (Agent for subagent dispatch, todos, and Skill). These notes describe one opt-in way to run a plan cheaper on Claude Code without changing skill requirements.</p>
</overview>
<section id="cheaper-orchestration" title="Cheaper orchestration for subagent-driven development">
<p>The controller session is the most expensive seat in a superpowers:subagent-driven-development run. It reads every dispatch result and report on the session's most capable model. Claude Code supports nested subagents (three layers below the main conversation by default, adjustable via CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH), so the loop can run one layer down.</p>
<p>When your human partner requests this or says the session model is too expensive for coordination, dispatch one orchestrator subagent on a mid-tier model. Give it the plan path and tell it to run superpowers:subagent-driven-development end to end.</p>
<p>The orchestrator dispatches its own implementers and reviewers per that skill's Model Selection rules. The workspace and ledger live on disk, so the extra layer loses nothing. Its final message must include the "Rulings I made" list verbatim. Relay that list verbatim to your human partner without summarizing it.</p>
<p>Use this pattern only for a whole plan. Nesting a single task adds a seat with no benefit.</p>
</section>
</document>
