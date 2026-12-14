<document id="adr-format">
  <overview>Store ADRs in docs/adr/ using sequential numbering (0001-slug.md, 0002-slug.md). Create docs/adr/ lazily when the first ADR is needed. To number a new ADR, scan docs/adr/ for the highest number and add one.</overview>

  <template lang="md" note="An ADR can be one paragraph recording what you decided and why."><![CDATA[# {Short title of the decision}

{1-3 sentences: what's the context, what did we decide, and why.}]]></template>

  <optional-sections note="Include only when they add real value. Most ADRs need none.">
    <section name="Status">Frontmatter (proposed | accepted | deprecated | superseded by ADR-NNNN) for decisions that get revisited.</section>
    <section name="Considered Options">Only when rejected alternatives are worth remembering.</section>
    <section name="Consequences">Only when non-obvious downstream effects need calling out.</section>
  </optional-sections>

  <criteria rule="Offer an ADR only when all three hold. Skip easy-to-reverse, obvious, or single-option decisions.">
    <criterion n="1" name="Hard to reverse">Changing your mind later carries meaningful cost.</criterion>
    <criterion n="2" name="Surprising without context">A future reader will look at the code and wonder why you did it this way.</criterion>
    <criterion n="3" name="Real trade-off">You picked one of several genuine alternatives for specific reasons.</criterion>
  </criteria>

  <qualifies>
    <item name="Architectural shape">"We're using a monorepo." "The write model is event-sourced, the read model is projected into Postgres."</item>
    <item name="Context integration">"Ordering and Billing communicate via domain events, not synchronous HTTP."</item>
    <item name="Lock-in technology">Database, message bus, auth provider, or deployment target that would take a quarter to swap out.</item>
    <item name="Boundary and scope">"Customer data is owned by the Customer context. Other contexts reference it by ID only." Explicit nos matter as much as yeses.</item>
    <item name="Deliberate deviations">"We're using manual SQL instead of an ORM because X." Stops the next engineer from "fixing" an intentional choice.</item>
    <item name="Invisible constraints">"We can't use AWS because of compliance requirements." "Response times must stay under 200ms per the partner API contract."</item>
    <item name="Non-obvious rejections">If you chose REST over GraphQL for subtle reasons, record why so no one proposes GraphQL again in six months.</item>
  </qualifies>
</document>
