### Added — mcp-n4 `n4_invoke_action validate` runs a Spyder's validation job (#886)

- `validate` (Spyder only, no arg): a ValidationJob with `generateWarnings` true, `updateLogger` false; nothing written.
- The read-back returns the job log, `cause` on failure, and `spyder_state` (`validateStatus` and its siblings).
- `batchDownload` stays refused, with the reason: it returns no job and skips the guards `spyderDownload` runs.
- `compile` and `spyderDownload` were already allowed. Fixtures only: `validate` is not run on a live station.
