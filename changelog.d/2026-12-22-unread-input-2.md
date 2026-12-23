### Fixed — five commands no longer end clean on input they could not read

- `commissioning-verify.sh`: when a source lint cannot scan (a file cut short, no sources) the summary ends `INCOMPLETE`
  and the exit is 3, not `CLEAN` and 0. An empty `values-owed.md` is a `MANUAL` row, not "every value is provided".
- `retro-issues.sh --check-unlinked all`: a `retros/` folder that is missing or cannot be listed is exit 3.
- `preflight.sh`: `jar-lock` is `SKIP` with the cause, not `PASS`, when `modules/` is missing or cannot be listed.
- `gen-deprecated-api.sh`: a page without `</html>`, and a version folder that cannot be read, are exit 3.
- `mstp-plan.sh`: an `--existing` file with no `mac,device_id` header, an empty one included, is exit 2.
