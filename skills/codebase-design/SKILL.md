---
name: codebase-design
description: Shared vocabulary for designing deep modules. Use when shaping a module interface, finding deepening opportunities, placing seams, improving testability, or referencing deep-module terms.
---

# Codebase Design

## Overview

Design deep modules: put substantial behavior behind a small interface at a clean seam, and test through that interface. This gives callers leverage, maintainers locality, and everyone testability.

## Use these terms exactly. Never substitute component, service, API, or boundary.

- **Module:** Anything with an interface and an implementation. Scale-agnostic: a function, class, package, or tier-spanning slice. (avoid: unit, component, service)
- **Interface:** Everything a caller must know to use the module: type signature, invariants, ordering constraints, error modes, required configuration, and performance characteristics. (avoid: API, signature)
- **Implementation:** The code inside a module. Distinct from Adapter: a small adapter can have a large implementation (Postgres repo), and a large adapter can have a small implementation (in-memory fake). Use adapter when the seam is the topic, implementation otherwise.
- **Depth:** Leverage at the interface: how much behavior a caller or test exercises per unit of interface learned. Deep modules hide lots of behavior behind a small interface. Shallow modules have an interface nearly as complex as the implementation.
- **Seam:** A location where you can alter behavior without editing in that place. Where to place the seam is its own design decision, separate from what sits behind it. (source: Michael Feathers; avoid: boundary)
- **Adapter:** A concrete thing that satisfies an interface at a seam. Describes role (slot filled), not substance (what is inside).
- **Leverage:** What callers gain from depth: more capability per unit of interface learned. One implementation pays back across N call sites and M tests.
- **Locality:** What maintainers gain from depth: change, bugs, knowledge, and verification stay in one place instead of spreading across callers.
## Comparison

### deep

┌─────────────────────┐ │ Small Interface │ ← Few methods, simple params ├─────────────────────┤ │ │ │ Deep Implementation│ ← Complex logic hidden │ │ └─────────────────────┘

### shallow

┌─────────────────────────────────┐ │ Large Interface │ ← Many methods, complex params ├─────────────────────────────────┤ │ Thin Implementation │ ← Just passes through └─────────────────────────────────┘

## Principles

### Rule: Depth belongs to the interface

A deep module can contain small, swappable internal parts behind internal seams for its own tests while keeping its external seam small.

### Rule: Deletion test

Imagine deleting the module. If complexity vanishes, it was a pass-through. If complexity reappears across N callers, it earns its keep.

### Rule: Interface is the test surface

Callers and tests cross the same seam. If you want to test past the interface, the module has the wrong shape.

### Rule: Two adapters make a real seam

One adapter means a hypothetical seam. Only add a seam when something varies across it.

## Testability

### Rule: Accept dependencies, do not create them

**lang: typescript:** // Testable function processOrder(order, paymentGateway) {} // Hard to test function processOrder(order) { const gateway = new StripeGateway(); }

### Rule: Return results, do not produce side effects

**lang: typescript:** // Testable function calculateDiscount(cart): Discount {} // Hard to test function applyDiscount(cart): void { cart.total -= discount; }

### Rule: Keep surface area small

Fewer methods need fewer tests. Fewer parameters simplify test setup.

## Relationships

A Module has one Interface (the surface for callers and tests).

Depth is a property of a Module, measured against its Interface.

A Seam is where a Module's Interface lives.

An Adapter sits at a Seam and satisfies the Interface.

Depth produces Leverage for callers and Locality for maintainers.

## Rejected Framings

- **Implementation-to-interface line ratio (Ousterhout):** Rewards padding code. Use depth-as-leverage instead.
- **Interface as TypeScript interface or public methods:** Too narrow. Interface includes every fact a caller must know.
- **Boundary:** Overloaded with DDD's bounded context. Say seam or interface.
## References

- **href: DEEPENING.md:** Deepening a cluster given its dependencies: dependency categories, seam discipline, and replace-not-layer testing.
- **href: DESIGN-IT-TWICE.md:** Exploring alternative interfaces with parallel sub-agents, compared on depth, locality, and seam placement.
