# Adr Format

## Root

### Document

#### Overview

Store ADRs in docs/adr/ using sequential numbering (0001-slug.md, 0002-slug.md). Create docs/adr/ lazily when the first ADR is needed. To number a new ADR, scan docs/adr/ for the highest number and add one.

```
# {Short title of the decision}

{1-3 sentences: what's the context, what did we decide, and why.}
```

#### Optional Sections

##### Status

Frontmatter (proposed | accepted | deprecated | superseded by ADR-NNNN) for decisions that get revisited.

##### Considered Options

Only when rejected alternatives are worth remembering.

##### Consequences

Only when non-obvious downstream effects need calling out.

#### Criteria

- **n: 1; name: Hard to reverse:** Changing your mind later carries meaningful cost.
- **n: 2; name: Surprising without context:** A future reader will look at the code and wonder why you did it this way.
- **n: 3; name: Real trade-off:** You picked one of several genuine alternatives for specific reasons.
#### Qualifies

- **Architectural shape:** "We're using a monorepo." "The write model is event-sourced, the read model is projected into Postgres."
- **Context integration:** "Ordering and Billing communicate via domain events, not synchronous HTTP."
- **Lock-in technology:** Database, message bus, auth provider, or deployment target that would take a quarter to swap out.
- **Boundary and scope:** "Customer data is owned by the Customer context. Other contexts reference it by ID only." Explicit nos matter as much as yeses.
- **Deliberate deviations:** "We're using manual SQL instead of an ORM because X." Stops the next engineer from "fixing" an intentional choice.
- **Invisible constraints:** "We can't use AWS because of compliance requirements." "Response times must stay under 200ms per the partner API contract."
- **Non-obvious rejections:** If you chose REST over GraphQL for subtle reasons, record why so no one proposes GraphQL again in six months.
