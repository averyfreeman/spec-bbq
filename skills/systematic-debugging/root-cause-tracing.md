<document>
<section><title>Root Cause Tracing</title>
<section><title>Overview</title>
<p>Bugs often manifest deep in the call stack (git init in wrong directory, file created in wrong location, database opened with wrong path). Your instinct is to fix where the error appears, but that's treating a symptom.</p>
<p><strong>Core principle:</strong> Trace backward through the call chain until you find the original trigger, then fix at the source.</p>
</section>
<section><title>When to use</title>
<code lang="dot"><![CDATA[digraph when_to_use {
    "Bug appears deep in stack?" [shape=diamond];
    "Can trace backwards?" [shape=diamond];
    "Fix at symptom point" [shape=box];
    "Trace to original trigger" [shape=box];
    "BETTER: Also add defense-in-depth" [shape=box];

    "Bug appears deep in stack?" -> "Can trace backwards?" [label="yes"];
    "Can trace backwards?" -> "Trace to original trigger" [label="yes"];
    "Can trace backwards?" -> "Fix at symptom point" [label="no - dead end"];
    "Trace to original trigger" -> "BETTER: Also add defense-in-depth";
}
]]></code><p><strong>Use when:</strong></p>
<list><item>Error happens deep in execution (not at entry point)
</item>
<item>Stack trace shows long call chain
</item>
<item>Unclear where invalid data originated
</item>
<item>Need to find which test/code triggers the problem
</item>
</list>
</section>
<section><title>The Tracing Process</title>
<section><title>1. Observe the Symptom</title>
<code><![CDATA[Error: git init failed in ~/project/packages/core
]]></code></section>
<section><title>2. Find Immediate Cause</title>
<p><strong>What code directly causes this?</strong></p>
<code lang="typescript"><![CDATA[await execFileAsync('git', ['init'], { cwd: projectDir });
]]></code></section>
<section><title>3. Ask: What Called This?</title>
<code lang="typescript"><![CDATA[WorktreeManager.createSessionWorktree(projectDir, sessionId)
  → called by Session.initializeWorkspace()
  → called by Session.create()
  → called by test at Project.create()
]]></code></section>
<section><title>4. Keep Tracing Up</title>
<p><strong>What value was passed?</strong></p>
<list><item><code>projectDir = ''</code> (empty string!)
</item>
<item>Empty string as <code>cwd</code> resolves to <code>process.cwd()</code>
</item>
<item>That's the source code directory!
</item>
</list>
</section>
<section><title>5. Find Original Trigger</title>
<p><strong>Where did empty string come from?</strong></p>
<code lang="typescript"><![CDATA[const context = setupCoreTest(); // Returns { tempDir: '' }
Project.create('name', context.tempDir); // Accessed before beforeEach!
]]></code></section>
</section>
<section><title>Adding Stack Traces</title>
<p>When you can't trace manually, add instrumentation:</p>
<code lang="typescript"><![CDATA[// Before the problematic operation
async function gitInit(directory: string) {
  const stack = new Error().stack;
  console.error('DEBUG git init:', {
    directory,
    cwd: process.cwd(),
    nodeEnv: process.env.NODE_ENV,
    stack,
  });

  await execFileAsync('git', ['init'], { cwd: directory });
}
]]></code><p><strong>Critical:</strong> Use <code>console.error()</code> in tests (not logger - may not show)</p>
<p><strong>Run and capture:</strong></p>
<code lang="bash"><![CDATA[npm test 2>&1 | grep 'DEBUG git init'
]]></code><p><strong>Analyze stack traces:</strong></p>
<list><item>Look for test file names
</item>
<item>Find the line number triggering the call
</item>
<item>Identify the pattern (same test? same parameter?)
</item>
</list>
</section>
<section><title>Finding Which Test Causes Pollution</title>
<p>If something appears during tests but you don't know which test:</p>
<p>Use the bisection script <code>find-polluter.sh</code> in this directory:</p>
<code lang="bash"><![CDATA[bash ./find-polluter.sh '.git' 'src/**/*.test.ts'
]]></code><p>Runs tests one-by-one, stops at first polluter. See script for usage.</p>
</section>
<section><title>Real Example: Empty projectDir</title>
<p><strong>Symptom:</strong> <code>.git</code> created in <code>packages/core/</code> (source code)</p>
<p><strong>Trace chain:</strong></p>
<steps><item><code>git init</code> runs in <code>process.cwd()</code> ← empty cwd parameter
</item>
<item>WorktreeManager called with empty projectDir
</item>
<item>Session.create() passed empty string
</item>
<item>Test accessed <code>context.tempDir</code> before beforeEach
</item>
<item>setupCoreTest() returns <code>{ tempDir: '' }</code> initially
</item>
</steps>
<p><strong>Root cause:</strong> Top-level variable initialization accessing empty value</p>
<p><strong>Fix:</strong> Made tempDir a getter that throws if accessed before beforeEach</p>
<p><strong>Also added defense-in-depth:</strong></p>
<list><item>Layer 1: Project.create() validates directory
</item>
<item>Layer 2: WorkspaceManager validates not empty
</item>
<item>Layer 3: NODE_ENV guard refuses git init outside tmpdir
</item>
<item>Layer 4: Stack trace logging before git init
</item>
</list>
</section>
<section><title>Key Principle</title>
<code lang="dot"><![CDATA[digraph principle {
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
}
]]></code><p><strong>NEVER fix just where the error appears.</strong> Trace back to find the original trigger.</p>
</section>
<section><title>Stack Trace Tips</title>
<p><strong>In tests:</strong> Use <code>console.error()</code> not logger - logger may be suppressed
<strong>Before operation:</strong> Log before the dangerous operation, not after it fails
<strong>Include context:</strong> Directory, cwd, environment variables, timestamps
<strong>Capture stack:</strong> <code>new Error().stack</code> shows complete call chain</p>
</section>
<section><title>Real-World Impact</title>
<p>From debugging session (2025-10-03):</p>
<list><item>Found root cause through 5-level trace
</item>
<item>Fixed at source (getter validation)
</item>
<item>Added 4 layers of defense
</item>
<item>1847 tests passed, zero pollution
</item>
</list>

</section>
</section>
</document>
