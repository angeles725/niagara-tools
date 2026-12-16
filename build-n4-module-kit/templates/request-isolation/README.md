# Test concurrent servlet replies

Eight synthetic users call one `ReadingServlet` instance. The example tests a pure Java 8 request handler,
not a registered Niagara servlet. It needs JUnit 4.13.2 but no HTTP server or station.

From the repository root:

```sh
build-n4-module-kit/toolbelt/run-pure-test.sh --all build-n4-module-kit/templates/request-isolation/ModuleA-rt
```

Expect `OK (2 tests)`. The first test matches the complete reply to the caller that submitted the request.
The second deliberately returns the first caller's reading to the last caller. It passes only if the assertion
rejects that specific mismatch. A worker exception or a timeout is not evidence of a data leak.

## Adapt the test

1. Copy `RequestIsolationTest.java` from `ModuleA-rt/srcTest/test/com/example/ModuleA/model/` into your test tree.
   Adjust the package and replace `ReadingServlet` with your shared request handler. Keep its construction
   outside the submission loop. This is a copy-in example, not a `scaffold-module.sh --type`.
2. Pass synthetic caller identities to the handler. In a real adapter, use the authenticated caller, never
   a request parameter. See `types/servlet-write.md`, **Per-request state**.
3. Put the barrier in a test double for a dependency the handler calls after receiving the caller and before
   composing the reply. Keep it out of production. Give the pool one worker per participant and use at least
   two callers. Every lookup must reach the barrier or the test fails on a timeout.
4. Check the entire response against an independently computed value. A substring check can miss a second
   user's data appended to the right answer. Use only synthetic data: JUnit prints differences on failure.

To see the test fail, move `recipient` in `ReadingServlet.get` to a shared `volatile` instance field, assigning
it before the lookup and reading it afterward. All assignments finish before the barrier releases. The callers
then read the same recipient, even though their readings differ. Restore the local variable after the experiment.

The barrier forces one interleaving. It may miss a shared write made after the lookup returns. It does not
establish authorization, HTTP session isolation or how the station schedules requests. Confirm those separately
on an authorized test station.
