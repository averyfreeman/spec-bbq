<document>
<section><title>Subagent dispatch requires multi-agent support</title>
<p>Add to your Codex config (<code>~/.codex/config.toml</code>):</p>
<code lang="toml"><![CDATA[[features]
multi_agent = true
]]></code><p>This enables the multi-agent tools that skills like
<code>dispatching-parallel-agents</code> and <code>subagent-driven-development</code> use.
Which tools you get depends on the multi-agent version your model
preset selects (current presets run V2; older ones run V1). Trust your
actual tool list over any table — including this one — when they
disagree.</p>
<list><item><strong>Spawning:</strong> give children a clean context with
<code>spawn_agent {fork_turns: "none"}</code>; the default <code>"all"</code> copies your
entire transcript into the child. On Codex 0.145+, role files under
<code>~/.codex/agents/</code> attach to isolated forks via <code>agent_type</code>.
Full-history forks accept <code>model</code> and <code>reasoning_effort</code> overrides
(only <code>agent_type</code> is refused there) — isolated forks are the SDD
default for context hygiene, not because overrides require them.
</item>
<item><strong>Fix rounds:</strong> resume the implementer with <code>followup_task</code> — it
delivers your message, triggers a turn, and transparently reloads a
child the harness evicted. Never dispatch a fresh implementer on the
theory that a spawned agent cannot be messaged again; on V2 it
always can.
</item>
<item><strong>Lifecycle:</strong> V2 has no <code>close_agent</code>. Finished children are
evicted automatically when slots are needed; leaving them unclosed
costs nothing. Only V1 sessions have <code>close_agent</code> — there, close
reviewers when their review returns, and close each implementer
after its task's review passes.
</item>
<item><strong>Model names:</strong> never copy a model name from a skill, table, or old
session into <code>spawn_agent</code> without checking it against your current
spawn allowlist — V2 accepts only V2-capable presets and hard-errors
on the rest.
</item>
</list>
</section>
<section><title>Waiting on children</title>
<p><code>wait_agent</code> is an event subscription, not a poll: a long wait wakes
the moment a child produces mailbox activity, with the same latency as
a short one. Short-timeout polling buys nothing and costs a tool call —
and a context rebill — per poll. In measured sessions, roughly
two-thirds of all wait calls were short polls that timed out.</p>
<list><item>While you still have local work, do not wait at all. A completed
child's final answer is pushed into your mailbox and arrives with
your next turn.
</item>
<item>When you are genuinely idle with children outstanding, wait in
bounded stretches: <code>wait_agent</code> with <code>timeout_ms</code> 300000-600000
(5-10 minutes). After each stretch — wake or timeout — post one
status line, run <code>list_agents</code>, and chase any child that finished
without reporting. Never stack polls shorter than five minutes; the
event subscription wakes a bounded stretch just as fast as a short
one.
</item>
<item>Completion mail cannot wake an idle controller (it is delivered
without triggering a turn); covering that idle window is
<code>wait_agent</code>'s only job. A stretch that times out with no activity
is your cue to reconcile, not to shorten the next stretch.
</item>
</list>
</section>
<section><title>Model routing on spawns</title>
<p>Every <code>spawn_agent</code> you issue — including when you are yourself a
spawned child running a fan-out — sets <code>model</code> AND <code>reasoning_effort</code>
explicitly, per the Model Selection rules of the skill you are
executing. Setting <code>model</code> alone is a trap: the child's effort
silently resets to that model's default, not to yours.</p>
<p>Ask your human partner to add a machine-level backstop to
<code>~/.codex/config.toml</code> so any spawn that slips through still routes to
a deliberate tier instead of silently inheriting the session's most
expensive model:</p>
<code lang="toml"><![CDATA[[agents]
default_subagent_model = "<a mid-tier model from your spawn allowlist>"
default_subagent_reasoning_effort = "medium"
]]></code></section>
<section><title>Environment Detection</title>
<p>Skills that create worktrees or finish branches should detect their
environment with read-only git commands before proceeding:</p>
<code lang="bash"><![CDATA[GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
BRANCH=$(git branch --show-current)
]]></code><list><item><code>GIT_DIR != GIT_COMMON</code> → already in a linked worktree (skip creation)
</item>
<item><code>BRANCH</code> empty → detached HEAD (cannot branch/push/PR from sandbox)
</item>
</list>
<p>See <code>using-git-worktrees</code> Step 0 and <code>finishing-a-development-branch</code>
Step 1 for how each skill uses these signals.</p>
</section>
<section><title>Codex App Finishing</title>
<p>When the sandbox blocks branch/push operations (detached HEAD in an
externally managed worktree), the agent commits all work and informs
the user to use the App's native controls:</p>
<list><item><strong>"Create branch"</strong> — names the branch, then commit/push/PR via App UI
</item>
<item><strong>"Hand off to local"</strong> — transfers work to the user's local checkout
</item>
</list>
<p>The agent can still run tests, stage files, and output suggested branch
names, commit messages, and PR descriptions for the user to copy.</p>

</section>
</document>
