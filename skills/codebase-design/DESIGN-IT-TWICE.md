# Design It Twice

## Root

### Document

#### Overview

Explore alternative interfaces for a deepening candidate with parallel sub-agents. Based on "Design It Twice" (Ousterhout): your first design is rarely the best. Uses

- **href: SKILL.md:** SKILL.md
vocabulary: module, interface, seam, adapter, leverage.

#### Process

##### 1.

Before spawning sub-agents, show the user the problem space for the chosen candidate:

- Constraints any new interface must satisfy.
- Dependencies and their categories from `DEEPENING.md`.
- A rough code sketch to ground the constraints, not a final proposal.
Proceed to step 2 immediately so the user reads while sub-agents run in parallel.

##### 2.

Spawn 3 or more sub-agents in parallel to produce radically different interfaces for the deepened module.

Give each sub-agent a separate technical brief (file paths, coupling details, dependency category from `DEEPENING.md`, what sits behind the seam) plus both `SKILL.md` and CONTEXT.md vocabulary. Assign each agent a distinct constraint:

- **n: 1:** Minimize the interface: aim for 1 to 3 entry points max and maximize leverage per entry point.
- **n: 2:** Maximize flexibility: support many use cases and extensions.
- **n: 3:** Optimize for the most common caller: make the default case trivial.
- **n: 4; optional: true:** Design around ports and adapters for cross-seam dependencies.
###### Outputs

- **n: 1:** Interface (types, methods, params, invariants, ordering, error modes).
- **n: 2:** Usage example showing how callers call it.
- **n: 3:** What the implementation hides behind the seam.
- **n: 4:** Dependency strategy and adapters per `DEEPENING.md`.
- **n: 5:** Trade-offs: where leverage is high and where it is thin.
##### 3.

Present each design sequentially so the user can absorb it, then compare them in prose on depth (leverage at the interface), locality (where change concentrates), and seam placement.

Recommend the strongest design and explain why. Propose a hybrid if parts combine well. Give a clear opinion instead of a neutral menu.
