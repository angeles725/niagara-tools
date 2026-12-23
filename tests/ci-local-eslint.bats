#!/usr/bin/env bats
# ci-local-eslint.bats — the shared eslint install of scripts/ci-local.sh (#1626). The report-module eslint rows ran in CI
# and were skipped in a worktree without toolbelt/eslint/node_modules, so two template stores over the function-length limit
# passed every local check. A run with node but no install now installs the pinned eslint into
# ${XDG_CACHE_HOME:-~/.cache}/niagara-tools/eslint/<sha256 of package-lock.json> or FAILs with the command; without node the
# row is an explicit SKIP. The npm install itself is never run here: a fake npm stands in, so the cases test the decision.

# The cases share this tree's go/bin and each has its own XDG_CACHE_HOME: a tool built inside a case would leave go/bin
# linked to a cache that its teardown deletes.
setup_file() {
  local go="$BATS_TEST_DIRNAME/../go" tool
  # shellcheck source=/dev/null
  source "$go/go-tool.sh"
  for tool in ci-steps host-budget; do go_tool_bin "$go" "$tool" > /dev/null || return 1; done
}

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  R="$TMPDIR_T/root" CACHE="$TMPDIR_T/cache"
  mkdir -p "$R/scripts/lib" "$R/.github/workflows" "$R/build-n4-module-kit/toolbelt/eslint" "$TMPDIR_T/bin" "$TMPDIR_T/cg/init.scope"
  cp "$ROOT/scripts/ci-local.sh" "$R/scripts/"
  cp "$ROOT"/scripts/lib/*.sh "$R/scripts/lib/"
  cp "$ROOT"/build-n4-module-kit/toolbelt/eslint/package*.json "$R/build-n4-module-kit/toolbelt/eslint/"
  ln -s "$ROOT/go" "$R/go"
  # neutral host-budget limits (see tests/ci-local-host.bats): these cases read only fixtures
  mkdir -p "$TMPDIR_T/gocache"
  HB_NEUTRAL="--proc-root $ROOT/tests/fixtures/host-budget/proc --gocache $TMPDIR_T/gocache --disk-pct 100 --disk-min-free 1"
  printf '16\n' > "$TMPDIR_T/cg/init.scope/pids.current"
  printf '48129\n' > "$TMPDIR_T/cg/init.scope/pids.max"
  # CI's shape: the toolbelt npm step, and a Go step that exports KIT_REQUIRE_JS_TOOLS
  # shellcheck disable=SC2016  # the workflow text keeps its ${...} for the replayed step to expand
  printf '%s\n' 'name: CI' 'on: pull_request' 'jobs:' '  go:' '    runs-on: ubuntu-latest' '    steps:' \
    '      - name: Install the pinned npm tools' \
    '        run: npm ci --prefix build-n4-module-kit/toolbelt/eslint --ignore-scripts' \
    '      - name: Go step' '        run: |' '          export KIT_REQUIRE_JS_TOOLS=1' \
    '          echo "go-ran eslint=${KIT_ESLINT:-unset}"' > "$R/.github/workflows/ci.yml"
  printf '#!/bin/sh\nexit 0\n' > "$TMPDIR_T/bin/node"
  chmod +x "$TMPDIR_T/bin/node"
}
teardown() { rm -rf "$TMPDIR_T"; }

# fake_npm <exit> — an npm that logs its arguments and, for exit 0, writes the install `npm ci --prefix <dir>` would.
fake_npm() {
  # shellcheck disable=SC2016  # the stub's own $@ and $2, expanded when it runs (`npm ci --prefix <dir>`: the dir is $3)
  printf '#!/bin/sh\necho "$@" >> "%s/npm.log"\n[ "%s" = 0 ] || { echo "npm: fake failure (no network)" >&2; exit %s; }\nmkdir -p "$3/node_modules/.bin" "$3/node_modules/acorn"\n: > "$3/node_modules/.bin/eslint"\nchmod +x "$3/node_modules/.bin/eslint"\n' \
    "$TMPDIR_T" "$1" "$1" > "$TMPDIR_T/bin/npm"
  chmod +x "$TMPDIR_T/bin/npm"
}

# replay [args] — the replay of the fixture root, with no eslint or acorn settings of the host (a node binary that cannot
# run is NO_NODE=1), the fake node and npm first.
replay() {
  env -u KIT_ESLINT -u KIT_ACORN -u CI_LOCAL_ESLINT ${NO_NODE:+KIT_NODE=/nonexistent/node} PATH="$TMPDIR_T/bin:$PATH" \
    XDG_CACHE_HOME="$CACHE" \
    CI_LOCAL_CGROUP_ROOT="$TMPDIR_T/cg" CI_LOCAL_HOST_BUDGET_ARGS="$HB_NEUTRAL" JAVA8_HOME= KIT_JAVA8_PATHS= \
    "$R/scripts/ci-local.sh" "$@"
}

@test "E1: node present and no install: the eslint row is not a pass, it is a FAIL naming the npm command (exit 1)" {
  # Mutation: E1 -- skipping the row when the install is missing reports a green run that never linted (#1586, #1606).
  fake_npm 1
  run replay --only 'Go step'
  [ "$status" -eq 1 ]
  [[ "$output" == *"ci-local: eslint: FAIL: the pinned eslint is not installed and the install failed; run: npm ci --prefix $CACHE/niagara-tools/eslint/"*" --ignore-scripts --no-audit --no-fund"* ]]
  [[ "$output" != *"ci-local: eslint: shared install"* ]]
  [[ "$output" == *"eslint=unset"* ]]
  [[ "$output" == *"ci-local: 1 passed, 1 failed"* ]]
  [ ! -d "$CACHE/niagara-tools/eslint" ] || [ -z "$(ls "$CACHE/niagara-tools/eslint")" ]
}

@test "E2: node present and no install: npm ci runs once into a directory keyed by the lock file, and every step sees it" {
  fake_npm 0
  run replay --only 'Go step'
  [ "$status" -eq 0 ]
  key="$(sha256sum "$R/build-n4-module-kit/toolbelt/eslint/package-lock.json" | cut -d' ' -f1)"
  [[ "$output" == *"ci-local: eslint: shared install $CACHE/niagara-tools/eslint/$key (lock sha256 ${key:0:12})"* ]]
  [[ "$output" == *"go-ran eslint=$CACHE/niagara-tools/eslint/$key/node_modules/.bin/eslint"* ]]
  [ "$(wc -l < "$TMPDIR_T/npm.log")" -eq 1 ]
  grep -q -- "ci --prefix $CACHE/niagara-tools/eslint/$key.tmp.[0-9]* --ignore-scripts" "$TMPDIR_T/npm.log"
  # the second run finds the install; a changed lock file is a new directory, so npm runs again
  run replay --only 'Go step'
  [ "$status" -eq 0 ]
  [ "$(wc -l < "$TMPDIR_T/npm.log")" -eq 1 ]
  printf '\n' >> "$R/build-n4-module-kit/toolbelt/eslint/package-lock.json"
  run replay --only 'Go step'
  [ "$status" -eq 0 ]
  [ "$(wc -l < "$TMPDIR_T/npm.log")" -eq 2 ]
}

@test "E3: without node the row is an explicit SKIP with its reason, never a pass and never an install" {
  fake_npm 0
  NO_NODE=1 run replay --only 'Go step'
  [ "$status" -eq 0 ]
  [[ "$output" == *"ci-local: eslint: SKIP: node is not on PATH, so the report-module eslint rows and the vendorfloor tests do not run"* ]]
  [ ! -e "$TMPDIR_T/npm.log" ]
}

@test "E4: the --changed eslint gate fails with the command when node is present and the install fails, and skips loudly without node" {
  # The copied root $R has no in-tree install (CI has one under $ROOT), so the gate must provision.
  fake_npm 1
  run env PATH="$TMPDIR_T/bin:$PATH" XDG_CACHE_HOME="$CACHE" bash "$R/scripts/lib/ci-local-eslint-gate.sh"
  [ "$status" -eq 1 ]
  [[ "$output" == *"ci-local: eslint: FAIL: the pinned eslint is not installed and the install failed; run: npm ci --prefix "* ]]
  run env KIT_NODE="$TMPDIR_T/no-such-node" XDG_CACHE_HOME="$CACHE" bash "$R/scripts/lib/ci-local-eslint-gate.sh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"unchecked skip: eslint: no eslint verdict: the template and fixture js was not linted"* ]]
}
