---
name: to-tickets
description: Slice a spec, design, or conversation into dependency-ordered vertical-slice tickets or an executable TDD plan (PLAN.md with ### Task N: blocks for subagent-driven-development and executing-plans).
---

<skill name="to-tickets">
<overview>Break a spec, design, or conversation into tracer-bullet vertical slices. Each slice declares dependencies, exact interfaces, and TDD verification steps.</overview>

<process>
<step n="1" title="Gather context and explore the codebase">Read the active spec (.specify/, specs/, ADR, or conversation). Inspect touched modules so titles, file paths, and signatures match CONTEXT.md (GLOSSARY.md) vocabulary and respect docs/adr/. Look for prefactoring opportunities ("Make the change easy, then make the easy change").</step>

<step n="2" title="Draft vertical slices">
<item>Each slice cuts a narrow, complete path through relevant layers and ends with an independent test cycle.</item>
<item>Size each slice to fit comfortably in one fresh subagent context window.</item>
<item>Declare blocking edges (Blocked by) and interface contracts (Consumes / Produces).</item>
<item name="Wide refactors (expand-contract)">Sequence broad mechanical changes as: (1) Expand (add new interface beside old), (2) Migrate (bounded batches keeping tests green), (3) Contract (remove old form at zero callers).</item>
</step>

<step n="3" title="Confirm breakdown">Present the numbered breakdown (Title, Blocked by, Files, What it delivers / verifies). Ask if granularity and dependencies look right and adjust if needed. Inside an autonomous bbq ship or bbq extend pipeline with an approved spec, write the plan directly for handoff.</step>

<step n="4" title="Write the output">
<mode id="A" default="true" name="Executable TDD Plan (PLAN.md or specs/&lt;feature&gt;/tasks.md)">
<note>Use when tasks run via subagent-driven-development (scripts/task-brief) or executing-plans (scripts/task-start and scripts/task-done). Both parse ### Task N: headings directly.</note>
<template lang="markdown"><![CDATA[# <Feature Name> Implementation Plan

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
]]></template>
</mode>

<mode id="B" name="Tracker Tickets (.scratch/&lt;feature-slug&gt;/issues/&lt;NN&gt;-&lt;slug&gt;.md or Issue Tracker)">
<note>Use when decomposing a multi-session epic for GitHub, Linear, or local .scratch/ files.</note>
<variant name="Local files">Write one file per ticket under .scratch/&lt;feature-slug&gt;/issues/&lt;NN&gt;-&lt;slug&gt;.md, numbered from 01 blockers-first:
<template lang="markdown"><![CDATA[# <NN>: <Ticket title>

**What to build:** <end-to-end user-observable behavior>
**Blocked by:** <blocking ticket numbers/titles, or "None (can start immediately)">
**Status:** ready-for-agent

- [ ] Acceptance criterion 1
- [ ] Acceptance criterion 2
]]></template>
</variant>
<variant name="Issue tracker (GitHub / Linear)">Publish one issue per ticket in dependency order (blockers first) with native blocking links and acceptance criteria.</variant>
</mode>
</step>

<step n="5" title="Execution handoff">
<item n="1">Call using-git-worktrees to ensure an isolated workspace.</item>
<item n="2">Run tasks with subagent-driven-development (recommended when subagents are available) or executing-plans (single-session inline execution).</item>
</step>
</process>
</skill>
