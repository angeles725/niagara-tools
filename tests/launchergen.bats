#!/usr/bin/env bats
# launchergen — toolbelt/gen-launchers.sh rewrites the body of the launchers listed in toolbelt/launchers.tsv and,
# with --check, names each one whose body differs from the table (issue #1551). The suite in go/internal/launchergen
# covers the generation; this drives the launcher end to end. Every mutating case runs on a copied mini kit, never
# the real tree.

load helpers/prebuild

setup_file() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime
  . "$REPO/go/go-tool.sh"
  go_tool_bin_once "$REPO/go" launchergen
}

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  GEN="$REPO/build-n4-module-kit/toolbelt/gen-launchers.sh"
}

# a kit root with three real launchers (two listed, one not) and a table of the two
mini_kit() {
  kit="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$kit/toolbelt"
  for n in lint-timers lint-size bql-lex; do cp "$REPO/build-n4-module-kit/toolbelt/$n.sh" "$kit/toolbelt/"; done
  grep -P '^(#|lint-timers\t|bql-lex\t)' "$REPO/build-n4-module-kit/toolbelt/launchers.tsv" \
    > "$kit/toolbelt/launchers.tsv"
}

@test "LG1: the real toolbelt matches its table: --check exits 0 and names the table" {
  run "$GEN" --check
  [ "$status" -eq 0 ]
  [[ "$output" =~ ^launchergen:\ the\ [0-9]+\ listed\ launchers\ match\ toolbelt/launchers.tsv$ ]]
}

@test "LG2: a hand-edited body is named by --check (exit 1) and left alone; a regeneration restores it" {
  mini_kit
  printf 'echo hand edit\n' >> "$kit/toolbelt/lint-timers.sh"
  cp "$kit/toolbelt/lint-timers.sh" "$BATS_TEST_TMPDIR/edited.sh"
  run "$GEN" --check "$kit"
  [ "$status" -eq 1 ]
  [ "$output" == "launchergen: toolbelt/lint-timers.sh differs from the table
launchergen: 1 launcher(s) out of date; regenerate: bash build-n4-module-kit/toolbelt/gen-launchers.sh" ]
  cmp "$kit/toolbelt/lint-timers.sh" "$BATS_TEST_TMPDIR/edited.sh"
  run "$GEN" "$kit"
  [ "$status" -eq 0 ]
  [ "$output" == "launchergen: rewrote 1 of 2 launchers under $kit/toolbelt" ]
  cmp "$kit/toolbelt/lint-timers.sh" "$REPO/build-n4-module-kit/toolbelt/lint-timers.sh"
  run "$GEN" --check "$kit"
  [ "$status" -eq 0 ]
  [ "$output" == "launchergen: the 2 listed launchers match toolbelt/launchers.tsv" ]
}

@test "LG3: the header survives byte for byte, and a launcher outside the table is never touched" {
  mini_kit
  printf 'custom\tcustom\t-\tplain\n' >> "$kit/toolbelt/launchers.tsv"
  printf '#!/usr/bin/env bash\n# custom.sh — odd   \n#\t tab\n\n# Usage: custom.sh\nset -u\necho old\n' \
    > "$kit/toolbelt/custom.sh"
  head -n 5 "$kit/toolbelt/custom.sh" > "$BATS_TEST_TMPDIR/header"
  echo '# hand edit' >> "$kit/toolbelt/lint-size.sh"
  cp "$kit/toolbelt/lint-size.sh" "$BATS_TEST_TMPDIR/size.edited"
  run "$GEN" "$kit"
  [ "$status" -eq 0 ]
  [ "$output" == "launchergen: rewrote 1 of 3 launchers under $kit/toolbelt" ]
  cmp <(head -n 5 "$kit/toolbelt/custom.sh") "$BATS_TEST_TMPDIR/header"
  [ "$(sed -n 6p "$kit/toolbelt/custom.sh")" == "set -u" ]
  # shellcheck disable=SC2016  # the generated line holds a literal "$BIN" and "$@"
  [ "$(tail -n 1 "$kit/toolbelt/custom.sh")" == 'exec "$BIN" "$@"' ]
  cmp "$kit/toolbelt/lint-size.sh" "$BATS_TEST_TMPDIR/size.edited"
}

@test "LG4: a usage error is exit 2 with the usage line; a missing or malformed table is exit 3" {
  mini_kit
  run "$GEN" --bogus
  [ "$status" -eq 2 ]
  # shellcheck disable=SC2016  # the usage line names $LAUNCHERGEN_DEFAULT_ROOT literally
  usage='usage: launchergen [--check] [<kit-root>]  (default root: $LAUNCHERGEN_DEFAULT_ROOT, else build-n4-module-kit)'
  [ "$output" == "$usage" ]
  run "$GEN" "$kit" "$kit"
  [ "$status" -eq 2 ]
  run "$GEN" "$BATS_TEST_TMPDIR/none"
  [ "$status" -eq 3 ]
  [ "$output" == "launchergen: open $BATS_TEST_TMPDIR/none/toolbelt/launchers.tsv: no such file or directory" ]
  printf 'lint-timers\tn4lint\tlint-timers\n' > "$kit/toolbelt/launchers.tsv"
  run "$GEN" "$kit"
  [ "$status" -eq 3 ]
  want="launchergen: toolbelt/launchers.tsv: line 1: want 4 tab-separated fields (name binary args lead), got 3"
  [ "$output" == "$want" ]
}
