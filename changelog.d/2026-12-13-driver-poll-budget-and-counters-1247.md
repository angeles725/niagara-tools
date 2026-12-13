### Added — the driver guide's poll budget, and message counters as slots in the driver scaffold (#1247)

- `types/driver-authoring.md` § 6 "Poll budget": six lines to write down before a driver ships (time per poll and items
  per bucket with the busy fraction, `(retries + 1) x timeout` against the fastest rate, down after N unanswered
  requests of any kind, no longer timeout to hide a slow device, packing shrunk only on a "too big" answer, counters).
  Each line cites block 1480; § 4 (Sizing) points to it; `ORCHESTRATION.md` § 3.b item 18 asks the design of a driver
  to answer them. A poll scheduler that cannot keep up sets no status, fault or alarm, so nothing else flags it.
- Driver scaffold (`fixtures/MinimalDriver`): the network type has the read-only transient slots `messagesSent`,
  `messagesTimedOut` and `lastTimeoutDevice`, updated in `send()` by plain increments on the calling thread (no log
  line, no persisted write), so a BQL query reads them. Lexicon entries added.
- The scaffold's station test drives one timeout and reads the counters back, and checks the flags
  (`BMinimalDriverLoopbackTest`); `tests/scaffold-module-driver-counters.bats` pins both in the emitted driver.
- Not run here: the loopback station test needs a Niagara install (it compiles and runs in `BTestNgStation`).
