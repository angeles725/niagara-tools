#!/usr/bin/env bats
# registry-merge.bats — scripts/registry-merge.sh, the git merge driver of go/internal/mcpn4/registry/registry.json
# (go/internal/registrymerge has the table-driven merge cases). Real git, a throwaway repository: two branches that
# each append a tool merge with no manual edit, the tools in registry order; a change of `server` stays a conflict.
# Hermetic: TMPDIR, HOME and git's global config are the test's own.

load helpers/prebuild

setup_file() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime
  . "$REPO/go/go-tool.sh"
  go_tool_bin_once "$REPO/go" registry-merge   # build now: setup() changes HOME, and go may not find its caches
}

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  export TMPDIR="$BATS_TEST_TMPDIR" HOME="$BATS_TEST_TMPDIR" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  R="$BATS_TEST_TMPDIR/repo"
  REG=go/internal/mcpn4/registry/registry.json
  git init -q -b main "$R"
  git -C "$R" config user.email t@e.st
  git -C "$R" config user.name test
  git -C "$R" config merge.registry-json.driver "$REPO/scripts/registry-merge.sh %O %A %B %P"
  cp "$REPO/.gitattributes" "$R/.gitattributes"
  mkdir -p "$R/$(dirname "$REG")"
  _registry 1 n4_a n4_b > "$R/$REG"
  git -C "$R" add -A && git -C "$R" commit -q -m base
}

# _registry <server version> <read tool name>...  — the registry layout: 2-space tool blocks, one per name.
_registry() {
  local version="$1" name sep=""; shift
  printf '{\n "server": {\n  "version": "%s"\n },\n "cli": {\n  "usage": "u"\n },\n "read_tools": [\n' "$version"
  for name in "$@"; do
    printf '%s  {\n   "name": "%s",\n   "needs_session": false\n  }' "$sep" "$name"
    sep=$',\n'
  done
  printf '\n ],\n "write_tools": [\n ]\n}\n'
}

_branch() {  # <branch> <server version> <tool>...  — a commit on a branch cut from main
  local branch="$1" version="$2"; shift 2
  git -C "$R" checkout -q -b "$branch" main
  _registry "$version" n4_a n4_b "$@" > "$R/$REG"
  git -C "$R" commit -q -am "$branch"
}

_names() { grep -o '"name": "[^"]*"' "$R/$REG" | cut -d'"' -f4 | tr '\n' ' '; }

@test "RM1: two branches that each append a tool merge clean, ours first (no manual edit)" {
  _branch ours 1 n4_c
  _branch theirs 1 n4_d
  git -C "$R" checkout -q ours
  run git -C "$R" merge --no-edit theirs
  [ "$status" -eq 0 ]
  [ "$(_names)" = "n4_a n4_b n4_c n4_d " ]
  [ -z "$(git -C "$R" status --porcelain)" ]
}

@test "RM2: a rebase of one appending branch onto the other replays clean" {
  _branch ours 1 n4_c
  _branch theirs 1 n4_d
  git -C "$R" checkout -q theirs
  run git -C "$R" rebase ours
  [ "$status" -eq 0 ]
  [ "$(_names)" = "n4_a n4_b n4_c n4_d " ]
}

@test "RM3: a change of server on one side is refused and stays a conflict, naming server or cli" {
  _branch ours 1 n4_c
  _branch theirs 2 n4_d
  git -C "$R" checkout -q ours
  run git -C "$R" merge --no-edit theirs
  [ "$status" -ne 0 ]
  [[ "$output" == *"server or cli changed"* ]]
  [ -n "$(git -C "$R" diff --name-only --diff-filter=U)" ]
}

@test "RM4: a document that is not JSON is refused and ours is left untouched" {
  printf '{ nope\n' > "$BATS_TEST_TMPDIR/theirs"
  _registry 1 n4_a > "$BATS_TEST_TMPDIR/ours"; cp "$BATS_TEST_TMPDIR/ours" "$BATS_TEST_TMPDIR/ours.keep"
  run bash "$REPO/scripts/registry-merge.sh" "$R/$REG" "$BATS_TEST_TMPDIR/ours" "$BATS_TEST_TMPDIR/theirs" x.json
  [ "$status" -eq 1 ]
  [[ "$output" == *"theirs is not valid JSON"* ]]
  cmp "$BATS_TEST_TMPDIR/ours" "$BATS_TEST_TMPDIR/ours.keep"
}

@test "RM5: install-hooks sets the driver the .gitattributes names" {
  grep -q "^$REG merge=registry-json\$" "$REPO/.gitattributes"
  # the installer acts on the clone it lives in (#1538): a clone of its own, holding a copy of scripts/
  K="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$K/.githooks"
  cp -R "$REPO/scripts" "$K/scripts"
  ln -s "$REPO/go" "$K/go"
  git init -q -b main "$K"
  run bash -c "cd '$K' && bash '$K/scripts/install-hooks.sh'"
  [ "$status" -eq 0 ]
  [ "$(git -C "$K" config --local merge.registry-json.driver)" = "scripts/registry-merge.sh %O %A %B %P" ]
}
