---
name: ask-matt
description: Ask which skill or flow fits your situation, or run a slash-free pipeline shortcut (bbq discover, bbq ideate, bbq ship, bbq revise, bbq fix, bbq adopt, bbq extend, bbq deepen, bbq review). Central router over the 18 consolidated skills in spec-bbq.
---

<skill name="ask-matt">
<section><title><code>spec-bbq</code> Workflow Router &amp; Pipeline Shortcuts (<code>ask-matt</code>)</title>
<p><code>spec-bbq</code> unifies <strong>Spec Kit</strong> (formal specifications &amp; brownfield adoption), <strong>Git BBQ</strong> (Matt Pocock architecture records, deep modules, &amp; dual-axis reviews), and <strong>Superpowers</strong> (strict TDD, systematic debugging, worktrees, &amp; subagent execution) into a 6-phase lifecycle across <strong>18 non-overlapping skills</strong>.</p>
<divider/><section><title>Slash-Free Pipeline Shortcuts (<code>bbq &lt;shortcut&gt;</code>)</title>
<p>When the user invokes any <code>bbq &lt;shortcut&gt;</code> phrase in plain text (without <code>/forward-slash</code> commands), route directly to the chained pipeline below and advance automatically from skill to skill across turns, pausing <strong>only</strong> at explicit human decision gates (design approval, spec approval, or merge/PR confirmation):</p>
<table><thead><tr><th align="left">Shortcut Phrase</th>
<th align="left">Target Scenario</th>
<th align="left">Chained Pipeline Sequence</th>
</tr>
</thead>
<tbody><tr><td align="left"><strong><code>bbq discover</code></strong></td>
<td align="left">"Brainstorm what I should do next" (backlog / roadmap audit)</td>
<td align="left"><code>spec_kit_project_status</code> → <code>brownfield-adoption</code> (<code>discover</code> + <code>feature-audit</code>) → <code>improve-codebase-architecture</code> → prioritized 3-option roadmap via <code>brainstorming</code></td>
</tr>
<tr><td align="left"><strong><code>bbq ideate &lt;idea&gt;</code></strong></td>
<td align="left">"Brainstorm &amp; stress-test a new idea"</td>
<td align="left"><code>brainstorming</code> (+ optional <code>prototype</code> spike) → <code>grilling</code> → <code>domain-modeling</code> (<code>GLOSSARY.md</code> + <code>docs/adr/</code>) → <code>spec-driven-development</code> (<code>specify</code>)</td>
</tr>
<tr><td align="left"><strong><code>bbq ship &lt;idea&gt;</code></strong></td>
<td align="left">"Complete lifecycle: undeveloped idea to published PR"</td>
<td align="left"><code>brainstorming</code> → <code>grilling</code> → <code>spec-driven-development</code> → <code>to-tickets</code> (Mode A <code>PLAN.md</code>) → <code>using-git-worktrees</code> → <code>subagent-driven-development</code> (or <code>executing-plans</code>) + <code>test-driven-development</code> → <code>verification-before-completion</code> → <code>code-review</code> → <code>finishing-a-development-branch</code></td>
</tr>
<tr><td align="left"><strong><code>bbq revise</code></strong></td>
<td align="left">"Revise codebase" (ambiguous / multi-focus diagnostic router)</td>
<td align="left"><code>spec_kit_project_status</code> → <code>brownfield-adoption</code> (<code>discover</code>) → <code>improve-codebase-architecture</code> → <code>code-review</code> → routes into <code>bbq fix</code>, <code>bbq adopt</code>, <code>bbq extend</code>, or <code>bbq deepen</code></td>
</tr>
<tr><td align="left"><strong><code>bbq fix &lt;symptom&gt;</code></strong></td>
<td align="left">"Revise existing codebase: functional quality &amp; bugfixing"</td>
<td align="left"><code>systematic-debugging</code> (+ <code>find-polluter.sh</code> if test pollution) → <code>test-driven-development</code> (failing regression test → minimal fix) → <code>verification-before-completion</code> → <code>code-review</code></td>
</tr>
<tr><td align="left"><strong><code>bbq adopt [feature]</code></strong></td>
<td align="left">"Revise existing codebase: feature completeness &amp; spec migration"</td>
<td align="left"><code>brownfield-adoption</code> (<code>discover</code> → <code>constitution</code> → <code>validate</code> → <code>feature-audit</code> → <code>migrate-feature</code>) → <code>to-tickets</code> → <code>executing-plans</code> / <code>subagent-driven-development</code> → <code>verification-before-completion</code></td>
</tr>
<tr><td align="left"><strong><code>bbq extend &lt;feature&gt;</code></strong></td>
<td align="left">"Revise existing codebase: extend with new feature(s)"</td>
<td align="left"><code>spec_kit_project_status</code> → <code>domain-modeling</code> → <code>spec-driven-development</code> → <code>to-tickets</code> → <code>using-git-worktrees</code> → <code>subagent-driven-development</code> → <code>code-review</code> → <code>finishing-a-development-branch</code></td>
</tr>
<tr><td align="left"><strong><code>bbq deepen [scope]</code></strong></td>
<td align="left">"Revise existing codebase: architectural deepening"</td>
<td align="left"><code>improve-codebase-architecture</code> (HTML report) → <code>codebase-design</code> → <code>domain-modeling</code> (ADR) → <code>to-tickets</code> → <code>using-git-worktrees</code> → <code>test-driven-development</code> (boundary tests at seam) → <code>verification-before-completion</code></td>
</tr>
<tr><td align="left"><strong><code>bbq review [base]</code></strong></td>
<td align="left">"Verify, dual-axis review, and finish current branch"</td>
<td align="left"><code>verification-before-completion</code> → <code>review-package</code> → <code>code-review</code> (Standards + Spec subagents) → <code>finishing-a-development-branch</code></td>
</tr>
</tbody>
</table>
<divider/></section>
<section><title>The 6-Phase Lifecycle: Discovery → Ship</title>
<section><title>Phase 1: Discovery &amp; Orientation</title>
<list><item><strong>Existing / Legacy Codebase</strong>: Start with <strong><code>brownfield-adoption</code></strong>. It uses the read-only <code>spec-bbq</code> Go MCP server (<code>spec_kit_project_status</code>, <code>spec_kit_check_environment</code>, <code>spec_kit_workflow_source</code>) to scan the codebase, extract conventions, and bootstrap <code>.specify/</code> safely without touching application code.
</item>
<item><strong>Domain Vocabulary &amp; Architecture Records</strong>: Use <strong><code>domain-modeling</code></strong> to build and sharpen <code>GLOSSARY.md</code> (<code>CONTEXT.md</code>) and record hard-to-reverse decisions as ADRs (<code>docs/adr/</code>).
</item>
<item><strong>Module Boundaries &amp; Seams</strong>: Use <strong><code>codebase-design</code></strong> for John Ousterhout's deep-module vocabulary (depth, seam, adapter, information hiding), and <strong><code>improve-codebase-architecture</code></strong> to scan a codebase for deepening opportunities and generate a visual HTML architecture report.
</item>
</list>
</section>
<section><title>Phase 2: Ideation &amp; Stress-Testing</title>
<list><item><strong>Divergent Design Exploration</strong>: Use <strong><code>brainstorming</code></strong> (with its optional local visual companion server <code>scripts/start-server.sh</code>) to explore design options and wireframes before committing to code.
</item>
<item><strong>Runnable Spikes</strong>: When a question needs a runnable answer (state model or UI), use <strong><code>prototype</code></strong> to build a throwaway spike on a <code>prototype/&lt;name&gt;</code> branch.
</item>
<item><strong>Relentless Design Interview</strong>: Use <strong><code>grilling</code></strong> to map the design tree in rounds, resolve every open decision frontier, and record ADRs/glossary terms as decisions settle.
</item>
</list>
</section>
<section><title>Phase 3: Formal Specification &amp; Task Slicing</title>
<list><item><strong>Formal Specification</strong>: Use <strong><code>spec-driven-development</code></strong> to initialize or update <code>.specify/</code> constitutions, specifications (<code>specs/</code>), and plans with explicit user approval gates.
</item>
<item><strong>Tracer-Bullet Task Slicing</strong>: Use <strong><code>to-tickets</code></strong> to break the specification or plan into a task-indexed <code>PLAN.md</code> (<code>### Task N:</code> blocks consumed by <code>task-brief</code> and <code>task-start</code>) or dependency-aware issue tickets.
</item>
</list>
</section>
<section><title>Phase 4: Isolated TDD Implementation &amp; Debugging</title>
<list><item><strong>Workspace Isolation</strong>: Use <strong><code>using-git-worktrees</code></strong> before touching code to create or verify an isolated Git worktree (<code>.worktrees/</code>).
</item>
<item><strong>Execution Mode</strong>:
<list><item><strong>Parallel / Fresh Context per Task</strong>: Use <strong><code>subagent-driven-development</code></strong> (backed by <code>scripts/task-brief</code>, <code>scripts/review-package</code>, and <code>scripts/sdd-workspace</code> writing to <code>.bbq/sdd/</code>).
</item>
<item><strong>Single-Session Inline Execution</strong>: Use <strong><code>executing-plans</code></strong> (backed by <code>scripts/task-start</code> and <code>scripts/task-done</code>).
</item>
</list>
</item>
<item><strong>Strict Red-Green-Refactor</strong>: Every implementation task runs under <strong><code>test-driven-development</code></strong> — write the failing test first, watch it fail for the expected reason, write minimal code to pass, and refactor.
</item>
<item><strong>When Something Breaks</strong>: Use <strong><code>systematic-debugging</code></strong> (including <code>find-polluter.sh</code> for test-pollution bisection) to reproduce, trace root causes across 4 phases, and lock down a regression test before fixing.
</item>
</list>
</section>
<section><title>Phase 5: Verification &amp; Dual-Axis Code Review</title>
<list><item><strong>Mandatory Quality Gate</strong>: Before claiming any task, bugfix, or branch is complete, run <strong><code>verification-before-completion</code></strong> — execute the full verification commands fresh and cite the output.
</item>
<item><strong>Parallel Dual-Axis Review</strong>: Run <strong><code>code-review</code></strong> to spawn two parallel sub-agents (<strong>Standards</strong> + Fowler smell baseline vs. <strong>Spec</strong> compliance) against <code>review-package</code>, and evaluate incoming review comments rigorously without blind compliance.
</item>
</list>
</section>
<section><title>Phase 6: Integration &amp; Delivery</title>
<list><item><strong>Merge, PR, &amp; Cleanup</strong>: Use <strong><code>finishing-a-development-branch</code></strong> to verify the full test suite, present integration options (local merge, structured evidence PR with Summary/Evidence/Merge Danger, or keep as-is), and safely clean up <code>.worktrees/</code>.
</item>
</list>
<divider/></section>
</section>
<section><title>Quick Routing Table (All 18 Skills)</title>
<table><thead><tr><th align="left">Situation</th>
<th align="left">Skill to Invoke</th>
</tr>
</thead>
<tbody><tr><td align="left">"Which skill or workflow should I use?" / <code>bbq &lt;shortcut&gt;</code></td>
<td align="left"><code>ask-matt</code></td>
</tr>
<tr><td align="left">"Understand or adopt specs in an existing repo"</td>
<td align="left"><code>brownfield-adoption</code></td>
</tr>
<tr><td align="left">"Create or update formal <code>.specify/</code> specs"</td>
<td align="left"><code>spec-driven-development</code></td>
</tr>
<tr><td align="left">"Clarify domain terms, <code>GLOSSARY.md</code>, or write an ADR"</td>
<td align="left"><code>domain-modeling</code></td>
</tr>
<tr><td align="left">"Design deep module interfaces and test seams"</td>
<td align="left"><code>codebase-design</code></td>
</tr>
<tr><td align="left">"Find shallow modules and generate an HTML deepening report"</td>
<td align="left"><code>improve-codebase-architecture</code></td>
</tr>
<tr><td align="left">"Explore a rough idea or wireframe UI options"</td>
<td align="left"><code>brainstorming</code></td>
</tr>
<tr><td align="left">"Build a quick throwaway spike to test a state/UI idea"</td>
<td align="left"><code>prototype</code></td>
</tr>
<tr><td align="left">"Stress-test a plan or design via structured interview"</td>
<td align="left"><code>grilling</code></td>
</tr>
<tr><td align="left">"Break a spec or plan into <code>PLAN.md</code> tasks or issue tickets"</td>
<td align="left"><code>to-tickets</code></td>
</tr>
<tr><td align="left">"Set up an isolated Git worktree before coding"</td>
<td align="left"><code>using-git-worktrees</code></td>
</tr>
<tr><td align="left">"Implement a feature or behavior test-first"</td>
<td align="left"><code>test-driven-development</code></td>
</tr>
<tr><td align="left">"Diagnose a bug, test failure, or flaky test polluter"</td>
<td align="left"><code>systematic-debugging</code></td>
</tr>
<tr><td align="left">"Execute a multi-task plan with fresh subagents per task"</td>
<td align="left"><code>subagent-driven-development</code></td>
</tr>
<tr><td align="left">"Execute a multi-task plan inline in this session"</td>
<td align="left"><code>executing-plans</code></td>
</tr>
<tr><td align="left">"Verify work is truly complete before claiming success"</td>
<td align="left"><code>verification-before-completion</code></td>
</tr>
<tr><td align="left">"Review a branch/PR along Standards + Spec axes, or handle review feedback"</td>
<td align="left"><code>code-review</code></td>
</tr>
<tr><td align="left">"Merge branch, open a structured PR, and clean up worktree"</td>
<td align="left"><code>finishing-a-development-branch</code></td>
</tr>
</tbody>
</table>
</section>
<section><title>Harness Tool Mappings</title>
<p>For platform-specific subagent dispatch and task tracking conventions, consult:</p>
<list><item>Antigravity CLI (<code>agy</code>): <code>../../references/harness-mappings/antigravity-tools.md</code>
</item>
<item>OpenAI Codex CLI (<code>codex</code>): <code>../../references/harness-mappings/codex-tools.md</code>
</item>
<item>Claude Code: <code>../../references/harness-mappings/claude-code-tools.md</code>
</item>
</list>

</section>
</section>
</skill>
