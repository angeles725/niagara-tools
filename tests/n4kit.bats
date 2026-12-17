#!/usr/bin/env bats
# n4kit.bats — toolbelt/n4kit.sh, the kit's one entry command, end to end through the launcher: every verb
# with stub tools in a temp kit (arguments and exit codes pass through), the verbs that are not yet available,
# help, the exit-code table, completion, and the real tools behind the verbs. Issue #1579.

setup_file() {
  # Go's own build cache lives under XDG_CACHE_HOME too: keep the host's, setup() points XDG_CACHE_HOME elsewhere.
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  N4="$REPO/build-n4-module-kit/toolbelt/n4kit.sh"
  export XDG_CACHE_HOME="$BATS_TEST_TMPDIR/xdg"   # the shared binary cache (#1542) is the test's own
  FAKE="$BATS_TEST_TMPDIR/fake"
  mkdir -p "$FAKE/build-n4-module-kit/toolbelt" "$FAKE/scripts"
  local t
  for t in build-n4-module-kit/toolbelt/scaffold-module.sh build-n4-module-kit/toolbelt/build.sh scripts/ng-deploy.sh \
    build-n4-module-kit/toolbelt/report-module.sh build-n4-module-kit/toolbelt/kit-state.sh; do
    # shellcheck disable=SC2016  # the stub's $1/$0/$* expand when it runs
    printf '%s\n' '#!/usr/bin/env bash' \
      'case "${1:-}" in --exit=*) code="${1#--exit=}" ;; *) code=0 ;; esac' \
      'printf "ran %s [%s]\n" "$(basename "$0")" "$*"' 'exit "$code"' > "$FAKE/$t"
    chmod +x "$FAKE/$t"
  done
  KIT="$FAKE/build-n4-module-kit"
}

# _n4 <args...> — the launcher over the stub kit.
_n4() { N4KIT_ROOT="$KIT" run bash "$N4" "$@"; }

@test "N1: new, build, deploy, lint and state run their tool with the arguments unchanged" {
  local v
  for v in "new scaffold-module.sh" "build build.sh" "deploy ng-deploy.sh" "lint report-module.sh" "state kit-state.sh"; do
    _n4 "${v%% *}" "a b" --flag=1
    [ "$status" -eq 0 ]
    [ "$output" = "ran ${v##* } [a b --flag=1]" ]
  done
}

@test "N2: a tool's exit code is kept, and --shared-exit maps it through the table" {
  _n4 build --exit=50
  [ "$status" -eq 50 ]
  _n4 --shared-exit build --exit=50
  [ "$status" -eq 5 ]
  _n4 --shared-exit deploy --exit=40
  [ "$status" -eq 7 ]
  _n4 --shared-exit lint --exit=4
  [ "$status" -eq 4 ]
}

@test "N3: doctor exits 69 when both candidates are missing; verify runs verify-live.sh (#1573)" {
  _n4 doctor
  [ "$status" -eq 69 ]
  [ "$output" = "n4kit: doctor: not yet available (#1552)" ]
  cp "$FAKE/scripts/ng-deploy.sh" "$KIT/toolbelt/verify-live.sh"
  _n4 verify --exit=4 --module M
  [ "$status" -eq 4 ]
  [ "$output" = "ran verify-live.sh [--exit=4 --module M]" ]
  cp "$FAKE/scripts/ng-deploy.sh" "$FAKE/scripts/doctor.sh"
  _n4 doctor --exit=9
  [ "$status" -eq 9 ]
  [ "$output" = "ran doctor.sh [--exit=9]" ]
}

@test "N4: an unknown verb is exit 2 and names the verb; no verb is exit 2 with the usage" {
  _n4 frobnicate
  [ "$status" -eq 2 ]
  [[ "$output" == *'unknown verb "frobnicate"'* ]]
  _n4
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: n4kit"* ]]
}

@test "N5: --help and help list every verb; help <verb> names the tool and points to its own --help" {
  local v
  for h in "--help" "help"; do
    _n4 $h
    [ "$status" -eq 0 ]
    for v in new build deploy lint state doctor verify exit-codes completion; do [[ "$output" == *$'\n  '"$v "* ]]; done
    [[ "$output" == *"n4kit <verb> --help"* ]]
  done
  _n4 help deploy
  [ "$status" -eq 0 ]
  [[ "$output" == *"scripts/ng-deploy.sh"* && "$output" == *"n4kit deploy --help"* ]]
  _n4 help nope
  [ "$status" -eq 2 ]
}

@test "N6: exit-codes prints the table, and --markdown is the committed EXIT-CODES.md (advisory: N4KIT_CHECK=1)" {
  _n4 exit-codes
  [ "$status" -eq 0 ]
  [[ "$output" == *"refused"* && "$output" == *"interrupted"* ]]
  [ -f "$REPO/build-n4-module-kit/EXIT-CODES.md" ]
  if [ "${N4KIT_CHECK:-}" = 1 ]; then   # advisory: not a skip, so other branches are not blocked by a stale table
    N4KIT_ROOT="$KIT" bash "$N4" exit-codes --markdown > "$BATS_TEST_TMPDIR/table.md"
    diff "$BATS_TEST_TMPDIR/table.md" "$REPO/build-n4-module-kit/EXIT-CODES.md"
  fi
}

@test "N7: completion bash prints a script that registers the n4kit completion and completes the verbs" {
  _n4 completion bash
  [ "$status" -eq 0 ]
  [[ "$output" == *"complete -F _n4kit n4kit"* ]]
  printf '%s\n' "$output" > "$BATS_TEST_TMPDIR/n4kit.completion"
  run bash -c '. "$1"; COMP_WORDS=(n4kit de); COMP_CWORD=1; _n4kit; printf "%s\n" "${COMPREPLY[@]}"' _ "$BATS_TEST_TMPDIR/n4kit.completion"
  [ "$status" -eq 0 ]
  [ "$output" = "deploy" ]
  _n4 completion zsh
  [ "$status" -eq 2 ]
}

@test "N8: with no N4KIT_ROOT the launcher finds the real kit: state matches kit-state.sh, new matches scaffold-module.sh" {
  run bash "$REPO/build-n4-module-kit/toolbelt/kit-state.sh" lint-index
  want="$output"
  run bash "$N4" state lint-index
  [ "$status" -eq 0 ]
  [ "$output" = "$want" ]
  run bash "$REPO/build-n4-module-kit/toolbelt/scaffold-module.sh"
  want_status="$status" want="$output"
  run bash "$N4" new
  [ "$status" -eq "$want_status" ]
  [ "$output" = "$want" ]
}

@test "N9: every verb's real tool exists where the dispatcher looks (the verb-to-tool map)" {
  local f
  for f in build-n4-module-kit/toolbelt/scaffold-module.sh build-n4-module-kit/toolbelt/build.sh scripts/ng-deploy.sh \
    build-n4-module-kit/toolbelt/report-module.sh build-n4-module-kit/toolbelt/kit-state.sh; do [ -x "$REPO/$f" ]; done
  run bash "$N4" deploy --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"ng-deploy.sh"* ]]
}

@test "N10: doctor and verify are available in the real kit, and the header, skill and EXIT-CODES.md say so (no tool runs)" {
  [ -x "$REPO/scripts/doctor.sh" ]
  [ -x "$REPO/build-n4-module-kit/toolbelt/verify-live.sh" ]
  run bash "$N4" help doctor
  [ "$status" -eq 0 ]
  [[ "$output" == *"scripts/doctor.sh"* ]]
  run grep -c 'not yet available' "$N4"
  [ "$status" -eq 1 ]
  run grep -c '^#   doctor   scripts/doctor.sh .*69' "$N4"
  [ "$output" = 1 ]
  run grep -c '^#   verify   toolbelt/verify-live.sh .*exit 3' "$N4"
  [ "$output" = 1 ]
  # shellcheck disable=SC2016  # the backticks are the skill's literal markdown
  run grep -c '`state`, `doctor`, `verify`)' "$REPO/build-n4-module-kit/skill/SKILL.md"
  [ "$output" = 1 ]
  run grep -c 'no doctor command yet' "$REPO/build-n4-module-kit/EXIT-CODES.md"
  [ "$status" -eq 1 ]
  # shellcheck disable=SC2016  # the backticks are the table's literal markdown
  run grep -c '^| `doctor` | `doctor.sh` | 69 | unavailable | n4kit only: doctor.sh absent from both scripts and the optional toolbelt location' \
    "$REPO/build-n4-module-kit/EXIT-CODES.md"
  [ "$output" = 1 ]
  cp "$FAKE/scripts/ng-deploy.sh" "$KIT/toolbelt/doctor.sh"
  _n4 doctor --exit=9
  [ "$status" -eq 9 ]
  [ "$output" = "ran doctor.sh [--exit=9]" ]
  _n4 verify --module M
  [ "$status" -eq 3 ]
  [ "$output" = "n4kit: verify: tool not found: $FAKE/build-n4-module-kit/toolbelt/verify-live.sh" ]
}
