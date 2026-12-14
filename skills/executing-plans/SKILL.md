---
name: executing-plans
description: Execute an implementation plan inline in the current session when your human partner chose inline execution or no subagent tool is available.
---

<skill name="executing-plans">
<overview>
<note>Implement each task yourself in this session, review each task yourself, and run one fresh whole-branch review at the end. Inline execution trades per-task isolated context for lower cost. Use the brief as the spec and the ledger as the record. Run TDD for every task and verify every step with a failing then passing test.</note>
<rule name="Narration">Write at most one short line between tool calls. The ledger and tool outputs carry the record.</rule>
<rule name="Continuous execution">Do not pause between tasks to ask whether to continue. Execute every task in the plan without stopping.</rule>
<rule name="Decisions">Resolve conflicts, ambiguities, and plan defects yourself. The spec is binding authority, the plan is its argument, and your judgment settles gaps. Record every decision in the ledger as: Ruling: &lt;what you decided&gt; - &lt;why&gt; - &lt;what it costs if wrong&gt;. Deviating without a ledgered ruling is a secret decision.</rule>
<rule name="Four stops">Stop and ask only for: (1) an irreversible or destructive operation, (2) a security-sensitive action, (3) an external side effect norms require asking about (merge, push to shared branch, publish), or (4) a plan so broken that every path forward is a guess.</rule>
</overview>

<when>
<item>You have a plan from to-tickets or spec-driven-development and your human partner chose inline execution.</item>
<item>Your harness lacks a subagent tool (see ../../references/harness-mappings/). Never fabricate a dispatch. Run the plan inline.</item>
<item>Tasks are mostly independent (same precondition as subagent-driven-development).</item>
<note>A fully specified plan runs well on a mid-tier session model. Reserve the most capable model for the separate final review and tell your human partner when they pick inline. Prefer subagent-driven-development for per-task review gates or long plans where later tasks would run on compacted context.</note>
</when>

<process>
<diagram lang="dot"><![CDATA[digraph process {
    rankdir=TB;

    subgraph cluster_per_task {
        label="Per Task";
        "task-start: brief + BASE; read the brief" [shape=box];
        "Work the steps in order: TDD, run every verification, read every output" [shape=box];
        "Step output matches plan's Expected?" [shape=diamond];
        "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" [shape=box];
        "Commit as the plan's commit steps say" [shape=box];
        "Completion contract met?" [shape=diamond];
        "task-done: run tests, ledger the result; mark todo complete" [shape=box];
    }

    "Setup: worktree, workspace + ledger, read plan + spec, pre-flight scan" [shape=box];
    "More tasks remain?" [shape=diamond];
    "Final whole-branch review (fresh reviewer if you have one)" [shape=box];
    "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger" [shape=box];
    "Final review clean: delete this plan's workspace" [shape=box];
    "Use superpowers:finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen];

    "Setup: worktree, workspace + ledger, read plan + spec, pre-flight scan" -> "task-start: brief + BASE; read the brief";
    "task-start: brief + BASE; read the brief" -> "Work the steps in order: TDD, run every verification, read every output";
    "Work the steps in order: TDD, run every verification, read every output" -> "Step output matches plan's Expected?";
    "Step output matches plan's Expected?" -> "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" [label="no"];
    "Plan wrong? Rule and ledger. Code wrong? systematic-debugging" -> "Work the steps in order: TDD, run every verification, read every output";
    "Step output matches plan's Expected?" -> "Commit as the plan's commit steps say" [label="yes, last step"];
    "Commit as the plan's commit steps say" -> "Completion contract met?";
    "Completion contract met?" -> "Work the steps in order: TDD, run every verification, read every output" [label="no - finish the task"];
    "Completion contract met?" -> "task-done: run tests, ledger the result; mark todo complete" [label="yes"];
    "task-done: run tests, ledger the result; mark todo complete" -> "More tasks remain?";
    "More tasks remain?" -> "task-start: brief + BASE; read the brief" [label="yes"];
    "More tasks remain?" -> "Final whole-branch review (fresh reviewer if you have one)" [label="no"];
    "Final whole-branch review (fresh reviewer if you have one)" -> "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger";
    "Re-grade, then: Critical/Important -> ONE fix pass, each fix RED->GREEN + green suite; Minor -> ledger" -> "Final review clean: delete this plan's workspace";
    "Final review clean: delete this plan's workspace" -> "Use superpowers:finishing-a-development-branch";
}
]]></diagram>
</process>

<setup>
<rule name="Isolated workspace">Use superpowers:using-git-worktrees to create or verify an isolated workspace. Never start on main or master without explicit consent.</rule>
<rule name="Shared workspace and ledger">Conversation memory does not survive compaction, so track progress in the ledger, not just todos. The workspace format matches superpowers:subagent-driven-development so executors can hand off mid-flight.</rule>
<item>Run ../subagent-driven-development/scripts/sdd-workspace PLAN_FILE by its absolute path from the execution working tree. It prints this plan's git-ignored directory (&lt;repo-root&gt;/.bbq/sdd/&lt;plan-basename&gt;/) for its ledger, briefs, and review packages. Never touch another plan's directory.</item>
<item>Check &lt;workspace&gt;/progress.md. If line 1 names your plan file, skip tasks marked "Task &lt;N&gt;: complete" and resume at the first incomplete task. After compaction, trust the ledger and git log over memory. If line 1 names a different plan, leave it alone and start your own.</item>
<item>Create the ledger with line 1: # SDD ledger - plan: &lt;plan file path&gt;.</item>
<item>If git clean -fdx wipes the workspace, recover progress from git log.</item>
<rule name="Read plan and spec">Read the plan once, note Global Constraints, and create a todo per task. If the plan names a Spec, read it as binding authority. If no spec is reachable, note that in the ledger so rulings are marked provisional.</rule>
<rule name="Required sub-skill">Load superpowers:test-driven-development before Task 1. Plan steps mentioning failing tests do not exempt you from loading it.</rule>
<rule name="Pre-flight scan">Before Task 1, scan Interfaces blocks for conflicts between earlier Produces and later Consumes. Log one ledger row per shared interface pair (tasks, produces vs consumes, finding). If no tasks share interfaces, log: Pre-flight: no shared interfaces. Rule conflicts against the spec, record each ruling beside its row, and start Task 1.</rule>
</setup>

<task-loop>
<rule name="Context hygiene">Redirect long test output to a workspace file and read its tail. Read each task's brief, not the full plan.</rule>

<step n="1" title="Take the task">
<item>Run scripts/task-start PLAN_FILE N by absolute path from the execution working tree. It prints the brief path and BASE commit. Read every brief even if you remember setup because the brief holds exact values, signatures, and test cases.</item>
<item>Mark the task todo in_progress. Piggyback bookkeeping (such as ledger appends) onto work calls like commits rather than spending a separate turn.</item>
</step>

<step n="2" title="Work the steps">
<note>Follow steps in RED-GREEN order under superpowers:test-driven-development. Write and run each test first. A test that passes before implementation is a defect in the test.</note>
<note>Compare every command's output against its Expected: line:</note>
<outcome name="Matches">Move to the next step.</outcome>
<outcome name="Code is wrong">Use superpowers:systematic-debugging. Fix the root cause, never patch the symptom.</outcome>
<outcome name="Plan is wrong">For spec contradictions, mismatched interfaces, or broken commands, choose the smallest spec-compliant fix. Ledger it as: Task &lt;N&gt;: Ruling: &lt;finding&gt; - &lt;what you decided and why&gt;. Later tasks read this from the ledger.</outcome>
<note>Commit per the plan's commit steps. Multiple commits per task are fine. BASE is always the review range start, never HEAD~1.</note>
</step>

<step n="3" title="Completion contract">
<note>Verify all four items with direct evidence in this session before logging completion. Governed by required sub-skill superpowers:verification-before-completion. If anything is missing, finish it first.</note>
<item>Every test named in the brief exists, ran in this task, and had its output read.</item>
<item>The final test run passed via task-done, which writes the command and result into the ledger.</item>
<item>Every Expected: line in the brief was compared against real output.</item>
<item>Every deviation from the brief has a Ruling: line in the ledger.</item>
</step>

<step n="4" title="Complete the task">
<note>Run scripts/task-done PLAN_FILE N BASE -- &lt;test command&gt; by absolute path from the execution working tree using the task's full test command. It stores full output in the workspace, prints the tail, and appends the completion line only if tests pass:</note>
<format>Task &lt;N&gt;: complete (commits &lt;base7&gt;..&lt;head7&gt;, tests: &lt;command&gt; -&gt; &lt;result&gt;)</format>
<note>A failing run records nothing and leaves the task incomplete. When it records, mark the todo complete and take the next task.</note>
</step>
</task-loop>

<final-review>
<note>Run ../subagent-driven-development/scripts/review-package PLAN_FILE MERGE_BASE HEAD by absolute path from the execution working tree (MERGE_BASE is the branch fork commit, e.g. git merge-base main HEAD) and review from the printed file.</note>
<mode name="With a subagent tool" ref="../code-review/SKILL.md">Dispatch the reviewer explicitly on the most capable available model (do not omit the model and inherit a weaker session model). Use code-review (Standards + Spec compliance) with the package path, plan and spec paths, verbatim Review Focus section if present, and a pointer to ledger Ruling: lines. Never skip this fresh review or replace it with your own diff read.</mode>
<mode name="Without a subagent tool" ref="../code-review/SKILL.md">Read ../code-review/SKILL.md and self-review the package in a separate pass after the last task's ledger line. Ledger: Final review: self-review (no subagent tool), and note this in your final message so your human partner knows.</mode>
<triage>
<note>Re-grade all findings by real user effect before acting. Reviewer labels are advice. A Minor label given only because the spec was silent grades the spec, not the user effect. Turn every "Declined to judge" item into a ruling: Final: Ruling: &lt;behavior&gt; - &lt;user effect and why it stands or becomes a finding&gt; - &lt;cost if wrong&gt;.</note>
<bucket name="Critical and Important">Enter ONE fix pass.</bucket>
<bucket name="Minor">Ledger as: Final: minor (deferred): &lt;one-liner&gt; and include under "Deferred minors". Never fix minors and never turn them into rulings.</bucket>
</triage>
<fix-pass>Fix Critical and Important findings yourself in ONE pass using TDD: write a reproducing failing test, make it pass, then run the full suite. Ledger each fix as: Final: fixed &lt;finding&gt; - &lt;test name&gt; RED-&gt;GREEN, suite &lt;N&gt;/&lt;N&gt;. Do not dispatch a re-review because the covering tests and green suite already prove the fix. Any finding you decline to fix becomes a ruling: Final: Ruling: &lt;finding&gt; - &lt;why the code stands&gt; - &lt;cost if wrong&gt;. Never run a second fix pass.</fix-pass>
</final-review>

<finish>
<item n="1">Before deleting anything, copy every Ruling: line (in order, with cost if wrong) into your final message under "Rulings I made" and every minor (deferred) line under "Deferred minors". Both lists must be exhaustive.</item>
<item n="2">After the final review is clean and fixes are committed, delete this plan's workspace directory. Leave sibling plan directories untouched.</item>
<item n="3">Run superpowers:finishing-a-development-branch.</item>
</finish>

<rationalizations>
<case excuse="I remember what Task N says" reality="You remember a summary. Read the brief for exact values."/>
<case excuse="Plan code is right, skip watching the test fail" reality="A test you never saw fail proves nothing. Run it."/>
<case excuse="Run the full suite at the end instead of per step" reality="Per-step runs isolate which step broke. End-of-task runs are not a substitute."/>
<case excuse="Plan is wrong, I will just do the right thing" reality="Do the right thing and ledger the ruling. Unledgered deviations are secret decisions."/>
<case excuse="Write ledger lines after a few tasks" reality="Compaction hits without warning. Log one line per task with the commit."/>
<case excuse="Check in before the next task" reality="Inline was chosen to save turns and time. Only the four stops pause execution."/>
<case excuse="I read my own diff, final reviewer is redundant" reality="Same author means same blind spots. Keep the one fresh context."/>
<case excuse="Tests should pass, the change was trivial" reality="Should is not evidence. The contract requires the command and output."/>
<case excuse="Subagents are slow, skip final review too" reality="One whole-branch review is the floor, not the ceiling."/>
<case excuse="Reviewer said Minor, so it is Minor" reality="Re-grade by user effect, not spec silence, then gate."/>
<case excuse="Fix is obvious, skip failing test first" reality="The failing test proves the finding was real and is now fixed."/>
<case excuse="Fix the minors while I am in there" reality="Unrequested minor fixes add churn and risk. Ledger them for your partner."/>
</rationalizations>
</skill>
