<document id="root-cause-tracing">
<overview>
<p>Bugs often appear deep in the call stack (git init in the wrong directory, file created in the wrong location, database opened with the wrong path). Fixing where the error appears only treats a symptom. Trace backward through the call chain to the original trigger, then fix at the source.</p>
</overview>
<when-to-use>
<dot><![CDATA[digraph when_to_use {
    "Bug appears deep in stack?" [shape=diamond];
    "Can trace backwards?" [shape=diamond];
    "Fix at symptom point" [shape=box];
    "Trace to original trigger" [shape=box];
    "BETTER: Also add defense-in-depth" [shape=box];
    "Bug appears deep in stack?" -> "Can trace backwards?" [label="yes"];
    "Can trace backwards?" -> "Trace to original trigger" [label="yes"];
    "Can trace backwards?" -> "Fix at symptom point" [label="no - dead end"];
    "Trace to original trigger" -> "BETTER: Also add defense-in-depth";
}]]></dot>
<p>Use when errors occur deep in execution, stack traces are long, invalid data origins are unclear, or you need to find which test or caller triggers a problem.</p>
</when-to-use>
<process>
<step n="1" name="Observe symptom">
<src><![CDATA[Error: git init failed in ~/project/packages/core]]></src>
</step>
<step n="2" name="Find immediate cause">
<src lang="ts"><![CDATA[await execFileAsync('git', ['init'], { cwd: projectDir });]]></src>
</step>
<step n="3" name="Ask what called this">
<src lang="ts"><![CDATA[WorktreeManager.createSessionWorktree(projectDir, sessionId)
  → called by Session.initializeWorkspace()
  → called by Session.create()
  → called by test at Project.create()]]></src>
</step>
<step n="4" name="Keep tracing up">projectDir was '' (empty string). An empty cwd resolves to process.cwd(), the source code directory.</step>
<step n="5" name="Find original trigger">
<src lang="ts"><![CDATA[const context = setupCoreTest(); // Returns { tempDir: '' }
Project.create('name', context.tempDir); // Accessed before beforeEach!]]></src>
</step>
</process>
<stack-traces>
<p>When manual tracing fails, instrument before the failing operation:</p>
<src lang="ts"><![CDATA[async function gitInit(directory: string) {
  const stack = new Error().stack;
  console.error('DEBUG git init:', { directory, cwd: process.cwd(), nodeEnv: process.env.NODE_ENV, stack });
  await execFileAsync('git', ['init'], { cwd: directory });
}]]></src>
<p>Use console.error() in tests because logger output may be suppressed.</p>
<src lang="bash"><![CDATA[npm test 2>&1 | grep 'DEBUG git init']]></src>
<p>Inspect stack traces for test file names, triggering line numbers, and repeated tests or parameters.</p>
</stack-traces>
<find-polluter>
<p>When an artifact appears during tests from an unknown test, run find-polluter.sh in this directory:</p>
<src lang="bash"><![CDATA[bash ./find-polluter.sh '.git' 'src/**/*.test.ts']]></src>
<p>It runs tests one by one and stops at the first polluter. See the script for usage.</p>
</find-polluter>
<example title="Empty projectDir">
<p>Symptom: .git created in packages/core/. Trace: git init ran in process.cwd() from empty cwd, WorktreeManager got empty projectDir, Session.create() passed empty string, test read context.tempDir before beforeEach, and setupCoreTest() returned { tempDir: '' } initially.</p>
<p>Root cause: top-level initialization read an empty value. Fix: made tempDir a getter that throws if read before beforeEach. Defense-in-depth added: Layer 1 Project.create() validates directory, Layer 2 WorkspaceManager validates non-empty, Layer 3 NODE_ENV guard refuses git init outside tmpdir, Layer 4 stack trace logging before git init.</p>
</example>
<principle>
<dot><![CDATA[digraph principle {
    "Found immediate cause" [shape=ellipse];
    "Can trace one level up?" [shape=diamond];
    "Trace backwards" [shape=box];
    "Is this the source?" [shape=diamond];
    "Fix at source" [shape=box];
    "Add validation at each layer" [shape=box];
    "Bug impossible" [shape=doublecircle];
    "NEVER fix just the symptom" [shape=octagon, style=filled, fillcolor=red, fontcolor=white];
    "Found immediate cause" -> "Can trace one level up?";
    "Can trace one level up?" -> "Trace backwards" [label="yes"];
    "Can trace one level up?" -> "NEVER fix just the symptom" [label="no"];
    "Trace backwards" -> "Is this the source?";
    "Is this the source?" -> "Trace backwards" [label="no - keeps going"];
    "Is this the source?" -> "Fix at source" [label="yes"];
    "Fix at source" -> "Add validation at each layer";
    "Add validation at each layer" -> "Bug impossible";
}]]></dot>
<p>Never fix only where the error appears. Trace back to the original trigger.</p>
</principle>
<tips>
<tip topic="Tests">Use console.error(), not logger, which may be suppressed.</tip>
<tip topic="Timing">Log before the dangerous operation, not after failure.</tip>
<tip topic="Context">Include directory, cwd, environment variables, and timestamps.</tip>
<tip topic="Stack">Use new Error().stack for the complete call chain.</tip>
</tips>
<impact date="2025-10-03">Found root cause through a 5-level trace, fixed at the source with getter validation, added 4 defense layers, and passed 1847 tests with zero pollution.</impact>
</document>
