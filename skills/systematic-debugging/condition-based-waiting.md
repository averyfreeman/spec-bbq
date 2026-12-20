# Condition Based Waiting

## Root

### Document

#### Overview

Flaky tests guess timing with arbitrary delays, creating race conditions that pass locally and fail under load or in CI. Wait for the actual condition, not a guess about duration.

#### When To Use

digraph when_to_use { "Test uses setTimeout/sleep?" [shape=diamond]; "Testing timing behavior?" [shape=diamond]; "Document WHY timeout needed" [shape=box]; "Use condition-based waiting" [shape=box]; "Test uses setTimeout/sleep?" -> "Testing timing behavior?" [label="yes"]; "Testing timing behavior?" -> "Document WHY timeout needed" [label="yes"]; "Testing timing behavior?" -> "Use condition-based waiting" [label="no"]; }

Use when tests have arbitrary delays (setTimeout, sleep, time.sleep()), flake under load, time out in parallel runs, or wait for async operations.

Skip only when testing actual timing behavior (debounce or throttle intervals), and document why the timeout is needed.

#### Core Pattern

- **lang: ts:** // ❌ BEFORE: Guessing at timing await new Promise(r => setTimeout(r, 50)); const result = getResult(); expect(result).toBeDefined(); // ✅ AFTER: Waiting for condition await waitFor(() => getResult() !== undefined); const result = getResult(); expect(result).toBeDefined();
#### Quick Patterns

- scenario: Event; code: waitFor(() => events.find(e => e.type === 'DONE'))
- scenario: State; code: waitFor(() => machine.state === 'ready')
- scenario: Count; code: waitFor(() => items.length >= 5)
- scenario: File; code: waitFor(() => fs.existsSync(path))
- scenario: Complex; code: waitFor(() => obj.ready && obj.value > 10)
#### Implementation

- **lang: ts:** async function waitFor<T>( condition: () => T | undefined | null | false, description: string, timeoutMs = 5000 ): Promise<T> { const startTime = Date.now(); while (true) { const result = condition(); if (result) return result; if (Date.now() - startTime > timeoutMs) { throw new Error(`Timeout waiting for ${description} after ${timeoutMs}ms`); } await new Promise(r => setTimeout(r, 10)); // Poll every 10ms } }
- **file: condition-based-waiting-example.ts:** See this directory for domain helpers (waitForEvent, waitForEventCount, waitForEventMatch) from a real debugging session.
#### Mistakes

- problem: setTimeout(check, 1) wastes CPU; fix: Poll every 10ms.
- problem: No timeout loops forever; fix: Include a timeout with a clear error.
- problem: Caching state before the loop reads stale data; fix: Call the getter inside the loop.
#### Valid Timeout

- **lang: ts:** // Tool ticks every 100ms - need 2 ticks to verify partial output await waitForEvent(manager, 'TOOL_STARTED'); // First: wait for condition await new Promise(r => setTimeout(r, 200)); // Then: wait for timed behavior // 200ms = 2 ticks at 100ms intervals - documented and justified
Requirements: wait for the triggering condition first, base the delay on known timing, and comment why.

- **date: 2025-10-03:** Fixed 15 flaky tests across 3 files, raised pass rate from 60% to 100%, cut runtime by 40%, and eliminated race conditions.
