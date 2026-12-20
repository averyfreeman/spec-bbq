---
name: prototype
description: Build a throwaway prototype to answer a design question. Use when testing a state model or logic, or exploring UI directions.
---

# Prototype

## Overview

A prototype is throwaway code that answers one design question. The question determines the format.

## Branches

- **question: Does this logic or state model feel right?; ref: LOGIC.md:** Build one shareable HTML file with free-play buttons and tabbed guided walkthroughs. Push the state machine through edge cases that are hard to evaluate on paper. Non-developers must be able to run it.
- **question: What should this look like?; ref: UI.md:** Build several radically different UI variations on one route. Switch between them with a URL search param and a floating bottom bar.
Getting the branch wrong wastes the prototype. If the question is ambiguous and the user is unavailable, match the surrounding code (backend module uses LOGIC.md, page or component uses UI.md) and state the assumption at the top of the prototype.

## Rules

### Rule: Throwaway and clearly marked

Place prototype code near the module or page it targets so context stays clear. Name it so any reader sees it is a prototype, not production code. For throwaway UI routes, follow the project's existing routing convention. Do not invent a new top-level structure.

### Rule: Trivial to run

Start a UI prototype with one task-runner command (pnpm <name>, python <path>, bun <path>). Deliver a logic demo as one HTML file the user double-clicks.

### Rule: No persistence by default

Keep state in memory. Persistence is what the prototype tests, not a dependency. If the question explicitly tests a database, use a scratch DB or a local file clearly named "PROTOTYPE, wipe me".

### Rule: Skip the polish

Write no tests, no abstractions, and no error handling beyond keeping the prototype runnable. Learn fast.

### Rule: Surface the state

Print or render the full relevant state after every action (logic) or variant switch (UI) so changes stay visible.

### Rule: Capture when done

Fold validated decisions into real code. Commit the prototype itself as a primary source to a throwaway branch out of main, and leave a link to that branch on the implementation issue. Record the verdict and the question it settled in the issue or a commit. Main keeps only the validated decision.
