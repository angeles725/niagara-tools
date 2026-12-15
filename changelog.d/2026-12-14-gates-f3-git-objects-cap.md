### Changed — host-budget --git: the .git/objects walk is bounded (#1567 F3)

- The walk stops after 200,000 entries (`GitMaxEntries`, as `gocache` stops after `GocacheMaxEntries`) and says so:
  WARN `git-objects >=0/0 (walk stopped after N entries; run git gc ...)`; an empty object found first is still a FAIL
  with a `>=` count.
