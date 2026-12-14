<document>
<platforms><platform os="macos"/><platform os="linux"/><platform os="windows"/></platforms>
<section><title>Visual Companion Guide</title>
<p>Browser-based visual brainstorming companion for showing mockups, diagrams, and options.</p>
<section><title>When to use</title>
<p>Decide per-question, not per-session. The test: <strong>would the user understand this better by seeing it than reading it?</strong></p>
<p><strong>Use the browser</strong> when the content itself is visual:</p>
<list><item><strong>UI mockups</strong> — wireframes, layouts, navigation structures, component designs
</item>
<item><strong>Architecture diagrams</strong> — system components, data flow, relationship maps
</item>
<item><strong>Side-by-side visual comparisons</strong> — comparing two layouts, two color schemes, two design directions
</item>
<item><strong>Design polish</strong> — when the question is about look and feel, spacing, visual hierarchy
</item>
<item><strong>Spatial relationships</strong> — state machines, flowcharts, entity relationships rendered as diagrams
</item>
</list>
<p><strong>Use the terminal</strong> when the content is text or tabular:</p>
<list><item><strong>Requirements and scope questions</strong> — "what does X mean?", "which features are in scope?"
</item>
<item><strong>Conceptual A/B/C choices</strong> — picking between approaches described in words
</item>
<item><strong>Tradeoff lists</strong> — pros/cons, comparison tables
</item>
<item><strong>Technical decisions</strong> — API design, data modeling, architectural approach selection
</item>
<item><strong>Clarifying questions</strong> — anything where the answer is words, not a visual preference
</item>
</list>
<p>A question <em>about</em> a UI topic is not automatically a visual question. "What kind of wizard do you want?" is conceptual — use the terminal. "Which of these wizard layouts feels right?" is visual — use the browser.</p>
</section>
<section><title>How It Works</title>
<p>The server watches a directory for HTML files and serves the newest one to the browser. You write HTML content to <code>screen_dir</code>, the user sees it in their browser and can click to select options. Selections are recorded to <code>state_dir/events</code> that you read on your next turn.</p>
<p><strong>Content fragments vs full documents:</strong> If your HTML file starts with <code>&lt;!DOCTYPE</code> or <code>&lt;html</code>, the server serves it as-is (just injects the helper script). Otherwise, the server automatically wraps your content in the frame template — adding the header, CSS theme, connection status, and all interactive infrastructure. <strong>Write content fragments by default.</strong> Only write full documents when you need complete control over the page.</p>
</section>
<section><title>Starting a Session</title>
<code lang="bash"><![CDATA[# Start AFTER the user approves the companion. --open auto-opens their browser on
# the first screen; --project-dir persists mockups and enables same-port restart.
bash scripts/start-server.sh --project-dir /path/to/project --open

# Returns: {"type":"server-started","port":52341,
#           "url":"http://localhost:52341/?key=ab12…",
#           "screen_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/content",
#           "state_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/state"}
]]></code><p>Save <code>screen_dir</code> and <code>state_dir</code> from the response. With <code>--open</code>, the browser opens itself when you push the first screen — you don't need to ask the user to open it, but still share the URL as a fallback (headless/remote setups won't auto-open).</p>
<p><strong>The URL contains a session key (<code>?key=…</code>).</strong> The server rejects any request
without it, so always give the user the <strong>complete</strong> URL from the <code>url</code> field —
never strip the query string, and never hand out a bare <code>http://host:port</code>. The
key gates HTTP and WebSocket access so a stray browser tab or another machine on
the network can't read the screens or inject events. After the first load the
browser remembers the key via a cookie, so reloads and <code>/files/*</code> assets work
without repeating it.</p>
<p><strong>Finding connection info:</strong> The server writes its startup JSON to <code>$STATE_DIR/server-info</code>. If you launched the server in the background and didn't capture stdout, read that file to get the URL and port. When using <code>--project-dir</code>, check <code>&lt;project&gt;/.bbq/brainstorm/</code> for the session directory.</p>
<p><strong>Note:</strong> Pass the project root as <code>--project-dir</code> so mockups persist in <code>.bbq/brainstorm/</code> and survive server restarts. Without it, files go to <code>/tmp</code> and get cleaned up. Remind the user to add <code>.bbq/</code> to <code>.gitignore</code> if it's not already there.</p>
<p><strong>Opening the URL manually:</strong> Use the complete URL, including its session key.</p>
<platform os="macos"><p>Run <code>open "$url"</code>.</p></platform>
<platform os="linux"><p>Run <code>xdg-open "$url"</code> in a desktop session.</p></platform>
<platform os="windows"><p>In PowerShell, run <code>Start-Process $url</code>.</p></platform>
<p><strong>Launching the server by harness:</strong></p>
<p><strong>Claude Code:</strong></p>
<code lang="bash"><![CDATA[# Default mode works — the script backgrounds the server itself.
bash scripts/start-server.sh --project-dir /path/to/project --open
]]></code><platform os="windows"><p>The script detects the platform and switches to foreground mode. Foreground mode blocks the tool call. Use <code>run_in_background: true</code> on the Bash tool call so the server survives across conversation turns, then read <code>$STATE_DIR/server-info</code> on the next turn to get the URL and port.</p></platform>
<p><strong>Codex:</strong></p>
<code lang="bash"><![CDATA[# Codex reaps background processes. The script auto-detects CODEX_CI and
# switches to foreground mode. Run it normally — no extra flags needed.
bash scripts/start-server.sh --project-dir /path/to/project --open
]]></code><p><strong>Gemini CLI:</strong></p>
<code lang="bash"><![CDATA[# Use --foreground and set is_background: true on your shell tool call
# so the process survives across turns
bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
]]></code><p><strong>Copilot CLI:</strong></p>
<code lang="bash"><![CDATA[# Start it with Copilot CLI's non-blocking/background shell mechanism so the
# server survives across turns. Keep --foreground so the harness, not the
# script, owns backgrounding. The launcher is a .sh, so invoke it via bash.
bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
]]></code><platform os="windows"><p>On Copilot CLI, call Git Bash's <code>bash.exe</code> from PowerShell.</p></platform>
<p><strong>Other environments:</strong> The server must keep running in the background across conversation turns. If your environment reaps detached processes, use <code>--foreground</code> and launch the command with your platform's background execution mechanism.</p>
<p>If the URL is unreachable from your browser (common in remote/containerized setups), bind a non-loopback host:</p>
<code lang="bash"><![CDATA[bash scripts/start-server.sh \
  --project-dir /path/to/project \
  --host 0.0.0.0 \
  --url-host localhost
]]></code><p>Use <code>--url-host</code> to control what hostname is printed in the returned URL JSON.</p>
</section>
<section><title>Process checks</title>
<platform os="macos"><p>To inspect the recorded PID, run <code>ps -ww -p "$pid" -o command=</code>. To find a PID, run <code>ps -A -o pid=,command=</code>. To check a TCP listener, run <code>lsof -nP -iTCP:"$port" -sTCP:LISTEN</code>. macOS does not have Linux's <code>/proc</code> filesystem.</p></platform>
<platform os="linux"><p>Read <code>/proc/$pid/cmdline</code> when it is available. Otherwise use <code>ps -ww -p "$pid" -o command=</code>.</p></platform>
<p>Always use <code>stop-server.sh</code> to stop a session. A matching process name or listener alone does not identify the server instance.</p>
</section>
<section><title>The Loop</title>
<steps><item><p><strong>Check server is alive</strong>, then <strong>write HTML</strong> to a new file in <code>screen_dir</code>:</p>
<list><item><strong>Required: confirm the server is alive before referring to the URL or pushing a screen.</strong> Check that <code>$STATE_DIR/server-info</code> exists and <code>$STATE_DIR/server-stopped</code> does not. If it has shut down, restart it with <code>start-server.sh</code> using the <strong>same <code>--project-dir</code></strong> — it reuses the same port, so the user's open tab reconnects on its own (it shows a "paused" overlay while the server is down) and you don't need to send a new URL. The server auto-exits after 4 hours idle (configurable with <code>--idle-timeout-minutes</code>).
</item>
<item>Use semantic filenames: <code>platform.html</code>, <code>visual-style.html</code>, <code>layout.html</code>
</item>
<item><strong>Never reuse filenames</strong> — each screen gets a fresh file
</item>
<item>Use your file-creation tool — <strong>never use cat/heredoc</strong> (dumps noise into terminal)
</item>
<item>Server automatically serves the newest file
</item>
</list>
</item>
<item><p><strong>Tell user what to expect and end your turn:</strong></p>
<list><item>Remind them of the URL (every step, not just first)
</item>
<item>Give a brief text summary of what's on screen (e.g., "Showing 3 layout options for the homepage")
</item>
<item>Ask them to respond in the terminal: "Take a look and let me know what you think. Click to select an option if you'd like."
</item>
</list>
</item>
<item><p><strong>On your next turn</strong> — after the user responds in the terminal:</p>
<list><item>Read <code>$STATE_DIR/events</code> if it exists — this contains the user's browser interactions (clicks, selections) as JSON lines
</item>
<item>Merge with the user's terminal text to get the full picture
</item>
<item>The terminal message is the primary feedback; <code>state_dir/events</code> provides structured interaction data
</item>
</list>
</item>
<item><p><strong>Iterate or advance</strong> — if feedback changes current screen, write a new file (e.g., <code>layout-v2.html</code>). Only move to the next question when the current step is validated.</p>
</item>
<item><p><strong>Unload when returning to terminal</strong> — when the next step doesn't need the browser (e.g., a clarifying question, a tradeoff discussion), push a waiting screen to clear the stale content:</p>
<code lang="html"><![CDATA[<!-- filename: waiting.html (or waiting-2.html, etc.) -->
<div style="display:flex;align-items:center;justify-content:center;min-height:60vh">
  <p class="subtitle">Continuing in terminal...</p>
</div>
]]></code><p>This prevents the user from staring at a resolved choice while the conversation has moved on. When the next visual question comes up, push a new content file as usual.</p>
</item>
<item><p>Repeat until done.</p>
</item>
</steps>
</section>
<section><title>Writing Content Fragments</title>
<p>Write just the content that goes inside the page. The server wraps it in the frame template automatically (header, theme CSS, connection status, and all interactive infrastructure).</p>
<p><strong>Minimal example:</strong></p>
<code lang="html"><![CDATA[<h2>Which layout works better?</h2>
<p class="subtitle">Consider readability and visual hierarchy</p>

<div class="options">
  <div class="option" data-choice="a" onclick="toggleSelect(this)">
    <div class="letter">A</div>
    <div class="content">
      <h3>Single Column</h3>
      <p>Clean, focused reading experience</p>
    </div>
  </div>
  <div class="option" data-choice="b" onclick="toggleSelect(this)">
    <div class="letter">B</div>
    <div class="content">
      <h3>Two Column</h3>
      <p>Sidebar navigation with main content</p>
    </div>
  </div>
</div>
]]></code><p>That's it. No <code>&lt;html&gt;</code>, no CSS, no <code>&lt;script&gt;</code> tags needed. The server provides all of that.</p>
</section>
<section><title>CSS Classes Available</title>
<p>The frame template provides these CSS classes for your content:</p>
<section><title>Options (A/B/C choices)</title>
<code lang="html"><![CDATA[<div class="options">
  <div class="option" data-choice="a" onclick="toggleSelect(this)">
    <div class="letter">A</div>
    <div class="content">
      <h3>Title</h3>
      <p>Description</p>
    </div>
  </div>
</div>
]]></code><p><strong>Multi-select:</strong> Add <code>data-multiselect</code> to the container to let users select multiple options. Each click toggles the item's selected styling.</p>
<code lang="html"><![CDATA[<div class="options" data-multiselect>
  <!-- same option markup — users can select/deselect multiple -->
</div>
]]></code></section>
<section><title>Cards (visual designs)</title>
<code lang="html"><![CDATA[<div class="cards">
  <div class="card" data-choice="design1" onclick="toggleSelect(this)">
    <div class="card-image"><!-- mockup content --></div>
    <div class="card-body">
      <h3>Name</h3>
      <p>Description</p>
    </div>
  </div>
</div>
]]></code></section>
<section><title>Mockup container</title>
<code lang="html"><![CDATA[<div class="mockup">
  <div class="mockup-header">Preview: Dashboard Layout</div>
  <div class="mockup-body"><!-- your mockup HTML --></div>
</div>
]]></code></section>
<section><title>Split view (side-by-side)</title>
<code lang="html"><![CDATA[<div class="split">
  <div class="mockup"><!-- left --></div>
  <div class="mockup"><!-- right --></div>
</div>
]]></code></section>
<section><title>Pros/Cons</title>
<code lang="html"><![CDATA[<div class="pros-cons">
  <div class="pros"><h4>Pros</h4><ul><li>Benefit</li></ul></div>
  <div class="cons"><h4>Cons</h4><ul><li>Drawback</li></ul></div>
</div>
]]></code></section>
<section><title>Mock elements (wireframe building blocks)</title>
<code lang="html"><![CDATA[<div class="mock-nav">Logo | Home | About | Contact</div>
<div style="display: flex;">
  <div class="mock-sidebar">Navigation</div>
  <div class="mock-content">Main content area</div>
</div>
<button class="mock-button">Action Button</button>
<input class="mock-input" placeholder="Input field">
<div class="placeholder">Placeholder area</div>
]]></code></section>
<section><title>Typography and sections</title>
<list><item><code>h2</code> — page title
</item>
<item><code>h3</code> — section heading
</item>
<item><code>.subtitle</code> — secondary text below title
</item>
<item><code>.section</code> — content block with bottom margin
</item>
<item><code>.label</code> — small uppercase label text
</item>
</list>
</section>
</section>
<section><title>Browser Events Format</title>
<p>When the user clicks options in the browser, their interactions are recorded to <code>$STATE_DIR/events</code> (one JSON object per line). The file is cleared automatically when you push a new screen.</p>
<code lang="jsonl"><![CDATA[{"type":"click","choice":"a","text":"Option A - Simple Layout","timestamp":1706000101}
{"type":"click","choice":"c","text":"Option C - Complex Grid","timestamp":1706000108}
{"type":"click","choice":"b","text":"Option B - Hybrid","timestamp":1706000115}
]]></code><p>The full event stream shows the user's exploration path — they may click multiple options before settling. The last <code>choice</code> event is typically the final selection, but the pattern of clicks can reveal hesitation or preferences worth asking about.</p>
<p>If <code>$STATE_DIR/events</code> doesn't exist, the user didn't interact with the browser — use only their terminal text.</p>
</section>
<section><title>Design Tips</title>
<list><item><strong>Scale fidelity to the question</strong> — wireframes for layout, polish for polish questions
</item>
<item><strong>Explain the question on each page</strong> — "Which layout feels more professional?" not just "Pick one"
</item>
<item><strong>Iterate before advancing</strong> — if feedback changes current screen, write a new version
</item>
<item><strong>2-4 options max</strong> per screen
</item>
<item><strong>Use real content when it matters</strong> — for a photography portfolio, use actual images (Unsplash). Placeholder content obscures design issues.
</item>
<item><strong>Keep mockups simple</strong> — focus on layout and structure, not pixel-perfect design
</item>
</list>
</section>
<section><title>File Naming</title>
<list><item>Use semantic names: <code>platform.html</code>, <code>visual-style.html</code>, <code>layout.html</code>
</item>
<item>Never reuse filenames — each screen must be a new file
</item>
<item>For iterations: append version suffix like <code>layout-v2.html</code>, <code>layout-v3.html</code>
</item>
<item>Server serves newest file by modification time
</item>
</list>
</section>
<section><title>Cleaning Up</title>
<code lang="bash"><![CDATA[bash scripts/stop-server.sh $SESSION_DIR
]]></code><p>If the session used <code>--project-dir</code>, mockup files persist in <code>.bbq/brainstorm/</code> for later reference. Only <code>/tmp</code> sessions get deleted on stop.</p>
</section>
<section><title>Reference</title>
<list><item>Frame template (CSS reference): <code>scripts/frame-template.html</code>
</item>
<item>Helper script (client-side): <code>scripts/helper.js</code>
</item>
</list>

</section>
</section>
</document>
