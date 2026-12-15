#!/usr/bin/env bash
# bats-shard.sh — print one CI shard's share of tests/*.bats, balanced by measured duration.
#
# Files in the weight table (tests/shard-weights.txt, generated from measured durations by scripts/gen-shard-weights.sh,
# or --weights FILE) are placed longest-first onto the currently lightest shard (ties: lower shard index, then file
# name). Files missing from the table go round-robin by sorted name starting at shard 1, so a new test file always
# runs somewhere. Table rows naming a file that no longer exists are ignored. The split is deterministic (C-locale
# sort). A shard lists its weighted files heaviest first, then the rest by name: `bats -j` starts files in argument
# order, so the longest file starts at once instead of late in the alphabet (where it set the old wall).
#
# Usage:
#   bats-shard.sh [--dir DIR] [--weights FILE] <index> <count>   print shard <index> of <count>, one path per line
#   bats-shard.sh [--dir DIR] [--weights FILE] --check <count>   verify the shards partition DIR/*.bats exactly
#     --dir DIR       tests directory (default: tests, relative to the repo root; output paths keep that prefix)
#     --weights FILE  weight table "<seconds> <file.bats>" per line, # comments (default: DIR/shard-weights.txt;
#                     without it every file goes round-robin, with a NOTE on stderr)
#
# Exit: 0 ok · 1 --check found a file in no shard or in two shards, or a shard with no file · 2 usage · 3 environment (no .bats files)
set -u
export LC_ALL=C

# shellcheck disable=SC1091  # sibling lib, resolved at runtime via $0
. "$(dirname "$0")/lib/cli.sh" || exit 3
cli_name bats-shard

usage() { sed -n '/^# Usage:/,/^#$/p' "$0" | sed 's/^# \{0,1\}//' >&2; usage_exit; }

dir="" weights="" check=0
while [ $# -gt 0 ]; do
  case "$1" in
    --dir) [ $# -ge 2 ] || usage; dir="$2"; shift 2 ;;
    --weights) [ $# -ge 2 ] || usage; weights="$2"; shift 2 ;;
    --check) check=1; shift ;;
    -h|--help) usage ;;
    --*) usage ;;
    *) break ;;
  esac
done

isnum() { case "$1" in ''|*[!0-9]*) return 1 ;; esac; [ "$1" -gt 0 ]; }
if [ "$check" -eq 1 ]; then
  { [ $# -eq 1 ] && isnum "$1"; } || usage
  index=0 count="$1"
else
  { [ $# -eq 2 ] && isnum "$1" && isnum "$2" && [ "$1" -le "$2" ]; } || usage
  index="$1" count="$2"
fi

if [ -z "$dir" ]; then
  cd "$(dirname "$0")/.." || exit "$EXIT_PREREQ"
  dir=tests
fi
if [ -n "$weights" ]; then
  [ -r "$weights" ] || die "$EXIT_PREREQ" "cannot read weight table $weights"
  table="$(cat "$weights")"
elif [ -r "$dir/shard-weights.txt" ]; then
  table="$(cat "$dir/shard-weights.txt")"
else
  table=""
  printf 'bats-shard: NOTE no weight table %s/shard-weights.txt: every file is placed round-robin;' "$dir" >&2
  printf ' scripts/gen-shard-weights.sh writes one\n' >&2
fi

files="$(find "$dir" -maxdepth 1 -type f -name '*.bats' -printf '%f\n' | sort)"
[ -n "$files" ] || die "$EXIT_PREREQ" "no .bats files in $dir"

# assign — print "<shard> <seconds> <file>" for every file: weighted heaviest first, then the rest by name.
assign() {
  awk -v n="$count" '
    FNR == NR { if ($0 !~ /^[[:space:]]*(#|$)/ && $1 ~ /^[0-9.]+$/) w[$2] = $1 + 0; next }
    { name[++nf] = $0 }
    END {
      for (i = 1; i <= nf; i++) if (name[i] in w) heavy[++nh] = name[i]
      # Longest first (ties: file name): insertion sort, the table is small.
      for (i = 2; i <= nh; i++) {
        x = heavy[i]
        for (j = i - 1; j >= 1 && (w[heavy[j]] < w[x] || (w[heavy[j]] == w[x] && heavy[j] > x)); j--) heavy[j + 1] = heavy[j]
        heavy[j + 1] = x
      }
      for (s = 1; s <= n; s++) load[s] = 0
      for (i = 1; i <= nh; i++) {
        best = 1
        for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
        shard[heavy[i]] = best; load[best] += w[heavy[i]]
      }
      rr = 0
      for (i = 1; i <= nf; i++) if (!(name[i] in shard)) { shard[name[i]] = rr % n + 1; rr++ }
      for (i = 1; i <= nh; i++) printf "%d %s %s\n", shard[heavy[i]], w[heavy[i]], heavy[i]
      for (i = 1; i <= nf; i++) if (!(name[i] in w)) printf "%d 0 %s\n", shard[name[i]], name[i]
    }' <(printf '%s\n' "$table") <(printf '%s\n' "$files")
}

rows="$(assign)"
if [ "$check" -eq 0 ]; then
  awk -v i="$index" -v d="$dir" '$1 == i { print d "/" $3 }' <<<"$rows"
  exit 0
fi

# --check: list every shard through the same printing path and compare their union with DIR/*.bats.
listed="$(for ((s = 1; s <= count; s++)); do awk -v i="$s" '$1 == i { print $3 }' <<<"$rows"; done | sort)"
dups="$(uniq -d <<<"$listed")"
missing="$(comm -23 <(printf '%s\n' "$files") <(uniq <<<"$listed"))"
if [ -n "$dups" ] || [ -n "$missing" ]; then
  [ -z "$dups" ] || printf 'FAIL bats-shard in two shards: %s\n' "$dups"
  [ -z "$missing" ] || printf 'FAIL bats-shard in no shard: %s\n' "$missing"
  exit 1
fi
empty="$(awk -v n="$count" '{ c[$1]++ } END { for (s = 1; s <= n; s++) if (!c[s]) printf "%s%d", (e++ ? " " : ""), s }' <<<"$rows")"
if [ -n "$empty" ]; then
  printf 'FAIL bats-shard empty shard: %s\n' "$empty"
  exit 1
fi
loads="$(awk -v n="$count" '{ c[$1]++; t[$1] += $2 } END { for (s = 1; s <= n; s++) printf " shard%d=%d files/%.0fs", s, c[s], t[s] }' <<<"$rows")"
printf 'PASS bats-shard %d files in %d shards:%s (weighted seconds)\n' "$(wc -l <<<"$files")" "$count" "$loads"
