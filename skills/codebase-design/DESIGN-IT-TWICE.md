<document id="design-it-twice">
  <overview>Explore alternative interfaces for a deepening candidate with parallel sub-agents. Based on "Design It Twice" (Ousterhout): your first design is rarely the best. Uses <ref href="SKILL.md">SKILL.md</ref> vocabulary: module, interface, seam, adapter, leverage.</overview>

  <process>
    <step n="1" name="Frame problem space">
      <p>Before spawning sub-agents, show the user the problem space for the chosen candidate:</p>
      <item>Constraints any new interface must satisfy.</item>
      <item>Dependencies and their categories from <ref href="DEEPENING.md">DEEPENING.md</ref>.</item>
      <item>A rough code sketch to ground the constraints, not a final proposal.</item>
      <p>Proceed to step 2 immediately so the user reads while sub-agents run in parallel.</p>
    </step>

    <step n="2" name="Spawn sub-agents">
      <p>Spawn 3 or more sub-agents in parallel to produce radically different interfaces for the deepened module.</p>
      <p>Give each sub-agent a separate technical brief (file paths, coupling details, dependency category from <ref href="DEEPENING.md">DEEPENING.md</ref>, what sits behind the seam) plus both <ref href="SKILL.md">SKILL.md</ref> and CONTEXT.md vocabulary. Assign each agent a distinct constraint:</p>
      <agent n="1">Minimize the interface: aim for 1 to 3 entry points max and maximize leverage per entry point.</agent>
      <agent n="2">Maximize flexibility: support many use cases and extensions.</agent>
      <agent n="3">Optimize for the most common caller: make the default case trivial.</agent>
      <agent n="4" optional="true">Design around ports and adapters for cross-seam dependencies.</agent>
      <outputs>
        <item n="1">Interface (types, methods, params, invariants, ordering, error modes).</item>
        <item n="2">Usage example showing how callers call it.</item>
        <item n="3">What the implementation hides behind the seam.</item>
        <item n="4">Dependency strategy and adapters per <ref href="DEEPENING.md">DEEPENING.md</ref>.</item>
        <item n="5">Trade-offs: where leverage is high and where it is thin.</item>
      </outputs>
    </step>

    <step n="3" name="Present and compare">
      <p>Present each design sequentially so the user can absorb it, then compare them in prose on depth (leverage at the interface), locality (where change concentrates), and seam placement.</p>
      <p>Recommend the strongest design and explain why. Propose a hybrid if parts combine well. Give a clear opinion instead of a neutral menu.</p>
    </step>
  </process>
</document>
