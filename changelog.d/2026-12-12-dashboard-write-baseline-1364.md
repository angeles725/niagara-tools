### Added — `types/dashboard.md`: a confirmed write moves the form baseline; the stale refusal stays neutral (#1364)

- The write-path list says that after a write is applied and its read-back confirmed, the form's `expected` value for that slot becomes the confirmed value (a periodic refresh does the same while the field is not being edited), so one operator's consecutive writes no longer alternate between applied and refused as stale.
- The stale refusal names another user only when the audit shows a different one; the neutral wording is «The value changed since you opened the view: it is now X. Check it and save again.» Two tests are named (two writes in a row pass; a real external change is still refused). Pins: `tests/dashboard-frontend-patterns.bats` (WB1-WB4).
