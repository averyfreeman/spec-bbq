<document id="batching" part-of="superpowers:subagent-driven-development">
  <when>The plan lists several small, independent edits of the same kind across files (same one-line fix, constant change, or field addition).</when>
  <do>Write one dispatch brief listing every file and change. Send the whole batch to one subagent and review its diff as one unit.</do>
  <avoid>Do not dispatch one subagent per task. Reserve one-dispatch-per-task for work needing its own judgment, tests, or review surface.</avoid>
</document>
