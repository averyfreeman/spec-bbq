---
name: code-review
description: "Review changes since a fixed point along two parallel axes (Standards and Spec), and rigorously evaluate incoming code review feedback without blind compliance. Use when reviewing a branch, PR, or commit range, or when acting on review comments."
---

<skill name="code-review">
<p>Two-axis review of the diff between <code>HEAD</code> and a fixed point the user supplies:</p>
<list><item><strong>Standards</strong>: does the code conform to this repo's documented coding standards and Fowler smell baseline?
</item>
<item><strong>Spec</strong>: does the code faithfully implement the originating issue / spec?
</item>
</list>
<p>Both axes run as <strong>parallel sub-agents</strong> so they don't pollute each other's context, then this skill aggregates their findings.</p>
<section><title>Process</title>
<section><title>1. Pin the fixed point &amp; package the diff</title>
<p>Whatever the user said is the fixed point (a commit SHA, branch name, tag, <code>main</code>, <code>HEAD~5</code>, etc.). If they didn't specify one, default to <code>git merge-base main HEAD</code> (or ask if ambiguous).</p>
<p>Before going further, confirm the fixed point resolves (<code>git rev-parse &lt;fixed-point&gt;</code>) and the diff is non-empty. When a plan file is active, you may run <code>../subagent-driven-development/scripts/review-package &lt;plan-file&gt; &lt;fixed-point&gt; HEAD</code> to write the commit list, stat summary, and full diff to a single review package file in <code>.bbq/sdd/</code> that both sub-agents read in one call. Otherwise capture <code>git diff &lt;fixed-point&gt;...HEAD</code> and <code>git log &lt;fixed-point&gt;..HEAD --oneline</code>.</p>
</section>
<section><title>2. Identify the spec source</title>
<p>Look for the originating spec, in this order:</p>
<steps><item>A Spec Kit specification under <code>.specify/</code> or <code>specs/</code> matching the branch name or feature.
</item>
<item>A path the user passed as an argument (<code>PLAN.md</code>, <code>SPEC.md</code>, etc.).
</item>
<item>Issue references in the commit messages (<code>#123</code>, <code>Closes #45</code>, etc.).
</item>
<item>If nothing is found, ask the user where the spec is. If they say there isn't one, the <strong>Spec</strong> sub-agent will skip and report "no spec available".
</item>
</steps>
</section>
<section><title>3. Identify the standards sources</title>
<p>Anything in the repo that documents how code should be written, such as <code>CODING_STANDARDS.md</code>, <code>AGENTS.md</code>, or <code>CONTRIBUTING.md</code>.</p>
<p>On top of whatever the repo documents, the Standards axis always carries the <strong>smell baseline</strong> below: a fixed set of Fowler code smells (<em>Refactoring</em>, ch.3) that applies even when a repo documents nothing. Two rules bind it:</p>
<list><item><strong>The repo overrides.</strong> A documented repo standard always wins; where it endorses something the baseline would flag, suppress the smell.
</item>
<item><strong>Always a judgment call.</strong> Each smell is a labeled heuristic ("possible Feature Envy"), never a hard violation. Like any standard here, skip anything tooling already enforces.
</item>
</list>
<p>Each smell reads <em>what it is</em> → <em>how to fix</em>; match it against the diff:</p>
<list><item><strong>Mysterious Name</strong>: a function, variable, or type whose name doesn't reveal what it does or holds. → rename it; if no honest name comes, the design's murky.
</item>
<item><strong>Duplicated Code</strong>: the same logic shape appears in more than one hunk or file in the change. → extract the shared shape, call it from both.
</item>
<item><strong>Feature Envy</strong>: a method that reaches into another object's data more than its own. → move the method onto the data it envies.
</item>
<item><strong>Data Clumps</strong>: the same few fields or params keep traveling together (a type wanting to be born). → bundle them into one type, pass that.
</item>
<item><strong>Primitive Obsession</strong>: a primitive or string standing in for a domain concept that deserves its own type. → give the concept its own small type.
</item>
<item><strong>Repeated Switches</strong>: the same <code>switch</code>/<code>if</code>-cascade on the same type recurs across the change. → replace with polymorphism, or one map both sites share.
</item>
<item><strong>Shotgun Surgery</strong>: one logical change forces scattered edits across many files in the diff. → gather what changes together into one module.
</item>
<item><strong>Divergent Change</strong>: one file or module is edited for several unrelated reasons. → split so each module changes for one reason.
</item>
<item><strong>Speculative Generality</strong>: abstraction, parameters, or hooks added for needs the spec doesn't have. → delete it; inline back until a real need shows.
</item>
<item><strong>Message Chains</strong>: long <code>a.b().c().d()</code> navigation the caller shouldn't depend on. → hide the walk behind one method on the first object.
</item>
<item><strong>Middle Man</strong>: a class or function that mostly just delegates onward. → cut it, call the real target direct.
</item>
<item><strong>Refused Bequest</strong>: a subclass or implementer that ignores or overrides most of what it inherits. → drop the inheritance, use composition.
</item>
</list>
</section>
<section><title>4. Spawn both sub-agents in parallel</title>
<p><strong>Standards sub-agent prompt</strong> should include:</p>
<list><item>The review package path (or diff command and commit list).
</item>
<item>The list of standards-source files you found in step 3, <strong>plus the smell baseline from step 3</strong> pasted in full.
</item>
<item>The brief: "Report, per file/hunk where relevant, (a) every place the diff violates a documented standard: cite the standard (file + the rule); and (b) any baseline smell you spot: name it and quote the hunk. Distinguish hard violations from judgment calls. Skip anything tooling enforces. Under 400 words."
</item>
</list>
<p><strong>Spec sub-agent prompt</strong> should include:</p>
<list><item>The review package path (or diff command and commit list).
</item>
<item>The path or fetched contents of the spec.
</item>
<item>The brief: "Report: (a) requirements the spec asked for that are missing or partial; (b) behavior in the diff that wasn't asked for (scope creep); (c) requirements that look implemented but where the implementation looks wrong. Quote the spec line for each finding. Under 400 words."
</item>
</list>
</section>
<section><title>5. Aggregate</title>
<p>Present the two reports under <code>## Standards</code> and <code>## Spec</code> headings, verbatim or lightly cleaned. Do <strong>not</strong> merge or rerank findings, because the two axes are deliberately separate. End with a one-line summary: total findings per axis, and the worst issue <em>within each axis</em> (if any).</p>
</section>
</section>
<section><title>Receiving &amp; Acting on Code Review Feedback</title>
<p>When acting on findings from this review or external reviewer comments:</p>
<steps><item><strong>Verify before agreeing</strong>: Never performatively agree ("You're absolutely right!") or blindly implement suggestions. Check the actual code, callers, and spec first.
</item>
<item><strong>Push back on false positives</strong>: If a reviewer misread the code, missed a constraint in the spec, or proposed a change that breaks existing tests or YAGNI, explain why with concrete file/line evidence.
</item>
<item><strong>Fix real defects with TDD</strong>: For every valid finding, write a failing test that reproduces the gap first (<code>test-driven-development</code>), watch it fail, apply the minimal fix, and run <code>verification-before-completion</code>.
</item>
</steps>

</section>
</skill>
