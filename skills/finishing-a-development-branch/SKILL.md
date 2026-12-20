---
name: finishing-a-development-branch
description: Complete and integrate a finished branch after tests pass. Verifies tests, detects workspace state, presents integration options, and cleans up.
---

# Finishing A Development Branch

## Overview

### Rule: Principle

Verify tests, detect environment, present options, execute choice, clean up. Worktree cleanup applies only when this flow created a linked worktree. A normal checkout completes without worktree operations.

I'm using the finishing-a-development-branch skill to complete this work.

## 1. Verify tests

Run the full test suite (npm test, cargo test, pytest, or go test ./...).

### On

Report failures and stop. Show the menu only after tests pass:

```
Tests failing (<N> failures). Must fix before completing:

[Show failures]
```

- **when: pass:** Continue to Step 2.
## 2. Detect environment

```bash
GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
# Capture now before Step 5 changes directory; Step 6 needs this path
WORKTREE_PATH=$(git rev-parse --show-toplevel)
```

- when: GIT_DIR == GIT_COMMON (normal repo); menu: 3 options; cleanup: None
- when: GIT_DIR != GIT_COMMON, named branch; menu: 3 options; cleanup: Provenance-based (Step 6)
- when: GIT_DIR != GIT_COMMON, detached HEAD; menu: 2 options (no merge); cleanup: Externally managed, leave in place
## 3. Determine base branch

Find the branch this work forked from (plan, conversation, or upstream). If unknown, ask: "This branch split from <your best guess> - is that correct?" Confirm before merging.

## 4. Present options

### Menu

```
Implementation complete. What would you like to do?

1. Merge back to <base-branch> locally
2. Push and create a Pull Request
3. Keep the branch as-is (I'll handle it later)

Which option?
```

### Menu

```
Implementation complete. You're on a detached HEAD (externally managed workspace).

1. Push as new branch and create a Pull Request
2. Keep as-is (I'll handle it later)

Which option?
```

### Rule: Rule

Present the matching menu verbatim and wait. Discard work only if your human partner explicitly asks.

## 5. Execute choice

- **n: 1; name: Merge locally:** MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel) cd "$MAIN_ROOT" # Merge and verify before removing anything git checkout <base-branch> git pull git merge <feature-branch> <test command> If merged tests fail, stop and keep the worktree and branch while investigating. Nothing was pushed, so the merge is recoverable. Once green, run Step 6 cleanup, then delete the branch: git branch -d <feature-branch>
- **n: 2; name: Push and create PR:** git push -u origin <feature-branch> # Detached HEAD: git push origin HEAD:refs/heads/<new-branch> Create a PR/MR against <base-branch> via the forge CLI or printed URL. Use the repo PR template or this evidence template: ## Summary <concise diagram, call-tree, file-layout diff, or pseudocode> ## Evidence - **Before:** <failing test output / baseline behavior> - **After:** <passing test output / verified command proof> ## Merge Danger - **Door:** <one-way or two-way> - **Blast Radius:** <low / medium / high - affected modules> Report the PR URL and keep the worktree for PR feedback.
- **n: 3; name: Keep as-is:** Report: "Keeping branch <name>. Worktree preserved at <path>."
- **Discard (explicit request only):** Require exact typed confirmation first: This will permanently delete: - Branch <name> - All commits: <commit-list> - Worktree at <path> Type 'discard' to confirm. After receiving "discard", move to main repo root, run Step 6 cleanup, and force-delete the branch: MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel) cd "$MAIN_ROOT" # Run Step 6 cleanup, then: git branch -D <feature-branch>
## 6. Cleanup workspace

Runs for Option 1 and confirmed discards only (Options 2 and 3 keep the worktree). Uses Step 2 GIT_DIR, GIT_COMMON, and WORKTREE_PATH from main repo root.

- **when: GIT_DIR == GIT_COMMON:** Normal repo, nothing to remove.
### On

Remove the worktree:

```bash
git worktree remove "$WORKTREE_PATH"
git worktree prune
```

#### On

Never use --force on your own. List uncommitted files and ask:

```bash
git -C "$WORKTREE_PATH" status --porcelain -uall
```

```
Worktree removal refused - these files were never committed:

<file list>

1. Commit them to <branch> before cleanup
2. Move them into <main repo root>
3. Delete them (unrecoverable)

Which?
```

Execute the choice, then remove the worktree.

- **when: otherwise:** Host owns this workspace. Leave it in place, or use a platform workspace-exit tool if provided.
## Quick Ref

- opt: 1. Merge locally; merge: yes; push: no; keep-wt: no; del-branch: yes
- opt: 2. Create PR; merge: no; push: yes; keep-wt: yes; del-branch: no
- opt: 3. Keep as-is; merge: no; push: no; keep-wt: yes; del-branch: no
- opt: Discard (explicit only); merge: no; push: no; keep-wt: no; del-branch: yes (force)
## Rationalizations

| Excuse | Reality |
| :--- | :--- |
| Tests passed earlier | Run the suite on the exact tree you are integrating. |
| They obviously want a merge | Integration is your partner's call. Show the menu and wait. |
| Offer discard proactively | Show the menu verbatim. Discard only on explicit request. |
| 'Get rid of it' confirms discard | Only the typed word 'discard' authorizes deletion. |
| PR is up, remove worktree | Keep the worktree for PR feedback until merge. |
| Clean other stale worktrees | Clean only .worktrees/ or worktrees/. Host owns the rest. |
| Removal refused, use --force | Refusal protects unique uncommitted files. Show files and ask. |
| Merged test failure is flaky | Stop on merged failures. Keep branch and worktree to investigate. |
| Base branch is obviously main | Confirm the fork point. Wrong-base merges are costly. |
| Push rejected, force-push | Remote moved. Investigate and force-push only if asked. |
