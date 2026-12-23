#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/lint-third-party-jar.sh (issue #1581): the wrapper end to end on jars built
# with `zip`. The rule itself is pinned by go/internal/lint/rules/thirdpartyjar; this file pins the entry point.
# A class stub is CAFEBABE + minor 0 + major (0x34 = 52, 0x37 = 55). A missing `zip` fails the test, never skips it.

setup() {
    TMPDIR_T="$(mktemp -d)"
    export TMPDIR_T
    KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
    TPJ="$KIT/toolbelt/lint-third-party-jar.sh"
    command -v zip >/dev/null 2>&1 || { echo "zip is required to build the test jars" >&2; return 1; }
}

teardown() { rm -rf "$TMPDIR_T"; }

# jar <name> <major-hex> <package-dir>: a jar holding one class of that major in that package.
jar() {
    local dir="$TMPDIR_T/src-$1"
    mkdir -p "$dir/$3"
    printf '\xca\xfe\xba\xbe\x00\x00\x00%b\x00\x00' "\\x$2" > "$dir/$3/X.class"
    (cd "$dir" && zip -q "$TMPDIR_T/$1.jar" "$3/X.class")
}

@test "TPJ-usage: no argument exits 3 with the usage line" {
    run "$TPJ"
    [ "$status" -eq 3 ]
    [[ "$output" == *"usage: lint-third-party-jar.sh"* ]]
}

@test "TPJ-empty: a directory with no jar is an ERROR row, exit 3" {
    mkdir "$TMPDIR_T/empty"
    run "$TPJ" "$TMPDIR_T/empty"
    [ "$status" -eq 3 ]
    [[ "$output" == "ERROR  lint-third-party-jar  $TMPDIR_T/empty  no *.jar found"* ]]
}

@test "TPJ-major: an embedded major-55 class FAILs, exit 1" {
    jar lib 37 org/example/lib
    run "$TPJ" "$TMPDIR_T/lib.jar"
    [ "$status" -eq 1 ]
    [[ "$output" == *"FAIL  lint-third-party-jar  $TMPDIR_T/lib.jar!/org/example/lib/X.class: class major 55"* ]]
}

@test "TPJ-unrelocated: a common library under its own name WARNs, exit 0, exit 1 under --strict" {
    jar gson 34 com/google/gson
    run "$TPJ" "$TMPDIR_T/gson.jar"
    [ "$status" -eq 0 ]
    [[ "$output" == *"WARN  lint-third-party-jar  $TMPDIR_T/gson.jar: unrelocated: com/google/gson (1 class)"* ]]
    [[ "$output" == *"licence: third-party package root com/google/gson"* ]]
    run "$TPJ" --strict "$TMPDIR_T/gson.jar"
    [ "$status" -eq 1 ]
}

@test "TPJ-versions: a META-INF/versions/ class above Java 8 is not read" {
    local dir="$TMPDIR_T/src-mr"
    mkdir -p "$dir/org/mine" "$dir/META-INF/versions/11/org/mine"
    printf '\xca\xfe\xba\xbe\x00\x00\x00\x34\x00\x00' > "$dir/org/mine/X.class"
    printf '\xca\xfe\xba\xbe\x00\x00\x00\x37\x00\x00' > "$dir/META-INF/versions/11/org/mine/X.class"
    (cd "$dir" && zip -q -r "$TMPDIR_T/mr.jar" org META-INF)
    run "$TPJ" --own-package org.mine "$TMPDIR_T/mr.jar"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
}

@test "TPJ-own: the module.xml type packages are the module's own code, not a third-party root" {
    local dir="$TMPDIR_T/src-own"
    mkdir -p "$dir/org/mine/ui" "$dir/META-INF"
    printf '\xca\xfe\xba\xbe\x00\x00\x00\x34\x00\x00' > "$dir/org/mine/ui/X.class"
    printf '<module name="m"><types><type name="X" class="org.mine.ui.BX"/></types></module>' > "$dir/META-INF/module.xml"
    (cd "$dir" && zip -q -r "$TMPDIR_T/own.jar" org META-INF)
    run "$TPJ" "$TMPDIR_T/own.jar"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
}

@test "TPJ-named: a library module declares no type: the package that ends in its name is its own code" {
    jar Tools-rt 34 com/acme/Tools/model
    run "$TPJ" "$TMPDIR_T/Tools-rt.jar"
    [ "$status" -eq 0 ]
    [ -z "$output" ] || { echo "$output"; false; }
    jar Other-rt 34 com/acme/Tools/model
    run "$TPJ" "$TMPDIR_T/Other-rt.jar"
    [[ "$output" == *"licence: third-party package root com/acme/Tools"* ]]
}

@test "TPJ-clean: an own-package class of major 52 is clean, no rows" {
    jar mine 34 org/mine
    run "$TPJ" --own-package org.mine "$TMPDIR_T/mine.jar"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
}
