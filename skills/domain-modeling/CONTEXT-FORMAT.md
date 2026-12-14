<document>
<section><title>CONTEXT.md Format</title>
<section><title>Structure</title>
<code lang="md"><![CDATA[# {Context Name}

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
]]></code></section>
<section><title>Rules</title>
<list><item><strong>Be opinionated.</strong> When multiple words exist for the same concept, pick the best one and list the others under <code>_Avoid_</code>.
</item>
<item><strong>Keep definitions tight.</strong> One or two sentences max. Define what it IS, not what it does.
</item>
<item><strong>Only include terms specific to this project's context.</strong> General programming concepts (timeouts, error types, utility patterns) don't belong even if the project uses them extensively. Before adding a term, ask: is this a concept unique to this context, or a general programming concept? Only the former belongs.
</item>
<item><strong>Group terms under subheadings</strong> when natural clusters emerge. If all terms belong to a single cohesive area, a flat list is fine.
</item>
</list>
</section>
<section><title>Single vs multi-context repos</title>
<p><strong>Single context (most repos):</strong> One <code>CONTEXT.md</code> at the repo root.</p>
<p><strong>Multiple contexts:</strong> A <code>CONTEXT-MAP.md</code> at the repo root lists the contexts, where they live, and how they relate to each other:</p>
<code lang="md"><![CDATA[# Context Map

## Contexts

- [Ordering](./src/ordering/CONTEXT.md): receives and tracks customer orders
- [Billing](./src/billing/CONTEXT.md): generates invoices and processes payments
- [Fulfillment](./src/fulfillment/CONTEXT.md): manages warehouse picking and shipping

## Relationships

- **Ordering → Fulfillment**: Ordering emits `OrderPlaced` events; Fulfillment consumes them to start picking
- **Fulfillment → Billing**: Fulfillment emits `ShipmentDispatched` events; Billing consumes them to generate invoices
- **Ordering ↔ Billing**: Shared types for `CustomerId` and `Money`
]]></code><p>The skill infers which structure applies:</p>
<list><item>If <code>CONTEXT-MAP.md</code> exists, read it to find contexts
</item>
<item>If only a root <code>CONTEXT.md</code> exists, single context
</item>
<item>If neither exists, create a root <code>CONTEXT.md</code> lazily when the first term is resolved
</item>
</list>
<p>When multiple contexts exist, infer which one the current topic relates to. If unclear, ask.</p>

</section>
</section>
</document>
