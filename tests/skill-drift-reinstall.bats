#!/usr/bin/env bats
# skill-drift-reinstall.bats — after a pull, .githooks/post-merge (skill-drift-warn + skill-drift-reinstall) reinstalls an
# installed skill copy that is an UNMODIFIED earlier version of the kit's file, per harness, with ONE line saying so, and
# keeps the WARN (naming the --force fix) for a copy with a local edit. A local edit is never overwritten. [ev: issue #1535]
#
# git is REAL, on throwaway repos (an "origin" with the real hooks, the skill sources and symlinks to this repo's scripts/
# and go/, and a clone with the hooks active). HOME is a temp dir: the real ~/.claude and ~/.pi are never read or written.
bats_require_minimum_version 1.5.0

load helpers/prebuild

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" check-skill-drift install-skill
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  O="$BATS_TEST_TMPDIR/origin"; C="$BATS_TEST_TMPDIR/clone"
  export HOME="$BATS_TEST_TMPDIR/home" GIT_CONFIG_GLOBAL="$BATS_TEST_TMPDIR/gitconfig" GIT_CONFIG_NOSYSTEM=1
  unset PI_CODING_AGENT_DIR BUILD_N4_KIT SKILL_DRIFT_REINSTALL
  export GOCACHE_TRIM=0   # a pull here must never start the daily trim of the host's real Go cache (#1542)
  export INSTALL_HOOKS_ENSURE=0   # post-merge's --ensure has its own tests (install-hooks-ensure.bats)
  CLAUDE="$HOME/.claude/skills/mcp-n4/SKILL.md"; PI="$HOME/.pi/agent/skills/mcp-n4/SKILL.md"; PIPROMPT="$HOME/.pi/agent/prompts/mcp-n4.md"
  mkdir -p "$HOME/.pi/agent" "$O/build-n4-module-kit" "$O/mcp-n4-kit"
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
  "$REPO/scripts/install-skill.sh" --home "$HOME" --skill mcp-n4 --harness all >/dev/null
  "$REPO/scripts/install-skill.sh" --home "$HOME" --skill build-n4-module --harness all >/dev/null
}

change_skill() { printf '\nnew tool note\n' >> "$O/mcp-n4-kit/skill/SKILL.md"; g "$O" add -A; g "$O" commit -qm "docs: skill change"; }
pull() { g "$C" pull -q --no-rebase origin main; }

@test "SDR1: a pull that changes a skill reinstalls every unmodified harness copy, one line each, no WARN" {
  # Mutation: SDR1 -- no reinstall call in skill-drift-warn leaves the stale copies and the WARN line.
  change_skill
  run pull
  [ "$status" -eq 0 ]
  [ "$(grep -c 'skill-drift: reinstalled mcp-n4 for ' <<<"$output")" -eq 2 ]
  [[ "$output" == *"skill-drift: reinstalled mcp-n4 for claude — the installed copy was an unmodified earlier version (sha256 matches "* ]]
  [[ "$output" == *"skill-drift: reinstalled mcp-n4 for pi "* ]]
  [[ "$output" != *"differs from the tracked copy"* ]]
  cmp "$CLAUDE" "$C/mcp-n4-kit/skill/SKILL.md"
  cmp "$PI" "$C/mcp-n4-kit/skill/SKILL.md"
}

@test "SDR2: a locally edited installed copy is kept and only warned about, with the --force fix" {
  printf '\nmy own edit\n' >> "$CLAUDE"
  change_skill
  run pull
  [ "$status" -eq 0 ]
  [[ "$output" == *"skill-drift: installed mcp-n4 differs from the tracked copy (claude) — fix: scripts/install-skill.sh --skill mcp-n4 --harness all --force"* ]]
  [[ "$output" != *"reinstalled mcp-n4 for claude"* ]]
  grep -qF 'my own edit' "$CLAUDE"
  # the other harness was unmodified: it is reinstalled on its own
  [[ "$output" == *"skill-drift: reinstalled mcp-n4 for pi "* ]]
  cmp "$PI" "$C/mcp-n4-kit/skill/SKILL.md"
}

@test "SDR3: a changed prompt template reinstalls an unmodified prompt file; an edited prompt file is kept" {
  printf '\nExtra prompt line.\n' >> "$O/mcp-n4-kit/skill/prompt.md"; g "$O" add -A; g "$O" commit -qm "docs: prompt change"
  run pull
  [ "$status" -eq 0 ]
  [[ "$output" == *"skill-drift: reinstalled mcp-n4 for pi "* ]]
  grep -qF 'Extra prompt line.' "$PIPROMPT"
  printf '\nMy prompt edit.\n' >> "$PIPROMPT"
  printf '\nSecond prompt line.\n' >> "$O/mcp-n4-kit/skill/prompt.md"; g "$O" add -A; g "$O" commit -qm "docs: prompt change 2"
  run pull
  [ "$status" -eq 0 ]
  [[ "$output" == *"installed mcp-n4 differs from the tracked copy (pi)"* ]]
  grep -qF 'My prompt edit.' "$PIPROMPT"
  [[ "$output" != *"reinstalled mcp-n4 for pi"* ]]
}

@test "SDR4: SKILL_DRIFT_REINSTALL=0 keeps today's WARN and writes nothing" {
  change_skill
  before="$(cat "$CLAUDE")"
  SKILL_DRIFT_REINSTALL=0 run pull
  [ "$status" -eq 0 ]
  [[ "$output" == *"installed mcp-n4 differs from the tracked copy (claude, pi)"* ]]
  [[ "$output" != *"reinstalled"* ]]
  [ "$(cat "$CLAUDE")" = "$before" ]
}

@test "SDR5: a newer installed copy (a checkout of an older branch) is not downgraded" {
  change_skill
  pull >/dev/null 2>&1
  g "$C" checkout -q -b old HEAD~1
  run g "$C" checkout -q main
  [ "$status" -eq 0 ]
  run g "$C" checkout -q old
  [ "$status" -eq 0 ]
  [[ "$output" == *"installed mcp-n4 differs from the tracked copy"* ]]
  [[ "$output" != *"reinstalled"* ]]
  grep -qF 'new tool note' "$CLAUDE"
}

@test "SDR-branch: a merge between branches never installs a skill origin/main does not have; the WARN stays (#1779)" {
  # Mutation: SDR-branch -- without the origin/main check an unmerged branch replaces the skill every agent uses.
  before="$(cat "$CLAUDE")"
  g "$C" checkout -q -b topic
  printf '\nunmerged note\n' >> "$C/mcp-n4-kit/skill/SKILL.md"
  g "$C" commit -qam "docs: unmerged skill change" 2>/dev/null
  g "$C" checkout -q -b verify main
  run g "$C" merge -q --ff-only topic
  [ "$status" -eq 0 ]
  [[ "$output" != *"reinstalled mcp-n4"* ]]
  [[ "$output" == *"installed mcp-n4 differs from the tracked copy (claude, pi)"* ]]
  [ "$(cat "$CLAUDE")" = "$before" ]
}
