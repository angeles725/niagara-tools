#!/usr/bin/env bats
# ci-pins.bats — the supply-chain pins of .github/workflows (kit issue #1566 C3, C8, C9, G1).
# CI_YML / WORKFLOWS_DIR name the files read; the defaults are the committed ones. A missing file or tool is
# a failure, never a skip.

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  CI="${CI_YML:-$ROOT/.github/workflows/ci.yml}"
  WF="${WORKFLOWS_DIR:-$ROOT/.github/workflows}"
  [ -f "$CI" ] || { echo "no workflow at $CI"; return 1; }
}

@test "PIN-shellcheck: ci.yml installs the tarball and sha256 scripts/lib/ci-local-tools.sh pins, checked before it is extracted" {
  # Mutation: PIN-shellcheck -- a curl | tar install runs whatever the release URL serves.
  local lib="$ROOT/scripts/lib/ci-local-tools.sh" sha ver step
  sha="$(sed -nE 's/^SC_SHA256=([0-9a-f]{64})$/\1/p' "$lib")"
  ver="$(sed -nE 's/^SC_VER=(v[0-9.]+)$/\1/p' "$lib")"
  [ -n "$sha" ] && [ -n "$ver" ]
  step="$(awk '/- name: Install shellcheck/{on=1;next} on&&/^      - /{exit} on' "$CI")"
  [ -n "$step" ]
  grep -qE "^[[:space:]]+SC=$ver\$" <<< "$step"
  grep -qE "^[[:space:]]+SC_SHA256=$sha\$" <<< "$step"
  # shellcheck disable=SC2016  # the text of ci.yml, looked for literally
  grep -q 'shellcheck-${SC}.linux.x86_64.tar.xz' <<< "$step"
  if grep -qE 'curl[^|]*\|[[:space:]]*tar' <<< "$step"; then echo "curl | tar in the shellcheck step"; return 1; fi
  local check extract
  check="$(grep -n 'sha256sum -c' <<< "$step" | head -n 1 | cut -d: -f1)"
  extract="$(grep -n 'tar -x' <<< "$step" | head -n 1 | cut -d: -f1)"
  [ -n "$check" ] && [ -n "$extract" ] && [ "$check" -lt "$extract" ]
}

@test "PIN-actions: every action of every workflow is pinned by a 40-hex commit SHA with its tag in a comment" {
  # Mutation: PIN-actions -- a moved tag changes what CI runs without a diff.
  local bad f line
  bad=""
  for f in "$WF"/*.yml; do
    [ -f "$f" ] || { echo "no workflow files in $WF"; return 1; }
    while IFS= read -r line; do
      grep -qE 'uses:[[:space:]]+[A-Za-z0-9_.-]+/[A-Za-z0-9_./-]+@[0-9a-f]{40}[[:space:]]+#[[:space:]]*v[0-9][0-9.]*[[:space:]]*$' <<< "$line" \
        || bad+="$f: $line"$'\n'
    done < <(grep -E '^[[:space:]]*(-[[:space:]]+)?uses:' "$f")
  done
  [ -z "$bad" ] || { printf 'not pinned by SHA:\n%s' "$bad"; return 1; }
}

@test "PIN-run-pure-test: the run-pure-test.bats step sets pipefail and writes its TAP to mktemp under RUNNER_TEMP" {
  # Mutation: PIN-run-pure-test -- `bats | tee` without pipefail passes a failing bats; a fixed /tmp name is shared.
  local step
  step="$(awk '/- name: run-pure-test.bats/{on=1;next} on&&/^  [a-z]/{exit} on' "$CI")"
  [ -n "$step" ]
  grep -q 'set -o pipefail' <<< "$step"
  grep -qE 'mktemp "\$\{RUNNER_TEMP[:-]' <<< "$step"
  if grep -q '/tmp/run-pure-test' <<< "$step"; then echo "a fixed /tmp name"; return 1; fi
}

@test "PIN-javac: the bats job asserts that javac -version reports 1.8, after it sets up Java 8" {
  # Mutation: PIN-javac -- a runner with another javac tests --release flags where CI means JDK 8's -source/-target.
  local java check
  java="$(grep -n 'name: Set up Java 8 (Temurin)' "$CI" | head -n 1 | cut -d: -f1)"
  check="$(grep -n 'name: Set up Java 8 check' "$CI" | head -n 1 | cut -d: -f1)"
  [ -n "$java" ] && [ -n "$check" ] && [ "$check" -gt "$java" ]
  awk '/name: Set up Java 8 check/{on=1;next} on&&/^      - /{exit} on' "$CI" | grep -q '"javac 1\.8\."\*'
}
