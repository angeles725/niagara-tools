#!/usr/bin/env bats
# Pins for the dashboard frontend patterns in types/dashboard.md (and the one-line pointers in
# types/frontend-standard.md): open-view refresh, chart buckets, override durations, masking, technician view,
# lost session, write baseline. Each test names the issue it pins. A pin reads a section by its heading.

# shellcheck disable=SC2016  # the backticks in the pinned phrases are the literal card text
setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  CARD="$KIT/types/dashboard.md"
  FS="$KIT/types/frontend-standard.md"
}

# section <heading-prefix> -> the text of the "###"/"##" block that starts with it, on one line (so a pin
# survives a re-wrap), in $BATS_TEST_TMPDIR/sec.txt
section() {
  awk -v h="$1" 'index($0, h)==1 {s=1; next} s && /^##+ / {exit} s' "$CARD" | tr '\n' ' ' | tr -s ' ' > "$BATS_TEST_TMPDIR/sec.txt"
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

@test "OV5 #1356: the guide cites the issue and names the rc-scan history-no-refresh check" {
  section '### Open detail view'
  for w in 'issue #1356' 'history-no-refresh' 'rc-scan.sh'; do has "$w"; done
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

@test "CH1 #1357: the bucket width is never narrower than the record cadence (1.5x the median spacing, then a cap)" {
  section '## Charts on an HMI'
  for w in 'issue #1357' '1.5 x the median' 'computed on the server' 'only then cap' '12 s' '60 s'; do has "$w"; done
}

@test "CH2 #1357: a lone sample draws as a dot" {
  section '## Charts on an HMI'
  for w in 'lone sample' 'dot' 'draws nothing'; do has "$w"; done
}

@test "CH3 #1357: a hover tooltip on every line chart, with the label format and the no-value dash" {
  section '## Charts on an HMI'
  for w in 'vertical guide' 'dd/mm/yyyy HH:MM' '<series> <value> <unit>' 'nearest' 'shows `—`' 'mouse leave' 'bucket start'; do has "$w"; done
}

@test "CH4 #1357: the tests are named (1 h over 60 s records is non-empty and connected; nearest point and label are pure)" {
  section '## Charts on an HMI'
  for w in 'non-empty' 'connected' 'pure'; do has "$w"; done
}

@test "CH5 #1357: the touch crosshair and valueAt rules of the HMI are still stated" {
  section '## Charts on an HMI'
  has 'TOUCH crosshair'
  has 'function valueAt'
}

@test "OD1 #1358: the override durations are the Workbench set" {
  section '### Write path'
  for w in 'issue #1358' 'until removed' '1 min, 15 min, 30 min, 1 h, 2 h, 3 h' 'custom' 'Workbench Override dialog'; do has "$w"; done
}

@test "OD2 #1358: maxOverrideDuration hides longer choices, offers the cap last, refuses until removed, bounds custom" {
  section '### Write path'
  for w in 'maxOverrideDuration' 'hide the longer' 'the cap itself as the last' 'refuse' 'bound the custom'; do has "$w"; done
}

@test "OD3 #1358: the server accepts any duration from 1 s up to the cap, not a fixed list, and its bounds are pinned" {
  section '### Write path'
  for w in '1 s' 'documented ceiling' 'not a fixed list' 'plain message' 'cap + 1 s'; do has "$w"; done
}

@test "OD4 #1358: the existing rule that a timed override never becomes permanent by accident is still stated" {
  section '### Write path'
  has 'A timed override never becomes permanent by accident'
}

@test "MK1 #1359: an override slot is masked only by an active level 1..7, never by a schedule on in16" {
  section '### Write path'
  for w in 'issue #1359' 'only by an active level 1..7' 'level 8' 'in16' 'level 9..16'; do has "$w"; done
}

@test "MK2 #1359: one pure helper masksCommand(isOverride, activeLevel) used by every write target, tested on 1, 7, 8, 9, 16" {
  section '### Write path'
  for w in 'masksCommand(isOverride, activeLevel)' 'every write target' 'levels 1, 7, 8, 9 and 16' 'both kinds'; do has "$w"; done
}

@test "MK3 #1359: the operator never sees a priority number or the word masked" {
  section '### Write path'
  for w in 'never sees a priority number' 'the word «masked»' 'plain words'; do has "$w"; done
}

@test "MK4 #1359: a Set write keeps its own blocking rule" {
  section '### Write path'
  has 'keeps its own blocking rule'
}

@test "WB1 #1364: after a confirmed write the form baseline (expected) becomes the confirmed value" {
  section '### Write path'
  for w in 'issue #1364' 'baseline' '`expected`' 'read-back' 'alternated'; do has "$w"; done
}

@test "WB2 #1364: a periodic refresh moves the baseline only while the field is not being edited" {
  section '### Write path'
  for w in 'periodic refresh' 'not being edited'; do has "$w"; done
}

@test "WB3 #1364: the stale refusal does not name another user unless the audit shows one, and states the new value" {
  section '### Write path'
  for w in 'another user' 'audit' 'The value changed since you opened the view: it is now X. Check it and save again.' '409'; do has "$w"; done
}

@test "WB4 #1364: two tests are named: two writes in a row pass; a real external change is still refused" {
  section '### Write path'
  for w in 'two consecutive writes' 'external change' 'still refused as stale'; do has "$w"; done
}

@test "SL1 #1362: login HTML where JSON was expected is an ended session, detected in the shared fetch helper" {
  section '### Poll loop reliability'
  for w in 'issue #1362' 'text/html' 'redirected' '/login' 'SessionEnded' 'Failed to fetch'; do has "$w"; done
}

@test "SL2 #1362: on the first one every poller and timer stops, no retry, one message, one trip to login" {
  section '### Poll loop reliability'
  for w in 'stop every poller and timer' 'no retry' 'one plain message' 'login once'; do has "$w"; done
}

@test "SL3 #1362: a lazy chunk that fails with an HTML MIME type is the same state, not a broken 3D model" {
  section '### Poll loop reliability'
  for w in 'lazy-loaded chunk' 'MIME type' 'could not show the 3D model'; do has "$w"; done
}

@test "SL4 #1362: two stations under one host name with different ports share one session cookie (JSESSIONID, no Domain)" {
  section '### Poll loop reliability'
  for w in 'JSESSIONID' 'Path=/' 'not by port' '127.0.0.1' 'separate browser profiles'; do has "$w"; done
}

@test "SL5 #1362: the test is named (a mocked fetch answering the login HTML) and frontend-standard points at the rule" {
  section '### Poll loop reliability'
  has 'a mocked fetch'
  grep -qF 'ended session' "$FS"
}

@test "SL6 #1362: the fetch timeout and the kiosk watchdog rules are still stated" {
  section '### Poll loop reliability'
  has 'Every network call has a timeout'
  has 'the watchdog keys on time since the last SUCCESS'
}

@test "TV1 #1361: the status is one sentence from real data only, with three states" {
  section '## Technician-first equipment view'
  for w in 'issue #1361' 'one sentence' 'real data' 'working fine' 'has an alarm' 'not communicating' 'acknowledge'; do has "$w"; done
}

@test "TV2 #1361: the task first: a thermostat card with clamped steps, the allowed range and one Save on the normal write flow" {
  section '## Technician-first equipment view'
  for w in 'thermostat' 'room temperature' 'requested temperature' 'clamped to the point limits' 'allowed range' 'one Save' 'normal write flow'; do has "$w"; done
}

@test "TV3 #1361: the graphic stays visible, the chart and the last changes sit beside it, the rest is folded" {
  section '## Technician-first equipment view'
  for w in '3D or graphic' 'last changes' 'more equipment data' 'unchanged in behavior' 'technical labels'; do has "$w"; done
}

@test "TV4 #1361: no emoji, no gradients, colour only for state, the module's palette tokens" {
  section '## Technician-first equipment view'
  for w in 'No emoji' 'no gradients' 'colour only for state' 'palette tokens'; do has "$w"; done
}

@test "TV5 #1361: the technical words are named as the ones kept off the first screen" {
  section '## Technician-first equipment view'
  for w in 'BACnet object codes' 'priority numbers' 'facets'; do has "$w"; done
}

@test "TV6 #1361: the fail-visible read path and the touch panel config rules are still stated" {
  grep -qF 'Fail-visible read path' "$CARD"
  grep -qF '## Config panel UX on a fixed touch panel' "$CARD"
}
