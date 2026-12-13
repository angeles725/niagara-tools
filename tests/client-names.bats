#!/usr/bin/env bats
# client-names.bats — no live surface or fixture carries a client or machine name (#1508). The client-guard blocks a
# new line that names one but exempts a name already in the file, so older names stayed. This check reads every
# tracked file against tests/client-names.txt (a minimum list; the guard holds the full one), with no exemption of
# the guard's: the archives that stay as history, the id of a retro or a memory, and the paths the data file `allow`s
# are the only ones left out.
#
# CN1 the tracked tree is clean. CN2 a planted line in a temp copy of it fails, with its file and line. CN3 each
# term fails on its own, in a card and in a fixture. CN4 the exempt places stay exempt. CN5 the data file names no
# path of a developer's home as an exemption.

NAMES="$BATS_TEST_DIRNAME/client-names.txt"
x=""   # splits a name in a test line, so this file spells none

# A name is assembled where a test plants it, so this file carries none.
cold() { printf 'Cold%s' "Room_1"; }

# scan <root> <nul-list>: print `path:line:text` for each tracked file of <list> (paths relative to <root>) that
# carries a term and is not skipped; the exempt ids are cut from the line before it is judged.
scan() {
  local root="$1" list="$2" f g t="$BATS_TEST_TMPDIR" keep=() skips=()
  while IFS= read -r g; do skips+=("${g#* }"); done < <(grep -E '^(skip|allow) ' "$NAMES")
  grep -vE '^(#|skip |allow |[[:space:]]*$)' "$NAMES" | tr '[:upper:]' '[:lower:]' > "$t/terms"
  while IFS= read -r -d '' f; do
    # shellcheck disable=SC2053  # the skip lines are globs
    for g in "${skips[@]}"; do [[ $f == $g ]] && continue 2; done
    keep+=("$f")
  done < "$list"
  tr '\0' '\n' < "$list" | grep -E '(^|/)retros/[^/]+\.md$' | sed -E 's|.*/||; s/^[0-9]{4}-[0-9]{2}-[0-9]{2}-//; s/\.md$//' |
    tr '[:upper:]' '[:lower:]' | sort -u > "$t/slugs"
  [ "${#keep[@]}" -gt 0 ] || return 0
  {
    (cd "$root" && printf '%s\0' "${keep[@]}" | xargs -0 grep -IinE -f "$t/terms" -- /dev/null)
    printf '%s\n' "${keep[@]}" | grep -iE -f "$t/terms" | sed 's|.*|&:0:&|'
    for f in "${keep[@]}"; do [[ $f == *.bog ]] && unzip -p "$root/$f" 2>/dev/null | grep -inE -f "$t/terms" | sed "s|^|$f:|"; done
  } |
    awk -v slugs="$t/slugs" -v re="$(paste -sd'|' "$t/terms")" '
      BEGIN { while ((getline s < slugs) > 0) if (s != "") sl[++n] = s }
      { i = index($0, ":"); j = index(substr($0, i + 1), ":"); t = tolower(substr($0, i + j + 1))
        gsub("(retros?[ /]|mem )[^] `,;)]+", "X", t)
        for (k = 1; k <= n; k++) while ((p = index(t, sl[k])) > 0) t = substr(t, 1, p - 1) "X" substr(t, p + length(sl[k]))
        if (t ~ re) print }'
}

# list_of <root>: the NUL list of the tracked files of a git work tree.
list_of() { git -C "$1" ls-files -z > "$BATS_TEST_TMPDIR/list"; }

@test "CN1: the tracked tree carries no client or machine name outside the exempt places" {
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  list_of "$root"
  run scan "$root" "$BATS_TEST_TMPDIR/list"
  [ -z "$output" ] || { echo "$output" | head -20; false; }
}

@test "CN2: a planted line in a temp copy of the tracked tree fails with its file and line" {
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  list_of "$root"
  mkdir -p "$BATS_TEST_TMPDIR/copy"
  xargs -0 cp --parents -t "$BATS_TEST_TMPDIR/copy" < "$BATS_TEST_TMPDIR/list"
  run scan "$BATS_TEST_TMPDIR/copy" "$BATS_TEST_TMPDIR/list"
  [ -z "$output" ]
  card="$BATS_TEST_TMPDIR/copy/build-n4-module-kit/types/logic.md"
  at=$(($(wc -l < "$card") + 2))
  printf '\nThe %s of the lab.\n' "$(cold)" >> "$card"
  run scan "$BATS_TEST_TMPDIR/copy" "$BATS_TEST_TMPDIR/list"
  [[ "$output" == "build-n4-module-kit/types/logic.md:$at:The $(cold) of the lab." ]] || { echo "$output"; false; }
}

# plant <relative path> <line>: a one-file tree holding the line; sets ROOT and LIST.
plant() {
  ROOT="$BATS_TEST_TMPDIR/p"; LIST="$BATS_TEST_TMPDIR/p.list"
  mkdir -p "$ROOT/$(dirname "$1")"
  printf '%s\n' "$2" > "$ROOT/$1"
  printf '%s\0' "$1" > "$LIST"
}

@test "CN3: every term fails on its own, in a card and in a fixture" {
  samples=("Umb${x}rella" "Panc${x}cadia" "Chihua${x}hua" "$(cold)" "Dashboard${x}Pan-rt" "Al${x}ser site"
    "MX${x}60" "Wy${x}mx" "/home/${x}cristian/m" "Clie${x}nte/Demo")
  [ "${#samples[@]}" -eq "$(grep -cvE '^(#|skip |allow |[[:space:]]*$)' "$NAMES")" ]
  for s in "${samples[@]}"; do
    for p in build-n4-module-kit/types/x.md tests/fixtures/x/case.txt go/internal/x/testdata/g.txt; do
      plant "$p" "line with $s inside"
      run scan "$ROOT" "$LIST"
      [[ "$output" == "$p:1:line with $s inside" ]] || { echo "$p: $s: [$output]"; false; }
    done
  done
}

@test "CN3b: a term in a file name or inside a .bog fixture fails too" {
  plant "tests/fixtures/$(cold)/a.txt" "clean text"
  run scan "$ROOT" "$LIST"
  [[ "$output" == "tests/fixtures/$(cold)/a.txt:0:tests/fixtures/$(cold)/a.txt" ]] || { echo "[$output]"; false; }
  mkdir -p "$BATS_TEST_TMPDIR/b/tests/fixtures/bog"
  printf '<p n="%s"/>\n' "$(cold)" > "$BATS_TEST_TMPDIR/file.xml"
  (cd "$BATS_TEST_TMPDIR" && zip -q b/tests/fixtures/bog/s.bog file.xml)
  printf '%s\0' tests/fixtures/bog/s.bog > "$BATS_TEST_TMPDIR/b.list"
  run scan "$BATS_TEST_TMPDIR/b" "$BATS_TEST_TMPDIR/b.list"
  [[ "$output" == "tests/fixtures/bog/s.bog:1:<p n=\"$(cold)\"/>" ]] || { echo "[$output]"; false; }
}

@test "CN4: a word that only contains a term, a retro id, an archive and an allowed path stay exempt" {
  plant tests/fixtures/x.txt "a Dashboard${x}Pane holds one widget; InternalServerError; FalseReads"
  run scan "$ROOT" "$LIST"; [ -z "$output" ]
  plant build-n4-module-kit/x.md "[ev: retro $(cold)-id Δ1] (retro Panc${x}cadia-x) and retros/2026-01-01-Panc${x}cadia-y.md"
  run scan "$ROOT" "$LIST"; [ -z "$output" ] || { echo "[$output]"; false; }
  for p in retros/a.md build-n4-module-kit/retros/a.md mcp-n4-kit/retros/a.md CHANGELOG.md changelog.d/a.md \
    build-n4-module-kit/ledger.d/a.md openspec/changes/archive/a/b.md go/internal/orientguard/guard.go tests/orient-guard.bats; do
    plant "$p" "kept $(cold) as written"
    run scan "$ROOT" "$LIST"; [ -z "$output" ] || { echo "$p: $output"; false; }
  done
  # the id of a retros/ file is exempt wherever a card cites it; the same word elsewhere is not
  mkdir -p "$BATS_TEST_TMPDIR/q/retros" "$BATS_TEST_TMPDIR/q/cards"
  : > "$BATS_TEST_TMPDIR/q/retros/2026-01-01-Chi${x}huahua-lessons.md"
  printf 'see Chi%shuahua-lessons here\nand Chi%shuahua there\n' "$x" "$x" > "$BATS_TEST_TMPDIR/q/cards/c.md"
  printf '%s\0' retros/2026-01-01-Chi${x}huahua-lessons.md cards/c.md > "$BATS_TEST_TMPDIR/q.list"
  run scan "$BATS_TEST_TMPDIR/q" "$BATS_TEST_TMPDIR/q.list"
  [ "$output" = "cards/c.md:2:and Chi${x}huahua there" ] || { echo "[$output]"; false; }
}

@test "CN5: the data file exempts no path under a developer's home" {
  # shellcheck disable=SC2016  # the pattern is a regex, $HOME is literal in it
  run grep -E '^(skip|allow) .*(/home/|^~|\$HOME)' "$NAMES"
  [ "$status" -eq 1 ]
}
