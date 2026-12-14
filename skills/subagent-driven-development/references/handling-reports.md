<document id="handling-reports" part-of="superpowers:subagent-driven-development">
  <status name="DONE_WITH_CONCERNS">The implementer finished but flagged doubts. Read the concerns first. Fix correctness or scope concerns before review. Note observations (such as "this file is getting large") and proceed to review.</status>
  <status name="NEEDS_CONTEXT">The implementer lacks required information. Provide the missing context and re-dispatch.</status>
  <status name="BLOCKED">
    <action if="Missing context">Provide more context and re-dispatch with the same model.</action>
    <action if="Needs more reasoning">Re-dispatch with a more capable model.</action>
    <action if="Task too large">Split the task into smaller pieces.</action>
    <action if="Plan is wrong">Rule on the correction, record it in the ledger, and re-dispatch with that ruling.</action>
  </status>
  <rule>Never ignore an escalation or retry the same model unchanged. Change something when an implementer is stuck.</rule>
</document>
