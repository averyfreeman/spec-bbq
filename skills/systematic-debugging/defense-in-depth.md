# Defense In Depth

## Root

### Document

#### Overview

One validation check feels enough when fixing invalid-data bugs, but other code paths, refactors, or mocks can bypass it. Validate at every layer data passes through to make the bug structurally impossible.

#### Why

Single validation says "we fixed the bug". Multiple layers say "we made the bug impossible". Entry validation catches most bugs, business logic catches edge cases, environment guards prevent context-specific dangers, and debug logging aids forensics when other layers fail.

#### Layers

##### Entry Point Validation

- **lang: ts:** function createProject(name: string, workingDirectory: string) { if (!workingDirectory || workingDirectory.trim() === '') { throw new Error('workingDirectory cannot be empty'); } if (!existsSync(workingDirectory)) { throw new Error(`workingDirectory does not exist: ${workingDirectory}`); } if (!statSync(workingDirectory).isDirectory()) { throw new Error(`workingDirectory is not a directory: ${workingDirectory}`); } // ... proceed }
##### Business Logic Validation

- **lang: ts:** function initializeWorkspace(projectDir: string, sessionId: string) { if (!projectDir) { throw new Error('projectDir required for workspace initialization'); } // ... proceed }
##### Environment Guards

- **lang: ts:** async function gitInit(directory: string) { // In tests, refuse git init outside temp directories if (process.env.NODE_ENV === 'test') { const normalized = normalize(resolve(directory)); const tmpDir = normalize(resolve(tmpdir())); if (!normalized.startsWith(tmpDir)) { throw new Error(`Refusing git init outside temp dir during tests: ${directory}`); } } // ... proceed }
##### Debug Instrumentation

- **lang: ts:** async function gitInit(directory: string) { const stack = new Error().stack; logger.debug('About to git init', { directory, cwd: process.cwd(), stack }); // ... proceed }
#### Applying

##### 1.

Trace the data flow to find where the bad value starts and where code uses it.

##### 2.

Map every checkpoint the data passes through.

##### 3.

Add validation at each layer: entry, business logic, environment, and debug.

##### 4.

Test each layer by bypassing Layer 1 and confirming Layer 2 catches it.

#### Session Example

Bug: empty projectDir caused git init in source code. Flow: test setup produced empty string, Project.create(name, '') accepted it, WorkspaceManager.createWorkspace('') forwarded it, and git init ran in process.cwd().

Four layers added: Layer 1 Project.create() validates non-empty, existing, writable directory. Layer 2 WorkspaceManager validates non-empty projectDir. Layer 3 WorktreeManager refuses git init outside tmpdir in tests. Layer 4 logs stack trace before git init. Result: all 1847 tests passed and the bug became impossible to reproduce.

#### Insight

All four layers were necessary. Different code paths bypassed entry validation, mocks bypassed business logic checks, platform edge cases needed environment guards, and debug logging exposed structural misuse. Never stop at one validation point.
