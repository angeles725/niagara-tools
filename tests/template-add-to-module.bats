#!/usr/bin/env bats
# The "Add to an existing module" steps of the template READMEs (issue #1823), followed on a fresh scaffold: the
# MODULE-MAP rows, the <type> lines and the gradle lines are read from each README, so a README that misses one fails.
# A missing JUnit jar or javac is a failure here, never a skip.

bats_require_minimum_version 1.5.0

setup_file() {
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin "$root/go" run-pure-test >/dev/null
  go_tool_bin "$root/go" n4lint >/dev/null
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  MOD="$BATS_TEST_TMPDIR/o/Zetaone/Zetaone"
  "$KIT/toolbelt/scaffold-module.sh" Zetaone "$BATS_TEST_TMPDIR/o" --vendor Acme >/dev/null
}

_rename() { sed 's/com\.example/com.acme/g; s|com/example|com/acme|g; s/ModuleA/Zetaone/g; s/modulea/zetaone/g'; }

# _steps <readme>: its "Add to an existing module" section
_steps() { awk '/^## /{p = ($0 == "## Add to an existing module")} p' "$1"; }

# _add <template name> <dir that holds ModuleA-rt[, ModuleA-ux]>
_add() {
  local readme="$KIT/templates/$1/README.md" from="$2" part src to line types rt="$MOD/Zetaone-rt"
  [ -n "$(_steps "$readme")" ] || { echo "$1: no 'Add to an existing module' section"; return 1; }
  for part in rt ux; do
    [ -d "$from/ModuleA-$part" ] || continue
    to="$MOD/Zetaone-$part"
    while IFS= read -r src; do
      line="$to/$(printf '%s' "${src#"$from/ModuleA-$part/"}" | _rename)"
      mkdir -p "$(dirname "$line")"
      _rename < "$src" > "$line"
    done < <(find "$from/ModuleA-$part/src" "$from/ModuleA-$part/srcTest" -type f 2>/dev/null)
    if [ "$part" = ux ]; then
      for src in "$from"/ModuleA-ux/*; do
        [ -f "$src" ] || continue
        name="$(basename "$src" | _rename)"
        _rename < "$src" > "$to/$name"
      done
    fi
  done
  # <type> lines of the rt part
  types="$(_steps "$readme" | grep -o '<type class=.*/>' | _rename)"
  [ -z "$types" ] || sed -i "s|</types>|$(printf '%s' "$types" | sed 's/$/\\/')\n</types>|" "$rt/module-include.xml"
  # MODULE-MAP rows
  _steps "$readme" | sed 's/^ *//' | grep '^| ' | grep -v '^| Concern' | _rename >> "$MOD/MODULE-MAP.md"
  # gradle lines
  _steps "$readme" | sed 's/^ *//' | awk '/^```/{p = ($0 == "```kotlin"); next} p' | _rename >> "$rt/Zetaone-rt.gradle.kts"
  # lexicon keys and palette entry, from the template's own files
  if [ -f "$from/ModuleA-rt/module.lexicon" ]; then
    while IFS= read -r line; do
      grep -q "^${line%%=*}=" "$rt/module.lexicon" || printf '%s\n' "$line" >> "$rt/module.lexicon"
    done < <(grep '^[^#].*=' "$from/ModuleA-rt/module.lexicon" | _rename)
  fi
  if [ -f "$from/ModuleA-rt/module.palette" ]; then
    line="$(grep '<p n=' "$from/ModuleA-rt/module.palette" | sed 's/ m="@SYM@=ModuleA"//; s/@SYM@/z/g' | _rename)"
    sed -i "s|^</p>\$|$line\n</p>|" "$rt/module.palette"
  fi
  # permission request: the scaffold has none, so the template's file is the module's
  if [ -f "$from/ModuleA-rt/module-permissions.xml" ] && ! grep -q '<req-permission>' "$rt/module-permissions.xml" 2>/dev/null; then
    _rename < "$from/ModuleA-rt/module-permissions.xml" > "$rt/module-permissions.xml"
  fi
}

_assert_module_is_clean() {
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$MOD/Zetaone-rt"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK ("* ]] || { echo "$output"; false; }
  run "$KIT/toolbelt/report-module.sh" "$MOD"
  [[ "$output" == *"· 0 FAIL ·"* ]] || { echo "$output" | grep -E 'FAIL|report-module:'; false; }
  run grep -E 'WARN +lint-module-map' <<<"$output"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
}

@test "add to a module: rpc-endpoint, bounded-queue and servlet-data join one scaffold with 0 FAIL" {
  unset NIAGARA_HOME
  _add rpc-endpoint "$KIT/templates/rpc-endpoint/files"
  _add bounded-queue "$KIT/templates/bounded-queue"
  _add servlet-data "$KIT/templates/servlet-data/files"
  _assert_module_is_clean
  run node --test "$MOD"/Zetaone-rt/srcTest/rc/*.test.js
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  grep -q 'api(":web-rt")' "$MOD/Zetaone-rt/Zetaone-rt.gradle.kts"
}

@test "add to a module: named-executor, stopped-cleanup, subscriber and bajascript-data join one scaffold with 0 FAIL" {
  unset NIAGARA_HOME
  for t in named-executor stopped-cleanup subscriber; do _add "$t" "$KIT/templates/$t"; done
  _add bajascript-data "$KIT/templates/bajascript-data/files"
  _assert_module_is_clean
  run node --test "$MOD"/Zetaone-ux/srcTest/rc/spec/*.test.js
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}
