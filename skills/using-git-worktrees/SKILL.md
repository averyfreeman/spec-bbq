---
name: using-git-worktrees
description: Create or inspect a linked worktree only when the user asks for branch plus PR isolation or parallel work. The default is the current checkout.
---

# Using Git Worktrees

Use this skill only on explicit request. Do not create a worktree for normal plan execution or commits to main. Create a worktree only when the user asks for branch plus PR isolation or parallel work.

## Overview

### Rule: Principle

Detect existing isolation first. Use native worktree tools next. Fall back to manual git worktrees only when no native tool exists. Never fight the harness.

I'm using the using-git-worktrees skill to set up an isolated workspace.

## 0. Detect existing isolation

Check for an isolated workspace before creating anything.

```bash
GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
BRANCH=$(git branch --show-current)
```

### Rule: Submodule guard

GIT_DIR != GIT_COMMON is also true inside git submodules. Verify you are not in a submodule first:

```bash
# If this returns a path, you're in a submodule, not a worktree - treat as normal repo
git rev-parse --show-superproject-working-tree 2>/dev/null
```

### Branch

You are already in a linked worktree. Skip to Step 2. Do not create another worktree. Report:

- **when: on a branch:** Already in isolated workspace at <path> on branch <name>.
- **when: detached HEAD:** Already in isolated workspace at <path> (detached HEAD, externally managed). Branch creation needed at finish time.
- **when: GIT_DIR == GIT_COMMON or in a submodule:** You are in a normal repo checkout. Honor any declared worktree preference without asking. Otherwise ask: "Would you like me to set up an isolated worktree? It protects your current branch from changes." If the user declines, work in place and skip to Step 2.
## 1. Create isolated workspace

- **Native worktree tools (preferred):** If you have a native worktree tool (EnterWorktree, WorktreeCreate, /worktree, or --worktree), use it and skip to Step 2. Native tools manage directory placement, branches, and cleanup. Running git worktree add alongside a native tool creates phantom state the harness cannot manage.
- **Git worktree fallback:** Use only when no native worktree tool is available. Use any worktree directory preference declared in your instructions without asking. Check for an existing project-local directory (.worktrees wins if both exist): ls -d .worktrees 2>/dev/null # Preferred (hidden) ls -d worktrees 2>/dev/null # Alternative Default to .worktrees/ at the project root. Verify the directory is git-ignored before creating the worktree so worktree files are never committed: git check-ignore -q .worktrees 2>/dev/null || git check-ignore -q worktrees 2>/dev/null If not ignored, add it to .gitignore, commit the change, then proceed. # Determine path based on chosen location path="$LOCATION/$BRANCH_NAME" git worktree add "$path" -b "$BRANCH_NAME" cd "$path" If git worktree add fails with a permission error, tell the user the sandbox blocked creation and work in the current directory. Run setup and baseline tests in place.
## 2. Project setup

```bash
# Node.js
if [ -f package.json ]; then npm install; fi

# Rust
if [ -f Cargo.toml ]; then cargo build; fi

# Python
if [ -f requirements.txt ]; then pip install -r requirements.txt; fi
if [ -f pyproject.toml ]; then poetry install; fi

# Go
if [ -f go.mod ]; then go mod download; fi
```

## 3. Verify clean baseline

```bash
# Use project-appropriate command
npm test / cargo test / pytest / go test ./...
```

**when: tests fail:** Report failures and ask whether to proceed or investigate.

**when: tests pass:** Report ready: Worktree ready at <full-path> Tests passing (<N> tests, 0 failures) Ready to implement <feature-name>

## Quick Ref

- when: Already in linked worktree; do: Skip creation (Step 0)
- when: In a submodule; do: Treat as normal repo (Step 0 guard)
- when: Native worktree tool available; do: Use it (Step 1a)
- when: No native tool; do: Git worktree fallback (Step 1b)
- when: .worktrees/ or worktrees/ exists; do: Use it, verify ignored (.worktrees/ wins if both)
- when: Neither exists; do: Check instruction file, else default .worktrees/
- when: Directory not ignored; do: Add to .gitignore and commit
- when: Permission error on create; do: Sandbox fallback, work in place
- when: Tests fail during baseline; do: Report failures and ask
- when: No manifest file; do: Skip dependency install
## Rationalizations

| Excuse | Reality |
| :--- | :--- |
| I am obviously not in a worktree | Run Step 0. Harness isolation and submodules both fool visual checks. |
| git worktree add is faster than finding a native tool | Native tools like EnterWorktree own placement, branching, and cleanup. Bypassing them creates phantom state. |
| The worktree directory is probably ignored | Run git check-ignore. An unignored worktree commits the entire tree into the repo. |
| Any directory name works | Explicit instructions beat an existing project-local directory, which beats .worktrees/. |
| The workspace is fresh, baseline tests can wait | A dirty baseline makes later failures ambiguous. Run tests now and let your human partner decide on failures. |
