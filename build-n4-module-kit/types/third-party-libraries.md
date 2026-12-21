# Third-Party Java Libraries in N4 Modules

> **This document covers the Java-in-JVM path only.** Browser-side JavaScript
> libraries (e.g. three.js loaded from an `rc/` resource folder) are a separate
> mechanism covered in `types/dashboard.md`.

> **Compact3 SE-API constraint**: the rt/ux Compact3 gate (`java.awt`,
> `javax.swing`, `java.sql` absent on JACE) is already enforced at the
> source-check gate by `check_compact3_imports` (WARN in
> `toolbelt/verify-module.sh`). No new check is needed; the viability table
> below identifies which libraries trigger this constraint. `[ev: retro third-party-library-integration-deltas Δ3]`

---

## Background: the N4 classloader model `[ev: corpus B617]`

Niagara creates one fresh `ModuleClassLoader` per module JAR (`ModuleManager.java:320`).
Delegation order:

1. Boot/NRE parent (tried **first** — NRE-shipped classes always win here)
2. Embedded extJars (`ModuleExtClassLoader`, reached before the module's own classes)
3. Module JAR entries
4. Declared `<dependency>` modules (cross-module, fully gated by `module.xml`)

This isolation means two modules can each bundle different versions of the same
library without clashing. It also means an NRE-shipped class (e.g. an older
Guava, a commons-* version) **shadows your bundled copy** unless you relocate
(shade) it to a private package. `[ev: corpus B617 §617.5]`

First-party precedent: Niagara's own `jsonToolkit-wb` bundles Gson 2.13.2 (4.15.6.20) as
classes unpacked into its own jar (`com/google/gson/*`, no nested jar) — bundling a 3rd-party library is an accepted, working pattern.
`[ev: corpus B347 §347.3, B1321 §1321.2 C1]`

---

## Decide: embed, share a library module, or neither `[ev: issue #1581]`

Two patterns carry a third-party Java library into a station; the choice is by how many modules need it.

| Pattern | What it is | Declared as |
|---|---|---|
| **Embed** | the library's classes are copied into the consuming module's own jar | `uberjar("group:artifact:version")` (`testUberjar` for a test-only library) |
| **Share** | one library module embeds the library once; every consumer depends on that module | consumer: `api(project(":lib-rt"))` in the same build, or `api(":lib-rt")` for an installed module; the built `module.xml` `<dependency>` carries a `vendorVersion`, the minimum the station requires |

[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/build.txt:187` "Dependencies on external modules" (`uberjar`)
and `build.txt:184-185` "Dependencies on other Niagara modules" (`api`); `build.txt:470` maps a module `<dependency>`
with a `vendorVersion` to `api("X:bar")`.

| Situation | Do |
|---|---|
| The library is in `<niagara_home>/bin/ext`, or a Tridium wrapper module carries it | neither: `nre("group:artifact")` or `api(":wrapper-rt")` (next section) |
| One module uses it | **embed**; relocate it when it is a common package (§ Relocation), else leave it and let `lint-third-party-jar` WARN be a conscious accept |
| Two or more of your modules use it | **share**: one library module, consumers `api()` it; never embed it in each consumer |
| Its licence forbids redistribution (GPL-style for a closed module, a commercial licence without a redistribution right) | **neither**: do not ship it in a module; an offline-training library stays on the dev machine (`types/ml-libraries.md`) |
| It needs class major > 52, a native `.so` for QNX/ARM, or `java.sql`/`java.awt` on a JACE | not viable on the station (§ Hard constraints) |

Why "two or more" and not "three or more": the module class loader takes a class from the first dependency that holds
it and never loads a later copy of the same class name, with no error `[ev: corpus B1125 §1]`. Two modules that each
embed the same library unrelocated are exactly that case: which copy runs depends on the dependency order of whatever
loads them. Field practice agrees: commercial third-party modules on a 4.14 station embed Jackson, Apache Commons and
a CSV or JSON-patch library unrelocated at class major 52, keep `META-INF/maven/*` and `LICENSE`/`NOTICE`, are signed,
and declare only Tridium module dependencies; the `-ux` module of one depends on its `-rt` module with a minimum
`vendorVersion`, while a second module of the same vendor, with no dependency on the first, carries its own copy of
the same libraries. `module-package-overlap.sh <niagara_home>/modules` lists such packages on an installation (a
stock 4.15.6.20 install shows 41; counts in the changelog fragment). `[ev: issue #1581]`

## Before bundling: `bin/ext` first, then a wrapper module `[ev: retro devguide415-r2-shipped-libraries Δ1]`

**Step 1 — `ls <niagara_home>/bin/ext`.** A library there is visible to every module (boot delegation, above). Declare it
with `nre("group:artifact")` and NO version — the devguide's `nre` configuration is "dependencies on jars in !bin/ext"
(4.15.6.20 `build.txt:186`; `upgradingBuild.txt:281`: "libraries in !bin/ext and its subfolders") — and never bundle it.
**The versions drift between releases**, so never pin them and re-check after an upgrade
`[ev: retro devguide415-r2-shipped-libraries Δ3]` (listing of each install's `bin/ext`):

| Library | 4.13.2.18 (iC-Niagara) | 4.14.0.162 (Honeywell OptimizerSupervisor) | 4.15.6.20 | Declare as |
|---|---|---|---|---|
| okhttp (+ okio, kotlin-stdlib) | 4.11.0 | 4.12.0 (kotlin 1.9.10) | 4.12.0 (okio 3.9.1, kotlin 2.0.20) | `nre("com.squareup.okhttp3:okhttp")` |
| Apache HttpClient | httpclient 4.5.13 | httpclient 4.5.13 | **httpclient5 5.3.1** (no `org.apache.http`) | 4.15.6: `nre("org.apache.httpcomponents.client5:httpclient5")` |
| jose4j | 0.9.3 | 0.9.6 | 0.9.6 | `nre("org.bitbucket.b_c:jose4j")` |
| commons-codec | 1.15 | 1.16.1 | 1.19.0 | `nre("commons-codec:commons-codec")` |
| commons-lang3 | — | not in `bin/ext`; in the `commonsLang-rt` module (424 `lang3` entries) | 3.19.0 | 4.15: `nre("org.apache.commons:commons-lang3")` |
| slf4j-api | 2.0.3 | 2.0.9 | 2.0.17 (+ slf4j-jdk14) | `nre("org.slf4j:slf4j-api")` (routes to JUL) |
| OWASP encoder | 1.2.3 | 1.2.3 | 1.3.1 | `nre("org.owasp.encoder:encoder")` |

So `import org.apache.http.` that compiled against the 4.13/4.14 copy breaks on 4.15.6, and a module that must run on
4.14 and 4.15 either bundles one HTTP client itself or uses okhttp. "—" = not checked. The full 4.15.6.20 catalog with
the permissions each needs is corpus B1320 §1320.2. `[ev: corpus B1320 §1320.1-§1320.2]`

**Step 2 — a Tridium wrapper module**, declared with `api(":<module>")` (4.15.6.20, corpus B1321 §1321.1)
`[ev: retro devguide415-r2-shipped-libraries Δ4]`:

| Module | Wraps | Prefer when |
|---|---|---|
| `jsonSmart-rt` | json-smart 2.6.0 (`net.minidev.json`) | small JSON parse/write in rt code |
| `jsonToolkit-rt` | Tridium JSON components (jsonpath inside) | station-level JSON exchange by components |
| `commonsIo-rt` / `commonsCompress-rt` | commons-io 2.20.0 / commons-compress 1.28.0 | stream, file, archive helpers |
| `apachePoi-rt` | Apache POI | Excel read/write |
| `jodaTime-rt` | Joda-Time 2.12.7 | interop only; new code uses `java.time` |
| `oauth2-rt` | nimbus-jose-jwt, oauth2-oidc-sdk | client-credentials / JWT tokens (`types/cloud-connector.md` § 7) |
| `abstractMqttDriver-rt` | Paho mqttv3, Jackson databind | a cloud MQTT driver |
| `httpClient-rt` | no library; `javax.baja.httpClient` over `bin/ext` okhttp | REST through the station service (`types/cloud-connector.md` § 7) |

`commonsLang-rt` is EMPTY in 4.15.6.20 (6 entries: manifest, `module.xml`, lexicon; `unzip -l modules/commonsLang-rt.jar`):
use the `bin/ext` commons-lang3 there. **A wrapper does not lend its permissions:** your module's own
`module-permissions.xml` still requests every group its code needs (`types/structure.md` § module-permissions.xml).
`[ev: retro devguide415-r2-shipped-libraries Δ6]` `[ev: corpus B1321 §1321.3]` The bundling WARN (okhttp, okio,
kotlin-stdlib, commons-lang3, commons-codec, slf4j, jose4j, httpclient5, bouncycastle in `uberjar(`/`implementation(`, and
`import org.apache.http.`) is owed as Go lint G35 `shipped-library-bundle`.

**Step 3 — bundle** (the paths below) only when neither exists.

## Packaging paths

### Path 0 — the plugin's `uberjar` (Tridium default; use this first)

The devguide's form: declare the library under the `uberjar` configuration
(`testUberjar` for a test-only library such as Mockito 4.x) and the plugin
embeds it in the part jar, with no `module.xml` entry:

```kotlin
dependencies {
    uberjar("com.fasterxml.jackson.core:jackson-databind:2.21.2")
    testUberjar("org.mockito:mockito-inline:4.5.1")
    api(":baja")            // api(...) only for Niagara modules
}
```

"You should only use the configurations listed above. Other Gradle configurations
may not interact correctly with the Niagara build environment" (devguide
`build.txt:187-193`). `uberjar` does not relocate, so the boot-parent shadowing
rule below still applies; Path A is the fallback only when a library must be
relocated. `[ev: corpus B1313 §1313.3 C1]` `[ev: retro devguide415-horizons-authoring-security Δ7]`
`[ev: retro n4-course-authoring-files-and-libraries Δ1]`

### Path A — Relocation: shade with the Shadow plugin (unsupported fallback)

The Niagara plugin does not relocate: its `uberjar` step (`UberjarCopySpec`) only opens each jar with `zipTree` and
copies the entries (javap of `niagara-plugins-7.6.22.jar!com/tridium/gradle/plugins/module/util/UberjarCopySpec.class`;
no class of that plugin jar names relocation or shadow). So a relocated library is a build the kit does not own: the
Shadow route below is not verified here, and when it is not used `lint-third-party-jar` reports `unrelocated:` as a
WARN rather than the kit claiming a fix. Relocate under YOUR module's package (`com.<vendor>.<module>.shaded.<lib>`),
never under `com/tridium/` or `javax/baja/`.

Only when a bundled library collides with a class the NRE boot parent ships and
must move to a private package. It uses Gradle configurations the devguide does
not support, so the build is ours to keep working:

1. Apply the Shadow plugin in the part's `build.gradle.kts`:

   ```kotlin
   plugins {
       id("com.github.johnrengelman.shadow") version "7.1.2"
   }

   dependencies {
       implementation("com.fasterxml.jackson.core:jackson-databind:2.14.3")
       // add other 3rd-party coords here; NOT api() — these are internal
   }

   tasks.named<com.github.jengelman.gradle.plugins.shadow.tasks.ShadowJar>("shadowJar") {
       // Relocate to avoid boot-parent shadowing (recommended for widely-used libs)
       relocate("com.fasterxml.jackson", "com.acme.mymodule.shaded.jackson")
       archiveClassifier.set("")  // replace the regular jar output
   }

   // Wire shadowJar into the Niagara build task so gradle-niagara picks it up
   tasks.named("jar") { dependsOn("shadowJar") }
   ```

2. Do **not** declare the 3rd-party library as a `module.xml <dependency>` — that
   is for cross-module Niagara deps only. `[ev: corpus B617 §617.3]`

3. Do **not** use `compileOnly` for a bundled library — it must be `implementation`
   so the classes are included in the output jar (gradle-niagara requires the jar
   to be self-contained / packaged). `[INFER]`

4. The resulting merged jar is signed end-to-end by the `niagara-signing` plugin
   under the signing alias's `META-INF/<ALIAS>.SF` — no extra signing step needed. The only constraint: do
   **not** place bundled classes under `com/tridium/` or `javax/baja/` package
   paths; those namespaces trigger the cert-chain signature check for
   non-elevated modules. `[ev: corpus B617 §617.5, B18 §18.1.1]`

**When to shade (relocate)**: when the NRE boot parent carries the same
library (Guava, commons-lang3, SLF4J API are common candidates). A plain
`uberjar` bundle (Path 0) works when the NRE does not ship that package at the
boot level.

### Path B — Wrap as a dedicated library Niagara module

Use this when the library is shared by two or more modules of the same product (for a single module,
Path 0 is simpler; the decision table above):

1. Create a new Niagara module (e.g. `myProduct-lib`) with:
   - `module.xml`: `runtimeProfile="rt"`, no `<type>` entries (zero-types), a
     `<vendor>` block, and a `<version>`.
   - The 3rd-party JAR packed into the module jar (via Shadow or a manual
     `from(configurations.runtimeClasspath)` copy).
   - A `module-permissions.xml` if elevated access is needed.

2. Consumer modules declare it in Gradle, `api(project(":myProduct-lib-rt"))` (or `api(":myProduct-lib-rt")` for an
   installed module), and the built `module.xml` gets the `<dependency>` with the `vendorVersion` as the minimum;
   read it in the built jar. The N4 classloader makes the library module's classes visible to
   dependents through step 4 of the delegation order. `[ev: corpus B617 §617.3]`

3. Deploy, sign, and version this library module separately — it follows the same
   signing rules as any other module (`META-INF/<ALIAS>.SF`). `[ev: corpus B18]`

**Trade-off**: separate jar, module.xml, signing and deploy chain, and every consumer's minimum version must be
raised when the library module's API changes. It removes the duplicate copies, which are the silent-shadowing
failure of the decision table; with one consumer it is only overhead.

---

## Checking the built jar: `lint-third-party-jar` `[ev: issue #1581]`

The devguide's `uberjar` configuration copies every class of the declared jar into the module jar and keeps its
package names (`UberjarCopySpec` unpacks each jar with `zipTree`; the plugin has no relocation step). What a built
module jar embeds is therefore read from the jar, not from the build script:
`toolbelt/lint-third-party-jar.sh [--strict] [--own-package <pkg>]... <jar | part-root | dir-of-jars>`.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/build.txt:201-205` "Any dependencies declared against the
uberjar configuration will be automatically included in the generated module".

| Row | Severity | Meaning |
|---|---|---|
| `class major N (> 52 = Java 8)` | FAIL | an embedded class needs Java 9+; the station throws `UnsupportedClassVersionError` at load. `META-INF/versions/` is not read |
| `licence:` the template's placeholder LICENSE is still in the jar | WARN; `report-module.sh --ready` FAILs it | replace it with the library's real licence text `[ev: issue #1770]` |
| `licence: third-party package root <root>` | WARN | no `LICENSE`/`NOTICE` file and no `META-INF/maven/<group>/<artifact>/pom.xml` with `<licenses>` for that package root |
| `unrelocated: <root>` | WARN | `org/apache/commons`, `com/fasterxml/jackson`, `com/google/gson`, `org/slf4j`, `okhttp3` or `com/github/jknack` is embedded under its own name |

`report-module` runs it on the module's built jars (`build/libs`); a module not built yet is a SKIP row. Why the last
row matters: the module class loader takes a class from the first dependency that holds it, and a later copy of the
same class name is never loaded, with no error (`ModuleClassLoader`, first non-null resolution wins).
`[ev: corpus B1125 §1]` Signature checks are per class entry, so an embedded library is covered by the module's own
signature (`[ev: corpus B1117]` § 1: `verifyJarEntrySignature` runs for each entry the class loader defines).

---

## Signing

An embedded library is part of the module jar, so the module's signature covers its classes: the class loader checks
the signature of every class entry it defines (`verifyJarEntrySignature`; `[ev: corpus B1117]` § 1), and a failure surfaces
as a `ClassNotFoundException` whose cause is a `ValidationException` in the log above it, not as a missing library.
Sign the module jar after the library is merged (the `niagara-signing` plugin signs the output of the `jar` task;
with the Shadow route, the merged jar). Keep embedded classes out of `com/tridium/` and `javax/baja/`. A library jar
that is itself signed may leave its own `META-INF/*.SF`/`*.RSA`/`*.DSA` entries in the merged jar `[INFER]`: strip
them in the `jar` task rather than ship a second signature next to the module's. A shared library module is signed
on its own, like any module (`build-verify.md` § Signing per deploy target).

## Licence `[ev: issue #1581]`

Shipping a library inside a module is redistributing it. Keep its licence text and its NOTICE with it: copy them
verbatim into the module (`src/.../third-party/` or `META-INF/`) and have the `jar` task place them under
`META-INF/` (`tasks.named<Jar>("jar") { from("third-party") { into("META-INF") } }`; [CERT-doc]
`niagara-help/versions/4.15.6.20/devguide-clean/build.txt:247` "Enables the jar task to locate additional files to
include in the jar file"), as the stock modules keep `META-INF/maven/<group>/<artifact>/pom.xml` and
`LICENSE`/`NOTICE`. `lint-third-party-jar` WARNs a third-party package root with neither a licensed pom nor a
LICENSE or NOTICE entry. Record each library, version and licence in a notes file beside them (the template's
`third-party/` holds one). A licence that forbids redistribution, or a copyleft one that would bind the module, is a
"neither" in the decision table. This guide is a checklist, not legal advice.

## Offline builds

`uberjar` dependencies are resolved from Maven Central, so the build needs network access or a mirror; Gradle no longer
reads an `ext/` directory of the module. [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/build.txt:205`
"Internet connectivity is required for accessing the central Maven repository." On a build host without it: point the
repository of the build at an internal Maven mirror (the fixture's root `build.gradle.kts` has
`subprojects { repositories { mavenCentral() } }`: replace that line with `maven(url = "<mirror>")`), or warm the Gradle
cache once with network and then build with `--offline`. Both are plain Gradle, not Niagara features. The Niagara jars
themselves come from `<niagara_home>` as flat-file repositories, so they need no network.

## JavaScript libraries in a `-ux` module `[ev: issue #1581]`

A browser library is not a JVM dependency: no class major, no signing of its classes, no Compact3. Two patterns:

- **One module uses it:** vendor it under `src/rc/vendor/<lib>-<version>.min.js` with its LICENSE and a ledger line in
  `rc/vendor/THIRD-PARTY.md` (`types/frontend-standard.md` § Vendored libraries); `lint-vendor-floor.sh` reads the ES
  floor of `rc/vendor` and of any other directory with a licence file, which the ledger may also declare with a
  `vendored-root: <path>` line.
- **Two or more `-ux` modules use it:** ship it once in a JS library module (a `-ux` part whose `src/rc/` holds the library)
  that the consumers declare with `api(":<lib>-ux")`, and load it by its RequireJS ID `nmodule/<lib>/rc/<file>`; a page served
  from the station's file system preloads the configuration with `<script src="/requirejs/config.js">`. [CERT-doc]
  `niagara-help/versions/4.15.6.20/devguide-clean/requirejs.txt:51` "use the nmodule prefix to retrieve a resource from any
  module" and `servingFromFileSys.txt:56` "the configuration information can be referenced via the '/requirejs/config.js'
  path". The stock `js-ux` module is the same pattern (its `rc/` holds `ace`, `d3`, `handlebars`, `jasmine` and more).
  The module's own code must not also embed a copy.

## Template and scaffold

`toolbelt/scaffold-module.sh <Module> <out-dir> --vendor <v> --type third-party` emits the library fixture with
`templates/library-module` over it: a wrapper `-rt` part with an `uberjar(...)` line, its licence files under
`third-party/` copied into `META-INF/`, a relocation note, a pure test, and a consumer `-rt` part that declares
`api(project(":<Module>-rt"))` and uses the wrapper, never the library's packages. Its MODULE-MAP declares
`type: library` (`types/utility-lib.md` § 6). Replace the placeholder `LICENSE-gson.txt` with the library's own text before
a release. The template builds only with network or a mirror (§ Offline builds) and with the Niagara plugin's own
`uberjar` behaviour; its relocation block is commented and unverified.

---

## Hard constraints

### Compact3 gate — rt/ux JVM `[ev: corpus B1023 §1023.3]` `[ev: build-verify.md §Profile constraints — rt/ux Compact 3]`

The JACE JVM is Azul ZRE `azul-zre-compact3-qnx7-arm` v1.8.0 (Java 8,
Compact3 profile). The following packages are **absent** on the station:

- `java.awt.*`
- `javax.swing.*`
- `java.sql.*`

Any library that references these at class-load time (even in code paths you
never call) will throw `NoClassDefFoundError` on a JACE `-rt` or `-ux` module.
`check_compact3_imports` in `toolbelt/verify-module.sh` WARNs on source-level
references; the viability table below calls out the libraries that trigger this.

### Java 8 bytecode (class file major version at most 52)

**Check the base classes.** A Java 8 VM cannot load a class with major version 53 or higher
(`UnsupportedClassVersionError`). Check the release notes and inspect the class with `javap -verbose`.
Run `lint-third-party-jar.sh` on the built JAR. A `-jre8` classifier or `Automatic-Module-Name` is not proof.
For a multi-release JAR, Java 8 uses the base classes, not the alternatives under `META-INF/versions/<N>/`.
Path 0 ran `uberjar("com.fasterxml.jackson.core:jackson-databind:2.21.2")` live with core and annotations
(1107 classes, +2.5 MB), despite major-55 entries under that directory.

**Check the APIs separately.** The control module example lists Java 8 Compact 3 for `rt` and `ux`
and Java 8 SE for `wb` and `se`. A class at major 52 can still call an API that Compact 3 lacks.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/modules.txt:44-50` (runtime profiles only).

**Kit checks:** Both skip `META-INF/versions/`. For bundled JARs in the source tree,
`lint-bundled-jar-class-version.sh` checks up to 20 base classes per JAR in archive order and fails above major 52.
The bytecode check in `verify-module.sh` requires exactly 52 for each base class it checks, without that sample cap.
`[ev: retro n4-course-signed-jars-gate-fix Δ3]` `[ev: retro n4-course-handson-services-history-threading Δ5]`

### Native JNI caveat `[ev: corpus B26 §26.7, §26.4]`

The JACE is QNX7 ARM EABI5. A library that bundles native `.so` files (Linux
x64, Windows DLL, macOS dylib) will:

- Load and run correctly on a Supervisor (Linux x64 / Windows x64).
- Throw `UnsatisfiedLinkError` at runtime on a JACE — no general-purpose Maven
  artifact is known to ship a QNX7/ARM .so [INFER]; JNI itself loads on a JACE when built for it
  (`libciper.so`, ARM EABI5, B26 §26.7).

This is **not** a packaging problem; the binary simply does not exist. The
solution is to use the equivalent Niagara native driver (platform serial, rdb,
modbus-driver, `abstractMqttDriver`) instead of the JNI library.

### Elevated-permission signing note

If a bundled library calls `AccessibleObject.setAccessible()` (e.g. MVEL via
reflection), your module may need `REFLECTION` or `ACCESS_CLASS` in
`module-permissions.xml`. Both are among the six groups that need a signed module
whose cert the installation trusts (public CA, internal CA root or self-signed cert in
the user trust store); unsigned, the group is dropped with a WARNING
(`build-verify.md` § Signing per deploy target). `[ev: corpus B18 §18.3.1]` `[ev: corpus B1312 §1312.3 C1-C3]`

---

## Library viability table

| Library | Maven artifact (representative) | Compact3-safe rt/ux? | Supervisor-only? | Native-blocked on JACE? | N4 verdict |
|---------|--------------------------------|---------------------|-----------------|------------------------|------------|
| Jackson | `com.fasterxml.jackson.core:jackson-databind:2.14.x` | **Yes** | No | No | Bundle (shade recommended); use 2.14.x (Java 8 compat; 2.15+ dropped Java 7, still Java 8-safe) |
| Gson | `com.google.gson:gson:2.10.x` | **Yes** | No | No | Bundle; first-party precedent: `jsonToolkit-wb` ships Gson 2.13.2 in 4.15.6.20 (`META-INF/maven/…/gson/pom.properties`) `[ev: B347]` `[ev: corpus B1321 §1321.2]`; safe to bundle own copy (classloaders are isolated) |
| org.json | `org.json:json:20240303` | **Yes** | No | No | Bundle; zero runtime deps, minimal footprint |
| json-schema-validator (networknt) | `com.networknt:json-schema-validator:1.0.87` | **Yes** | No | No | Bundle + shade; heavy transitive tree (Jackson, SLF4J, commons-lang3); shade to avoid boot-parent conflicts |
| Commons Math | `org.apache.commons:commons-math3:3.6.1` | **Yes** | No | No | Bundle; pure math, no forbidden API; no transitives |
| Aviator | `com.googlecode.aviator:aviator:5.4.x` | **Yes** | No | No | Bundle; uses ASM for runtime bytecode generation (classloaded from your module loader — safe) |
| MVEL | `org.mvel2:mvel2:2.4.x` | **Yes** (`java.beans` is in Compact3) | No | No | Bundle; reflection-heavy — if it calls `setAccessible()` your module may need `ACCESS_CLASS` in `module-permissions.xml`, which forces cert-chain signing |
| Squirrel state machine | `org.squirrelframework:squirrel-foundation:0.3.x` | **Yes** | No | No | Bundle + shade; heavy transitives (Guava, Reflections); shade to avoid boot-parent Guava shadowing `[ev: B617 §617.5]` |
| Commons Lang | `org.apache.commons:commons-lang3:3.12.x` | **Yes** | No | No | Bundle; widely used utility; no forbidden API |
| Guava | `com.google.guava:guava:31.0-jre` | **Yes** | No | No | Bundle + shade; risk: NRE boot parent may carry an older Guava that wins if unshaded `[ev: B617 §617.5]`; shade to private package |
| SLF4J + Logback | `org.slf4j:slf4j-api` + `ch.qos.logback:logback-classic` | SLF4J-api: **Yes**; Logback-classic: **conditional** (java.sql in DBAppender) | Logback: Supervisor preferred | No | Avoid Logback on rt/ux: DBAppender references `java.sql` at class-load time even when no DB appender is configured; use `java.util.logging.Logger` directly (see `types/logic.md`) |
| Typesafe Config | `com.typesafe:config:1.4.x` | **Yes** | No | No | Bundle; pure config parsing (HOCON/properties); no forbidden API |
| Eclipse Paho MQTT | `org.eclipse.paho:org.eclipse.paho.client.mqttv3:1.2.x` | **Yes** | No | No | Bundle; NOTE: Niagara ships the licensed `abstractMqttDriver` (Paho 1.2.5, Jackson 2.22.1, JJWT 0.12.7 inside in 4.15.6.20) — prefer it for production (`types/cloud-connector.md` § 2.1); a bundled Paho bypasses its licence and device cap `[ev: retro devguide415-r2-shipped-libraries Δ5]` |
| modbus4j | `com.infiniteautomation:modbus4j:3.0.x` | **Yes** | No | No | Bundle; NOTE: Niagara has a native modbus-driver — prefer it; modbus4j for custom protocol logic only |
| jSerialComm | `com.fazecast:jSerialComm:2.10.x` | N/A | Supervisor (Linux/Win) only | **YES — no QNX7/ARM .so** | NATIVE-BLOCKED on JACE: bundles Linux-x64/Win/macOS .so only; `UnsatisfiedLinkError` at runtime on QNX ARM `[INFER]`; use Niagara's platform serial driver instead |
| OkHttp | `com.squareup.okhttp3:okhttp:4.12.x` | **Yes** | No | No | Do NOT bundle: the NRE ships okhttp 4.12.0 + okio + kotlin-stdlib in `bin/ext`; compile with `nre("com.squareup.okhttp3:okhttp")` (`types/cloud-connector.md` § 2.1) |
| RxJava2 | `io.reactivex.rxjava2:rxjava:2.2.21` | **Yes** | No | No | Bundle; ~900 KB; fine for complex async orchestration |
| H2 | `com.h2database:h2:2.2.x` | **No** (`java.sql` throughout) | **Supervisor-only** (-wb or -se profile) | No | `java.sql`-BLOCKED on rt/ux (station Compact3 has no `java.sql`); Supervisor only; use Niagara's native rdb module for database needs, within its limits (`types/cloud-connector.md` § 11) |
| SQLite-JDBC | `org.xerial:sqlite-jdbc:3.x` | **No** (JNI + `java.sql`) | Neither (no QNX .so) | **YES — no QNX7/ARM .so** | NATIVE-BLOCKED on JACE (no QNX .so) AND `java.sql`-blocked on rt/ux; neither path works on JACE; use Niagara's rdb driver |
| **Weka 3.8.x** | `nz.ac.waikato.cms.weka:weka-stable:3.8.6` | Yes (core; shade if GUI code paths touch AWT — absent on Compact3) | No (core algos) | No | **GPL-3.0 — NOT safe for distributed closed-source module.** Viable for offline training only (dev env; never ships in module). See `types/ml-libraries.md`. |
| **Smile 2.6.x** | `com.github.haifengl:smile-core:2.6.0` | Yes — core tabular algos (RF, logistic, k-means, SVM, LDA) are pure Java; avoid `smile-nlp` (native) | No (tabular core; JACE: BWorker required for heavy models) | No | Apache 2.0; Java 8 compat. **Pin to 2.x — Smile 3.x+ requires Java 11+.** Preferred tabular ML library. Bundle + shade. See `types/ml-libraries.md`. |
| **Deeplearning4j (DL4J) 1.0-M2.1+** | `org.deeplearning4j:deeplearning4j-core:*` | Yes (API) | **No — JNI (ND4J native backend)** | **YES — no QNX7/ARM .so** | NATIVE-BLOCKED on JACE `[INFER]`; Apache 2.0; Supervisor-only. See `types/ml-libraries.md`. |
| **ONNX Runtime Java** | `com.microsoft.onnxruntime:onnxruntime:1.x` | Yes (API) | **No — JNI** | **YES — no QNX7/ARM .so** | NATIVE-BLOCKED on JACE `[INFER]`; MIT; Supervisor-only. **Preferred inference path** for offline-trained Python models. See `types/ml-libraries.md`. |
| **XGBoost4J** | `ml.dmlc:xgboost4j:1.x` | Yes (API) | **No — JNI** | **YES — no QNX7/ARM .so** | NATIVE-BLOCKED on JACE `[INFER]`; Apache 2.0; Supervisor-only. Train in Python, export to ONNX, infer via ONNX Runtime Java. See `types/ml-libraries.md`. |

**ML libraries:** see `types/ml-libraries.md` for the placement rule
(Supervisor vs. JACE-rt), the full library verdict table with safety architecture,
the train-offline/infer-ONNX pattern, and data / operating-mode discipline.

`[ev: corpus B617, B347, B1023, B26, B18, B756, B67]`
