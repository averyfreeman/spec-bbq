---
name: ask-matt
description: Route to the right spec-bbq skill or run a slash-free pipeline shortcut (bbq discover, bbq ideate, bbq ship, bbq revise, bbq fix, bbq adopt, bbq extend, bbq deepen, bbq review) across 18 skills.
---

<skill name="ask-matt">
<overview>
<p>spec-bbq combines Spec Kit (formal specs and brownfield adoption), Git BBQ (Matt Pocock ADRs, deep modules, dual-axis reviews), and Superpowers (strict TDD, systematic debugging, worktrees, subagent execution) into a 6-phase lifecycle with 18 non-overlapping skills.</p>
</overview>
<shortcuts rule="When the user writes any bbq shortcut in plain text without slash commands, run the pipeline across turns. Pause only at human decision gates (design approval, spec approval, or merge/PR confirmation).">
<shortcut phrase="bbq discover" scenario="Backlog or roadmap audit">spec_kit_project_status -> brownfield-adoption (discover + feature-audit) -> improve-codebase-architecture -> prioritized 3-option roadmap via brainstorming</shortcut>
<shortcut phrase="bbq ideate &lt;idea&gt;" scenario="Brainstorm and stress-test a new idea">brainstorming (+ optional prototype spike) -> grilling -> domain-modeling (GLOSSARY.md + docs/adr/) -> spec-driven-development (specify)</shortcut>
<shortcut phrase="bbq ship &lt;idea&gt;" scenario="Undeveloped idea to published PR">brainstorming -> grilling -> spec-driven-development -> to-tickets (Mode A PLAN.md) -> using-git-worktrees -> subagent-driven-development (or executing-plans) + test-driven-development -> verification-before-completion -> code-review -> finishing-a-development-branch</shortcut>
<shortcut phrase="bbq revise" scenario="Multi-focus codebase diagnostic router">spec_kit_project_status -> brownfield-adoption (discover) -> improve-codebase-architecture -> code-review -> routes into bbq fix, bbq adopt, bbq extend, or bbq deepen</shortcut>
<shortcut phrase="bbq fix &lt;symptom&gt;" scenario="Bugfixing and functional quality">systematic-debugging (+ find-polluter.sh if test pollution) -> test-driven-development (failing regression test -> minimal fix) -> verification-before-completion -> code-review</shortcut>
<shortcut phrase="bbq adopt [feature]" scenario="Feature completeness and spec migration">brownfield-adoption (discover -> constitution -> validate -> feature-audit -> migrate-feature) -> to-tickets -> executing-plans / subagent-driven-development -> verification-before-completion</shortcut>
<shortcut phrase="bbq extend &lt;feature&gt;" scenario="Add new features to existing codebase">spec_kit_project_status -> domain-modeling -> spec-driven-development -> to-tickets -> using-git-worktrees -> subagent-driven-development -> code-review -> finishing-a-development-branch</shortcut>
<shortcut phrase="bbq deepen [scope]" scenario="Architectural deepening">improve-codebase-architecture (HTML report) -> codebase-design -> domain-modeling (ADR) -> to-tickets -> using-git-worktrees -> test-driven-development (boundary tests at seam) -> verification-before-completion</shortcut>
<shortcut phrase="bbq review [base]" scenario="Verify, dual-axis review, and finish branch">verification-before-completion -> review-package -> code-review (Standards + Spec subagents) -> finishing-a-development-branch</shortcut>
</shortcuts>
<lifecycle title="6-phase lifecycle: discovery to ship">
<phase n="1" name="Discovery and orientation">
<use skill="brownfield-adoption" when="Existing or legacy codebase">Uses the read-only spec-bbq Go MCP server (spec_kit_project_status, spec_kit_check_environment, spec_kit_workflow_source) to scan the repo, extract conventions, and bootstrap .specify/ without editing app code.</use>
<use skill="domain-modeling" when="Vocabulary and ADRs">Builds GLOSSARY.md (CONTEXT.md) and records hard-to-reverse decisions in docs/adr/.</use>
<use skill="codebase-design" when="Module boundaries and seams">Applies John Ousterhout's deep-module vocabulary (depth, seam, adapter, information hiding). Pair with improve-codebase-architecture to find deepening opportunities and generate a visual HTML report.</use>
</phase>
<phase n="2" name="Ideation and stress-testing">
<use skill="brainstorming" when="Design exploration">Explores options and wireframes before coding, with optional visual companion server scripts/start-server.sh.</use>
<use skill="prototype" when="Runnable spikes">Builds a throwaway spike on prototype/&lt;name&gt; for state-model or UI questions.</use>
<use skill="grilling" when="Design interview">Maps the design tree in rounds, resolves every frontier, and records ADRs and glossary terms.</use>
</phase>
<phase n="3" name="Formal specification and task slicing">
<use skill="spec-driven-development" when="Formal specs">Initializes or updates .specify/ constitutions, specs/, and plans with user approval gates.</use>
<use skill="to-tickets" when="Tracer-bullet slicing">Splits specs into task-indexed PLAN.md (### Task N: blocks for task-brief and task-start) or dependency-aware tickets.</use>
</phase>
<phase n="4" name="Isolated TDD implementation and debugging">
<use skill="using-git-worktrees" when="Workspace isolation">Creates or verifies an isolated Git worktree (.worktrees/) before editing code.</use>
<use skill="subagent-driven-development" when="Parallel fresh context per task">Runs tasks via scripts/task-brief, scripts/review-package, and scripts/sdd-workspace writing to .bbq/sdd/.</use>
<use skill="executing-plans" when="Inline single-session execution">Runs tasks inline via scripts/task-start and scripts/task-done.</use>
<use skill="test-driven-development" when="Strict red-green-refactor">Writes a failing test first, watches it fail for the right reason, writes minimal code to pass, and refactors.</use>
<use skill="systematic-debugging" when="Bugs or test pollution">Traces root causes across 4 phases, uses find-polluter.sh for test-pollution bisection, and adds a regression test before fixing.</use>
</phase>
<phase n="5" name="Verification and dual-axis code review">
<use skill="verification-before-completion" when="Mandatory quality gate">Runs full verification commands fresh and cites output before claiming completion.</use>
<use skill="code-review" when="Parallel dual-axis review">Spawns Standards (+ Fowler smell baseline) and Spec sub-agents against review-package, and evaluates review feedback rigorously.</use>
</phase>
<phase n="6" name="Integration and delivery">
<use skill="finishing-a-development-branch" when="Merge, PR, and cleanup">Verifies full tests, offers local merge, structured evidence PR (Summary, Evidence, Merge Danger), or keep as-is, and cleans up .worktrees/.</use>
</phase>
</lifecycle>
<routing title="Quick routing (18 skills)">
<route situation="Choose a skill or run bbq &lt;shortcut&gt;" skill="ask-matt"/>
<route situation="Understand or adopt specs in an existing repo" skill="brownfield-adoption"/>
<route situation="Create or update formal .specify/ specs" skill="spec-driven-development"/>
<route situation="Clarify domain terms, GLOSSARY.md, or write an ADR" skill="domain-modeling"/>
<route situation="Design deep module interfaces and test seams" skill="codebase-design"/>
<route situation="Find shallow modules and generate an HTML deepening report" skill="improve-codebase-architecture"/>
<route situation="Explore a rough idea or wireframe UI options" skill="brainstorming"/>
<route situation="Build a throwaway spike for a state or UI idea" skill="prototype"/>
<route situation="Stress-test a plan or design via interview" skill="grilling"/>
<route situation="Break a spec into PLAN.md tasks or tickets" skill="to-tickets"/>
<route situation="Set up an isolated Git worktree before coding" skill="using-git-worktrees"/>
<route situation="Implement a feature or behavior test-first" skill="test-driven-development"/>
<route situation="Diagnose a bug, test failure, or flaky test polluter" skill="systematic-debugging"/>
<route situation="Execute a plan with fresh subagents per task" skill="subagent-driven-development"/>
<route situation="Execute a plan inline in this session" skill="executing-plans"/>
<route situation="Verify work before claiming success" skill="verification-before-completion"/>
<route situation="Review a branch/PR (Standards + Spec) or handle feedback" skill="code-review"/>
<route situation="Merge branch, open a structured PR, and clean up worktree" skill="finishing-a-development-branch"/>
</routing>
<harness-mappings>
<mapping harness="Antigravity CLI (agy)" path="../../references/harness-mappings/antigravity-tools.md"/>
<mapping harness="OpenAI Codex CLI (codex)" path="../../references/harness-mappings/codex-tools.md"/>
<mapping harness="Claude Code" path="../../references/harness-mappings/claude-code-tools.md"/>
</harness-mappings>
</skill>
