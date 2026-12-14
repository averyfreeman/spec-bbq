---
name: domain-modeling
description: Build and sharpen a project's domain model. Use when refining codebase terminology, writing or editing CONTEXT.md, or recording an ADR.
---

<skill name="domain-modeling">
  <overview>Actively build and sharpen the project's domain model during design. Challenge terms, test edge-case scenarios, and write down the glossary and decisions as they crystallize. Merely reading CONTEXT.md for vocabulary is a one-line habit for any skill. Use this skill when changing the model.</overview>

  <structure rule="Create files lazily only when you have content to write: CONTEXT.md on the first resolved term, docs/adr/ on the first ADR.">
    <layout name="single-context" note="Most repos">
      <tree><![CDATA[/
├── CONTEXT.md
├── docs/
│   └── adr/
│       ├── 0001-event-sourced-orders.md
│       └── 0002-postgres-for-write-model.md
└── src/]]></tree>
    </layout>
    <layout name="multi-context" note="Present when CONTEXT-MAP.md exists at root">
      <tree><![CDATA[/
├── CONTEXT-MAP.md
├── docs/
│   └── adr/                          ← system-wide decisions
├── src/
│   ├── ordering/
│   │   ├── CONTEXT.md
│   │   └── docs/adr/                 ← context-specific decisions
│   └── billing/
│       ├── CONTEXT.md
│       └── docs/adr/]]></tree>
    </layout>
  </structure>

  <practices>
    <practice name="Challenge against glossary">When a user term conflicts with CONTEXT.md, call it out at once: "Your glossary defines 'cancellation' as X, but you seem to mean Y. Which is it?"</practice>
    <practice name="Sharpen fuzzy language">When a term is vague or overloaded, propose a canonical term: "You're saying 'account': do you mean the Customer or the User? Those are different things."</practice>
    <practice name="Discuss concrete scenarios">Stress-test domain relationships with edge-case scenarios that force precision about boundaries between concepts.</practice>
    <practice name="Cross-reference with code">Check whether the code matches what the user says. Surface contradictions: "Your code cancels entire Orders, but you just said partial cancellation is possible. Which is right?"</practice>
    <practice name="Update CONTEXT.md inline">Update CONTEXT.md as soon as a term resolves instead of batching edits. Follow <ref href="./CONTEXT-FORMAT.md">CONTEXT-FORMAT.md</ref>. Keep CONTEXT.md strictly a glossary with zero implementation details, specs, or scratch notes.</practice>
    <practice name="Offer ADRs sparingly">
      <p>Offer an ADR only when all three criteria hold (format in <ref href="./ADR-FORMAT.md">ADR-FORMAT.md</ref>). Skip it if any criterion is missing:</p>
      <criterion n="1" name="Hard to reverse">Changing your mind later carries meaningful cost.</criterion>
      <criterion n="2" name="Surprising without context">A future reader will wonder why you built it this way.</criterion>
      <criterion n="3" name="Real trade-off">You chose between genuine alternatives for specific reasons.</criterion>
    </practice>
  </practices>
</skill>
