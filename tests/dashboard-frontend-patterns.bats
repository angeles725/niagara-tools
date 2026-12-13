#!/usr/bin/env bats
# Pins for the dashboard frontend patterns in types/dashboard.md (and the one-line pointers in
# types/frontend-standard.md): open-view refresh, chart buckets, override durations, masking, technician view,
# lost session, write baseline. Each test names the issue it pins. A pin reads a section by its heading.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  CARD="$KIT/types/dashboard.md"
  FS="$KIT/types/frontend-standard.md"
}

# section <heading-prefix> -> the text of the "###"/"##" block that starts with it, in $BATS_TEST_TMPDIR/sec.txt
section() {
  awk -v h="$1" 'index($0, h)==1 {s=1; next} s && /^##+ / {exit} s' "$CARD" > "$BATS_TEST_TMPDIR/sec.txt"
  [ -s "$BATS_TEST_TMPDIR/sec.txt" ]
}

has() { grep -qF -- "$1" "$BATS_TEST_TMPDIR/sec.txt" || { echo "missing: $1"; false; }; }

@test "OV1 #1356: an open detail view re-queries its history charts on a timer, with three rules" {
  section '### Open detail view'
  for w in '30 s' 'document.hidden' 'never two requests in flight' 'no query on another view' 'fixed 24 h window'; do
    has "$w"
  done
}

@test "OV2 #1356: the range choice is 1 h / 6 h / 24 h and the server validates it" {
  section '### Open detail view'
  for w in '1 h / 6 h / 24 h' 'validate it on the server' 'allow-list'; do has "$w"; done
}

@test "OV3 #1356: alarm msgText is formatted with BFormat against the BAlarmRecord, raw text only on failure" {
  section '### Open detail view'
  for w in 'msgText' 'BFormat' 'BAlarmRecord' '%alarmData.sourceName%' 'only if formatting fails'; do has "$w"; done
}

@test "OV4 #1356: a field the type never has is hidden, not shown as unlinked" {
  section '### Open detail view'
  for w in 'null by design' 'hidden' 'unlinked slot'; do has "$w"; done
}

@test "OV5 #1356: the guide cites the issue and says no lint reads the refresh rule yet" {
  section '### Open detail view'
  for w in 'issue #1356' 'No lint'; do has "$w"; done
}

@test "OV6 #1356: the poll-loop section and the poll scope rule of frontend-standard are still stated" {
  grep -qF 'No overlapping polls — self-schedule, never `setInterval(asyncFn)`' "$CARD"
  grep -qF 'No overlapping polls; poll scope follows the visible page' "$FS"
}

@test "LK1 #1363: the link and writable structure of an open view refreshes on the same refresher" {
  section '### Open detail view'
  for w in 'issue #1363' 'linked/writable structure' 'same 30 s refresher' 'only the fields whose' 'limits'; do has "$w"; done
}

@test "LK2 #1363: a write answered not-linked or not-writable-source refreshes the structure once" {
  section '### Open detail view'
  for w in 'not-linked' 'not-writable-source' 'once'; do has "$w"; done
}

@test "LK3 #1363: the test is named: a field that goes from unlinked to linked renders linked without reopening" {
  section '### Open detail view'
  for w in 'goes from unlinked to' 'without reopening'; do has "$w"; done
}
