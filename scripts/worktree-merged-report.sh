#!/usr/bin/env bash
# worktree-merged-report.sh — list the worktrees of this clone whose branch is already merged into origin/main, with
# their size, so they can be removed (#1542). REPORT ONLY: nothing is deleted, unlinked or pruned, by this script or by
# anything that calls it. On the maintainer host 168 merged branches and 55 worktrees held ~4 GB of go/bin alone.
#
# A worktree is listed when its branch tip is an ancestor of the base (a merge or a fast-forward), or when every commit
# of it already is in the base by patch (`git cherry`: a rebase-merge or a cherry-pick). A squash merge is not found:
# its commit has another patch. Never listed: the main worktree, the worktree this script lives in, a detached or bare
# one, a branch still at the base tip, and a branch that never got a commit of its own (its reflog holds only the
# creation: a worktree cut from an older base is an ancestor of the base too, and is not merged work). A worktree with
# uncommitted changes is listed and marked, because removing it would lose them.
#
# Usage: worktree-merged-report.sh [--base REF] [--cache]
#   --base REF  what "merged" means (default origin/main)
#   --cache     print nothing; write the report to <cache>/niagara-tools/worktrees-merged.txt, whose first line
#               scripts/ci-local.sh prints (scripts/gocache-trim.sh --if-due refreshes it once a day)
# Exit: 0 done · 2 bad usage · 3 not in a git clone, or no such base ref.
set -u

src="${BASH_SOURCE[0]}"; [ ! -L "$src" ] || src="$(readlink -f "$src")"
sdir="$(cd "$(dirname "$src")" && pwd)"
clone="$(git -C "${sdir%/*}" rev-parse --show-toplevel 2>/dev/null)" \
  || { printf 'worktree-merged-report: %s is not inside a git clone\n' "$sdir" >&2; exit 3; }
# shellcheck source=SCRIPTDIR/../go/go-tool.sh
# shellcheck disable=SC1091  # go/ helper, resolved at runtime
. "$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)/../go/go-tool.sh" || exit 3

base=origin/main cache=0
while [ $# -gt 0 ]; do
  case "$1" in
    --base) [ -n "${2:-}" ] || { printf 'usage: worktree-merged-report.sh [--base REF] [--cache]\n' >&2; exit 2; }; base="$2"; shift 2 ;;
    --cache) cache=1; shift ;;
    *) printf 'usage: worktree-merged-report.sh [--base REF] [--cache]\n' >&2; exit 2 ;;
  esac
done
basetip="$(git -C "$clone" rev-parse --verify --quiet "$base^{commit}")" \
  || { printf 'worktree-merged-report: no %s in %s\n' "$base" "$clone" >&2; exit 3; }

rows="" n=0 total=0 first=1 path="" branch="" bare=0
# own_work <ref> — the branch got a commit, a cherry-pick, a rebase or a real merge of its own; an empty reflog (expired)
# counts as yes, since old merged branches are what the report is for.
own_work() {
  local log
  log="$(git -C "$clone" reflog show --format=%gs "$1" 2>/dev/null)"
  [ -z "$log" ] || grep -Eq '^(commit|cherry-pick|rebase|revert|merge .*: Merge made)' <<<"$log"
}
# one record per worktree, blank-line separated; the first record is the main worktree
flush() {
  local tip kb dirty="" merged=0
  if [ -n "$path" ] && [ "$first" = 0 ] && [ "$bare" = 0 ] && [ -n "$branch" ] && [ "$path" != "$clone" ]; then
    tip="$(git -C "$clone" rev-parse --verify --quiet "$branch^{commit}")" || tip=""
    if [ -n "$tip" ] && [ "$tip" != "$basetip" ] && own_work "$branch"; then
      if git -C "$clone" merge-base --is-ancestor "$tip" "$basetip" 2>/dev/null; then merged=1
      elif ! git -C "$clone" cherry "$base" "$tip" 2>/dev/null | grep -q '^+'; then merged=1; fi
    fi
    if [ "$merged" = 1 ]; then
      kb="$(du -sk "$path" 2>/dev/null | cut -f1)"; kb="${kb:-0}"
      [ -z "$(git -C "$path" status --porcelain 2>/dev/null | head -n 1)" ] || dirty="  (uncommitted changes)"
      rows="$rows$kb"$'\t'"${branch#refs/heads/}"$'\t'"$path$dirty"$'\n'; n=$((n + 1)); total=$((total + kb))
    fi
  fi
  [ -z "$path" ] || first=0
  path="" branch="" bare=0
}
while IFS= read -r line; do
  case "$line" in
    "worktree "*) path="${line#worktree }" ;;
    "branch "*) branch="${line#branch }" ;;
    bare) bare=1 ;;
    "") flush ;;
  esac
done < <(git -C "$clone" worktree list --porcelain; printf '\n')

human() { awk -v k="$1" 'BEGIN { if (k >= 1e6) printf "%.1f GB", k / 1e6; else if (k >= 1e3) printf "%.1f MB", k / 1e3; else printf "%d KB", k }'; }
if [ "$n" -eq 0 ]; then report="worktree-merged: no worktree is merged into $base"
else
  report="worktree-merged: $n worktrees already merged into $base hold $(human "$total") (report only; remove with: git worktree remove <path>)"
  while IFS=$'\t' read -r kb name where; do
    [ -n "$kb" ] || continue
    report="$report"$'\n'"  $(human "$kb")  $name  $where"
  done < <(printf '%s' "$rows" | sort -rn)
fi

if [ "$cache" = 1 ]; then
  croot="$(go_tool_cache_root)"
  [ -n "$croot" ] && mkdir -p "${croot%/bin}" 2>/dev/null && printf '%s\n' "$report" > "${croot%/bin}/worktrees-merged.txt"
  exit 0
fi
printf '%s\n' "$report"
