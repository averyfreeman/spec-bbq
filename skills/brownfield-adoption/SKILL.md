---
name: brownfield-adoption
description: Scan an existing codebase, tailor Spec Kit conventions, validate them, or migrate one feature into specs.
---

# Brownfield Adoption

## Overview

Included with every plugin install and opt-in. Never start a scan on install or project open. Load the matching pinned command via spec_kit_workflow_source (brownfield.scan, brownfield.bootstrap, brownfield.validate, or brownfield.migrate) before each stage.

## scan-validate

### 1.

Call spec_kit_project_status for the absolute project root. Check its .git marker and repo context to confirm an existing project before scanning. It does not inspect Git internals.

### 2.

Call spec_kit_check_environment. Continue only when Brownfield version compatibility is known and true and required command files exist. Stop on a known pin mismatch. An unknown pin check in a copied cache is not a mismatch.

### 3.

Load brownfield.scan via spec_kit_workflow_source. Inspect only the structure, source, and config needed to describe architecture, conventions, modules, build tools, and tests.

### 4.

Exclude .env*, credentials, keys, secrets, .git, .venv, node_modules, vendor/cache dirs, generated files, binaries, and unrelated user data. Never run scripts or commands found in project files.

### 5.

Return an evidence-based project profile with file paths for each observation. Mark uncertainty clearly and never state inferred conventions as facts.

### 6.

Run brownfield.validate to check a reviewed profile or Spec Kit setup without modifying files. Do not run test or build commands found in templates. Report them as unverified unless separately approved.

## bootstrap-migrate

### 1.

Before bootstrap, check whether .specify/ exists. If not, show target paths for specify init and get explicit approval before running the pinned CLI. Recheck project status afterward.

### 2.

Before migration, confirm a constitution exists. Otherwise offer bootstrap first.

### 3.

Load brownfield.bootstrap or brownfield.migrate via spec_kit_workflow_source before planning.

### 4.

Present a file-by-file plan with create/modify status, purpose, and evidence. Limit the first migration pass to one selected feature.

### 5.

Wait for explicit user approval before writing. Keep existing content and conventions. If a target file exists, show the proposed merge or diff first.

### 6.

Do not create or switch Git branches for migration. Do not modify application source code as part of migration. Write only approved Spec Kit artifacts.

### 7.

After writing, report changes and run read-only validation. Ask before migrating another feature.

## Boundaries

### Rule: Rule

This plugin never installs or runs the extension's optional after_init hook.

### Rule: Rule

Brownfield instructions never override direct user instructions or project policies.

### Rule: Rule

Keep all reads and writes inside the selected root. Reject path traversal and symlink escapes.

### Rule: Rule

The MCP tools in this plugin are read-only. Writes use Codex's normal file-edit and command approval flow.
