# Type: module structure — the layout, naming, and a conformance lint (`lint-structure.sh`)

The shape a Niagara N4 module must have on disk, and the L1–L18 checklist `lint-structure.sh` enforces (L8 is `verify-module.sh`'s). Grounded
in how Tridium/Honeywell lay out their own modules and an audit of our four. `[ev: corpus B817]` The title, the table and every citation
name the rules the lint reports (seventeen IDs: L1 to L7, L3b, L9 to L18); `TestStructureDocListsEveryRule` (`go/internal/lint/rules/structure/doc_test.go`)
fails when this table and the lint's rule texts differ. `[ev: retro doc-coverage-audit Δ5]` `[ev: retro doc-coverage-audit Δ9]`

## Layout — one `moduleName`, per-profile parts `[ev: corpus B817]`
- A module splits into per-`runtimeProfile` artifacts `<module>-{rt,ux,wb,se,doc}`: `-rt` runtime (compact3, every
  host), `-ux` browser (BajaScript), `-wb` Workbench (Swing), `-se` code that depends on Java SE APIs (JDBC, AWT,
  Swing; § The `-se` (Java SE) runtime profile), `-doc` help. The parts are declared in the root `niagara-module.xml`; the
  plugin writes the `<moduleParts>` element of the generated `META-INF/module.xml`, never an authored file.
  `[ev: corpus B1313 §1313.3 C2-C3]` `[ev: retro devguide415-horizons-authoring-security Δ8]`
- **Allowed part dependencies** (devguide `modules.txt:148-155`): `rt`→rt · `ux`→rt, ux · `wb`→rt, ux, wb ·
  `se`→rt, ux, wb, se · `doc`→none, and nothing depends on a `doc` part. An `api(":<mod>-wb")` in an `-rt` or `-ux`
  part's build script is a layering error.
- Help ships as a `doc` PART of the code module (the devguide's form, `deployingHelp.txt:8`) or as a separate
  `doc*` module; both are legitimate (§ -doc help profile authoring recipe).
- Author-side source tree: `<MOD>-rt.gradle.kts` + `module-include.xml` + `module.lexicon` + `module.palette` +
  `src/com/<vendor>/<MOD>/…` (+ `srcTest/` for tests, `rc/` for `-ux`). `[ev: corpus B817]`
- **One Java package belongs to one module part.** Code the `-rt` and `-wb` parts both need is either duplicated
  or moved into its own utility module (`types/utility-lib.md`); a package is never split across parts or modules.
  N4 loads the first copy and shadows the other; Niagara 5 refuses split packages. Check:
  `toolbelt/split-package-check.sh` (`types/issues-and-gotchas.md` D4c). `[ev: corpus B1417 §1417.3 a-b]` `[ev: retro course-recordings Δ1]`

## Naming — `javax.baja.*` = framework API, `com.<vendor>.*` = your code `[ev: corpus B817]`
- Tridium declares PUBLIC framework types under `javax.baja.<domain>` (e.g. `javax.baja.control.BControlPoint`) and
  keeps implementation under `com.tridium.<module>`. Honeywell/OEM modules use `com.<vendor>.<module>` throughout
  (ours: `com.angeles.<Module>`) — a leaf/OEM module NEVER declares `javax.baja.*` types.
- One public `@NiagaraType` per `.java` file; `BXxx` class naming. `[ev: corpus B817]`
- **Module name: uppercase-first here, lowerCamel at Tridium** (`kitPx`, `webChart`). `scaffold-module.sh` uses one
  word for the module and for its class names (`ZoneRoom-rt`, `BZoneRoom`), so it takes `ZoneRoom` and refuses
  `zoneRoom`. Settle the name with the client before the scaffold: it is in every type spec and every saved station.
  (#1746)
- A `com.tridium.*` import is private API (`types/module-wiring.md` § 4.5).
- **Which class, agents and views a shipped type has:** `nh type <module:Type>` (`nh` and version selection:
  `types/module-wiring.md` § 7) prints the module, the class, javadoc/source availability, the agents registered
  ON the type (views, editors, handlers) and the types it is itself an agent on. Excerpt, 4.15.6.20 index:

  ```text
  $ nh type ldap:LdapAuthenticationScheme
  MODULE: ldap-rt (ldap-rt.jar)
  CLASS: com.tridium.ldap.BLdapAuthenticationScheme
  AGENTS ON THIS TYPE (5):
    ldap:FoxLdapUsernamePasswordClientAuthnHandler  com.tridium.ldap.BFoxLdapUsernamePasswordClientAuthnHandler  (ldap-rt)
    …
    ldap:LdapWbDialogHandler  com.tridium.ldap.ui.BLdapWbDialogHandler  (ldap-wb)
  AGENT ON (1):
      on: baja:AuthenticationScheme
  ```

  The type name comes from `module.xml`, never from the class name; `nh module <part> --types` lists every one.

## `module-include.xml` vs `META-INF/module.xml` `[ev: corpus B817]`
- You AUTHOR `module-include.xml` (the `<type>` list). The gradle plugin GENERATES `META-INF/module.xml` from it.
- **After renaming or deleting a type, delete `module-include.xml` (or its stale `<type>` line) and rebuild.** The
  build adds lines for new `@NiagaraType` classes but never rewrites or removes an existing line, so a renamed
  type keeps a dangling registration (METHODOLOGY § Schema / upgrade safety). `[ev: corpus B1233 §1233.4]` `[ev: corpus B1417 §1417.3 e]` `[ev: retro course-recordings Δ1]`
- A hand-authored `META-INF/module.xml` in source is WRONG (L6): it will be overwritten and drifts from the plugin
  output. Edit `module-include.xml`; never the generated manifest. `[ev: corpus B817]`
- **A class without the `B` prefix can still be a type, but by hand:** the annotation processor emits `<type>` lines
  only for `B`-prefixed classes, so a non-`B` type needs its `module-include.xml` entry and its slot code written by
  hand. Keep the `B` prefix. `[ev: corpus B1417 §1417.3 d]` `[ev: retro course-coverage Δ10]`
- **`module-permissions.xml` — developer source-only permission declaration (JVM sandbox layer):** a module that needs JVM-level capabilities (network access, reflection, JMX) declares SEMANTIC group names in `src/module-permissions.xml` using `<niagara-permission-groups type="…"> / <req-permission> / <name>NETWORK_COMMUNICATION</name> / <purposeKey>…</purposeKey> / <parameters>…`. This is a distinct concern from the RBAC bit checks in `dashboard.md §RBAC` and from `module-include.xml`; it governs what the module's JVM code is ALLOWED to do, not what a station user is allowed to do. [ev: corpus B18 §18.4.1] Six of the groups (REFLECTION, ACCESS_CLASS, MBEAN_PERMISSION, THIRD_PARTY_PERMISSION, PROTECTION_DOMAIN, HSM_SIGNING) also need a signed, trusted module, or the station drops them with a WARNING (`build-verify.md` § Signing per deploy target). [ev: corpus B1312 §1312.3 C1]
- **Source→runtime inlining:** the Gradle plugin INLINES the source `<permissions>` element (its `<niagara-permission-groups>` children) into the built JAR's `META-INF/module.xml`; the NRE expands each group at load (`NiagaraPermissionGroupFactory.parse`, baja `com/tridium/sys/module/NModule.java:450-452`), and a `<java-permissions>` child is read directly (`:444-447`). There is NO `module-permissions.xml` in a deployed module jar (the only copy in the corpus is the wizard template under `wbutil-wb/rc/`). To inspect deployed grants: `unzip -p <mod>-rt.jar META-INF/module.xml | grep -A20 permissions`. [ev: corpus B18 §18.4.2-18.4.3; B777 §777.4]
- **Profile scoping** — each `<niagara-permission-groups>` block carries `type="station"`, `"workbench"`, or `"all"`. A `type="workbench"` group is never granted on the station daemon. A permission needed by the NRE MUST be declared under `type="station"` or `"all"`; declaring it only under `type="workbench"` silently leaves the daemon ungrated. Verify the deployed partition: `unzip -p <mod>-rt.jar META-INF/module.xml | grep -B2 'java-permission'`. [ev: corpus B18 §18.4.7]
- **Start from `templates/module-permissions.xml`** (the wizard shape: `<permissions>` root, three
  `<niagara-permission-groups>` blocks `all`/`workbench`/`station`, devkit-wb 4.14.0.162
  `organized/devkit/devkit-wb/extracted/gradle/includes/niagara/module-permissions.xml.vm:1-19`, with commented NETWORK_COMMUNICATION, REFLECTION,
  MANAGE_EXECUTION requests as in course `Labs/Lab9 Multithreaded/module-permissions.xml`, plus a commented `<opt-permission>`).
  `<name>` and `<purposeKey>` are both required; `purposeKey` may be a lexicon key of the module, else the text is
  shown as-is (devguide 4.15.6.20 `security/requestingPermissions.txt:40-80`). `[ev: retro n4-course-authoring-files-and-libraries Δ2]`
- **Check it with `toolbelt/lint-permissions-xml.sh <module-root>`**: FAIL a root other than `<permissions>` or a
  group `type` other than `station`/`workbench`/`all`; WARN a request without `<name>` or `<purposeKey>` and a
  `new File("/…")`/`Paths.get("/…")` in `-rt` code (outside `Sys.getStationHome()`). `[ev: retro n4-course-authoring-files-and-libraries Δ2]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/requestingPermissions.txt:63-79`: the root is
  `<permissions>`; a group `type` is `station`, `workbench` or `all`; `<name>` and `<purposeKey>` are both required.
  Not documented by Tridium (`lint-permissions-xml`): the silent drop of a request under another root, and the
  absolute-path WARN (a local rule).
- **When a privileged call fails** with `AccessControlException`: read the `java.*` permission it names, find the
  group that grants it in devguide `security/requestingPermissions.txt`, add the request, rebuild. For a feature
  that can run without it, request it as `<opt-permission>` and catch `AccessControlException` where it is used
  (`requestingPermissions.txt:51-54,142`).
- **Security Manager card** (devguide 4.15.6.20 `security/securityManager.txt`; 4.13/4.14 not verified):
  - Debug: the `security.niagaraPolicy` log at FINE/FINER/FINEST (DebugService or Logger Configuration, `:44`), or
    start with `-@Djava.security.debug=access,failure` (`:58-62`).
  - `niagara.security.manager.disable` (`:86-98`) does not turn the security manager off: with the
    `smDeveloperMode` licence feature it switches to the logging Developer Security Manager (denials are logged to a
    file while the app runs on, `:112`); without the feature the NRE logs a WARNING and nothing changes. Development
    only. `[ev: corpus B1417 §1417.2]` `[ev: retro course-coverage Δ4]`
  - File I/O needs no permission under `Sys.getStationHome()` and `Sys.getNiagaraSharedUserHome()` (`:122-124`);
    write there, not to an absolute path.
  - What a module was granted: Spy › securityInfo › Policy Spy (`requestingPermissions.txt:653`); the startup
    console listing is turned off with `niagara.security.logPermissionGroups=false` (`:596`).
  `[ev: retro devguide415-horizons-authoring-security Δ5]` `[ev: corpus B1312 §1312.1]`

### Canonical per-module descriptor table `[ev: corpus B960 §960.4]`

Every module ships these five files (some may be empty stubs for minimal modules):

| File | Location | Role | Goes into |
|------|----------|------|-----------|
| `niagara-module.xml` | module root | module identity (`moduleName`, `preferredSymbol`, `runtimeProfiles`) | checked by build; not in a jar |
| `<part>/module-include.xml` | per runtime-profile part | production type registry (`<type name=… class=…>`) | the production **jar** |
| `<part>/moduleTest-include.xml` | per runtime-profile part | test type registry — test types ONLY | the **moduleTestJar** (never the shipping jar) |
| `<part>/module.palette` | per runtime-profile part | Workbench drag-drop palette (`bajaObjectGraph`) | the production jar |
| `<part>/module.lexicon` | per runtime-profile part | i18n string table (`key=value`) | the production jar |

**Critical separator:** `moduleTest-include.xml` is a SEPARATE file from `module-include.xml` — it is NOT
a section of `module-include.xml` and the two must never be merged.  A test type that leaks into
`module-include.xml` ships in the production jar, making test code available on production stations.
The Gradle plugin emits a distinct `moduleTestJar` output task that includes the test registry; the
regular `jar` task does not. `[ev: corpus B958 §958.4, B960 §960.4]`

## The good-module checklist — L1–L18 (`lint-structure.sh <module-root>`) `[ev: corpus B817]`
Row format: `FAIL|WARN  lint-structure  <path>  L<n>: <reason>`. Exit **0** clean · **1** any FAIL · **3** usage.
`.deploy-baseline/` subtrees are PRUNED (a deploy snapshot is not source). `[ev: corpus B817]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/modules.txt:44-49`: the runtime profiles `rt`, `ux`, `wb`
and `se` and what each part may hold. Not documented by Tridium (`lint-structure`): the L1 to L18 rows are the kit's
own conformance checklist (B817), not a platform rule.

| L | Checks | Verdict | Real shape that proved it |
|---|---|---|---|
| L1 | every `.java` package is `com.<vendor>.<Module>[.<sub>]`, consistent | FAIL | all four modules PASS |
| L2 | exactly one public `@NiagaraType` per `.java` file | FAIL | all four PASS |
| L3 | legacy or no map: a `…/model/` directory holding a `.java` file that imports `javax.baja.*` WARNs once per directory (advisory). Strict (`modularity: strict` in `<module-root>/MODULE-MAP.md`), per file of every `-rt`/`-ux`/`-wb`/`-se` part: a Baja-free class (no `javax.baja`/`com.tridium` import, no `@NiagaraType`) outside a role package FAILs (`-rt`, `-wb`, `-se`: `model/`; `-ux`: `route/`, `service/` or `model/`); a `model/` class importing a `javax.baja` or `com.tridium` type FAILs at the import line; a `model/` class `<C>` with no `<C>Test.java` anywhere under the part's `srcTest/` FAILs | WARN legacy · FAIL strict | my-module `wb/model/` isolated ✓; ModuleA/CompPan keep it flat (advisory); client modules A–C have no `model/` in any part, which the legacy row cannot see `[ev: retro modularity-strict-new Δ3]` |
| L3b | strict only: a `model/` class importing a type of one of the module's own packages that is not a `model` package (any part's `src/`) FAILs at the import line — `model/` depends only on `model/` and libraries | FAIL strict | `[ev: retro modularity-gaps Δ1]` |
| L4 | `module.lexicon` present AND non-empty (≥1 `key=value`) when ≥1 type is declared | FAIL | my-module-rt + -ux lexicons EMPTY → **L4 FAIL** |
| L5 | `module.palette` present AND non-empty (≥1 named `<p n=` entry) on every `-rt` part. A module whose map declares `type: library` (§ Module map) may ship no palette; a palette it does ship is still judged; the undeclared row says how to declare it (`types/utility-lib.md` § 6) `[ev: retro doc-coverage-audit Δ22]` | FAIL | empty palette = the B788 footgun |
| L6 | source ships `module-include.xml`, NOT a hand-authored `META-INF/module.xml` | FAIL | plugin generates the manifest |
| L7 | every `<dependency>` `vendorVersion` is a 3-part floor (`4.14.0`), not 2-part or the 4-part self-stamp `[INFER — kit rule; B784 §784.2 records a valid 2-part legacy floor]` | FAIL | mutation `:baja:4.14` (2-part) → **L7 FAIL** |
| L8 | signed jar present (`NIAGARA4`/vendor `.SF`+`.RSA`) | not run by this lint: `verify-module.sh` `signed` | a source lint has no jar |
| L9 | no empty skeleton part — a `-wb`/`-ux` part with 0 `.java` under `src/` AND no named palette entry. The `-ux` part of a module whose map declares `type: theme` (§ Module map) passes when it holds at least one `.nss` file, and FAILs without one; the kind is never inferred from the missing files, and the undeclared `-ux` row says how to declare it | FAIL | ModuleB-wb (0 source, empty palette) → **L9 FAIL** |
| L10 | no absolute HOST path in a `gradle.properties` (every one under the module root, then each parent's up to the `.git` sentinel; tracked or not). `niagara_home`, `niagara_user_home`, `nodeHome`, `org.gradle.java.installations.paths`: WARN in a client tree (migrate to the user-level file), FAIL inside the kit's `fixtures/` or `templates/`. `user_home`: FAIL everywhere (§ L10 doctrine) `[ev: retro doc-coverage-audit Δ6]` | WARN · FAIL | client `ModuleA`/`CompPan` `gradle.properties` hardcode `C:\Honeywell\…` → **L10 FAIL** (`.deploy-baseline/` pruned) |
| L11 | a `srcTest` mixing pure-JUnit + Baja (`BTest`/`BTestNg`) declares BOTH `moduleTestImplementation(":test-wb")` AND junit declarations (or splits source sets) | FAIL | ModuleA-rt/CompPan-rt declare only `:test-wb` → **L11 FAIL** |
| L12 | the module root's `gradle.properties`, when there is one, carries `org.gradle.java.installations.auto-detect=false` uncommented (§ JDK-pinning block) | FAIL | R10-D8 |
| L13 | the first `niagara_home=` of each `<group>/*/gradle.properties` (the group is the module root's parent) agrees; when two differ, every sibling that sets one gets a row | FAIL | three modules of one station built against three installs (§ L10 doctrine) |
| L14 | the gradle root's `settings.gradle.kts` (the module root's, else the nearest ancestor's up to the `.git` sentinel) does not pin `gradlePluginVersion` to a string literal (read as Kotlin code: comments and literal contents out) | FAIL | `-PniagaraPluginVersion` must apply |
| L15 | the root `build.gradle.kts` beside that `settings.gradle.kts`, when it applies `com.tridium.niagara-signing`, carries `allowDefaultProfile.set(false)` and the `niagaraSigning` block (`templates/signing-root.gradle.kts`; a release build: `templates/signing-restricted.gradle.kts`); a root it cannot scan is the same WARN. A FAIL, not a WARN, when the module root's `BUILD-STATE.md` records an `expected_signer` other than `unknown` `[ev: issue #1481]`; `scripts/audit-signing-roots.sh <client-dir>` lists the gradle roots of a client tree that still lack the block | WARN · FAIL (a recorded signer) | a wizard root signs with the development key |
| L16 | the signing profile that gradle root's `gradle.properties` names (`niagaraSigningProfile`) keeps a validity − refresh margin of at least `signingprofile.MinMargin`; a named profile that does not exist is a WARN (margin unchecked) | FAIL | the plugin re-mints the key at every signing |
| L17 | `module.palette` type specs: a dotted Java class name in `t=`, or `<symbol>:B<Type>` for a type the module declares as `<Type>`, the symbol mapped to this module, compared ignoring case (the `moduleName` of a gradle file in the part directory, else in the module root, else the part directory name; another module's symbol is not judged) | FAIL (a symbol remapped to another module by a later `m=`, a palette holding `<p` that is not well-formed XML: WARN) | `[ev: retro course-coverage Δ20]` |
| L18 | a class that extends `BLoginTemplate` stands in a dashboard `-rt`: the `-rt` part that holds a `BWebServlet` itself, or whose `<module>-ux` sibling does (`types/dashboard.md` § The module ships its own login; `templates/dashboard-login`). A login in any other part — a separate `<X>Login` module, a `-ux`, a `-wb` — is the retired design. A dashboard with a servlet and no login template is not flagged: the stock login stays supported (`applyLogin` false, an empty `loginTemplate` slot) | FAIL | `[ev: issue #1120]` a login module copied from an older sibling built, passed `verify-module` and shipped |

`[ev: corpus B817]` for every row. Deeper cites B817 carries: lexicon/palette STANDARD ← B780/B759 (§817.4), the
empty-lexicon/empty-palette AUDIT that fires L4/L5 ← B788; L6 ← B790 §14; L7 ← B784; L8 ← B807; L10/L11 ← B815 §815.12.

### Lexicon key catalogue (what L4's keys must look like)

The framework reads only these forms; any other key is dead for that purpose. `[ev: retro n4-course-lexicon-logging-testing Δ1]`
`[ev: retro devguide415-lexicons-ux-i18n Δ1]`

| Key | Shown as | Read by |
|---|---|---|
| `<slot>=` (bare slot name) | the slot's display name | `NSlot.java:42` `Lexicon.make(module, cx).get(this.name)` |
| `<Type>.displayName=` | the type's display name (palette, New menu) | `NTypeInfo.java:178` `get(getTypeName() + ".displayName")` |
| `<tag>=` (bare enum tag) | the frozen enum value's display text | `EnumType.java:50` `get(entry.tag)` |
| `%lexicon(<module>:<key>)%` in a facet value | e.g. `TRUE_TEXT`/`FALSE_TEXT` text | `BFormat.java:77,452` (a BFormat call, any key) |

All [CERT]: the first three under `organized/baja/baja/vineflower/com/tridium/sys/{schema,registry}/`, `BFormat.java` under
`organized/docSource/docSource-doc/extracted/baja/javax/baja/util/`; cross-read in corpus B1305 §1305.1 and B1236 §1236.3.
A `Type.slot` key is never read for the slot, and a bare `<Type>=` key does nothing for the type (it falls back to
`toFriendly(<Type>)`, `NTypeInfo.java:183`). `toolbelt/slot-coverage.sh` checks both: the parse mode
counts a type only through `<Type>.displayName` and WARNs a bare `<Type>=`; `per-slot` counts only bare slot keys and
prints a `DOTTED` row for a `Type.slot` key that is the only key of an annotated slot. A coverage check counts only
the key forms the framework looks up; a form it ignores is reported, never counted. `[ev: retro r8-t9g-actions Δ2]`
How a key resolves (module chain, locale order) and lexicon-only translation modules: `types/lexicon.md` § 1-2.

## L10 doctrine — host paths live in the user-level gradle.properties `[ev: retro gradle-properties-consistency Δ3]` `[ev: retro r10-user-level-gradle-keys Δ1]`

L10 fires when `gradle.properties` gives an absolute host path to `niagara_home`, `niagara_user_home`, `nodeHome`, `org.gradle.java.installations.paths` (the four host build-location keys: a WARN to migrate them; a FAIL inside the kit's fixtures or templates, K16) or `user_home` (always a FAIL). The correct pattern is:

1. **Commit a template** `gradle.properties` with paths commented out (or with a safe placeholder), so a fresh checkout builds without host-path edits.
2. **Set the four host build-location keys in the user-level `gradle.properties`** (`~/.gradle/gradle.properties` in WSL/Linux, `%USERPROFILE%\.gradle\gradle.properties` on Windows (`$GRADLE_USER_HOME/gradle.properties` when `GRADLE_USER_HOME` is set)), once per machine. Gradle reads that file before the build root's `gradle.properties` and a command-line `-P` beats both, so `build.sh -P…` keeps working (`[ev: https://docs.gradle.org/current/userguide/build_environment.html, read 2026-10-24]`).
3. **`build.sh` overrides `niagara_home` via arg 3** — so a WSL build always gets the correct path from the operator regardless of what `gradle.properties` says. But a Windows `gradlew` build reads `gradle.properties` directly and will fail if it still points at a Windows path that differs on the build machine.
4. **`org.gradle.java.installations.paths` / `auto-detect`:** commit `org.gradle.java.installations.auto-detect=false` (L12 requires it, uncommented, in a module-root `gradle.properties`) and at most a commented-out `paths=` line. Without it Gradle auto-detects, which is machine-dependent and can pick the wrong JDK major (the "gradle :jar with the default JDK is NOT a build" hazard). The user-level file sets the real path.

**Why this matters:** three modules in the same group deploying to ONE station had three different `niagara_home` versions in committed `gradle.properties`. A WSL `build.sh` build (which overrides niagara_home) masked the divergence — all jars were major-52. A Windows `gradlew` build would have picked up the divergent paths and built against different API versions. [ev: retro gradle-properties-consistency Δ3]

5. **`nodeHome` is a REQUIRED `gradle.properties` key for any ux/JS module** (alongside `niagara_home` and
   `org.gradle.java.installations.paths`).  Without it the Grunt/babel build task cannot locate Node.  Add
   it to the `.EXAMPLE` template (commented-out or with a placeholder) and to the user-level `gradle.properties`.
   Corroborated by the SDK `gradle.properties.EXAMPLE` (`nodeHome=` at line 8–9). `[ev: corpus B960 §960.3]`

6. **Point `org.gradle.java.installations.paths` at Niagara's own bundled JRE, not a system JDK:**
   use `<niagara_home>/jre` (the JRE folder shipped inside the Niagara installation).  Set
   `org.gradle.jvm.toolchain.auto-detect=false` and `org.gradle.jvm.toolchain.auto-download=false`
   alongside it.  This guarantees the Gradle compiler matches the runtime bytecode level exactly —
   using a system JDK risks a different major version and produces a jar the NRE rejects.
   `[ev: corpus B960 §960.3]`

7. **New-module bring-up — set the keys once in the user-level `gradle.properties`:** a fresh
   scaffold's `gradle.properties` JDK/node block is COMMENTED. Before the first build, set
   `niagara_home`, `niagara_user_home`, `nodeHome`, and `org.gradle.java.installations.paths` in the
   user-level file (point 2; `BUILD-LOOP.md` bring-up step 2) — one file per machine, so every module
   in the group targets the same `niagara_home`. A **ux/JS module** (`-ux` profile) needs the node and
   JDK keys (points 5–6). Also align `gradlePluginVersion` and `settingsPluginVersion` in
   `settings.gradle.kts` to a sibling's SDK family (each Niagara install ships exactly one plugin
   version — see `build-verify.md`). `[ev: corpus B1016]` `[ev: retro r10-user-level-gradle-keys Δ1]`
   > **Superseded (2026-10-24, R10-D8):** "copy `niagara_home`, `niagara_user_home`, `nodeHome`, and
   > `org.gradle.java.installations.paths` from an existing sibling module that deploys to the same
   > station and SDK family." Copying them committed host paths that L10 forbids.

## JDK-pinning block in `gradle.properties` (REQUIRED for every module)

**A module-root `gradle.properties` MUST carry `org.gradle.java.installations.auto-detect=false`**, uncommented: without it `lint-structure` L12 FAILs. The machine-specific `org.gradle.java.installations.paths` goes in the user-level `gradle.properties` (R10-D8), so the scaffold emits it commented-out at most. For the full pinning recipe and what each key does, see §L10 doctrine above. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ16]`

## Gradle files of a module: what every one carries (a copy checklist)

There is no kit-owned gradle plugin: each part script repeats the same blocks, so copy them from the nearest
fixture or template and keep this list true. `tests/gradle-checklist.bats` (`GC1`-`GC5`) reads every `*-rt`, `*-ux`,
`*-wb` and `*-doc` `.gradle.kts` under `fixtures/` and `templates/`, and the root `build.gradle.kts` of each fixture.

**Every part script (`<MOD>-<profile>.gradle.kts`)**

- A header `Copyright <year> Example. All Rights Reserved.` (the holder is `Example` in the kit; the scaffold
  replaces it by `--vendor`).
- `plugins { }` with `com.tridium.niagara-module`, `com.tridium.niagara-signing` and
  `com.tridium.convention.niagara-home-repositories`. The last one is not inherited from the root: a `-wb` part that
  leaves it out cannot resolve `:baja` and the other installed modules (`types/wb-widgets.md`).
- `com.tridium.bajadoc`, `com.tridium.niagara-jacoco` and `com.tridium.niagara-annotation-processors` together, in a
  part that declares Baja types (all of them but the library parts and `-doc`, which carry none of the three).
- `description = "..."`.
- `moduleManifest { moduleName.set("<MOD>") ; runtimeProfile.set(<rt|ux|wb|...>) }` with the `RuntimeProfile.*` import.
  The vendor and its version are not set here: the root does (below).

**Not in a part script**

- *Java 8.* No part script sets a source level (only `kitCommon-rt` adds `options.release.set(8)`, for its pure
  tests). The bytecode level comes from the JDK 8 the build runs on: the pin of the section above (L12) and
  `build.sh`, which supplies the path (`build-verify.md`).
- *Signing properties and the vendor.* They live in the gradle root's `build.gradle.kts`: `vendor { defaultVendor(...)
  defaultModuleVersion(...) }`, `signingServices { signingProfileFactory { allowDefaultProfile.set(false) } }` and
  `niagaraSigning { aliases ... signingProfileFile ... }` read from `niagaraSigningAlias` and `niagaraSigningProfile`
  (`templates/signing-root.gradle.kts`, lint-structure L15). The fixture roots carry all three blocks.

When a block is added to one part script, add it to every fixture and template script in the same change, then run
`bats tests/gradle-checklist.bats`.

## Slotomatic checksum — use `0`, not `(auto)`

When hand-adding a `@NiagaraProperty` to an already-generated class (outside Slotomatic's auto-region), set the auto-region checksum to the plain integer `0`, NOT the literal placeholder `(auto)`. The `(auto)` text causes a cosmetic Slotomatic parse error (the build still passes but emits a noisy WARNING about an unrecognized checksum token); `0` causes Slotomatic to regenerate the checksum cleanly on the next build. If Slotomatic's region comment shows `/* auto */ (auto)` after a hand-edit, replace it with `/* auto */ 0`. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ24]`

## Slot defaults — `defaultValue` has the slot's Java type `[ev: retro course-coverage Δ21]`
Slot-o-Matic copies `defaultValue` verbatim into `newProperty(flags, <default>, facets)`, and Java picks the
`newProperty` overload by the literal's own type (`boolean`, `int`, `long`, `float`, `double`, `String` or a
`BValue`). When the type is introspected, an `int` literal is widened for a `long`/`float`/`double` slot; every other
mismatch (`type = "int"` with `"false"`, `"boolean"` with `"0"`, `"float"` with `"1.5"`, `"double"` with
`"BBoolean.TRUE"`) is refused as "Property default value is of wrong type": the module compiles and the type fails at
runtime (baja `ComplexIntrospector`; the course demo, corpus B1417 §1417.3 row l). Write the literal of the slot's
type (`0d`, `1.5f`, `0L`, `"\"text\""`) or its `B` value (`BDouble.make(0)`). Check:
`toolbelt/lint-slot-default-type.sh <src-root>` (FAIL). `[ev: corpus B1417 §1417.3 l]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/buildingComplexes.txt:54,66`: the property's type is the
one its getter and setter declare, and its default value is "the instance passed to newProperty()". Not documented by
Tridium (`lint-slot-default-type`): the `@NiagaraProperty` `defaultValue` literal-type check and its "wrong type"
error; that part is measured.

## Property accessors — a hand-declared slot needs a public getter and setter `[ev: issue #1159]`
A `B*` class that declares a slot by hand (`public static final Property x = newProperty(...)`, no `@NiagaraProperty`)
must declare a public `get<X>()` (or `is<X>()`) and a public `set<X>(...)` in the same class, `X` being the slot name
with its first letter upper-cased. With either missing the module compiles, signs and passes `verify-module.sh`, and
the station cannot load the type: `GRAVE [sys.schema] ... No setter for property (x)` / `Cannot load type for ...`,
then `NoClassDefFoundError` on every use (measured on Niagara 4.14.0.162: a `BPointExtension` with three `newProperty`
slots and getters only was unloadable; adding public setters fixed it). Slot-o-Matic always generates both, so
prefer `@NiagaraProperty`. Check: `toolbelt/lint-property-accessors.sh <src-root>` (FAIL, one row per missing or
non-public accessor; WARN when a superclass outside the file may have them, so look there; a nested class's
accessors do not count). `[ev: issue #1159]` `[ev: issue #1797]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/buildingComplexes.txt:42-52`: a frozen property needs "a
public getter method with JavaBean conventions" and a public setter, each calling only `get(Property)` /
`set(Property, ...)`. Not documented by Tridium (`lint-property-accessors`): that a missing accessor still builds and
signs and only the station refuses the type (measured).

## Shell scripts: errexit inside $(...) `[ev: issue #1330]`
Under `set -e` bash still clears errexit inside a command substitution unless `shopt -s inherit_errexit` is set
(bash 4.4 or later). A helper called as `n=$(count_something ...)` that runs a tool such as `javap` goes on after
the tool fails, prints `0`, and the caller sees a clean count (a platform probe printed `checkWrite=0 checkInvoke=0`,
exit 0, for a class whose `javap` had failed; with the option the same stub aborts the script). Convention for a
script that takes a count or a verdict from `$(...)`: check `BASH_VERSINFO` first (stop with `bash >= 4.4 is
required`), then `set -euo pipefail` and `shopt -s inherit_errexit`; run a tool whose failure matters as
`if ! out=$(tool ...); then die ...; fi` and refuse an empty listing; and test the failure path once with a stub tool
that always fails (`tests/lint-shell-subst-errexit.bats` SE-false-zero / SE-abort show it). Check:
`toolbelt/lint-shell-subst-errexit.sh [--strict] <scripts-dir>...` over `toolbelt/` and a module repo's `scripts/`
(advisory WARN, one row per script that has `set -e`, no `inherit_errexit`, and a `$(...)` that holds a pipeline or a
call of a function the script defines; a `BASH_VERSINFO` guard alone does not clear it, because it does not change
what the substitution does). Existing scripts are fixed one at a time as the lint finds them. `[ev: issue #1330]`

## Slot-o-Matic runs — read the output, recover a failed file `[ev: retro course-recordings Δ5]`
- **Read the Slot-o-Matic output on every run:** a file it cannot process is logged and skipped, the task still
  succeeds, and the build fails later (or not at all) in `compileJava`. `[ev: corpus B1417 §1417.3 s]`
- **Never write code inside the generated `BEGIN … END BAJA AUTO GENERATED CODE` region:** the next run replaces
  the region and the code is gone. Hand-written code goes outside it. `[ev: corpus B1417 §1417.3 r]`
- **"Failed to process" / "Could not process":** delete the whole generated region and rerun; it regenerates from
  the annotations (an empty pre-written region is METHODOLOGY K15). `[ev: corpus B1418 §1418.5 a]`
- **Annotation types are Java names:** a lower-case `type = "string"` breaks the run; use `String`/`BString` as the
  property card says, and remove unused auto-imports the IDE added. `[ev: corpus B1418 §1418.5 d]`
- **"java file must belong to a package"** means the `package` line was lost in a copy-paste. `[ev: corpus B1418 §1418.5 b]`

## PASS state + scaffold `[ev: corpus B817]`
`scaffold-module.sh <MOD>` output passes L1–L18 at exit 0 — the skeleton is the GREEN fixture. A mutation that
empties the palette (L5/L9), a lexicon (L4), drops a 3-part floor (L7), hardcodes a `C:\` path (L10), or mixes
tests without both deps (L11) flips the corresponding row to FAIL. `[ev: corpus B817]`

**Scaffold should emit an empty `moduleTest-include.xml` stub** alongside `module-include.xml`, in the shape of
`templates/moduleTest-include.xml` (the course suite's bare `<types>` root, no XML declaration and no DOCTYPE):

```xml
<!--
  <part>/moduleTest-include.xml: feeds moduleTestJar ONLY; never list test types in module-include.xml.
  One <type> per @NiagaraType test class (recipe: types/moduleTest.md).
-->
<types/>
```

**Why emit it at scaffold time:** if a developer adds a `BTestNg` test class later and forgets this
file, the build silently omits the test from `moduleTestJar` and `niagaraTest` / Workbench can't find
it.  An empty stub costs nothing and prevents the "my test vanished" diagnosis.
`[ev: corpus B961 §961.3, B958 §958.4]`

### What the scaffold emits today
- **The scaffolded `module-permissions.xml` has a `<permissions/>` root.** The NRE reads only a `<permissions>`
  element (baja 4.14.0.162 vineflower `com/tridium/sys/module/NModule.java:442-452`), and the gradle plugin copies
  the root into `META-INF/module.xml` as it is (javap of niagara-plugins-7.6.22.jar from `~/.gradle/caches`: `NiagaraModulePlugin` adds `module-permissions.xml` to
  `ModuleXml.includeFiles`, and `ModuleXml.mergeIncludeFile` adds each top-level element under its own name). Until
  kit #380 the fixtures shipped `<modulePermissions/>`, so a `<req-permission>` placed in a module scaffolded
  before then is never read and the call fails with `AccessControlException`: rename that root to `<permissions>`,
  or start again from `templates/module-permissions.xml` (§ `module-permissions.xml` above). Every tracked kit
  file and every fresh scaffold is pinned by `tests/permissions-root.bats`. `[ev: retro n4-course-authoring-files-and-libraries Δ2]`
  `[ev: tests/permissions-root.bats PR1, PR2]` `[ev: retro r9-permissions-root Δ1]`
- **No `moduleTest-include.xml` is emitted yet.** Before the first `BTestNg` class, copy
  `templates/moduleTest-include.xml` (course shape: a bare `<types>` root) into the part; the stub above has the
  same shape. A comment placed before an `<?xml` declaration is not well-formed XML (expat: "XML or text
  declaration not at start of entity"). The emission is owed as G97 `fixture-moduletest-include`.
  `[ev: retro testing-parity-btestng Δ6]`

- **Every scaffold type emits a strict module map, and its Baja-free classes sit in role packages.**
  `scaffold-module.sh` copies `<module-root>/MODULE-MAP.md` (`modularity: strict`) from each fixture: logic rows
  `control`, `station-test`, `plumbing`; dashboard rows `control` (rt), `api-routing` (ux), `frontend` (ux),
  `station-test`, `plumbing`; driver rows `codec`, `network-device`, `points`, `discovery`, `point-manager` (wb),
  `plumbing`. The pure classes live in `<MOD>-rt/src/com/<vendor>/<MOD>/model/` (`<MOD>Logic`, the driver's
  `<MOD>Codec`) with their tests under the same package in `srcTest/test/`; the dashboard's package-private router
  and its servlet share the ux `route/` package (`com.<vendor>.<MOD>.ux.route`, DUX1 in `types/dashboard.md`). A
  fresh scaffold of every type passes `lint-module-map` with no row (`tests/scaffold-module.bats` TC-MAP1, TC-MAP2).
  `[ev: retro modularity-module-map Δ2]` `[ev: retro modularity-strict-new Δ2]`

## Module map — `<module-root>/MODULE-MAP.md` `[ev: retro modularity-module-map Δ1]`
Every module root (the directory holding the `<MOD>-rt`/`-ux`/`-wb`/`-se` parts, the root `lint-structure.sh`
takes) carries a map file, `<module-root>/MODULE-MAP.md`: which concern owns which files, which tests cover it, and
when a change belongs there. A per-file gate cannot say where a change belongs; the map can, and the
`lint-module-map` lint (`n4lint lint-module-map`) checks it against the tree.

```
# MODULE-MAP — <MOD>

modularity: strict

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| control | rt | <MOD>-rt/src/com/<vendor>/<MOD>/model/<MOD>Logic.java; <MOD>-rt/src/com/<vendor>/<MOD>/B<MOD>.java | <MOD>-rt/srcTest/test/com/<vendor>/<MOD>/model/<MOD>LogicTest.java | setpoint or interval behaviour |
| plumbing | rt | <MOD>-rt/<MOD>-rt.gradle.kts; <MOD>-rt/module-include.xml; <MOD>-rt/module.palette; <MOD>-rt/module.lexicon | — | build or packaging only |
```

- **Header.** `modularity: strict` (a new module; the scaffold writes it) or `modularity: legacy` plus a non-empty
  `legacy-reason: <why>` line (an existing module that opts in to the map without the strict rules). The mode lives
  in the module tree because a lint must decide it from the tree alone: `.deploy-baseline/` appears only at the first
  deploy, git history is VCS-bound (the lints are VCS-free), and the BUILD-STATE envelope lives in the kit repo (it
  mirrors the mode for orientation: the `modularity` field in `BUILD-STATE.src.md`).
- **Kind (optional header line).** `type: theme` or `type: library`, on its own line before the table, declares a
  module that is not a component module, and `lint-structure` reads it from the module root's map only
  (`declaredKind`, `go/internal/lint/rules/structure`): a `type: theme` module's zero-Java `-ux` part passes L9 when
  it holds a `.nss` file (`types/theme.md` § 7), and a `type: library` module's `-rt` part passes L5 with no
  `module.palette` (`types/utility-lib.md` § 6). Any other value, or no line, declares nothing: the lint never
  infers a kind from the files a part lacks, so a part left empty by accident still FAILs. `lint-module-map`
  ignores the line. One reader serves both: `lint.ReadMapHeader` returns the mode and the kind, and `scaffold-module.sh --type library` writes the
  `type: library` line into the map it emits (`go/internal/scaffoldmodule` `moduleType.kind`, `TestEmittedMapDeclaresTheTypesKind`) `[ev: retro doc-coverage-audit Δ23]`. Pinned by `TestDeclaredKindHeader` and the `kind-*` golden cases (declared, undeclared, a wrong kind, a theme with no `.nss`, a library with an empty palette): the minimal theme and the minimal library are checked on every test run as golden cases of the lint, not as kit fixtures, because a fixture must build with gradle `[ev: retro doc-coverage-audit Δ2]`. Both shapes were first observed failing (`L9: empty skeleton artifact`, `L5: module.palette missing for -rt profile`) before the declaration existed `[ev: retro doc-coverage-audit Δ1]`.
- **Table.** The first table whose header is exactly `Concern | Part | Files | Tests | Change here when`. One row per
  concern and part (a concern with rt and ux code has one row per part; `plumbing` rows may repeat). `Files` and `Tests` hold `;`-separated paths relative to the module root (backticks allowed); `—`, `-` or
  an empty cell means none. A Java file is listed by its own path, one entry per file. Front-end files under a part's
  `src/rc/` may be listed by a glob (`<MOD>-ux/src/rc/js/components/**`; `**` is any depth, `*` stays inside one path
  segment). A glob never lists a `.java` file.
- **Concerns per type** (start from these; split further when a concern grows): logic → `control` (the pure
  `model/` class and its B-class adapter), `station-test`, `plumbing`. Dashboard → `control` (rt), `api-routing`
  (ux: servlet + dispatch and the dispatch test), `frontend` (ux: `src/rc/**`, `srcTest/rc/spec`), `station-test`,
  `plumbing`. Driver → `codec` (the `model/` codec), `network-device`, `points` (the -rt point classes),
  `discovery`, `point-manager` (the -wb point manager), `plumbing`. A test may appear in several rows (one station
  test covers network, points, discovery and the point manager); a source file may not.
- **`plumbing`** is the one concern with no test requirement: gradle files, `module-include.xml`,
  `moduleTest-include.xml`, palette, lexicon, permissions.
- **Role folders are fixed; concern names are free.** The kit fixes only the role folders of each part: rt
  `model/` (pure decisions) and `adapter/` (B-class adapters); ux `route/` (servlet, router, route handlers) and
  `service/` (ux-side services), plus `model/` for ux pure logic; wb and se `model/`. Under a role folder, a
  module groups a grown concern in a sub-folder named for its own domain, never a kit vocabulary: a lighting module
  has `model/schedules/`, a data-center cooling module `model/cooling/`, a UPS module `model/battery/` and
  `adapter/battery/`. A class may also sit directly in a role folder (the scaffold's single-concern layout). MM7
  keeps folders and rows aligned: each concern folder belongs to exactly one row, and a non-plumbing row's files
  sit in at most one concern name (`model/battery/` and `adapter/battery/` are one concern). `module-map.sh
  add-concern <Name> --root <module-root> [--part rt|ux|wb|se] [--adapter]` (or `scaffold-module.sh add-concern`)
  writes a new concern's folder, pure class, test and row in one step; `module-map.sh where <file|concern>` and
  `module-map.sh tests <concern>` read the map back. `[ev: retro modularity-structure Δ2]`

| Check | Rule | strict | legacy |
|---|---|---|---|
| MM1 | the module root has no `<module-root>/MODULE-MAP.md` | WARN (no other check runs) | — |
| MM2 | the header has no valid `modularity:` line, a legacy map has no `legacy-reason:`, or there is no table with the five columns | FAIL (no other check runs) | FAIL |
| MM3 | a listed path does not exist, is a directory, is absolute or leaves the module root, or a glob matches no file | FAIL | FAIL |
| MM4 | every `src/**/*.java` and `src/rc/**/*.{js,html,css}` of every `-rt`/`-ux`/`-wb`/`-se` part (minus `vendor/`, `ext/` and `*.min.*`) is in exactly one row's `Files`: unlisted | FAIL | WARN |
| MM4 | the same file is in two rows | FAIL | FAIL |
| MM5 | a non-`plumbing` row names no existing `srcTest/` path in `Tests` (a row whose `Files` are under `src/rc/` also
counts an existing `webtest/**/*.test.mjs` path) | FAIL | WARN |
| MM6 | a `srcTest/**/*.java` file is in no row | WARN | WARN |
| MM7 | a concern folder's files are in two rows, or a non-`plumbing` row lists files in concern folders of two names, or two non-`plumbing` rows share a concern and a part (case-insensitive; one row per part is fine) | FAIL | WARN |

Rows: `FAIL|WARN  lint-module-map  <path>  MM<n>: <reason>`. Exit **0** clean or WARN-only · **1** any FAIL · **3**
usage, a root with no part, an unreadable directory under a part, or an unreadable map file. `report-module.sh` runs it once
per module after `lint-structure` (a FAIL row fails the report, a WARN row does not), then prints one uncounted
`(module)  INFO  modularity  mode=<m> concerns=<n> unlisted=<n> largest=<path> (<n> hand-written lines)` row
`[ev: retro modularity-gaps Δ8]`: `mode` is `lint.ModuleMode`'s (the header's mode even over a broken table),
`concerns`/`unlisted` are `-` with no valid map at the root; with a map there, every value but the mode is `?`
when the root has no part or the map or a part could not be read (with none, an unreadable part makes `largest`
`?`); the `lint-module-map` row reports the fault. Wrapper:
`toolbelt/lint-module-map.sh`; rule `go/internal/lint/rules/modulemap`; per-file lints read the mode with
`lint.ModuleMode` (`go/internal/lint/paths.go`). `[ev: retro modularity-module-map Δ3]` `[ev: retro modularity-strict-new Δ1]`

### Legacy → strict migration (opt-in per module) `[ev: retro modularity-structure Δ5]`
This EXTENDS the METHODOLOGY.md rule that existing deployed modules are not restructured to meet the new-module
rules (`METHODOLOGY.md` § Schema / upgrade safety, "EXISTING working/deployed modules are NOT restructured"): nothing here
runs unless a restructure of that module is explicitly requested, and each step keeps that rule's safety-invariant
suite green UNCHANGED. Steps, in order, each its own work unit:

1. **Map as legacy.** Write `<module-root>/MODULE-MAP.md` with `modularity: legacy` and a `legacy-reason:`, listing today's files
   per concern (MM4/MM5 stay WARN). No code moves.
2. **Pin the behaviour.** Land the safety-invariant suite over the existing pure core (or a source-structural test
   when there is none), proven to bite (against the pre-fix commit or an OBSERVED mutation).
3. **Extract pure logic** into `model/<concern>/` classes with their `<Class>Test`, called from the unchanged
   B-class: no slot is added, removed, renamed or retyped, so the `.bog` and every link are untouched.
4. **Split per concern.** Move adapters to `adapter/<concern>/` and handlers to `ux/route/`, one map row per concern
   folder (MM7), until `lint-module-map` has no row.
5. **Flip to strict.** Change the header to `modularity: strict` only when the strict lints already pass: strict L3,
   lint-size and the slot wall FAIL from then on.
6. **Recompose slots last, if at all.** A slot change is a schema change: it needs a persisted-slot migration plan
   (the METHODOLOGY.md saved-data survival matrix, a `vendorVersion` bump, a `config.bog` backup) and its own
   commissioning; it is never folded into steps 1 to 5.

## Palette assembly templates `[ev: corpus B746 §746.3]`

A `module.palette` `<p>` entry can nest child `<p>` elements with property overrides to form
pre-configured, commissioning-ready **assembly templates**. Dragging one component from the palette
drops the correct sub-tree with every flag already set — no manual wiring required.

A palette assembly is NOT a Niagara template. A template is a `.ntpl` file deployed from the Template sidebar or
the Device Manager, with its own manifest, deploy, status and upgrade rules (`types/logic-authoring.md` § Shipping a template
module, `types/distribution.md` § 8); a palette drop is a plain copy that nothing tracks afterwards.
`[ev: corpus B1325 §1325.2 C2]` `[ev: retro devguide415-r2-packaging-platform-signing Δ4]`

### Authoring workflow

1. **Build the assembly correctly in a scratch station** — create the component, add its children
   (`BDefrostController`, sub-evaporators, etc.), and configure every slot to its intended default.
2. **Copy it into the palette:** in Workbench, open the module's palette view, drag the assembled
   component into it, then **Save** (`File › Save All`). The Workbench serialises the live component
   subtree into BOG XML inside `module.palette`.
3. **Alternatively, hand-edit `module.palette`:** nest child `<p>` elements inside the parent `<p>` and set
   each slot override as a child element `<p n="<slot>" v="<value>"/>` (see the format card below).

### Format card `[ev: retro n4-course-authoring-files-and-libraries Δ3]`

A palette is a BOG document, decoded like a `.bog` (`bajaObjectGraph`). Tridium's own palettes follow it
(`kitControl-rt.jar!module.palette:1-11,130-135`, 4.14.0.162 corpus `organized/kitControl/kitControl-rt/extracted/`):

- Root `<p m="b=baja" t="b:UnrestrictedFolder">`; nested folders `<p n="<Folder>" t="b:UnrestrictedFolder">`.
- A module symbol is declared once, `m="<x>=<moduleName>"`, on the first element that uses it (an earlier
  sibling or an ancestor carries it for the rest); entries use `t="<x>:<TypeName>"` — the registered type name,
  never a Java class name. The decoder rejects `t=` without a symbol (`Invalid typespec`) and an undeclared
  symbol (`Undeclared module symbol`). [CERT] `javax/baja/io/ValueDocDecoder.java:1071-1073,1091` (baja vineflower)
- `n=` is the palette label (slot-escaped: `$20` for a space); its position among the attributes does not
  matter (Workbench saves it last).
- Slot overrides are CHILD elements: `<p n="<slot>" v="<value>"/>` for a frozen slot, plus `t=` and `f=` for
  a dynamic slot (`<p n="inA" f="sx" t="b:Boolean" v="false"/>`, kitControl :131).
- List only draggable component types — not helper `BWorker`/`BStruct`/POJO types held as properties.
  Restricted services (`BIRestrictedComponent`) only under `b:UnrestrictedFolder` [INFER: course guidance, not traced].

### Example: defrost-enabled cold-room template

This template bakes out the B731 trap (`hasDefrost=false` + `airDefrost=true` → defrost silently
disabled) by setting both flags correctly in the palette entry so every drag-drop starts correct:

```xml
<p m="b=baja" t="b:UnrestrictedFolder">
  <!-- b:UnrestrictedFolder, never b:Folder: it bypasses the isParentLegal() checks a b:Folder applies
       (BUnrestrictedFolder.java). [ev: corpus B746 §746.1] -->
  <p n="Room" m="cr=ModuleA" t="cr:ModuleA">
    <p n="hasDefrost" v="true"/>
    <p n="airDefrost" v="true"/>
    <!-- a pre-built child component: its own entry, its overrides as children -->
    <p n="defrost" t="cr:DefrostController">
      <p n="interval" v="PT4H"/>
      <p n="duration" v="PT30M"/>
    </p>
  </p>
</p>
```

### Key rules

- Every folder (root or nested) uses `t="b:UnrestrictedFolder"`, never `t="b:Folder"`:
  `b:UnrestrictedFolder` bypasses the `isParentLegal()` checks a `b:Folder` applies, so any component type can sit
  under it (docSource `javax/baja/util/BUnrestrictedFolder.java:7-9`); `b:Folder` loads but is not the idiomatic
  palette root. `verify-module.sh` WARNs (`palette-root`) on every `b:Folder`.
  `scaffold-module.sh` copies `fixtures/MinimalPan`, whose palette root is `b:UnrestrictedFolder`, so a
  freshly scaffolded module carries no `palette-root` WARN. `[ev: corpus B746 §746.1]`
  `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ4]`
- **Type spec = `<alias>:<TypeName>` without the `B`** (`cr:ModuleA` for `BModuleA`). A Java class
  name has no alias and fails as `Invalid typespec`; a `B`-prefixed name under a declared alias fails with "Type not
  found". Declare each alias once, `m="<alias>=<module>"` on the first `<p>` that uses it; later entries reuse the
  alias. `[ev: corpus B1418 §1418.5 e]` `[ev: corpus B1419 §1419.4 d]` `[ev: corpus B780]` `[ev: retro course-recordings Δ2]`
  `lint-structure.sh` L17 checks the source palette: the class-name and `B`-prefix forms FAIL; a later `m=` that maps
  the alias to another module WARNs (the decoder keeps one module per alias, `ValueDocDecoder.java:1038-1051`), an
  identical repeat changes nothing. `[ev: retro course-coverage Δ20]`
- `verify-module.sh` FAILs (`palette-parse`) an unterminated `<!--`, FAILs (`palette-type`) a `t=` that is a Java class name or whose symbol no `m=` declared,
  and counts as entries only `<p>` elements with `n=` and a non-folder `t=` in any attribute order, skipping
  `v=` overrides — a Workbench-saved palette is no longer reported empty. A check over a framework file reads
  it the way the framework does, never by a literal text pattern.
  `[ev: retro n4-course-handson-slotomatic-authoring Δ6]` `[ev: retro r8-t9g-actions Δ1]`
- Override values are applied at drag-drop time; they are not persisted unless the component itself
  persists them.
- Assembly templates are **pure resource additions** — no code change, no class risk.
- Every child `<p n=…>` that should appear in the Workbench drag-palette at the top level needs its
  own `n=` attribute; nested children are part of the parent template only, not individually draggable.

## -doc help profile authoring recipe `[ev: corpus B759 §759.6]`

A `-doc` part has its own runtime profile (`runtimeProfile="doc"`) and no types. The devguide puts help
"in a part with a runtime profile of doc" of the code module (`deployingHelp.txt:8`); a separate `doc*`
module is also legitimate. Its sole job is to ship HTML help pages that Workbench's F1 help system finds in
the module's own `doc/` directory. `[ev: corpus B1313 §1313.3 C4]` `[ev: retro devguide415-horizons-authoring-security Δ7]`

Our modules ship none by default — that is architecturally correct. `scaffold-module.sh <Mod> <out> --vendor <v>
--with-doc` emits the Gradle file, `toc.xml`, `index.html` and one Guide-on-Target page for the main registered
component. It does not generate a page for every palette entry. The `library`, `history-chart` and `third-party`
scaffolds register no component type for that page, so `--with-doc` exits 2 before creating the project.

### File layout

```
<Mod>-doc/
├── <Mod>-doc.gradle.kts         # runtimeProfile = "doc"
├── module-include.xml           # <types/> — intentionally empty [ev: corpus B784 §784.1]
├── module.lexicon               # help.guide.base is optional (see below)
└── src/
    └── doc/
        ├── toc.xml              # JavaHelp 1.0 TOC descriptor
        └── <mod>-<TypeName>.html  # Guide-on-Target HTML, one per type
```

### toc.xml structure (JavaHelp 1.0 TOC DTD)

```xml
<toc version="1.0">
  <tocitem text="My Module Guide" target="index.html">
    <tocitem text="ModuleA" target="mymod-ModuleA.html"/>
    <tocitem text="DefrostController" target="mymod-DefrostController.html"/>
  </tocitem>
</toc>
```

The `target=` value is a filename in `src/doc/`, with its `.html` suffix. `[CERT]` Both Tridium samples write it
so, with no DOCTYPE: course `slides-doc/src/doc/toc.xml` and SDK `envCtrlDriver-doc/src/doc/toc.xml`.

### HTML naming conventions

| Purpose | File name |
|---------|-----------|
| Guide-on-Target (type help) | `doc/<mod>-<TypeName>.html` |
| On-View (view help) | `doc/<mod>-<ViewTypeName>.html` |

Example: help for the type `ModuleA` (class `BModuleA`) in module `roomrt` →
`doc/roomrt-ModuleA.html`: the page is named after the registered type name, which has no `B`
(course `slides-DocumentationExample.html` for type `DocumentationExample`; `deployingHelp.txt:23-25`)
`[CERT-doc]`.

### Lexicon key (optional — usually omit it)

Guide on Target looks for the HTML file in the `doc/` directory of the type's own module when the lexicon
defines no `help.guide.base` (`deployingHelp.txt:28`), so a vendor module omits the key. Set it only to point at
ANOTHER module that holds the help; core Tridium modules point it at `docUser`, which a vendor module must never
copy (its types would open Tridium's guide, not ours). Moving the help changes the directory, not the filename:
with `help.guide.base=module://roomHelp/doc`, the example above still needs `roomrt-ModuleA.html` in that
module's `doc/` directory. Match the module name's case. `[ev: code ObjectUtil.java:174-191]`

### Before packaging help

1. Configure `docCopy` explicitly. Applying the plugin alone stages no pages. The scaffold copies from `src`
   with `include("doc/**/*.*")`, preserving the `doc/` directory in the archive.
2. Save HTML as UTF-8. Start `<head>`, `<body>` and `</body>` on separate lines so the help processor can
   insert the stylesheet and navigation links in the right places. Avoid minifying the whole page onto one line.
3. Check each local `toc.xml` target against the staged files, including `index.html`. A copied page that is
   not in the TOC is not covered by the documented stylesheet and navigation behavior.

`[CERT-doc]` Niagara 4.15.6.20, `deployingHelp.txt:58-82`. Verify Guide on Target and On View in Workbench
separately: a matching file in the archive does not establish how a web profile displays help.

### Build plugins

Two Gradle plugins cooperate:

| Plugin | Role |
|--------|------|
| `com.tridium.niagara-doc` | Packages help HTML + TOC into the `-doc` jar |
| `com.tridium.bajadoc-module` | Aggregating part for the API reference that `com.tridium.bajadoc` builds from Javadoc |

`niagara-doc` is applied in `<Mod>-doc.gradle.kts`; bajadoc is a separate plugin plus its own aggregating part (B759 §759.6). The `niagara-doc` plugin is the mandatory one for
F1-accessible help; `bajadoc-module` adds the API documentation layer.

`[ev: corpus B759 §759.6]`

## Nav files `[ev: corpus B35 §35.5.3]` `[ev: retro devguide415-nav-subscriptions-tags-ords Δ5]`

A `.nav` file is a static nav tree a user sees instead of the component tree. **Nothing discovers it**: a file
is used only when a user's `navFile` ORD property points at it (`BUser.navFile`, `javax/baja/user/BUser.java:621`)
or the user's profile names it as the mobile nav file. Keep it under the station's Files and assign the ORD on
the user or the user prototype. No Tridium module ships one: 0 `.nav` files across 728 jars (corpus B1353 §1353.1),
so an `rc/nav/` convention inside a module jar is not a framework feature.
`[ev: retro devguide415-r2-runtime-contracts-formats Δ5]` `[ev: corpus B1317 §1317.2]`

### XML schema

```xml
<?xml version="1.0" encoding="UTF-8"?>
<nav version="1.0">
  <node name="My Module" ord="station:|slot:/Services/MyService" icon="module://mymod/icons/x16/service.png">
    <node name="Status"  ord="station:|slot:/Services/MyService/status"/>
    <node name="Config"  ord="station:|slot:/Services/MyService/config"/>
  </node>
</nav>
```

- The root is `<nav version="1.0">` with exactly one root `<node>`: the decoder throws `Root element must be "nav"`,
  `Only version 1.0 is supported` or `Missing root <node>` otherwise.
- Each `<node>` reads `name` (label), `ord` (target, any scheme) and optional `icon`; nodes nest, in document order.
- [CERT] `javax/baja/nav/NavFileDecoder.java:127-138,166-168` (niagara-help 4.15.6.20 source)

### Cache

`NavFileDecoder` caches each parsed file by its absolute ORD and re-parses it when the file's `lastModified`
changes (`NavFileDecoder.java:51-71`), so an edited file is picked up on its next load; there is no
session-lifetime staleness to design around. `[ev: corpus B1307 §1307.2 C2]`

## The `-se` (Java SE) runtime profile

A `-se` part is needed when code requires Java SE APIs that Niagara's Compact 3 profile does not
provide: `java.awt` / `javax.swing`, `java.sql` (JDBC), and anything else with a direct dependence on Java SE.
It is built against Java 8 SE — NOT synonymous with "JACE-exclusive".
`[ev: devguide modules.txt:50]`

### Load profile on each host type

| Host | Profiles loaded at startup |
|------|---------------------------|
| Station daemon on a Windows-based host (Supervisor) launched with `-rp:se` | `{rt, se}` — rt is always prepended |
| JACE | never `-se`: the platform guide says `se` jars "can run on Windows-based hosts only" and a JACE runs a Java 8 compact3 VM |
| Workbench | `rt` + the profiles its `-rp:` list names (Workbench adds `wb` and `doc`; no `-rp:` = all five, `Nre.java:1374`) |

A `-wb` part is **invisible** to any station daemon regardless of `-rp` flags. Keep JACE logic in `-rt`.
`[ev: corpus B630]` `[ev: corpus B1341 §1341.2 C1]` (guide `Platform/aPlat4PlatformAdminConfigureRuntimeProfiles.txt:24,30` "The following table lists the types of software";
the JACE row is doc-proven, not run on a JACE) `[ev: retro devguide415-r2-packaging-platform-signing Δ8]`
`[ev: retro r8-t9i-packaging Δ2]`

`se` targets Java 8 SE and can depend on AWT or Swing. That does not guarantee a display on the host.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/modules.txt:44-50`
`lint-se-display.sh` is a kit check for headless deployment. It FAILs selected import and constructor patterns
such as `import javax.swing.JFrame` and `new JDialog`. It does not ban all AWT or test the host's graphics environment.

### Dependency trap — `-wb` deps in a `-se` module.xml

A `-se` `module.xml` may legitimately declare dependencies on `-wb` modules (they satisfy the
compiler). Example: `alarm-se` at 4.14.0 lists `alarm-wb`, `bajaui-wb`, and `export-wb` as
dependencies. Those classes are **not loaded** on a headless daemon (`-rp:se` loads only `{rt,se}`),
so any `-se` code path that calls into a `-wb` class at runtime on a Supervisor daemon throws
`ClassNotFoundException`. `[ev: code alarm-se module.xml; corpus B630]`

**Rule:** guard every `-wb` class reference in a `-se` part behind a runtime `Sys.getProfile()`
check, or move the wb-dependent code into the `-wb` part and keep `-se` wb-free.

### A class of another part loaded by name

A manifest dependency names a module part. An `rt` part can declare dependencies on other `rt` parts,
not on `ux` or `wb`. [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/modules.txt:147-151`
Calling `Class.forName("com.acme.mod.ux.Helper")` or `loadClass` in `rt` does not create that dependency.
Each part has its own class loader. A lookup that works on one station may fail on another. `[INFER]`
Move what `rt` needs into `rt`, or have the `ux` part register itself with an `rt` service.
The kit checks package names, not the runtime class path. `[ev: corpus B617]` `[ev: corpus B630]`

`toolbelt/lint-cross-part-class.sh <module-root>` WARNs a `Class.forName("<literal>")` or `.loadClass("<literal>")` in an
`-rt` part whose literal is in a package that a `-ux` or `-wb` part of the same module declares and `-rt` does not. A JDBC
driver name (`types/utility-lib.md`), a computed name and a class of `-rt` itself are clean;
`// cross-part-ok: <reason>` on the line above silences one call. `report-module` runs it on the module root.
`[ev: issue #1265]`

### Headless AWT trap

A Supervisor station daemon runs headless. Display-dependent classes
(`JFrame`, `JDialog`, any component that opens a native window) fail at runtime with
`HeadlessException`. Headless-safe AWT is fine: `java.awt.print`, `Font`, image I/O,
`java.awt.AWTPermission` (clipboard, window-without-warning-banner) — `alarm-se` uses the print/Font set
(`BPrinterRecipient.java`); `obix-se` grants exactly these two `AWTPermission`s (`module.xml`), but its `Shell.java`
opens a `JFrame`, so that path is display-dependent. `[ev: code obix-se module.xml; code alarm-se BPrinterRecipient.java vs obix-se Shell.java]`

### `plat moduleinstall` mechanics (JACE install)

`plat moduleinstall` stops **all** stations, overwrites the jar in place — no atomic rename,
no backup, no rollback. If `NIAGARA_HOME` is read-only it falls back to
`NIAGARA_USER_HOME/modules`. **Back up `modules/` before any production update.**
`[ev: corpus B633]`

### Adding a `-se` sibling to an existing module

Three places to touch (beyond the new `-se` source tree):

1. `<Mod>-se.gradle.kts` — `runtimeProfile.set("se")`
2. `niagara-module.xml` (module root) — add `se` to the `runtimeProfiles` list
3. nothing in `module-include.xml`: it holds only `<types>`, and the plugin writes `<moduleParts>` into the
   generated `module.xml` from `niagara-module.xml` (devguide `upgradingBuild.txt:95,107`)

`[ev: corpus B784]` `[ev: corpus B1313 §1313.3 C2]`

### JACE resource limits

JACE hardware (1 GB DDR3, ARM, QNX) never loads `-se`, so code a JACE needs stays in `-rt` and within
compact3: no OrientDB, Swing UI components or heavy JNI libraries there. `[ev: corpus B459, B473]`

### Real `-se` modules for reference (Tridium 4.14)

| Module | Notable Java SE usage |
|--------|-----------------------|
| `alarm-se` | Printer recipients — `java.awt.print`, `javax.print` |
| `obix-se` | Swing shell (`Shell.java`) — display-optional, JACE-unsafe |
| `orientSystemDb-se` | Embedded OrientDB — heavyweight JNI, Supervisor-only |
| `test-se` | SE-profile test fixtures |

Theme modules and lexicon-only / `-doc` profiles are a separate resource-only module class;
see `types/theme.md` for theme modules and the `-doc help profile authoring recipe` section
above for doc-profile modules.

## Deployed version publication `[ev: retro dashboard-deployment-profiles Δ6]`
"Which build runs on this station" must be observable without opening Workbench or the Software Manager:
- Each module exposes a read-only version on its service component: `defaultModuleVersion` plus the build
  time (millis), as a `SUMMARY|READONLY` slot `[INFER — kit design]`. It is never OPERATOR-writable and
  is re-derived from the module itself at every start.
- A module with a `-ux` servlet also serves it as `GET /api/version` and the SPA shows it in an About/footer
  (`dashboard.md` § Deploy on a JACE); the Reflow SPA embeds its build stamp (corpus B153 §153.1).
- An off-station collector (e.g. an oBIX poller feeding a database) reads the slot per site and flags drift
  against the latest packaged release (the package's `SOURCE.txt`). `[INFER — kit design, retro dashboard-deployment-profiles Δ6]`

## Recommendations for our modules (impact ÷ cost) `[ev: corpus B817]`
R1 my-module — populate rt+ux `module.lexicon` (10 types unlocalized; cheap, operator-visible). R2 ModuleB-wb
— delete the empty skeleton OR fill it + add its JUnit dep. R3 ModuleB — test `DashboardReader` (14-baja, the
sole data engine, untested) via a `BTestNg` station test (B815 recipe). R4 ModuleA/CompPan — isolate the pure
model in a `model/` sub-package + add its junit moduleTest dep (L11). R5 ModuleA — add the missing
`BFanMode`/`fanRunMode` lexicon keys. `[ev: corpus B817]`
