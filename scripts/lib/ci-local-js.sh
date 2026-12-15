#!/usr/bin/env bash
# shellcheck shell=bash
# lib/ci-local-js.sh — the npm prerequisite of ci.yml's Go step for scripts/ci-local.sh. Sourced only, with ROOT
# (the repo root) set by the caller.
# The Go step exports KIT_REQUIRE_JS_TOOLS=1, which fails the vendorfloor tests when node or acorn is missing; CI
# installs acorn in the npm step just before it. A run that selects the Go step without that npm step (--only "Go")
# on a host without acorn would fail on the missing tool, not on the code, so the export is replaced by an unset
# and a NOTE says so. A host that resolves acorn, or a run that includes the npm step, keeps CI's strict setting.
# (retro 2026-11-15 coordination-stretch T12)
# The pinned eslint is installed once per package-lock.json, outside every worktree (eslint_provision, #1626): a worktree
# without its own toolbelt/eslint/node_modules used to skip the report-module eslint rows, and CI did not.

# shellcheck disable=SC2034  # ESLINT_ROW and ESLINT_FAILED are read by ci-local-eslint-gate.sh and ci-local.sh
JS_REQUIRE_EXPORT='export KIT_REQUIRE_JS_TOOLS=1'

# acorn_available — the lookup order of go/internal/vendorfloor's tests: KIT_ACORN, the toolbelt's npm install,
# then a node that resolves acorn on its own.
acorn_available() {
  command -v "${KIT_NODE:-node}" >/dev/null 2>&1 || return 1
  [ -z "${KIT_ACORN:-}" ] || return 0
  [ ! -d "$ROOT/build-n4-module-kit/toolbelt/eslint/node_modules/acorn" ] || return 0
  "${KIT_NODE:-node}" -e 'require.resolve("acorn")' >/dev/null 2>&1
}

# js_tools_guard <name> <body> <npm step selected: 0|1> — print the body to run: unchanged, or with the export
# replaced by an unset (and a NOTE on stderr) when the npm step is not part of the run and acorn is missing.
js_tools_guard() {
  local name="$1" body="$2"
  if [ "$3" -eq 1 ] || [[ "$body" != *"$JS_REQUIRE_EXPORT"* ]] || acorn_available; then
    printf '%s' "$body"
    return 0
  fi
  printf "ci-local: NOTE: node or acorn is not installed and the npm step is not part of this run: KIT_REQUIRE_JS_TOOLS unset for '%s' (its vendorfloor tests skip; run without --only, or npm ci --prefix build-n4-module-kit/toolbelt/eslint)\n" "$name" >&2
  printf '%s' "${body//"$JS_REQUIRE_EXPORT"/unset KIT_REQUIRE_JS_TOOLS}"
}

ESLINT_TB=build-n4-module-kit/toolbelt/eslint
ESLINT_FAILED=0

# eslint_dir — the shared install directory: ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/eslint/<sha256 of the
# package-lock.json>; go/internal/reportmodule/eslint_shared.go resolves the same path. A new lock file is a new directory.
eslint_dir() {
  sha256_require ci-local || return 3
  printf '%s/niagara-tools/eslint/%s\n' "${XDG_CACHE_HOME:-$HOME/.cache}" "$(sha256_of "$ROOT/$ESLINT_TB/package-lock.json")"
}

# eslint_install <dir> — `npm ci` from the lock file into a scratch directory beside <dir>, then move it into place, so
# <dir> never holds a half install. The command is exactly the one CI runs, with --prefix <dir>.
eslint_install() {
  local tmp="$1.tmp.$$"
  mkdir -p "$tmp" && cp "$ROOT/$ESLINT_TB/package.json" "$ROOT/$ESLINT_TB/package-lock.json" "$tmp/" \
    && npm ci --prefix "$tmp" --ignore-scripts --no-audit --no-fund >&2 && mv "$tmp" "$1" && return 0
  rm -rf "$tmp"
  [ -x "$1/node_modules/.bin/eslint" ]  # another run finished the same install first
}

# eslint_provision — print one `ci-local: eslint: ...` row, set ESLINT_ROW to ok, skip or fail, and on ok export KIT_ESLINT
# and KIT_ACORN (the shared install) for every step. Never a silent skip and never a pass without an install:
#   KIT_ESLINT set or an in-tree install -> as they are;  CI_LOCAL_ESLINT=off or no node -> SKIP with its reason;
#   node but no install -> `npm ci` into the shared directory, or FAIL naming the command (npm missing, no network).
eslint_provision() {
  local dir cmd
  ESLINT_ROW=ok
  if [ "${CI_LOCAL_ESLINT:-}" = off ]; then ESLINT_ROW=skip; echo "ci-local: eslint: SKIP: CI_LOCAL_ESLINT=off"; return 0; fi
  if [ -n "${KIT_ESLINT:-}" ]; then echo "ci-local: eslint: KIT_ESLINT=$KIT_ESLINT (as set)"; return 0; fi
  if [ -x "$ROOT/$ESLINT_TB/node_modules/.bin/eslint" ]; then echo "ci-local: eslint: in-tree install $ESLINT_TB/node_modules"; return 0; fi
  if ! command -v "${KIT_NODE:-node}" >/dev/null 2>&1; then
    ESLINT_ROW=skip
    echo "ci-local: eslint: SKIP: node is not on PATH, so the report-module eslint rows and the vendorfloor tests do not run"
    return 0
  fi
  dir="$(eslint_dir)" || { ESLINT_ROW=fail; echo "ci-local: eslint: FAIL: no sha256 tool to key the shared install"; return 1; }
  cmd="npm ci --prefix $dir --ignore-scripts --no-audit --no-fund (from $ESLINT_TB/package-lock.json)"
  if [ ! -x "$dir/node_modules/.bin/eslint" ]; then
    echo "ci-local: eslint: installing the pinned eslint into $dir"
    if ! command -v npm >/dev/null 2>&1 || ! eslint_install "$dir"; then
      ESLINT_ROW=fail
      printf 'ci-local: eslint: FAIL: the pinned eslint is not installed and the install failed; run: %s\n' "$cmd"
      return 1
    fi
  fi
  export KIT_ESLINT="$dir/node_modules/.bin/eslint" KIT_ACORN="$dir/node_modules/acorn"
  printf 'ci-local: eslint: shared install %s (lock sha256 %.12s)\n' "$dir" "${dir##*/}"
}

# js_tools_provision <npm step selected: 0|1> — eslint_provision for a run whose steps use the eslint rows or the acorn tools
# (the Go step, a bats step of the kit's own workflow), unless the run's own npm step installs them. A failure counts in
# ESLINT_FAILED, which ci-local starts its failed count from; the steps still run.
js_tools_provision() {
  local i need=0 bats_re='(^|[;&|[:space:]])bats[[:space:]]'
  [ "$1" -eq 0 ] || { echo "ci-local: eslint: installed by the npm step of this run"; return 0; }
  # shellcheck disable=SC2154  # selected, BODIES and ESLINT_FAILED belong to ci-local.sh
  for i in "${selected[@]}"; do
    if [[ "${BODIES[$i]}" == *"$JS_REQUIRE_EXPORT"* || "${BODIES[$i]}" =~ $bats_re ]]; then need=1; fi
  done
  # the kit's workflow names the toolbelt install in its own npm step; a fixture workflow has none and needs no eslint
  [ "$need" -eq 1 ] && [[ "${BODIES[*]}" == *"--prefix $ESLINT_TB"* ]] || return 0
  eslint_provision || ESLINT_FAILED=1
}
