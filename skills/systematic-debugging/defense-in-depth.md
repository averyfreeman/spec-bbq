<document>
<section><title>Defense-in-Depth Validation</title>
<section><title>Overview</title>
<p>When you fix a bug caused by invalid data, adding validation at one place feels sufficient. But that single check can be bypassed by different code paths, refactoring, or mocks.</p>
<p><strong>Core principle:</strong> Validate at EVERY layer data passes through. Make the bug structurally impossible.</p>
</section>
<section><title>Why Multiple Layers</title>
<p>Single validation: "We fixed the bug"
Multiple layers: "We made the bug impossible"</p>
<p>Different layers catch different cases:</p>
<list><item>Entry validation catches most bugs
</item>
<item>Business logic catches edge cases
</item>
<item>Environment guards prevent context-specific dangers
</item>
<item>Debug logging helps when other layers fail
</item>
</list>
</section>
<section><title>The Four Layers</title>
<section><title>Layer 1: Entry Point Validation</title>
<p><strong>Purpose:</strong> Reject obviously invalid input at API boundary</p>
<code lang="typescript"><![CDATA[function createProject(name: string, workingDirectory: string) {
  if (!workingDirectory || workingDirectory.trim() === '') {
    throw new Error('workingDirectory cannot be empty');
  }
  if (!existsSync(workingDirectory)) {
    throw new Error(`workingDirectory does not exist: ${workingDirectory}`);
  }
  if (!statSync(workingDirectory).isDirectory()) {
    throw new Error(`workingDirectory is not a directory: ${workingDirectory}`);
  }
  // ... proceed
}
]]></code></section>
<section><title>Layer 2: Business Logic Validation</title>
<p><strong>Purpose:</strong> Ensure data makes sense for this operation</p>
<code lang="typescript"><![CDATA[function initializeWorkspace(projectDir: string, sessionId: string) {
  if (!projectDir) {
    throw new Error('projectDir required for workspace initialization');
  }
  // ... proceed
}
]]></code></section>
<section><title>Layer 3: Environment Guards</title>
<p><strong>Purpose:</strong> Prevent dangerous operations in specific contexts</p>
<code lang="typescript"><![CDATA[async function gitInit(directory: string) {
  // In tests, refuse git init outside temp directories
  if (process.env.NODE_ENV === 'test') {
    const normalized = normalize(resolve(directory));
    const tmpDir = normalize(resolve(tmpdir()));

    if (!normalized.startsWith(tmpDir)) {
      throw new Error(
        `Refusing git init outside temp dir during tests: ${directory}`
      );
    }
  }
  // ... proceed
}
]]></code></section>
<section><title>Layer 4: Debug Instrumentation</title>
<p><strong>Purpose:</strong> Capture context for forensics</p>
<code lang="typescript"><![CDATA[async function gitInit(directory: string) {
  const stack = new Error().stack;
  logger.debug('About to git init', {
    directory,
    cwd: process.cwd(),
    stack,
  });
  // ... proceed
}
]]></code></section>
</section>
<section><title>Applying the Pattern</title>
<p>When you find a bug:</p>
<steps><item><strong>Trace the data flow</strong> - Where does bad value originate? Where used?
</item>
<item><strong>Map all checkpoints</strong> - List every point data passes through
</item>
<item><strong>Add validation at each layer</strong> - Entry, business, environment, debug
</item>
<item><strong>Test each layer</strong> - Try to bypass layer 1, verify layer 2 catches it
</item>
</steps>
</section>
<section><title>Example from Session</title>
<p>Bug: Empty <code>projectDir</code> caused <code>git init</code> in source code</p>
<p><strong>Data flow:</strong></p>
<steps><item>Test setup → empty string
</item>
<item><code>Project.create(name, '')</code>
</item>
<item><code>WorkspaceManager.createWorkspace('')</code>
</item>
<item><code>git init</code> runs in <code>process.cwd()</code>
</item>
</steps>
<p><strong>Four layers added:</strong></p>
<list><item>Layer 1: <code>Project.create()</code> validates not empty/exists/writable
</item>
<item>Layer 2: <code>WorkspaceManager</code> validates projectDir not empty
</item>
<item>Layer 3: <code>WorktreeManager</code> refuses git init outside tmpdir in tests
</item>
<item>Layer 4: Stack trace logging before git init
</item>
</list>
<p><strong>Result:</strong> All 1847 tests passed, bug impossible to reproduce</p>
</section>
<section><title>Key Insight</title>
<p>All four layers were necessary. During testing, each layer caught bugs the others missed:</p>
<list><item>Different code paths bypassed entry validation
</item>
<item>Mocks bypassed business logic checks
</item>
<item>Edge cases on different platforms needed environment guards
</item>
<item>Debug logging identified structural misuse
</item>
</list>
<p><strong>Don't stop at one validation point.</strong> Add checks at every layer.</p>

</section>
</section>
</document>
