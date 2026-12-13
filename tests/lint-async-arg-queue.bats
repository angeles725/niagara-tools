#!/usr/bin/env bats
# lint-async-arg-queue.bats — an ASYNC action that carries its value in the argument, on the default engine queue, WARNs
# (issue #1251): the engine's action queue keeps the first pending call of a (component, action) pair whatever its argument.
# The rule's golden cases live in go/internal/lint/rules/asyncargqueue.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-async-arg-queue.sh"
  SRC="$BATS_TEST_TMPDIR/Mod-rt/src/com/x"; mkdir -p "$SRC"
}

# cls <name> <annotation line>... -- <member line>...: a Niagara class at $SRC/<name>/X.java (annotations start at line 2).
cls() {
  local d="$SRC/$1" f; shift; mkdir -p "$d"; f="$d/X.java"
  { printf '@NiagaraType\n'
    while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do printf '%s\n' "$1"; shift; done
    shift
    printf 'public class X extends BComponent\n{\n'; printf '%s\n' "$@"; printf '}\n'; } > "$f"
}

@test "AAQ-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-async-arg-queue.sh [--strict] <src-root>..." ]
}

@test "AAQ-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-async-arg-queue.sh — WARNs an ASYNC action"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "AAQ1: an ASYNC action with a parameterType WARNs on its line; without a parameter, or a hidden timer callback, it does not" {
  # Mutation: AAQ1 -- ignoring the parameterType WARNs a no-argument async action and a hidden timer callback
  cls Arg '@NiagaraAction(name = "setTarget", parameterType = "BDouble", flags = Flags.ASYNC | Flags.OPERATOR)' -- '  public void doSetTarget(BDouble v) { go(v); }'
  run "$LINT" "$SRC/Arg"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-async-arg-queue  $SRC/Arg/X.java:2  ASYNC action \"setTarget\" carries its value in the argument (BDouble) on the default engine queue: of several pending calls only the first runs"* ]]
  run "$LINT" --strict "$SRC/Arg"
  [ "$status" -eq 1 ]
  cls NoArg '@NiagaraAction(name = "recalc", flags = Flags.ASYNC | Flags.OPERATOR)' '@NiagaraAction(name = "tick", flags = Flags.HIDDEN | Flags.ASYNC)' -- '  public void doRecalc() { go(); }'
  run "$LINT" --strict "$SRC/NoArg"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AAQ2: the same action in a class that overrides post() is clean (its own queue decides which call wins)" {
  # Mutation: AAQ2 -- ignoring a post() override WARNs a class that queues its own Invocations
  cls Post '@NiagaraAction(name = "setTarget", parameterType = "BDouble", flags = Flags.ASYNC)' -- \
    '  public void doSetTarget(BDouble v) { go(v); }' \
    '  public IFuture post(Action action, BValue arg, Context cx) { return queue.add(new Invocation(this, action, arg, cx)); }'
  run "$LINT" --strict "$SRC/Post"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AAQ3: an action with a parameter that is not ASYNC is clean" {
  # Mutation: AAQ3 -- reading an action that is not ASYNC WARNs a synchronous action with an argument
  cls Sync '@NiagaraAction(name = "setTarget", parameterType = "BDouble", flags = Flags.OPERATOR)' -- '  public void doSetTarget(BDouble v) { go(v); }'
  run "$LINT" --strict "$SRC/Sync"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
