---
name: domain-modeling
description: Build and sharpen a project's domain model. Use when refining codebase terminology, writing or editing CONTEXT.md, or recording an ADR.
---

# Domain Modeling

## Overview

Actively build and sharpen the project's domain model during design. Challenge terms, test edge-case scenarios, and write down the glossary and decisions as they crystallize. Merely reading CONTEXT.md for vocabulary is a one-line habit for any skill. Use this skill when changing the model.

## Create files lazily only when you have content to write: CONTEXT.md on the first resolved term, docs/adr/ on the first ADR.

### single-context

~~~
/
├── CONTEXT.md
├── docs/
│   └── adr/
│       ├── 0001-event-sourced-orders.md
│       └── 0002-postgres-for-write-model.md
└── src/
~~~

### multi-context

~~~
/
├── CONTEXT-MAP.md
├── docs/
│   └── adr/                          ← system-wide decisions
├── src/
│   ├── ordering/
│   │   ├── CONTEXT.md
│   │   └── docs/adr/                 ← context-specific decisions
│   └── billing/
│       ├── CONTEXT.md
│       └── docs/adr/
~~~

## Practices

### Rule: Challenge against glossary

When a user term conflicts with CONTEXT.md, call it out at once: "Your glossary defines 'cancellation' as X, but you seem to mean Y. Which is it?"

### Rule: Sharpen fuzzy language

When a term is vague or overloaded, propose a canonical term: "You're saying 'account': do you mean the Customer or the User? Those are different things."

### Rule: Discuss concrete scenarios

Stress-test domain relationships with edge-case scenarios that force precision about boundaries between concepts.

### Rule: Cross-reference with code

Check whether the code matches what the user says. Surface contradictions: "Your code cancels entire Orders, but you just said partial cancellation is possible. Which is right?"

### Rule: Update CONTEXT.md inline

Update CONTEXT.md as soon as a term resolves instead of batching edits. Follow

- **href: ./CONTEXT-FORMAT.md:** CONTEXT-FORMAT.md
. Keep CONTEXT.md strictly a glossary with zero implementation details, specs, or scratch notes.

### Rule: Offer ADRs sparingly

Offer an ADR only when all three criteria hold (format in `ADR-FORMAT.md`). Skip it if any criterion is missing:

- **n: 1; name: Hard to reverse:** Changing your mind later carries meaningful cost.
- **n: 2; name: Surprising without context:** A future reader will wonder why you built it this way.
- **n: 3; name: Real trade-off:** You chose between genuine alternatives for specific reasons.
