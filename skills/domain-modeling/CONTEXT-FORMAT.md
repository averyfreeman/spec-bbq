# Context Format

## Root

### Document

```
# {Context Name}

{One or two sentence description of what this context is and why it exists.}

## Language

**Order**:
{A one or two sentence description of the term}
_Avoid_: Purchase, transaction

**Invoice**:
A request for payment sent to a customer after delivery.
_Avoid_: Bill, payment request

**Customer**:
A person or organization that places orders.
_Avoid_: Client, buyer, account
```

#### Rules

##### Rule: Be opinionated

When several words fit one concept, pick the best one and list the rest under _Avoid_.

##### Rule: Keep definitions tight

One or two sentences max. Define what the term IS, not what it does.

##### Rule: Context-specific terms only

Exclude general programming concepts (timeouts, error types, utility patterns), even if heavily used. Include only concepts unique to this context.

##### Rule: Group when helpful

Use subheadings for natural clusters, or a flat list for one cohesive area.

#### Layouts

##### single-context

One CONTEXT.md at repo root.

##### multi-context

Root CONTEXT-MAP.md lists contexts, paths, and relationships:

```
# Context Map

## Contexts

- [Ordering](./src/ordering/CONTEXT.md): receives and tracks customer orders
- [Billing](./src/billing/CONTEXT.md): generates invoices and processes payments
- [Fulfillment](./src/fulfillment/CONTEXT.md): manages warehouse picking and shipping

## Relationships

- **Ordering → Fulfillment**: Ordering emits `OrderPlaced` events; Fulfillment consumes them to start picking
- **Fulfillment → Billing**: Fulfillment emits `ShipmentDispatched` events; Billing consumes them to generate invoices
- **Ordering ↔ Billing**: Shared types for `CustomerId` and `Money`
```

- **if: CONTEXT-MAP.md exists:** Read it to locate contexts. Infer which fits the topic, or ask.
- **if: Only root CONTEXT.md exists:** Single context.
- **if: Neither exists:** Create root CONTEXT.md lazily on the first resolved term.
