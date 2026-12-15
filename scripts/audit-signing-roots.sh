#!/usr/bin/env bash
# audit-signing-roots.sh — one-shot audit of client trees for gradle roots that sign with the development key (#1481).
#
# A root build.gradle.kts that applies com.tridium.niagara-signing with no niagaraSigning {} block signs a direct
# `gradlew jar` with the per-machine development key, and the station refuses the jars. A module that predates
# templates/signing-root.gradle.kts needs the block appended once; this lists the roots that still lack it.
#
# Usage:  scripts/audit-signing-roots.sh <client-dir>...
# For every module under each <client-dir> (a directory holding a BUILD-STATE.md; dot directories, node_modules and
# build are not entered) it runs the kit's toolbelt/lint-structure.sh and keeps the L15 rows, one per gradle root.
# Output: `NO-SIGNING-BLOCK  <root build.gradle.kts>  (expected_signer: <alias|not recorded>)`, then a summary line.
# Only the lint's source reads happen (build.gradle.kts, settings, gradle.properties); nothing is written.
# Exit: 0 every audited root has the block · 1 at least one does not · 2 usage · 3 a directory is missing, holds no
#       module, or the lint could not run (never a clean pass over nothing).
set -u

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name audit-signing-roots

[ "$#" -ge 1 ] || usage_exit 'usage: audit-signing-roots.sh <client-dir>...'
lint="$here/../build-n4-module-kit/toolbelt/lint-structure.sh"
[ -f "$lint" ] || die "$EXIT_PREREQ" "lint-structure.sh not found at $lint"

for d in "$@"; do
  [ -d "$d" ] || die "$EXIT_PREREQ" "not a directory: $d"
done

declare -A seen=()   # gradle roots already judged (one row per root, however many modules share it)
audited=0 missing=0
for d in "$@"; do
  states=$(find "$d" \( -name '.*' -o -name node_modules -o -name build \) -not -path "$d" -prune -o -name BUILD-STATE.md -type f -print | sort)
  [ -n "$states" ] || die "$EXIT_PREREQ" "no module (BUILD-STATE.md) under $d"
  while IFS= read -r state; do
    mod="$(dirname "$state")"
    out=$(bash "$lint" "$mod" 2>&1); rc=$?
    if [ "$rc" -eq 3 ]; then
      printf 'audit-signing-roots: lint-structure could not run on %s:\n%s\n' "$mod" "$out" >&2
      exit "$EXIT_PREREQ"
    fi
    signer=$(sed -n 's/^expected_signer:[[:space:]]*\([A-Za-z0-9._-][A-Za-z0-9._-]*\).*/\1/p' "$state" | head -n 1)
    [ -n "$signer" ] && [ "$signer" != unknown ] || signer="not recorded"
    # A root with the plugin and no block gets an L15 row; the root a module resolves to is that row's path.
    root=$(grep -E '^(WARN|FAIL)  lint-structure  .* L15: ' <<< "$out" | head -n 1 | sed -E 's/^(WARN|FAIL)  lint-structure  //; s/  L15: .*//')
    key="${root:-$mod}"
    [ -z "${seen[$key]:-}" ] || continue
    seen[$key]=1
    audited=$((audited + 1))
    if [ -n "$root" ]; then
      missing=$((missing + 1))
      printf 'NO-SIGNING-BLOCK  %s  (expected_signer: %s)\n' "$root" "$signer"
    fi
  done <<< "$states"
done

plural() { [ "$1" -eq 1 ] && printf 'root' || printf 'roots'; }
printf 'audit-signing-roots: %d gradle %s without the niagaraSigning block, of %d audited\n' "$missing" "$(plural "$missing")" "$audited"
[ "$missing" -eq 0 ]
