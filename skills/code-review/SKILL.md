---
name: code-review
description: Review changes since a fixed point on two parallel axes (Standards and Spec) and verify incoming code review feedback before acting. Use for branches, PRs, commit ranges, or review comments.
---

<skill name="code-review">
  <overview>Review the diff between HEAD and a user-supplied fixed point on two parallel axes, then aggregate their findings without mixing contexts.</overview>
  <axes>
    <axis name="Standards">Check conformance to documented repo coding standards and the Fowler smell baseline.</axis>
    <axis name="Spec">Check faithful implementation of the originating issue or spec.</axis>
  </axes>

  <process>
    <step n="1" name="Pin fixed point and package diff">
      <p>Use the user's fixed point (commit SHA, branch, tag, main, HEAD~5). If omitted, default to git merge-base main HEAD, or ask if ambiguous.</p>
      <p>Confirm the fixed point resolves with git rev-parse &lt;fixed-point&gt; and the diff is non-empty. If a plan file is active, run ../subagent-driven-development/scripts/review-package &lt;plan-file&gt; &lt;fixed-point&gt; HEAD to write the commit list, stat summary, and full diff into one file under .bbq/sdd/ for both sub-agents. Otherwise capture git diff &lt;fixed-point&gt;...HEAD and git log &lt;fixed-point&gt;..HEAD --oneline.</p>
    </step>

    <step n="2" name="Find spec source">
      <order>
        <source n="1">A Spec Kit spec under .specify/ or specs/ matching the branch or feature.</source>
        <source n="2">A path passed by the user (PLAN.md, SPEC.md).</source>
        <source n="3">Issue references in commit messages (#123, Closes #45).</source>
        <source n="4">If none exist, ask the user. If there is no spec, the Spec sub-agent skips and reports "no spec available".</source>
      </order>
    </step>

    <step n="3" name="Find standards sources">
      <p>Collect repo coding standard files such as CODING_STANDARDS.md, AGENTS.md, or CONTRIBUTING.md. Always add the Fowler smell baseline (Refactoring, ch.3), even when the repo documents nothing.</p>
      <rules>
        <rule name="Repo overrides">A documented repo standard always wins. Suppress any baseline smell it endorses.</rule>
        <rule name="Judgment call">Label each smell as a heuristic ("possible Feature Envy"), never a hard violation. Skip anything tooling enforces.</rule>
      </rules>
      <smells>
        <smell name="Mysterious Name" fix="Rename it. If no honest name fits, the design is murky.">Name does not reveal what the function, variable, or type does or holds.</smell>
        <smell name="Duplicated Code" fix="Extract the shared logic and call it from both sites.">Same logic shape appears in multiple hunks or files in the change.</smell>
        <smell name="Feature Envy" fix="Move the method onto the data it uses.">Method reaches into another object's data more than its own.</smell>
        <smell name="Data Clumps" fix="Bundle them into one type and pass that.">Same fields or parameters keep traveling together.</smell>
        <smell name="Primitive Obsession" fix="Give the concept its own small type.">Primitive or string stands in for a domain concept.</smell>
        <smell name="Repeated Switches" fix="Replace with polymorphism or one shared map.">Same switch or if-cascade on one type repeats across the change.</smell>
        <smell name="Shotgun Surgery" fix="Gather what changes together into one module.">One logical change forces scattered edits across many files.</smell>
        <smell name="Divergent Change" fix="Split so each module changes for one reason.">One file or module changes for several unrelated reasons.</smell>
        <smell name="Speculative Generality" fix="Delete it and inline until a real need appears.">Abstraction, parameters, or hooks added for needs outside the spec.</smell>
        <smell name="Message Chains" fix="Hide the walk behind one method on the first object.">Long a.b().c().d() navigation the caller should not depend on.</smell>
        <smell name="Middle Man" fix="Remove it and call the real target directly.">Class or function mostly delegates onward.</smell>
        <smell name="Refused Bequest" fix="Drop inheritance and use composition.">Subclass or implementer ignores or overrides most inherited behavior.</smell>
      </smells>
    </step>

    <step n="4" name="Spawn sub-agents in parallel">
      <prompt axis="Standards">
        <include>Review package path (or diff command and commit list).</include>
        <include>Standards files from step 3 plus the full smell baseline.</include>
        <brief>Report, per file/hunk where relevant: (a) every place the diff violates a documented standard, citing file and rule, and (b) any baseline smell you spot, naming it and quoting the hunk. Distinguish hard violations from judgment calls. Skip anything tooling enforces. Under 400 words.</brief>
      </prompt>
      <prompt axis="Spec">
        <include>Review package path (or diff command and commit list).</include>
        <include>Path or contents of the spec.</include>
        <brief>Report: (a) spec requirements that are missing or partial, (b) unrequested behavior in the diff (scope creep), and (c) implemented requirements that look wrong. Quote the spec line for each finding. Under 400 words.</brief>
      </prompt>
    </step>

    <step n="5" name="Aggregate">
      <p>Present both reports under "## Standards" and "## Spec" headings, verbatim or lightly cleaned. Never merge or rerank across axes. End with one summary line: total findings per axis and the worst issue in each axis, if any.</p>
    </step>
  </process>

  <feedback-handling>
    <step n="1" name="Verify before agreeing">Check the code, callers, and spec first. Never performatively agree ("You're absolutely right!") or blindly apply suggestions.</step>
    <step n="2" name="Push back on false positives">If a reviewer misread code, missed a spec constraint, or proposed a change that breaks tests or YAGNI, explain why with file and line evidence.</step>
    <step n="3" name="Fix real defects with TDD">Write a failing test that reproduces the gap (test-driven-development), watch it fail, apply the minimal fix, and run verification-before-completion.</step>
  </feedback-handling>
</skill>
