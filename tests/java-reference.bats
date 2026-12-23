#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  mkdir -p "$BATS_TEST_TMPDIR/work/src"
  cd "$BATS_TEST_TMPDIR/work" || return 1
  local runner=java
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then runner="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 "$runner" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaReference.java")
  header=$'key\towner\tkind\tsignature\tparameters\tsummary\treferenceLine\tcandidateLine\tstatus'
}

compare() {
  before=$(find . -type f -exec cksum {} + | sort)
  run --separate-stderr "${cli[@]}" src/views.tsv
  echo "$stderr" >&2
  [ "$before" = "$(find . -type f -exec cksum {} + | sort)" ]
  [ "$status" = "${1:-0}" ]
  [ "$stderr" = "${2:-}" ]
}

@test "only exact declarations share reference names and plain Javadoc; visibility and overloads differ" {
  printf '%s\n' 'package p; /** A <b>guide</b>. Second. */ public class A extends B implements C {' \
    'static { System.exit(1); } public A(int count) {}' 'public int lost = 42;' \
    '/** Read the' $' * µ\tvalue. More.\n * @see Hidden */ public int f(int value) { return value; }' \
    '/** Different. */ public int f(String text) { return 4; }' 'protected void calculate() {}' \
    'private void hide() {} class Inner { public int nested; } }' > src/ref.java
  printf '%s\n' 'package p; public class A extends B implements C {' 'public A(int n) {}' \
    '/** Not reference. */ public long f(String s) { return 1; }' 'public int f(int n) { return 0; }' \
    'public void calculate() {} }' > src/view.java
  printf 'one\tp.A\tref.java\tview.java\n' > src/views.tsv
  compare
  [ "$output" = "$header
one	p.A	type	public class A extends B implements C		A guide.	1	1	matched
one	p.A	constructor	public instance A(int)	count		2	2	matched
one	p.A	field	public instance int lost			3		reference-only
one	p.A	method	public instance int f(int)	value	Read the µ value.	6	4	matched
one	p.A	method	public instance int f(String)	text	Different.	7		reference-only
one	p.A	method	protected instance void calculate()			8		reference-only
one	p.A	method	public instance long f(String)				3	candidate-only
one	p.A	method	public instance void calculate()				5	candidate-only" ]
}

@test "reject wrong owners, ambiguous declarations and broken syntax per key; batch interfaces by identity" {
  printf 'package p; interface A extends B { int N = 3; void run(); }' > src/api.java
  printf 'package q; interface A {}' > src/wrong.java
  printf 'package p; interface A { void run(); void run(); }' > src/dup.java
  printf 'package p; interface A { void run( ; }' > src/bad.java
  printf 'x\tp.A\tapi.java\twrong.java\ny\tp.A\tbad.java\tapi.java\nz\tp.A\tapi.java\tdup.java\n' > src/views.tsv
  awk 'BEGIN {for(i=1;i<=7713;i++) print i "\tp.A\tapi.java\tapi.java"}' >> src/views.tsv
  compare
  expected=$(awk 'BEGIN {for(i=1;i<=7713;i++) {
    print i "\tp.A\ttype\tinterface A extends B\t\t\t1\t1\tmatched"
    print i "\tp.A\tfield\tpublic static int N\t\t\t1\t1\tmatched"
    print i "\tp.A\tmethod\tpublic instance void run()\t\t\t1\t1\tmatched"
  }}')
  [ "$output" = "$header
x	p.A							owner-mismatch
y	p.A							syntax
z	p.A							ambiguous
$expected" ]
}

@test "keep protected reference context but distinguish static from instance and varargs from arrays" {
  printf '%s\n' 'class A { /** Compute {@code hidden} now. */ protected void step(int a, int b) {}' \
    'public static int N; public void send(int... values) {} }' > src/ref.java
  printf '%s\n' 'class A { protected void step(int x, int y) {}' \
    'public int N; public void send(int[] v) {} }' > src/view.java
  printf 'k\tA\tref.java\tview.java\n' > src/views.tsv
  compare
  [ "$output" = "$header
k	A	type	class A			1	1	matched
k	A	method	protected instance void step(int,int)	a,b	Compute now.	1	1	matched
k	A	field	public static int N			2		reference-only
k	A	method	public instance void send(int...)	values		2		reference-only
k	A	field	public instance int N				2	candidate-only
k	A	method	public instance void send(int[])				2	candidate-only" ]
}

@test "reject symlinks and malformed UTF-8 without partial TSV" {
  printf 'class A {}' > src/a.java
  ln -s . src/link
  printf '\377' > src/bad.java
  for path in link/a.java bad.java; do
    printf 'ok\tA\ta.java\ta.java\nno\tA\ta.java\t%s\n' "$path" > src/views.tsv
    compare 2 "JavaReference: expected UTF-8 regular file without symlinks: src/$path"
    [ -z "$output" ]
  done
}
