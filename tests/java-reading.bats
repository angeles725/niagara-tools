#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  # Keep the CLI workspace separate from Bats' own stderr capture files.
  mkdir "$BATS_TEST_TMPDIR/work"
  cd "$BATS_TEST_TMPDIR/work" || return 1
  shopt -s dotglob
  local runner=java
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then runner="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 "$runner" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaReading.java")
  printf 'class A { public int f() { return 1; } }\n' > good.java
  header=$'label\tkey\tview\tkind\towner\tsignature\tstart\tend\tstatus\tpath'
}

@test "index direct members, scope errors and warnings to overloads and never write or emit bodies" {
  printf '%s\n' 'package p; class A {' 'static { System.exit(3); }' 'public A() {}' \
    'public Property mode = make(); public javax.baja.sys.Action go; public Topic tick;' \
    'private void secret() { /* failed to decompile */ }' 'public int f(int n) {' 'return n; }' \
    '/* irreducible flow */ public String f(String... n) { return "private text"; }' \
    'public void stub() { throw new UnsupportedOperationException(); }' \
    'public void lost() { /* Method not decompiled */ }' \
    'public void bad() { int i = ; } public void ok() {}' \
    'class Inner { public void nested() {} } public String notSlot; }' > a.java
  printf 'package p; interface A { long f(int n); private void hidden() {} }\n' > b.java
  printf 'µ\tk\ta.java\tb.java\n' > views.tsv
  before=$(cksum ./*)
  run --separate-stderr "${cli[@]}" views.tsv
  echo "$stderr" >&2
  echo "$output"
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "$output" = "$header
µ	k	1	static	p.A	<clinit>#1	2	2	candidate	a.java
µ	k	1	constructor	p.A	<init>()	3	3	candidate	a.java
µ	k	1	field	p.A	Property mode	4	4	candidate	a.java
µ	k	1	field	p.A	javax.baja.sys.Action go	4	4	declaration	a.java
µ	k	1	field	p.A	Topic tick	4	4	declaration	a.java
µ	k	1	method	p.A	int f(int)	6	7	candidate	a.java
µ	k	1	method	p.A	String f(String[])	8	8	flow	a.java
µ	k	1	method	p.A	void stub()	9	9	failed	a.java
µ	k	1	method	p.A	void lost()	10	10	failed	a.java
µ	k	1	method	p.A	void bad()	11	11	syntax	a.java
µ	k	1	method	p.A	void ok()	11	11	candidate	a.java
µ	k	2	method	p.A	long f(int)	1	1	declaration	b.java" ]
  [ "$before" = "$(cksum ./*)" ]
}

@test "11772 occurrences retain view identity across batches" {
  awk 'BEGIN {for (i=1;i<=5886;i++) print "s\t" i "\tgood.java\tgood.java"}' > views.tsv
  run --separate-stderr "${cli[@]}" views.tsv
  echo "$stderr" >&2
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  expected=$(awk 'BEGIN {for (i=1;i<=5886;i++) for(j=1;j<=2;j++) print "s\t" i "\t" j "\tmethod\tA\tint f()\t1\t1\tcandidate\tgood.java"}')
  [ "$output" = "$header"$'\n'"$expected" ]
}

@test "bad rows and linked inputs reject the whole manifest without partial output" {
  ln -s . linked
  for path in bad.txt linked/good.java missing.java; do
    printf 's\ta\tgood.java\tgood.java\ns\tb\tgood.java\t%s\n' "$path" > views.tsv
    error="expected regular file without symlinks: $path"
    if [[ $path = bad.txt ]]; then error='row 2: expected label, key and at least two .java paths'; fi
    before=$(cksum good.java views.tsv)
    run --separate-stderr "${cli[@]}" views.tsv
    echo "$stderr" >&2
    [ "$status" = 2 ]
    [ -z "$output" ]
    [ "$stderr" = "JavaReading: $error" ]
    [ "$before" = "$(cksum good.java views.tsv)" ]
  done
  ln -s views.tsv alias.tsv
  run --separate-stderr "${cli[@]}" alias.tsv
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = 'JavaReading: expected regular file without symlinks: alias.tsv' ]
}
