#!/usr/bin/env bash
# gen-shard-weights.sh — write tests/shard-weights.txt, the measured-duration table scripts/bats-shard.sh balances
# the CI bats shards by (#1550), and check that it still describes tests/*.bats. It replaces a table kept by hand.
#
# Usage:
#   gen-shard-weights.sh [--dir DIR] [--out FILE] [--jobs N]          regenerate: run the suite once, write the table
#   gen-shard-weights.sh [--dir DIR] [--out FILE] --from-junit FILE    regenerate from a bats junit report
#   gen-shard-weights.sh [--dir DIR] [--out FILE] --from-times FILE    regenerate from "<seconds> <file.bats>" lines
#   gen-shard-weights.sh --check [--dir DIR] [--weights FILE] [--from-junit FILE | --from-times FILE]   drift check
#     --dir DIR          tests directory (default: tests, relative to the repo root)
#     --out FILE         where the table is written (default: DIR/shard-weights.txt)
#     --weights FILE     the table to check (default: DIR/shard-weights.txt)
#     --jobs N           files at a time (bats -j N --no-parallelize-within-files; default 4, what CI runs)
#     --from-junit FILE  the report of `bats --formatter junit`: one <testsuite name=FILE time=SECONDS> per file
#     --from-times FILE  "<seconds> <file.bats>" per line (a CI log, an earlier table; # comments; a path keeps its
#                        base name)
#   Regenerating runs `bats --formatter junit` over DIR/*.bats once, so a file's time is its wall time under --jobs,
#   the way CI runs it; a file with a failing test is still written (its time may be short) and the run ends with
#   exit 1. GEN_SHARD_TIMEOUT (default 3600) bounds the run, in seconds.
#   --check never blocks: it prints one WARN line per finding and exits 0, or "PASS shard-weights ..." when the table
#   fits. Findings: files in no row (more than 10% of the files, or 5), rows naming a file that is gone, a table older
#   than GEN_SHARD_MAX_AGE_DAYS (default 90) and, with a times or junit file, a file measured over twice its row and
#   5 s away from it. KIT_SHARD_WEIGHTS_STRICT=1 makes any WARN exit 1 (a local gate; CI leaves it unset).
#
# Exit: 0 written, or --check ran · 1 a file has a failing test, or --check found something under KIT_SHARD_WEIGHTS_STRICT=1
#       2 usage · 3 environment (no bats, no .bats files, an unreadable --from-times/--from-junit file, no times found)
set -u
export LC_ALL=C

# shellcheck disable=SC1091  # sibling lib, resolved at runtime via $0
. "$(dirname "$0")/lib/cli.sh" || exit 3
cli_name gen-shard-weights

usage() { sed -n '/^# Usage:/,/^#$/p' "$0" | sed 's/^# \{0,1\}//' >&2; usage_exit; }

dir="" out="" weights="" times="" junit="" jobs=4 check=0
while [ $# -gt 0 ]; do
  case "$1" in
    --dir) [ $# -ge 2 ] || usage; dir="$2"; shift 2 ;;
    --out) [ $# -ge 2 ] || usage; out="$2"; shift 2 ;;
    --weights) [ $# -ge 2 ] || usage; weights="$2"; shift 2 ;;
    --from-times) [ $# -ge 2 ] || usage; times="$2"; shift 2 ;;
    --from-junit) [ $# -ge 2 ] || usage; junit="$2"; shift 2 ;;
    --jobs) [ $# -ge 2 ] || usage; jobs="$2"; shift 2 ;;
    --check) check=1; shift ;;
    *) usage ;;
  esac
done
case "$jobs" in ''|*[!0-9]*|0) usage ;; esac
[ -z "$times" ] || [ -z "$junit" ] || usage
if [ -z "$dir" ]; then cd "$(dirname "$0")/.." || exit "$EXIT_PREREQ"; dir=tests; fi
[ -n "$out" ] || out="$dir/shard-weights.txt"
[ -n "$weights" ] || weights="$dir/shard-weights.txt"

files="$(find "$dir" -maxdepth 1 -type f -name '*.bats' -printf '%f\n' | sort)"
[ -n "$files" ] || die "$EXIT_PREREQ" "no .bats files in $dir"
for f in "$times" "$junit"; do
  [ -z "$f" ] || [ -r "$f" ] || die "$EXIT_PREREQ" "cannot read $f"
done

# rows <file> — "<seconds> <base name>" of every data row of a table or times file.
rows() { awk '$0 !~ /^[[:space:]]*(#|$)/ && $1 ~ /^[0-9.]+$/ { n = split($2, p, "/"); print $1, p[n] }' "$1"; }

# junit_rows <file> — "<seconds> <base name>" of every <testsuite> of a bats junit report; a suite with a failure or
# an error also prints "failed <base name>" on stderr.
junit_rows() {
  awk '/<testsuite / {
    name = $0; sub(/.*<testsuite name="/, "", name); sub(/".*/, "", name)
    secs = $0; sub(/.*[ ]time="/, "", secs); sub(/".*/, "", secs)
    n = split(name, p, "/"); print secs, p[n]
    if ($0 ~ /failures="[1-9]/ || $0 ~ /errors="[1-9]/) print "failed", p[n] > "/dev/stderr"
  }' "$1"
}

# measured — the rows of the times or junit file given.
measured() { if [ -n "$junit" ]; then junit_rows "$junit"; else rows "$times"; fi; }

if [ "$check" -eq 1 ]; then
  strict() { [ "${KIT_SHARD_WEIGHTS_STRICT:-}" = 1 ]; }
  if [ ! -r "$weights" ]; then
    printf 'WARN shard-weights: no table at %s: every file is placed round-robin; run scripts/gen-shard-weights.sh\n' \
      "$weights"
    ! strict
    exit $?
  fi
  warn=0
  w() { printf 'WARN shard-weights: %s\n' "$*"; warn=1; }
  listed="$(rows "$weights" | awk '{ print $2 }' | sort)"
  unlisted="$(comm -23 <(printf '%s\n' "$files") <(printf '%s\n' "$listed"))"
  stale="$(comm -13 <(printf '%s\n' "$files") <(printf '%s\n' "$listed"))"
  nf="$(wc -l <<<"$files")" nu="$(grep -c . <<<"$unlisted")"
  if [ "$nu" -gt 5 ] || [ $((nu * 10)) -gt "$nf" ]; then
    w "$nu of $nf files have no row ($(head -c 200 <<<"$unlisted" | tr '\n' ' ')): the shards place them" \
      "round-robin; regenerate with scripts/gen-shard-weights.sh"
  fi
  [ -z "$stale" ] || w "rows name files that are gone: $(tr '\n' ' ' <<<"$stale")"
  made="$(sed -n 's/^# generated \([0-9-]*\).*/\1/p' "$weights" | head -1)"
  if [ -n "$made" ] && made_s="$(date -d "$made" +%s 2>/dev/null)"; then
    age=$(( ($(date +%s) - made_s) / 86400 ))
    [ "$age" -le "${GEN_SHARD_MAX_AGE_DAYS:-90}" ] ||
      w "the table is $age days old (generated $made): regenerate with scripts/gen-shard-weights.sh"
  fi
  if [ -n "$times$junit" ]; then
    drift="$(awk 'FNR == NR { w[$2] = $1; next }
      ($2 in w) && ($1 > 2 * w[$2] || w[$2] > 2 * $1) && ($1 - w[$2] > 5 || w[$2] - $1 > 5) {
        printf "%s measured %ss, row %ss; ", $2, $1, w[$2] }' <(rows "$weights") <(measured 2>/dev/null))"
    [ -z "$drift" ] || w "$drift"
  fi
  [ "$warn" -ne 0 ] || printf 'PASS shard-weights %s rows describe %s files\n' "$(rows "$weights" | wc -l)" "$nf"
  [ "$warn" -eq 0 ] || ! strict
  exit $?
fi

# --- regenerate
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
how="from $(basename "${junit:-${times:-}}")"
if [ -z "$times" ] && [ -z "$junit" ]; then
  command -v bats >/dev/null 2>&1 || die "$EXIT_PREREQ" "bats is not on PATH"
  args=(--formatter junit)
  command -v parallel >/dev/null 2>&1 || jobs=1   # bats -j needs GNU parallel
  [ "$jobs" -le 1 ] || args+=(-j "$jobs" --no-parallelize-within-files)
  # bats exits non-zero on a failing test but still writes the report: read it either way
  timeout "${GEN_SHARD_TIMEOUT:-3600}" bats "${args[@]}" "$dir"/*.bats >"$tmp/report" 2>/dev/null
  junit="$tmp/report"
  how="the suite run once at -j $jobs, bats $(bats --version | awk '{ print $2 }')"
fi
measured 2>"$tmp/failed" | awk 'FNR == NR { want[$1] = 1; next } ($2 in want) { print }' \
  <(printf '%s\n' "$files") - >"$tmp/rows"
[ -s "$tmp/rows" ] || die "$EXIT_PREREQ" "no suite times found for the files of $dir"
failed=0
while read -r _ f; do
  failed=1
  printf 'gen-shard-weights: %s has a failing test; its time may be short\n' "$f" >&2
done <"$tmp/failed"
mkdir -p "$(dirname "$out")"
{
  printf '# generated %s by scripts/gen-shard-weights.sh (%s): <seconds> <file.bats>, heaviest first.\n' \
    "$(date +%Y-%m-%d)" "$how"
  printf '# scripts/bats-shard.sh balances the CI shards by it; scripts/gen-shard-weights.sh --check says when it drifts.\n'
  sort -k1,1gr -k2,2 "$tmp/rows"
} >"$out"
printf 'gen-shard-weights: wrote %s (%s rows)\n' "$out" "$(wc -l <"$tmp/rows")"
exit "$failed"
