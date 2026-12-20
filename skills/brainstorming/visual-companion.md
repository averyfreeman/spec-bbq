# Visual Companion

## Root

### Document

#### Overview

Browser-based visual companion for showing mockups, diagrams, and options during brainstorming.

#### When to use

Decide per question, not per session. Ask whether the user will understand the question better by seeing it than by reading it.

##### Channels

- **browser:** UI mockups (wireframes, layouts, navigation, components), architecture diagrams (components, data flow, relationship maps), side-by-side visual comparisons (layouts, color schemes, design directions), design polish (look and feel, spacing, visual hierarchy), and spatial diagrams (state machines, flowcharts, entity relationships). (when: The content itself is visual)
- **terminal:** Requirements and scope questions, conceptual A/B/C choices described in words, tradeoff lists and pros/cons tables, technical decisions (API design, data modeling, architecture choices), and clarifying questions answered in words. (when: The content is text or tabular)
A question about a UI topic is not automatically visual. "What kind of wizard do you want?" belongs in the terminal. "Which of these wizard layouts feels right?" belongs in the browser.

#### How it works

The server watches screen_dir for HTML files and serves the newest one to the browser. Clicks and selections write to state_dir/events for you to read on your next turn.

Write content fragments by default. The server wraps fragments in its frame template with header, theme CSS, connection status, and interactive scripts. If a file starts with <!DOCTYPE or <html, the server serves it as-is and injects only the helper script. Use full documents only when you need complete page control.

#### Starting a session

- **lang: bash:** # Start AFTER the user approves the companion. --open auto-opens their browser on # the first screen; --project-dir persists mockups and enables same-port restart. bash scripts/start-server.sh --project-dir /path/to/project --open # Returns: {"type":"server-started","port":52341, # "url":"http://localhost:52341/?key=ab12…", # "screen_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/content", # "state_dir":"/path/to/project/.bbq/brainstorm/12345-1706000000/state"}
Save screen_dir and state_dir from the JSON response. With --open, the browser opens on the first screen, but still share the URL as a fallback for headless or remote setups.

Always give the user the complete URL including the ?key=… query string, never a bare http://host:port. The server rejects HTTP and WebSocket requests without the session key. After the first load, a cookie preserves the key for reloads and /files/* assets.

The server writes startup JSON to $STATE_DIR/server-info. Read that file if you launched in the background without capturing stdout. With --project-dir, session files persist in <project>/.bbq/brainstorm/ across restarts. Without it, files go to /tmp and get cleaned up. Remind the user to add .bbq/ to .gitignore if needed.

##### Opening the URL manually (use the complete URL with session key)

##### Launching by harness

###### Claude Code

- **lang: bash:** # Default mode works: the script backgrounds the server itself. bash scripts/start-server.sh --project-dir /path/to/project --open
###### Codex

- **lang: bash:** # Codex reaps background processes. The script detects CODEX_CI and # switches to foreground mode automatically. Run normally with no extra flags. bash scripts/start-server.sh --project-dir /path/to/project --open
###### Gemini CLI

- **lang: bash:** # Use --foreground and set is_background: true on your shell tool call. bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
###### Copilot CLI

- **lang: bash:** # Use Copilot CLI's non-blocking/background shell mechanism with --foreground. bash scripts/start-server.sh --project-dir /path/to/project --open --foreground
- **Other environments:** If your environment reaps detached processes, pass --foreground and launch it with your platform's background execution mechanism.
In remote or containerized setups where localhost is unreachable, bind a non-loopback host and use --url-host to control the printed URL hostname:

- **lang: bash:** bash scripts/start-server.sh \ --project-dir /path/to/project \ --host 0.0.0.0 \ --url-host localhost
#### Process checks

Always stop sessions with stop-server.sh. A matching process name or listener alone does not identify the server instance.

#### The loop

1. Confirm $STATE_DIR/server-info exists and $STATE_DIR/server-stopped does not before pushing a screen or sharing the URL. If stopped, restart start-server.sh with the same --project-dir so it reuses the same port and reconnects the open tab automatically (it auto-exits after 4 hours idle, configurable with --idle-timeout-minutes). Write a new file in screen_dir with a semantic name (platform.html, visual-style.html, layout.html). Never reuse filenames, and use your file-creation tool instead of cat or heredoc. The server serves the newest file.
2. Share the URL on every step, give a short summary of what is on screen, and ask the user to reply in the terminal (for example: "Take a look and let me know what you think. Click to select an option if you'd like.").
3. Read $STATE_DIR/events if it exists (JSON lines of clicks and selections) and merge it with the user's terminal message. Treat terminal text as primary feedback and state_dir/events as structured interaction data.
4. If feedback changes the screen, write a new versioned file such as layout-v2.html. Advance only after validating the current step.
5. When the next step belongs in the terminal, push a waiting screen so the user does not stare at a resolved choice:

- **lang: html:** <!-- filename: waiting.html (or waiting-2.html, etc.) --> <div style="display:flex;align-items:center;justify-content:center;min-height:60vh"> <p class="subtitle">Continuing in terminal...</p> </div>
Repeat until brainstorming is complete.

#### Writing content fragments

Write only the inner page content. No <html>, CSS, or <script> tags are needed.

- **lang: html:** <h2>Which layout works better?</h2> <p class="subtitle">Consider readability and visual hierarchy</p> <div class="options"> <div class="option" data-choice="a" onclick="toggleSelect(this)"> <div class="letter">A</div> <div class="content"> <h3>Single Column</h3> <p>Clean, focused reading experience</p> </div> </div> <div class="option" data-choice="b" onclick="toggleSelect(this)"> <div class="letter">B</div> <div class="content"> <h3>Two Column</h3> <p>Sidebar navigation with main content</p> </div> </div> </div>
#### CSS classes available

- **lang: html; label: Options (add data-multiselect on .options for multi-select):** <div class="options" data-multiselect> <div class="option" data-choice="a" onclick="toggleSelect(this)"> <div class="letter">A</div> <div class="content"><h3>Title</h3><p>Description</p></div> </div> </div>
- **lang: html; label: Cards (visual designs):** <div class="cards"> <div class="card" data-choice="design1" onclick="toggleSelect(this)"> <div class="card-image"><!-- mockup content --></div> <div class="card-body"><h3>Name</h3><p>Description</p></div> </div> </div>
- **lang: html; label: Mockup container and split view:** <div class="split"> <div class="mockup"> <div class="mockup-header">Preview: Dashboard Layout</div> <div class="mockup-body"><!-- left --></div> </div> <div class="mockup"><!-- right --></div> </div>
- **lang: html; label: Pros/cons:** <div class="pros-cons"> <div class="pros"><h4>Pros</h4><ul><li>Benefit</li></ul></div> <div class="cons"><h4>Cons</h4><ul><li>Drawback</li></ul></div> </div>
- **lang: html; label: Wireframe mock elements:** <div class="mock-nav">Logo | Home | About | Contact</div> <div style="display: flex;"> <div class="mock-sidebar">Navigation</div> <div class="mock-content">Main content area</div> </div> <button class="mock-button">Action Button</button> <input class="mock-input" placeholder="Input field"> <div class="placeholder">Placeholder area</div>
##### Typography

- **h2:** Page title
- **h3:** Section heading
- **.subtitle:** Secondary text below title
- **.section:** Content block with bottom margin
- **.label:** Small uppercase label text
#### Browser events format

Clicks are appended to $STATE_DIR/events as JSON lines and cleared automatically when you push a new screen. If the file does not exist, rely only on terminal text.

- **lang: jsonl:** {"type":"click","choice":"a","text":"Option A - Simple Layout","timestamp":1706000101} {"type":"click","choice":"c","text":"Option C - Complex Grid","timestamp":1706000108} {"type":"click","choice":"b","text":"Option B - Hybrid","timestamp":1706000115}
The last choice event is usually the final selection, while earlier clicks can reveal hesitation worth asking about.

#### Design tips and file naming

##### Tips

Scale fidelity to the question: wireframes for layout, polish for polish.

State the question on each page (such as "Which layout feels more professional?"), not just "Pick one".

Keep 2-4 options per screen, keep mockups simple, and use real content (such as Unsplash images for a photography portfolio) when placeholders hide design flaws.

Use semantic filenames (platform.html, visual-style.html, layout.html), never reuse a filename, and append version suffixes (layout-v2.html, layout-v3.html) for iterations. The server serves the newest file by modification time.

#### Cleaning up and references

- **lang: bash:** bash scripts/stop-server.sh $SESSION_DIR
Sessions started with --project-dir keep mockups in .bbq/brainstorm/. Only /tmp sessions are deleted on stop.

##### References

- name: Frame template (CSS reference); path: scripts/frame-template.html
- name: Helper script (client-side); path: scripts/helper.js
