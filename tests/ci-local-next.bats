#!/usr/bin/env bats
# Exercise the public CI entry point. No real checkout, builds, network or comparison workloads.

bats::on_failure() {
  printf 'status=%s stdout=%s stderr=%s\n' "${status:-}" "${output:-}" "${stderr:-}" >&2
}

setup() {
  bats_require_minimum_version 1.5.0
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  repo="$BATS_TEST_TMPDIR/repo"
  mkdir -p "$repo"/{scripts,go,.git,bin,n4-platform}
  cp "$root/scripts/"{ci-local,ci-local-next}.sh "$repo/scripts/"
  printf 'raise SystemExit(0)\n' > "$repo/n4-platform/lab_space.py"
  ln -s "$root/scripts/lib" "$repo/scripts/lib"
  cd "$repo" || return 1
  ci="$repo/scripts/ci-local.sh"
  export PATH="$repo/bin:$PATH" KIT_JAVA8_PATHS='' CI_LOCAL_STUB_REMINDER=off
  printf 'feature/n4-engineering-platform\n' > branch
  cat > go/go-tool.sh <<'SH'
go_tool_bin() { printf '%s/bin/%s\n' "$PWD" "$2"; }
go_tool_cache_root() { :; }
SH
  cat > bin/git <<'SH'
#!/bin/bash
if [ "$1" = -C ]; then cd "$2" || exit 1; shift 2; fi
case "$1" in
  branch) cat branch ;;
  rev-parse) printf '%040d\n' 42 ;;
  check-ignore) [ ! -e unignored ] ;;
  diff) exit 0 ;;
  *) exit 9 ;;
esac
SH
  cat > bin/ci-steps <<'SH'
#!/bin/bash
if [ "$1" = changed ]; then echo changed >> replay; exit 0; fi
printf 'run\0mirror\0echo mirror >> replay\0'
SH
  printf '#!/bin/bash\nexit 0\n' > bin/host-budget
  printf '#!/bin/bash\necho "javac 1.8.0"\n' > bin/javac
  chmod +x bin/*
  cat > n4-platform/dispatch.py <<'PY'
import os, sys, tempfile
from pathlib import Path
name = Path(__file__).stem
assert sys.flags.isolated and sys.dont_write_bytecode
assert sys.argv[1:] == ['--candidate', '42'.zfill(40)]
assert not {'GIT_DIR', 'PYTHONPATH', 'NEXT_MARKER', 'JAVA_TOOL_OPTIONS'} & set(os.environ)
lab = Path.cwd() / 'n4-platform' / '.lab'
for key in ('HOME', 'TMPDIR', 'XDG_CACHE_HOME', 'GOCACHE', 'GOPATH'):
    path = Path(os.environ[key])
    assert path.is_dir() and lab in path.resolve().parents, key
assert tempfile.gettempdir() == os.environ['TMPDIR']
assert os.environ['GOPROXY'] == 'off' and os.environ['GOTOOLCHAIN'] == 'local'
with open('calls', 'a') as log:
    print(name, file=log)
print(name + ' output')
rc = Path(name + '.rc')
if rc.exists():
    print(name + ' diagnostic', file=sys.stderr)
    sys.exit(int(rc.read_text()))
PY
  cp n4-platform/{dispatch,workloads}.py
  mkdir n4-platform/agent-eval
  cat > n4-platform/agent-eval/test_agent_eval.py <<'PY'
import sys
from pathlib import Path
assert sys.flags.isolated and sys.dont_write_bytecode
Path('eval-calls').open('a').write('x')
sys.exit(int(Path('eval.rc').read_text()) if Path('eval.rc').exists() else 0)
PY
}

@test "NEXT9: the agent evaluation self-test runs after the comparisons and never lowers their verdict" {
  run --separate-stderr "$ci" --next
  [ "$status" -eq 0 ]
  [ "$(<eval-calls)" = x ]
  echo 1 > eval.rc
  run --separate-stderr "$ci" --next
  [ "$status" -eq 1 ]
  [ "$stderr" = 'ci-local: NEXT agent-eval failed' ]
  echo 3 > workloads.rc
  run --separate-stderr "$ci" --next
  [ "$status" -eq 3 ]
}

@test "NEXT1: --next alone pins both isolated comparisons to one commit without replaying CI" {
  TMPDIR="$repo/missing" GIT_DIR=wrong PYTHONPATH=wrong NEXT_MARKER=wrong JAVA_TOOL_OPTIONS=wrong run --separate-stderr "$ci" --next
  [ "$status" -eq 0 ]
  [ "$output" = $'dispatch output\nworkloads output' ]
  [ -z "$stderr" ]
  [ "$(<calls)" = $'dispatch\nworkloads' ]
  [ ! -e replay ]
}

@test "NEXT storage: admission failure before building the host check or creating a run" {
  printf 'import sys\nsys.exit("less than 60 GB free on /mnt/c")\n' > n4-platform/lab_space.py
  printf '#!/bin/bash\ntouch host-started\n' > bin/host-budget
  run --separate-stderr "$ci" --next
  [ "$status" -eq 3 ]
  [ -z "$output" ]
  [ "$stderr" = 'ci-local: NEXT BLOCKED: less than 60 GB free on /mnt/c' ]
  [ ! -e n4-platform/.lab ]
  [ ! -e host-started ]
  [ ! -e calls ]
}

@test "NEXT2: failures stay visible, both run, BLOCKED outranks a mismatch" {
  echo 1 > dispatch.rc
  run --separate-stderr "$ci" --next
  [ "$status" -eq 1 ]
  [ "$output" = $'dispatch output\nworkloads output' ]
  [ "$stderr" = $'dispatch diagnostic\nci-local: NEXT dispatch failed (exit 1)' ]
  echo 3 > workloads.rc
  run --separate-stderr "$ci" --next
  [ "$status" -eq 3 ]
  [ "$output" = $'dispatch output\nworkloads output' ]
  [ "$stderr" = $'dispatch diagnostic\nci-local: NEXT dispatch failed (exit 1)\nworkloads diagnostic\nci-local: NEXT workloads failed (exit 3)' ]
  [ "$(<calls)" = $'dispatch\nworkloads\ndispatch\nworkloads' ]
}

@test "NEXT3: an unignored or linked lab blocks before writing, never falls back to host temp" {
  touch unignored
  run --separate-stderr "$ci" --next
  [ "$status" -eq 3 ]
  [ "$stderr" = 'ci-local: NEXT BLOCKED: lab must be ignored' ]
  [ -z "$output" ]
  [ ! -e n4-platform/.lab ]
  mv unignored ignored
  mkdir other
  ln -s "$repo/other" n4-platform/.lab
  run --separate-stderr "$ci" --next
  [ "$status" -eq 3 ]
  [ "$stderr" = 'ci-local: NEXT BLOCKED: unsafe lab path' ]
  [ -z "$output" ]
  [ -z "$(ls -A other)" ]
  [ ! -e calls ]
}

@test "NEXT4: a default NEXT replay counts comparison failures alongside mirrored steps" {
  echo 1 > workloads.rc
  run "$ci"
  [ "$status" -eq 1 ]
  [[ "$output" == *'PASS mirror'*'workloads diagnostic'*'FAIL NEXT black-box comparisons (exit 1,'*'1 passed, 1 failed, 0 skipped,'* ]]
  [ "$(<replay)" = mirror ]
  [ "$(<calls)" = $'dispatch\nworkloads' ]
}

@test "NEXT8: a branch cut from NEXT replays the comparisons by default" {
  echo feature/next-improvements > branch
  run "$ci"
  [ "$status" -eq 0 ]
  [ "$(<calls)" = $'dispatch\nworkloads' ]
}

@test "NEXT5: --list, --only, explicit workflows, --changed ranges and other branches stay CI-only" {
  run "$ci" --list
  [ "$status" -eq 0 ]
  [[ "$output" == *'RUN mirror'* && "$output" != *'NEXT'* ]]
  run "$ci" --only mirror
  [ "$status" -eq 0 ]
  run "$ci" --ci-file fixture.yml
  [ "$status" -eq 0 ]
  run "$ci" --changed --range A..B
  [ "$status" -eq 0 ]
  echo main > branch
  run "$ci"
  [ "$status" -eq 0 ]
  [ "$(<replay)" = $'mirror\nmirror\nchanged\nmirror' ]
  [ ! -e calls ]
}

@test "NEXT7: automatic selection respects Git trust for an authorized shared checkout" {
  local real_git
  real_git="$(PATH="${PATH#*:}" command -v git)"
  # The authorization belongs only to this fixture, never to the operator's Git configuration.
  export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL="$BATS_TEST_TMPDIR/trust"
  "$real_git" init -q -b main
  # Force the ownership check even when ci-local starts Git with an empty environment.
  printf '#!/bin/bash\nexport GIT_TEST_ASSUME_DIFFERENT_OWNER=1\nexec %q "$@"\n' "$real_git" > bin/git
  run git branch --show-current
  [ "$status" -ne 0 ]
  printf '[safe]\n\tdirectory = %s\n' "$repo" > "$GIT_CONFIG_GLOBAL"
  run git branch --show-current
  [ "$status" -eq 0 ]
  [ "$output" = main ]
  run --separate-stderr "$ci"
  [ "$status" -eq 0 ]
  [[ "$output" == *'PASS mirror'*'1 passed, 0 failed, 0 skipped,'* ]]
  [ -z "$stderr" ]
  [ "$(<replay)" = mirror ]
  [ ! -e calls ]
}

@test "NEXT6: --next cannot swallow another mode" {
  run --separate-stderr "$ci" --next --changed
  [ "$status" -eq 2 ]
  [[ "$stderr" == *'ci-local.sh --next'* ]]
  [ -z "$output" ]
  [ ! -e calls ]
  [ ! -e replay ]
}
