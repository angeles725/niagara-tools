#!/usr/bin/env bats
# AGENTS.md is the entry for any agent: its links resolve, and the task table it names can be read by a program.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  cd "$REPO" || return 1
  TASKS=odd/tasks/next-improvements.md
}

# problems <file>: one line per task row with an unknown status, a repeated ID, an unmet or unknown need, or a done
# task without its commit.
problems() {
  awk -F'|' '
    /^\| T[0-9]+ / {
      for (i = 2; i <= 7; i++) gsub(/^ +| +$/, "", $i)
      if ($2 in st) print $2 ": repeated"
      st[$2] = $4; need[$2] = $5; order[++n] = $2
      if ($4 !~ /^(open|doing|done|blocked)$/) print $2 ": status " $4
      if ($4 == "done" && $7 !~ /[0-9a-f]{7}/) print $2 ": done without a commit"
      if ($4 == "blocked" && $5 == "-") print $2 ": blocked by nothing"
    }
    END {
      if (!n) print "no task rows"
      for (i = 1; i <= n; i++) {
        t = order[i]; m = split(need[t], a, / +/)
        for (j = 1; j <= m; j++) if (a[j] ~ /^T[0-9]+$/) {
          if (!(a[j] in st)) print t ": needs unknown " a[j]
          else if (st[t] ~ /^(doing|done)$/ && st[a[j]] != "done") print t ": started before " a[j]
        }
      }
    }' "$1"
}

@test "AE1: every relative link of AGENTS.md names a tracked path" {
  local link bad=""
  while IFS= read -r link; do
    [ -n "$(git ls-files -- "$link")" ] || bad+="$link "
  done < <(grep -oE '\]\([^)#]+' AGENTS.md | sed 's/^](//' | grep -v '^http')
  [ -z "$bad" ] || { echo "not tracked: $bad"; return 1; }
}

@test "AE2: the active task table is consistent" {
  run problems "$TASKS"
  [ "$status" -eq 0 ]
  [ -z "$output" ] || { echo "$output"; return 1; }
}

@test "AE3: the checker reports each kind of broken row" {
  printf '%s\n' '| T1 | S1 | ready | - | x | |' '| T2 | S1 | done | - | x | |' '| T2 | S1 | open | - | x | |' \
    '| T3 | S1 | doing | T4 T9 | x | |' '| T4 | S1 | blocked | - | x | |' > "$BATS_TEST_TMPDIR/t.md"
  run problems "$BATS_TEST_TMPDIR/t.md"
  for want in 'T1: status ready' 'T2: done without a commit' 'T2: repeated' 'T3: needs unknown T9' \
    'T3: started before T4' 'T4: blocked by nothing'; do
    [[ "$output" == *"$want"* ]] || { echo "missing: $want"; return 1; }
  done
}
