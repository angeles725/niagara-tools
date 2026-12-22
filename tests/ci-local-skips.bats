#!/usr/bin/env bats
bats_require_minimum_version 1.5.0
# ci-local-skips.bats — `scripts/ci-local.sh --changed` checks the skip reasons of the changed tests/*.bats files, and of
# the whole tree when tests/bats-skip-allowlist.txt changed, against that allowlist with the matcher of
# go/internal/checkbatsskips (CLS1-CLS4, issue #1533). CI's bats job matched the reasons a run printed, so a reworded
# `skip "..."` that no allowlist line matched passed every local gate and failed in CI only.
# The fixture is a throwaway repository: this checkout's HEAD without go/, a go/ of links to this checkout's, and this
# work tree's ci-local files; its workflow has one shellcheck step, so nothing is downloaded.

load helpers/ci-local-golinks

load helpers/prebuild

setup_file() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime
  . "$REPO/go/go-tool.sh"
  go_tool_bin_once "$REPO/go" ci-steps host-budget kit-state
}

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  R="$BATS_TEST_TMPDIR/r"
  export TMPDIR="$BATS_TEST_TMPDIR"
  mkdir -p "$R" "$BATS_TEST_TMPDIR/cg/init.scope" "$BATS_TEST_TMPDIR/gocache"
  # without shell-hygiene.bats: a changed bats file selects it, and here it would only re-lint the whole tree per run
  git -C "$REPO" archive HEAD -- ':(exclude)go' ':(exclude)tests/shell-hygiene.bats' | tar -x -C "$R"
  ci_local_link_go "$REPO" "$R"
  rm -rf "$R/scripts/lib"
  cp "$REPO/scripts/ci-local.sh" "$R/scripts/"
  cp -R "$REPO/scripts/lib" "$R/scripts/"
  printf 'name: CI\non: pull_request\njobs:\n  lint:\n    runs-on: ubuntu-latest\n    steps:\n      - name: shellcheck\n        run: shellcheck scripts/*.sh .githooks/*\n' \
    > "$R/.github/workflows/ci.yml"
  printf '16\n' > "$BATS_TEST_TMPDIR/cg/init.scope/pids.current"
  printf '48129\n' > "$BATS_TEST_TMPDIR/cg/init.scope/pids.max"
  export CI_LOCAL_CGROUP_ROOT="$BATS_TEST_TMPDIR/cg"
  export CI_LOCAL_HOST_BUDGET_ARGS="--proc-root $REPO/tests/fixtures/host-budget/proc --gocache $BATS_TEST_TMPDIR/gocache --disk-min-free 1"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
  # one bats file whose first skip the committed allowlist allows and whose second it never does (a skip that must not run in CI)
  printf '#!/usr/bin/env bats\n@test "a" {\n  skip "launcher not installed on this machine"\n}\n@test "b" {\n  skip "node not installed"\n}\n' > "$R/tests/cls.bats"
  git -C "$R" init -q -b main
  git -C "$R" add -A
  git -C "$R" commit -q -m base
  git -C "$R" update-ref refs/remotes/origin/main HEAD
}

# reason <text> — tests/cls.bats with skip "<text>" in its first test (a literal reason).
reason() {
  printf '#!/usr/bin/env bats\n@test "a" {\n  skip "%s"\n}\n@test "b" {\n  skip "node not installed"\n}\n' "$1" > "$R/tests/cls.bats"
}

@test "CLS1: a changed skip reason no allowlist line matches fails --changed, naming file, line and reason" {
  # Mutation: CLS1 -- dropping the check-bats-skips row of gates.go leaves a reworded reason to the CI bats job.
  reason "launcher is not installed on this machine"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 1 ]
  [[ "$output" == *"UNLISTED skip: tests/cls.bats:3 — launcher is not installed on this machine"* ]]
  [[ "$output" == *"1 of 1 changed skip(s) match no line of tests/bats-skip-allowlist.txt"* ]]
  [[ "$output" == *"FAIL check-bats-skips (changed bats skip reasons)"* ]]
  [[ "$output" == *"ci-local: --changed: 1 check(s) failed"* ]]
  [[ "$output" == *"PASS bats tests/shell-hygiene.bats"* ]]   # selected for the changed file; its command finds no suite here
}

@test "CLS2: an allowed reason passes, and so does a pushed range that holds it" {
  reason "no Chrome (set KIT_CHROME or PUPPETEER_EXECUTABLE_PATH)"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS check-bats-skips (changed bats skip reasons)"* ]]
  [[ "$output" == *"ci-local: --changed: 0 check(s) failed"* ]]
  git add -A
  git commit -q -m "allowed"
  run bash scripts/ci-local.sh --changed --range "$(git rev-parse HEAD~1)..HEAD"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS check-bats-skips (changed bats skip reasons)"* ]]
  reason "a reason nobody reviewed"
  git commit -q -am "unlisted"
  run bash scripts/ci-local.sh --changed --range "$(git rev-parse HEAD~1)..HEAD"
  [ "$status" -eq 1 ]
  [[ "$output" == *"UNLISTED skip: tests/cls.bats:3 — a reason nobody reviewed"* ]]
}

@test "CLS3: a reason built from a variable is reported as unchecked, not as a failure; an untouched unlisted skip stays quiet" {
  # shellcheck disable=SC2016  # the fixture holds a literal $TOOL: the reason is built from a variable
  printf '#!/usr/bin/env bats\n@test "a" {\n  skip "no $TOOL here"\n}\n@test "b" {\n  skip "node not installed"\n}\n' > "$R/tests/cls.bats"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 0 ]
  [[ "$output" == *"unchecked skip: tests/cls.bats:3 — no \$TOOL here (built from variables)"* ]]
  [[ "$output" != *"node not installed"* ]]
  [[ "$output" == *"PASS check-bats-skips (changed bats skip reasons)"* ]]
}

@test "CLS4: a change to the allowlist alone fails when it drops the line a skip of the tree needs" {
  # Mutation: CLS4 -- triggering only on tests/*.bats lets a removed allowlist line through to CI.
  grep -v '^\^launcher not installed on this machine\$' "$R/tests/bats-skip-allowlist.txt" > "$BATS_TEST_TMPDIR/allow"
  cp "$BATS_TEST_TMPDIR/allow" "$R/tests/bats-skip-allowlist.txt"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 1 ]
  [[ "$output" == *"UNLISTED skip: tests/cls.bats:3 — launcher not installed on this machine"* ]]
  [[ "$output" == *"FAIL check-bats-skips (changed bats skip reasons)"* ]]
}

@test "CLS4b: an allowlist change that keeps every line a skip needs passes, and says nothing of the unlisted skip nobody touched" {
  printf '^another reason$\n' >> "$R/tests/bats-skip-allowlist.txt"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS check-bats-skips (changed bats skip reasons)"* ]]
  [[ "$output" != *"node not installed"* ]]
}

@test "CLS5: a change with no bats file and no allowlist does not run the check" {
  printf '# note\n' >> "$R/README.md"
  cd "$R"
  run bash scripts/ci-local.sh --changed
  [ "$status" -eq 0 ]
  [[ "$output" != *"check-bats-skips"* ]]
}
