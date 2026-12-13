### Added — mstp-plan: judge a MAC against the Max Master of the masters below it (#1292)

- `mstp-plan --max-masters mac:max,mac:max` lists the known masters (the station is one, at `--station-mac` (default
  0), holding `--max-master`). A device MAC is then refused only when no master below it has a Max Master at or above it
  ("MAC 91 has no master with Max Master at or above 91"); the table gets a `Max Master` column with the master that
  covers it ("covered by 62"; a `max_master` field in CSV).
- A warning on stderr (exit code unchanged) when the highest-MAC master holds a Max Master more than `--max-gap`
  (default 10, a figure of ours) above the highest MAC on the trunk.
- Without `--max-masters` nothing changes: the one-value check, its message and the table are byte for byte as before
  (pinned by `TestWithoutMaxMastersTheOutputIsUnchanged`). Exit codes are as before: 0, 1 conflict, 2 usage, 3 no Go.
- `types/driver-authoring.md` § 11.2 and the skill say what each check rests on: the polling-node rule is vendor text
  and an inference, not the standard (gap B1483-G3), and the station's own value counts when it is the highest-MAC
  master.
