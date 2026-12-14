---
name: subagent-driven-development
description: Use when executing implementation plans with independent tasks in the current session
---

<skill name="subagent-driven-development">
<section><title>Subagent-Driven Development</title>
<p>Dispatch a fresh implementer for each task. Review spec compliance and code quality after each task. Review the full branch at the end.</p>
<p>Give each implementer only the instructions and context for that task. Keep session history in the controller. This keeps the worker focused and leaves the controller enough context to coordinate.</p>
<p>Between tool calls, narrate at most one short line. Record progress in the ledger and tool results. Work through all tasks without asking whether to continue.</p>
<p>Use the spec to resolve conflicts. Use your judgment when the spec and plan give no answer, including when a cap may need an exception. Record every decision in the ledger as <code>Ruling: &lt;what you decided&gt; — &lt;why&gt; — &lt;what it costs if wrong&gt;</code> and continue. The ledger makes a wrong decision visible and reversible.</p>
<p>Stop and ask before an irreversible or destructive operation, a security-sensitive action, or a side effect outside this worktree that normally requires approval. Examples include merging, pushing to a shared branch, and publishing. Also stop if the plan leaves no way forward without guessing.</p>
<section><title>When to use</title>
<code lang="dot"><![CDATA[digraph when_to_use {
    "Have implementation plan?" [shape=diamond];
    "Tasks mostly independent?" [shape=diamond];
    "Partner chose inline, or no subagent tool?" [shape=diamond];
    "subagent-driven-development" [shape=box];
    "executing-plans" [shape=box];
    "Manual execution or brainstorm first" [shape=box];

    "Have implementation plan?" -> "Tasks mostly independent?" [label="yes"];
    "Have implementation plan?" -> "Manual execution or brainstorm first" [label="no"];
    "Tasks mostly independent?" -> "Partner chose inline, or no subagent tool?" [label="yes"];
    "Tasks mostly independent?" -> "Manual execution or brainstorm first" [label="no - tightly coupled"];
    "Partner chose inline, or no subagent tool?" -> "executing-plans" [label="yes"];
    "Partner chose inline, or no subagent tool?" -> "subagent-driven-development" [label="no"];
}
]]></code><p><strong>vs. Executing Plans (inline):</strong></p>
<list><item>Fresh subagent per task (no context pollution) instead of one context doing every task
</item>
<item>Review after each task (spec compliance + code quality) instead of only at the end
</item>
<item>Costs a fresh context per task and per review; inline costs one context plus one final reviewer
</item>
<item>Both run in this session, share the same plan workspace and ledger, and never pause between tasks
</item>
</list>
</section>
<section><title>Process</title>
<code lang="dot"><![CDATA[digraph process {
    rankdir=TB;

    subgraph cluster_per_task {
        label="Per Task";
        "Dispatch implementer subagent (./implementer-prompt.md)" [shape=box];
        "Implementer asks questions?" [shape=diamond];
        "Answer questions, provide context" [shape=box];
        "Implementer implements, tests, commits, self-reviews" [shape=box];
        "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)" [shape=box];
        "Spec ✅ and quality approved?" [shape=diamond];
        "Fix loop: read references/fix-loop.md before every round" [shape=box];
        "Append completion to ledger, mark todo complete" [shape=box];
    }

    "Setup: worktree, ledger check, read plan, pre-flight review" [shape=box];
    "More tasks remain?" [shape=diamond];
    "Final review and finish: read references/final-review.md" [shape=box];
    "Final review clean: delete this plan's workspace" [shape=box];
    "Use superpowers:finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen];

    "Setup: worktree, ledger check, read plan, pre-flight review" -> "Dispatch implementer subagent (./implementer-prompt.md)";
    "Dispatch implementer subagent (./implementer-prompt.md)" -> "Implementer asks questions?";
    "Implementer asks questions?" -> "Answer questions, provide context" [label="yes"];
    "Answer questions, provide context" -> "Implementer implements, tests, commits, self-reviews";
    "Implementer asks questions?" -> "Implementer implements, tests, commits, self-reviews" [label="no"];
    "Implementer implements, tests, commits, self-reviews" -> "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)";
    "Generate review package, dispatch task reviewer (./task-reviewer-prompt.md)" -> "Spec ✅ and quality approved?";
    "Spec ✅ and quality approved?" -> "Append completion to ledger, mark todo complete" [label="yes"];
    "Spec ✅ and quality approved?" -> "Fix loop: read references/fix-loop.md before every round" [label="no"];
    "Fix loop: read references/fix-loop.md before every round" -> "Append completion to ledger, mark todo complete" [label="addressed, or parked at the cap"];
    "Append completion to ledger, mark todo complete" -> "More tasks remain?";
    "More tasks remain?" -> "Dispatch implementer subagent (./implementer-prompt.md)" [label="yes"];
    "More tasks remain?" -> "Final review and finish: read references/final-review.md" [label="no"];
    "Final review and finish: read references/final-review.md" -> "Final review clean: delete this plan's workspace";
    "Final review clean: delete this plan's workspace" -> "Use superpowers:finishing-a-development-branch";
}
]]></code></section>
<section><title>Setup</title>
<p>Ensure the work happens in an isolated workspace: use
superpowers:using-git-worktrees to create one or verify the existing one.
Never start implementation on a main/master branch without your human
partner's explicit consent.</p>
<p>Conversation memory does not survive compaction. In real sessions,
controllers that lost their place have re-dispatched entire completed task
sequences — the single most expensive failure observed. Track progress in
a ledger file, not only in todos.</p>
<list><item>Each plan owns a workspace: at skill start, run this skill's
<code>bash scripts/sdd-workspace PLAN_FILE</code> by its absolute path, from the
working tree you're executing in — it prints the plan's git-ignored
directory (under <code>&lt;repo-root&gt;/.bbq/sdd/</code>), home to
every artifact for THIS plan: ledger, briefs, reports, review packages.
Another plan's directory is never yours to read or write.
</item>
<item>Check for this plan's ledger at <code>&lt;workspace&gt;/progress.md</code>. If one exists,
read <link href="references/resuming.md">references/resuming.md</link> before anything
else: it says whose ledger it is and where to resume.
</item>
<item>Create the ledger with its identity as the first line:
<code># SDD ledger — plan: &lt;plan file path&gt;</code>.
</item>
<item>The ledger is your recovery map: the commits it names exist in git even
when your context no longer remembers creating them. After compaction,
trust the ledger and <code>git log</code> over your own recollection.
</item>
<item><code>git clean -fdx</code> will destroy the workspace (it's git-ignored scratch); if
that happens, recover from <code>git log</code>.
</item>
</list>
<p>Read the plan once, note its context and Global Constraints, and create a
todo per task. If the plan names a Spec, read that too: the spec is the
authority the plan argues from, and conflicts inside the plan resolve
against it. A plan with no reachable spec gets a ledger note saying so —
rulings made without one are provisional.</p>
<p>Before dispatching Task 1, read <link href="references/preflight.md">references/preflight.md</link>
and run the conflict scan it describes. Its table and rulings go in the
ledger.</p>
</section>
<section><title>Model Selection</title>
<p>Specify the model for every dispatch. Otherwise, the subagent inherits the session model, which may cost more than the role needs.</p>
<list><item>Use a fast, low-cost model for a one- or two-file task with a complete spec, full code to transcribe, or a mechanical single-file fix.
</item>
<item>Use a standard model for integration, pattern matching, debugging, and implementation from prose. A cheaper model can take two to three times as many turns on multistep work and cost more overall.
</item>
<item>Use the most capable available model for architecture, design, and the full-branch review.
</item>
<item>Scale task-review models to the diff. Use at least a mid-tier model for the initial review. A focused re-review of a small fix can use a low- or mid-tier model.
</item>
<item>In fix rounds 4 and 5, use a model at least one tier above the implementer that got stuck.
</item>
</list>
</section>
<section><title>The Task Loop</title>
<p><strong>Small same-shape work:</strong> when the plan lists several small edits of the
same kind across files, read <link href="references/batching.md">references/batching.md</link>
before dispatching them.</p>
<p>Everything you paste into a dispatch prompt — and everything a subagent
prints back — stays resident in your context for the rest of the session
and is re-read on every later turn. Hand artifacts over as files.</p>
<p><strong>Waiting on dispatched subagents:</strong> never poll a wait interface with
short timeouts, and never sit in one silent, open-ended wait either.
While you have local work — ledger updates, packaging the next review,
reading reports — keep working; child results arrive on their own.
When you are genuinely idle, wait in bounded stretches (five to ten
minutes, where your platform allows), and between stretches post one
line of status and reconcile your live children: list them, and chase
any that finished without reporting. A bounded stretch keeps nearly
all of a long wait's efficiency while guaranteeing a stuck or lost
child is noticed within minutes, not at the end of the session.</p>
<section><title>1. Dispatch the implementer</title>
<p>Record BASE (<code>git rev-parse HEAD</code>) before dispatching — the review package
and fix-round diffs need it.</p>
<list><item><strong>Task brief:</strong> before dispatching an implementer, run this skill's
<code>bash scripts/task-brief PLAN_FILE N</code> by its absolute path, from the
working tree you're executing in — it extracts the task's full text to a
uniquely named file and prints the path. Compose the dispatch so the
brief stays the single source of
requirements. Your dispatch should contain: (1) one line on where this
task fits in the project; (2) the brief path, introduced as "read this
first — it is your requirements, with the exact values to use verbatim";
(3) interfaces and decisions from earlier tasks that the brief cannot
know; (4) your resolution of any ambiguity you noticed in the brief;
(5) the report-file path and report contract. Exact values (numbers,
magic strings, signatures, test cases) appear only in the brief. Never
make a subagent read the whole plan file.
</item>
<item><strong>Report file:</strong> name the implementer's report file after the brief
(brief <code>…/task-N-brief.md</code> → report <code>…/task-N-report.md</code>) and put it in
the dispatch prompt. The implementer writes the full report there and
returns only status, commits, a one-line test summary, and concerns.
</item>
<item>A dispatch prompt describes one task, not the session's history. Do not
paste accumulated prior-task summaries ("state after Tasks 1-3") into
later dispatches — a real session's dispatch hit 42k chars of which 99%
was pasted history. A fresh subagent needs its task, the interfaces it
touches, and the global constraints. Nothing else.
</item>
<item>The dispatch carries the no-subagents contract (it is in the
implementer template): the implementer never dispatches subagents —
not helpers, and never a reviewer. Review arrives from you, after the
report. In real sessions, every reviewer a worker spawned duplicated
the task review the controller dispatched anyway — a full extra
review seat per task.
</item>
<item>If an earlier task parked a finding in the area this task touches, carry
a pointer to that ledger entry in the dispatch.
</item>
<item>Record the implementer's agent identity from the dispatch result —
fix-loop rounds 1-3 resume this agent.
</item>
<item>Never dispatch multiple implementation subagents in parallel (conflicts).
</item>
</list>
<p>Template: <link href="implementer-prompt.md">implementer-prompt.md</link></p>
</section>
<section><title>2. Handle the report</title>
<p>Implementer subagents report one of four statuses. Handle each appropriately:</p>
<p><strong>DONE:</strong> Generate the review package (<code>bash scripts/review-package PLAN_FILE BASE HEAD</code> by its absolute path, from the working tree you're executing in — it prints the unique file path it wrote; BASE is the commit you recorded before dispatching the implementer — never <code>HEAD~1</code>, which silently drops all but the last commit of a multi-commit task), then dispatch the task reviewer with the printed path.</p>
<p><strong>Any other status</strong> (DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED): read
<link href="references/handling-reports.md">references/handling-reports.md</link> and follow
it, every time you get one.</p>
<p>If the implementer asks questions — before starting or mid-task — answer
clearly and completely, provide additional context if needed, and don't
rush it into implementation.</p>
</section>
<section><title>3. Review the task</title>
<p>Per-task reviews are task-scoped gates. The broad review happens once, at the
final whole-branch review. Never skip the task review, and never accept a
report missing either verdict — spec compliance AND task quality are both
required. Implementer self-review never replaces the task review; both are
needed.</p>
<list><item>Hand the reviewer its diff as a file: run this skill's
<code>bash scripts/review-package PLAN_FILE BASE HEAD</code> by its absolute path, from
the working tree you're executing in, and pass the reviewer the file path
it prints (or, without bash: <code>git log --oneline</code>, <code>git diff --stat</code>,
and <code>git diff -U10</code> for the range, redirected to one uniquely named
file). The output never enters your own context, and the reviewer sees
the commit list, stat summary, and full diff with context in one Read
call. Use the BASE you recorded before dispatching the implementer —
never <code>HEAD~1</code>, which silently truncates multi-commit tasks. Never
dispatch a task reviewer without a diff file.
</item>
<item><strong>Reviewer inputs:</strong> the task reviewer gets three paths — the same brief
file, the report file, and the review package — plus the global
constraints that bind the task.
</item>
<item>The global-constraints block you hand the reviewer is its attention
lens. Copy the binding requirements verbatim from the plan's Global
Constraints section or the spec: exact values, exact formats, and the
stated relationships between components ("same layout as X", "matches
Y"). The reviewer's template already carries the process rules (YAGNI,
test hygiene, review method) — the constraints block is for what THIS
project's spec demands.
</item>
<item>Do not add open-ended directives like "check all uses" or "run race tests
if useful" without a concrete, task-specific reason
</item>
<item>Do not ask a reviewer to re-run tests the implementer already ran on the
same code — the implementer's report carries the test evidence
</item>
<item>Do not pre-judge findings for the reviewer — never instruct a reviewer to
ignore or not flag a specific issue. If you believe a finding would be a
false positive, let the reviewer raise it and adjudicate it in the review
loop. If the prompt you are writing contains "do not flag," "don't treat X
as a defect," "at most Minor," or "the plan chose" — stop: you are
pre-judging, usually to spare yourself a review loop.
If the reviewer reports "⚠️ Cannot verify from diff" items, read
<link href="references/cannot-verify.md">references/cannot-verify.md</link> before you mark
the task complete.
</item>
</list>
<p>Template: <link href="task-reviewer-prompt.md">task-reviewer-prompt.md</link></p>
</section>
<section><title>4. The fix loop</title>
<p>The loop triggers when the review reports spec ❌, any Critical or Important
finding, or a ⚠️ item you confirmed as a real gap.</p>
<p>When it triggers, read <link href="references/fix-loop.md">references/fix-loop.md</link> and
follow it. Read it again before every round, even if you read it earlier in
this session: it holds the round cap, the breaker, and the ledger line each
round writes, and your memory of it does not survive compaction.</p>
</section>
<section><title>5. Complete the task</title>
<p>When the review comes back clean — or every open finding is parked with a
ruling at the cap — append the completion line to the ledger in the same
message as your other bookkeeping:</p>
<list><item><code>Task &lt;N&gt;: complete (commits &lt;base7&gt;..&lt;head7&gt;, review clean)</code>
</item>
<item><code>Task &lt;N&gt;: complete (commits &lt;base7&gt;..&lt;head7&gt;, &lt;K&gt; parked)</code> after a
tripped breaker
</item>
</list>
<p>Then mark the todo complete and move on. Never move to the next task while
the review has open Critical/Important issues that are neither fixed nor
parked-with-ruling at the cap.</p>
</section>
</section>
<section><title>Final Review</title>
<p>When every task is complete, read
<link href="references/final-review.md">references/final-review.md</link> and follow it. It
covers the whole-branch review, its single fix wave, and how you finish.</p>
</section>
<section><title>Common Rationalizations</title>
<table><thead><tr><th>Excuse</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"Close enough on spec compliance"</td>
<td>Reviewer found spec gaps = not done. Fix or hit the cap and adjudicate — those are the only exits.</td>
</tr>
<tr><td>"I'll fix it myself, dispatching is overhead"</td>
<td>Controller fixes pollute your context and skip review. Resume the implementer.</td>
</tr>
<tr><td>"One more round will converge"</td>
<td>Past the cap, rounds don't converge — the failure is structural. Adjudicate and route.</td>
</tr>
<tr><td>"The reviewer will just find something new anyway"</td>
<td>Scoped re-reviews verify fixes; they cannot wander. New findings on untouched code go to the ledger, not the loop.</td>
</tr>
<tr><td>"This finding is obviously wrong, I'll drop it"</td>
<td>You adjudicate only at the cap, and every ruling is a ledger entry. Silent discards are forbidden.</td>
</tr>
<tr><td>"The fix was small, skip the re-review"</td>
<td>Unreviewed fixes are how regressions land. Every round ends with a scoped re-review.</td>
</tr>
<tr><td>"Reviews slow the loop down"</td>
<td>The loop without reviews is just unverified churn. Reviews are the loop's brakes and steering.</td>
</tr>
<tr><td>"Ledger bookkeeping is overhead"</td>
<td>The ledger is what survives compaction. Controllers without one have re-dispatched entire completed task sequences.</td>
</tr>
<tr><td>"The implementer spawned its own reviewer — free extra assurance"</td>
<td>It's a duplicate seat reviewing the same diff; the task review is the gate. A worker-spawned reviewer is a defect to flag, not rigor.</td>
</tr>
</tbody>
</table>

</section>
</section>
</skill>
