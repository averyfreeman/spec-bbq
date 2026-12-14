<document id="deepening">
  <overview>Safely deepen a cluster of shallow modules based on its dependencies. Uses <ref href="SKILL.md">SKILL.md</ref> vocabulary: module, interface, seam, adapter.</overview>

  <dependencies rule="Classify dependencies first. The category decides how tests cross the seam.">
    <category n="1" name="In-process">Pure computation, in-memory state, no I/O. Always deepenable: merge modules and test through the new interface with no adapter.</category>
    <category n="2" name="Local-substitutable">Dependencies with local stand-ins (PGLite for Postgres, in-memory filesystem). Deepenable when a stand-in exists. Run the stand-in in tests. Keep the seam internal with no external port.</category>
    <category n="3" name="Remote but owned (Ports and Adapters)">Your own services over a network (microservices, internal APIs). Define a port (interface) at the seam. The deep module owns the logic and takes transport as an injected adapter: in-memory for tests, HTTP/gRPC/queue for production. Example: "Define a port at the seam, add an HTTP adapter for production and an in-memory adapter for tests, so logic sits in one deep module across a network."</category>
    <category n="4" name="True external (Mock)">Third-party services you do not control (Stripe, Twilio). Inject an external port and pass a mock adapter in tests.</category>
  </dependencies>

  <seams>
    <rule name="Two adapters make a real seam">One adapter means a hypothetical seam. Only add a port when at least two adapters are justified (typically production and test). A single-adapter seam is pure indirection.</rule>
    <rule name="Internal vs external seams">A deep module can use private internal seams for its own tests alongside its external seam. Never expose internal seams through the external interface just for tests.</rule>
  </seams>

  <testing strategy="replace-not-layer">
    <rule>Delete old unit tests on shallow modules once interface tests exist for the deepened module.</rule>
    <rule>Write new tests at the deepened module's interface. The interface is the test surface.</rule>
    <rule>Assert on observable outcomes through the interface, never internal state.</rule>
    <rule>Tests must survive internal refactors because they check behavior, not implementation. If an internal refactor breaks a test, it tests past the interface.</rule>
  </testing>
</document>
