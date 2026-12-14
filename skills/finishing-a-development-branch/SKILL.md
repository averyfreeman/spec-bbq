---
name: finishing-a-development-branch
description: Complete and integrate a finished branch after tests pass. Verifies tests, detects workspace state, presents integration options, and cleans up.
---

<skill name="finishing-a-development-branch">
<overview>
<principle>Verify tests, detect environment, present options, execute choice, clean up.</principle>
<announce>I'm using the finishing-a-development-branch skill to complete this work.</announce>
</overview>

<step n="1" title="Verify tests">
<note>Run the full test suite (npm test, cargo test, pytest, or go test ./...).</note>
<on when="fail">Report failures and stop. Show the menu only after tests pass:
<template><![CDATA[Tests failing (<N> failures). Must fix before completing:

[Show failures]
]]></template>
</on>
<on when="pass">Continue to Step 2.</on>
</step>

<step n="2" title="Detect environment">
<cmd lang="bash"><![CDATA[GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
# Capture now before Step 5 changes directory; Step 6 needs this path
WORKTREE_PATH=$(git rev-parse --show-toplevel)
]]></cmd>
<state when="GIT_DIR == GIT_COMMON (normal repo)" menu="3 options" cleanup="None"/>
<state when="GIT_DIR != GIT_COMMON, named branch" menu="3 options" cleanup="Provenance-based (Step 6)"/>
<state when="GIT_DIR != GIT_COMMON, detached HEAD" menu="2 options (no merge)" cleanup="Externally managed, leave in place"/>
</step>

<step n="3" title="Determine base branch">Find the branch this work forked from (plan, conversation, or upstream). If unknown, ask: "This branch split from &lt;your best guess&gt; - is that correct?" Confirm before merging.</step>

<step n="4" title="Present options">
<menu for="Normal repo and named-branch worktree"><template><![CDATA[Implementation complete. What would you like to do?

1. Merge back to <base-branch> locally
2. Push and create a Pull Request
3. Keep the branch as-is (I'll handle it later)

Which option?
]]></template></menu>
<menu for="Detached HEAD"><template><![CDATA[Implementation complete. You're on a detached HEAD (externally managed workspace).

1. Push as new branch and create a Pull Request
2. Keep as-is (I'll handle it later)

Which option?
]]></template></menu>
<rule>Present the matching menu verbatim and wait. Discard work only if your human partner explicitly asks.</rule>
</step>

<step n="5" title="Execute choice">
<opt n="1" name="Merge locally">
<cmd lang="bash"><![CDATA[MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel)
cd "$MAIN_ROOT"

# Merge and verify before removing anything
git checkout <base-branch>
git pull
git merge <feature-branch>
<test command>
]]></cmd>
<note>If merged tests fail, stop and keep the worktree and branch while investigating. Nothing was pushed, so the merge is recoverable. Once green, run Step 6 cleanup, then delete the branch:</note>
<cmd lang="bash"><![CDATA[git branch -d <feature-branch>
]]></cmd>
</opt>

<opt n="2" name="Push and create PR">
<cmd lang="bash"><![CDATA[git push -u origin <feature-branch>
# Detached HEAD: git push origin HEAD:refs/heads/<new-branch>
]]></cmd>
<note>Create a PR/MR against &lt;base-branch&gt; via the forge CLI or printed URL. Use the repo PR template or this evidence template:</note>
<template lang="markdown"><![CDATA[## Summary

<concise diagram, call-tree, file-layout diff, or pseudocode>

## Evidence

- **Before:** <failing test output / baseline behavior>
- **After:** <passing test output / verified command proof>

## Merge Danger

- **Door:** <one-way or two-way>
- **Blast Radius:** <low / medium / high - affected modules>
]]></template>
<note>Report the PR URL and keep the worktree for PR feedback.</note>
</opt>

<opt n="3" name="Keep as-is">Report: "Keeping branch &lt;name&gt;. Worktree preserved at &lt;path&gt;."</opt>

<opt name="Discard (explicit request only)">
<note>Require exact typed confirmation first:</note>
<template><![CDATA[This will permanently delete:
- Branch <name>
- All commits: <commit-list>
- Worktree at <path>

Type 'discard' to confirm.
]]></template>
<note>After receiving "discard", move to main repo root, run Step 6 cleanup, and force-delete the branch:</note>
<cmd lang="bash"><![CDATA[MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel)
cd "$MAIN_ROOT"
# Run Step 6 cleanup, then:
git branch -D <feature-branch>
]]></cmd>
</opt>
</step>

<step n="6" title="Cleanup workspace">
<note>Runs for Option 1 and confirmed discards only (Options 2 and 3 keep the worktree). Uses Step 2 GIT_DIR, GIT_COMMON, and WORKTREE_PATH from main repo root.</note>
<on when="GIT_DIR == GIT_COMMON">Normal repo, nothing to remove.</on>
<on when="WORKTREE_PATH is under .worktrees/ or worktrees/">Remove the worktree:
<cmd lang="bash"><![CDATA[git worktree remove "$WORKTREE_PATH"
git worktree prune
]]></cmd>
<on when="removal refused (modified or untracked files)">Never use --force on your own. List uncommitted files and ask:
<cmd lang="bash"><![CDATA[git -C "$WORKTREE_PATH" status --porcelain -uall
]]></cmd>
<template><![CDATA[Worktree removal refused - these files were never committed:

<file list>

1. Commit them to <branch> before cleanup
2. Move them into <main repo root>
3. Delete them (unrecoverable)

Which?
]]></template>
<note>Execute the choice, then remove the worktree.</note>
</on>
</on>
<on when="otherwise">Host owns this workspace. Leave it in place, or use a platform workspace-exit tool if provided.</on>
</step>

<quick-ref>
<entry opt="1. Merge locally" merge="yes" push="no" keep-wt="no" del-branch="yes"/>
<entry opt="2. Create PR" merge="no" push="yes" keep-wt="yes" del-branch="no"/>
<entry opt="3. Keep as-is" merge="no" push="no" keep-wt="yes" del-branch="no"/>
<entry opt="Discard (explicit only)" merge="no" push="no" keep-wt="no" del-branch="yes (force)"/>
</quick-ref>

<rationalizations>
<case excuse="Tests passed earlier" reality="Run the suite on the exact tree you are integrating."/>
<case excuse="They obviously want a merge" reality="Integration is your partner's call. Show the menu and wait."/>
<case excuse="Offer discard proactively" reality="Show the menu verbatim. Discard only on explicit request."/>
<case excuse="'Get rid of it' confirms discard" reality="Only the typed word 'discard' authorizes deletion."/>
<case excuse="PR is up, remove worktree" reality="Keep the worktree for PR feedback until merge."/>
<case excuse="Clean other stale worktrees" reality="Clean only .worktrees/ or worktrees/. Host owns the rest."/>
<case excuse="Removal refused, use --force" reality="Refusal protects unique uncommitted files. Show files and ask."/>
<case excuse="Merged test failure is flaky" reality="Stop on merged failures. Keep branch and worktree to investigate."/>
<case excuse="Base branch is obviously main" reality="Confirm the fork point. Wrong-base merges are costly."/>
<case excuse="Push rejected, force-push" reality="Remote moved. Investigate and force-push only if asked."/>
</rationalizations>
</skill>
