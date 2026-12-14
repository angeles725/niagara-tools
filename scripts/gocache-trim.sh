#!/usr/bin/env bash
# gocache-trim.sh — keep the Go build cache and the shared kit binaries bounded, by age and by size, never wiped (#1542).
#
# Go never caps its build cache: it reached 91 GB and then 108 GB on the maintainer host, filled the disk, and the
# pre-push host budget refused pushes (exit 4) until the cache was emptied by hand, which forces a full rebuild. Wiping
# it all is the wrong cure; this deletes only what has not been used, oldest first, so the hot entries stay.
#
#   1. GOCACHE (default `go env GOCACHE`): every cache file (<GOCACHE>/<2 hex>/<name>; Go refreshes a used file's mtime)
#      not used for --days days (default 7) is removed; then, when the cache is still above --max-gb (default 15, decimal
#      GB), the oldest files go first until it is under the cap.
#   2. The shared binaries of go/go-tool.sh, ${XDG_CACHE_HOME:-~/.cache}/niagara-tools/bin/<srchash>/: a directory not
#      used for --days days is removed (go_tool_bin touches it on every link); a worktree that still wants it rebuilds.
#   3. With --if-due, after the trim, the report of worktrees already merged into origin/main is refreshed
#      (scripts/worktree-merged-report.sh --cache): report only, nothing is deleted.
#
# Usage: gocache-trim.sh [--days N] [--max-gb N] [--dry-run] [--if-due] [--quiet]
#   --dry-run  print what would go and change nothing (no stamp, no last-run note)
#   --if-due   do nothing, silently, unless the daily stamp <cache>/niagara-tools/gocache-trim.stamp is a day old (or
#              missing); the stamp is touched when the run starts, so two hooks never trim at once. .githooks/post-merge
#              runs `--if-due --quiet` detached after a pull, so a trim of a 100 GB cache never holds git up
#   --quiet    no stdout (the last-run note is still written)
# Environment: GOCACHE (the Go cache to trim; tests point it at a temp dir), XDG_CACHE_HOME (the niagara-tools cache),
# GOCACHE_TRIM_REPORT=0 (no refresh of the merged-worktree report: it measures every worktree, which a test must not).
# A real run writes one line to <cache>/niagara-tools/gocache-trim.last, which scripts/ci-local.sh prints.
# Needs GNU find (-printf). Exit: 0 done · 2 bad usage · 3 no GNU find, or a directory that cannot be read.
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime
. "$here/../go/go-tool.sh" || exit 3

days=7 maxgb=15 dry=0 due=0 quiet=0
usage() { printf 'usage: gocache-trim.sh [--days N] [--max-gb N] [--dry-run] [--if-due] [--quiet]\n' >&2; exit 2; }
while [ $# -gt 0 ]; do
  case "$1" in
    --days) [[ "${2:-}" =~ ^[1-9][0-9]*$ ]] || usage; days="$2"; shift 2 ;;
    --max-gb) [[ "${2:-}" =~ ^[0-9]+(\.[0-9]+)?$ ]] || usage; maxgb="$2"; shift 2 ;;
    --dry-run) dry=1; shift ;;
    --if-due) due=1; shift ;;
    --quiet) quiet=1; shift ;;
    *) usage ;;
  esac
done
find /dev/null -printf '' 2>/dev/null || { printf 'gocache-trim: needs GNU find (-printf)\n' >&2; exit 3; }

croot="$(go_tool_cache_root)"
nt="${croot%/bin}"                       # <cache>/niagara-tools
stamp="$nt/gocache-trim.stamp"
if [ "$due" = 1 ] && [ "$dry" = 0 ]; then
  [ -n "$croot" ] || exit 0
  if [ -f "$stamp" ] && [ -z "$(find "$stamp" -mmin +1440 -print 2>/dev/null)" ]; then exit 0; fi
  mkdir -p "$nt" 2>/dev/null && : > "$stamp" || exit 0
fi

gc="${GOCACHE:-}"
[ -n "$gc" ] || gc="$(cd / && GOTOOLCHAIN=local go env GOCACHE 2>/dev/null)" || gc=""
[ -n "$gc" ] || gc="${XDG_CACHE_HOME:-${HOME:-}/.cache}/go-build"

# out <line> — stdout, unless --quiet
out() { [ "$quiet" = 1 ] || printf '%s\n' "$1"; }
# human <bytes> — decimal units, as host-budget counts GB
human() { awk -v b="$1" 'BEGIN { if (b >= 1e9) printf "%.1f GB", b / 1e9; else if (b >= 1e6) printf "%.1f MB", b / 1e6; else printf "%d KB", b / 1e3 }'; }

now="$(date +%s)"
cutoff=$((now - days * 86400))
cap="$(awk -v g="$maxgb" 'BEGIN { printf "%d", g * 1e9 }')"
verb="removed"; [ "$dry" = 0 ] || verb="would remove"
an=0 ab=0 cn=0 cb=0 total=0 left=0

# 1. the Go build cache
if [ -n "$gc" ] && [ "$gc" != / ] && [ -d "$gc" ]; then
  list="$(mktemp)" || exit 3
  trap 'rm -f "$list"' EXIT
  # one line per cache file, oldest first; awk marks the files over the age (A) and, oldest first, those over the cap (C)
  stats="$(find "$gc" -mindepth 2 -maxdepth 2 -type f -printf '%T@ %s %p\n' 2>/dev/null | LC_ALL=C sort -n \
    | awk -v gc="$gc" -v cutoff="$cutoff" -v cap="$cap" -v out="$list" '
      { t = $1; s = $2; p = $0; sub(/^[^ ]+ [^ ]+ /, "", p)
        rel = substr(p, length(gc) + 2)
        if (rel !~ /^[0-9a-f][0-9a-f]\/[^\/]+$/) next
        n++; T[n] = t; S[n] = s; P[n] = p; total += s }
      END { left = total
        for (i = 1; i <= n; i++) {
          if (T[i] < cutoff) { print "A\t" P[i] > out; an++; ab += S[i]; left -= S[i] }
          else if (left > cap) { print "C\t" P[i] > out; cn++; cb += S[i]; left -= S[i] } }
        printf "%d %d %d %d %d %d\n", an, ab, cn, cb, total, left }')" || exit 3
  read -r an ab cn cb total left <<<"$stats"
  if [ "$dry" = 0 ] && [ -s "$list" ]; then
    cut -f2- "$list" | tr '\n' '\0' | xargs -0 rm -f --
  fi
  if [ $((an + cn)) -eq 0 ]; then
    out "gocache-trim: $gc: nothing to remove ($(human "$total"), cap $maxgb GB, $days days)"
  else
    out "gocache-trim: $gc: $verb $((an + cn)) files ($(human $((ab + cb)))): $an ($(human "$ab")) unused for $days days, $cn ($(human "$cb")) over the $maxgb GB cap; cache now $(human "$left")"
  fi
else
  out "gocache-trim: $gc: no Go build cache to trim"
fi

# 2. the shared binaries
bn=0 bb=0
if [ -n "$croot" ] && [ -d "$croot" ]; then
  while IFS= read -r -d '' d; do
    [[ "${d##*/}" =~ ^[0-9a-f]{64}$ ]] || continue          # only what go_tool_bin made: <sha256>
    sz="$(du -sb "$d" 2>/dev/null | cut -f1)"; bb=$((bb + ${sz:-0})); bn=$((bn + 1))
    [ "$dry" = 1 ] || rm -rf -- "$d"
  done < <(find "$croot" -mindepth 1 -maxdepth 1 -type d -mmin +"$((days * 1440))" -print0 2>/dev/null)
  if [ "$bn" -eq 0 ]; then out "gocache-trim: $croot: no binary entry unused for $days days"
  else out "gocache-trim: $croot: $verb $bn binary entries ($(human "$bb")) unused for $days days"; fi
fi

freed=$((ab + cb + bb))
if [ "$dry" = 0 ] && [ -n "$croot" ] && mkdir -p "$nt" 2>/dev/null; then
  printf '%s freed %s (%d go-build files, %d binary entries); go-build cache now %s\n' \
    "$(date +%F)" "$(human "$freed")" "$((an + cn))" "$bn" "$(human "$left")" > "$nt/gocache-trim.last"
fi
if [ "$due" = 1 ] && [ "$dry" = 0 ] && [ "${GOCACHE_TRIM_REPORT:-1}" != 0 ] && [ -f "$here/worktree-merged-report.sh" ]; then
  bash "$here/worktree-merged-report.sh" --cache >/dev/null 2>&1 || true
fi
exit 0
