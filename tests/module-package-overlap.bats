#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/module-package-overlap.sh (issue #1581): the wrapper end to end on jars built
# with `zip`; the report itself is pinned by go/internal/pkgoverlap. A missing `zip` fails the test, never skips it.

setup() {
    TMPDIR_T="$(mktemp -d)"
    export TMPDIR_T
    KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
    MPO="$KIT/toolbelt/module-package-overlap.sh"
    command -v zip >/dev/null 2>&1 || { echo "zip is required to build the test jars" >&2; return 1; }
    mkdir -p "$TMPDIR_T/modules"
}

teardown() { rm -rf "$TMPDIR_T"; }

# jar <name> <module-xml> <class-path>...: a jar of empty class entries and a META-INF/module.xml.
jar() {
    local name="$1" xml="$2" src="$TMPDIR_T/src-$1"
    shift 2
    mkdir -p "$src/META-INF"
    printf '%s' "$xml" > "$src/META-INF/module.xml"
    for c in "$@"; do mkdir -p "$src/$(dirname "$c")"; : > "$src/$c"; done
    (cd "$src" && zip -q -r "$TMPDIR_T/modules/$name.jar" .)
}

@test "MPO-usage: no argument exits 2 with the usage line" {
    run "$MPO"
    [ "$status" -eq 2 ]
    [[ "$output" == *"usage: module-package-overlap [--counts] <modules-dir>"* ]]
    run "$MPO" "$BATS_TEST_TMPDIR/no-such-dir"   # an environment fault, not usage
    [ "$status" -eq 3 ]
}

@test "MPO-unrelated: a package in two jars with no dependency between them is reported, exit 0" {
    jar a-rt '<module name="a-rt"><dependencies/></module>' com/shared/Util.class
    jar c-rt '<module name="c-rt"><dependencies/></module>' com/shared/Util.class
    run "$MPO" "$TMPDIR_T/modules"
    [ "$status" -eq 0 ]
    [[ "$output" == *"OVERLAP  com/shared  a-rt.jar, c-rt.jar  1 same class  a-rt and c-rt: unrelated"* ]]
    [[ "$output" == *"SUMMARY  module-package-overlap  2 jars, 1 overlapping packages, 1 with an unrelated pair, 1 with a same class"* ]]
}

@test "MPO-dependent: a package split between a module and its dependent is a direct relation" {
    jar x-rt '<module name="x-rt"><dependencies/></module>' com/x/A.class
    jar x-wb '<module name="x-wb"><dependencies><dependency name="x-rt"/></dependencies></module>' com/x/B.class
    run "$MPO" "$TMPDIR_T/modules"
    [ "$status" -eq 0 ]
    [[ "$output" == *"OVERLAP  com/x  x-rt.jar, x-wb.jar  0 same class  x-wb -> x-rt (direct)"* ]]
}

@test "MPO-counts: --counts prints the SUMMARY row alone, and the jars are left untouched" {
    jar a-rt '<module name="a-rt"/>' com/shared/Util.class
    jar c-rt '<module name="c-rt"/>' com/shared/Util.class
    before="$(cksum "$TMPDIR_T"/modules/*.jar)"
    run "$MPO" --counts "$TMPDIR_T/modules"
    [ "$status" -eq 0 ]
    [ "${#lines[@]}" -eq 1 ]
    [[ "$output" == "SUMMARY  module-package-overlap  2 jars"* ]]
    [ "$(cksum "$TMPDIR_T"/modules/*.jar)" = "$before" ]
}
