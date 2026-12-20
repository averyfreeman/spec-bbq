# Handling Reports

## Root

### Document

#### DONE_WITH_CONCERNS

The implementer finished but flagged doubts. Read the concerns first. Fix correctness or scope concerns before review. Note observations (such as "this file is getting large") and proceed to review.

#### NEEDS_CONTEXT

The implementer lacks required information. Provide the missing context and re-dispatch.

#### BLOCKED

- **if: Missing context:** Provide more context and re-dispatch with the same model.
- **if: Needs more reasoning:** Re-dispatch with a more capable model.
- **if: Task too large:** Split the task into smaller pieces.
- **if: Plan is wrong:** Rule on the correction, record it in the ledger, and re-dispatch with that ruling.
#### Rule: Rule

Never ignore an escalation or retry the same model unchanged. Change something when an implementer is stuck.
