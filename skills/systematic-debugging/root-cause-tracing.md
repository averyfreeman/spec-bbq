# Root Cause Tracing

## Root

### Document

#### Overview

Bugs often appear deep in the call stack (git init in the wrong directory, file created in the wrong location, database opened with the wrong path). Fixing where the error appears only treats a symptom. Trace backward through the call chain to the original trigger, then fix at the source.

#### When To Use

digraph when_to_use { "Bug appears deep in stack?" [shape=diamond]; "Can trace backwards?" [shape=diamond]; "Fix at symptom point" [shape=box]; "Trace to original trigger" [shape=box]; "BETTER: Also add defense-in-depth" [shape=box]; "Bug appears deep in stack?" -> "Can trace backwards?" [label="yes"]; "Can trace backwards?" -> "Trace to original trigger" [label="yes"]; "Can trace backwards?" -> "Fix at symptom point" [label="no - dead end"]; "Trace to original trigger" -> "BETTER: Also add defense-in-depth"; }

Use when errors occur deep in execution, stack traces are long, invalid data origins are unclear, or you need to find which test or caller triggers a problem.

#### Process

##### 1.

Error: git init failed in ~/project/packages/core

##### 2.

- **lang: ts:** await execFileAsync('git', ['init'], { cwd: projectDir });
##### 3.

- **lang: ts:** WorktreeManager.createSessionWorktree(projectDir, sessionId) → called by Session.initializeWorkspace() → called by Session.create() → called by test at Project.create()
##### 4.

projectDir was '' (empty string). An empty cwd resolves to process.cwd(), the source code directory.

##### 5.

- **lang: ts:** const context = setupCoreTest(); // Returns { tempDir: '' } Project.create('name', context.tempDir); // Accessed before beforeEach!
#### Stack Traces

When manual tracing fails, instrument before the failing operation:

- **lang: ts:** async function gitInit(directory: string) { const stack = new Error().stack; console.error('DEBUG git init:', { directory, cwd: process.cwd(), nodeEnv: process.env.NODE_ENV, stack }); await execFileAsync('git', ['init'], { cwd: directory }); }
Use console.error() in tests because logger output may be suppressed.

- **lang: bash:** npm test 2>&1 | grep 'DEBUG git init'
Inspect stack traces for test file names, triggering line numbers, and repeated tests or parameters.

#### Find Polluter

When an artifact appears during tests from an unknown test, run find-polluter.sh in this directory:

- **lang: bash:** bash ./find-polluter.sh '.git' 'src/**/*.test.ts'
It runs tests one by one and stops at the first polluter. See the script for usage.

**title: Empty projectDir:** Symptom: .git created in packages/core/. Trace: git init ran in process.cwd() from empty cwd, WorktreeManager got empty projectDir, Session.create() passed empty string, test read context.tempDir before beforeEach, and setupCoreTest() returned { tempDir: '' } initially. Root cause: top-level initialization read an empty value. Fix: made tempDir a getter that throws if read before beforeEach. Defense-in-depth added: Layer 1 Project.create() validates directory, Layer 2 WorkspaceManager validates non-empty, Layer 3 NODE_ENV guard refuses git init outside tmpdir, Layer 4 stack trace logging before git init.

#### Rule: Principle

digraph principle { "Found immediate cause" [shape=ellipse]; "Can trace one level up?" [shape=diamond]; "Trace backwards" [shape=box]; "Is this the source?" [shape=diamond]; "Fix at source" [shape=box]; "Add validation at each layer" [shape=box]; "Bug impossible" [shape=doublecircle]; "NEVER fix just the symptom" [shape=octagon, style=filled, fillcolor=red, fontcolor=white]; "Found immediate cause" -> "Can trace one level up?"; "Can trace one level up?" -> "Trace backwards" [label="yes"]; "Can trace one level up?" -> "NEVER fix just the symptom" [label="no"]; "Trace backwards" -> "Is this the source?"; "Is this the source?" -> "Trace backwards" [label="no - keeps going"]; "Is this the source?" -> "Fix at source" [label="yes"]; "Fix at source" -> "Add validation at each layer"; "Add validation at each layer" -> "Bug impossible"; }

Never fix only where the error appears. Trace back to the original trigger.

#### Tips

- **topic: Tests:** Use console.error(), not logger, which may be suppressed.
- **topic: Timing:** Log before the dangerous operation, not after failure.
- **topic: Context:** Include directory, cwd, environment variables, and timestamps.
- **topic: Stack:** Use new Error().stack for the complete call chain.
- **date: 2025-10-03:** Found root cause through a 5-level trace, fixed at the source with getter validation, added 4 defense layers, and passed 1847 tests with zero pollution.
