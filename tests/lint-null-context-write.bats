#!/usr/bin/env bats
# Tests for lint-null-context-write.sh — null Context skips audit + grants BPermissions.all.
# [ev: retro 2026-09-19-security-model]
setup() {
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-null-context-write.sh"
  mkdir -p "$TMPDIR_T/M/src"
}
teardown() { rm -rf "$TMPDIR_T"; }

@test "NCW-usage: no arg exits 3" { run "$L"; [ "$status" -eq 3 ]; }

@test "NCW1: a write with a real Context is clean" {
  printf 'class A { void f(Context cx){ parent.set(prop, val, cx); } }\n' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [[ "$output" != *"WARN"* ]]
}
@test "NCW2: set(...,null) is flagged (WARN)" {
  printf 'class A { void f(){ parent.set(prop, val, null); } }\n' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [[ "$output" == *"WARN"* ]]; [[ "$output" == *"lint-null-context-write"* ]]
  # Named mutation: drop the ,null match -> NCW2 WARN vanishes.
}
@test "NCW3: invoke(...,null) is flagged (WARN)" {
  printf 'class A { void f(){ comp.invoke(act, arg, null); } }\n' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [[ "$output" == *"WARN"* ]]
}

@test "NCW-finderr: an unreadable sub-directory is an env error (exit 3, named on stderr), never a clean pass (audit A0)" {
  # Mutation: NCW-finderr -- ignoring the find exit status skips the unreadable directory's files and exits 0.
  # [ev: issue #226 R3-find-error-still-fail-open]
  mkdir -p "$TMPDIR_T/M/src/locked"
  printf '%s\n' 'class A {}' > "$TMPDIR_T/M/src/locked/A.java"
  chmod 000 "$TMPDIR_T/M/src/locked"
  if [ -r "$TMPDIR_T/M/src/locked" ]; then chmod 755 "$TMPDIR_T/M/src/locked"; skip "running as root: chmod 000 does not block reads"; fi
  run "$L" "$TMPDIR_T/M"
  chmod 755 "$TMPDIR_T/M/src/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"locked"* ]]
}

# --- BQL with no caller Context (register C19, ord Δ1): a bql: ORD resolved with get(base) / resolve(base),
# get() / resolve() or a null Context runs with no user, so the query sees every component, permissions included
# (BOrd.java:90-107 pass a null Context; corpus B1237 §1237.7 rule 4). Comments are stripped without reading
# string or char literals as comments. [ev: retro n4-course-drivers-bql-ords-files Δ1]
@test "NCW-bql1: BOrd.make(\"bql:...\").get(base) with one argument WARNs" {
  printf '%s\n' 'class A { BITable<?> q() {' \
    '  return (BITable<?>) BOrd.make("station:|slot:/|bql:select * from control:NumericPoint").get(Sys.getStation());' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:2"*"bql"*"Context"* ]]
}
@test "NCW-bql2: a multi-line statement ending in .get(base, null) or a bare .get() WARNs" {
  printf '%s\n' 'class A { void q() {' '  Object t = BOrd.make(' '      "bql:select name from baja:Folder")' \
    '      .get(base, null);' '  Object u = BOrd.make("bql:select *").get();' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:3"*"bql"* ]]
  [[ "$output" == *"A.java:5"*"bql"* ]]
}
@test "NCW-bql-ok: get(base, cx), resolve(base, cx).get() and a -wb part are clean" {
  printf '%s\n' 'class A { void q(Context cx) {' \
    '  Object t = BOrd.make("bql:select *").get(base, cx);' \
    '  Object u = BOrd.make("bql:select *").resolve(base, cx).get();' '} }' > "$TMPDIR_T/M/src/A.java"
  mkdir -p "$TMPDIR_T/M/src/Foo-wb/src"
  printf '%s\n' 'class W { Object t = BOrd.make("bql:select *").get(base); }' > "$TMPDIR_T/M/src/Foo-wb/src/W.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [ -z "$output" ]
}
@test "NCW-literal: a // inside a string does not hide a null-Context write after it" {
  printf '%s\n' 'class A { void f(){ String u = "http://h"; parent.set(prop, val, null); }' \
    '  String s = "c.set(a, b, null)"; }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:1"*"null-Context write"* ]]
  [[ "$output" != *"A.java:2"* ]]   # a write quoted inside a string literal is not code
}
@test "NCW-comment: a write in a comment is not reported" {
  printf '%s\n' 'class A {' '  // parent.set(prop, val, null);' '  /* comp.invoke(act, arg, null); */' '}' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [ -z "$output" ]
}
@test "NCW-wb-write: a -wb part is skipped: Workbench client code, the session carries the user" {
  mkdir -p "$TMPDIR_T/M/src/Foo-wb/src" "$TMPDIR_T/M/src/Foo-rt/src"
  printf '%s\n' 'class W { void f(){ comp.invoke(act, arg, null); comp.set(p, v); } }' \
    | tee "$TMPDIR_T/M/src/Foo-wb/src/W.java" > "$TMPDIR_T/M/src/Foo-rt/src/W.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"Foo-rt/src/W.java:1"*"null-Context write"* ]]
  [[ "$output" != *"Foo-wb"* ]]
}
@test "NCW-bql-unrelated: a one-argument get outside the ORD chain does not WARN when the ORD gets (base, cx)" {
  printf '%s\n' 'class A { void q(Context cx) {' \
    '  Object t = BOrd.make("bql:select " + "*").get(base, cx) == null ? params.get("x") : null;' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]; [ -z "$output" ]
}
# --- issue #293: resolve is judged like get; the null-Context check stays inside the call's own parentheses.
@test "NCW-bql-resolve: resolve(base) and resolve() WARN (issue #293)" {
  printf '%s\n' 'class A { void q() {' '  OrdTarget t = BOrd.make("bql:select *").resolve(base);' \
    '  OrdTarget u = BOrd.make("bql:select *").resolve();' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:2"*"bql"* ]]
  [[ "$output" == *"A.java:3"*"bql"* ]]
}
@test "NCW-bql-null-scope: a null after the get call closes is clean, a null last argument still WARNs (issue #293)" {
  printf '%s\n' 'class A { void q(Context cx) {' '  foo(BOrd.make("bql:select *").get(base, cx), null);' \
    '  Object t = BOrd.make("bql:select *").get(base(a, b), null);' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" != *"A.java:2"* ]]
  [[ "$output" == *"A.java:3"*"bql"* ]]
}
@test "NCW-stmt: a multi-line write and a (Context) null WARN at the call's line; a null outside the write's own arguments is clean (truth audit T2)" {
  # Mutation: NCW-stmt -- matching the write on one line misses c.set(p,\n v,\n null) and (Context) null
  printf '%s\n' 'class A { void f() {' '  c.set(p,' '      BDouble.make(2),' '      null);' \
    '  c.set(p, BDouble.make(2), (Context) null);' '  a.set(p, v); b.foo(x, null);' '  c.set(p, foo(x, null));' '} }' > "$TMPDIR_T/M/src/A.java"
  run "$L" "$TMPDIR_T/M"; [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:2  null-Context write: c.set(p,"* ]]
  [[ "$output" == *"A.java:5  null-Context write: c.set(p, BDouble.make(2), (Context) null);"* ]]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 2 ]
}

@test "NCW-symroot: a symlinked module root is walked like find -H, never a silent clean pass (issue #329)" {
  # Mutation: NCW-symroot -- os.Lstat instead of os.Stat on the root in go/internal/lint/walk.go Walk lists no file and exits 0.
  printf 'class A { void f(){ parent.set(prop, val, null); } }\n' > "$TMPDIR_T/M/src/A.java"
  ln -s "$TMPDIR_T/M" "$TMPDIR_T/link"
  run "$L" "$TMPDIR_T/link"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"*"lint-null-context-write"*"$TMPDIR_T/link/src/A.java:1"* ]]
}

@test "NCW-seed: rt code seeding its own child from constants is clean; the same write from a parameter or in a servlet WARNs" {
  # Mutation: NCW-seed -- dropping the station-internal seed check WARNs child.set(p, BString.make(LABELS[n]), null) again.
  # [ev: issue #459 null-context-write; my-module BChiDashboardService.java:274]
  printf '%s\n' 'class B extends BComponent {' '  void started() {' '    for (int n = 0; n < 6; n++) {' \
    '      BComponent child = (BComponent) get("P" + n);' '      child.set(child.getProperty("label"), BString.make(LABELS[n]), null);' \
    '    }' '  }' '  void put(String v) {' '    BComponent child = (BComponent) get("a");' \
    '    child.set(child.getProperty("label"), BString.make(v), null);' '  }' '}' > "$TMPDIR_T/M/src/B.java"
  printf '%s\n' 'class S extends BWebServlet {' '  void doPost(WebOp op) {' '    BComponent child = (BComponent) get("a");' \
    '    child.set(child.getProperty("label"), BString.make("k"), null);' '  }' '}' > "$TMPDIR_T/M/src/S.java"
  run "$L" "$TMPDIR_T/M"
  [ "$status" -eq 0 ]
  [[ "$output" != *"B.java:5 "* ]]
  [[ "$output" == *"B.java:10  null-Context write"* ]]
  [[ "$output" == *"S.java:4  null-Context write"* ]]
}

# --- issue #1263: writes that carry no Context at all (do<Action> with no Context, request handler, thread body) ---

_nc() { mkdir -p "$TMPDIR_T/M/src"; cat > "$TMPDIR_T/M/src/$1.java"; }

@test "NCW-nc1: add, remove and a generated setter in a do<Action> with no Context WARN; with a Context they are clean" {
  _nc A <<'JAVA'
public class A extends BComponent {
  public void doSync() {
    parent.add("n", new BFolder());
    parent.remove(slot);
    comp.setX(1);
  }
  public void doOk(Context cx) {
    parent.add("n", new BFolder(), Flags.NONE, null, cx);
    comp.setX(1);
  }
}
JAVA
  run "$L" "$TMPDIR_T/M/src"
  [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:3  no-Context write in doSync(), a do<Action> with no Context parameter: parent.add(\"n\", new BFolder());"* ]]
  [[ "$output" == *"A.java:4  no-Context write in doSync(), a do<Action> with no Context parameter: parent.remove(slot);"* ]]
  [[ "$output" == *"A.java:5  no-Context write in doSync(), a do<Action> with no Context parameter: comp.setX(1);"* ]]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 3 ]
  run "$L" --strict "$TMPDIR_T/M/src"
  [ "$status" -eq 1 ]
}

@test "NCW-nc2: a collection, a servlet response and an atomic are no component" {
  _nc A <<'JAVA'
public class A extends BComponent {
  private final List<String> names = new ArrayList<>();
  private AtomicBoolean running;
  public void doSync(HttpServletResponse resp) {
    names.add(0, "a");
    names.remove(x);
    running.set(true);
    resp.setStatus(200);
  }
}
JAVA
  run "$L" --strict "$TMPDIR_T/M/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NCW-nc3: a task given to an executor or a thread WARNs; a forEach lambda and a task with a Context do not" {
  _nc A <<'JAVA'
public class A extends BComponent {
  void kick(Context cx) {
    executor.submit(() -> comp.setX(1));
    executor.execute(() -> comp.set(p, v, cx));
    list.forEach(o -> comp.setX(1));
    new Thread(new Runnable() {
      public void run() { comp.invoke(act, arg); }
    }).start();
  }
}
JAVA
  run "$L" "$TMPDIR_T/M/src"
  [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:3  no-Context write in a task given to submit(): "* ]]
  [[ "$output" == *"A.java:7  no-Context write in run(), a thread body: "* ]]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 2 ]
}

@test "NCW-nc4: this, an own child and a '// null-context-ok: <reason>' line are no row; a bare marker is" {
  _nc A <<'JAVA'
public class A extends BComponent {
  public void doSeed() {
    this.add("n", new BFolder());
    setX(1);
    BComponent child = (BComponent) get("a");
    child.setZ(3);
    // null-context-ok: a one-time import by the operator, audited by the caller
    comp.setY(2);
    // null-context-ok:
    comp.setW(4);
  }
}
JAVA
  run "$L" "$TMPDIR_T/M/src"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 1 ]
  [[ "$output" == *"A.java:10  no-Context write in doSeed(), a do<Action> with no Context parameter: comp.setW(4);"* ]]
}
