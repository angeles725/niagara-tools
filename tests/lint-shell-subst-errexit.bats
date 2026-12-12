#!/usr/bin/env bats
# lint-shell-subst-errexit.bats — under `set -e` bash still clears errexit inside a command substitution unless
# `shopt -s inherit_errexit` is set (bash 4.4+), so `n=$(count_something)` can print a false zero when the tool inside
# it fails; lint-shell-subst-errexit WARNs a script that takes a value from a pipeline or a script function through
# `$(...)` without the option. The rule's golden cases live in go/internal/lint/rules/shellsubsterrexit. [ev: issue #1330]
# shellcheck disable=SC2016  # the fixture lines and the row message are literal shell source, never expanded here

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-shell-subst-errexit.sh"
  D="$BATS_TEST_TMPDIR/scripts"
  mkdir -p "$D"
}

MSG='SE1 a command substitution runs a pipeline or a script function with errexit off (no shopt -s inherit_errexit): a failure inside it is swallowed and the count or verdict it returns can be a false zero -- set shopt -s inherit_errexit after a BASH_VERSINFO >= 4.4 check, or test the tool with `if ! out=$(cmd); then die` (types/structure.md § Shell scripts: errexit inside $(...))'

# _script <name> <line>...: writes $D/<name>.sh, the lines one per row.
_script() {
  local name="$1"
  shift
  printf '%s\n' "$@" > "$D/$name.sh"
}

@test "SE-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-shell-subst-errexit.sh [--strict] <scripts-dir>..." ]
}

@test "SE1: a count taken through a script function in \$(...) with no inherit_errexit WARNs, exit 0" {
  # Mutation: SE1 -- not reading a call of a script function as the hazard passes the false-zero script
  _script count '#!/usr/bin/env bash' 'set -euo pipefail' 'jcount() { javap -c "$1" > l; grep -c "$2" l || true; }' \
    'n=$(jcount A.class checkWrite)' 'echo "checkWrite=$n"'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-shell-subst-errexit  $D/count.sh:4  $MSG" ]
}

@test "SE2: a pipeline in \$(...) WARNs; a second one in the same script is counted, not printed" {
  # Mutation: SE2 -- not reading a pipeline as the hazard passes a tool piped into a counter
  _script pipe 'set -e' 'a=$(grep -c x f | tr -d " ")' 'b=$(ls | wc -l)'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-shell-subst-errexit  $D/pipe.sh:2  $MSG (+1 more substitution in this file)" ]
}

@test "SE3: shopt -s inherit_errexit with a version guard is clean" {
  # Mutation: SE3 -- ignoring the shopt line WARNs the fixed form
  _script fixed 'if [ "${BASH_VERSINFO[0]}${BASH_VERSINFO[1]}" -lt 44 ]; then echo "bash >= 4.4 is required" >&2; exit 3; fi' \
    'set -euo pipefail' 'shopt -s inherit_errexit' 'jcount() { javap -c "$1" | grep -c "$2"; }' 'n=$(jcount A.class checkWrite)'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SE4: a script without set -e is skipped; set -e alone, in a bundle or as -o errexit is read" {
  # Mutation: SE4 -- treating a script with no set -e as in scope WARNs plain.sh
  _script plain 'n=$(ls | wc -l)' 'set +e' 'set -u'
  _script bundle 'set -euo pipefail' 'n=$(ls | wc -l)'
  _script long 'set -o errexit' 'n=$(ls | wc -l)'
  _script shebang '#!/bin/bash -e' 'n=$(ls | wc -l)'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ "${#lines[@]}" -eq 3 ]
  [[ "$output" != *plain.sh* ]]
  [[ "$output" == *"$D/bundle.sh:2  SE1 "* ]]
  [[ "$output" == *"$D/long.sh:2  SE1 "* ]]
  [[ "$output" == *"$D/shebang.sh:2  SE1 "* ]]
}

@test "SE5: \$(date +%F) with no pipeline or script function, \$((..)), || lists and unrelated names are clean" {
  # Mutation: SE5 -- flagging every $( WARNs the plain forms
  _script plain 'set -euo pipefail' 'helper() { :; }' 'd=$(date +%F)' 'n=$((1 + 2))' 'x=$(grep -c y f || true)' \
    'y=$(cat helper.txt)' 'z=$(command -v helper2)' 'w=$(wc -l < f)'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SE6: comments, single quotes, heredoc bodies and a pipe inside quotes are not code" {
  # Mutation: SE6 -- reading raw lines WARNs the comment, the string, the heredoc and the quoted bar
  _script text 'set -euo pipefail' 'helper() { :; }' '# n=$(helper)' "echo 'n=\$(helper)'" 'cat <<EOF_X > out' 'n=$(helper)' 'EOF_X' \
    'q=$(printf "%s" "a|b")' "r=\$(printf '%s' 'a|b')"
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SE7: a substitution that spans lines and one nested inside quotes are read" {
  _script multi 'set -e' 'helper() { :; }' 'n=$(' '  helper x' ')' 'echo "$(helper | tr a b)"'
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-shell-subst-errexit  $D/multi.sh:3  $MSG (+1 more substitution in this file)" ]
}

@test "SE-strict: --strict turns the WARN into exit 1" {
  _script pipe 'set -e' 'a=$(ls | wc -l)'
  run "$L" --strict "$D"
  [ "$status" -eq 1 ]
  [ "$output" = "WARN  lint-shell-subst-errexit  $D/pipe.sh:2  $MSG" ]
}

@test "SE-K20: a root with no *.sh is the ERROR row, exit 3" {
  run "$L" "$D"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-shell-subst-errexit  $D  no *.sh under the root (wrong path: pass a scripts directory)" ]
}

# --- the hazard itself, with a stub tool that always fails --------------------------------------------------------

# _probe <name> <extra setup line>: a probe script counting through a helper in $(...); javap is a stub that fails.
_probe() {
  mkdir -p "$BATS_TEST_TMPDIR/bin"
  printf '#!/bin/sh\nexit 1\n' > "$BATS_TEST_TMPDIR/bin/javap"
  chmod +x "$BATS_TEST_TMPDIR/bin/javap"
  printf '%s\n' '#!/usr/bin/env bash' 'set -euo pipefail' "$2" \
    'jcount() { javap -c "$1" > listing; grep -c "$2" listing || true; }' \
    'n=$(jcount A.class checkWrite)' 'echo "checkWrite=$n"' > "$D/$1.sh"
}

@test "SE-false-zero: without inherit_errexit a failing tool inside \$(...) prints checkWrite=0 and exits 0" {
  _probe plain ':'
  cd "$BATS_TEST_TMPDIR"
  PATH="$BATS_TEST_TMPDIR/bin:$PATH" run bash "$D/plain.sh"
  [ "$status" -eq 0 ]
  [ "$output" = "checkWrite=0" ]
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-shell-subst-errexit  $D/plain.sh:5  $MSG" ]
}

@test "SE-abort: with inherit_errexit the same failing tool aborts the script, nothing printed, and the lint is clean" {
  _probe fixed 'shopt -s inherit_errexit'
  cd "$BATS_TEST_TMPDIR"
  PATH="$BATS_TEST_TMPDIR/bin:$PATH" run bash "$D/fixed.sh"
  [ "$status" -ne 0 ]
  [ -z "$output" ]
  run "$L" "$D"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
