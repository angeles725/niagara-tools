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
#   replayed commit; now mtime only decides whether hashing is worth it: when all sources are strictly older than
#   the stamp the answer is "current" after a timestamp lookup and a single source walk, and a hash that
#   matches rewrites the stamp so the next call is that cheap again. The stamp is written with the mtime of the moment
#   the hash was taken, so a source edited during the build is newer than it and rebuilds on the next call.
#   A binary with no stamp (built before stamps, or copied into a fixture) is current while no source is newer than the
#   binary itself, the old rule; the next rebuild stamps it. Without a sha256 tool the old mtime rule is all there is.
#   SHARED BINARY CACHE (#1542). The binary is built once per source hash, into
#   ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/bin/<srchash>/<tool> (go_tool_cache_root), and <go-dir>/bin/<tool> is a
#   symlink to it: worktrees on the same source share one binary instead of holding ~75 MB each (55 worktrees held 4
#   GB). A cache hit needs no toolchain and no build, and marks the entry used now (the mtime of its directory), which
#   scripts/gocache-trim.sh ages by. An entry the trim removed leaves a dangling link: the next call rebuilds. No cache
#   root (no XDG_CACHE_HOME and no HOME), a directory that cannot be created or no sha256 tool: the binary is built into
#   <go-dir>/bin itself, as before. A source edited while the build ran is exit 3 (the entry is not kept: it would hold
#   a binary no hash describes); run again.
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

# go_tool_cache_root — print the directory that holds the shared binaries (nothing when there is no cache root).
go_tool_cache_root() {
  local base="${XDG_CACHE_HOME:-}"
  [ -n "$base" ] || { [ -n "${HOME:-}" ] && base="$HOME/.cache"; }
  [ -z "$base" ] || printf '%s\n' "$base/niagara-tools/bin"
}

# _go_tool_build <go-dir> <tool> <out> — go build ./cmd/<tool> into <out> through a private name, then rename: concurrent
# callers never exec a half-written binary. -buildvcs=false: no VCS stamping, so a test's fake `git` on PATH cannot fail it.
_go_tool_build() {
  local tmp="$3.tmp.$$"
  if ! (mkdir -p "${3%/*}" && cd "$1" && go build -buildvcs=false -o "$tmp" "./cmd/$2") >&2; then
    rm -f "$tmp"; printf '%s: go build failed in %s\n' "$2" "$1" >&2; return 3
  fi
  mv -f "$tmp" "$3"
}

# _go_tool_fill <go-dir> <tool> <hash> <target> — recheck a cold miss after a possible wait. A winner's
# entry is safe to link only if our worktree still has the sources we hashed before waiting.
_go_tool_fill() {
  local go_dir="$1" tool="$2" hash="$3" target="$4" bin="$1/bin/$2" built=""
  if [ ! -x "$target" ]; then
    command -v go >/dev/null 2>&1 || { printf '%s: go is not on PATH; it is needed to build %s\n' "$tool" "$bin" >&2; return 3; }
    [ -z "${GO_TOOL_ANNOUNCE_FD:-}" ] || printf '%s: rebuilding %s…\n' "$tool" "$bin" >&"$GO_TOOL_ANNOUNCE_FD"
    # Sibling subshells share $$ but may build independently if locking fails.
    built="$target.new.${BASHPID:-$$}"
    _go_tool_build "$go_dir" "$tool" "$built" || return 3
  fi
  # Mutation: GC10/GC12 -- neither a build nor a wait may publish stale sources.
  # Mutation: GC10b -- remove only our own private file, never another worktree's entry.
  if [ "$(go_tool_srchash "$go_dir")" != "$hash" ]; then
    [ -z "$built" ] || rm -f "$built"
    printf '%s: a source of %s changed during the build; run it again\n' "$tool" "$go_dir" >&2; return 3
  fi
  [ -z "$built" ] || mv -f "$built" "$target" || { rm -f "$built"; return 3; }
}

# A subshell owns the descriptor only until publication. Close it for the entire fill so even
# long-lived children of go cannot pin it. Leave the lock inode for other waiters and cache trim.
_go_tool_miss() (
  local lockfd
  # In POSIX mode a failed redirection on bare exec exits the shell. `command` lets us fall back.
  if (( BASH_VERSINFO[0] > 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] >= 1) )) &&
     command -v flock >/dev/null 2>&1 && { command exec {lockfd}>>"${4%/*}/.$2.lock"; } 2>/dev/null; then
    # Contention timeout or unsupported flock: the original atomic build is still safe.
    flock -w 30 "$lockfd" >/dev/null 2>&1 || :
    _go_tool_fill "$@" {lockfd}>&-
  else
    _go_tool_fill "$@"
  fi
)

# _go_tool_publish <go-dir> <tool> <hash> — make <go-dir>/bin/<tool> the binary of the current sources: a link to the
# shared entry (built first when no worktree has), or, with no cache, a binary built in place. Exit 3 on failure.
_go_tool_publish() {
  local go_dir="$1" tool="$2" hash="$3" bin="$1/bin/$2" croot="" target
  [ -z "$hash" ] || croot="$(go_tool_cache_root)"
  if [ -n "$croot" ] && mkdir -p "$croot/$hash" 2>/dev/null; then
    target="$croot/$hash/$tool"
    if [ ! -x "$target" ]; then
      _go_tool_miss "$go_dir" "$tool" "$hash" "$target" || return 3
    fi
    touch "$croot/$hash" 2>/dev/null
    if ! { mkdir -p "$go_dir/bin" && ln -s "$target" "$bin.tmp.$$" && mv -f "$bin.tmp.$$" "$bin"; }; then
      rm -f "$bin.tmp.$$"; printf '%s: cannot link %s to %s\n' "$tool" "$bin" "$target" >&2; return 3
    fi
    return 0
  fi
  command -v go >/dev/null 2>&1 || { printf '%s: go is not on PATH; it is needed to build %s\n' "$tool" "$bin" >&2; return 3; }
  [ -z "${GO_TOOL_ANNOUNCE_FD:-}" ] || printf '%s: rebuilding %s…\n' "$tool" "$bin" >&"$GO_TOOL_ANNOUNCE_FD"
  _go_tool_build "$go_dir" "$tool" "$bin"
}

# find's -newer is strict. An edit in the same filesystem tick as a stamp must also
# trigger a hash check (GT20). Use the instant one nanosecond before the stamp.
# Without GNU find's fractional timestamps, take the conservative hash path.
_go_tool_cutoff() {
  local time seconds nanos
  time="$(LC_ALL=C find -H "$1" -printf '%T@' 2>/dev/null)" || return 1
  [[ $time =~ ^([0-9]+)\.([0-9]{9})[0-9]*$ ]] || return 1
  seconds=${BASH_REMATCH[1]} nanos=$((10#${BASH_REMATCH[2]}))
  if (( nanos == 0 )); then
    (( seconds > 0 )) || return 1
    seconds=$((seconds - 1)); nanos=1000000000
  fi
  printf '@%s.%09d' "$seconds" "$((nanos - 1))"
}

go_tool_bin() {
  local go_dir="$1" tool="$2" bin="$1/bin/$2" stamp="$1/bin/.$2.srchash" cutoff newer="" hash="" stored="" stampnew="" rc
  local -a changed=(-newer "$bin") # Keep the legacy check for unstamped binaries.
  if [ -x "$bin" ]; then
    if [ -f "$stamp" ]; then
      if cutoff="$(_go_tool_cutoff "$stamp")"; then
        changed=(-newermt "$cutoff")
      else
        changed=(-name '*') # No precise cutoff: any source warrants hashing.
      fi
    fi
    # Fail closed: a find error (an unreadable source dir) must never pass as "nothing newer".
    # Mutation: GT9 -- piping this find into `head` (or `2>/dev/null || true`) hides its exit status and reuses a stale binary.
    newer="$(find -H "$go_dir" \( -path "$go_dir/bin" -o -name testdata \) -prune -o ! -type d ! -name '*_test.go' "${changed[@]}" -print -quit)" \
      || { printf '%s: cannot check whether %s is current (find failed under %s)\n' "$tool" "$bin" "$go_dir" >&2; return 3; }
    [ -n "$newer" ] || { printf '%s\n' "$bin"; return 0; }
  fi
  [ -f "$go_dir/go.mod" ] || { printf '%s: no Go module at %s\n' "$tool" "$go_dir" >&2; return 3; }
  hash="$(go_tool_srchash "$go_dir")"; rc=$?
  [ "$rc" -ne 1 ] || { printf '%s: cannot check whether %s is current (find failed under %s)\n' "$tool" "$bin" "$go_dir" >&2; return 3; }
  [ "$rc" -eq 0 ] || hash=""
  if [ -n "$hash" ] && [ -x "$bin" ]; then
    # Mutation: GT15 -- skipping this comparison rebuilds after every touch, as the mtime-only check did.
    IFS= read -r stored 2>/dev/null < "$stamp" || stored=""
    if [ "$stored" = "$hash" ]; then printf '%s\n' "$hash" > "$stamp" 2>/dev/null; printf '%s\n' "$bin"; return 0; fi
  fi
  # The new stamp is written BEFORE the work (its mtime is the moment of the hash) and renamed after it, so a source
  # edited during a build is newer than the stamp and the next call looks again.
  if [ -n "$hash" ] && mkdir -p "$go_dir/bin" 2>/dev/null && printf '%s\n' "$hash" > "$stamp.tmp.$$" 2>/dev/null; then stampnew="$stamp.tmp.$$"; fi
  _go_tool_publish "$go_dir" "$tool" "$hash" || { rc=$?; [ -z "$stampnew" ] || rm -f "$stampnew"; return "$rc"; }
  if [ -n "$stampnew" ]; then mv -f "$stampnew" "$stamp"; else rm -f "$stamp"; fi
  printf '%s\n' "$bin"
}
