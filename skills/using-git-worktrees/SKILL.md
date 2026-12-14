---
name: using-git-worktrees
description: Ensure an isolated workspace before feature work or plan execution. Detects existing isolation, prefers native worktree tools, and falls back to git worktree.
---

<skill name="using-git-worktrees">
<overview>
<principle>Detect existing isolation first. Use native worktree tools next. Fall back to manual git worktrees only when no native tool exists. Never fight the harness.</principle>
<announce>I'm using the using-git-worktrees skill to set up an isolated workspace.</announce>
</overview>

<step n="0" title="Detect existing isolation">
<note>Check for an isolated workspace before creating anything.</note>
<cmd lang="bash"><![CDATA[GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
BRANCH=$(git branch --show-current)
]]></cmd>
<guard name="Submodule guard">GIT_DIR != GIT_COMMON is also true inside git submodules. Verify you are not in a submodule first:
<cmd lang="bash"><![CDATA[# If this returns a path, you're in a submodule, not a worktree - treat as normal repo
git rev-parse --show-superproject-working-tree 2>/dev/null
]]></cmd>
</guard>
<branch when="GIT_DIR != GIT_COMMON and not a submodule">You are already in a linked worktree. Skip to Step 2. Do not create another worktree. Report:
<item when="on a branch">Already in isolated workspace at &lt;path&gt; on branch &lt;name&gt;.</item>
<item when="detached HEAD">Already in isolated workspace at &lt;path&gt; (detached HEAD, externally managed). Branch creation needed at finish time.</item>
</branch>
<branch when="GIT_DIR == GIT_COMMON or in a submodule">You are in a normal repo checkout. Honor any declared worktree preference without asking. Otherwise ask: "Would you like me to set up an isolated worktree? It protects your current branch from changes." If the user declines, work in place and skip to Step 2.</branch>
</step>

<step n="1" title="Create isolated workspace">
<option id="1a" name="Native worktree tools (preferred)">If you have a native worktree tool (EnterWorktree, WorktreeCreate, /worktree, or --worktree), use it and skip to Step 2. Native tools manage directory placement, branches, and cleanup. Running git worktree add alongside a native tool creates phantom state the harness cannot manage.</option>
<option id="1b" name="Git worktree fallback">
<note>Use only when no native worktree tool is available.</note>
<priority name="Directory selection">
<item n="1">Use any worktree directory preference declared in your instructions without asking.</item>
<item n="2">Check for an existing project-local directory (.worktrees wins if both exist):
<cmd lang="bash"><![CDATA[ls -d .worktrees 2>/dev/null     # Preferred (hidden)
ls -d worktrees 2>/dev/null      # Alternative
]]></cmd>
</item>
<item n="3">Default to .worktrees/ at the project root.</item>
</priority>
<safety name="Project-local directories only">Verify the directory is git-ignored before creating the worktree so worktree files are never committed:
<cmd lang="bash"><![CDATA[git check-ignore -q .worktrees 2>/dev/null || git check-ignore -q worktrees 2>/dev/null
]]></cmd>
<action>If not ignored, add it to .gitignore, commit the change, then proceed.</action>
</safety>
<create>
<cmd lang="bash"><![CDATA[# Determine path based on chosen location
path="$LOCATION/$BRANCH_NAME"

git worktree add "$path" -b "$BRANCH_NAME"
cd "$path"
]]></cmd>
<fallback name="Sandbox denial">If git worktree add fails with a permission error, tell the user the sandbox blocked creation and work in the current directory. Run setup and baseline tests in place.</fallback>
</create>
</option>
</step>

<step n="2" title="Project setup">
<cmd lang="bash"><![CDATA[# Node.js
if [ -f package.json ]; then npm install; fi

# Rust
if [ -f Cargo.toml ]; then cargo build; fi

# Python
if [ -f requirements.txt ]; then pip install -r requirements.txt; fi
if [ -f pyproject.toml ]; then poetry install; fi

# Go
if [ -f go.mod ]; then go mod download; fi
]]></cmd>
</step>

<step n="3" title="Verify clean baseline">
<cmd lang="bash"><![CDATA[# Use project-appropriate command
npm test / cargo test / pytest / go test ./...
]]></cmd>
<outcome when="tests fail">Report failures and ask whether to proceed or investigate.</outcome>
<outcome when="tests pass">Report ready:
<template><![CDATA[Worktree ready at <full-path>
Tests passing (<N> tests, 0 failures)
Ready to implement <feature-name>
]]></template>
</outcome>
</step>

<quick-ref>
<entry when="Already in linked worktree" do="Skip creation (Step 0)"/>
<entry when="In a submodule" do="Treat as normal repo (Step 0 guard)"/>
<entry when="Native worktree tool available" do="Use it (Step 1a)"/>
<entry when="No native tool" do="Git worktree fallback (Step 1b)"/>
<entry when=".worktrees/ or worktrees/ exists" do="Use it, verify ignored (.worktrees/ wins if both)"/>
<entry when="Neither exists" do="Check instruction file, else default .worktrees/"/>
<entry when="Directory not ignored" do="Add to .gitignore and commit"/>
<entry when="Permission error on create" do="Sandbox fallback, work in place"/>
<entry when="Tests fail during baseline" do="Report failures and ask"/>
<entry when="No manifest file" do="Skip dependency install"/>
</quick-ref>

<rationalizations>
<case excuse="I am obviously not in a worktree" reality="Run Step 0. Harness isolation and submodules both fool visual checks."/>
<case excuse="git worktree add is faster than finding a native tool" reality="Native tools like EnterWorktree own placement, branching, and cleanup. Bypassing them creates phantom state."/>
<case excuse="The worktree directory is probably ignored" reality="Run git check-ignore. An unignored worktree commits the entire tree into the repo."/>
<case excuse="Any directory name works" reality="Explicit instructions beat an existing project-local directory, which beats .worktrees/."/>
<case excuse="The workspace is fresh, baseline tests can wait" reality="A dirty baseline makes later failures ambiguous. Run tests now and let your human partner decide on failures."/>
</rationalizations>
</skill>
