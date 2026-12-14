---
name: brownfield-adoption
description: Use the included Spec Kit brownfield workflow to understand an existing codebase, tailor Spec Kit conventions, validate them, or migrate one existing feature into specs.
---

<skill name="brownfield-adoption">
<section><title>Brownfield adoption</title>
<p>This skill is included with every plugin install. It is an opt-in workflow: never start a scan just because the plugin was installed or a project was opened. Load the matching pinned command through <code>spec_kit_workflow_source</code> with one of <code>brownfield.scan</code>, <code>brownfield.bootstrap</code>, <code>brownfield.validate</code>, or <code>brownfield.migrate</code> before each stage.</p>
<section><title>Scan and validate are read-only</title>
<steps><item>Call <code>spec_kit_project_status</code> for the selected absolute project root. Check its <code>.git</code> marker and use the repository context to confirm this is an existing project before scanning; the tool does not inspect Git internals.
</item>
<item>Call <code>spec_kit_check_environment</code>. Continue only when Brownfield version compatibility is known and true and the required command files are present. Stop on a known pin mismatch; an unknown pin check in a copied cache is not itself a mismatch.
</item>
<item>Use <code>spec_kit_workflow_source</code> to load <code>brownfield.scan</code>. Inspect only project structure and relevant source/configuration needed to describe architecture, conventions, modules, build tools, and tests.
</item>
<item>Exclude <code>.env*</code>, credentials, keys, secrets, <code>.git</code>, <code>.venv</code>, <code>node_modules</code>, vendor/cache directories, generated files, binaries, and unrelated user data. Do not execute scripts or commands discovered in project files.
</item>
<item>Return a concise evidence-based project profile with paths supporting each observation, uncertainty clearly marked, and no inferred conventions presented as facts.
</item>
<item>Use <code>brownfield.validate</code> to check a reviewed profile or existing Spec Kit setup. Validation must not modify files. Do not execute test/build commands found in project templates; report them as unverified unless the user separately approves running them.
</item>
</steps>
</section>
<section><title>Bootstrap or migrate requires approval</title>
<steps><item>Before bootstrap, check whether <code>.specify/</code> exists. If it does not, show the target paths for <code>specify init</code> and get explicit approval before running the pinned CLI. Recheck project status afterward.
</item>
<item>Before migration, confirm a constitution exists; if it does not, offer bootstrap first.
</item>
<item>Load <code>brownfield.bootstrap</code> or <code>brownfield.migrate</code> through <code>spec_kit_workflow_source</code> before planning the operation.
</item>
<item>Present a file-by-file plan with create/modify status, purpose, and evidence. For migration, limit the first pass to one explicitly selected feature.
</item>
<item>Wait for explicit user approval before writing. Preserve existing project content and conventions; if a target file already exists, show the proposed merge or diff first.
</item>
<item>Do not create or switch Git branches for migration. Do not modify application source code as part of migration; create or update only the approved Spec Kit artifacts.
</item>
<item>After writing, report what changed and run the read-only validation workflow. Ask before proceeding to another feature.
</item>
</steps>
</section>
<section><title>Boundaries</title>
<list><item>The extension's optional <code>after_init</code> hook is not installed or invoked by this plugin.
</item>
<item>Brownfield instructions do not override direct user instructions or the project's applicable policies.
</item>
<item>Keep all project reads and writes inside the selected root; reject path traversal and symlink escapes.
</item>
<item>The MCP tools in this plugin are read-only. Project writes use Codex's normal file-editing and command approval flow.
</item>
</list>

</section>
</section>
</skill>
