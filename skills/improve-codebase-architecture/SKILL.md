---
name: improve-codebase-architecture
description: Scan a codebase for shallow modules and deepening opportunities, generate a visual HTML report, and grill through the chosen candidate (bbq deepen).
---

# Improve Codebase Architecture

## Overview

Surface architectural friction and propose deepening opportunities that turn shallow modules into deep ones. Aim for testability and AI navigability.

## Vocabulary

- Call the Skill tool with "codebase-design" for the architecture terms (module, interface, depth, seam, adapter, leverage, locality) and principles (deletion test, "the interface is the test surface", "one adapter = hypothetical seam, two = real"). Use these terms exactly. Never drift into "component", "service", "API", or "boundary".
- Read CONTEXT.md for domain language that names good seams. Read docs/adr/ to avoid re-litigating settled decisions.
## Process

### 1. Explore

#### Rule: Scope before scanning (YAGNI)

Deepening pays off where future edits happen, so weight recently changed areas heavily. If the user named a module, subsystem, or pain point, start there. Otherwise run git log --oneline over recent history to find hot spots and start with those paths. Widen the net only if changes are scattered.

Read CONTEXT.md and relevant ADRs in docs/adr/ first. Then spawn a sub-agent to explore organically and note friction:

#### Signals

- Understanding one concept requires bouncing across many small modules.
- Modules are shallow, with an interface nearly as complex as the implementation.
- Pure functions were extracted only for testability while real bugs hide in callers (no locality).
- Tightly coupled modules leak across their seams.
- Areas are untested or hard to test through their current interface.
#### Rule: Deletion test

Ask whether deleting a suspected shallow module concentrates complexity or just moves it. "Yes, concentrates" is the signal you want.

### 2. Present candidates as an HTML report

Write a self-contained HTML file named architecture-review-<timestamp>.html in the OS temp directory and report its absolute path.

Use Tailwind via CDN for layout and Mermaid via CDN for graph, flow, and sequence diagrams. Mix Mermaid with hand-crafted CSS/SVG visuals (mass diagrams, cross-sections, collapse views). Give every candidate a before/after visual.

#### Card Fields

- **Files:** Files or modules involved.
- **Problem:** Why the current architecture causes friction.
- **Solution:** Plain-English description of the change.
- **Benefits:** Gains in locality, leverage, and testability.
- **Before / After diagram:** Side-by-side custom visual showing the shallowness and deepening.
- **Recommendation strength:** Badge: Strong, Worth exploring, or Speculative.
#### Rule: Top recommendation

End the report with which candidate to tackle first and why.

#### Rule: Vocabulary

Use CONTEXT.md terms for the domain and /codebase-design terms for architecture (e.g. "the Order intake module", not "FooBarHandler" or "the Order service").

#### Rule: ADR conflicts

Surface an ADR conflict only when real friction justifies reopening it. Mark it with a warning callout (e.g. "contradicts ADR-0007, but worth reopening because..."). Skip theoretical conflicts.

#### Rule: Handoff

Follow HTML-REPORT.md for scaffold, diagrams, and styling. Do not propose interfaces yet. Ask: "Which of these would you like to explore?"

### 3. Grilling loop

Once the user picks a candidate, call the Skill tool with "grilling" to walk constraints, dependencies, deepened module shape, seam internals, and surviving tests. Call the Skill tool with "domain-modeling" to update the domain model inline:

#### Actions

- **when: Naming a deepened module after a concept missing from CONTEXT.md:** Add the term to CONTEXT.md (create the file lazily if needed).
- **when: Sharpening a fuzzy term:** Update CONTEXT.md immediately.
- **when: User rejects a candidate for a load-bearing reason:** Offer an ADR: "Want me to record this as an ADR so future architecture reviews do not re-suggest it?" Skip ephemeral ("not worth it now") or self-evident reasons.
- **when: Exploring alternative interfaces for the deepened module:** Call the Skill tool with "codebase-design" and run its design-it-twice parallel sub-agent pattern.
