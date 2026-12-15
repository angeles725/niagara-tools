#!/usr/bin/env bats
# go-tool-cache.bats — the shared binary cache of go/go-tool.sh `go_tool_bin` (#1542): a binary is built once per
# source hash into ${XDG_CACHE_HOME:-~/.cache}/niagara-tools/bin/<srchash>/<tool>, and every worktree's go/bin/<tool>
# is a symlink to it. 55 worktrees used to hold ~4 GB of go/bin, one binary per worktree.
#
# XDG_CACHE_HOME is the test's own temp directory: nothing here reads or writes the real ~/.cache.
# git is REAL: a throwaway repository and a second worktree of it on the same commit.
bats_require_minimum_version 1.5.0

setup_file() {
  # Go's own build cache lives under XDG_CACHE_HOME too: keep the host's, setup() points XDG_CACHE_HOME elsewhere.
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  export XDG_CACHE_HOME="$BATS_TEST_TMPDIR/xdg"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  CB="$XDG_CACHE_HOME/niagara-tools/bin"
  A="$BATS_TEST_TMPDIR/a"
  mkdir -p "$A/go/cmd/hello" "$BATS_TEST_TMPDIR/nogo"
  cp "$ROOT/go/go-tool.sh" "$A/go/"
  printf 'module example.com/t\n\ngo 1.21\n' > "$A/go/go.mod"
  _src v1
  printf 'go/bin/\n' > "$A/.gitignore"
  g "$A" init -q -b main
  g "$A" add -A
  g "$A" commit -qm base
  g "$A" worktree add -q "$BATS_TEST_TMPDIR/b" -b other
  B="$BATS_TEST_TMPDIR/b"
  local t
  for t in bash find head mkdir mv rm sha256sum sort tr xargs ln touch; do ln -s "$(command -v "$t")" "$BATS_TEST_TMPDIR/nogo/$t"; done
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }
_src() { printf 'package main\n\nimport "fmt"\n\nfunc main() { fmt.Println("%s") }\n' "$1" > "${2:-$A}/go/cmd/hello/main.go"; }
# _bin <worktree> [PATH] — go_tool_bin for that worktree's go/, announcing builds on fd 2 (stderr is in $output).
# shellcheck disable=SC2016  # $1/$2 expand in the inner bash
_bin() { run env PATH="${2:-$PATH}" GO_TOOL_ANNOUNCE_FD=2 bash -c '. "$1" && go_tool_bin "$2" hello' _ "$1/go/go-tool.sh" "$1/go"; }
_hash() { cat "$1/go/bin/.hello.srchash"; }

@test "GC1: a build lands in <cache>/niagara-tools/bin/<srchash>/<tool> and go/bin/<tool> is a symlink to it" {
  # Mutation: GC1 -- building straight into go/bin keeps one binary per worktree.
  _bin "$A"
  [ "$status" -eq 0 ]
  [[ "$output" == *"hello: rebuilding $A/go/bin/hello"* ]]
  [[ "$output" == *"$A/go/bin/hello" ]]
  local h; h="$(_hash "$A")"
  [[ "$h" =~ ^[0-9a-f]{64}$ ]]
  [ -x "$CB/$h/hello" ]
  [ "$(readlink "$A/go/bin/hello")" = "$CB/$h/hello" ]
  [ "$("$A/go/bin/hello")" = v1 ]
  run find "$CB" "$A/go/bin" -name '*.tmp.*'
  [ -z "$output" ]
}

@test "GC2: two worktrees on the same commit share one binary, built once, and the second needs no toolchain" {
  # Mutation: GC2 -- a cache keyed by path (or no cache hit before the go check) builds twice, or exits 3 without go.
  _bin "$A"
  [ "$status" -eq 0 ]
  _bin "$B" "$BATS_TEST_TMPDIR/nogo"
  [ "$status" -eq 0 ]
  [ "$output" = "$B/go/bin/hello" ]                          # no `rebuilding`, no go needed
  [ "$(readlink -f "$A/go/bin/hello")" = "$(readlink -f "$B/go/bin/hello")" ]
  [ "$(find "$CB" -type f -name hello | wc -l)" -eq 1 ]
  [ "$("$B/go/bin/hello")" = v1 ]
}

@test "GC3: a source change builds another entry and leaves the first for the worktree that still uses it" {
  _bin "$A"
  _src v2 "$B"
  _bin "$B"
  [ "$status" -eq 0 ]
  [[ "$output" == *"rebuilding"* ]]
  [ "$(_hash "$A")" != "$(_hash "$B")" ]
  [ "$("$A/go/bin/hello")" = v1 ]
  [ "$("$B/go/bin/hello")" = v2 ]
  [ "$(find "$CB" -type f -name hello | wc -l)" -eq 2 ]
}

@test "GC4: going back to a source already built relinks it without a build" {
  _bin "$A"
  local one; one="$(_hash "$A")"
  _src v2 "$A"
  _bin "$A"
  [ "$("$A/go/bin/hello")" = v2 ]
  _src v1 "$A"
  touch -d 'now + 1 minute' "$A/go/cmd/hello/main.go"
  _bin "$A" "$BATS_TEST_TMPDIR/nogo"
  [ "$status" -eq 0 ]
  [ "$(_hash "$A")" = "$one" ]
  [ "$("$A/go/bin/hello")" = v1 ]
}

@test "GC5: a cache hit marks the entry as used now, so the trim ages by use" {
  _bin "$A"
  local h; h="$(_hash "$A")"
  touch -d '2000-01-01' "$CB/$h"
  _bin "$B"
  [ "$status" -eq 0 ]
  [ -z "$(find "$CB/$h" -maxdepth 0 -mtime +1)" ]
}

@test "GC6: a cache entry that was trimmed is rebuilt on the next call, not left dangling" {
  _bin "$A"
  local h; h="$(_hash "$A")"
  rm -rf "${CB:?}/$h"
  [ ! -x "$A/go/bin/hello" ]
  _bin "$A"
  [ "$status" -eq 0 ]
  [[ "$output" == *"rebuilding"* ]]
  [ "$("$A/go/bin/hello")" = v1 ]
}

@test "GC7: a cache directory that cannot be created falls back to a binary in go/bin" {
  printf 'x\n' > "$BATS_TEST_TMPDIR/not-a-dir"
  XDG_CACHE_HOME="$BATS_TEST_TMPDIR/not-a-dir" _bin "$A"
  [ "$status" -eq 0 ]
  [ ! -L "$A/go/bin/hello" ]
  [ "$("$A/go/bin/hello")" = v1 ]
  [[ "$(_hash "$A")" =~ ^[0-9a-f]{64}$ ]]
}

@test "GC8: with no XDG_CACHE_HOME and no HOME there is no cache and the binary is built in go/bin" {
  # shellcheck disable=SC2016  # $1/$2 expand in the inner bash
  run env -u XDG_CACHE_HOME -u HOME GO_TOOL_ANNOUNCE_FD=2 bash -c '. "$1" && go_tool_bin "$2" hello' _ "$A/go/go-tool.sh" "$A/go"
  [ "$status" -eq 0 ]
  [ ! -L "$A/go/bin/hello" ]
  [ ! -e "$XDG_CACHE_HOME" ]
}

@test "GC9: go_tool_cache_root names <XDG_CACHE_HOME or ~/.cache>/niagara-tools/bin" {
  # shellcheck disable=SC2016  # $1 expands in the inner bash
  run bash -c '. "$1" && go_tool_cache_root' _ "$A/go/go-tool.sh"
  [ "$output" = "$CB" ]
  # shellcheck disable=SC2016
  run env -u XDG_CACHE_HOME HOME=/h bash -c '. "$1" && go_tool_cache_root' _ "$A/go/go-tool.sh"
  [ "$output" = "/h/.cache/niagara-tools/bin" ]
}

@test "GC10: a source edited while the build runs is exit 3 and leaves no entry for a hash that does not describe it" {
  # Mutation: GC10 -- keeping the entry shares a binary built from sources no hash describes.
  mkdir -p "$BATS_TEST_TMPDIR/shim"
  # shellcheck disable=SC2016  # the shim's own "$@", expanded when the shim runs
  printf '#!/usr/bin/env bash\necho "// edited during the build" >> "%s/go/cmd/hello/main.go"\nexec %s "$@"\n' "$A" "$(command -v go)" \
    > "$BATS_TEST_TMPDIR/shim/go"
  chmod +x "$BATS_TEST_TMPDIR/shim/go"
  _bin "$A" "$BATS_TEST_TMPDIR/shim:$PATH"
  [ "$status" -eq 3 ]
  [[ "$output" == *"hello: a source of $A/go changed during the build; run it again"* ]]
  [ -z "$(find "$CB" -type f -name hello)" ]
  [ ! -e "$A/go/bin/hello" ]
  run find "$A/go/bin" -name '*.tmp.*'
  [ -z "$output" ]
}

@test "GC10b: a stale build never deletes or replaces the entry another worktree published for the same hash (#1565 D8)" {
  # Mutation: GC10b -- building straight into the shared entry and rm -f on a hash mismatch dangles another worktree's link.
  # shellcheck disable=SC2016  # $1 expands in the inner bash
  H="$(bash -c '. "$1" && go_tool_srchash "$2"' _ "$A/go/go-tool.sh" "$A/go")"
  mkdir -p "$BATS_TEST_TMPDIR/shim"
  # The shim stands for the other worktree: it publishes its (valid) entry for hash H while this build runs, and the
  # source edit makes this build stale.
  # shellcheck disable=SC2016  # the shim's own "$@", expanded when the shim runs
  printf '#!/usr/bin/env bash\nmkdir -p "%s/%s"\nprintf other-worktree > "%s/%s/hello"\nchmod +x "%s/%s/hello"\n' \
    "$CB" "$H" "$CB" "$H" "$CB" "$H" > "$BATS_TEST_TMPDIR/shim/go"
  # shellcheck disable=SC2016
  printf 'echo "// edited during the build" >> "%s/go/cmd/hello/main.go"\nexec %s "$@"\n' "$A" "$(command -v go)" \
    >> "$BATS_TEST_TMPDIR/shim/go"
  chmod +x "$BATS_TEST_TMPDIR/shim/go"
  _bin "$A" "$BATS_TEST_TMPDIR/shim:$PATH"
  [ "$status" -eq 3 ]
  [[ "$output" == *"hello: a source of $A/go changed during the build; run it again"* ]]
  [ -x "$CB/$H/hello" ]
  [ "$(cat "$CB/$H/hello")" = "other-worktree" ]
  run find "$CB" -name '*.tmp.*' -o -name '*.new.*'
  [ -z "$output" ]
}
