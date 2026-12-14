---
name: finishing-a-development-branch
description: Use when implementation is complete, all tests pass, and you need to decide how to integrate the work
---

<skill name="finishing-a-development-branch">
<section><title>Finishing a Development Branch</title>
<section><title>Overview</title>
<p><strong>Core principle:</strong> Verify tests → Detect environment → Present options → Execute choice → Clean up.</p>
<p><strong>Announce at start:</strong> "I'm using the finishing-a-development-branch skill to complete this work."</p>
</section>
<section><title>Step 1: Verify Tests</title>
<p>Run the project's full test suite (<code>npm test</code> / <code>cargo test</code> / <code>pytest</code> / <code>go test ./...</code>).</p>
<p><strong>If tests fail</strong>, report the failures and stop — the menu comes after a green suite:</p>
<code><![CDATA[Tests failing (<N> failures). Must fix before completing:

[Show failures]
]]></code><p><strong>If tests pass:</strong> continue to Step 2.</p>
</section>
<section><title>Step 2: Detect Environment</title>
<code lang="bash"><![CDATA[GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
# Capture now, while still inside the workspace — Step 5 changes directory
# before cleanup (Step 6) needs this value
WORKTREE_PATH=$(git rev-parse --show-toplevel)
]]></code><p>This determines which menu to show and how cleanup works:</p>
<table><thead><tr><th>State</th>
<th>Menu</th>
<th>Cleanup</th>
</tr>
</thead>
<tbody><tr><td><code>GIT_DIR == GIT_COMMON</code> (normal repo)</td>
<td>Standard 3 options</td>
<td>No worktree to clean up</td>
</tr>
<tr><td><code>GIT_DIR != GIT_COMMON</code>, named branch</td>
<td>Standard 3 options</td>
<td>Provenance-based (see Step 6)</td>
</tr>
<tr><td><code>GIT_DIR != GIT_COMMON</code>, detached HEAD</td>
<td>Reduced 2 options (no merge)</td>
<td>Externally managed — leave in place</td>
</tr>
</tbody>
</table>
</section>
<section><title>Step 3: Determine Base Branch</title>
<p>The base branch is whatever this work forked from — usually named in the
plan, the conversation, or the branch's upstream. If it is not already
known, ask: "This branch split from &lt;your best guess&gt; - is that correct?"
Confirm before merging: merging into the wrong base is expensive to undo.</p>
</section>
<section><title>Step 4: Present Options</title>
<p><strong>Normal repo and named-branch worktree — present exactly these 3 options:</strong></p>
<code><![CDATA[Implementation complete. What would you like to do?

1. Merge back to <base-branch> locally
2. Push and create a Pull Request
3. Keep the branch as-is (I'll handle it later)

Which option?
]]></code><p><strong>Detached HEAD — present exactly these 2 options:</strong></p>
<code><![CDATA[Implementation complete. You're on a detached HEAD (externally managed workspace).

1. Push as new branch and create a Pull Request
2. Keep as-is (I'll handle it later)

Which option?
]]></code><p>Present the menu exactly as written — concise, with every option coming
from the list above. Discarding the work happens only in response to your
human partner explicitly asking for it (see "If your human partner asks to
discard the work" below). Wait for their answer; the integration decision
is theirs.</p>
</section>
<section><title>Step 5: Execute Choice</title>
<section><title>Option 1: Merge Locally</title>
<code lang="bash"><![CDATA[# Get main repo root for CWD safety
MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel)
cd "$MAIN_ROOT"

# Merge first — verify success before removing anything
git checkout <base-branch>
git pull
git merge <feature-branch>

# Verify tests on merged result
<test command>
]]></code><p>If tests fail on the merged result: stop, leave the worktree and branch in
place, and investigate — nothing has been pushed, so the merge is local
and recoverable.</p>
<p>Once the merged result is green: clean up the worktree (Step 6), then
delete the branch:</p>
<code lang="bash"><![CDATA[git branch -d <feature-branch>
]]></code></section>
<section><title>Option 2: Push and Create PR</title>
<code lang="bash"><![CDATA[git push -u origin <feature-branch>
# From a detached HEAD, name the new branch on the remote:
# git push origin HEAD:refs/heads/<new-branch>
]]></code><p>Then create the pull/merge request against &lt;base-branch&gt; with the forge's
tooling — its CLI if one is available, or the creation URL most forges
print when you push — following the repo's PR template if present, or using
this structured evidence template:</p>
<code lang="markdown"><![CDATA[## Summary

<concise diagram, call-tree, file-layout diff, or pseudocode>

## Evidence

- **Before:** <failing test output / baseline behavior>
- **After:** <passing test output / verified command proof>

## Merge Danger

- **Door:** <one-way or two-way>
- **Blast Radius:** <low / medium / high — affected modules>
]]></code><p>Report the PR URL to your human partner. Keep the worktree — your human
partner iterates on PR feedback there.</p>
</section>
<section><title>Option 3: Keep As-Is</title>
<p>Report: "Keeping branch &lt;name&gt;. Worktree preserved at &lt;path&gt;."</p>
</section>
<section><title>If your human partner asks to discard the work</title>
<p>This path exists only as a response to an explicit request to throw the
work away. Confirm first:</p>
<code><![CDATA[This will permanently delete:
- Branch <name>
- All commits: <commit-list>
- Worktree at <path>

Type 'discard' to confirm.
]]></code><p>Wait for that exact confirmation. When it arrives:</p>
<code lang="bash"><![CDATA[MAIN_ROOT=$(git -C "$(git rev-parse --git-common-dir)/.." rev-parse --show-toplevel)
cd "$MAIN_ROOT"
]]></code><p>Then clean up the worktree (Step 6) and force-delete the branch:</p>
<code lang="bash"><![CDATA[git branch -D <feature-branch>
]]></code></section>
</section>
<section><title>Step 6: Cleanup Workspace</title>
<p><strong>Runs for Option 1 and confirmed discards.</strong> Options 2 and 3 always
preserve the worktree. Both callers have already changed directory to the
main repo root — worktree removal must run from outside the worktree —
and use the <code>GIT_DIR</code>/<code>GIT_COMMON</code>/<code>WORKTREE_PATH</code> values captured in
Step 2, from before that directory change.</p>
<p><strong>If <code>GIT_DIR == GIT_COMMON</code>:</strong> Normal repo, no worktree to clean up. Done.</p>
<p><strong>If <code>WORKTREE_PATH</code> is under <code>.worktrees/</code> or <code>worktrees/</code>:</strong> Superpowers
created this worktree — we own cleanup:</p>
<code lang="bash"><![CDATA[git worktree remove "$WORKTREE_PATH"
git worktree prune  # Self-healing: clean up any stale registrations
]]></code><p><strong>If removal is refused</strong> (<code>contains modified or untracked files</code>): the
worktree holds files that exist nowhere else — uncommitted plans, notes,
or scratch work. Never <code>--force</code> on your own initiative. Show your human
partner what is at stake and ask:</p>
<code lang="bash"><![CDATA[git -C "$WORKTREE_PATH" status --porcelain -uall
]]></code><code><![CDATA[Worktree removal refused — these files were never committed:

<file list>

1. Commit them to <branch> before cleanup
2. Move them into <main repo root>
3. Delete them (unrecoverable)

Which?
]]></code><p>Carry out the choice, then remove the worktree.</p>
<p><strong>Otherwise:</strong> The host environment owns this workspace — leave it in
place. If your platform provides a workspace-exit tool, use it.</p>
</section>
<section><title>Quick Reference</title>
<table><thead><tr><th>Option</th>
<th>Merge</th>
<th>Push</th>
<th>Keep Worktree</th>
<th>Cleanup Branch</th>
</tr>
</thead>
<tbody><tr><td>1. Merge locally</td>
<td>yes</td>
<td>-</td>
<td>-</td>
<td>yes</td>
</tr>
<tr><td>2. Create PR</td>
<td>-</td>
<td>yes</td>
<td>yes</td>
<td>-</td>
</tr>
<tr><td>3. Keep as-is</td>
<td>-</td>
<td>-</td>
<td>yes</td>
<td>-</td>
</tr>
<tr><td>Discard (explicit request only)</td>
<td>-</td>
<td>-</td>
<td>-</td>
<td>yes (force)</td>
</tr>
</tbody>
</table>
</section>
<section><title>Common Rationalizations</title>
<table><thead><tr><th>Excuse</th>
<th>Reality</th>
</tr>
</thead>
<tbody><tr><td>"Tests passed earlier this session"</td>
<td>Run the suite on the tree you are about to integrate. A green run only proves the tree it ran on.</td>
</tr>
<tr><td>"They obviously want it merged"</td>
<td>Integration is your human partner's decision. Present the menu and wait.</td>
</tr>
<tr><td>"They seem done with this feature — I'll offer to discard it"</td>
<td>The menu is complete as written. Discard happens only when your human partner asks for it in so many words.</td>
</tr>
<tr><td>"'Yeah, get rid of it' counts as confirmation"</td>
<td>Only the typed word <code>discard</code> authorizes deletion.</td>
</tr>
<tr><td>"The PR is up, so the worktree is clutter now"</td>
<td>PR feedback gets fixed in that worktree. It stays until the work lands.</td>
</tr>
<tr><td>"This other worktree looks stale — I'll clean it too"</td>
<td>Clean up only worktrees under <code>.worktrees/</code> or <code>worktrees/</code>. Everything else belongs to the host.</td>
</tr>
<tr><td>"Removal refused — <code>--force</code> is just finishing the cleanup"</td>
<td>The refusal means files exist only in that worktree. <code>--force</code> destroys them permanently. Show your human partner and ask.</td>
</tr>
<tr><td>"The merged-result failure is probably flaky"</td>
<td>A failing merged result stops everything. Branch and worktree stay put while you investigate.</td>
</tr>
<tr><td>"The base branch is obviously main"</td>
<td>Confirm the fork point or ask. Merging into the wrong base is expensive to undo.</td>
</tr>
<tr><td>"The push was rejected — force-push will fix it"</td>
<td>A rejected push means the remote moved. Investigate; force-push only on your human partner's explicit request.</td>
</tr>
</tbody>
</table>

</section>
</section>
</skill>
