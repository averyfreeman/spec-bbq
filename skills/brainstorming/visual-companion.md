<document id="visual-companion">
<platforms><platform os="macos"/><platform os="linux"/><platform os="windows"/></platforms>
<overview>
<p>Browser-based visual companion for showing mockups, diagrams, and options during brainstorming.</p>
</overview>
<section id="when-to-use" title="When to use">
<p>Decide per question, not per session. Ask whether the user will understand the question better by seeing it than by reading it.</p>
<channels>
<channel name="browser" when="The content itself is visual">UI mockups (wireframes, layouts, navigation, components), architecture diagrams (components, data flow, relationship maps), side-by-side visual comparisons (layouts, color schemes, design directions), design polish (look and feel, spacing, visual hierarchy), and spatial diagrams (state machines, flowcharts, entity relationships).</channel>
<channel name="terminal" when="The content is text or tabular">Requirements and scope questions, conceptual A/B/C choices described in words, tradeoff lists and pros/cons tables, technical decisions (API design, data modeling, architecture choices), and clarifying questions answered in words.</channel>
</channels>
<p>A question about a UI topic is not automatically visual. "What kind of wizard do you want?" belongs in the terminal. "Which of these wizard layouts feels right?" belongs in the browser.</p>
</section>
<section id="how-it-works" title="How it works">
<p>The server watches screen_dir for HTML files and serves the newest one to the browser. Clicks and selections write to state_dir/events for you to read on your next turn.</p>
<p>Write content fragments by default. The server wraps fragments in its frame template with header, theme CSS, connection status, and interactive scripts. If a file starts with &lt;!DOCTYPE or &lt;html, the server serves it as-is and injects only the helper script. Use full documents only when you need complete page control.</p>
</section>
<section id="starting" title="Starting a session">
<snippet lang="bash"><![CDATA[# Start AFTER the user approves the companion. --open auto-opens their browser on
# the first screen; --project-dir persists mockups and enables same-port restart.
bash scripts/start-server.sh --project-dir /path/to/project --open

# Returns: {"type":"server-started","port":52341,
#           "url":"http://localhost:52341/?key=ab12…",
#           "screen_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/content",
#           "state_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/state"}
]]></snippet>
<p>Save screen_dir and state_dir from the JSON response. With --open, the browser opens on the first screen, but still share the URL as a fallback for headless or remote setups.</p>
<p>Always give the user the complete URL including the ?key=… query string, never a bare http://host:port. The server rejects HTTP and WebSocket requests without the session key. After the first load, a cookie preserves the key for reloads and /files/* assets.</p>
<p>The server writes startup JSON to $STATE_DIR/server-info. Read that file if you launched in the background without capturing stdout. With --project-dir, session files persist in &lt;project&gt;/.bbq/brainstorm/ across restarts. Without it, files go to /tmp and get cleaned up. Remind the user to add .bbq/ to .gitignore if needed.</p>
<manual-open title="Opening the URL manually (use the complete URL with session key)">
<platform os="macos">Run open "$url".</platform>
<platform os="linux">Run xdg-open "$url" in a desktop session.</platform>
<platform os="windows">In PowerShell, run Start-Process $url.</platform>
</manual-open>
<harnesses title="Launching by harness">
<harness name="Claude Code">
<snippet lang="bash"><![CDATA[# Default mode works: the script backgrounds the server itself.
bash scripts/start-server.sh --project-dir /path/to/project --open
]]></snippet>
<platform os="windows">The script switches to foreground mode on Windows, which blocks the tool call. Set run_in_background: true on the Bash tool call so the server survives across turns, then read $STATE_DIR/server-info on the next turn.</platform>
</harness>
<harness name="Codex">
<snippet lang="bash"><![CDATA[# Codex reaps background processes. The script detects CODEX_CI and
# switches to foreground mode automatically. Run normally with no extra flags.
bash scripts/start-server.sh --project-dir /path/to/project --open
]]></snippet>
</harness>
<harness name="Gemini CLI">
<snippet lang="bash"><![CDATA[# Use --foreground and set is_background: true on your shell tool call.
bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
]]></snippet>
</harness>
<harness name="Copilot CLI">
<snippet lang="bash"><![CDATA[# Use Copilot CLI's non-blocking/background shell mechanism with --foreground.
bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
]]></snippet>
<platform os="windows">On Copilot CLI, invoke Git Bash's bash.exe from PowerShell.</platform>
</harness>
<harness name="Other environments">If your environment reaps detached processes, pass --foreground and launch it with your platform's background execution mechanism.</harness>
</harnesses>
<p>In remote or containerized setups where localhost is unreachable, bind a non-loopback host and use --url-host to control the printed URL hostname:</p>
<snippet lang="bash"><![CDATA[bash scripts/start-server.sh \
  --project-dir /path/to/project \
  --host 0.0.0.0 \
  --url-host localhost
]]></snippet>
</section>
<section id="process-checks" title="Process checks">
<platform os="macos">Inspect a PID with ps -ww -p "$pid" -o command=. Find a PID with ps -A -o pid=,command=. Check a TCP listener with lsof -nP -iTCP:"$port" -sTCP:LISTEN. macOS has no /proc filesystem.</platform>
<platform os="linux">Read /proc/$pid/cmdline when available. Otherwise run ps -ww -p "$pid" -o command=.</platform>
<p>Always stop sessions with stop-server.sh. A matching process name or listener alone does not identify the server instance.</p>
</section>
<section id="the-loop" title="The loop">
<steps>
<step n="1" name="Check server and write HTML">Confirm $STATE_DIR/server-info exists and $STATE_DIR/server-stopped does not before pushing a screen or sharing the URL. If stopped, restart start-server.sh with the same --project-dir so it reuses the same port and reconnects the open tab automatically (it auto-exits after 4 hours idle, configurable with --idle-timeout-minutes). Write a new file in screen_dir with a semantic name (platform.html, visual-style.html, layout.html). Never reuse filenames, and use your file-creation tool instead of cat or heredoc. The server serves the newest file.</step>
<step n="2" name="Guide the user and end your turn">Share the URL on every step, give a short summary of what is on screen, and ask the user to reply in the terminal (for example: "Take a look and let me know what you think. Click to select an option if you'd like.").</step>
<step n="3" name="Read events on the next turn">Read $STATE_DIR/events if it exists (JSON lines of clicks and selections) and merge it with the user's terminal message. Treat terminal text as primary feedback and state_dir/events as structured interaction data.</step>
<step n="4" name="Iterate or advance">If feedback changes the screen, write a new versioned file such as layout-v2.html. Advance only after validating the current step.</step>
<step n="5" name="Clear stale screens">When the next step belongs in the terminal, push a waiting screen so the user does not stare at a resolved choice:</step>
</steps>
<snippet lang="html"><![CDATA[<!-- filename: waiting.html (or waiting-2.html, etc.) -->
<div style="display:flex;align-items:center;justify-content:center;min-height:60vh">
  <p class="subtitle">Continuing in terminal...</p>
</div>
]]></snippet>
<p>Repeat until brainstorming is complete.</p>
</section>
<section id="fragments" title="Writing content fragments">
<p>Write only the inner page content. No &lt;html&gt;, CSS, or &lt;script&gt; tags are needed.</p>
<snippet lang="html"><![CDATA[<h2>Which layout works better?</h2>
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
]]></snippet>
</section>
<section id="css-classes" title="CSS classes available">
<snippet lang="html" label="Options (add data-multiselect on .options for multi-select)"><![CDATA[<div class="options" data-multiselect>
  <div class="option" data-choice="a" onclick="toggleSelect(this)">
    <div class="letter">A</div>
    <div class="content"><h3>Title</h3><p>Description</p></div>
  </div>
</div>
]]></snippet>
<snippet lang="html" label="Cards (visual designs)"><![CDATA[<div class="cards">
  <div class="card" data-choice="design1" onclick="toggleSelect(this)">
    <div class="card-image"><!-- mockup content --></div>
    <div class="card-body"><h3>Name</h3><p>Description</p></div>
  </div>
</div>
]]></snippet>
<snippet lang="html" label="Mockup container and split view"><![CDATA[<div class="split">
  <div class="mockup">
    <div class="mockup-header">Preview: Dashboard Layout</div>
    <div class="mockup-body"><!-- left --></div>
  </div>
  <div class="mockup"><!-- right --></div>
</div>
]]></snippet>
<snippet lang="html" label="Pros/cons"><![CDATA[<div class="pros-cons">
  <div class="pros"><h4>Pros</h4><ul><li>Benefit</li></ul></div>
  <div class="cons"><h4>Cons</h4><ul><li>Drawback</li></ul></div>
</div>
]]></snippet>
<snippet lang="html" label="Wireframe mock elements"><![CDATA[<div class="mock-nav">Logo | Home | About | Contact</div>
<div style="display: flex;">
  <div class="mock-sidebar">Navigation</div>
  <div class="mock-content">Main content area</div>
</div>
<button class="mock-button">Action Button</button>
<input class="mock-input" placeholder="Input field">
<div class="placeholder">Placeholder area</div>
]]></snippet>
<typography>
<class name="h2">Page title</class>
<class name="h3">Section heading</class>
<class name=".subtitle">Secondary text below title</class>
<class name=".section">Content block with bottom margin</class>
<class name=".label">Small uppercase label text</class>
</typography>
</section>
<section id="events" title="Browser events format">
<p>Clicks are appended to $STATE_DIR/events as JSON lines and cleared automatically when you push a new screen. If the file does not exist, rely only on terminal text.</p>
<snippet lang="jsonl"><![CDATA[{"type":"click","choice":"a","text":"Option A - Simple Layout","timestamp":1706000101}
{"type":"click","choice":"c","text":"Option C - Complex Grid","timestamp":1706000108}
{"type":"click","choice":"b","text":"Option B - Hybrid","timestamp":1706000115}
]]></snippet>
<p>The last choice event is usually the final selection, while earlier clicks can reveal hesitation worth asking about.</p>
</section>
<section id="tips" title="Design tips and file naming">
<tips>
<tip>Scale fidelity to the question: wireframes for layout, polish for polish.</tip>
<tip>State the question on each page (such as "Which layout feels more professional?"), not just "Pick one".</tip>
<tip>Keep 2-4 options per screen, keep mockups simple, and use real content (such as Unsplash images for a photography portfolio) when placeholders hide design flaws.</tip>
<tip>Use semantic filenames (platform.html, visual-style.html, layout.html), never reuse a filename, and append version suffixes (layout-v2.html, layout-v3.html) for iterations. The server serves the newest file by modification time.</tip>
</tips>
</section>
<section id="cleanup" title="Cleaning up and references">
<snippet lang="bash"><![CDATA[bash scripts/stop-server.sh $SESSION_DIR
]]></snippet>
<p>Sessions started with --project-dir keep mockups in .bbq/brainstorm/. Only /tmp sessions are deleted on stop.</p>
<references>
<ref name="Frame template (CSS reference)" path="scripts/frame-template.html"/>
<ref name="Helper script (client-side)" path="scripts/helper.js"/>
</references>
</section>
</document>
