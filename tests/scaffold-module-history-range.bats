#!/usr/bin/env bats
# scaffold-module --type dashboard: the server-side history range allow-list (issue #1356; types/dashboard.md, open
# detail view). Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

@test "TC-HR1: a fresh dashboard ships the server-side history range allow-list (1h, 6h, 24h) and its pure test passes (SKIP without javac or junit)" {
  run "$SC" ColdBox "$OUT/dash" --type dashboard --vendor Acme
  [ "$status" -eq 0 ]
  UX="$OUT/dash/ColdBox/ColdBox/ColdBox-ux"
  R="$UX/src/com/acme/ColdBox/ux/route/HistoryRange.java"
  [ -f "$R" ] || { echo "missing HistoryRange.java"; false; }
  [ -f "$UX/srcTest/test/com/acme/ColdBox/ux/route/HistoryRangeTest.java" ]
  grep -q 'badRequestText' "$R"
  command -v javac >/dev/null 2>&1 || { echo "no javac on PATH (the CI bats job installs Java 8)"; false; }
  [ -n "$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | head -1)" ] || { echo "junit-4.13.2.jar not in ~/.gradle (the CI bats job fetches it)"; false; }
  run "$KIT/toolbelt/run-pure-test.sh" "$UX" com.acme.ColdBox.ux.route.HistoryRangeTest
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  # named mutation: an allowed range removed -> the test fails
  sed -i 's/"6h", //' "$R"
  run "$KIT/toolbelt/run-pure-test.sh" "$UX" com.acme.ColdBox.ux.route.HistoryRangeTest
  [ "$status" -ne 0 ]
}
