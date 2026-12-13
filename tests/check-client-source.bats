#!/usr/bin/env bats
# Tests for scripts/check-client-source.sh — is the module root the declared source of truth?
# [ev: retro client-source-of-truth Δ1] (git half of the preflight check; toolbelt scripts never
# call version control — kit-links L2 — so this lives in scripts/).
# Named mutation: read an unreadable BUILD-STATE as empty text -> CS-unreadable red.
# Named mutation: keep the CR of a CRLF line on its value -> CS-crlf red.
# Named mutation: read `--build-state ""` as no declaration -> CS-empty-path red.
# Named mutation: keep a byte-order mark on the first line -> CS-bom red.
# Named mutation: read UTF-16 as bytes -> CS-utf16 red; read a line a mark opens as no key -> CS-mid-bom red.
#
# Every repository is created under a temp dir with a throwaway identity; no network, no $HOME config.

setup() {
  TMPDIR_T="$(mktemp -d)"
  CS="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/scripts/check-client-source.sh"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid
  export GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
}
teardown() { rm -rf "$TMPDIR_T"; }

# _repo <dir> — a repo on branch main with two commits; C1/C2 hold their shas, MODROOT the module root
_repo() {
  mkdir -p "$1/Group/Mod"
  git -C "$1" init -q -b main
  printf 'a\n' > "$1/Group/Mod/a.txt"; git -C "$1" add -A; git -C "$1" commit -q -m one
  C1=$(git -C "$1" rev-parse HEAD)
  printf 'b\n' > "$1/Group/Mod/b.txt"; git -C "$1" add -A; git -C "$1" commit -q -m two
  C2=$(git -C "$1" rev-parse HEAD)
  MODROOT="$1/Group/Mod"
}

@test "CS1: module root outside any git work tree -> WARN, exit 0" {
  mkdir -p "$TMPDIR_T/plain/Mod"
  run "$CS" --declared unknown "$TMPDIR_T/plain/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  source-of-truth"*"not inside a git work tree"* ]]
}

@test "CS2: detached HEAD -> FAIL, exit 1" {
  _repo "$TMPDIR_T/r"
  git -C "$TMPDIR_T/r" checkout -q --detach "$C1"
  run "$CS" --declared "r@main@$C2" "$MODROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  source-of-truth"*"detached"* ]]
}

@test "CS3: on the declared branch at the declared commit -> PASS, exit 0" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared "r@main@$C2" "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  source-of-truth"* ]]
  [[ "$output" != *"FAIL"* ]]
}

@test "CS4: HEAD behind the declared commit (stale checkout) -> FAIL, exit 1" {
  _repo "$TMPDIR_T/r"
  git -C "$TMPDIR_T/r" reset -q --hard "$C1"
  run "$CS" --declared "r@main@$C2" "$MODROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  source-of-truth"*"stale"* ]]
}

@test "CS5: declared commit unknown to this checkout -> FAIL, exit 1" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared "r@main@0123456789abcdef0123456789abcdef01234567" "$MODROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  source-of-truth"*"not in this checkout"* ]]
}

@test "CS6: checkout on a different branch than declared -> FAIL, exit 1" {
  _repo "$TMPDIR_T/r"
  git -C "$TMPDIR_T/r" checkout -q -b feature
  run "$CS" --declared "r@main@$C2" "$MODROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  source-of-truth"*"feature"*"main"* ]]
}

@test "CS7: the module root lives in a different checkout than the declared path -> FAIL, exit 1" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared "<client-path>/other-tree@main@$C2" "$MODROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  source-of-truth"*"other-tree"* ]]
}

@test "CS8: HEAD ahead of the declared commit (new local work) -> PASS with an update note" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared "r@main@$C1" "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  source-of-truth"*"ahead"* ]]
}

@test "CS9: source_of_truth unknown -> WARN (honest unknown is not a failure), exit 0" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared unknown "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  source-of-truth"*"unknown"* ]]
}

@test "CS10: --build-state <file> --module <M> reads the envelope's source_of_truth field" {
  _repo "$TMPDIR_T/r"
  cat > "$TMPDIR_T/BUILD-STATE.md" <<EOF
<!-- build-state.v1 -->
module: Other
source_of_truth: elsewhere@main@$C1
<!-- /build-state.v1 -->
<!-- build-state.v1 -->
module: Mod
source_of_truth: r@main@$C2   # DECLARED
<!-- /build-state.v1 -->
EOF
  run "$CS" --build-state "$TMPDIR_T/BUILD-STATE.md" --module Mod "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  source-of-truth"* ]]
}

@test "CS11: a module with no source_of_truth field in BUILD-STATE -> WARN undeclared, exit 0" {
  _repo "$TMPDIR_T/r"
  printf '<!-- build-state.v1 -->\nmodule: Mod\n<!-- /build-state.v1 -->\n' > "$TMPDIR_T/BUILD-STATE.md"
  run "$CS" --build-state "$TMPDIR_T/BUILD-STATE.md" --module Mod "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  source-of-truth"*"undeclared"* ]]
}

@test "CS12: HEAD behind its local upstream tracking ref -> WARN naming the count (no network)" {
  _repo "$TMPDIR_T/up"
  git clone -q "$TMPDIR_T/up" "$TMPDIR_T/down"
  printf 'c\n' > "$TMPDIR_T/up/Group/Mod/c.txt"; git -C "$TMPDIR_T/up" add -A; git -C "$TMPDIR_T/up" commit -q -m three
  git -C "$TMPDIR_T/down" fetch -q
  run "$CS" --declared "down@main@$C2" "$TMPDIR_T/down/Group/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  source-of-truth"*"behind"*"1"* ]]
}

@test "CS-usage: no module root -> exit 2; a missing directory -> exit 3" {
  run "$CS"
  [ "$status" -eq 2 ]
  run "$CS" --declared unknown "$TMPDIR_T/nope"
  [ "$status" -eq 3 ]
}

@test "CS-malformed: a declared value that is not <path>@<branch>@<commit> -> exit 2" {
  _repo "$TMPDIR_T/r"
  run "$CS" --declared "r-main" "$MODROOT"
  [ "$status" -eq 2 ]
}

@test "CS-unreadable: a BUILD-STATE that exists and cannot be read -> exit 3 naming it, no row (never WARN undeclared)" {
  [ "$(id -u)" -ne 0 ] || skip "running as root: chmod 000 does not block reads"
  _repo "$TMPDIR_T/r"
  printf '<!-- build-state.v1 -->\nmodule: Mod\nsource_of_truth: r@main@%s\n<!-- /build-state.v1 -->\n' "$C2" > "$TMPDIR_T/BUILD-STATE.md"
  chmod 000 "$TMPDIR_T/BUILD-STATE.md"
  run "$CS" --build-state "$TMPDIR_T/BUILD-STATE.md" --module Mod "$MODROOT"
  [ "$status" -eq 3 ]
  [[ "$output" == *"check-client-source: cannot read $TMPDIR_T/BUILD-STATE.md"* ]]
  [[ "$output" != *"source-of-truth"* ]]
}

@test "CS-crlf: a BUILD-STATE with CRLF line endings declares what it declares (never WARN undeclared)" {
  _repo "$TMPDIR_T/r"
  printf '<!-- build-state.v1 -->\r\nmodule: Mod\r\nsource_of_truth: r@main@%s\r\n<!-- /build-state.v1 -->\r\n' "$C2" > "$TMPDIR_T/BUILD-STATE.md"
  run "$CS" --build-state "$TMPDIR_T/BUILD-STATE.md" --module Mod "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  source-of-truth"*"at the declared commit $C2"* ]]
  [[ "$output" != *"undeclared"* ]]
}

@test "CS-empty-path: --build-state with an empty path -> usage, exit 2, no row (never WARN undeclared)" {
  _repo "$TMPDIR_T/r"
  run "$CS" --build-state "" --module Mod "$MODROOT"
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: check-client-source.sh"* ]]
  [[ "$output" != *"source-of-truth"* ]]
}

@test "CS-bom: a BUILD-STATE saved with a byte-order mark, CR-only endings or blanks after the value declares the same" {
  # Mutation: CS-bom -- reading the mark as part of the first line never opens the envelope (WARN undeclared, exit 0)
  _repo "$TMPDIR_T/r"
  printf '\357\273\277<!-- build-state.v1 -->\r\nmodule: Mod\r\nsource_of_truth: r@main@%s\r\n<!-- /build-state.v1 -->\r\n' "$C2" > "$TMPDIR_T/bom.md"
  printf '<!-- build-state.v1 -->\rmodule: Mod\rsource_of_truth: r@main@%s\r<!-- /build-state.v1 -->\r' "$C2" > "$TMPDIR_T/cr.md"
  printf '<!-- build-state.v1 -->\nmodule: Mod \nsource_of_truth: r@main@%s  \n<!-- /build-state.v1 -->\n' "$C2" > "$TMPDIR_T/blanks.md"
  for f in bom cr blanks; do
    run "$CS" --build-state "$TMPDIR_T/$f.md" --module Mod "$MODROOT"
    [ "$status" -eq 0 ]
    [[ "$output" == *"PASS  source-of-truth"*"at the declared commit $C2"* ]]
  done
}

@test "CS-utf16: a UTF-16 BUILD-STATE with its byte-order mark declares what it declares; one without the mark is exit 3" {
  # Mutation: CS-utf16 -- reading UTF-16 as bytes names no module (WARN undeclared, exit 0)
  _repo "$TMPDIR_T/r"
  printf '<!-- build-state.v1 -->\r\nmodule: Mod\r\nsource_of_truth: r@main@%s\r\n<!-- /build-state.v1 -->\r\n' "$C2" > "$TMPDIR_T/u8.md"
  { printf '\377\376'; iconv -f UTF-8 -t UTF-16LE "$TMPDIR_T/u8.md"; } > "$TMPDIR_T/u16.md"
  run "$CS" --build-state "$TMPDIR_T/u16.md" --module Mod "$MODROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  source-of-truth"*"at the declared commit $C2"* ]]
  iconv -f UTF-8 -t UTF-16LE "$TMPDIR_T/u8.md" > "$TMPDIR_T/nomark.md"
  run "$CS" --build-state "$TMPDIR_T/nomark.md" --module Mod "$MODROOT"
  [ "$status" -eq 3 ]
  [ "$output" = "check-client-source: $TMPDIR_T/nomark.md holds NUL bytes (UTF-16 without a byte-order mark?): save it as UTF-8" ]
}

@test "CS-mid-bom: a byte-order mark in front of a key in the middle of the file is exit 3 naming the line (never WARN undeclared)" {
  # Mutation: CS-mid-bom -- reading a line a mark opens as no key reports "undeclared", exit 0
  _repo "$TMPDIR_T/r"
  printf 'notes\n<!-- build-state.v1 -->\n\357\273\277module: Mod\nsource_of_truth: r@main@%s\n<!-- /build-state.v1 -->\n' "$C2" > "$TMPDIR_T/mid.md"
  run "$CS" --build-state "$TMPDIR_T/mid.md" --module Mod "$MODROOT"
  [ "$status" -eq 3 ]
  [ "$output" = "check-client-source: $TMPDIR_T/mid.md:3: a byte-order mark opens this line (only the file's first line may carry one): remove it" ]
}
