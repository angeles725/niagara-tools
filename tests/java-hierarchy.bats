#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  mkdir -p "$BATS_TEST_TMPDIR/work/src"
  cd "$BATS_TEST_TMPDIR/work" || return 1
  local runner=java
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then runner="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 "$runner" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaHierarchy.java")
  header=$'key\towner\tkind\tname\tline\ttarget\tstatus'
}

check() {
  before=$(find . -type f -exec cksum {} + | sort)
  run --separate-stderr "${cli[@]}" src/views.tsv
  echo "$stderr" >&2
  [ "$before" = "$(find . -type f -exec cksum {} + | sort)" ]
  [ "$status" = "${1:-0}" ]
  [ "$stderr" = "${2:-}" ]
  if [ "$status" != 0 ]; then [ -z "$output" ]; fi
}

@test "match direct syntax across the manifest; only declared public static slots, no execution or writes" {
  printf '%s\n' 'package p; import q.I; import r.*;' 'class Child extends' \
    '  q.Base<String> implements I<X>, Local, Remote, Missing {' \
    'static { System.exit(1); } public static final Property µ = null;' \
    'static public javax.baja.sys.Action go;' 'public static Topic ready;' \
    'static Property hidden; public Property instance; public static other.Topic unrelated; public static Action<T> generic;' \
    'class Inner { public static Action nested; } }' > child.java
  printf 'package q; class Base<T> extends Object {} interface I<T> {}' > src/q.java
  printf 'package p; interface Local extends q.I<String> {}' > src/local.java
  printf 'package r; interface Remote {}' > src/remote.java
  printf 'package s; interface Missing {}' > src/other.java
  printf 'c\tp.Child\t../child.java\nb\tq.Base\tq.java\ni\tq.I\tq.java\nl\tp.Local\tlocal.java\nr\tr.Remote\tremote.java\ns\ts.Missing\tother.java\n' > src/views.tsv
  check
  [ "$output" = "$header
c	p.Child	type	Child	2		ok
c	p.Child	extends	q.Base	3	b	qualified
c	p.Child	implements	I	3	i	import
c	p.Child	implements	Local	3	l	package
c	p.Child	implements	Remote	3	r	wildcard
c	p.Child	implements	Missing	3		unresolved
c	p.Child	property	µ	4		declared
c	p.Child	action	go	5		declared
c	p.Child	topic	ready	6		declared
b	q.Base	type	Base	1		ok
b	q.Base	extends	Object	1		unresolved
i	q.I	type	I	1		ok
l	p.Local	type	Local	1		ok
l	p.Local	implements	q.I	1	i	qualified
r	r.Remote	type	Remote	1		ok
s	s.Missing	type	Missing	1		ok" ]
}

@test "no links to duplicates, conflicting imports, invalid targets or shadowed names" {
  printf '%s\n' 'import a.*; import b.*; import a.X; import b.X; import absent.Y; import static a.S;' \
    'class C extends a.D implements X, W, Y, S, Bad, Wrong, Many {}' > src/c.java
  printf 'package a; class D {} interface W {} interface X {} interface Y {} interface S {}' > src/a.java
  printf 'package b; interface W {}' > src/b.java
  printf 'class Bad extends C { public static Action x; void f( }' > src/bad.java
  printf 'class Many extends C {} class Many {}' > src/many.java
  printf 'c\tC\tc.java\nd\ta.D\ta.java\ne\ta.D\ta.java\nx\ta.X\ta.java\na\ta.W\ta.java\nb\tb.W\tb.java\ny\ta.Y\ta.java\nf\tBad\tbad.java\ng\tWrong\ta.java\nh\tMany\tmany.java\n' > src/views.tsv
  printf 's\ta.S\ta.java\n' >> src/views.tsv
  check
  [ "$output" = "$header
c	C	type	C	2		ok
c	C	extends	a.D	2		ambiguous
c	C	implements	X	2		ambiguous
c	C	implements	W	2		ambiguous
c	C	implements	Y	2		unresolved
c	C	implements	S	2		unresolved
c	C	implements	Bad	2		unresolved
c	C	implements	Wrong	2		unresolved
c	C	implements	Many	2		unresolved
d	a.D	type	D	1		ok
e	a.D	type	D	1		ok
x	a.X	type	X	1		ok
a	a.W	type	W	1		ok
b	b.W	type	W	1		ok
y	a.Y	type	Y	1		ok
f	Bad	type				syntax
g	Wrong	type				owner-mismatch
h	Many	type				ambiguous
s	a.S	type	S	1		ok" ]
}

@test "15k occurrences: forward links survive batches; syntax errors never become targets" {
  printf 'class First extends Last implements Broken {}' > src/first.java
  printf 'class Pad {}' > src/pad.java
  printf 'class Last {}' > src/last.java
  printf 'class Broken { void f( }' > src/broken.java
  awk 'BEGIN {for(i=1;i<=120;i++) print "class Invalid" i " { int a = ; }"}' > src/errors.java
  printf 'f\tFirst\tfirst.java\n' > src/views.tsv
  awk 'BEGIN {for(i=1;i<=15000;i++) print i "\tPad\tpad.java"}' >> src/views.tsv
  printf 'l\tLast\tlast.java\ne\tInvalid1\terrors.java\nb\tBroken\tbroken.java\n' >> src/views.tsv
  check
  expected=$(awk 'BEGIN {for(i=1;i<=15000;i++) print i "\tPad\ttype\tPad\t1\t\tok"}')
  [ "$output" = "$header
f	First	type	First	1		ok
f	First	extends	Last	1	l	package
f	First	implements	Broken	1		unresolved
$expected
l	Last	type	Last	1		ok
e	Invalid1	type				syntax
b	Broken	type				syntax" ]
}

@test "reject malformed rows, duplicate keys, absolute paths, symlinks and malformed UTF-8 without TSV" {
  printf 'class A {}' > src/a.java
  ln -s . src/link
  printf '\377' > src/bad.java
  for path in link/a.java bad.java; do
    printf 'ok\tA\ta.java\nno\tA\t%s\n' "$path" > src/views.tsv
    check 2 "JavaHierarchy: expected UTF-8 regular file without symlinks: src/$path"
  done
  for row in $'key\tA' $'ok\tA\ta.java' $'no\tA\t/absolute.java'; do
    printf 'ok\tA\ta.java\n%s\n' "$row" > src/views.tsv
    check 2 'JavaHierarchy: row 2: expected unique key, owner and relative .java path'
  done
}
