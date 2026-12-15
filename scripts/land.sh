#!/usr/bin/env bash
# land.sh — push a branch with a timeout that fits the pre-push gate, and read the remote when it runs out (#1496).
#
# Usage: scripts/land.sh <remote> <branch> [--timeout <seconds>]     (default 300, or $PUSH_TIMEOUT)
#
# The kit's pre-push gate takes about two minutes on the host that measured it (its stages print their seconds, then a
# total; a first push in a worktree also builds go/bin/pre-push), so a wrapper gives `git push` at least 5 minutes and
# never pipes it (a pipe hides its exit status). A push killed by a shorter timeout leaves the outcome unknown: was the ref
# pushed? This script bounds the push, and after a timeout reads `git ls-remote <remote> refs/heads/<branch>` and says
# whether the remote has the local sha, before anyone retries (CONTRIBUTING.md § 8).
# Exit: 0 pushed, or the remote has the local sha after a timeout (do not push again) · the push's own status when it
#       failed or the gate refused (no remote read) · 124 timed out and the remote does not have the local sha ·
#       2 usage · 3 no such local branch, or the remote could not be read after a timeout (the outcome is unknown).
set -u

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name land

usage() { usage_exit "usage: land.sh <remote> <branch> [--timeout <seconds>]"; }

[ $# -ge 2 ] || usage
remote="$1" branch="$2"
shift 2
limit="${PUSH_TIMEOUT:-300}"
if [ $# -gt 0 ]; then
  if [ "$1" != --timeout ] || [ $# -ne 2 ]; then usage; fi
  limit="$2"
fi
case "$limit" in '' | *[!0-9]*) usage ;; esac
[ "$limit" -gt 0 ] || usage

local_sha="$(git rev-parse --verify -q "refs/heads/$branch")" || die "$EXIT_PREREQ" "no local branch $branch"

rc=0
timeout "$limit" git push "$remote" "$branch" || rc=$?
[ "$rc" -eq 124 ] || exit "$rc"

echo "push timed out after ${limit}s; reading the remote before any retry:" >&2
remote_line="$(git ls-remote "$remote" "refs/heads/$branch")" || die "$EXIT_PREREQ" "cannot read $remote; the outcome is unknown"
remote_sha="${remote_line%%[[:space:]]*}"
echo "remote has: ${remote_sha:-nothing}" >&2
echo "local $local_sha" >&2
if [ "$remote_sha" = "$local_sha" ]; then
  echo "the push landed: do not push again" >&2
  exit 0
fi
echo "not pushed: raise --timeout (or PUSH_TIMEOUT) and run it again" >&2
exit 124
