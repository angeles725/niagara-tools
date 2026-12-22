#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  mkdir -p "$BATS_TEST_TMPDIR/work/src"
  cd "$BATS_TEST_TMPDIR/work" || return 1
  local runner=java
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then runner="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 "$runner" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaFlow.java")
  header=$'key\towner\tmethod\tmethodLine\tline\treceiver\tcall\tarity\tslot\tcontext\tstatus'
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

@test "help describes syntax-only inputs; missing manifest reports usage" {
  usage='Usage: java scripts/JavaFlow.java MANIFEST.tsv
UTF-8 tabs, no header: unique key, qualified owner, relative .java path.
Print Java 8 method calls and nearest if context as TSV (syntax only).'
  run --separate-stderr "${cli[@]}" --help
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "$output" = "$usage" ]
  run --separate-stderr "${cli[@]}"
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = "JavaFlow: $usage" ]
}

@test "UTF-8 package names match the manifest without pretty-print escaping" {
  printf '%s\n' 'package p.µ; class A {' 'public void f(){ get(this); getInt(this.x); } }' > src/a.java
  printf 'k\tp.µ.A\ta.java\n' > src/views.tsv
  check
  [ "$output" = "$header
k	p.µ.A	f	2:1	2	this	get	1		plain	call
k	p.µ.A	f	2:1	2	this	getInt	1	x	plain	call" ]
}

@test "nearest if context, nested calls and only direct slot spellings, no values" {
  printf '%s\n' 'package p; class C {' '  public void run() {' '    if (getBoolean(inA)) {' \
    '      if (ok(this.get(this.µ))) out.set(inA, "private");' '      else set(inA, v, null);' \
    '      setDouble(out, calc(), null);' '    } else super.get(inA);' \
    '    getValue(inA); get(other.inA); get("secret"); obj.out.get(inA);' \
    '    factory().send(); this.set(inA);' '  } }' > view.java
  printf 'k\tp.C\t../view.java\n' > src/views.tsv
  check
  [ "$output" = "$header
k	p.C	run	2:3	3	this	getBoolean	1	inA	if-test:3	call
k	p.C	run	2:3	4	this	ok	1		if-test:4	call
k	p.C	run	2:3	4	this	get	1	µ	if-test:4	call
k	p.C	run	2:3	4	out	set	2		then:4	call
k	p.C	run	2:3	5	this	set	3	inA	else:4	call
k	p.C	run	2:3	6	this	setDouble	3	out	then:3	call
k	p.C	run	2:3	6	this	calc	0		then:3	call
k	p.C	run	2:3	7	super	get	1		else:3	call
k	p.C	run	2:3	8	this	getValue	1		plain	call
k	p.C	run	2:3	8	this	get	1		plain	call
k	p.C	run	2:3	8	this	get	1		plain	call
k	p.C	run	2:3	8	?	get	1		plain	call
k	p.C	run	2:3	9	?	send	0		plain	call
k	p.C	run	2:3	9	this	factory	0		plain	call
k	p.C	run	2:3	9	this	set	1		plain	call" ]
}

@test "direct visible methods only; same-line overloads stay distinct" {
  printf '%s\n' 'class C { static { System.exit(1); } int x = init(); public C(){ ctor(); }' \
    'public void f(){ a(); } protected void f(int i){ a(); }' \
    'public void g(){ Runnable r = () -> hidden(); class L { void h(){ nope(); } }' \
    'new C(arg()){ public void h(){ nope(); } }; }' 'private void h(){ nope(); } void p(){ nope(); }' \
    'class N { public void h(){ nope(); } } }' 'interface I {' 'default void g(){ hit(); } }' > src/c.java
  printf 'c\tC\tc.java\ni\tI\tc.java\n' > src/views.tsv
  check
  [ "$output" = "$header
c	C	f	2:1	2	this	a	0		plain	call
c	C	f	2:25	2	this	a	0		plain	call
c	C	g	3:1	4	this	arg	0		plain	call
i	I	g	8:1	8	this	hit	0		plain	call" ]
}

@test "saturated diagnostics, Java 8 syntax and owner failures do not mask later batches" {
  awk 'BEGIN {for(i=1;i<=120;i++) print "class C { int x = ; }"}' > src/errors.java
  printf 'class C { public void f(){ hit(); } void bad( }' > src/bad.java
  printf 'class C { public void f(){ hit(); } } class C {}' > src/dup.java
  printf 'interface I { private void f(){ hit(); } }' > src/new.java
  printf 'class C {}' > src/c.java
  printf 'class End {\npublic void f(){ hit(); } }' > src/end.java
  printf 'e\tC\terrors.java\nb\tC\tbad.java\nd\tC\tdup.java\nn\tI\tnew.java\nw\tp.C\tc.java\n' > src/views.tsv
  awk 'BEGIN {for(i=1;i<=15000;i++) print i "\tC\tc.java"}' >> src/views.tsv
  printf 'z\tEnd\tend.java\n' >> src/views.tsv
  check
  expected=$(awk 'BEGIN {for(i=1;i<=15000;i++) print i "\tC\t\t\t\t\t\t\t\t\tempty"}')
  [ "$output" = "$header
e	C									syntax
b	C									syntax
d	C									ambiguous
n	I									syntax
w	p.C									owner-mismatch
$expected
z	End	f	2:1	2	this	hit	0		plain	call" ]
}

@test "invalid manifest or late symlink / malformed UTF-8 yields no TSV" {
  printf 'class A { public void f(){ hit(); } }' > src/a.java
  ln -s . src/link
  printf '\377' > src/bad.java
  for path in link/a.java bad.java; do
    awk 'BEGIN {for(i=1;i<=128;i++) print i "\tA\ta.java"}' > src/views.tsv
    printf 'no\tA\t%s\n' "$path" >> src/views.tsv
    check 2 "JavaFlow: expected UTF-8 regular file without symlinks: src/$path"
  done
  for row in $'no\tclass\ta.java' $'ok\tA\ta.java' $'no\tA\t/absolute.java'; do
    printf 'ok\tA\ta.java\n%s\n' "$row" > src/views.tsv
    check 2 'JavaFlow: row 2: expected unique key, owner and relative .java path'
  done
}
