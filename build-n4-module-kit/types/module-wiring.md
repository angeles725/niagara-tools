# Module wiring — Gradle deps, type registration, agent-on, cross-module references

How a module declares dependencies on other modules, registers its own types, and
calls into types across module boundaries. `[ev: devguide build.txt:183-191; corpus B802; code nmodsreflow-rt module.xml]`

---

## 1 · Gradle dependency configurations → `module.xml` impact

| Gradle declaration | `module.xml` effect | Notes |
|---|---|---|
| `nre(":nre")` | Sets `nre="true"` attribute on `<module>` — NO `<dependency>` entry | Marks the module as NRE-level; every production module should carry this |
| `nre("group:artifact")` (no version) | Nothing in `module.xml` | Compile against a library the NRE ships in `!bin/ext` (devguide 4.15.6.20 `build.txt:186`); never bundle it — `types/third-party-libraries.md` § Before bundling `[ev: retro devguide415-r2-shipped-libraries Δ1]` |
| `api(":baja")` / `api(":web-rt")` | Emits `<dependency name="baja" vendor="Tridium" vendorVersion="X.Y.Z"/>` | Transitive: a module that `api()`s yours also sees baja; 3-part floor required (L7) |
| `api(project(":mymod-rt"))` | Emits `<dependency name="mymod-rt" vendor="<OEM>" vendorVersion="<major.minor>"/>` | Sibling part dep; vendor and version stamped from `defaultModuleVersion` in the GROUP `build.gradle.kts`, NOT from the part's own `.kts` `[ev: nmodsreflow-ux module.xml; client-module-version-key memory]` |
| `compileOnly("javax.servlet:...")` | **Nothing** in `module.xml` | Servlet API is provided by the container at runtime; compile-time only |
| `compileOnly(files("$niagara_home/bin/ext/jetty-all-compact3-*.jar"))` | **Nothing** in `module.xml` | Niagara-private provided jar; no Maven coordinate → path-pinned; absent on JACE (Compact3 profile) |
| `uberjar("group:artifact:version")` | **Nothing** in `module.xml` [INFER] | Fat-jar embed built into the `com.tridium.niagara-module` plugin ("automatically included in the generated module", devguide 4.15.6.20 `build.txt:203`); simpler than Shadow for single-module bundling (no relocation); `third-party-libraries.md` teaches Shadow for shade/relocate scenarios `[ev: devguide build.txt:187,203; odd/tasks/kit-improvement-candidates-2026-09-19.md § Part 1d (WIR-G1)]` |
| `moduleTestImplementation(":test-wb")` | **Nothing** in `module.xml` (test scope only) | Feeds `moduleTestJar`; never appears in the shipping jar `[ev: corpus B958]` |

**Version floor for Tridium deps:** Tridium modules are resolved from `niagara_home/!modules/`
at build time. The floor is the 3-part string you declare (e.g., `4.14.0`); the runtime
installs any version ≥ floor. A 2-part floor (e.g., `4.14`) fails lint L7. `[ev: corpus B784; lint-structure L7]`

**OEM sibling version:** set `defaultModuleVersion("X.Y.Z")` in the **GROUP**
`build.gradle.kts`, not in any individual part `.kts`. The plugin stamps every sibling
`<dependency>` with `major.minor` (2-part) from this value. `[ev: client-module-version-key memory]`

### 1.1 · Supertype modules and the part build script

**Depend on the module of every supertype, not only the type's own module.** javac needs each superclass and
implemented interface on the compile classpath. Course Lab 10 needed three for two types: `api(":history-rt")`
for `BHistoryToCsv`, `api(":file-rt")` because it extends `com.tridium.file.exporters.BITableToCsv`, and
`api(":bql-rt")` because `BHistoryDatabase` implements `javax.baja.bql.BIRelational` (javap on 4.15.6.20 jars).
Symptoms: javac `class file for <X> not found`; IntelliJ shows no class between the type and `Object`, then
"BValue cannot be cast". Find the chain with `javap -cp <niagara_home>/modules/<mod>.jar <class>` and the
owning jar with `unzip -l`. The `build.sh` hint that maps the missing class to its `api(":<mod>")` line is owed
(G60). `[ev: course Labs/Lab Instructions.pdf p81-86]` `[ev: retro n4-course-build-deps-permissions-signing Δ1]`
`[deferred: retro n4-course-build-deps-permissions-signing Δ1]`

**Part build script (`<part>.gradle.kts`)** — the course `slides-rt.gradle.kts` is the reference shape
(`Slide Code/slides/slides-rt/slides-rt.gradle.kts:8-76`; tasks and dependency forms: `Slides/6 Gradle and
Permissions.pdf` p6-18):
- `plugins { id("com.tridium.niagara-module"); id("com.tridium.niagara-signing"); id("com.tridium.bajadoc");
  id("com.tridium.niagara-jacoco"); id("com.tridium.niagara-annotation-processors");
  id("com.tridium.convention.niagara-home-repositories") }` — signing also applies at the root.
- `moduleManifest { moduleName.set("<mod>"); runtimeProfile.set(rt) }`.
- Dependency forms by release: 4.12 and older `compile "Tridium:alarm-rt:4.12"`; 4.13 `api("Tridium:alarm-rt")`;
  4.14 and newer `api(":alarm-rt")`, `nre(":nre")`, `api(project(":<sibling>-rt"))`.
- Non-source files in the jar: `tasks.named<Jar>("jar") { from("src") { include("<pkg path>/**/*.png") } }`.
- `tasks.named<Bajadoc>("bajadoc") { options.encoding = "utf-8"; includePackage("<pkg>") }` — every package must
  be listed by hand and the list drifts: the course's own file names packages that do not exist under its
  `src/` and misses ones that do. A lint comparing the two sets is owed (G62).
- Tasks: `slotomatic` (generate from annotations), `jar` (compile, assemble, copy into `<niagara_home>/modules`),
  `clean` (also deletes the jar from `modules`), `moduleTestJar`; qualify them (`:<part>:jar`).
`[ev: retro n4-course-authoring-files-and-libraries Δ4]`

---

## 2 · Own-type registration (`module-include.xml` → `module.xml`)

`module-include.xml` lives in source (javac writes its lines, below; you prune them); the gradle plugin
generates `META-INF/module.xml` from it. **Never hand-author `META-INF/module.xml`** — it will be overwritten (lint L6). `[ev: corpus B817]`

- **`module-include.xml` holds only `<types>`.** Defs, lexicons, installation and finer-grained dependencies
  go in the part's `moduleManifest { … }` block, and the parts come from the root `niagara-module.xml`
  (devguide `upgradingBuild.txt:95,107`); a `<defs>`, `<lexicons>` or `<moduleParts>` element in it is
  Gradle-6-era residue. `[ev: corpus B1313 §1313.3 C2]` `[ev: retro devguide415-horizons-authoring-security Δ6]`
- **javac's annotation processor writes it, append-only.** For each `@NiagaraType` whose `<type>` line is missing
  or differs, `NiagaraTypeAnnotationProcessor` adds one and saves the file; it never removes or renames one. After
  renaming or deleting a type, delete its stale line (or the file, to regenerate it), or registry build logs
  SEVERE `Missing class for "<type>"` at station start (`Builder.java:766`; a listed class without `Sys.loadType()`
  logs `Missing Sys.loadType() <type>`, `:776`). An `@AgentOn` added to a type that already has a line is not
  written either: the "differs" test compares only the `<agent>` elements the line already carries
  (`entryMatches` in nre 4.14.0.162 vineflower
  `sources/decompiled/nre-ext/javax/baja/nre/annotations/processors/ModuleInclude.java:376-415`), so a line with no
  `<agent>` matches any annotation and is never rewritten. Live on 4.15.6.20 the course Bonus Lab
  `BTrafficLightDriverPointManager` kept its agent-less line until the file was deleted and rebuilt. After adding
  or changing an `@AgentOn`, delete the type's line (or the file); `lint-agent-on-shape.sh` checks the shape of
  `<on type>` only; `lint-agent-on-include-sync.sh` (Go lint G99, also `report-module.sh` step 8b) FAILs a source
  `@AgentOn` type whose line lacks any of its `<on type>` entries. `[ev: retro r10-g99-agent-on-include-sync Δ1]`
  `[ev: retro n4-course-handson-slotomatic-authoring Δ5]` Test types
  (`test.com.<vendor>…B*Test`) belong only in `moduleTest-include.xml`: the processor picks that file for classes
  under a configured test root. `[ev: corpus B1233 §1233.4]` `[ev: corpus B1128]`
  `[ev: retro n4-course-authoring-files-and-libraries Δ5]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/registry.txt:64-70`: an agent is registered on its target
  type in `module-include.xml` as `<agent><on type="bajaui:Widget"/></agent>`, the `module:Type` form
  (`lint-agent-on-shape`). Not documented by Tridium (`lint-agent-on-include-sync`): that the processor leaves a line
  whose agents already match as it is.

```xml
<!-- module-include.xml (authored) -->
<moduleInclude>
  <types>
    <!-- plain type -->
    <type class="com.acme.mymod.BMyService"   name="MyService"/>
    <!-- type that also registers a BOrdScheme handler for the "myord:" prefix -->
    <type class="com.acme.mymod.BMyScheme"    name="MyScheme"    ordScheme="myord"/>
  </types>
</moduleInclude>
```

Generated shape in `META-INF/module.xml`:

```xml
<types>
  <type class="com.acme.mymod.BMyService" name="MyService"/>
  <type class="com.acme.mymod.BMyScheme"  name="MyScheme" ordScheme="myord"/>
</types>
```

**TYPE anchor in Java** (slot-o-matic generates this):

```java-pseudo
public class BMyService extends BComponent {
    public static final Type TYPE = Sys.loadType(BMyService.class); // bootstrap
    @Override public Type getType() { return TYPE; }
    ...
}
```

`Sys.loadType(BX.class)` is called once at class-init. The resulting `Type` object is the
canonical identity token used everywhere — type comparisons, agent lookup, and ORD resolution
all go through `BX.TYPE` [INFER]. `[ev: organized/docSource/docSource-doc/extracted/baja/javax/baja/sys/Sys.java:443-446]`

### 2.1 · A part left empty on purpose `[ev: issue #1744]`

A part that registers no type (`<types/>`, no class, no rc file) FAILs the `bytecode` row of `verify-module.sh` and,
for `-wb`/`-ux`, L9 of `lint-structure.sh`. To keep it, declare it in the header of `<module-root>/MODULE-MAP.md`,
before the first table row:

```
empty-part: ux — the web views ship with a later version
```

- The profile is `rt`, `ux`, `wb`, `se` or `doc`, and the reason is required; anything else is refused and the FAIL
  stays.
- A held declaration turns both FAILs into an INFO row that quotes the reason, for that part only, and `verify-module.sh
  --src` prints no error when that part has no `src/`.
- A declared part that holds classes, rc files or types is reported as a stale declaration (WARN) and judged as
  usual: remove the line.

`build.sh` still builds only parts with sources; for a declared part without `src/` it prints the not-built WARN
(`build-verify.md`) unless `--profiles` names it.

---

## 3 · Agent-on registration — two equivalent paths

An *agent* type is one that attaches itself to a target type in the Workbench sidebar.

### Path A — XML-first in `module-include.xml` (preferred for command/handler types)

```xml
<type class="com.acme.mymod.BMyCommands" name="MyCommands">
  <agent requiredPermissions="r">
    <on type="mymod:MyService"/>
  </agent>
</type>
```

`requiredPermissions` is the permission the user needs on the target to get the agent: `"r"` = operator read,
`"rw"` = operator read + write; with none declared a view requires admin write (devguide `security/security.txt:191`,
`slot-o-matic.txt:221`). `[ev: code nmodsreflow-rt module.xml; nmodsreflow-ux module.xml]`

A ux view that opens on `ReflowService` uses the same pattern:

```xml
<type class="com.niagaramods.nmodsreflow.ux.BReflow" name="Reflow">
  <agent requiredPermissions="r">
    <on type="nmodsreflow:ReflowService"/>
  </agent>
</type>
```

### Path B — `@AgentOn` annotation (the annotation processor writes the XML)

```java-pseudo
@NiagaraType(agent = @AgentOn(types = "mymod:MyService", requiredPermissions = "r"))
public class BMyCommands extends BComponent { ... }
```

javac's annotation processor (not slot-o-matic) writes the identical `<agent><on type>` XML above
(devguide `slot-o-matic.txt:193`).
Both paths produce the same runtime behaviour — choose whichever is cleaner for
the type. XML-first is typical for command types that carry no view class; `@AgentOn`
fits plain Java-first authoring. `[ev: nmodsreflow-rt module.xml]`

---

## 4 · Cross-module type references at runtime

### 4.1 ORD form — `moduleName:TypeName`

```java
// Resolve the type object by its module-qualified name
Type t = Sys.getType("nmodsreflow:ReflowService");
```

The 2-part colon form is the storable, version-stable ORD for types.
The `moduleName` comes from `niagara-module.xml`, not the jar name. `[ev: devguide build.txt:455-458,508; organized/docSource/docSource-doc/extracted/baja/javax/baja/sys/Sys.java:421]`

### 4.2 Service lookup — same call, cross-module transparent

```java-pseudo
// Works whether BMyService lives in this module or any api()-declared module
BMyService svc = (BMyService) Sys.getService(BMyService.TYPE);
```

The classloader finds `BMyService.TYPE` through the `<dependency>` chain:
consumer declares `api(project(":mymod-rt"))` → module.xml gets
`<dependency name="mymod-rt" .../>` → Niagara's `ModuleClassLoader` makes the
type visible. No extra plumbing needed. `[ev: corpus B617 §617.3; third-party-libraries.md]`

### 4.3 Storable ORD forms

| ORD scheme | Example | When to use |
|---|---|---|
| `service:mod:Type` | `service:mymod:MyService` | Resolve a service from a persisted ORD (e.g., a link target) |
| `slot:/path` | `slot:/Services/MyService` | Navigate to a concrete slot path in the station tree |
| `BOrd.make(...)` | `BOrd.make("myord:/...")` | Dispatch through a registered `ordScheme` handler |

`BOrd.make("myord:/...")` routes to the `BMyScheme` registered under `ordScheme="myord"` in
`module.xml`: `BOrdScheme.lookup(id)` asks the registry for the scheme type and instantiates it
(docSource `baja/javax/baja/naming/BOrdScheme.java:55-57`), so resolving the ORD needs no `<dependency>` on the
scheme's module; only code that names the handler class does. `[ev: corpus B35 §35.7; B617 §617.3]`
Writing the handler (own `OrdQuery`, the two exceptions, `canRead()` on every returned hop): `types/security.md`
§ 4.4. `[ev: retro devguide415-nav-subscriptions-tags-ords Δ8]`

### 4.4 Registry lookups — defs and agents `[ev: retro devguide415-horizons-authoring-security Δ9]`

- **Defs** are name/value strings declared in the part's `moduleManifest { defines { define("mymod.x", "…") } }`
  (devguide `build.txt:342-344,593`; the older `registry.txt:93` still shows `<defs>` in `module-include.xml`)
  and collapsed by the registry into ONE global map, so prefix every name with `<moduleName>.` (devguide 4.15.6.20
  `registry.txt:85-105`). Read one with `Sys.getRegistry().getDef(name, fallback)`; the one-argument form is
  `getDef(name, null)` (`javax/baja/registry/Registry.java:109-119`).
- **Agents** are queried by type filter: `file.getAgents(null).filter(AgentFilter.is(BExporter.TYPE))`. A query with
  no registered agent throws `javax.baja.agent.NoSuchAgentException`, so wrap the lookup in
  `try … catch (NoSuchAgentException)` (`registry.txt:37-50`). Registering one: § 3.

### 4.5 API stability — `com.tridium.*` is private API `[ev: retro n4-course-build-deps-permissions-signing Δ3]` `[ev: retro devguide415-horizons-authoring-security Δ9]`

- The devguide labels public APIs Stable, Evaluation or Development (`apiInfo.txt:16-22`) and says "com.tridium APIs
  should never be used by developers, and no compatibility is guaranteed" (`apiInfo.txt:54`). No label is
  machine-readable; the signals a check can read are the package prefix and `@Deprecated`.
- Prefer the `javax.baja.*` equivalent, or write the function yourself (an exporter: `types/logic-authoring.md`
  § File export, where `BHistoryToCsv` is the course's own private-API example, Lab Instructions p83).
- When a `com.tridium.*` use is unavoidable (the NDriver framework, `com.tridium.ndriver.**`, is the sanctioned
  case), record each class in the module README and pin that dependency's `vendorVersion` floor to the 3-part
  release you built and tested against (§ 1, L7). `lint-private-api-import.sh <module-root>` (G65, also run by
  `report-module.sh`) WARNs every other `com.tridium.` import or qualified use; its default allow-list is the
  NDriver framework (`com.tridium.ndriver.**`, `com.tridium.driver.util.DrUtil`), so a driver module is not
  flooded, `--allow <glob>` adds an entry and `--no-default-allow` drops the list
  `[ev: retro n4-course-handson-ndriver Δ8]` `[ev: retro r10-dr3-driver-lints Δ1]`.

### 4.6 Deprecated API — the target version's list, and the next one's `[ev: issue #1255]`

- Every version publishes its deprecated list (`bajadoc/deprecated-list.html`): 189 entries in 4.13.2.18, 208 in
  4.14.0.162 (1 interface, 38 classes, 22 fields, 142 methods, 5 constructors), 1,224 in 4.15.6.20, 923 of the new ones
  under `javax.baja.bacnet`. `toolbelt/lint-deprecated-api.sh --version <target> [--next <version>] <src-root>` FAILs an
  import of a deprecated type and a call, field or constructor whose receiver resolves to the class of a deprecated
  member with the same arity, and prints the page's replacement text; with `--next` it WARNs what the next version adds.
  The target is the module's `niagara_target` (`report-module.sh --target-version` passes it; a major.minor such as
  `4.14` names the registered version). A receiver it cannot resolve is not judged, so `toString()` or a list's `add`
  gives no row. The lists are kit data, `data/deprecated-api/<version>.tsv`, rebuilt by
  `toolbelt/gen-deprecated-api.sh --all <niagara-help>`. [CERT-doc] `niagara-help/bajadoc/deprecated-list.html`
  (4.14.0.162; `versions/<v>/bajadoc/` for the others). `[ev: issue #1255]`
- `toolbelt/api-inventory.sh [--version <target>] [--next <version>] [--state-line] <module-root>` is the first run of
  an upgrade review: the imports ranked by package, every `com.tridium` import or qualified use with whether the
  module README records it, the uses of an API the target (and, with `--next`, the next version) deprecates, every
  reflection use (`Class.forName(`, `loadClass(`, `getDeclaredMethod(`, `setAccessible(`), and one SUMMARY line that
  `report-module.sh` relays as an ADVISORY row when it has a `--target-version`. It reads and fixes nothing and exits
  0; a root with no `*.java` is exit 3. `--state-line` adds one last row, `INFO  api-state  api_inventory: <the
  summary>`: the optional `api_inventory` field of the module's `BUILD-STATE.md` envelope. Paste it or preview with
  `kit-state.sh set-field <module-root> api_inventory '<summary>'`. Put `--apply` before the root to save it.
  To check public class pages too, supply the next release's local index. For example:

  ```bash
  toolbelt/api-inventory.sh --version 4.14 --next 4.15 \
    --next-pages "$next_bajadoc/allclasses-noframe.html" "$module_root"
  ```

  `api-no-page-in-next` identifies each explicit `javax.baja` import missing from that index. It checks the owner
  of a static import (including `.*`) but does not expand package wildcards. A missing entry is a reason to review
  the import, not proof the class was removed. Without `--next-pages`, the page check stays `not checked`.
  A supplied index that cannot be verified exits 3 without a report. The summary and state field stay unchanged.

  The kit stores only a digest per release. To reproduce `data/deprecated-api/<version>.pages.sha256`, take each
  complete `javax/baja/` class link in the official `allclasses-noframe.html` list (not a comment or a partial tag),
  remove `.html`, replace `/` with `.`, sort the qualified names bytewise and hash the list with SHA-256
  (one LF per name, including the last).
  Check the links against the local pages before registering a release. `[ev: issue #1639]`

### 4.7 Type registry — a `module:Type` that does not exist `[ev: issue #1557]`

- A type spec that names no type (an invented `module:TypeName`, a misspelt one, a type of another version) is found
  only when the module runs: `Sys.getType` throws, an agent never registers, a bog or palette entry loads as an
  unresolved type. The registry is the `META-INF/module.xml` of every module jar of the install (`<type name class>`,
  `module:Name` to class; 4.15.6.20 holds 8826 types in 552 modules), so it can be read before the build runs.
  `toolbelt/type-index.sh --niagara-home <home>` reads it once into `~/.cache/niagara-tools/typeindex/<version>.json`
  (names, classes and slots only, outside the repository; a lint run with no index exits 4 with "type index not
  available, run type-index" and never passes). [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/bql.txt:25`
  names the `module:Type` form in a query (`slot:/a/b/c|bql:select name, toString from control:ControlPoint`),
  `devguide-clean/bog.txt:138-153` in a bog's `t=` attribute with the module read from `m="prefix=module"`, and
  `devguide-clean/registry.txt:64-70` in an agent's `<on type>`.
- `toolbelt/lint-type-spec.sh --version <target> [--index-dir <dir>] <root>` reads `*.java`, `*.js`, `*.bog`, `*.px`,
  `*.palette` and `module-include.xml`. A spec in a type context (the argument of `Sys.getType` and the like,
  `@AgentOn`, a BQL `from` clause, a `t=` attribute, `baja.$` in script) whose module is in the registry and whose type
  is not is a FAIL with the nearest type names; a module the registry lacks is a WARN; the same text in any other string
  is a WARN only when its module is in the registry (a string such as `"Mode:Auto"` is no type). A spec of the module's
  own name is checked against the `<type name>` lines of its `module-include.xml` files. `// type-spec-ok: <reason>` on
  the line above a Java or script line waives it. `report-module.sh` runs it with `--target-version` and prints a SKIP
  row when there is no index. Lexicon keys and dependency floors are § 4.9. `[ev: issue #1557]`

### 4.8 Slot names and defaults — a slot the type does not have `[ev: issue #1557]`

- A slot name that is not on the type (`getSlot("x")`, `set("x", ...)`, a BajaScript `get('x')`, an `n=` of a `.bog`)
  fails when the code runs, at best with a null. Slots are frozen (compiled into the type's class) or dynamic (added at
  run time); a frozen slot is the same on every instance, so the install's own list is complete for the frozen ones, and
  a name that belongs to a frozen slot cannot also be a dynamic one (`[INFER]`: slot names are unique inside a
  component). The bajadoc `<property>`, `<action>` and `<topic>` declarations of docDeveloper list them (4.15.6.20:
  7025, 980 and 162), and `toolbelt/type-index.sh` keeps them with their `@NiagaraProperty` defaults. [CERT-doc]
  `niagara-help/versions/4.15.6.20/devguide-clean/componentModel.txt:36` (frozen and dynamic slots) and
  `devguide-clean/bog.txt:138-153`: a frozen property is saved as a bare `<p n="amplitude" v="35"/>`, a dynamic one
  carries `t=` and flags (`<p n="description" f="o" ... t="b:String" v="hello"/>`).
- `toolbelt/lint-slot-name.sh --version <target> [--index-dir <dir>] <root>` reads `*.java`, `*.js`, `*.bog` and
  `*.palette`. It looks a name up only where it knows the receiver's class: a Java variable declared in the file with an
  indexed class, `this`, or no receiver in a class that extends one (its own `@NiagaraProperty`, `@NiagaraAction` and
  `@NiagaraTopic` names count); a BajaScript variable assigned from `baja.$("module:Type")`; the `<p>` with no `t=` and
  no `h=`, and the `<a>`, of a `.bog` or palette. A name on no class of the chain is a WARN (a dynamic slot is not in
  the index, and `BComponent`, `BComplex` and `BFolder` are not judged, nor a variable of a base class such as
  `BStruct` or `BWidget`
  whose value is a subclass); a name that is a slot of another kind, such as
  `getAction("enabled")` of a property, is a FAIL. `// slot-name-ok: <reason>` on the line above waives a Java or script
  row. `type-index.sh slots --kind action <module:Type>` lists the action slots of a type and its supertypes (the check
  a link into an action needs, #1271). `[ev: issue #1271]`
- A property that copies a Tridium default says so with `// tridium-default: module:Type.slot` on the line above its
  `@NiagaraProperty`; the lint then compares `defaultValue` with the docSource literal in the index (white space aside)
  and WARNs a difference. A property with no marker is never compared: most defaults are the module's own choice. An
  index built without `--source` holds no default, and the row is an ADVISORY one. `report-module.sh` runs the lint with
  `--target-version` and prints a SKIP row when there is no index. Not documented by Tridium: that the saved form of a
  frozen property has no `t=` in every case (the example above shows it for a simple value; the lint reads only the bare
  `<p>`). `[ev: issue #1557]`

### 4.9 Lexicon keys and dependency floors `[ev: issue #1557]`

- A lexicon key that does not exist is not an error at run time: `Lexicon.getText` returns the KEY, so the operator
  sees `fan.mode.titel` where a title belongs (`types/lexicon.md` § 1). The index keeps each module's lexicon key
  names (the root lexicon of its jars, `<module.xml name>.lexicon`; names only, never a value), so a key written in
  code can be compared before the module runs. `toolbelt/lint-type-spec.sh` reads these forms, each with the module
  named beside the key: `%lexicon(module:key)%` in a facet, a format, a `.px` or a script string
  (`types/structure.md` § Lexicon key catalogue); `Lexicon.make("m"[, cx]).getText("k")` and `getHtmlSafeText`;
  the same through a variable bound by `Lexicon.make("m")` or `LexiconModule.make("m")`;
  `new LocalizableRuntimeException("m", "k", args)` and `toLocalizable("m", "k", args)` (`types/lexicon.md` § 3).
  A key of the registry's lexicon of that module, or of the module's own `module.lexicon` / `<module>.lexicon`
  files, is present. A key that neither has is a FAIL with the nearest keys; through `Lexicon.get` (null is its
  answer for an absent key), or in the module's own lexicon, a WARN. `Lexicon.make(Type.class)`, a key or a module
  built at run time (`"prefix." + x`) and a call over several lines are not read. An index built before lexicons were
  recorded gives one SKIP row with the `type-index.sh --niagara-home <install>` command that rebuilds it; nothing is
  judged then. 4.15.6.20 holds 20943 key names in 199 modules.
- **Dependency floor.** The part build script is the only source-side floor (`module-include.xml` holds only
  `<types>`, § 2): `api(":baja:4.14.0")`, the legacy `"Tridium:alarm-rt:4.12"`; a plain `api(":baja")` takes the
  plugin's. The lint compares a written floor with the vendorVersion the target install has of that module
  (`module.xml`): above it is a FAIL (the module cannot load there), below its major.minor a WARN (the API added since
  is unchecked; pin the floor you built against, § 1). The 3-part form itself stays L7 of `lint-structure`
  (`types/structure.md`); this check compares the number with the install and does not repeat L7.
- **Undeclared module.** A registry type in a type context (`Sys.getType`, `@AgentOn`, a BQL `from`, a `t=`) of a part
  whose build script (the nearest directory above the file with a `moduleManifest`) declares no dependency on the
  type's module is a WARN: javac sees a type only through a declared dependency, since the flat-file repositories of
  `niagara_home` carry no transitive ones (§ 1.1; `[INFER]` from the supertype rule there), and the generated
  `module.xml` lists only the declared ones. `baja`,
  `nre`, the module's own types and a file with no build script above it are not judged.
  `lint-vendor-floor` is unrelated: it is the browser-API floor of vendored JavaScript. `[ev: issue #1557]`

### 4.10 Watching another module's slot — a service, no polling `[ev: issue #1559]`

Module B keeps a value in a slot of its service; module A has to react when it changes. A timer that reads the slot
every few seconds costs a callback on the shared engine thread and is late by up to a period. Two ways need no timer:

1. **A link, no code.** Link B's slot to a slot of A's component (the wire sheet, or a link the module adds). A
   component with a link while it runs counts as subscribed, and the link carries each change; the link is dropped
   when the component stops. This is the default whenever the value only has to reach a slot of A.
   `[ev: code BComponent.java:408-414]` `[ev: corpus B802]`
2. **A `Subscriber` on the service, when A has to run code.** Declare the dependency on B's rt part (§ 1:
   `api(project(":moduleB-rt"))`), find the service once, subscribe it at depth 0, pick the slot out of the event,
   and release it in `stopped()`:

```java
public class BModuleAFollower extends BComponent {
  private static final String SERVICE = "moduleB:ModuleBService";   // § 4.1; or BModuleBService.TYPE
  private static final String SLOT = "reading";

  private Subscriber watch;                              // guarded by this
  private volatile BValue lastSeen;

  @Override public void started() throws Exception {
    super.started();
    if (Sys.atSteadyState()) attach();
  }

  @Override public void atSteadyState() throws Exception {
    super.atSteadyState();
    if (isRunning()) attach();
  }

  @Override public void stopped() throws Exception {
    detach();
    super.stopped();
  }

  private synchronized void attach() {
    if (watch != null || !isRunning()) return;
    BComponent service = Sys.getService(Sys.getType(SERVICE));   // ServiceNotFoundException when B is absent
    watch = Subscriber.make(e -> {
      if (e.getId() == BComponentEvent.PROPERTY_CHANGED && SLOT.equals(e.getSlotName())) lastSeen = e.getValue();
    });
    watch.subscribe(service, 0, null);
  }

  private synchronized void detach() {
    if (watch != null) watch.unsubscribeAll();
    watch = null;
  }
}
```

- `Sys.getService(Type)` throws `ServiceNotFoundException` when no service of the type is mounted, so a module that
  can run without B catches it and tries again at steady state. `[ev: code javax/baja/sys/Sys.java:358-364]`
- The lookup is the same call for a service of this module or of another (§ 4.2): a `Subscriber` never checks the
  module of what it watches. `[ev: corpus B802]`
- Attaching at both `started()` and `atSteadyState()` is the timer rule applied to a lookup: a component dropped on a
  running station never sees `atSteadyState()`. That B's service may not be started yet while the station loads is
  `[INFER]`; the guard makes the example safe either way.
- `event()` runs on the thread that set B's slot, not on one of A's: keep it short, as above, and hand slow work to a
  worker (`templates/background-worker`). A burst of sets is a burst of events; keep the last value, not a queue.
- The pattern with a bounded set of rows and a batch subscribe is `templates/subscriber/`; a watch of every instance of
  a type is a `TypeSubscriber` (`types/logic-authoring.md` § Author-side SPIs).

---

## 5 · Version pinning summary

| Source | Stamped into |
|---|---|
| `defaultModuleVersion("X.Y.Z")` in GROUP `build.gradle.kts` | OEM sibling `<dependency vendorVersion="X.Y">` (major.minor only) |
| Tridium dep floor (e.g., `4.14.0`) in part `build.gradle.kts` | `<dependency vendor="Tridium" vendorVersion="4.14.0"/>` |
| `compileOnly(files("$niagara_home/bin/ext/jetty-all-compact3-*.jar"))` | Nothing in module.xml; jar path is build-host absolute → never commit to source |
| `uberjar(...)` | Nothing in module.xml; classes merged directly into the module jar |

---

## 6 · Checks worth adding

**`agent-on-target-exists`** (proposed lint WIR-G6): every `<on type="mod:Name">` in
`module-include.xml` must resolve to a `<type name="Name">` registered in the module
named `mod` (either in the same `module-include.xml` or in a declared `<dependency>`).
A typo produces a **silent UI failure** — the agent simply never appears in Workbench,
with no error at build or deploy time. `[ev: odd/tasks/kit-improvement-candidates-2026-09-19.md § Part 1d (WIR-G6)]`

**Choose one dependency path.** Use `api` for a Niagara module part. Use `uberjar` to include an external
library in the generated module. [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/build.txt:195-203`

`lint-uberjar-api-conflict.sh` warns when one `*.gradle.kts` declares the same `group:artifact` under both
`uberjar` and either `api` or `implementation`, even with different versions. The kit compares coordinates,
not the resolved dependency graph. Check the generated manifest and bundled classes before concluding that
two copies were loaded or that one shadows the other. `[ev: corpus B617 §617.2]`

---

## 7 · Reading a shipped module's manifest — `nh module`

Before declaring a dependency on a Tridium part, or copying its permission requests, read the shipped
`module.xml` through niagara-help instead of unzipping jars: `nh module <part|module|glob>` (`nh` =
`python3 ~/niagara-research/niagara-help/tools/niagara_help.py`) prints the dependencies with their floors, the
reverse dependencies (who requires this part), counts of types/agents/defs and the java-permissions by profile;
`--types`, `--agents`, `--permissions`, `--defs` and `--json` narrow it, and `--niagara-version <v>` (before the
subcommand) picks another indexed release. Excerpt, 4.15.6.20 index:

```text
$ nh module kitControl-rt
VENDOR: Tridium 4.15.6.20
DEPENDENCIES (11):
  alarm-rt       Tridium 4.15.6
  baja           Tridium 4.15.6
  bql-rt         Tridium 4.15.6
  control-rt     Tridium 4.15.6
  …
REVERSE DEPENDENCIES (2):
  kitControl-ux  requires 4.15.6
  kitControl-wb  requires 4.15.6
JAVA PERMISSIONS (15):
  station    java.lang.RuntimePermission "modifyThread"
  …
```

A shipped part's permission list is what Tridium requests, not a template for yours: request only what your code
needs (`types/structure.md` § `module-include.xml` vs `META-INF/module.xml`). Which class and agents a single type
has: `nh type` (`types/structure.md` § Naming).

---

**See also:** `types/structure.md` (L6/L7 dep-floor lint, module-include.xml vs module.xml),
`types/third-party-libraries.md` (Shadow/uberjar bundling, classloader delegation order),
`types/logic-authoring.md` (TYPE anchor lifecycle, `Sys.getService` usage).
