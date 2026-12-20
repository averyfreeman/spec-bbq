# Phase Boundaries

## Root

### Document

#### Overview

A phase is a chunk of work inside a session, such as grilling, implementation, or QA. A phase ends when you feel done with that chunk.

The phase boundary is the gap between two phases. Make context transition choices only at a boundary. Mid-phase, either continue or split remaining work into subagents. Compacting mid-phase makes the agent lose the thread.

#### Options

- **Continue:** Stay in this session with no context switch.
- **/clear:** Empty the context window and start from nothing.
- **/handoff:** Write a portable markdown file and seed another session with it.
- **Subagent:** Send the task to its own context window and receive a report.
- **/compact:** Compress this context and seed a fresh session with the summary.
#### Decision Tree

##### 1.

Answer yes if the next phase needs this phase as a primary source, or if you have enough smart zone (https://www.aihero.dev/ai-coding-dictionary/smart-zone, about 150k tokens) for the next phase to fit. Grilling to implementation is the standard yes because implementation needs the reasoning verbatim. Continue costs nothing and loses nothing, so rule it out first.

##### 2.

If the exploration, decisions, and dead ends are disposable, run /clear. It takes no time, returns the whole window, and leaves the old session resumable.

Clearing relevant context is a one-way mistake. You lose the why behind what you built, and reading the diff back will not restore it.

##### 3.

Use /handoff only for portability when you are swapping to a new harness (Claude to Codex), moving to a new directory or repo, sending work to a colleague, or forking a side task found mid-phase. If nothing is traveling, skip /handoff.

##### 4.

If the task is tightly scoped and needs no steering, send it to a subagent and leave this session untouched. Automated review is the standard case because the agent reads the diff and reports back without your input.

##### 5.

When context is relevant, the harness and directory stay the same, and you must stay in the loop, run /compact with an instruction (such as "/compact we're going to QA this area") so the summary keeps what the next phase needs.

Treat /compact as the default fallback, not the first choice. The four questions above it are cheaper or more precise. Starting with /compact risks a fresh session that is confidently wrong about a flattened decision.

#### Sources

Every move except Continue turns a primary source into a secondary source by replacing the session with a summary:

Question 1 comes first because you should pay that lossiness only when staying costs more than it saves.

**title: Judgment calls:** These questions require judgment, and the same boundary can go different ways on different days. Ask them in order at the boundary rather than mid-work.
