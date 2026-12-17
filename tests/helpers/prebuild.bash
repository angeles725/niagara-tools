#!/usr/bin/env bash
# prebuild.bash — one prebuild helper for the Go binaries the bats suites exec (#1550). It replaces the
# `go_tool_bin "$ROOT/go" tool >/dev/null` loop each file ran in its own setup_file. Loaded with
# `load helpers/prebuild` from tests/*.bats.
#
#   go_tool_bin_once <go-dir> <tool> [tool...]   make <go-dir>/bin/<tool> current (go_tool_bin), once per bats run
#
# The name keeps `go_tool_bin`: go/internal/batshome requires a suite that changes HOME to call it in its setup_file.
#
# The first file of a run to ask for a tool builds it; any other file of the run, also one that runs at the same
# moment under `bats -j`, waits for that build (bounded at 10 minutes) instead of starting its own, and files that
# come later skip it. Exactly one caller builds at a time: the lock is a directory plus an owner marker created
# exclusively inside it, and only the caller that created the marker removes the lock.
# The record is under $BATS_RUN_TMPDIR, so it lives for one `bats` invocation and never between runs: a source
# edited since the last run is rebuilt, and with no $BATS_RUN_TMPDIR every call builds.
# A build that fails is exit 3 with go_tool_bin's own message and leaves no record: the next caller tries again,
# so a missing or broken tool fails the suite instead of skipping it.
# Exit: 0 every tool current · 2 usage · 3 no go-tool.sh in <go-dir>, or go_tool_bin failed

# shellcheck source=/dev/null  # the sibling helper, resolved at runtime
. "$(dirname "${BASH_SOURCE[0]}")/wait.bash"

# _prebuild_settled <key> — the builder of <key> is done (record written) or gone (lock removed, no record).
_prebuild_settled() { [ -e "$1.done" ] || [ ! -d "$1.lock" ]; }

# _prebuild_claim <key> — create $key.lock/owner exclusively (noclobber: fails if it exists or the lock is gone).
# A successful mkdir alone does not make a caller the owner: hosted CI showed two callers whose mkdir of one lock
# both returned 0 (#1550). The marker decides, so a caller that did not create it never builds or removes the lock.
_prebuild_claim() { ( set -C; printf '%s\n' "$BASHPID" >"$1.lock/owner" ) 2>/dev/null; }

# _prebuild_release <key> — the owner removes the lock in one step: it renames the still-marked directory away, so
# no other caller can claim it between the marker's removal and the rmdir, then deletes the renamed copy.
_prebuild_release() {
  local gone
  gone="$(mktemp -d "$1.free.XXXXXX")" && mv "$1.lock" "$gone/lock" && rm -f "$gone/lock/owner" &&
    rmdir "$gone/lock" "$gone"
}

# _prebuild_one <go-dir> <tool>
# Protocol: the record ($key.done) is written BEFORE the lock ($key.lock, a directory made by mkdir and owned through
# _prebuild_claim) is removed, and only the caller that claimed it removes it. A caller that takes the lock looks for the record
# again: it may have passed its first look just before the previous builder finished, and must not build twice.
# A caller that finds the lock held waits, then starts over: it finds the record, or (the builder failed and left
# none) takes the lock itself, so builds never overlap and a failure is reported by the caller that hit it.
_prebuild_one() {
  local dir="$1" tool="$2" key rc=0
  if [ -z "${BATS_RUN_TMPDIR:-}" ]; then
    go_tool_bin "$dir" "$tool" >/dev/null
    return
  fi
  mkdir -p "$BATS_RUN_TMPDIR/prebuild"
  key="$BATS_RUN_TMPDIR/prebuild/$(printf '%s' "$dir/$tool" | cksum | cut -d' ' -f1)"
  while :; do
    if [ -e "$key.done" ]; then return 0; fi
    if mkdir "$key.lock" 2>/dev/null && _prebuild_claim "$key"; then
      if [ ! -e "$key.done" ]; then
        go_tool_bin "$dir" "$tool" >/dev/null || rc=$?
        if [ "$rc" -eq 0 ]; then : >"$key.done"; fi
      fi
      _prebuild_release "$key"
      return "$rc"
    fi
    # a builder that never settles (killed): build here, without touching its lock
    wait_for 600 _prebuild_settled "$key" || { go_tool_bin "$dir" "$tool" >/dev/null; return; }
  done
}

go_tool_bin_once() {
  if [ $# -lt 2 ]; then
    printf 'go_tool_bin_once: usage: go_tool_bin_once <go-dir> <tool> [tool...]\n' >&2
    return 2
  fi
  local dir="$1" tool
  shift
  if [ ! -f "$dir/go-tool.sh" ]; then
    printf 'go_tool_bin_once: no go-tool.sh in %s\n' "$dir" >&2
    return 3
  fi
  # shellcheck source=/dev/null  # go/ helper, resolved at runtime
  . "$dir/go-tool.sh"
  for tool in "$@"; do _prebuild_one "$dir" "$tool" || return $?; done
}
