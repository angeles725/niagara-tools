### Fixed — the MinimalDash store merges the self-scheduled poll with session end (#1563)

- A rebase left two `start:` bodies in the fixture `store.js`: it did not parse and still called `setInterval`.
  `endSession()` now halts the setTimeout loop (no pending timer, no visibility listener); `start()` does nothing
  once the session has ended.
- The session spec mocks `setTimeout`/`clearTimeout`: no read is scheduled or sent after the session ends, and a
  network failure keeps the loop running.
