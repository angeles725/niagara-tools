#!/usr/bin/env bash
# javac8.bash — shared bats helper of tests/ci-local-javac8.bats. Loaded with `load helpers/javac8`.

# javac8_driver <env assignments...> — source lib/ci-local-javac8.sh the way ci-local.sh does (ROOT, WORK set), run
# javac8_provision and print its row, then the javac PATH now finds (`javac -version`) on the line after it.
javac8_driver() {
  # shellcheck disable=SC2016  # the script text expands in the child shell
  env "$@" ROOT="$ROOT" WORK="$TMPDIR_T/work" bash -c '. "$ROOT/scripts/lib/ci-local-javac8.sh"; javac8_provision; javac -version 2>&1 | head -n 1'
}

# fake_javac <dir> <banner> — <dir>/javac prints <banner> for -version and "ran: <args>" otherwise.
fake_javac() {
  mkdir -p "$1"
  # shellcheck disable=SC2016  # the stub's own $1 and $*, expanded when it runs
  printf '#!/bin/sh\n[ "$1" = -version ] && { echo "%s" >&2; exit 0; }\necho "ran: $*"\n' "$2" > "$1/javac"
  chmod +x "$1/javac"
}
