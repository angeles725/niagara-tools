#!/usr/bin/env bats
# RED-first tests for scripts/install-hooks.sh — the opt-in installer that ACTIVATES the
# retro-enforcement pre-push gate by pointing git at the kit's hooks: `git config core.hooksPath
# .githooks` (Campaign 5, AG-PR1). The gate ships inert; this is what makes it bite in a live repo.
#
# The script has landed: each test still SKIPS when it is missing from a checkout (this suite's red-first
# convention), and must pass when it is there. git is REAL here (a throwaway repo), which is allowed — install-hooks.sh lives
# under scripts/, not toolbelt/, so the kit-links L2 rule ("no toolbelt script invokes git") does
# not apply to it.
#
# Contract these tests define:
#   * run from a repo root  -> sets --local core.hooksPath = .githooks, exit 0
#   * hooksPath unset OR already .githooks -> set/keep .githooks, exit 0 (idempotent)
#   * hooksPath set to some OTHER (custom) value -> REFUSE: leave it untouched, exit non-zero
#     (fail loud so a user's custom hooks are never silently clobbered; --force is the override)
#   * --uninstall -> unset the core.hooksPath we set (restore the default), exit 0

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # a throwaway git repo with a .githooks/ dir for the installer to point at. The installer acts on the clone it
  # lives in (#1538), so the repo holds its own copy of scripts/ and the Go module, never this checkout's.
  GR="$BATS_TEST_TMPDIR/repo"
  INSTALLER="$GR/scripts/install-hooks.sh"
  mkdir -p "$GR/.githooks"
  cp -R "$REPO/scripts" "$GR/scripts"
  ln -s "$REPO/go" "$GR/go"
  printf '#!/usr/bin/env bash\nexit 0\n' > "$GR/.githooks/pre-push"
  chmod +x "$GR/.githooks/pre-push"
  git -C "$GR" init -q
  git -C "$GR" config user.email t@e.st
  git -C "$GR" config user.name  test
}

hookspath() { git -C "$GR" config --local --get core.hooksPath 2>/dev/null || true; }

@test "I1: install sets core.hooksPath to .githooks (activates the gate)" {
  [ -f "$INSTALLER" ] || skip "scripts/install-hooks.sh not implemented yet (red-first)"
  ( cd "$GR" && bash "$INSTALLER" )
  [ "$(hookspath)" = ".githooks" ]
}

@test "I2: re-running install is idempotent — no error, still .githooks" {
  [ -f "$INSTALLER" ] || skip "scripts/install-hooks.sh not implemented yet (red-first)"
  ( cd "$GR" && bash "$INSTALLER" )
  run bash -c "cd '$GR' && bash '$INSTALLER'"
  [ "$status" -eq 0 ]
  [ "$(hookspath)" = ".githooks" ]
}

@test "I3: --uninstall restores the default (unsets the core.hooksPath we set)" {
  [ -f "$INSTALLER" ] || skip "scripts/install-hooks.sh not implemented yet (red-first)"
  ( cd "$GR" && bash "$INSTALLER" )
  [ "$(hookspath)" = ".githooks" ]
  ( cd "$GR" && bash "$INSTALLER" --uninstall )
  [ -z "$(hookspath)" ]
}

@test "I4: install REFUSES to clobber a pre-existing CUSTOM core.hooksPath (guards it, exits non-zero)" {
  [ -f "$INSTALLER" ] || skip "scripts/install-hooks.sh not implemented yet (red-first)"
  git -C "$GR" config --local core.hooksPath .customhooks
  run bash -c "cd '$GR' && bash '$INSTALLER'"
  [ "$status" -ne 0 ]                     # must NOT silently overwrite a user's hooks
  [ "$(hookspath)" = ".customhooks" ]     # the custom path survives untouched
}

# R10-D1: the generated kit state (BUILD-STATE.md, retros/INDEX.md, toolbelt/INDEX.md) is not committed;
# .githooks/post-merge, post-checkout, post-rewrite and post-commit regenerate it. core.hooksPath activates every hook in .githooks/ at once,
# so the installer only has to ship them executable (git skips a non-executable hook silently) and
# materialize the state once, right away. [ev: retro ledger-generated-not-committed]
@test "I5: the regenerate hooks ship executable next to pre-push" {
  # Mutation: I5 -- committing a hook without its exec bit makes git skip it with no message.
  for h in pre-push post-merge post-checkout post-rewrite post-commit; do
    [ -x "$REPO/.githooks/$h" ] || { echo "not executable: .githooks/$h" >&2; return 1; }
  done
}

@test "I6: install runs post-merge once (materializes the kit state now) and names the live hooks" {
  # shellcheck disable=SC2016  # the stub hook's own $(...), expanded when the hook runs
  printf '#!/usr/bin/env bash\ntouch "$(git rev-parse --show-toplevel)/regenerated"\nexit 0\n' > "$GR/.githooks/post-merge"
  chmod +x "$GR/.githooks/post-merge"
  run bash -c "cd '$GR' && bash '$INSTALLER'"
  [ "$status" -eq 0 ]
  [ -f "$GR/regenerated" ]
  [[ "$output" == *"post-merge, post-checkout, post-rewrite, post-commit"* ]]
}

# #1538: the installer acts on the clone it lives in, whatever the current directory. Run from another repository
# (a Claude SessionStart hook does) it used to read, and with --ensure/--force/the default write, THAT repository's
# config, and its fix line pointed that repository's hooks at a .githooks it does not have.
# Mutation: IF1 -- dropping the `cd` to the script's own clone makes every case below act on the foreign repo.
_foreign() {
  FR="$BATS_TEST_TMPDIR/foreign"
  git init -q "$FR"
  git -C "$FR" config core.hooksPath .mine
  git -C "$FR" config user.name test
  FR_BEFORE="$(git -C "$FR" config --local --list)"
}
foreign_unchanged() { [ "$(git -C "$FR" config --local --list)" = "$FR_BEFORE" ]; }

@test "IF1: --check from a foreign repo reads the script's own clone, never the foreign config" {
  _foreign
  git -C "$GR" config --local core.hooksPath .githooks
  run bash -c "cd '$FR' && bash '$INSTALLER' --check"
  [ "$status" -eq 1 ]                                  # the clone has no merge driver yet
  [[ "$output" == *"merge.registry-json.driver is unset"* ]]
  [[ "$output" != *".mine"* ]]
  foreign_unchanged
}

@test "IF2: --ensure from a foreign repo repairs the script's own clone and leaves the foreign repo alone" {
  _foreign
  git -C "$GR" config --local core.hooksPath .githooks
  run bash -c "cd '$FR' && bash '$INSTALLER' --ensure"
  [ "$status" -eq 0 ]
  [ "$(git -C "$GR" config --local --get merge.registry-json.driver)" = "scripts/registry-merge.sh %O %A %B %P" ]
  foreign_unchanged
}

@test "IF3: the default install and --force from a foreign repo configure the script's own clone only" {
  _foreign
  run bash -c "cd '$FR' && bash '$INSTALLER'"
  [ "$status" -eq 0 ]
  [ "$(hookspath)" = ".githooks" ]
  foreign_unchanged
  git -C "$GR" config --local core.hooksPath .customhooks
  run bash -c "cd '$FR' && bash '$INSTALLER' --force"
  [ "$status" -eq 0 ]
  [ "$(hookspath)" = ".githooks" ]
  foreign_unchanged
}

@test "IF4: a script copy outside any git clone is exit 2, naming the directory" {
  mkdir -p "$BATS_TEST_TMPDIR/loose/scripts"
  cp "$INSTALLER" "$BATS_TEST_TMPDIR/loose/scripts/"
  run bash -c "cd '$GR' && bash '$BATS_TEST_TMPDIR/loose/scripts/install-hooks.sh' --check"
  [ "$status" -eq 2 ]
  [[ "$output" == *"install-hooks: $BATS_TEST_TMPDIR/loose/scripts is not inside a git clone"* ]]
}
