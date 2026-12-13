truth: a com.tridium use is recorded when the module README names its qualified name (a wildcard import: its package); a fully
qualified use in code is a row too, an import or a call inside a comment or a string is none, srcTest/ is not read, and every
reflection form of the list gets a row (Class.forName, loadClass, getDeclaredMethod, getDeclaredField, getDeclaredConstructor,
setAccessible, getMethod with an argument; a no-argument getMethod() is not one).
-- args --
@DIR@/m
-- want --
exit 0
INFO  api-package  com.tridium.fox  1 import
INFO  api-package  com.tridium.util  1 import
INFO  api-package  javax.baja.sys  1 import
ADVISORY  api-tridium  @DIR@/m/m-rt/src/com/x/B.java:2  com.tridium.fox.* is private API; the module README records it
ADVISORY  api-tridium  @DIR@/m/m-rt/src/com/x/B.java:3  com.tridium.util.ContextThread is private API; the module README does not record it
ADVISORY  api-tridium  @DIR@/m/m-rt/src/com/x/B.java:8  com.tridium.sys.Foo is private API; the module README does not record it
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:9  Class.forName(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:10  .loadClass(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:11  .getDeclaredMethod(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:12  .getDeclaredField(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:13  .getDeclaredConstructor(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:14  .setAccessible(
ADVISORY  api-reflection  @DIR@/m/m-rt/src/com/x/B.java:15  .getMethod(
INFO  api-deprecated  not checked: no --version
SUMMARY  api-inventory  imports=3 packages=3 tridium=3 (not in README: 2) deprecated=not checked reflection=7
-- stderr --
-- m/README.md --
Private API used: com.tridium.fox (the Fox session), recorded for the upgrade review.
-- m/m-rt/src/com/x/B.java --
package com.x;
import com.tridium.fox.*;
import com.tridium.util.ContextThread;
import javax.baja.sys.Sys; // import com.tridium.no.Comment;
public class B {
  String s = "Class.forName(";
  // Class.forName("x");
  com.tridium.sys.Foo foo;
  void f(java.lang.reflect.Method m) throws Exception { Class.forName("a");
    loader.loadClass("b");
    c.getDeclaredMethod("m");
    c.getDeclaredField("f");
    c.getDeclaredConstructor();
    m.setAccessible(true);
    c.getMethod("n"); String v = request.getMethod();
  }
}
-- m/m-rt/srcTest/T.java --
import com.tridium.test.Only;
class T { void f() throws Exception { Class.forName("t"); } }
