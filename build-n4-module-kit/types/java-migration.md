# Java migration readiness — what breaks when the Niagara release leaves Java 8

A Niagara release on a newer Java than 8 changes the platform under every module. This guide says what in module code is
exposed and how to size it. It is a reading aid, not a promise about a release: which Java a future Niagara uses and when
is not in the corpus (Not documented by Tridium).

## 1 · The lint and its sizing `[ev: issue #1574]`

`toolbelt/lint-migration-readiness.sh [--strict] <module-root>` reads the module's `*.java` and its `*.gradle`,
`*.gradle.kts`, `pom.xml` and `build.xml`. It is advisory: every row is a WARN (`--strict` exits 1), nothing is a FAIL, and
`report-module` runs it once per module. Each row starts with its category (§ 2 to § 7); a module with any row ends with
one `ADVISORY migration-summary` row: the count per category and a rough effort by the total, S up to 5 rows, M up to 25,
L more. The effort counts uses, not hours: a `doPrivileged` is one line to move, a `Thread.stop` is a redesign.
[CERT-doc] `niagara-help/devguide-clean/overview.txt:20`: the runtime targets "Java 8 SE compact3 profile compliant
VMs", the workbench and tools "Java 8 SE VMs". [CERT-doc] `niagara-help/devguide-clean/modules.txt:47-50` gives each
profile its Java level. A known row of a module that has decided to keep it goes in the `report-module` baseline: the
lint has no waiver marker.

## 2 · Security Manager `security-manager`

Niagara 4 runs the Java Security Manager: by default no code holds a permission, and the module requests its own in
`module-permissions.xml`. [CERT-doc] `niagara-help/guides-clean/AXtoN4Migration/rSecurityManagerChangesInN4_Programs.txt:7`;
`niagara-help/devguide-clean/security/securityManager.txt:8`. A newer Java deprecates the Security Manager for removal
and, from Java 24, disables it for good; `System.setSecurityManager` then throws and `AccessController.doPrivileged`
only runs the action `[INFER]` (JDK release notes; no Niagara page says what the platform does about it).
The lint flags `SecurityManager`, `System.getSecurityManager(` and `setSecurityManager(`, `AccessController.doPrivileged(`,
`Policy.getPolicy(` and `setPolicy(`, `java.security.Policy` and `java.security.acl`.
What to do now: keep the permission in `module-permissions.xml`, keep each `doPrivileged` block one call (§ 11 of
`types/security.md` is the rule), and put no check of your own on `System.getSecurityManager()`; ask the platform
(`BPermissions`, the caller's Context) instead. Do not remove a `doPrivileged` today: on Java 8 it is the fix.

## 3 · JDK internals `jvm-internals`

`sun.*` and the unsupported `com.sun.*` packages (an import, a qualified name, or a class-name string such as
`Class.forName("sun.misc.Unsafe")`) are closed to application code from Java 17 `[INFER]`. The supported `com.sun.*` APIs
are not flagged: `com.sun.jna`, `com.sun.mail`, `com.sun.management`, `com.sun.net.httpserver`, `com.sun.source` and a few
more. Move to the public API (`java.util.Base64` for `sun.misc.BASE64Encoder`, `ProcessHandle` for the process id) or to
a library the module bundles.

## 4 · Reflection `reflection`

`setAccessible(true)` on a member of a JDK class is refused from Java 17 (`InaccessibleObjectException`) `[INFER]`. On a
`javax.baja` or `com.tridium` member it works today and is no API: a member that is not public changes between
versions without notice. The lint flags `setAccessible(true)`, and a `getDeclaredField(`, `getDeclaredMethod(` or
`getDeclaredConstructor(` (and the plural forms) in a file that names a `"javax.baja."` or `"com.tridium."` class by a
string. A class that reaches a baja member only through an imported type is not seen. Fix: a public method or a slot,
or the `api-inventory` report of the module (`types/module-wiring.md` § 4.6) to see every reflection use.

## 5 · Removed Java EE `javaee-removed`

`javax.xml.bind`, `javax.activation`, `javax.xml.ws`, `javax.xml.soap`, `javax.jws`, `javax.transaction`, `org.omg` and the
`javax.annotation` classes `Generated`, `PostConstruct`, `PreDestroy` and `Resource` left the JDK in Java 11 `[INFER]`.
Bundle the library (the module's `-se` or a utility library part, `types/utility-lib.md`) or drop the use.

## 6 · `Thread.stop` and finalizers `thread-stop`, `finalizer`

`Thread.stop`, `suspend` and `resume` are deprecated for removal, and `stop` throws `UnsupportedOperationException` from
Java 20 `[INFER]`. Stop a thread with a flag the loop reads and an `interrupt()`, and join it in `stopped()`. A
`finalize()` is deprecated for removal and a newer Java can turn finalization off, so it may never run `[INFER]`: free
the resource in `stopped()` (`types/logic-authoring.md` lifecycle) or with a `java.lang.ref.Cleaner`.
The lint reads a Thread by a declaration in the same file (`Thread t;`) or `Thread.currentThread().stop()`.

## 7 · `-source 8` without `--release` `java8-flags`

A build that sets `-source 8` or `-target 8` (a `compilerArgs` entry, `sourceCompatibility`, `targetCompatibility`,
`maven.compiler.source`, `<source>8</source>` or an Ant `source="1.8"`) on a newer JDK compiles against that JDK's
class library: a call that Java 8 does not have compiles and fails on the station. `--release 8` (Gradle
`options.release.set(8)`) checks the Java 8 API. The lint flags the pin in a build file that has no release.
[CERT-doc] `niagara-help/devguide-clean/build.txt:90`: building a module needs "a valid Java 8 JDK" today.
