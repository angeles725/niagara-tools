#!/usr/bin/env bash
# fake-curl.sh — a stand-in for curl in tests/live-write-check.bats. $FAKE_DIR/curl.map holds TAB-separated rules
# METHOD, URL suffix, STATUS, BODY (first match wins; STATUS RACE answers 200 to the first request (held until the next one is refused) and 423 to the
# rest; no match: 200 {}). A request without -K - (no credentials) answers 401 unless a rule matches.
# Logs: curl.log (METHOD URL), curl.argv (the whole command line), curl.stdin (the -K - config).
# FAKE_CURL_SLEEP=<s> sleeps before answering and touches $FAKE_DIR/curl.started first.
set -u
: "${FAKE_DIR:?}"
method=GET out=/dev/null kcfg=0 url=""
printf '%s\n' "$*" >>"$FAKE_DIR/curl.argv"
while [ $# -gt 0 ]; do
  case "$1" in
    -X) method="$2"; shift ;;
    -o) out="$2"; shift ;;
    -K) kcfg=1; shift ;;
    -H|--data-raw|--max-time|-w) shift ;;
    -*) ;;
    *) url="$1" ;;
  esac
  shift
done
[ "$kcfg" -eq 1 ] && cat >"$FAKE_DIR/curl.stdin"
printf '%s %s\n' "$method" "$url" >>"$FAKE_DIR/curl.log"
touch "$FAKE_DIR/curl.started"
[ -z "${FAKE_CURL_SLEEP:-}" ] || sleep "$FAKE_CURL_SLEEP"
status=200 body='{}'
if [ "$kcfg" -eq 0 ]; then status=401 body='{"error":"unauthorized"}'; fi
if [ -f "$FAKE_DIR/curl.map" ]; then
  while IFS=$'\t' read -r m suffix st b; do
    [ "$m" = "$method" ] && [[ "$url" == *"$suffix" ]] || continue
    status="$st" body="$b"; break
  done <"$FAKE_DIR/curl.map"
fi
if [ "$status" = RACE ]; then
  # noclobber, not mkdir: the uutils mkdir of the CI image can return 0 to both callers of a race (#1840, #1550)
  if ( set -C; : >"$FAKE_DIR/race.lock" ) 2>/dev/null; then
    # The winner holds the lock until the loser has been refused (race.lost), not for a fixed 0.3 s the loser may
    # miss on a loaded host; bounded at 10 s.
    status=200
    for _ in $(seq 1 200); do [ -e "$FAKE_DIR/race.lost" ] && break; sleep 0.05; done
  else
    status=423
    touch "$FAKE_DIR/race.lost"
  fi
fi
printf '%s' "$body" >"$out"
printf '%s' "$status"
