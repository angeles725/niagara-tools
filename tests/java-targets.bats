#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup_file() {
  cd "$BATS_FILE_TMPDIR" || return 1
  env -i PATH="${JAVA_HOME_17_X64:+$JAVA_HOME_17_X64/bin:}$PATH" HOME="$PWD" LC_ALL=C.UTF-8 \
    javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$PWD" -J-Duser.home="$PWD" -proc:none -d . \
    "$BATS_TEST_DIRNAME"/../scripts/Java{Hierarchy,Flow,Targets}.java
}

setup() {
  cd "$BATS_TEST_TMPDIR" || return 1
  cli=(env -i PATH="${JAVA_HOME_17_X64:+$JAVA_HOME_17_X64/bin:}$PATH" HOME="$PWD" LC_ALL=C.UTF-8
    java -XX:-UsePerfData -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" -cp "$BATS_FILE_TMPDIR")
  header=$'key\towner\tcall\tarity\ttarget\tmethodLine\tstatus'
}

index() {
  "${cli[@]}" JavaHierarchy views.tsv > hierarchy.tsv
  "${cli[@]}" JavaFlow views.tsv > calls.tsv
}

check() {
  local before
  before=$(cksum ./*.tsv ./*.java)
  run --separate-stderr "${cli[@]}" JavaTargets views.tsv hierarchy.tsv calls.tsv
  [ "$before" = "$(cksum ./*.tsv ./*.java)" ]
  [ "$status" = "$1" ]
  [ "$stderr" = "${3:-}" ]
  [ "$output" = "$2" ]
}

@test "one hint per this signature; count all declarations, not just callers" {
  printf 'b\tp.Base\tb.java\nc\tp.C\tc.java\n' > views.tsv
  printf '%s\n' 'package p; abstract class Base {' 'public void set(int n){}' \
    'protected abstract void inherited();' 'private void hidden(){}' 'void mix(int x){} }' > b.java
  printf '%s\n' 'package p; abstract class C extends Base {' '  void set(){}' \
    'private void µ(){}' 'void f(int x){} void f(String x){}' 'void v(){} void v(int... x){}' \
    'public void run(){ set(); this.set(); set(); set(); set(42); µ(); f(1); v(); v(2);' \
    'inherited(); hidden(); other.only(); missing(); mix(1); shortCall(); }' \
    'void mix(String x){}' 'void shortCall(){} void shortCall(int x, int... rest){}' \
    'class N { void missing(){} } }' > c.java
  index
  check 0 "$header
c	p.C	set	0	c	2:3	unique
c	p.C	set	1	b	2:1	unique
c	p.C	µ	0	c	3:1	unique
c	p.C	f	1			ambiguous
c	p.C	v	0			varargs
c	p.C	v	1			varargs
c	p.C	inherited	0	b	3:1	unique
c	p.C	hidden	0			inaccessible
c	p.C	missing	0			missing
c	p.C	mix	1			ambiguous
c	p.C	shortCall	0	c	9:1	unique"
}

@test "cycles and package boundaries block links even after diagnostic saturation" {
  awk 'BEGIN {for(i=1;i<=120;i++) print "class Bad { int x = ; }"}' > bad.java
  printf 'package p; public class A { void local(){} }' > a.java
  printf 'package q; public class B extends p.A {}' > b.java
  printf 'package p; class C extends q.B { public void run(){ local(); } }' > c.java
  printf 'class D extends D { public void run(){ run(); } }' > d.java
  printf 'e\tBad\tbad.java\na\tp.A\ta.java\nb\tq.B\tb.java\nc\tp.C\tc.java\nd\tD\td.java\n' > views.tsv
  index
  check 0 "$header
c	p.C	local	0			inaccessible
d	D	run	0			cycle"
}

@test "late wrong owners and malformed arity give no partial hints" {
  printf 'c\tC\tc.java\n' > views.tsv
  printf 'class C extends Other { public void run(){ run(); } }' > c.java
  index
  printf 'c\tC\trun\t1:25\t1\tthis\trun\t-1\t\tplain\tcall\n' >> calls.tsv
  check 2 '' 'JavaTargets: invalid calls'
  printf 'c\tWrong\tproperty\tx\t1\t\tdeclared\n' >> hierarchy.tsv
  check 2 '' 'JavaTargets: invalid hierarchy'
  index
  printf 'class C extends Stale { public void run(){ run(); } }' > c.java
  check 2 '' 'JavaTargets: invalid hierarchy'
  index
  printf 'class C extends Stale { public void moved(){ run(); } }' > c.java
  check 2 '' 'JavaTargets: invalid calls'
}
