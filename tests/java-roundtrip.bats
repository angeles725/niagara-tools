#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  root=$BATS_TEST_DIRNAME/..
  cd "$BATS_TEST_TMPDIR" || return 1
  mkdir -p scripts tests/fixtures n4-platform/.lab/tmp bin
  cp "$root/scripts/java-roundtrip.sh" scripts/
  cp -R "$root/tests/fixtures/java-roundtrip" tests/fixtures/
  cli=(env -i PATH="$PWD/bin:$PATH" JDK8_HOME="$PWD" TOOL_JAVA="$PWD/bin/runner"
       CFR_JAR="$PWD/cfr.jar" VF_JAR="$PWD/vf.jar" PROCYON_CP="$PWD/procyon.jar"
       JADX_CP="$PWD/jadx.jar" bash scripts/java-roundtrip.sh)
}

benchmark() {
  fake_tools
  if [[ $# == 2 ]]; then touch "$2"; fi
  run --separate-stderr "${cli[@]}"
  [ "$status" = "$1" ]
  [ "$stderr" = "Evidence: $(printf '%s' "$PWD"/n4-platform/.lab/tmp/roundtrip.*)" ]
}

fail_setup() {
  fake_tools
  cat > bin/mkdir <<'STUB'
#!/bin/bash
case $(<"${0%/bin/*}/fault") in
  mkdir) [[ $1 == */CFR ]] && exit 1;;
  cd) [[ $1 == */CFR ]] && exit 0;;
  classes) [[ $PWD == */CFR && $1 == classes ]] && exit 1;;
  log|api|outputs) [[ $1 == */CFR ]] && exec /bin/mkdir -p "$1/$(<"${0%/bin/*}/fault")";;
esac
exec /bin/mkdir "$@"
STUB
  echo "$1" > fault
  chmod +x bin/mkdir
  run --separate-stderr "${cli[@]}"
  [ "$status" = 2 ]
  [ "$output" = 'Original PASS 1024' ]
  work=$(printf '%s' "$PWD"/n4-platform/.lab/tmp/roundtrip.*)
  [ "$stderr" = "Evidence: $work
CFR FAIL setup: ${2/WORK/$work}" ]
  [ ! -e "$work/VF" ]
}

@test "reject external targets before checking tools; report missing JDK separately" {
  for arg in Other.java other.jar; do
    run --separate-stderr "${cli[@]}" "$arg"
    [ "$status" = 2 ]
    [ -z "$output" ]
    [ "$stderr" = 'Usage: bash scripts/java-roundtrip.sh (fixed Control fixture only)' ]
  done
  run --separate-stderr "${cli[@]}"
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = 'Require JDK8_HOME with Java 8 javac, java and javap' ]
}

fake_tools() {
  cat > bin/runner <<'TOOL'
#!/bin/bash
set -eu
if [[ $* == *-version* ]]; then
  case $0 in *runner) echo 'openjdk version "21"';; *) echo 1.8.0_514;; esac
  exit 0
fi
root=${0%/bin/*}
engine=${PWD##*/}
class=classes/sample/Control.class
case $0 in
  *runner)
    shift 3 # JVM options
    case $engine in CFR|VF) input=$3;; *) input=${!#};; esac
    [[ $input == "${PWD%/*}/Original/$class" && $(<"$input") == Original ]]
    if [[ $engine == CFR && -f $root/hang ]]; then
      trap '' TERM
      touch started
      sleep 3 && touch survived
    fi
    mkdir -p src/sample
    echo "source:$engine" > src/sample/Control.java;;
  *javac)
    source=${@: -2:1} fixture=$root/tests/fixtures/java-roundtrip
    [[ $* == *-proc:none* && ${!#} == "$fixture/Check.java" ]]
    if [[ $engine == Original ]]; then
      [[ $source == "$fixture/Control.java" && ! -f $root/broken ]]
    else
      [[ $(<"$source") == "source:$engine" ]]
      [[ $engine != Procyon || ! -f $root/mismatch ]]
    fi
    [[ ${@: -3:1} == classes ]]
    mkdir -p classes/sample
    echo "$engine" > "$class";;
  *javap|*java)
    [[ ${@: -2:1} == classes && $(<"$class") == "$engine" ]]
    case $0 in
      *javap) if [[ $engine == CFR && -f $root/mismatch ]]; then echo changed; else echo api; fi;;
      *java) if [[ $engine == VF && -f $root/mismatch ]]; then seq 1024 -1 1; else seq 1024; fi;;
    esac;;
esac
TOOL
  chmod +x bin/runner
  for cmd in javac java javap; do ln -s runner "bin/$cmd"; done
  touch cfr.jar vf.jar procyon.jar jadx.jar
}

@test "compare public API and outputs, continue after compilation failure and count matches" {
  benchmark 1 mismatch
  [ "$output" = 'Original PASS 1024
CFR FAIL api
VF FAIL outputs
Procyon FAIL compile
JADX PASS 1024
Matched 1/4' ]
}

@test "all four engines recompile their own recovered source" {
  benchmark 0
  [ "$output" = 'Original PASS 1024
CFR PASS 1024
VF PASS 1024
Procyon PASS 1024
JADX PASS 1024
Matched 4/4' ]
}

@test "a broken original stops before any engine" {
  benchmark 2 broken
  [ "$output" = 'Original FAIL compile' ]
  [ ! -e "${stderr#Evidence: }/CFR" ]
}

@test "kill a decompiler ignoring TERM and continue" {
  sed -i 's/--kill-after=5s/--kill-after=0.2s/; s/60s/0.5s/' scripts/java-roundtrip.sh
  benchmark 1 hang
  [ "$output" = 'Original PASS 1024
CFR FAIL decompile
VF PASS 1024
Procyon PASS 1024
JADX PASS 1024
Matched 3/4' ]
  [ -e "${stderr#Evidence: }/CFR/started" ]
  [ ! -e "${stderr#Evidence: }/CFR/survived" ]
}

@test "cannot allocate evidence directory" {
  fake_tools
  ln -s /bin/false bin/mktemp
  run --separate-stderr "${cli[@]}"
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = "Benchmark FAIL setup: mktemp -d $PWD/n4-platform/.lab/tmp/roundtrip.XXXXXXXX" ]
}

@test "engine mkdir failure is a setup error" {
  fail_setup mkdir 'mkdir WORK/CFR'
}

@test "engine cd failure is a setup error" {
  fail_setup cd 'cd WORK/CFR'
}

@test "class directory failure is a setup error" {
  fail_setup classes 'mkdir classes src'
}

@test "log open failure never reports the previous stage" {
  fail_setup log log
}

@test "API evidence open failure stops before the next engine" {
  fail_setup api api
}

@test "output evidence open failure stops before the next engine" {
  fail_setup outputs outputs
}

@test "comparison IO failure is not an unequal API" {
  cat > bin/cmp <<'STUB'
#!/bin/bash
if [[ $PWD == */CFR ]]; then exit 2; fi
exec /usr/bin/cmp "$@"
STUB
  chmod +x bin/cmp
  fail_setup cmp 'compare api'
}
