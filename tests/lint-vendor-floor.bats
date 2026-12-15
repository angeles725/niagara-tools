#!/usr/bin/env bats
# Pins for lint-vendor-floor.sh — vendored browser libraries (rc/vendor/**/*.js) parsed at the
# Chromium 83 panel floor (acorn ecmaVersion 2020) plus a token scan for APIs above the floor.
# [ev: retro dashboard-frontend-standard Δ16]
#
# Rows:  FAIL  vendor-floor  <file>:<line>  syntax: ...   (does not parse at ecmaVersion 2020)
#        WARN  vendor-floor  <file>:<line>  api: ...      (API above the floor; may be feature-guarded)
#        SKIP  vendor-floor  <rc-dir>  unavailable: ...   (node or acorn missing -> exit 4, never a pass)
# Exit:  0 no FAIL · 1 any FAIL · 3 usage/env · 4 tool unavailable
#
# The acorn-dependent pins skip with a reason when acorn is not resolvable (CI has no npm install);
# the degrade path (VF3/VF3b) is forced through KIT_NODE / KIT_ACORN and runs everywhere node does.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LVF="$KIT/toolbelt/lint-vendor-floor.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/vendor-floor"
}

_need_node() { command -v node >/dev/null 2>&1 || skip "node not installed"; }
_need_acorn() {
  _need_node
  if [ -n "${KIT_ACORN:-}" ] || [ -d "$KIT/toolbelt/eslint/node_modules/acorn" ]; then return 0; fi
  node -e 'require.resolve("acorn")' >/dev/null 2>&1 \
    || skip "acorn not installed (npm install --prefix build-n4-module-kit/toolbelt/eslint)"
}

@test "VF1: no argument -> usage exit 2; a root that is not a directory -> exit 3" {
  run "$LVF"
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage"* ]]
  run "$LVF" "$BATS_TEST_TMPDIR/no-such-dir"
  [ "$status" -eq 3 ]
}

@test "VF2: a non-directory argument -> exit 3" {
  run "$LVF" "$FX/does-not-exist"
  [ "$status" -eq 3 ]
}

@test "VF3: node missing -> typed SKIP row naming node and exit 4 (never a silent pass)" {
  KIT_NODE=/nonexistent/node run "$LVF" "$FX/syntax"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP"* ]]
  [[ "$output" == *"vendor-floor"* ]]
  [[ "$output" == *"unavailable"* ]]
  [[ "$output" == *"node"* ]]
}

@test "VF3b: acorn missing -> typed SKIP row naming acorn and exit 4" {
  _need_node
  KIT_ACORN=/nonexistent/acorn run "$LVF" "$FX/syntax"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP"* ]] && [[ "$output" == *"acorn"* ]]
}

@test "VF4: an rc dir with no vendor/ -> exit 0 before any tool is needed" {
  KIT_NODE=/nonexistent/node run "$LVF" "$FX/novendor"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]] && [[ "$output" != *"SKIP"* ]]
}

@test "VF5: logical assignment (ES2021) in a vendored lib -> FAIL syntax row, exit 1" {
  _need_acorn
  run "$LVF" "$FX/syntax"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"vendor-floor"* ]]
  [[ "$output" == *"bad-2.0.0.min.js:2"* ]] && [[ "$output" == *"syntax"* ]]
}

@test "VF6: APIs above the floor -> one WARN api row each, exit stays 0" {
  _need_acorn
  run "$LVF" "$FX/api"
  [ "$status" -eq 0 ]
  [[ "$output" == *"api-3.0.0.js:2"* ]]
  [[ "$output" == *"replaceAll"* ]]
  [[ "$output" == *"api-3.0.0.js:3"* ]]
  [[ "$output" == *"hasOwn"* ]]
  [[ "$output" == *"api-3.0.0.js:4"* ]]
  [[ "$output" == *"findLast"* ]]
  [ "$(printf '%s\n' "$output" | grep -c '^WARN')" -eq 3 ]
}

@test "VF7: an ES2020 lib (?. ?? class BigInt) with API names only in comments/strings -> clean exit 0" {
  _need_acorn
  run "$LVF" "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]] && [[ "$output" != *"FAIL"* ]]
}

@test "VF8: --strict promotes the API WARN rows to FAIL (exit 1)" {
  _need_acorn
  run "$LVF" "$FX/api" --strict
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL')" -eq 3 ]
}

# polish-2026-10-02 P5 (#199 WU4): the token scan used the strict (module) tokenizer, so a sloppy
# classic script (legal at the floor) stopped tokenizing at its first sloppy-only token and every
# API call after it vanished. Tokenize as a classic script first, module only as a fallback.
@test "VF9: a sloppy classic script (legacy octal) still gets its API rows after the sloppy token" {
  _need_acorn
  run "$LVF" "$FX/sloppy"
  [ "$status" -eq 0 ]
  [[ "$output" != *"syntax"* ]]
  [[ "$output" == *"WARN  vendor-floor  vendor/sloppy-1.0.0.js:3  api: .replaceAll("* ]]
  # Named mutation VF9: tokenize with sourceType module only -> the replaceAll row vanishes.
}

@test "VF10: a vendor/ that is a symlink is followed -> its library reaches the tools (SKIP, exit 4, never 'nothing to check')" {
  mkdir -p "$BATS_TEST_TMPDIR/rc/shared"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc/shared/lib.js"
  ln -s "$BATS_TEST_TMPDIR/rc/shared" "$BATS_TEST_TMPDIR/rc/vendor"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP  vendor-floor"* ]]
  [[ "$output" != *"nothing to check"* ]]
}

@test "VF11: an unreadable sub-directory of vendor/ -> env fault naming it, exit 3, no row" {
  [ "$(id -u)" -ne 0 ] || skip "running as root: chmod 000 does not block reads"
  mkdir -p "$BATS_TEST_TMPDIR/rc/vendor/locked"
  printf 'var a = 1;\n' > "$BATS_TEST_TMPDIR/rc/vendor/ok.js"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc/vendor/locked/in.js"
  chmod 000 "$BATS_TEST_TMPDIR/rc/vendor/locked"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc"
  chmod 755 "$BATS_TEST_TMPDIR/rc/vendor/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"lint-vendor-floor: env fault: cannot list every file under $BATS_TEST_TMPDIR/rc/vendor"*"vendor/locked"* ]]
  [[ "$output" != *"vendor-floor  "* ]]
}

@test "VF12: an rc dir that cannot be searched -> env fault naming it, exit 3, never 'no vendor/'" {
  [ "$(id -u)" -ne 0 ] || skip "running as root: chmod 000 does not block reads"
  mkdir -p "$BATS_TEST_TMPDIR/rc/vendor"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc/vendor/lib.js"
  chmod 600 "$BATS_TEST_TMPDIR/rc"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc"
  chmod 755 "$BATS_TEST_TMPDIR/rc"
  [ "$status" -eq 3 ]
  [[ "$output" == *"lint-vendor-floor: env fault: cannot look for vendor/ under $BATS_TEST_TMPDIR/rc: Permission denied"* ]]
  [[ "$output" != *"nothing to check"* ]]
}

@test "VF13: a third-party root below rc (a LICENSE beside the library, no vendor/) reaches the tools (#1354)" {
  mkdir -p "$BATS_TEST_TMPDIR/rc3/app/lib/three"
  : > "$BATS_TEST_TMPDIR/rc3/app/lib/three/LICENSE"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc3/app/lib/three/o.js"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc3"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP  vendor-floor"* ]]
}

@test "VF14: without a LICENSE or a THIRD-PARTY.md line, a library outside vendor/ is own code: exit 0, nothing to check (#1354)" {
  mkdir -p "$BATS_TEST_TMPDIR/rc4/app/lib/three"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc4/app/lib/three/o.js"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc4"
  [ "$status" -eq 0 ]
  [[ "$output" != *"SKIP"* ]]
}

@test "VF15: a root declared by a vendored-root: line of vendor/THIRD-PARTY.md reaches the tools (#1354)" {
  mkdir -p "$BATS_TEST_TMPDIR/rc5/vendor" "$BATS_TEST_TMPDIR/rc5/lib/own"
  printf 'vendored-root: lib/own\n' > "$BATS_TEST_TMPDIR/rc5/vendor/THIRD-PARTY.md"
  printf 'x ??= 1;\n' > "$BATS_TEST_TMPDIR/rc5/lib/own/o.js"
  KIT_NODE=/nonexistent/node run "$LVF" "$BATS_TEST_TMPDIR/rc5"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP  vendor-floor"* ]]
}
