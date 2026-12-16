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
  [ -n "$sha" ]
  [ -n "$ver" ]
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
  [ -n "$check" ]
  [ -n "$extract" ]
  [ "$check" -lt "$extract" ]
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
  [ -n "$java" ]
  [ -n "$check" ]
  [ "$check" -gt "$java" ]
  awk '/name: Set up Java 8 check/{on=1;next} on&&/^      - /{exit} on' "$CI" | grep -q '"javac 1\.8\."\*'
}

@test "PIN-archives: cache only the two downloads and validate each copy before extraction" {
  # Mutation: PIN-archives -- an unverified cache hit must not reach tar or sudo.
  local step cache file pin line check extract
  cache="$(awk '/- name: Cache Bats archives/{on=1;next} on&&/^      - /{exit} on' "$CI")"
  step="$(awk '/- name: Install bats-core/{on=1;next} on&&/^      - /{exit} on' "$CI")"
  [[ "$cache" == *"uses: actions/cache@"* ]]
  [[ "$cache" == *"hashFiles('.github/workflows/ci.yml')"* ]]
  [ "$(grep -c 'runner.temp' <<< "$cache")" -eq 2 ]
  # Leave time for the fallback and the tests inside the 15-minute job.
  [ "$(grep -cF 'curl -fsSL --proto =https --connect-timeout 20 --max-time 60 --retry 3 --retry-max-time 60' <<< "$step")" -eq 1 ]
  [ "$(grep -cE '^[[:space:]]+download ' <<< "$step")" -eq 3 ]
  for file in bats.tar.gz parallel.tar.bz2; do
    pin=BATS_SHA256
    if [ "$file" = parallel.tar.bz2 ]; then pin=PAR_SHA256; fi
    grep -Fq "runner.temp }}/$file" <<< "$cache"
    line="$(grep -nF 'restore_archive "'"$file"'"' <<< "$step" | cut -d: -f1)"
    check="$(grep -nF "\${$pin}  \$T/$file" <<< "$step" | grep -F 'sha256sum -c' | cut -d: -f1)"
    extract="$(grep -nF "\"\$T/$file\"" <<< "$step" | grep -F 'tar -x' | cut -d: -f1)"
    [ -n "$line" ] && [ -n "$check" ] && [ -n "$extract" ] || return 1
    [ "$line" -lt "$check" ]
    [ "$check" -lt "$extract" ]
  done
}

prepare_install() {
  local name bs ps
  d="$BATS_TEST_TMPDIR"
  mkdir -p "$d/bin" "$d/home" "$d/runner temp"
  # mkdir/touch acknowledge the Parallel citation; head selects its first version line.
  for name in cp sha256sum mktemp mkdir touch head rm; do
    ln -s "$(command -v "$name")" "$d/bin/$name"
  done
  bs=$(printf bats.tar.gz | sha256sum | cut -d' ' -f1)
  ps=$(printf parallel.tar.bz2 | sha256sum | cut -d' ' -f1)
  # Run only the repository step, not a user-supplied CI_YML. No real curl, tar or sudo on PATH.
  cat > "$d/install" <<'SH'
curl() {
  local url=${!#}
  while [[ $# -gt 0 && $1 != -o ]]; do shift; done
  echo "$url" >> "$HOME/urls"
  [[ $url != https://ftpmirror.gnu.org/* ]] || return 60
  if [[ $MODE == bad ]]; then printf wrong > "$2"; else printf %s "${2##*/}" > "$2"; fi
}
tar() {
  [[ $2 == "$T/"* && $(<"$2") == "${2##*/}" ]] || return 1
  echo "extract ${2##*/}" >> "$HOME/log"
}
sudo() { echo install >> "$HOME/log"; }
bats() { :; }
parallel() { :; }
SH
  awk '/- name: Install bats-core/{on=1;next} on&&/^      - /{exit} on&&/run: \|/{body=1;next} body' \
    "$ROOT/.github/workflows/ci.yml" | sed -e 's/^          //' -e "s/^BATS_SHA256=.*/BATS_SHA256=$bs/" \
    -e "s/^PAR_SHA256=.*/PAR_SHA256=$ps/" >> "$d/install"
  expected=$'extract bats.tar.gz\ninstall\nextract parallel.tar.bz2\ninstall'
  urls=$'https://ftpmirror.gnu.org/parallel/parallel-20240222.tar.bz2\nhttps://ftp.gnu.org/gnu/parallel/parallel-20240222.tar.bz2'
}

install_step() {
  env -i HOME="$d/home" RUNNER_TEMP="$d/runner temp" PATH="$d/bin" \
    MODE="$1" "$(command -v bash)" -e "$d/install" 2> "$d/error"
}

run_install() {
  run install_step "$1"
  if [[ $1 == bad ]]; then
    grep -Fq 'sha256 mismatch: parallel-20240222' "$d/error"
  else
    [ ! -s "$d/error" ]
  fi
}

@test "PIN-recovery: cold install saves both archives after the GNU mirror fails" {
  prepare_install
  run_install cold
  [ "$status" -eq 0 ]
  [ "$(<"$d/home/log")" = "$expected" ]
  [ "$(<"$d/home/urls")" = "https://github.com/bats-core/bats-core/archive/refs/tags/v1.10.0.tar.gz"$'\n'"$urls" ]
  [ "$(<"$d/runner temp/bats.tar.gz")" = bats.tar.gz ]
  [ "$(<"$d/runner temp/parallel.tar.bz2")" = parallel.tar.bz2 ]
}

@test "PIN-recovery: a warm install makes no requests" {
  prepare_install
  printf bats.tar.gz > "$d/runner temp/bats.tar.gz"
  printf parallel.tar.bz2 > "$d/runner temp/parallel.tar.bz2"
  run_install warm
  [ "$status" -eq 0 ]
  [ "$(<"$d/home/log")" = "$expected" ]
  [ ! -e "$d/home/urls" ]
}

@test "PIN-recovery: replace only the rejected private copy, preserving the read-only original" {
  prepare_install
  printf bats.tar.gz > "$d/runner temp/bats.tar.gz"
  local archive="$d/runner temp/parallel.tar.bz2"
  printf stale > "$archive"
  chmod 0444 "$archive"
  run_install restore
  [ "$status" -eq 0 ]
  [[ $output == *'::warning::Rejected cached parallel.tar.bz2; downloading a fresh copy'* ]]
  [ "$(<"$d/home/log")" = "$expected" ]
  [ "$(<"$d/home/urls")" = "$urls" ]
  [ "$(<"$archive")" = stale ]
  [ "$(stat -c %a "$archive")" = 444 ]
}

@test "PIN-recovery: a symlink is a silent miss, not a file to replace" {
  prepare_install
  printf bats.tar.gz > "$d/runner temp/bats.tar.gz"
  ln -s "$d/absent" "$d/runner temp/parallel.tar.bz2"
  run_install restore
  [ "$status" -eq 0 ]
  [[ $output != *'::warning::'* ]]
  [ "$(<"$d/home/log")" = "$expected" ]
  [ "$(<"$d/home/urls")" = "$urls" ]
  [ -L "$d/runner temp/parallel.tar.bz2" ]
  [ ! -e "$d/absent" ]
}

@test "PIN-recovery: a bad download stops before extraction and save" {
  prepare_install
  printf bats.tar.gz > "$d/runner temp/bats.tar.gz"
  run_install bad
  [ "$status" -eq 1 ]
  [ "$(<"$d/home/log")" = $'extract bats.tar.gz\ninstall' ]
  [ ! -e "$d/runner temp/parallel.tar.bz2" ]
}
