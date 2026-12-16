#!/usr/bin/env bash
# shellcheck shell=bash
# lib/ci-local-gates.sh — the tree gates of `scripts/ci-local.sh --changed`. Sourced only, by ci-local.sh, after
# lib/ci-local-changed.sh, with ROOT, WORK, RANGE, NAMES, BODIES and CHANGED_FAILED set.
#
# CI failed on checks the pre-push replay did not run: go/internal/filesize (#969), go/internal/cardwidth (the
# 120-character kit-doc limit; PR #978 broke in CI only, #983), gofmt, the PR size. They now come from one table,
# go/internal/cisteps/gates.go (change -> check), through `ci-steps changed --gates`: one `gate` row per gate a
# changed file triggers. A row runs a `go test` of the packages that read the tree, the body of the ci.yml step it
# stands for (replayed as CI runs it, so the check cannot differ), or a command. TestEveryCIStepAndTreeGateHasALocalTwin
# fails when a ci.yml run step or a tree-reading Go package has no row there, so a new gate cannot be forgotten here.
# A failed gate counts in run_changed's summary; a soft gate (pr-size: the size:exception label decides in CI) prints
# WARN and counts nothing, whatever its exit (1: over the limit; any other: the size was not measured). A hard gate
# that never ran its rule (command missing: exit 127; go test `[build failed]`/`[setup failed]`) prints
# `FAIL <gate> (environment: ...)` and still counts as failed. A gate command sees CI_BASE, CI_HEAD, CI_RANGE (the --range
# argument, "" for the work tree) and CI_STEPS (the ci-steps binary): check-bats-skips runs `ci-steps bats-skips` (#1533).

# gate_run <name> <soft|hard> <command> — print PASS, WARN or FAIL, or NOT AVAILABLE for an unchecked stub compile.
# Every gate runs from the repository root without git's local environment (GIT_DIR, GIT_INDEX_FILE, GIT_WORK_TREE...): the pre-push hook
# exports them, and a gate's own git calls (the go test fixture repositories) would otherwise read and write the
# pushing repository, failing where CI passes and committing fixtures into it.
gate_run() {
  local name="$1" mode="$2" cmd="$3" out="$WORK/gates/${GATE_ID:-0}.out" rc=0 i hit=0 base=origin/main head=HEAD v t0=$SECONDS secs
  local -a gitenv=()
  for v in $(git rev-parse --local-env-vars); do gitenv+=(-u "$v"); done
  [ -z "$RANGE" ] || { base="${RANGE%%..*}"; head="${RANGE#*..}"; }
  printf '== %s\n' "$name"
  mkdir -p "$WORK/gates" "$WORK/runner-temp/${GATE_ID:-0}"
  if [[ "$cmd" == step:* ]]; then
    for i in "${!NAMES[@]}"; do
      # shellcheck disable=SC2053  # the step name is matched against a glob on purpose
      [[ "${NAMES[$i]}" == ${cmd#step:} ]] || continue
      hit=1
      (cd "$ROOT" && env "${gitenv[@]}" CI=true RUNNER_TEMP="$WORK/runner-temp/${GATE_ID:-0}" bash -e -c "${BODIES[$i]}") \
        > "$out" 2>&1 < /dev/null || rc=$?
      [ "$rc" -eq 0 ] || break
    done
    [ "$hit" -eq 1 ] || { printf 'SKIP %s (this workflow has no step %s)\n' "$name" "${cmd#step:}"; return 0; }
  else
    (cd "$ROOT" && env "${gitenv[@]}" CI_BASE="$base" CI_HEAD="$head" CI_RANGE="$RANGE" CI_STEPS="${CI_STEPS:-}" bash -c "$cmd") > "$out" 2>&1 < /dev/null || rc=$?
  fi
  if [ "$rc" -eq 0 ]; then
    [ "$mode" != soft ] || grep -m 1 '^pr-size: total' "$out" || true
    # check-bats-skips also names unchecked, variable-built reasons. Keep those hints without changing PASS.
    grep '^unchecked skip: ' "$out" || true
    # Match both the gate name and the prefix emitted by ci-local-stubs.sh for an unavailable compile (#1571).
    local verdict=PASS
    if [ "${name%% *}" = stub-compile ] && grep -q '^unchecked skip: stub-compile: ' "$out"; then
      verdict='NOT AVAILABLE'
    fi
    printf '%s %s (%ds)\n' "$verdict" "$name" "$((SECONDS - t0))"
    return 0
  fi
  cat "$out"
  secs="$((SECONDS - t0))"
  if [ "$mode" = soft ]; then
    # A soft gate never blocks a push: exit 1 is its finding, any other exit (no origin/main, an unresolvable --range)
    # means the check did not run to a verdict.
    if [ "$rc" -eq 1 ]; then printf 'WARN %s (exit %d, %ds)\n' "$name" "$rc" "$secs"
    else printf 'WARN %s (exit %d: the size was not measured, %ds)\n' "$name" "$rc" "$secs"; fi
    return 0
  fi
  # A missing command (127) or a go test that did not build or set up is no finding of the gate's rule: name the
  # environment, so the reader does not look for a size or width violation. It still fails the gate (exit 1, no new class).
  local env_why=""
  if [ "$rc" -eq 127 ]; then env_why="command not found"
  else env_why=$(grep -o -m 1 '\[\(build\|setup\) failed\]' "$out" || true); [ -z "$env_why" ] || env_why="go test $env_why"; fi
  if [ -n "$env_why" ]; then printf 'FAIL %s (environment: %s, exit %d, %ds)\n' "$name" "$env_why" "$rc" "$secs"
  else printf 'FAIL %s (exit %d, %ds)\n' "$name" "$rc" "$secs"; fi
  CHANGED_FAILED=$((CHANGED_FAILED + 1))
}

# gates_start — start every `gate` row of the plan (changed.plan, written by run_changed) in table order, at most
# ${JOBS:-3} at a time (ci-local's -j). Each gate is its own background subshell with its own output file
# ($WORK/gates/<n>.out, the command's output) and its own log ($WORK/gates/<n>.log: what gate_run prints), its own
# RUNNER_TEMP and its failure count in $WORK/gates/<n>.failed, so no two gates share a file (#1567 F1).
gates_start() {
  local kind name mode cmd n=0
  GATE_N=0 GATE_PIDS=()
  mkdir -p "$WORK/gates"
  while IFS=$'\t' read -r kind name mode cmd; do
    [ "$kind" = gate ] || continue
    n=$((n + 1))
    while [ "$(jobs -rp | wc -l)" -ge "${JOBS:-3}" ]; do wait -n || :; done
    # shellcheck disable=SC2030  # the subshell counts its own gate; gates_collect adds the files' counts to the parent's
    (GATE_ID=$n CHANGED_FAILED=0; gate_run "$name" "$mode" "$cmd"; printf '%d\n' "$CHANGED_FAILED" > "$WORK/gates/$n.failed") \
      > "$WORK/gates/$n.log" 2>&1 &
    GATE_PIDS[n]=$!
  done < "$WORK/changed.plan"
  GATE_N=$n
}

# gates_collect — print each gate's log in table order, as soon as it and the gates before it are done, and add the
# gates' failure counts to CHANGED_FAILED. A gate that left no count was killed: it counts as failed.
gates_collect() {
  local n failed
  for ((n = 1; n <= GATE_N; n++)); do
    wait "${GATE_PIDS[n]}" || :
    cat "$WORK/gates/$n.log"
    if [ -f "$WORK/gates/$n.failed" ] && IFS= read -r failed < "$WORK/gates/$n.failed"; then
      # shellcheck disable=SC2031  # the count comes from the file, not from the subshell's variable
      CHANGED_FAILED=$((CHANGED_FAILED + failed))
    else printf 'FAIL gate %d (killed before it reported)\n' "$n"; CHANGED_FAILED=$((CHANGED_FAILED + 1)); fi
  done
}

# run_gates — every `gate` row of the plan, in table order (run_changed starts them before its lints and collects after).
run_gates() { gates_start; gates_collect; }
