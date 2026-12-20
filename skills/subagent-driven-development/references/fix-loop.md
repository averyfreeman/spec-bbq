# Fix Loop

## Root

### Document

Task review reported spec ❌, a Critical or Important finding, or a ⚠️ item you confirmed as a real gap.

#### Pre Loop

- ``: Record Minor findings in the ledger as "Task <N>: minor (deferred): <one-liner>". Point the final whole-branch review at this list to triage what must be fixed before merge. Minor findings never enter the fix loop.
- ``: If a finding is labeled plan-mandated or conflicts with the plan text, rule on it yourself. Weigh the finding against the plan text with the spec as binding authority. Record the ruling in the ledger before acting. Never dismiss a finding just because the plan mandates it, and never dispatch a fix that contradicts the plan without a recorded ruling.
#### Loop

All other findings enter the loop. One round is one fix dispatch plus one scoped re-review. Never fix findings yourself in the controller session because controller fixes pollute your context and skip review.

##### Rounds

Send the open findings verbatim to the original implementer. Its context holds the task, code, and prior choices. If your harness cannot message a live subagent, dispatch a fresh implementer with the brief path, the report-file path, and the findings. The report file preserves memory in both cases.

##### Rounds

Choose a higher-tier model per SKILL.md Model Selection. Pass the brief path, report-file path, open findings, and this framing: "A prior implementer attempted this task [N] times. You own it now. Read the report file for what was tried." A loop surviving three resumes usually means the first implementer cannot see its own bug.

##### Every Round

Name the covering test files in the fix message so a one-line fix does not run the whole suite. The implementer fixes the issues, re-runs the covering tests, appends a fix report to the same report file, and returns the short contract. Confirm the fix report includes covering tests, the command run, and its output before dispatching the re-review.

##### Re Review

bash scripts/review-package PLAN_FILE FIX_BASE HEAD

Run the command by its absolute path from your active working tree, with FIX_BASE set to the head the previous review saw. Dispatch ../re-review-prompt.md with the findings list, brief path, report file, and printed diff path. The re-reviewer verdicts each finding ADDRESSED or NOT ADDRESSED and checks only the fix diff for new breakage. New Critical or Important breakage joins the open findings list. Record out-of-scope observations in the ledger as deferred minors. They never extend the loop.

Task <N>: fix round <R>/5 (<X> addressed, <Y> open: <finding one-liners>, commits <a7>..<b7>)

#### Breaker

If round 5 still leaves findings open, stop dispatching and adjudicate each open finding yourself. You hold the plan and cross-task context the reviewer lacks:

- **Reviewer wrong or point contestable:** Park it as "Task <N>: parked: <finding>. Ruling: <why the code stands>". The final review sees both sides.
- **Real, not load-bearing:** Park it the same way with a ruling stating it is real and deferred.
- **Real and load-bearing:** If a later task builds on it or it reveals a plan defect, rule on the smallest change that unblocks dependent work. Record "Task <N>: Ruling: <finding>. <what you decided and why>" and carry it into the next task's dispatch. Stop only when the defect leaves every path forward a guess.
##### Rule: Rule

Adjudicate only at the round-5 cap. Earlier adjudication is pre-judging. Record every adjudication in the ledger. Never discard a finding silently.
