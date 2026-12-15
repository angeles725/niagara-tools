#!/usr/bin/env bats
# kit-links family (#1553): a bats header that says "RED today: <tool>.sh does not exist" (or "absent") describes
# the red-first state of a tool that has since landed. Once <tool>.sh exists the header is a false statement about
# the tree, so it must be restated ("RED-FIRST pin ... (landed)") or removed. This scan rejects such a header.
# A tool name is resolved against toolbelt/, scripts/ and the repo root; a name that resolves nowhere is still
# absent, so a header about a tool that has not landed yet stays legal.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
}

# stale_red <tests-dir> <repo-root>: print "<file>:<line>: <tool>" for every comment line that says RED and that
# a named *.sh does not exist / is absent while that *.sh exists under the repo root.
stale_red() {
  local dir="$1" root="$2" f n line tool
  while IFS=: read -r f n line; do
    for tool in $(printf '%s\n' "$line" | grep -oE '[A-Za-z0-9_./-]+\.sh'); do
      if [ -e "$root/build-n4-module-kit/toolbelt/${tool##*/}" ] || [ -e "$root/scripts/${tool##*/}" ] ||
        [ -e "$root/$tool" ]; then
        printf '%s:%s: %s\n' "${f##*/}" "$n" "$tool"
      fi
    done
  done < <(grep -nHE '^[[:space:]]*#.*RED.*(do(es)?[[:space:]]+(not|NOT)[[:space:]]+exist|absent)' "$dir"/*.bats |
    sed -E 's/^([^:]+):([0-9]+):/\1:\2:/')
}

@test "SR1: a RED header naming a tool that exists is reported, one naming an absent tool is not" {
  T="$BATS_TEST_TMPDIR/repo"
  mkdir -p "$T/tests" "$T/build-n4-module-kit/toolbelt"
  : >"$T/build-n4-module-kit/toolbelt/landed.sh"
  printf '# RED today: landed.sh does not exist -> every pin fails (tool absent).\n' >"$T/tests/a.bats"
  printf '# RED today: pending.sh does not exist -> every pin fails (tool absent).\n' >"$T/tests/b.bats"
  printf '# landed.sh does not exist in the fixture sentence, but no RED claim here.\n' >"$T/tests/c.bats"
  run stale_red "$T/tests" "$T"
  [ "$status" -eq 0 ]
  [ "$output" = "a.bats:1: landed.sh" ]
}

@test "SR2: no tests/*.bats header says RED today for a tool that exists (restate it or remove it)" {
  run stale_red "$REPO/tests" "$REPO"
  [ "$status" -eq 0 ]
  [ -z "$output" ] || { printf 'stale RED header (tool exists):\n%s\n' "$output" >&2; return 1; }
}
