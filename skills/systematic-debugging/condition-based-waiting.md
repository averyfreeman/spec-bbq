<document>
<section><title>Condition-Based Waiting</title>
<section><title>Overview</title>
<p>Flaky tests often guess at timing with arbitrary delays. This creates race conditions where tests pass on fast machines but fail under load or in CI.</p>
<p><strong>Core principle:</strong> Wait for the actual condition you care about, not a guess about how long it takes.</p>
</section>
<section><title>When to use</title>
<code lang="dot"><![CDATA[digraph when_to_use {
    "Test uses setTimeout/sleep?" [shape=diamond];
    "Testing timing behavior?" [shape=diamond];
    "Document WHY timeout needed" [shape=box];
    "Use condition-based waiting" [shape=box];

    "Test uses setTimeout/sleep?" -> "Testing timing behavior?" [label="yes"];
    "Testing timing behavior?" -> "Document WHY timeout needed" [label="yes"];
    "Testing timing behavior?" -> "Use condition-based waiting" [label="no"];
}
]]></code><p><strong>Use when:</strong></p>
<list><item>Tests have arbitrary delays (<code>setTimeout</code>, <code>sleep</code>, <code>time.sleep()</code>)
</item>
<item>Tests are flaky (pass sometimes, fail under load)
</item>
<item>Tests timeout when run in parallel
</item>
<item>Waiting for async operations to complete
</item>
</list>
<p><strong>Don't use when:</strong></p>
<list><item>Testing actual timing behavior (debounce, throttle intervals)
</item>
<item>Always document WHY if using arbitrary timeout
</item>
</list>
</section>
<section><title>Core Pattern</title>
<code lang="typescript"><![CDATA[// ❌ BEFORE: Guessing at timing
await new Promise(r => setTimeout(r, 50));
const result = getResult();
expect(result).toBeDefined();

// ✅ AFTER: Waiting for condition
await waitFor(() => getResult() !== undefined);
const result = getResult();
expect(result).toBeDefined();
]]></code></section>
<section><title>Quick Patterns</title>
<table><thead><tr><th>Scenario</th>
<th>Pattern</th>
</tr>
</thead>
<tbody><tr><td>Wait for event</td>
<td><code>waitFor(() =&gt; events.find(e =&gt; e.type === 'DONE'))</code></td>
</tr>
<tr><td>Wait for state</td>
<td><code>waitFor(() =&gt; machine.state === 'ready')</code></td>
</tr>
<tr><td>Wait for count</td>
<td><code>waitFor(() =&gt; items.length &gt;= 5)</code></td>
</tr>
<tr><td>Wait for file</td>
<td><code>waitFor(() =&gt; fs.existsSync(path))</code></td>
</tr>
<tr><td>Complex condition</td>
<td><code>waitFor(() =&gt; obj.ready &amp;&amp; obj.value &gt; 10)</code></td>
</tr>
</tbody>
</table>
</section>
<section><title>Implementation</title>
<p>Generic polling function:</p>
<code lang="typescript"><![CDATA[async function waitFor<T>(
  condition: () => T | undefined | null | false,
  description: string,
  timeoutMs = 5000
): Promise<T> {
  const startTime = Date.now();

  while (true) {
    const result = condition();
    if (result) return result;

    if (Date.now() - startTime > timeoutMs) {
      throw new Error(`Timeout waiting for ${description} after ${timeoutMs}ms`);
    }

    await new Promise(r => setTimeout(r, 10)); // Poll every 10ms
  }
}
]]></code><p>See <code>condition-based-waiting-example.ts</code> in this directory for complete implementation with domain-specific helpers (<code>waitForEvent</code>, <code>waitForEventCount</code>, <code>waitForEventMatch</code>) from actual debugging session.</p>
</section>
<section><title>Common Mistakes</title>
<p><strong>❌ Polling too fast:</strong> <code>setTimeout(check, 1)</code> - wastes CPU
<strong>✅ Fix:</strong> Poll every 10ms</p>
<p><strong>❌ No timeout:</strong> Loop forever if condition never met
<strong>✅ Fix:</strong> Always include timeout with clear error</p>
<p><strong>❌ Stale data:</strong> Cache state before loop
<strong>✅ Fix:</strong> Call getter inside loop for fresh data</p>
</section>
<section><title>When Arbitrary Timeout IS Correct</title>
<code lang="typescript"><![CDATA[// Tool ticks every 100ms - need 2 ticks to verify partial output
await waitForEvent(manager, 'TOOL_STARTED'); // First: wait for condition
await new Promise(r => setTimeout(r, 200));   // Then: wait for timed behavior
// 200ms = 2 ticks at 100ms intervals - documented and justified
]]></code><p><strong>Requirements:</strong></p>
<steps><item>First wait for triggering condition
</item>
<item>Based on known timing (not guessing)
</item>
<item>Comment explaining WHY
</item>
</steps>
</section>
<section><title>Real-World Impact</title>
<p>From debugging session (2025-10-03):</p>
<list><item>Fixed 15 flaky tests across 3 files
</item>
<item>Pass rate: 60% → 100%
</item>
<item>Execution time: 40% faster
</item>
<item>No more race conditions
</item>
</list>

</section>
</section>
</document>
