#!/usr/bin/env bats
# Prepare launcher dependencies before isolating HOME. The test copies use local
# stand-ins so invoking ci-local cannot compile Java or download dependencies.
load helpers/prebuild

setup_file() {
  local repo
  repo="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  go_tool_bin_once "$repo/go" ci-steps host-budget
}

setup() {
  local root="$BATS_TEST_DIRNAME/.."
  cd "$BATS_TEST_TMPDIR" || return 1
  unset CI GITHUB_ACTIONS CI_LOCAL_STUB_REMINDER JAVA8_HOME JAVA8
  export HOME="$PWD/home" XDG_CACHE_HOME="$PWD/cache" KIT_JAVA8_PATHS="" CI_LOCAL_CGROUP_ROOT="$PWD/cg"
  mkdir -p "$HOME" cg repo/scripts repo/go/bin
  cd repo || return 1
  export PATH="$PWD/go/bin:$PATH" SHELL=/bin/bash
  cp "$root/scripts/ci-local.sh" scripts/
  ln -s "$root/scripts/lib" scripts/lib
  cp "$root/go/go-tool.sh" go/
  # The pre-push fixture returns a plan error after the host check: its status must survive.
  printf '%s\n' '#!/bin/bash' "if [[ \$1 == changed ]]; then exit 2; fi" > go/bin/ci-steps
  printf '%s\n' '#!/bin/bash' 'echo budget' "exit \"\${BUDGET_RC:-0}\"" > go/bin/host-budget
  printf '%s\n' '#!/bin/bash' 'echo javac 17' > go/bin/javac
  chmod +x go/bin/*
  stamp="$XDG_CACHE_HOME/niagara-tools/stub-compile.stamp"
  note='ci-local: weekly stub-compile reminder: run bash scripts/lib/ci-local-stubs.sh'
  javac="ci-local: javac: shim over $PWD/go/bin/javac (javac 17): no JDK 8 found (JAVA8_HOME); rejects --release and a missing -d directory"
}

# Only stderr is a terminal, as for a pre-push with piped stdin. Keep stdout separate.
terminal() {
  run script -qec "stty -onlcr; exec bash scripts/ci-local.sh $* </dev/null >out" /dev/null </dev/null
}

replayed() {
  [ "$status" -eq 0 ]
  [ "$output" = "$1" ]
  [[ "$(<out)" =~ ^"$javac"$'\n'"ci-local: 0 passed, 0 failed, 0 skipped, total "[0-9]+s$ ]]
}

@test "SR1: the first replay reminds once; a recent stamp is not refreshed" {
  terminal
  replayed "budget"$'\n'"$note"
  [ -f "$stamp" ]
  touch -d '6 days ago' "$stamp"
  local before
  before="$(stat -c %Y "$stamp")"
  terminal
  replayed budget
  [ "$(stat -c %Y "$stamp")" = "$before" ]
}

@test "SR2: an overdue reminder reaches pre-push without masking a failed check" {
  mkdir -p "${stamp%/*}"
  touch -d '10081 minutes ago' "$stamp"
  terminal --changed --range old..new
  [ "$status" -eq 2 ]
  [ "$output" = "budget"$'\n'"$note" ]
  [ "$(<out)" = "$javac" ]
  terminal
  replayed budget
}

@test "SR3: CI, opt-out and redirected stderr neither print nor consume a reminder" {
  CI=true terminal
  replayed budget
  CI_LOCAL_STUB_REMINDER=off terminal
  replayed budget
  run bash scripts/ci-local.sh
  [ "$status" -eq 0 ]
  [[ "$output" == "budget"$'\n'"$javac"$'\n'"ci-local: 0 passed, 0 failed, 0 skipped, total "*s ]]
  [ ! -e "$stamp" ]
}

@test "SR4: an unusable cache is silent and does not block the replay" {
  printf 'not a directory\n' > "$XDG_CACHE_HOME"
  terminal
  replayed budget
  [ "$(<"$XDG_CACHE_HOME")" = 'not a directory' ]
  XDG_CACHE_HOME="$PWD/local" terminal
  replayed budget
  [ ! -e local ]
}

@test "SR5: a host refusal still stops before the reminder and the steps" {
  BUDGET_RC=1 terminal
  [ "$status" -eq 4 ]
  [ "$output" = $'budget\nci-local: host budget exceeded (FAIL row above); wait for other sessions and retry' ]
  [ ! -s out ]
  [ ! -e "$stamp" ]
}
