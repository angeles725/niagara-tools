#!/usr/bin/env bats
# lint-slot-name.bats — a slot name on a type that lacks it, a slot held as another kind, a mirrored default that differs (issue #1557). The rule's
# golden cases live in go/internal/lint/rules/slotname (an invented index); this file runs the wrapper end to end with a tiny index written by hand.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-slot-name.sh"
  IDX="$BATS_TEST_TMPDIR/idx"
  mkdir -p "$IDX" "$BATS_TEST_TMPDIR/src"
  cat > "$IDX/9.9.9.1.json" <<'JSON'
{"version":"9.9.9.1","modules":{},"types":{"alpha:Point":"x.alpha.BPoint"},
 "classes":{"javax.baja.sys.BComplex":{},
            "x.alpha.BBase":{"super":"javax.baja.sys.BComplex","slots":{"enabled":{"kind":"property","default":"true"},"reset":{"kind":"action"}}},
            "x.alpha.BPoint":{"super":"x.alpha.BBase","slots":{"out":{"kind":"property"}}},
            "javax.baja.sys.BComponent":{"super":"javax.baja.sys.BComplex"}}}
JSON
}

@test "SN-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-slot-name.sh [--strict] --version <version> [--index-dir <dir>] <root>" ]
}

@test "SN-none: with no index the wrapper exits 4 and never passes" {
  printf 'import x.alpha.BPoint;\nclass A { void f(BPoint p) { p.get("zz"); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$BATS_TEST_TMPDIR/none" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 4 ]
  [ "$output" = "lint-slot-name: type index not available, run type-index (version 9.9)" ]
}

@test "SN2: a slot of a supertype is found; a misspelt one is a WARN with the nearest name" {
  # Mutation: SN2 -- looking a slot up on the declared class only, not its supertypes, flags every inherited slot
  printf 'import x.alpha.BPoint;\nclass A {\n  void f(BPoint p) {\n    p.get("enabled");\n    p.get("outt");\n  }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-slot-name  $BATS_TEST_TMPDIR/src/A.java:5  get(\"outt\") on BPoint: no slot \"outt\" on x.alpha.BPoint or its supertypes in the 9.9.9.1 index (a dynamic slot is not in it); did you mean \"out\"? (types/module-wiring.md § 4.8)" ]
}

@test "SN3: getAction of a property is a FAIL; the same name through get() is clean" {
  # Mutation: SN3 -- not comparing the kind passes getAction("enabled") of a property
  printf 'import x.alpha.BPoint;\nclass A {\n  void f(BPoint p) {\n    p.get("enabled");\n    p.getAction("enabled");\n  }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL  lint-slot-name  $BATS_TEST_TMPDIR/src/A.java:5  getAction(\"enabled\") on BPoint: \"enabled\" is a property of x.alpha.BBase, not an action (types/module-wiring.md § 4.8)" ]
}

@test "SN1: an unknown name on a BComponent is not judged (a dynamic slot)" {
  # Mutation: SN1 -- reading a missing name on BComponent as a WARN flags every dynamic extension lookup
  printf 'import javax.baja.sys.BComponent;\nclass A { void f(BComponent c) { c.get("anything"); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SN4: a bog child with a t= is a dynamic slot and is not judged; a bare unknown <p> is a WARN" {
  # Mutation: SN4 -- reading a <p> with a t= as a frozen property flags every dynamic child of a bog
  printf '<bajaObjectGraph version="4.0">\n<p m="a=alpha" t="a:Point">\n <p n="dyn" t="a:Point"/>\n <p n="outt" v="1"/>\n</p>\n</bajaObjectGraph>\n' > "$BATS_TEST_TMPDIR/src/module.palette"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "${#lines[@]}" -eq 1 ]
  [[ "$output" == "WARN  lint-slot-name  $BATS_TEST_TMPDIR/src/module.palette:4  slot \"outt\" on alpha:Point:"* ]]
}

@test "SN-K20: a root with none of the files is the ERROR row, exit 3" {
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [[ "$output" == "ERROR  lint-slot-name  $BATS_TEST_TMPDIR/src  no *.java, *.js, *.bog or *.palette to scan"* ]]
}
