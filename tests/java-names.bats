#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup_file() {
  cd "$BATS_FILE_TMPDIR" || return 1
  env -i PATH="${JAVA_HOME_17_X64:+$JAVA_HOME_17_X64/bin:}$PATH" HOME="$PWD" LC_ALL=C.UTF-8 \
    javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$PWD" -proc:none -d . "$BATS_TEST_DIRNAME"/../scripts/JavaName*.java
}

setup() {
  cd "$BATS_TEST_TMPDIR" || return 1
  export PATH="${JAVA_HOME_17_X64:+$JAVA_HOME_17_X64/bin:}$PATH"
  cli=(env -i PATH="$PATH" HOME="$PWD" LC_ALL=C.UTF-8 java -XX:-UsePerfData -Djava.io.tmpdir="$PWD"
    -cp "$BATS_FILE_TMPDIR" JavaNames)
  header=$'path\tgenerated\tfromUse\tfromType\tstatus'
  mkdir in
}

@test "only generated locals change; real names, text and lines stay" {
  cat > in/A.java <<'J'
class A {
   int f(java.util.List<String> kept, BPoint var1, int[] var2) { // var1
      for (int var3 = 0; var3 < 2; var3++) { kept.add("var3" + var3); }
      for (int var4 = 0; var4 < 2; var4++) { var2[0] += var4; }
      try { return var1.x; } catch (RuntimeException var5) { throw var5; }
   }
}
J
  run --separate-stderr "${cli[@]}" in out
  [ "$status$stderr" = 0 ]
  [ "$output" = "$header"$'\nA.java\t5\t3\t2\trenamed' ]
  sed -e '2s/BPoint var1, int\[\] var2/BPoint point, int[] ints/' -e '3s/var3\([ +)]\)/i\1/g;3s/var3++/i++/' -e '4s/var4/i/g;4s/var2/ints/' \
    -e '5s/var1/point/;5s/var5/exception/g' in/A.java > expected
  echo "// JavaNames: 5 local names here are inferred, see names.tsv" >> expected
  diff expected out/A.java
  [ "$(sed -n 2p out/names.tsv)" = $'A.java\t2\tvar1\tpoint\ttype' ]
}

@test "names never capture a field, an inherited field or another local" {
  cat > in/B.java <<'J'
class Base { int count = 7; }
class B extends Base {
   String text = "field";
   static int next() { return 3; }
   String mix(String var1, String var2, final Object var3) {
      int var4 = getCount();
      Runnable var5 = new Runnable() { String text2 = "in"; public void run() { String var1 = text2; System.out.print(var1 + var3); } };
      var5.run();
      { String var6 = "a"; var1 += var6; }
      { Integer var6 = 4; var1 += var6; }
      java.util.function.Function<String, String> var7 = var8 -> var8 + text + count;
      return var1 + var2 + var4 + var7.apply(text);
   }
   int getCount() { return count + 1; }
   public static void main(String[] var0) { new B().chain(); }
   void chain() { System.out.println(mix("p", "q", "r")); }
}
J
  "${cli[@]}" in out
  [ "$(grep -oE '\bvar[0-9]' out/B.java | sort | uniq -c | xargs)" = "2 var3" ]
  mkdir c1 c2
  javac -g:none -d c1 in/B.java
  javac -g:none -d c2 out/B.java
  # javac names captured-variable fields after the local, so only that spelling may differ.
  for d in c1 c2; do (cd $d && javap -p -c ./*.class | sed 's/val\$[A-Za-z0-9]*/val$/g') > $d.txt; done
  diff c1.txt c2.txt
  [ "$(java -cp c1 B)" = "$(java -cp c2 B)" ]
}

@test "a local used inside a class with unseen members keeps its name" {
  cat > Base.java <<'J'
class Base { protected String text = "FIELD", label = "LABEL"; void run() {} }
interface Constants { String text = "CONSTANT"; default void run() {} }
J
  cat > in/Capture.java <<'J'
class Capture {
   static void anonymous(String var0) { new Base() { void run() { System.out.println(var0); } }.run(); }
   static void local(String var0) { class In extends Base { void run() { System.out.println(var0); } } new In().run(); }
   static void constant(String var0) { class In implements Constants { public void run() { System.out.println(var0); } } new In().run(); }
   static void face(String var0) { new Constants() { public void run() { System.out.println(var0); } }.run(); }
   static String getLabel() { return "11"; }
   static void use() { String var0 = getLabel(); new Base() { void run() { class In { void go() { System.out.println(var0); } } new In().go(); } }.run(); }
   static void inner(String var0) { new Base() { void run() { class In { void go() { System.out.println(var0); } } new In().go(); } }.run(); }
   static void outer(String var0) { class In { void go() { new Base() { void run() { System.out.println(var0); } }.run(); } } new In().go(); }
   static void nested(String var0) { new Base() { void run() { Runnable r = () -> System.out.println(var0); r.run(); } }.run(); }
   static void lambda(String var0) { Runnable r = () -> System.out.println(var0); r.run(); }
   static void plain(String var0) { class In { void run() { System.out.println(var0); } } new In().run(); }
   static void argument(int var0) { new Thread("t" + var0) { public void run() { System.out.println("run"); } }.run(); }
   public static void main(String[] a) { anonymous("1"); local("2"); constant("3"); face("8"); inner("9"); outer("10"); use(); nested("4"); lambda("5"); plain("6"); argument(7); }
}
J
  run --separate-stderr "${cli[@]}" in out
  [ "$output" = "$header"$'\nCapture.java\t11\t0\t3\trenamed' ]
  [ "$(grep -c var0 out/Capture.java)" = 8 ]
  mkdir c1 c2
  javac -J-XX:-UsePerfData -proc:none -d c1 Base.java in/Capture.java
  javac -J-XX:-UsePerfData -proc:none -d c2 Base.java out/Capture.java
  [ "$(java -XX:-UsePerfData -cp c1 Capture | xargs)" = "1 2 3 8 9 10 11 4 5 6 run" ]
  [ "$(java -XX:-UsePerfData -cp c2 Capture | xargs)" = "1 2 3 8 9 10 11 4 5 6 run" ]
}

@test "a word that is not a variable never follows a rename" {
  cat > in/Roles.java <<'J'
import java.lang.annotation.*;
@Retention(RetentionPolicy.RUNTIME) @interface Ann { String var0() default "A"; String text() default "B"; }
enum Level { var0, text }
class var1 { static String who = "type"; public String toString() { return "var1"; } }
class Roles {
   static void key(String var0) {
      @Ann(var0 = "X") class In {}
      Ann ann = In.class.getAnnotation(Ann.class);
      System.out.println(ann.var0() + ann.text() + var0);
   }
   static void value() {
      final String var0 = "V";
      @Ann(var0 = var0, text = var0) class In {}
      Ann ann = In.class.getAnnotation(Ann.class);
      System.out.println(ann.var0() + ann.text());
   }
   static void label(Level level, int var0) {
      switch (level) { case var0: System.out.println("first" + var0); break; default: System.out.println("other" + var0); }
   }
   static void type(Object var1) {
      var1 made = new var1(); var1[] many = new var1[1]; java.util.List<var1> list = new java.util.ArrayList<var1>();
      System.out.println(made + var1.class.getName() + ((var1) made) + (made instanceof var1) + many.length + list.size() + var1);
   }
   public static void main(String[] a) { key("k"); value(); label(Level.var0, 1); label(Level.text, 2); type("t"); }
}
J
  run --separate-stderr "${cli[@]}" in out
  [ "$output" = "$header"$'\nRoles.java\t4\t0\t3\trenamed' ]
  grep -qF '@Ann(var0 = "X")' out/Roles.java
  grep -qE '@Ann\(var0 = (text[0-9]*), text = \1\)' out/Roles.java
  mkdir c1 c2
  javac -J-XX:-UsePerfData -proc:none -d c1 in/Roles.java
  javac -J-XX:-UsePerfData -proc:none -d c2 out/Roles.java
  [ "$(java -XX:-UsePerfData -cp c1 Roles | xargs)" = "XBk VV first1 other2 var1var1var1true10t" ]
  [ "$(java -XX:-UsePerfData -cp c2 Roles | xargs)" = "XBk VV first1 other2 var1var1var1true10t" ]
}

@test "views that cannot be proved are reported and not written" {
  printf 'class C { void f( }\n' > in/C.java
  printf 'class D { void f() { System.out.println(var1); } }\n' > in/D.java
  printf 'class E { int g(int real) { return real; } }\n' > in/E.java
  printf 'class F { \xff }\n' > in/F.java
  run --separate-stderr "${cli[@]}" in out
  [ "$status" = 0 ]
  [ "$output" = "$header"$'\nC.java\t0\t0\t0\tsyntax\nD.java\t0\t0\t0\tunchanged\nE.java\t0\t0\t0\tunchanged\nF.java\t0\t0\t0\tencoding' ]
  [ "$(cd out && echo *)" = "D.java E.java names.tsv" ]
  cmp in/E.java out/E.java
}

@test "usage errors leave files alone" {
  echo 'class A {}' > in/A.java
  mkdir out
  run --separate-stderr "${cli[@]}" in out
  [ "$status:$output:$stderr" = "2::JavaNames: output already exists: out" ]
  run --separate-stderr "${cli[@]}" in in/new
  [ "$status:$output:$stderr" = "2::JavaNames: output must be outside the input" ]
  run --separate-stderr "${cli[@]}" missing new
  [ "$status:$(echo ne*)" = "2:ne*" ]
  run --separate-stderr "${cli[@]}" --help
  [ "$status:$output" = "0:Usage: java JavaNames views-dir new-dir" ]
}

@test "names come from use, then type; real names and lines stay" {
  cat > in/A.java <<'J'
import java.util.*;
class BPoint { String getUnitName(){ return ""; } }
class A {
   private int size; List<String> names;
   A(int var1) { this.size = var1; }
   void setLimit(int var1) { size = var1 + limit(); }
   int limit() { return 1; }
   String join(BPoint var1, Map<String, Integer> kept) {
      String var2 = var1.getUnitName(); // var2 stays in comments
      Object var3 = kept.get("speed");
      for (int var4 = 0; var4 < size; var4++) { var2 = var2 + var4 + "var4"; }
      for (int var5 = 0; var5 < 2; var5++) { var2 += var5; }
      for (String var6 : names) var2 += var6;
      try { var2.trim(); } catch (RuntimeException var7) { throw var7; }
      return var2 + var3 + kept;
   }
}
J
  run --separate-stderr "${cli[@]}" in out
  [ "$status" = 0 ]
  [ "$stderr" = "" ]
  [ "$output" = "$header"$'\nA.java\t9\t8\t1\trenamed' ]
  grep -v '^// JavaNames:' out/A.java > actual
  sed -e 's/A(int var1) { this.size = var1/A(int size) { this.size = size/' \
    -e 's/setLimit(int var1) { size = var1/setLimit(int limit) { size = limit/' \
    -e 's/BPoint var1/BPoint point/' -e 's/String var2 = var1/String unitName = point/' \
    -e 's/Object var3/Object speedValue/' -e '/for (int var4/s/var2/unitName/g' \
    -e '/for (int var4/s/\bvar4\b\([^"]\)/i\1/g' -e '/for (int var5/s/var5/i/g' -e 's/var2 += /unitName += /' \
    -e '/String var6/s/var6/name/g' -e 's/var2.trim/unitName.trim/' -e 's/var7/exception/g' \
    -e 's/return var2 + var3/return unitName + speedValue/' in/A.java > expected
  diff expected actual
  grep -qxF $'A.java\t9\tvar2\tunitName\tuse' out/names.tsv
  grep -qxF $'A.java\t8\tvar1\tpoint\ttype' out/names.tsv
  [ "$(tail -1 out/A.java)" = "// JavaNames: 9 local names here are inferred, see names.tsv" ]
}

@test "where a value goes names it when its origin does not" {
  cat > in/G.java <<'J'
class G {
   int limit; void setSpeed(int n) {} void setUnits(String s, Object cx) {}
   int f(int[] var1, int var2, int var3, String var4, String var5) {
      int var6 = 0;
      while (var1[var2] > 0) { var6++; }
      this.limit = var3;
      setUnits(var4, null);
      { int var7 = 1; this.setSpeed(var7); }
      { int var7 = 2; int var8 = var7 + 1; return var8; }
   }
}
J
  "${cli[@]}" in out > /dev/null
  run cut -f3-5 out/names.tsv
  [ "$output" = $'old\tnew\torigin\nvar1\tints\ttype\nvar2\tindex\tuse\nvar3\tlimit\tuse\nvar4\tunits\tuse\nvar5\ttext\ttype\nvar6\tcount\tuse\nvar7\tspeed\tuse\nvar7\tintValue\ttype\nvar8\tresult\tuse' ]
}

@test "a parameter that is returned is not a result; a local is" {
  cat > in/G.java <<'J'
class G {
   Object clean(Object var1) { return var1; }
   Object make(Object[] all) { Object var1 = all[0]; return var1; }
   java.util.function.Function<Object, Object> same = (Object var1) -> { return var1; };
}
J
  "${cli[@]}" in out
  grep -q 'clean(Object object) { return object; }' out/G.java
  grep -q 'Object result = all\[0\]; return result;' out/G.java
  grep -q '(Object object) -> { return object; }' out/G.java
}

@test "a type never gives another generated name" {
  cat > in/H.java <<'J'
class H {
   static <var0> var0 id(var0 var1) { return var1; }
   static void two(Var var1, Var var2, VAR var3) { }
   static Object from(H h) { Object var4 = h.getVar(); return var4; }
   Object getVar() { return this; }
}
class Var { }
class VAR { }
J
  "${cli[@]}" in out
  run "${cli[@]}" out again
  [ "$status" = 0 ]
  tail -n +2 out/names.tsv | cut -f4 > new
  run grep -E '^var[0-9]*$' new
  [ "$status" = 1 ]
}

# Compares column 4 (new name) of names.tsv, one word per renamed local in file order.
names_are() { [ "$(tail -n +2 out/names.tsv | cut -f4 | xargs)" = "$1" ]; }

@test "a setter names its first argument only when the second is a context" {
  cat > in/S.java <<'J'
class S {
   void setWidth(int a, int b) {} void setUnits(String a, Object b) {}
   void column(int var1) { setWidth(var1, 20); }
   void none(String var1) { setUnits(var1, null); }
   void real(String var1, Context cx) { setUnits(var1, cx); }
   void generated(String var1, Context var2) { setUnits(var1, var2); }
   void constant(String var1) { setUnits(var1, Context.commit); }
}
interface Context { Context commit = null; }
J
  "${cli[@]}" in out
  names_are "intValue units units units context units"
}

@test "count is a counter; a cursor whose value is used is not" {
  cat > in/K.java <<'J'
class K {
   void read(int a) {}
   int counter(boolean go) { int var1 = 0; while (go) { var1++; } ++var1; return 0; }
   void cursor() { int var1 = 1; read(var1++); }
   void write(byte[] to) { int var1 = 1; to[var1++] = 0; to[--var1] = 0; }
}
J
  "${cli[@]}" in out
  names_are "count intValue index"
}

@test "a reused local with two destinations takes neither name" {
  cat > in/U.java <<'J'
class U {
   int low, high; void setWeek(int n) {} void setDay(int n) {}
   void reused(int[] from) { int var1 = from[0]; setWeek(var1); var1 = from[1]; setDay(var1); }
   void same(int[] from) { int var1 = from[0]; setWeek(var1); var1 = from[1]; setWeek(var1); }
   U(int var1) { this.low = var1; this.high = var1; }
}
J
  "${cli[@]}" in out
  names_are "intValue week low"
}

@test "a returned local is a result only when its type says little" {
  cat > in/R.java <<'J'
import java.util.*;
class Hidden { static class a { } }
class a { }
class QName { QName getResult() { return this; } }
class R {
   QName make() { QName var1 = new QName(); return var1; }
   QName[] all() { QName[] var1 = new QName[1]; return var1; }
   QName taken(QName qName) { QName var1 = new QName(); return var1; }
   QName told(QName q) { QName var1 = q.getResult(); return var1; }
   boolean flag() { boolean var1 = true; return var1; }
   byte[] bytes() { byte[] var1 = null; return var1; }
   long[] longs() { long[] var1 = null; return var1; }
   String text() { String var1 = ""; return var1; }
   Object object() { Object var1 = ""; return var1; }
   <T> T generic(T t0) { T var1 = t0; return var1; }
   Map.Entry<String, a> entry() { Map.Entry<String, a> var1 = null; return var1; }
   Hidden.a hidden() { Hidden.a var1 = null; return var1; }
   List<String> list() { ArrayList<String> var1 = new ArrayList<>(); return var1; }
   StringBuilder builder() { StringBuilder var1 = new StringBuilder(); return var1; }
}
J
  "${cli[@]}" in out
  names_are "qName qNames result result result bytes result result result result entry result result result"
}

@test "a type whose name is a keyword gives a word, not a numbered keyword" {
  cat > in/W.java <<'J'
class W { void f(Double var1, Boolean var2, BBoolean var3, Package var4, Long[] var5, double var6) { } }
J
  "${cli[@]}" in out
  names_are "doubleValue flag flag2 packageValue longs doubleValue2"
}

@test "field prefixes, constants and plurals are spelled as locals" {
  cat > in/P.java <<'J'
class Entry { } class Box { }
class P {
   static final int MAX_VALUE = 1; int f_nodeId, f_x, odd_Name; Entry[] entries; Box[] boxes; P[] series;
   void names() { int var1 = P.MAX_VALUE; int var2 = this.f_nodeId; int var3 = this.f_x; int var4 = this.odd_Name; }
   void types(Entry[] var1, Box[] var2) { }
   void each() { for (Entry var1 : entries) { } for (Box var2 : boxes) { } for (P var3 : series) { } }
}
J
  "${cli[@]}" in out
  names_are "maxValue nodeId intValue odd_Name entries boxes entry box p"
}

@test "a stepped local that the loop condition reads is an index; one it ignores is a count" {
  cat > in/F.java <<'J'
class F {
   F next; F at(int i) { return this; } int size() { return 2; }
   int position(F to) { int var1 = 0; for (int i = size(); var1 < i; var1++) { if (at(var1) == to) return var1; } return -1; }
   int length() { int var1 = 0; for (F f = this; f != null; var1++) { f = f.next; } return var1; }
}
J
  "${cli[@]}" in out
  names_are "index count"
}

@test "a value cast for two different setters takes neither name" {
  cat > in/G.java <<'J'
class G {
   void setHeader(String s) {} void setTime(Long l) {}
   void any(int field, Object var2) { if (field == 0) setHeader((String)var2); else setTime((Long)var2); }
   void one(Object var1) { setHeader((String)var1); }
}
J
  "${cli[@]}" in out
  names_are "object header"
}

@test "object never replaces a type that says more" {
  cat > in/O.java <<'J'
class Period { } class O {
   Object readObject() { return null; } void setObject(Period p) {}
   void read() { Period var1 = (Period)readObject(); }
   void write(Period var1) { setObject(var1); }
}
J
  "${cli[@]}" in out
  names_are "period period"
}
