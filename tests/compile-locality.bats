#!/usr/bin/env bats
# Run the documented WSL batch with linked fixture jars and a recording build command.
setup() {
  cd "$BATS_TEST_TMPDIR" || return 1
  export KIT="$PWD/kit" NH="$PWD/input mirror" TMPDIR="$PWD/tmp"
  mkdir -p "$KIT/toolbelt" "$NH/modules" "$NH/bin/ext" "$TMPDIR"
  printf api > api.jar
  ln -s "$PWD/api.jar" "$NH/modules/test api.jar"
  printf annotation > "$NH/bin/ext/nre.jar"
  awk '/^# compile-local-batch$/ {copy=1} /^```$/ {copy=0} copy' \
    "$BATS_TEST_DIRNAME/../build-n4-module-kit/build-verify.md" > batch.sh
  [ -s batch.sh ] || return 1
  cat > "$KIT/toolbelt/build.sh" <<'SH'
#!/bin/bash
set -eu
[[ $1 == --compile-only && $4 == "$TMPDIR"/* && ! -L "$4/modules/test api.jar" ]]
cmp api.jar "$4/modules/test api.jar"
cmp "$NH/bin/ext/nre.jar" "$4/bin/ext/nre.jar"
printf '%s\n' "$4" >> paths
printf '%s:%s\n' "$2" "$3"
exit "${RESULT:-0}"
SH
  chmod +x "$KIT/toolbelt/build.sh"
}

@test "local batch: share one physical classpath and remove it after the last module" {
  run bash batch.sh 'group one' Alpha group2 Beta
  [ "$status" -eq 0 ]
  [ "$output" = $'group one:Alpha\ngroup2:Beta' ]
  [ "$(sort -u paths | wc -l)" -eq 1 ]
  [ -z "$(ls -A "$TMPDIR")" ]
  [ -L "$NH/modules/test api.jar" ]
}

@test "local batch: stop on compile failure and remove the snapshot" {
  export RESULT=30
  run bash batch.sh group1 Alpha group2 Beta
  [ "$status" -eq 30 ]
  [ "$output" = 'group1:Alpha' ]
  [ -z "$(ls -A "$TMPDIR")" ]
  [ -L "$NH/modules/test api.jar" ]
}

# Narrow coverage of the recipe's refusals, its glob and its cleanup (the two tests above stay as copied).
stub() {
  printf '#!/bin/bash\n%s\n' "$1" > "$KIT/toolbelt/build.sh"
}

@test "local batch: bad input is exit 2 before anything is copied" {
  run bash batch.sh group1
  [ "$status" -eq 2 ]
  [[ $output == usage:* ]]
  run env -u NH bash batch.sh group1 Alpha
  [ "$status" -eq 2 ]
  [ -z "$(ls -A "$TMPDIR")" ]
  [ ! -e paths ]
}

@test "local batch: a home with no module jar is exit 10" {
  home="$PWD/empty home"
  mkdir -p "$home/modules/dir.jar.d"
  printf x > "$home/modules/notes.txt"
  run env NH="$home" bash batch.sh group1 Alpha
  [ "$status" -eq 10 ]
  [ "$output" = "compile-local-batch: no jar in $home/modules" ]
  [ -z "$(ls -A "$TMPDIR")" ]
}

@test "local batch: copy only the jars, a dash-named one too, with no bin/ext" {
  home="$PWD/bare home"
  mkdir -p "$home/modules"
  printf x > "$home/modules/-dash.jar"
  printf x > "$home/modules/notes.txt"
  # shellcheck disable=SC2016  # a stub body: its $4 expands when the stub runs
  stub 'ls -A "$4/modules" && ls -A "$4/bin/ext"'
  run env NH="$home" bash batch.sh group1 Alpha
  [ "$status" -eq 0 ]
  [ "$output" = '-dash.jar' ]
  [ -z "$(ls -A "$TMPDIR")" ]
}

@test "local batch: a dangling jar link is exit 1 and leaves no copy" {
  ln -s "$PWD/missing.jar" "$NH/modules/gone.jar"
  run bash batch.sh group1 Alpha
  [ "$status" -eq 1 ]
  [ -z "$(ls -A "$TMPDIR")" ]
  [ ! -e paths ]
}

@test "local batch: TERM during a module stops the batch, exit 143, copy removed" {
  # shellcheck disable=SC2016  # a stub body: its $3 and $PPID expand when the stub runs
  stub 'printf "%s\n" "$3" >> calls; kill -TERM "$PPID"'
  run bash batch.sh group1 Alpha group2 Beta
  [ "$status" -eq 143 ]
  [ "$(cat calls)" = Alpha ]
  [ -z "$(ls -A "$TMPDIR")" ]
  [ -L "$NH/modules/test api.jar" ]
}

@test "local batch: preserve upper-case JAR entries used by Java wildcards" {
  printf rt > "$NH/modules/extra.JAR"
  printf api > "$NH/bin/ext/api.JAR"
  # shellcheck disable=SC2016  # $4 belongs to the recording command
  stub 'printf "%s:%s\n" "$(<"$4/modules/extra.JAR")" "$(<"$4/bin/ext/api.JAR")"'
  run bash batch.sh group1 Alpha
  [ "$status" -eq 0 ]
  [ "$output" = 'rt:api' ]
  [ -z "$(ls -A "$TMPDIR")" ]
}
