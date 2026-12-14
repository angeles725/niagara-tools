# shellcheck shell=bash
# go-tool.sh — build-on-demand for the thin shell wrappers over go/cmd/<tool> (CONTRIBUTING.md § 2.2).
# Sourced, never run: toolbelt/gen-retro-index.sh, toolbelt/gen-build-state.sh and scripts/ci-local.sh
# (ci-steps) share it.
# It lives in go/ beside the module it builds, so a fixture that symlinks the repository go/ next to a
# copied wrapper (tests/build-retro-sync.bats _fixture_top) still finds it. [ev: retro go-ci-steps]
#
# go_tool_bin <go-dir> <tool> — make <go-dir>/bin/<tool> current and print its path on stdout.
#   A source is every file under <go-dir> except bin/, testdata/ directories and *_test.go, which `go build` never
#   compiles. Non-.go files count, so an edited //go:embed asset (registry.json, usage.txt, a template) rebuilds
#   too; tests/go-tool.bats GT14 fails if a non-test file ever embeds from testdata/. The first call after a source
#   change pays one `go build` (seconds, cached after); that is the price of never running stale logic.
#   STALENESS IS CONTENT, NOT MTIME (#1541). bin/.<tool>.srchash, next to the binary, holds the sha256 of the sources
#   the binary was built from. The binary is rebuilt when it is missing or that hash differs from the sources now. A
#   rebase or a checkout rewrites files with new mtimes and the same content, and used to rebuild the binary for every
#   replayed commit; now mtime only decides whether hashing is worth it: when no source is newer than the stamp the
#   answer is "current" after one `find` (~10 ms here; the hash of all ~1900 sources costs ~50 ms), and a hash that
#   matches rewrites the stamp so the next call is that cheap again. The stamp is written with the mtime of the moment
#   the hash was taken, so a source edited during the build is newer than it and rebuilds on the next call.
#   A binary with no stamp (built before stamps, or copied into a fixture) is current while no source is newer than the
#   binary itself, the old rule; the next rebuild stamps it. Without a sha256 tool the old mtime rule is all there is.
#   Returns 3 with a `<tool>: ...` message when <go-dir> has no go.mod, `go` is not on PATH, the
#   staleness check cannot read <go-dir> or the build fails; the old binary is then left in place and
#   no temporary file remains.
#   With GO_TOOL_ANNOUNCE_FD=<n> set, a rebuild first prints "<tool>: rebuilding <bin>…" to fd <n>: a
#   caller that captures stderr (the .githooks) still shows that a build is happening.
#   [ev: retro r10-go-tool-walk-scope, issue #1541]

# go_tool_srchash <go-dir> — print the sha256 of every source under <go-dir> (relative path and content, in C order),
#   so the same tree hashes the same wherever it is checked out; a symlinked directory is followed (a fixture's go/
#   may link cmd/ and internal/ to another checkout), a file that cannot be read is exit 2. Exit 1 when <go-dir> cannot be read (fail closed, as
#   the find in go_tool_bin: GT9), 2 when no sha256 tool, sort, tr or xargs is on PATH.
go_tool_srchash() {
  local go_dir="$1" files out
  local -a shacmd
  if command -v sha256sum >/dev/null 2>&1; then shacmd=(sha256sum)
  elif command -v shasum >/dev/null 2>&1; then shacmd=(shasum -a 256)
  else return 2; fi
  command -v sort >/dev/null 2>&1 && command -v tr >/dev/null 2>&1 && command -v xargs >/dev/null 2>&1 || return 2
  files="$(cd "$go_dir" && find -L . \( -path ./bin -o -name testdata \) -prune -o ! -type d ! -name '*_test.go' -print)" || return 1
  out="$(cd "$go_dir" && set -o pipefail && printf '%s\n' "$files" | LC_ALL=C sort | tr '\n' '\0' \
    | xargs -0 "${shacmd[@]}" 2>/dev/null | "${shacmd[@]}")" || return 2
  printf '%s\n' "${out%% *}"
}

go_tool_bin() {
  local go_dir="$1" tool="$2" bin="$1/bin/$2" stamp="$1/bin/.$2.srchash" tmp ref newer="" hash="" stored="" rc
  if [ -x "$bin" ]; then
    ref="$stamp"; [ -f "$stamp" ] || ref="$bin"
    # Fail closed: a find error (an unreadable source dir) must never pass as "nothing newer".
    # Mutation: GT9 -- piping this find into `head` (or `2>/dev/null || true`) hides its exit status and reuses a stale binary.
    newer="$(find -H "$go_dir" \( -path "$go_dir/bin" -o -name testdata \) -prune -o ! -type d ! -name '*_test.go' -newer "$ref" -print -quit)" \
      || { printf '%s: cannot check whether %s is current (find failed under %s)\n' "$tool" "$bin" "$go_dir" >&2; return 3; }
    [ -n "$newer" ] || { printf '%s\n' "$bin"; return 0; }
  fi
  [ -f "$go_dir/go.mod" ] || { printf '%s: no Go module at %s\n' "$tool" "$go_dir" >&2; return 3; }
  hash="$(go_tool_srchash "$go_dir")"; rc=$?
  [ "$rc" -ne 1 ] || { printf '%s: cannot check whether %s is current (find failed under %s)\n' "$tool" "$bin" "$go_dir" >&2; return 3; }
  [ "$rc" -eq 0 ] || hash=""
  if [ -n "$hash" ] && [ -x "$bin" ]; then
    # Mutation: GT15 -- skipping this comparison rebuilds after every touch, as the mtime-only check did.
    IFS= read -r stored < "$stamp" 2>/dev/null || stored=""
    if [ "$stored" = "$hash" ]; then printf '%s\n' "$hash" > "$stamp" 2>/dev/null; printf '%s\n' "$bin"; return 0; fi
  fi
  command -v go >/dev/null 2>&1 || { printf '%s: go is not on PATH; it is needed to build %s\n' "$tool" "$bin" >&2; return 3; }
  [ -z "${GO_TOOL_ANNOUNCE_FD:-}" ] || printf '%s: rebuilding %s…\n' "$tool" "$bin" >&"$GO_TOOL_ANNOUNCE_FD"
  # Build to a private name, then rename: concurrent callers never exec a half-written binary. The new stamp is
  # written BEFORE the build (its mtime is the moment of the hash) and renamed after it.
  # -buildvcs=false: no VCS stamping, so a test's fake `git` on PATH cannot fail the rebuild.
  tmp="$bin.tmp.$$"
  if ! (mkdir -p "$go_dir/bin" && { [ -z "$hash" ] || printf '%s\n' "$hash" > "$stamp.tmp.$$"; } \
      && cd "$go_dir" && go build -buildvcs=false -o "$tmp" "./cmd/$tool") >&2; then
    rm -f "$tmp" "$stamp.tmp.$$"; printf '%s: go build failed in %s\n' "$tool" "$go_dir" >&2; return 3
  fi
  mv -f "$tmp" "$bin"
  if [ -n "$hash" ]; then mv -f "$stamp.tmp.$$" "$stamp"; else rm -f "$stamp"; fi
  printf '%s\n' "$bin"
}
