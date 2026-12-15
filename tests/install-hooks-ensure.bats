#!/usr/bin/env bats
# install-hooks-ensure.bats — `scripts/install-hooks.sh --check` / `--ensure` and the post-merge hook that runs
# --ensure (issue #1535): a clone whose hooks are active gets the git config the kit added since (a merge driver)
# after a pull, without anyone rerunning the installer. --ensure never opts a clone in and never overrides a custom
# core.hooksPath; the hook never blocks git, and only a merge (not a commit, rewrite or checkout) runs it.
#
# git is REAL, on throwaway repos: an "origin" with the real hooks and symlinks to this repo's scripts/ and go/,
# and a clone. HOME is a temp dir, so no real ~/.claude or global git config is read or written.
bats_require_minimum_version 1.5.0

DRIVER=merge.registry-json.driver

load helpers/prebuild

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" install-hooks
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }
cfg() { git -C "$C" config --local --get "$1" 2>/dev/null || true; }

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  O="$BATS_TEST_TMPDIR/origin"; C="$BATS_TEST_TMPDIR/clone"
  export HOME="$BATS_TEST_TMPDIR/home" GIT_CONFIG_GLOBAL="$BATS_TEST_TMPDIR/gitconfig" GIT_CONFIG_NOSYSTEM=1
  unset PI_CODING_AGENT_DIR BUILD_N4_KIT INSTALL_HOOKS_ENSURE SKILL_DRIFT_WARN
  export GOCACHE_TRIM=0   # a pull here must never start the daily trim of the host's real Go cache (#1542)
  mkdir -p "$HOME" "$O"
  cp -R "$REPO/.githooks" "$O/"
  ln -s "$REPO/go" "$O/go"
  ln -s "$REPO/scripts" "$O/scripts"
  g "$O" init -q -b main
  g "$O" add -A
  g "$O" commit -qm base
  git clone -q "$O" "$C"
  g "$C" config core.hooksPath .githooks
}

pull_change() {
  printf 'x\n' > "$O/change.txt"; g "$O" add -A; g "$O" commit -qm "feat: change"
  g "$C" pull -q --no-rebase origin main
}

@test "IE1: a pull in a clone with active hooks and no merge driver sets the driver (post-merge runs --ensure)" {
  # Mutation: IE1 -- a post-merge without the --ensure call leaves the driver unset after the pull.
  [ -z "$(cfg $DRIVER)" ]
  run pull_change
  [ "$status" -eq 0 ]
  [ "$(cfg $DRIVER)" = "scripts/registry-merge.sh %O %A %B %P" ]
  [ -n "$(cfg merge.registry-json.name)" ]
  [[ "$output" == *"install-hooks: ensure: set $DRIVER"* ]]
}

@test "IE2: a pull in a current clone prints nothing about hooks and changes nothing" {
  ( cd "$C" && bash "$C/scripts/install-hooks.sh" >/dev/null )
  [ "$(cfg $DRIVER)" = "scripts/registry-merge.sh %O %A %B %P" ]
  run pull_change
  [ "$status" -eq 0 ]
  [[ "$output" != *"install-hooks"* ]]
}

@test "IE3: a custom core.hooksPath is neither overridden nor given a driver" {
  g "$C" config core.hooksPath .mine
  run env -C "$C" bash .githooks/post-merge
  [ "$status" -eq 0 ]
  [ "$(cfg core.hooksPath)" = ".mine" ]
  [ -z "$(cfg $DRIVER)" ]
}

@test "IE4: a clone that never opted in (no core.hooksPath) stays that way" {
  g "$C" config --unset core.hooksPath
  run env -C "$C" bash .githooks/post-merge
  [ "$status" -eq 0 ]
  [ -z "$(cfg core.hooksPath)" ]
  [ -z "$(cfg $DRIVER)" ]
}

@test "IE5: a commit, an amend and a branch checkout do not run --ensure (post-merge proper only)" {
  printf 'y\n' > "$C/local.txt"; g "$C" add -A
  run g "$C" commit -qm "feat: local"
  [ "$status" -eq 0 ]
  run g "$C" commit -q --amend -m "feat: local, reworded"
  [ "$status" -eq 0 ]
  run g "$C" checkout -q -b side
  [ "$status" -eq 0 ]
  [ -z "$(cfg $DRIVER)" ]
}

@test "IE6: a failing --ensure prints ONE WARN line naming the check, and the hook exits 0" {
  rm -f "$C/scripts"; mkdir "$C/scripts"
  printf '#!/usr/bin/env bash\necho boom >&2\nexit 3\n' > "$C/scripts/install-hooks.sh"
  run env -C "$C" bash .githooks/post-merge
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'install-hooks: WARN')" -eq 1 ]
  [[ "$output" == *"scripts/install-hooks.sh --check"* ]]
}

@test "IE7: a tree without scripts/install-hooks.sh is silent" {
  rm -f "$C/scripts"
  run env -C "$C" bash .githooks/post-merge
  [ "$status" -eq 0 ]
  [[ "$output" != *"install-hooks"* ]]
}

@test "IE8: --check exit codes through the wrapper: 1 with the fix line for a missing driver, 0 once ensured, 2 on a bad mix" {
  cd "$C"
  run bash "$C/scripts/install-hooks.sh" --check
  [ "$status" -eq 1 ]
  [[ "$output" == *"$DRIVER is unset"*"fix: scripts/install-hooks.sh --ensure"* ]]
  [ -z "$(cfg $DRIVER)" ]
  run bash "$C/scripts/install-hooks.sh" --ensure
  [ "$status" -eq 0 ]
  run bash "$C/scripts/install-hooks.sh" --check
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run bash "$C/scripts/install-hooks.sh" --check --force
  [ "$status" -eq 2 ]
}
