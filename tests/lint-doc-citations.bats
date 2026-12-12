#!/usr/bin/env bats
# Pins the Doc column of the lint index (issue #1178): a lint whose rule Tridium documents is cited to the official
# documentation ([CERT-doc] or a niagara-help/ path within 6 lines of the guide line that names the lint), and a
# lint whose rule the documentation does not state says so ("Not documented by Tridium"). The count may only grow.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  # name|Doc cell of every lint row of the generated index
  bash "$KIT/toolbelt/kit-state.sh" lint-index \
    | awk -F'|' '/^\| `toolbelt\/lint-/ { n=$2; d=$9; gsub(/[ `]/, "", n); gsub(/^ +| +$/, "", d); sub(/^toolbelt\//, "", n); print n "|" d }' \
    > "$BATS_TEST_TMPDIR/docs"
}

@test "LDC-count: at least 19 lints are cited to the official documentation (10 before #1178)" {
  [ "$(wc -l < "$BATS_TEST_TMPDIR/docs")" -gt 90 ]   # the sentinel: the index was read
  cited=$(grep -vc '|—$' "$BATS_TEST_TMPDIR/docs" || true)
  [ "$cited" -ge 19 ] || { echo "lints with a Doc citation: $cited"; false; }
}

@test "LDC-named: each lint cited by #1178 keeps its citation" {
  for l in lint-async-blocking lint-timers lint-lifecycle-guard lint-slotomatic-markers \
           lint-subscribe-without-unsubscribe lint-servlet-write-guards lint-servlet lint-niagara-rpc \
           lint-lexicon-ascii; do
    row=$(grep "^$l.sh|" "$BATS_TEST_TMPDIR/docs")
    [ -n "$row" ] || { echo "no row for $l"; false; }
    [ "${row#*|}" != "—" ] || { echo "$l has no Doc citation"; false; }
  done
}

@test "LDC-silent: a rule the documentation does not state carries a 'Not documented by Tridium' note" {
  n=$(cat "$KIT"/types/*.md | grep -c 'Not documented by Tridium')
  [ "$n" -ge 10 ] || { echo "notes: $n"; false; }
}
