#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr comes from run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  cd "$BATS_TEST_TMPDIR" || return 1
  local runner=java
  # CI puts the kit's JDK 8 on PATH. Keep this tool's JDK local to its invocation.
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then runner="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 "$runner" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaQuality.java")
  printf '%s\n' 'class A { public void f() { MissingType x; } static { System.exit(1); } }' > good.java
}

@test "whole-file choice keeps current on ties, rejects lost methods and warns even on parseable failures" {
  printf '%s\n' 'class A { public void f() { throw new UnsupportedOperationException(); } }' > stub.java
  printf '%s\n' 'class A {} // This method has failed to decompile.' > hard.java
  printf '%s\n' 'class A {} // Irreducible control flow' > flow.java
  printf '%s\n' 'class A {}' > lost.java
  printf '%s\n' 'class A { Object x = """' 'text' '"""; }' > modern.java
  printf 'µ\ta\tgood.java\tgood.java\nµ\tb\tstub.java\tlost.java\tgood.java\nµ\tc\thard.java\tflow.java\nµ\td\tmodern.java\tgood.java\n' > views.tsv
  before=$(cksum ./*.java views.tsv)
  run --separate-stderr "${cli[@]}" views.tsv
  echo "$stderr" >&2
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "$output" = 'kind	label	key	view	files	syntax	hard	flow	missing	clean	choice
file	µ	a	1	1	0	0	0	0	1	1
file	µ	a	2	1	0	0	0	0	1	1
file	µ	b	1	1	0	1	0	0	0	3
file	µ	b	2	1	0	0	0	1	0	3
file	µ	b	3	1	0	0	0	0	1	3
file	µ	c	1	1	0	1	0	0	0	unresolved
file	µ	c	2	1	0	0	1	0	0	unresolved
file	µ	d	1	1	1	0	0	0	0	2
file	µ	d	2	1	0	0	0	0	1	2
total	-	-	1	4	1	2	0	0	1	1
total	-	-	2	4	0	0	1	1	2	1
total	-	-	3	1	0	0	0	0	1	1
total	-	-	unresolved	1	-	-	-	-	-	-' ]
  [ "$before" = "$(cksum ./*.java views.tsv)" ]
  [ ! -e A.class ]
}

@test "12k candidates retain syntax errors and decisions across batches" {
  printf 'class A {\n' > bad.java
  awk 'BEGIN {for (i=1;i<=6000;i++) print "s\t" i "\tbad.java\tgood.java"}' > views.tsv
  run --separate-stderr "${cli[@]}" views.tsv
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "${#lines[@]}" = 12004 ]
  [ "${lines[12001]}" = $'total\t-\t-\t1\t6000\t6000\t0\t0\t0\t0\t0' ]
  [ "${lines[12002]}" = $'total\t-\t-\t2\t6000\t0\t0\t0\t0\t6000\t6000' ]
}

@test "reject missing inputs and symlinked directories without partial TSV" {
  ln -s . linked
  for path in missing.java linked/good.java; do
    printf 'a\tb\tgood.java\tgood.java\na\tc\tgood.java\t%s\n' "$path" > views.tsv
    run --separate-stderr "${cli[@]}" views.tsv
    [ "$status" = 2 ]
    [ -z "$output" ]
    [ "$stderr" = "JavaQuality: expected regular file without symlinks: $path" ]
  done
}

@test "help describes the offline manifest; fewer than two candidates is an error" {
  run --separate-stderr "${cli[@]}" --help
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "$output" = 'Usage: java scripts/JavaQuality.java MANIFEST.tsv
UTF-8 TSV: label, key, current.java, historical.java, [extra.java ...] (tabs, no header).
Offline Java 8 syntax only; first clean whole file wins, otherwise unresolved.' ]
  printf 'a\tb\tgood.java\n' > views.tsv
  run --separate-stderr "${cli[@]}" views.tsv
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = 'JavaQuality: row 1: expected label, key and at least two .java paths' ]
}
