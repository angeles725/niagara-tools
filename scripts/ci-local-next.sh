#!/usr/bin/env bash
# Private target of ci-local.sh --next (env -i, PATH only). The runners own all comparison logic.
set -euo pipefail
umask 077

blocked() {
  printf 'ci-local: NEXT BLOCKED: %s\n' "$1" >&2
  exit 3
}

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)" || blocked 'cannot locate checkout'
cd "$ROOT" || blocked 'cannot enter checkout'
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_OPTIONAL_LOCKS=0
candidate="$(git rev-parse --verify 'HEAD^{commit}')" || blocked 'cannot resolve HEAD'
lab="$ROOT/n4-platform/.lab"
if [ "$(realpath -m -- "$lab")" != "$lab" ] || [ -L "$lab" ]; then
  blocked 'unsafe lab path'
fi
git check-ignore -q n4-platform/.lab/next-ci-probe || blocked 'lab must be ignored'
command -v python3 >/dev/null || blocked 'python3 not found'
space=n4-platform/lab_space.py
if [ ! -f "$space" ] || [ -L "$space" ]; then
  blocked 'missing or unsafe space guard'
fi
reason="$(python3 -I -B "$space" 2>&1)" || blocked "$reason"
mkdir -p "$lab" || blocked 'cannot create lab'
work="$(mktemp -d "$lab/next-ci-XXXXXXXX")" || blocked 'cannot create private workspace'
mkdir "$work"/{home,tmp,cache,config,data,state,gradle,gocache,gopath,go} || blocked 'cannot prepare workspace'
export HOME="$work/home" TMPDIR="$work/tmp" XDG_CACHE_HOME="$work/cache" XDG_CONFIG_HOME="$work/config"
export XDG_DATA_HOME="$work/data" XDG_STATE_HOME="$work/state" GRADLE_USER_HOME="$work/gradle"
export GOCACHE="$work/gocache" GOPATH="$work/gopath" GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=2 GOFLAGS=-p=1

# Keep the standard host gate, but let go_tool_bin create its bin/ and stamps only in the private module.
# shellcheck disable=SC1091
. "$ROOT/go/go-tool.sh" || exit 3
# shellcheck disable=SC1091
. "$ROOT/scripts/lib/ci-local-host.sh" || exit 3
ln -s "$ROOT/go/"{go.mod,cmd,internal} "$work/go/" || blocked 'cannot prepare host gate'
ROOT="$work" check_host_budget

result=0
for name in dispatch workloads; do
  script="n4-platform/$name.py"
  if [ ! -f "$script" ] || [ ! -r "$script" ] || [ -L "$script" ]; then
    blocked "missing or unsafe $script"
  fi
  rc=0
  python3 -I -B "$script" --candidate "$candidate" || rc=$?
  if [ "$rc" -ne 0 ]; then
    printf 'ci-local: NEXT %s failed (exit %d)\n' "$name" "$rc" >&2
    case "$rc" in
      1|2) if [ "$rc" -gt "$result" ]; then result=$rc; fi ;;
      *) result=3 ;;
    esac
  fi
done
if ! python3 -I -B n4-platform/agent-eval/test_agent_eval.py; then
  printf 'ci-local: NEXT agent-eval failed\n' >&2
  [ "$result" -gt 0 ] || result=1
fi
exit "$result"
