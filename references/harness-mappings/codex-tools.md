<document id="codex-tools">
<section id="multi-agent" title="Enable multi-agent support">
<p>Add this block to ~/.codex/config.toml to enable multi-agent tools for skills such as dispatching-parallel-agents and subagent-driven-development:</p>
<snippet lang="toml"><![CDATA[[features]
multi_agent = true
]]></snippet>
<p>Your model preset selects the multi-agent version (current presets run V2, older presets run V1). Always trust your actual tool list if it differs from this document.</p>
<rules>
<rule topic="Spawning">Give children a clean context with spawn_agent {fork_turns: "none"}. The default "all" copies your full transcript. On Codex 0.145+, attach role files from ~/.codex/agents/ to isolated forks with agent_type. Full-history forks accept model and reasoning_effort overrides and refuse only agent_type. SDD defaults to isolated forks for context hygiene.</rule>
<rule topic="Fix rounds">Resume an implementer with followup_task. It delivers your message, triggers a turn, and reloads an evicted child. Never spawn a fresh implementer on V2 when you can message the existing one.</rule>
<rule topic="Lifecycle">V2 has no close_agent tool. The harness evicts finished children automatically when slots are needed, and unclosed children cost nothing. On V1 sessions, close reviewers when their review returns and close each implementer after its task review passes.</rule>
<rule topic="Model names">Check every model name against your current spawn allowlist before calling spawn_agent. V2 accepts only V2-capable presets and fails on others.</rule>
</rules>
</section>
<section id="waiting" title="Waiting on children">
<p>The wait_agent tool is an event subscription, not a poll. A long wait wakes as soon as a child writes to your mailbox. Short-timeout polling wastes tool calls and context rebills. In measured sessions, roughly two-thirds of wait calls were short polls that timed out.</p>
<rules>
<rule>Do not call wait_agent while you have local work. Completed children push their final answers to your mailbox for your next turn.</rule>
<rule>When you are idle with running children, call wait_agent with timeout_ms set to 300000-600000 (5-10 minutes). After each wake or timeout, post one status line, run list_agents, and follow up with any child that finished without reporting. Never stack polls shorter than five minutes.</rule>
<rule>Completion mail does not wake an idle controller. Covering that idle window is wait_agent's only job. If a stretch times out with no activity, reconcile rather than shortening the next stretch.</rule>
</rules>
</section>
<section id="model-routing" title="Model routing on spawns">
<p>Every spawn_agent call, including fan-outs from a spawned child, must set both model and reasoning_effort per the active skill's Model Selection rules. Setting model alone resets effort to that model's default.</p>
<p>Ask your human partner to add a backstop to ~/.codex/config.toml so missed spawns do not inherit the session's most expensive model:</p>
<snippet lang="toml"><![CDATA[[agents]
default_subagent_model = "<a mid-tier model from your spawn allowlist>"
default_subagent_reasoning_effort = "medium"
]]></snippet>
</section>
<section id="environment-detection" title="Environment detection">
<p>Skills that create worktrees or finish branches must inspect the environment with read-only git commands first:</p>
<snippet lang="bash"><![CDATA[GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
BRANCH=$(git branch --show-current)
]]></snippet>
<signals>
<signal check="GIT_DIR != GIT_COMMON">Already in a linked worktree. Skip worktree creation.</signal>
<signal check="BRANCH is empty">Detached HEAD. You cannot branch, push, or open a PR from the sandbox.</signal>
</signals>
<p>See using-git-worktrees Step 0 and finishing-a-development-branch Step 1 for how each skill uses these signals.</p>
</section>
<section id="codex-app-finishing" title="Codex App finishing">
<p>When the sandbox blocks branch or push operations (detached HEAD in an externally managed worktree), commit all work and tell the user to use the App's controls:</p>
<controls>
<control name="Create branch">Names the branch so the user can commit, push, and open a PR in the App UI.</control>
<control name="Hand off to local">Transfers the work to the user's local checkout.</control>
</controls>
<p>You can still run tests, stage files, and output suggested branch names, commit messages, and PR descriptions for the user to copy.</p>
</section>
</document>
