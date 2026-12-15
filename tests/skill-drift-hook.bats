#!/usr/bin/env bats
# skill-drift-hook.bats — .githooks/post-merge and post-checkout WARN when an installed skill launcher differs from
# the tracked copy (scripts/check-skill-drift.sh), naming the exact `scripts/install-skill.sh --skill <s> --harness
# all --force` fix. WARN only: exit 0 always, no network, silent when the install is current or absent. [ev: issue #1176]
#
# git is REAL here, on throwaway repos (an "origin" with the real hooks, the skill sources and symlinks to this repo's
# scripts/ and go/, and a clone with the hooks active). HOME is a temp dir: the real ~/.claude and the real installed
# skills are never read or written.
bats_require_minimum_version 1.5.0

load helpers/prebuild

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" check-skill-drift
  # the hooks run with a temp HOME: keep the Go caches of the real one, so nothing is fetched or rebuilt cold
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  O="$BATS_TEST_TMPDIR/origin"; C="$BATS_TEST_TMPDIR/clone"
  export HOME="$BATS_TEST_TMPDIR/home"
  export GOCACHE_TRIM=0   # a pull here must never start the daily trim of the host's real Go cache (#1542)
  unset PI_CODING_AGENT_DIR BUILD_N4_KIT   # a harness dir from the environment would point the check at a real install
  export INSTALL_HOOKS_ENSURE=0   # post-merge's --ensure (#1535) has its own tests; here a pull is about skills only
  mkdir -p "$HOME" "$O/build-n4-module-kit" "$O/mcp-n4-kit"
  cp -R "$REPO/.githooks" "$O/"
  cp -R "$REPO/build-n4-module-kit/skill" "$O/build-n4-module-kit/skill"
  cp -R "$REPO/mcp-n4-kit/skill" "$O/mcp-n4-kit/skill"
  ln -s "$REPO/go" "$O/go"
  ln -s "$REPO/scripts" "$O/scripts"
  g "$O" init -q -b main
  g "$O" add -A
  g "$O" commit -qm base
  git clone -q "$O" "$C"
  g "$C" config core.hooksPath .githooks
}

install_all() { "$REPO/scripts/install-skill.sh" --home "$HOME" --skill "$1" --harness all >/dev/null; }

@test "SDH1: a pull that changes an installed skill prints the drift and the exact fix, exit 0" {
  # Mutation: SDH1 -- no helper call in post-merge leaves a pull silent about the stale install.
  # The installed copy carries a local edit (a sha the kit never shipped), so it is only warned about, never reinstalled (#1535).
  install_all mcp-n4
  printf '\nlocal edit of the installed copy\n' >> "$HOME/.claude/skills/mcp-n4/SKILL.md"
  printf '\nnew tool note\n' >> "$O/mcp-n4-kit/skill/SKILL.md"
  g "$O" add -A; g "$O" commit -qm "docs: skill change"
  run g "$C" pull -q --no-rebase origin main
  [ "$status" -eq 0 ]
  [[ "$output" == *"skill-drift: installed mcp-n4 differs from the tracked copy"* ]]
  [[ "$output" == *"scripts/install-skill.sh --skill mcp-n4 --harness all --force"* ]]
  [ "$(printf '%s\n' "$output" | grep -c 'skill-drift:')" -eq 1 ]
}

@test "SDH2: a current install prints nothing after a pull" {
  install_all mcp-n4
  install_all build-n4-module
  printf 'unrelated\n' > "$O/other.txt"; g "$O" add -A; g "$O" commit -qm "feat: other"
  run g "$C" pull -q --no-rebase origin main
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SDH3: a skill that was never installed is not a drift warning" {
  printf '\nnew tool note\n' >> "$O/mcp-n4-kit/skill/SKILL.md"
  g "$O" add -A; g "$O" commit -qm "docs: skill change"
  run g "$C" pull -q --no-rebase origin main
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SDH4: the helper never blocks: a failing check script still exits 0 and stays quiet" {
  install_all mcp-n4
  rm -f "$C/scripts"
  mkdir "$C/scripts"
  printf '#!/usr/bin/env bash\necho boom >&2\nexit 3\n' > "$C/scripts/check-skill-drift.sh"
  chmod +x "$C/scripts/check-skill-drift.sh"
  run env -C "$C" bash .githooks/skill-drift-warn
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SDH5: outside a git work tree the helper exits 0, silent" {
  run env -C "$BATS_TEST_TMPDIR" bash "$C/.githooks/skill-drift-warn"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SDH6: a branch checkout warns on drift (post-checkout), a file checkout does not" {
  install_all mcp-n4
  printf '\nlocal edit of the installed copy\n' >> "$HOME/.claude/skills/mcp-n4/SKILL.md"
  printf '\nlocal edit\n' >> "$C/mcp-n4-kit/skill/SKILL.md"
  g "$C" add -A; g "$C" commit -qm "docs: local skill change"
  g "$C" checkout -q -b side
  run g "$C" checkout main
  [ "$status" -eq 0 ]
  [[ "$output" == *"scripts/install-skill.sh --skill mcp-n4 --harness all --force"* ]]
  run g "$C" checkout side -- mcp-n4-kit/skill/SKILL.md
  [ "$status" -eq 0 ]
  [[ "$output" != *"skill-drift"* ]]
}

@test "SDH7: a commit and an amend stay quiet about drift (post-commit, post-rewrite)" {
  install_all mcp-n4
  printf '\nlocal edit\n' >> "$C/mcp-n4-kit/skill/SKILL.md"
  run g "$C" commit -qam "docs: local skill change"
  [ "$status" -eq 0 ]
  [[ "$output" != *"skill-drift"* ]]
  run g "$C" commit -q --amend -m "docs: reworded"
  [ "$status" -eq 0 ]
  [[ "$output" != *"skill-drift"* ]]
}

@test "SDH8: the helper reaches no network: no fetch, curl, wget or git remote command in it" {
  run grep -nE '\b(curl|wget|ssh)\b|git +(fetch|pull|push|ls-remote|clone)' "$REPO/.githooks/skill-drift-warn"
  [ "$status" -eq 1 ]
}

# The second half of #1176: a session verifies it is current from the skill's own step 1.
# _step1 <skill file> <first-step regex> <next-step regex>  — the text of the numbered step 1.
_step1() { S="$2" E="$3" awk 'BEGIN {s=ENVIRON["S"]; e=ENVIRON["E"]} $0 ~ s {on=1; print; next} on && $0 ~ e {exit} on {print}' "$1"; }

@test "SDH9: each skill's step 1 names scripts/check-skill-drift.sh with its own --skill and the install fix" {
  # shellcheck disable=SC2016  # the backticks are literal regex text, not a command substitution
  run _step1 "$REPO/mcp-n4-kit/skill/SKILL.md" '^1\. `n4_describe_session`' '^2\. '
  [ "$status" -eq 0 ]
  [[ "$output" == *'scripts/check-skill-drift.sh --skill mcp-n4 --all'* ]]
  [[ "$output" == *'scripts/install-skill.sh --skill mcp-n4 --harness all --force'* ]]
  run _step1 "$REPO/build-n4-module-kit/skill/SKILL.md" '^1\. \*\*Orient guard' '^1a\.'
  [ "$status" -eq 0 ]
  [[ "$output" == *'scripts/check-skill-drift.sh --skill build-n4-module --all'* ]]
  [[ "$output" == *'scripts/install-skill.sh --skill build-n4-module --harness all --force'* ]]
}
