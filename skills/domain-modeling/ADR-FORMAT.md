<document>
<section><title>ADR Format</title>
<p>ADRs live in <code>docs/adr/</code> and use sequential numbering: <code>0001-slug.md</code>, <code>0002-slug.md</code>, etc.</p>
<p>Create the <code>docs/adr/</code> directory lazily: only when the first ADR is needed.</p>
<section><title>Template</title>
<code lang="md"><![CDATA[# {Short title of the decision}

{1-3 sentences: what's the context, what did we decide, and why.}
]]></code><p>That's it. An ADR can be a single paragraph. The value is in recording <em>that</em> a decision was made and <em>why</em>, not in filling out sections.</p>
</section>
<section><title>Optional sections</title>
<p>Only include these when they add genuine value. Most ADRs won't need them.</p>
<list><item><strong>Status</strong> frontmatter (<code>proposed | accepted | deprecated | superseded by ADR-NNNN</code>): useful when decisions are revisited
</item>
<item><strong>Considered Options</strong>: only when the rejected alternatives are worth remembering
</item>
<item><strong>Consequences</strong>: only when non-obvious downstream effects need to be called out
</item>
</list>
</section>
<section><title>Numbering</title>
<p>Scan <code>docs/adr/</code> for the highest existing number and increment by one.</p>
</section>
<section><title>When to offer an ADR</title>
<p>All three of these must be true:</p>
<steps><item><strong>Hard to reverse</strong>: the cost of changing your mind later is meaningful
</item>
<item><strong>Surprising without context</strong>: a future reader will look at the code and wonder "why on earth did they do it this way?"
</item>
<item><strong>The result of a real trade-off</strong>: there were genuine alternatives and you picked one for specific reasons
</item>
</steps>
<p>If a decision is easy to reverse, skip it: you'll just reverse it. If it's not surprising, nobody will wonder why. If there was no real alternative, there's nothing to record beyond "we did the obvious thing."</p>
<section><title>What qualifies</title>
<list><item><strong>Architectural shape.</strong> "We're using a monorepo." "The write model is event-sourced, the read model is projected into Postgres."
</item>
<item><strong>Integration patterns between contexts.</strong> "Ordering and Billing communicate via domain events, not synchronous HTTP."
</item>
<item><strong>Technology choices that carry lock-in.</strong> Database, message bus, auth provider, deployment target. Not every library: just the ones that would take a quarter to swap out.
</item>
<item><strong>Boundary and scope decisions.</strong> "Customer data is owned by the Customer context; other contexts reference it by ID only." The explicit no-s are as valuable as the yes-s.
</item>
<item><strong>Deliberate deviations from the obvious path.</strong> "We're using manual SQL instead of an ORM because X." Anything where a reasonable reader would assume the opposite. These stop the next engineer from "fixing" something that was deliberate.
</item>
<item><strong>Constraints not visible in the code.</strong> "We can't use AWS because of compliance requirements." "Response times must be under 200ms because of the partner API contract."
</item>
<item><strong>Rejected alternatives when the rejection is non-obvious.</strong> If you considered GraphQL and picked REST for subtle reasons, record it; otherwise someone will suggest GraphQL again in six months.
</item>
</list>

</section>
</section>
</section>
</document>
