---
name: to-tickets
description: Slice a specification, design, or conversation into dependency-ordered vertical-slice tickets or an executable TDD implementation plan (`PLAN.md` with `### Task N:` blocks consumed by `subagent-driven-development` and `executing-plans`). Use when planning implementation steps or breaking down a spec.
---

<skill name="to-tickets">
<section><title>To Tickets &amp; Execution Plans</title>
<p>Break a specification, design, or conversation into <strong>tracer-bullet vertical slices</strong>, each declaring its dependencies, exact interfaces, and TDD verification steps.</p>
<section><title>Process</title>
<section><title>1. Gather context &amp; explore the codebase</title>
<p>Work from the active specification (<code>.specify/</code>, <code>specs/</code>, <code>ADR</code>, or conversation context). If you have not already explored the codebase, inspect the modules being touched so ticket titles, file paths, and signatures use the project's <code>CONTEXT.md</code> (<code>GLOSSARY.md</code>) domain vocabulary and respect existing ADRs in <code>docs/adr/</code>.</p>
<p>Look for opportunities to prefactor ("Make the change easy, then make the easy change").</p>
</section>
<section><title>2. Draft vertical slices</title>
<p>Break the work into <strong>tracer bullet</strong> tasks/tickets:</p>
<list><item>Each slice cuts a narrow, <strong>complete</strong> path through the relevant layers and ends with an independently runnable test cycle.
</item>
<item>Each slice is sized to fit comfortably in a single fresh subagent context window.
</item>
<item>Give each task its <strong>blocking edges</strong> (<code>Blocked by</code>) and <strong>interface contract</strong> (<code>Consumes</code> / <code>Produces</code>).
</item>
<item><strong>Wide refactors (expand-contract)</strong>: When a mechanical change spans many call sites, sequence it as: (1) <strong>Expand</strong> (add new interface beside old), (2) <strong>Migrate</strong> (in bounded batches that keep tests green), and (3) <strong>Contract</strong> (remove old form once zero callers remain).
</item>
</list>
</section>
<section><title>3. Confirm breakdown with the user</title>
<p>Present the proposed numbered breakdown (<code>Title</code>, <code>Blocked by</code>, <code>Files</code>, and <code>What it delivers / verifies</code>). Ask if the granularity and dependency edges look right, and adjust if needed. (When running inside an autonomous <code>bbq ship</code> or <code>bbq extend</code> pipeline after the user already approved the spec, write the plan directly and present it for execution handoff.)</p>
</section>
<section><title>4. Write the Output (Execution Plan or Tracker Tickets)</title>
<p>Choose the output format that matches how the work will be executed:</p>
<section><title>Mode A: Executable TDD Plan (<code>PLAN.md</code> or <code>specs/&lt;feature&gt;/tasks.md</code> — Default)</title>
<p>Use this mode whenever the tasks will be executed by <code>subagent-driven-development</code> (<code>scripts/task-brief</code>) or <code>executing-plans</code> (<code>scripts/task-start</code> / <code>scripts/task-done</code>). Both scripts parse <code>### Task N:</code> headings directly:</p>
<code lang="markdown"><![CDATA[# <Feature Name> Implementation Plan

> **For agentic workers:** Use `subagent-driven-development` (fresh subagent per task) or `executing-plans` (inline execution) to implement this plan task-by-task.

**Goal:** <One sentence describing what this builds>
**Spec:** <Path to spec or ADR>

## Global Constraints
- <Project-wide constraints, version floors, naming rules>

## Review Focus
- <Top edge cases or failure modes to verify during review>

---

### Task 1: <Vertical Slice Title>

**Blocked by:** None (can start immediately)

**Files:**
- Create: `exact/path/to/file`
- Modify: `exact/path/to/existing`
- Test: `exact/path/to/test`

**Interfaces:**
- Consumes: <exact signatures from existing modules or earlier tasks>
- Produces: <exact function/type signatures later tasks rely on>

- [ ] **Step 1: Write the failing test**
- [ ] **Step 2: Run test to verify it fails for the expected reason**
- [ ] **Step 3: Implement minimal code to make the test pass**
- [ ] **Step 4: Run test to verify it passes**
- [ ] **Step 5: Commit**
]]></code></section>
<section><title>Mode B: Tracker Tickets (<code>.scratch/&lt;feature-slug&gt;/issues/&lt;NN&gt;-&lt;slug&gt;.md</code> or Issue Tracker)</title>
<p>Use this mode when decomposing a multi-session epic for an issue tracker (GitHub, Linear, or local <code>.scratch/</code> files):</p>
<list><item><strong>Local files</strong>: Write one file per ticket under <code>.scratch/&lt;feature-slug&gt;/issues/&lt;NN&gt;-&lt;slug&gt;.md</code>, numbered from <code>01</code> in dependency order (blockers first):
<code lang="markdown"><![CDATA[# <NN>: <Ticket title>

**What to build:** <end-to-end user-observable behavior>
**Blocked by:** <blocking ticket numbers/titles, or "None (can start immediately)">
**Status:** ready-for-agent

- [ ] Acceptance criterion 1
- [ ] Acceptance criterion 2
]]></code></item>
<item><strong>Issue tracker (GitHub / Linear)</strong>: Publish one issue per ticket in dependency order (blockers first) with native blocking links and acceptance criteria.
</item>
</list>
</section>
</section>
<section><title>5. Execution Handoff</title>
<p>Once <code>PLAN.md</code> (or the ticket set) is written:</p>
<steps><item>Ensure work runs in an isolated workspace by calling the <code>using-git-worktrees</code> skill.
</item>
<item>Execute the tasks using <strong><code>subagent-driven-development</code></strong> (recommended when subagents are available) or <strong><code>executing-plans</code></strong> (for single-session inline execution).
</item>
</steps>

</section>
</section>
</section>
</skill>
