# Deepening

## Root

### Document

#### Overview

Safely deepen a cluster of shallow modules based on its dependencies. Uses

- **href: SKILL.md:** SKILL.md
vocabulary: module, interface, seam, adapter.

#### Dependencies

- **n: 1; name: In-process:** Pure computation, in-memory state, no I/O. Always deepenable: merge modules and test through the new interface with no adapter.
- **n: 2; name: Local-substitutable:** Dependencies with local stand-ins (PGLite for Postgres, in-memory filesystem). Deepenable when a stand-in exists. Run the stand-in in tests. Keep the seam internal with no external port.
- **n: 3; name: Remote but owned (Ports and Adapters):** Your own services over a network (microservices, internal APIs). Define a port (interface) at the seam. The deep module owns the logic and takes transport as an injected adapter: in-memory for tests, HTTP/gRPC/queue for production. Example: "Define a port at the seam, add an HTTP adapter for production and an in-memory adapter for tests, so logic sits in one deep module across a network."
- **n: 4; name: True external (Mock):** Third-party services you do not control (Stripe, Twilio). Inject an external port and pass a mock adapter in tests.
#### Seams

##### Rule: Two adapters make a real seam

One adapter means a hypothetical seam. Only add a port when at least two adapters are justified (typically production and test). A single-adapter seam is pure indirection.

##### Rule: Internal vs external seams

A deep module can use private internal seams for its own tests alongside its external seam. Never expose internal seams through the external interface just for tests.

#### Testing

##### Rule: Rule

Delete old unit tests on shallow modules once interface tests exist for the deepened module.

##### Rule: Rule

Write new tests at the deepened module's interface. The interface is the test surface.

##### Rule: Rule

Assert on observable outcomes through the interface, never internal state.

##### Rule: Rule

Tests must survive internal refactors because they check behavior, not implementation. If an internal refactor breaks a test, it tests past the interface.
