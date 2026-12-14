<document id="preflight" part-of="superpowers:subagent-driven-development">
  <when>Run once before dispatching Task 1.</when>
  <scan>
    <check>Tasks that contradict each other or the plan's Global Constraints.</check>
    <check>Plan requirements that the review rubric treats as defects (such as a test that asserts nothing or verbatim logic duplication).</check>
  </scan>
  <output>Write a table to the ledger, not a bare verdict. Add one row for every pair of tasks sharing a file or interface: name both tasks, compare what one produces against what the other consumes, and note findings. Add one row for every task: verify specified tests match specified code and created files match later edits. Writing "The scan is clean" without these rows does not count.</output>
  <rulings>Rule on every conflict before execution starts. Weigh each finding against the plan text with the spec as binding authority and the plan as its argument. Record each ruling beside its row in the ledger, then dispatch Task 1. If the scan is clean, proceed without comment. The review loop catches conflicts that appear during implementation.</rulings>
</document>
