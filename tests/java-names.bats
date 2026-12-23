#!/usr/bin/env bats
# shellcheck disable=SC2154  # run --separate-stderr
bats_require_minimum_version 1.5.0

setup_file() {
  cd "$BATS_FILE_TMPDIR" || return 1
  env -i PATH="${JAVA_HOME_17_X64:+$JAVA_HOME_17_X64/bin:}$PATH" HOME="$PWD" LC_ALL=C.UTF-8 \
    javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$PWD" -proc:none -d . "$BATS_TEST_DIRNAME"/../scripts/JavaNames.java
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
  run ! grep -E '\bvar[0-9]' out/B.java
  mkdir c1 c2
  javac -g:none -d c1 in/B.java
  javac -g:none -d c2 out/B.java
  # javac names captured-variable fields after the local, so only that spelling may differ.
  for d in c1 c2; do (cd $d && javap -p -c ./*.class | sed 's/val\$[A-Za-z0-9]*/val$/g') > $d.txt; done
  diff c1.txt c2.txt
  [ "$(java -cp c1 B)" = "$(java -cp c2 B)" ]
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
