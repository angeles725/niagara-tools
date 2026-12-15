# How to Create a Niagara N4 Module — End-to-End Guide

> **Purpose:** A single authoritative guide for writing, building, signing, testing, and
> deploying a Niagara N4 module — from first principles to a running JACE jar. Written for
> engineers who need to build something, not just read about it.
>
> **Source:** Synthesis of the kit's corpus blocks (inline `[ev: corpus …]` cites). Corpus distillation — NOT
> derived from new decompiled source.
>
> **Kit:** this guide teaches the concepts; the kit tools do the work. Start at [`../README.md`](../README.md),
> check the machine with [`../PREREQS.md`](../PREREQS.md), then follow
> [`../BUILD-LOOP.md`](../BUILD-LOOP.md) (the per-session procedure) and the guide of your module kind under
> [`../types/`](../types/). `toolbelt/scaffold-module.sh` generates the project of sections 2 to 5 for you.
>
> **Date:** 2026-09-18 (brought into the kit 2026-12-14)

---

## Table of Contents

0. [Mental Model — What an N4 Module IS](#0-mental-model--what-an-n4-module-is)
1. [Module Anatomy and Runtime Profiles](#1-module-anatomy-and-runtime-profiles)
2. [Project Scaffold — The Gradle Build](#2-project-scaffold--the-gradle-build)
3. [Writing the Runtime (-rt)](#3-writing-the-runtime--rt)
4. [Authoring a Driver (rt + wb)](#4-authoring-a-driver-rt--wb)
5. [Authoring a UX / Dashboard Layer](#5-authoring-a-ux--dashboard-layer)
6. [Testing](#6-testing)
7. [The Dev Loop — Edit → Build → Deploy → Verify](#7-the-dev-loop--edit--build--deploy--verify)
8. [Signing, Permissions, and Hardening](#8-signing-permissions-and-hardening)
9. [Conformance Checklist and Real Gotchas](#9-conformance-checklist-and-real-gotchas)
10. [Pitfalls and Version Notes](#10-pitfalls-and-version-notes)

---

## 0. Mental Model — What an N4 Module IS

### 0.1 The Baja Object Model

Niagara is a **framework of self-describing components** [ev: corpus B4]. Every class that participates
in the type system must extend `BObject`. The hierarchy has four semantic tiers:

```
BObject                  — root of all types; every Niagara class
  └─ BValue              — any storable, copyable, serializable value
       ├─ BSimple        — one atomic immutable datum (integer, string, enum, timestamp)
       ├─ BStruct        — frozen Properties only, no actions, no dynamic slots, no lifecycle
       └─ BComplex
            └─ BComponent — full lifecycle, dynamic slots, Actions, Topics, hierarchy
```

**Decision rule for new types** [ev: corpus B4]:

| Need | Use |
|------|-----|
| One atomic value (number, text, date, enum) | `BSimple` |
| Compound value, no actions, no lifecycle | `BStruct` |
| Something that runs, reacts, or has children | `BComponent` |

### 0.2 Slots — The Universal Unit

A `BComponent` is a collection of **slots** [ev: corpus B4]:

| Slot type | Role |
|-----------|------|
| **Property** | Stores a `BValue`; gettable/settable; persisted to `.bog` |
| **Action** | Invocable behaviour; 0–1 parameter, optional return |
| **Topic** | Event source; fires to listeners |

Slots carry **flags** (32-bit bitmask) and **facets** (typed metadata like units, min/max, range)
[ev: corpus B4].

The flags you set most often [ev: corpus B755]:

| Flag (decimal) | Code | When to set |
|----------------|------|-------------|
| `1` `READONLY` | `r` | computed output the user must not write |
| `2` `TRANSIENT` | `t` | runtime state that must NOT persist to .bog |
| `4` `HIDDEN` | `h` | internal state, invisible in Workbench |
| `8` `SUMMARY` | `s` | shows as a pin on the wire-sheet |
| `16` `ASYNC` | `a` | action runs off the calling thread |
| `256` `OPERATOR` | `o` | operator-writable (vs admin) |
| `1024` `FAN_IN` | `f` | property may receive multiple inbound links |

Combine by OR. A live computed output: `TRANSIENT | SUMMARY | READONLY` (= 11).
An operator-editable config slot: `SUMMARY | OPERATOR` (= 264).

### 0.3 BComponent Lifecycle

Override these in your `BComponent` [ev: corpus B4]:

```
loaded()            — deserialized from .bog; NO parent or space yet
mounted()           — entered the station tree; parent and space available
started()           — station is up, services active; start timers here
descendantsStarted()— all children have also called started()
stationStarted()    — storage, licensing, networking all operational
atSteadyState()     — engine transients settled; gate hardware writes on this
stopped()           — shutdown; cancel timers, close connections
descendantsStopped()— all children have also stopped
```

**Thread safety**: all lifecycle callbacks run on the **engine manager thread** — the same thread
that processes `changed()`. Never block it, never throw on it. Dispatch heavy work off-thread.

### 0.4 The Auto-Description Loop

Niagara's "WYSIWYG over Java" property comes from three pillars [ev: corpus B4]:

1. **Slots as universal unit** — every property, action, event is a slot; flags and facets
   describe it fully without touching the type.
2. **Strict type hierarchy** — the three-question decision rule (§0.1) is enforced by the
   compiler.
3. **Extensibility without recompile** — dynamic slots (added at runtime via
   `component.add(name, value, flags, facets, Context.commit)`) are serialized to `.bog`
   exactly like frozen ones.

---

## 1. Module Anatomy and Runtime Profiles

### 1.1 Profiles

A logical module splits into **runtime-profile jars** [ev: corpus B817]:

| Profile | Loaded by | Purpose |
|---------|-----------|---------|
| `-rt` | JACE daemon, supervisor (headless) | ALL station logic must live here |
| `-ux` | Browser (BajaScript / RequireJS) | HTML/JS UI, BajaScript type extensions |
| `-wb` | Workbench (Swing) | Engineer-facing tools, device/point managers |
| `-se` | Server-extension | All profiles; rare |
| `-doc` | Workbench help browser | Documentation only; a separate module, not a part |

**Critical rule**: `runtimeProfile="wb"` is **silently not loaded** on a headless daemon
(`-rp:rt,se`). Any station logic in `-wb` is invisible on a JACE — the highest-severity
mistake you can make.

Profile **dependency matrix** — what each profile may import [ev: corpus B12]:

- `rt` → only `rt`
- `ux` → `rt` + `ux`
- `wb` → `rt` + `ux` + `wb`
- `se` → all

### 1.2 What a Module Ships

Each part (jar) carries a fixed resource set [ev: corpus B817]:

| File | Role |
|------|------|
| `META-INF/module.xml` | Generated by build: profile, vendor, version, dependencies, type list |
| `module-include.xml` | **Author-maintained** `<type>` registry; INPUT to Slotomatic |
| `module.lexicon` | i18n string table (key = value, `#` comments) |
| `module.palette` | BOG XML of draggable pre-built component trees for Workbench |
| `rc/` (ux only) | Browser resources: built JS bundle, CSS, HTML, icons |

### 1.3 Package Naming Convention

Follow Tridium's pattern [ev: corpus B817]:

- `javax.baja.*` — reserved for Tridium's public framework API. Never use this.
- `com.tridium.<module>` — Tridium implementation.
- **Your modules: `com.<vendor>.<Module>[.<profile-sub>]`** — one package tree, consistent.

One public `@NiagaraType` per `.java` file, `BXxx` naming convention.

---

## 2. Project Scaffold — The Gradle Build

### 2.1 Project Layout

The Workbench devkit wizard creates this structure [ev: corpus B960]:

```
<rootProject>/
├── gradlew  gradlew.bat
├── settings.gradle.kts          ← plugin resolution, findProjects() auto-discovery
├── build.gradle.kts             ← vendor{} + signing plugin
├── gradle.properties            ← niagara_home, niagara_user_home, JDK path
└── <ModuleName>/
    ├── niagara-module.xml       ← module identity + profile list
    ├── <ModuleName>-rt/
    │   ├── <ModuleName>-rt.gradle.kts
    │   ├── module-include.xml   ← <type> registry
    │   ├── module.lexicon
    │   ├── module.palette
    │   ├── moduleTest-include.xml  ← test-type registry (SEPARATE jar)
    │   └── src/com/<vendor>/<Module>/
    ├── <ModuleName>-ux/         ← only if browser layer needed
    │   ├── <ModuleName>-ux.gradle.kts
    │   ├── module-include.xml
    │   ├── package.json
    │   ├── Gruntfile.js
    │   └── src/rc/              ← JS, HTML, CSS
    └── <ModuleName>-wb/         ← only if Workbench Swing UI needed
        └── <ModuleName>-wb.gradle.kts
```

### 2.2 `niagara-module.xml`

One file at module root, declares the module identity and which parts exist [ev: corpus B960]:

```xml
<niagara-module moduleName="MyModule" preferredSymbol="mmod" runtimeProfiles="rt,ux"/>
```

There is no `module-parts.xml` in N4 — that was an AX artefact [ev: corpus B12].

### 2.3 `settings.gradle.kts`

```kotlin
// Resolve where Niagara lives: gradle property → system property → NIAGARA_HOME env
pluginManagement {
    val niagara_home: String by settings  // from gradle.properties
    val gradlePluginHome = "$niagara_home/etc/m2/repository"
    repositories {
        maven { url = uri(gradlePluginHome) }
    }
    val gradlePluginVersion = "7.3.40"  // pin to SDK version
    val settingsPluginVersion = "7.3.0"
    plugins {
        id("com.tridium.settings.multi-project") version settingsPluginVersion
        id("com.tridium.niagara-module") version gradlePluginVersion
        id("com.tridium.niagara-signing") version gradlePluginVersion
        id("com.tridium.vendor") version gradlePluginVersion
        // add: convention.niagara-home-repositories for flat-file Maven repos
    }
}

// Auto-discovers subprojects by the <part>/<part>.gradle.kts layout — no manual include()
apply(plugin = "com.tridium.settings.multi-project")
rootProject.name = "MyModule"
```

[ev: corpus B960]

### 2.4 Root `build.gradle.kts`

```kotlin
plugins {
    id("com.tridium.niagara")
    id("com.tridium.vendor")
    id("com.tridium.niagara-signing")
    id("com.tridium.convention.niagara-home-repositories")
}

vendor {
    defaultVendor("Angeles")        // vendor attribute in module.xml
    defaultModuleVersion("1.0.0")   // vendorVersion on ALL module parts
}
```

**Key rule**: `defaultModuleVersion(...)` lives in the GROUP/root `build.gradle.kts`, not in
any per-part `.gradle.kts` and not in the module manifest directly [ev: corpus B960].

The `niagara-home-repositories` plugin registers `$NIAGARA_HOME/bin/ext` and
`$NIAGARA_HOME/modules` as flat-file Maven repositories so your module compiles against
the installed Niagara [ev: corpus B960].

### 2.5 `gradle.properties`

```properties
niagara_home=C:\\<niagara-install>\\Niagara-4.14.0.162
niagara_user_home=C:\\Users\\<user>\\Niagara4.14\\<distribution>
nodeHome=C:\\Program Files\\nodejs          # only for ux modules
# Pin Niagara's own JRE:
org.gradle.java.installations.paths=<niagara_home>\\jre
org.gradle.java.installations.auto-detect=false
org.gradle.java.installations.auto-download=false
```

Do not commit absolute host paths; use a `.EXAMPLE` file and let each dev override locally
[ev: corpus B960].

### 2.6 Per-Part `<ModuleName>-rt.gradle.kts`

```kotlin
plugins {
    id("com.tridium.niagara-module")
    id("com.tridium.niagara-signing")
    id("com.tridium.bajadoc")
    id("com.tridium.niagara-jacoco")
    id("com.tridium.niagara-annotation-processors")
}

moduleManifest {
    moduleName.set("MyModule")
    runtimeProfile.set("rt")
}

dependencies {
    api("Tridium:baja")                         // always needed
    api("Tridium:nre")
    // add as needed:
    // api("Tridium:alarm-rt")
    // api("Tridium:control-rt")
    // api("Tridium:driver-rt")
    // api("Tridium:basicDriver-rt")

    // test-only, NOT in the shipping jar:
    moduleTestImplementation("Tridium:test-wb")   // BTestNg + TestStationHandler
    moduleTestImplementation("Tridium:bajaui-wb")
    moduleTestImplementation("junit:junit:4.13.2")
}
```

[ev: corpus B955]

### 2.7 `module-include.xml`

**Author-maintained, not auto-generated** (see §7 and §10 pitfalls) [ev: corpus B711]:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<module>
  <types>
    <type name="MyService"   class="com.example.MyModule.BMyService"/>
    <type name="MyComponent" class="com.example.MyModule.BMyComponent"/>
  </types>
</module>
```

One `<type>` entry per exported `@NiagaraType` class. A class NOT listed here is dead
bytecode — Slotomatic will not process it and the type will never resolve.

### 2.8 `module.palette`

BOG XML of drag-and-drop component trees [ev: corpus B12]:

```xml
<bajaObjectGraph version="1.0">
<p h="1" m="b=baja mmod=MyModule" t="b:Folder">
  <p n="My$20Module$20Components" h="2" t="b:UnrestrictedFolder">
    <p n="MyService" h="3" t="mmod:MyService"/>
  </p>
</p>
</bajaObjectGraph>
```

Ship a non-empty palette for every module that exports reusable components. An empty palette
is a conformance failure (checklist L5, §9) [ev: corpus B817].

### 2.9 `module.lexicon`

Java `.properties` format [ev: corpus B12]:

```properties
# MyModule lexicon
MyService.displayName=My Service
MyService.status.displayName=Status
MyComponent.setpoint.displayName=Setpoint
MyComponent.setpoint.units=°C
```

In the jar it becomes `<ModuleName>-rt.lexicon`. Workbench shows raw camelCase names for any
slot missing a lexicon entry. Ship a non-empty lexicon [ev: corpus B817].

---

## 3. Writing the Runtime (-rt)

### 3.1 The @NiagaraType Pipeline

The codegen round-trip has five stages:

1. Write `@NiagaraType` on the class + add `<type>` to `module-include.xml`.
2. Run `./gradlew :<part>:slotomatic` — Slotomatic reads `module-include.xml` and your
   `@Niagara*` annotations and writes the AUTO slot region into your `.java`.
3. Build: `./gradlew :<part>:build`.
4. The built jar's `META-INF/module.xml` lists types; the station classloader resolves them
   lazily on first `Sys.loadType(BFoo.class)`.

### 3.2 @NiagaraType and Slot Annotations

```java
@NiagaraType
public class BMyComponent extends BComponent {

    /*+ BEGIN BAJA AUTO GENERATED CODE                         +*/
    /*+ DO NOT EDIT INSIDE THIS REGION (Slotomatic manages it) +*/

    // Slotomatic will fill this region after you run :slotomatic.
    // It generates: static Property/Action/Topic fields,
    // typed getters/setters, and the TYPE constant.

    public static final javax.baja.sys.Type TYPE = Sys.loadType(BMyComponent.class);
    public javax.baja.sys.Type getType() { return TYPE; }

    /*+ END +*/
}
```

**Annotations you write** (outside the AUTO region) [ev: corpus B4]:

```java
@NiagaraType
public class BMyComponent extends BComponent {

    @NiagaraProperty(
        name         = "setpoint",
        type         = "baja:AbsTemp",
        defaultValue = "BAbsTemp.make(20)",
        flags        = Flags.SUMMARY | Flags.OPERATOR,
        facets       = {
            @Facet(name = "BFacets.MIN", value = "BAbsTemp.make(-50)"),
            @Facet(name = "BFacets.MAX", value = "BAbsTemp.make(60)")
        }
    )
    @NiagaraProperty(
        name         = "status",
        type         = "baja:StatusString",
        defaultValue = "BStatusString.DEFAULT",
        flags        = Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY
    )
    @NiagaraAction(
        name          = "reset",
        flags         = Flags.ASYNC | Flags.CONFIRM_REQUIRED,
        parameterType = "baja:RelTime",
        defaultValue  = "BRelTime.ZERO"
    )
    @NiagaraTopic(
        name      = "onFault",
        eventType = "baja:ValueChangedEvent",
        flags     = Flags.HIDDEN
    )

    // --- AUTO region filled by Slotomatic after :slotomatic ---
    /*+ BEGIN BAJA AUTO GENERATED CODE +*/
    // ... (never hand-edit this block)
    /*+ END +*/
}
```

Slotomatic generates typed getters/setters (`getSetpoint()`, `setSetpoint(BAbsTemp)`),
action stubs (`doReset(BRelTime)`), and topic fire helpers (`fireOnFault(BValueChangedEvent)`).

### 3.3 Implementing a BComponent

```java
@NiagaraType
public class BMyController extends BComponent {

    @NiagaraProperty(name="output", type="baja:StatusNumeric",
        defaultValue="BStatusNumeric.make(0.0, BStatus.ok)",
        flags=Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY)
    @NiagaraProperty(name="setpoint", type="baja:Double",
        defaultValue="BDouble.make(20.0)",
        flags=Flags.SUMMARY | Flags.OPERATOR)

    /*+ BEGIN BAJA AUTO GENERATED CODE +*/
    // ... generated by Slotomatic
    /*+ END +*/

    // --- Lifecycle ---

    @Override
    public void started() throws Exception {
        super.started();
        // Wire children, start executors LAST.
        // Do NOT write to live hardware yet — wait for atSteadyState().
    }

    @Override
    public void atSteadyState() throws Exception {
        super.atSteadyState();
        // Safe to issue initial hardware commands here.
    }

    @Override
    public void stopped() throws Exception {
        // Cancel timers / close connections BEFORE super.
        if (scheduler != null) { scheduler.cancel(); scheduler = null; }
        super.stopped();
    }

    @Override
    public void changed(Property prop, Context cx) {
        super.changed(prop, cx);
        try {
            if (prop == setpoint) {
                recalculate();
            }
        } catch (Throwable t) {
            log.severe("changed() error", t);   // NEVER throw on the engine thread
        }
    }

    private void recalculate() {
        // Guard sensor values:
        BStatusNumeric reading = getInput();
        if (reading.getStatus().isFault() || reading.getStatus().isNull()) {
            // fail-safe: do NOT use reading.getDouble() — it is unreliable
            setOutput(BStatusNumeric.make(0.0, BStatus.fault));
            return;
        }
        double val = reading.getDouble() - getSetpoint().getDouble();
        setOutput(BStatusNumeric.make(val, BStatus.ok));
    }
}
```

Key rules:

- `super.started()` **first**.
- `super.stopped()` **last**.
- `super.changed(prop, cx)` **first**.
- `changed()` and all lifecycle callbacks: wrap body in `catch(Throwable){ log; }`.
- Never throw on the engine thread.
- Gate hardware writes on `atSteadyState()` or `Sys.atSteadyState()`.
- Guard `BStatusNumeric` with `isFault() || isNull()` before using the value.

### 3.4 BFrozenEnum — Custom Enum Types

```java
@NiagaraType
@NiagaraEnum(
    range = {
        @Range("off"),
        @Range("cooling"),
        @Range("heating"),
        @Range(value="fault", ordinal=99)  // explicit ordinal = stable serialization
    },
    defaultValue = "off"
)
public final class BRunMode extends BFrozenEnum {
    // Slotomatic + NiagaraEnum processor fill this
    /*+ BEGIN BAJA AUTO GENERATED CODE +*/
    /*+ END +*/
}
```

[ev: corpus B4] Never remove or rename an existing tag — any station that has saved a
`.bog` with that tag will fail to boot (see §10).

### 3.5 BSimple — Custom Value Types

```java
@NiagaraType
public final class BDimension extends BSimple {

    private final double width;
    private final double height;

    public static final BDimension DEFAULT = new BDimension(0, 0);
    public static final Type TYPE = Sys.loadType(BDimension.class);

    private BDimension(double w, double h) { width = w; height = h; }

    public static BDimension make(double w, double h) {
        return new BDimension(w, h);
    }

    @Override public Type getType() { return TYPE; }

    // Serialization — must use the same codec on both sides
    @Override public void encode(DataOutput out) throws Exception {
        out.writeDouble(width); out.writeDouble(height);
    }
    @Override public BObject decode(DataInput in) throws Exception {
        return new BDimension(in.readDouble(), in.readDouble());
    }
    @Override public String encodeToString() { return width + "," + height; }
    @Override public BObject decodeFromString(String s) {
        String[] p = s.split(",");
        return new BDimension(Double.parseDouble(p[0]), Double.parseDouble(p[1]));
    }

    @Override public boolean equals(Object o) {
        if (!(o instanceof BDimension)) return false;
        BDimension d = (BDimension) o;
        return Double.compare(width, d.width) == 0 && Double.compare(height, d.height) == 0;
    }
    @Override public int hashCode() {
        return java.util.Objects.hash(width, height);
    }
}
```

[ev: corpus B4]

### 3.6 PURE-MODEL Separation (The Testability Seam)

The highest-leverage structural principle [ev: corpus B817]: put the ALGORITHM in a plain-Java
class (zero `javax.baja` imports) and wrap it in a thin `BComponent` adapter.

```
com.example.MyModule/
  MyControl.java          ← pure Java, 0 baja imports, unit-testable in WSL
  BMyComponent.java       ← thin BComponent adapter; calls MyControl
```

Example:
```java
// MyControl.java — plain Java, no Baja
public final class MyControl {
    public static double computeOutput(double reading, double setpoint) {
        return setpoint - reading;
    }
}

// BMyComponent.java — thin adapter
public class BMyComponent extends BComponent {
    @Override
    public void changed(Property prop, Context cx) {
        super.changed(prop, cx);
        try {
            double out = MyControl.computeOutput(
                getInput().getDouble(),
                getSetpoint().getDouble());
            setOutput(BStatusNumeric.make(out, BStatus.ok));
        } catch (Throwable t) { log.severe("changed", t); }
    }
}
```

`MyControl` is unit-testable with plain JUnit in WSL. `BMyComponent` needs the NRE station
to instantiate. This seam is the reason ModuleD-wb's `model/` package is the structural
exemplar of the audited modules [ev: corpus B817].

---

## 4. Authoring a Driver (rt + wb)

> Skip this section if you are not building a field driver. For logic/dashboard modules,
> you consume drivers (BACnet, Modbus) but do not author them. This section is a reference
> if you ever need to integrate over a proprietary protocol.

### 4.1 The Component Hierarchy

Every N4 field driver follows the same skeleton [ev: corpus B955]:

```
BDeviceNetwork      ← the network; holds transport, poll scheduler, IP/port config
  └─ BDeviceFolder  ← container to organize devices (trivial, just a typed folder)
       └─ BDevice   ← one physical device; holds deviceId + BPointDeviceExt
            └─ BPointDeviceExt  ← the device's point container
                 └─ BPointFolder  ← container (trivial)
                      └─ BProxyExt  ← the proxy extension; per-point read/poll/write
```

Each concrete class simply extends the framework base and overrides type-factory hooks.
The **type-factory idiom** is the load-bearing pattern [ev: corpus B955]:

```java
// BEnvCtrlPointDeviceExt.java
@Override public Type getDeviceType()    { return BEnvCtrlDevice.TYPE; }
@Override public Type getProxyExtType()  { return BEnvCtrlPointProxyExt.TYPE; }
@Override public Type getPointFolderType() { return BEnvCtrlPointFolder.TYPE; }
```

These three overrides tell the framework which concrete subtypes to instantiate — nothing
in the rt component hardwires its children. The folder subclasses are trivially empty;
they exist only so the framework has a driver-specific `Type`.

### 4.2 Discovery Jobs

Discovery extends `BSimpleJob` (not a driver-specific base) [ev: corpus B955]:

```java
public class BDeviceDiscoveryJob extends BSimpleJob {
    @Override
    public void run(Context cx) throws Exception {
        // Send a "learn" request over the network
        String response = network.sendRequest("learn");
        // Parse response and accumulate learn-entries as BStruct values
        // in a HIDDEN | READONLY | TRANSIENT BFolder held on this job object.
        BDeviceLearnEntry entry = new BDeviceLearnEntry();
        entry.setDeviceName("Device1");
        add(entry);  // adds to the transient result bag
    }
}
```

The rt job only accumulates results. The wb manager (§4.3) reads the transient folder and
builds the real component tree. Learn-entries are `BStruct` value objects carrying just
enough data to reconstruct the component when added.

### 4.3 Polling

```java
// BEnvCtrlPollScheduler.java — just override doPoll, let the parent own the timer
public class BEnvCtrlPollScheduler extends BPollScheduler {
    @Override
    protected void doPoll(BIPollable p) {
        // 1. Guard — only poll when network is healthy:
        if (net.isDisabled() || net.isDown() || net.isFault()) return;
        // 2. Delegate to the component
        try {
            ((BIEnvCtrlPollable) p).poll();
        } catch (NotRunningException e) {
            // 3. Auto-unsubscribe stopped components
            unsubscribe(p);
        }
    }
}
```

A proxy ext joins the poll cycle in `readSubscribed()`:
```java
network.getPollScheduler().subscribe((BIEnvCtrlPollable) this);
```

[ev: corpus B955]

### 4.4 The Write Path — Async Worker + CoalesceQueue

The canonical "never block the calling thread" pattern [ev: corpus B955]:

```java
// BEnvCtrlPointProxyExt.java

// Step 1: operator write → queue it, return false (don't block)
@Override
public boolean write(Context cx) throws Exception {
    postWrite(cx);     // fire the ASYNC action
    return false;
}

// Step 2: postWrite is declared ASYNC
@NiagaraAction(name="postWrite", flags=Flags.ASYNC)
public void doPostWrite() {
    // runs on worker thread, not the calling thread
    String response = network.sendRequest("set " + deviceId + " " + value);
    if (response.startsWith("ok")) writeOk();
    else writeFail("rejected");
}

// Step 3: serialize writes through BWriteWorker + CoalesceQueue
// CoalesceQueue(1000): duplicate-key work items collapse to one → no flood
```

### 4.5 Workbench Manager UI (wb profile)

The wb manager uses `@AgentOn` to bind to the rt type — the component never references
the UI [ev: corpus B956]:

```java
@NiagaraType(agent = @AgentOn(types = {
    "myDriver:MyDeviceNetwork",
    "myDriver:MyDeviceFolder"
}))
public class BMyDeviceManager extends BDeviceManager {

    // The Model/Learn/Controller triad via factory overrides [ev: corpus B956]:
    @Override protected DeviceModel    makeModel()      { return new Model(this); }
    @Override protected MgrLearn       makeLearn()      { return new Learn(this); }
    @Override protected DeviceController makeController() { return new Controller(this); }

    // Controller: Discover button submits the rt job and hands its ORD to the Learn table
    class Controller extends DeviceController {
        @Override public void doDiscover(Context cx) {
            super.doDiscover(cx);
            getLearn().setJob(getNetwork().submitDeviceDiscoveryJob());
        }
    }

    // Learn: reads the transient folder the rt job filled
    class Learn extends MgrLearn {
        @Override public void jobComplete(BJob job) {
            if (job instanceof BDeviceDiscoveryJob)
                updateLearnData();  // refresh the table
        }
        @Override
        protected void updateLearnData() {
            BDeviceDiscoveryJob j = getDiscoveryJob();
            if (j == null) return;
            updateRoots(j.getLearnedDevices().getChildren(BDeviceLearnEntry.class));
        }
    }
}
```

The wb module declares `runtimeProfile="wb"` in its `.gradle.kts` and depends on `api("Tridium:driver-wb")`.
It is ONLY for the engineer's Workbench; the station daemon never loads it.

---

## 5. Authoring a UX / Dashboard Layer

### 5.1 When Do You Need a -ux Profile?

You need a `-ux` part when you want:
- A browser-facing UI served from the station (HTML/JS/CSS dashboard, HMI).
- A BajaScript type extension so browser code can resolve your custom type.

For a pure dashboard (no custom types), a `BWebServlet` in `-rt` + static `rc/` assets in
`-ux` is the usual pattern [ev: corpus B1015].

### 5.2 The Servlet + SPA Pattern (ModuleC)

**rt part** — the data facade and servlet [ev: corpus B1015]:

```java
// BMyService.java — rt; the ORD root the servlet walks
@NiagaraType
public class BMyService extends BAbstractService {
    // Frozen child slots: one BComponent per top-level entity
    // No computation here — just a structured container for the servlet to read
}
```

**ux part** — the servlet and pure router [ev: corpus B1015]:

```java
// BMyServlet.java — ux; extends BWebServlet
@NiagaraType(agent = @AgentOn(types="myModule:MyService"))
public class BMyServlet extends BWebServlet {

    @Override
    public String getServletName() { return "mymodule"; }   // → /mymodule/*

    @Override
    public void service(WebOp op) throws Exception {
        // Delegate to pure router (testable without Baja):
        MyDispatch.handle(op, this);
    }
}

// MyDispatch.java — 0 Baja imports; pure router (unit-testable in WSL)
public final class MyDispatch {
    public static void handle(WebOp op, BMyServlet ctx) throws IOException {
        String path = op.getRequest().getPathInfo();
        if (path == null) path = "/";

        // CSRF guard: /api/* requires X-Requested-With header
        if (path.startsWith("/api/") &&
            op.getRequest().getHeader("X-Requested-With") == null) {
            op.getResponse().sendRedirect("/mymodule/index.html");
            return;
        }

        if ("GET".equals(op.getRequest().getMethod()) && path.equals("/api/data")) {
            // RBAC: check bit, not role name [ev: corpus B755]
            if (!BPermissions.has(op, BPermissions.OPERATOR_READ)) {
                op.getResponse().sendError(403);
                return;
            }
            // Read data and respond
        }
        // ... static resource fallback
    }
}
```

Security rules:

- Server-side RBAC is **mandatory** — check `BPermissions.has(OPERATOR_WRITE)` (the bit,
  not a role name string) as the first line of every write handler. Fail closed.
- `@AgentOn requiredPermissions` controls whether the view is shown in Workbench — it is
  NOT security.
- Run mutations as the real authenticated `BUser` (`runAsUser`) so `canWrite()` applies.
- Guard every `/api/*` fetch with the CSRF header (`X-Requested-With: XMLHttpRequest`).

### 5.3 BajaScript Type Extension (for custom types)

If you have a custom `BSimple` that the browser needs to understand [ev: corpus B957]:

```java
// BMyTypeExt.java — ux profile
@NiagaraType(agent = @AgentOn(types = "myModule:MyType"))  // binds to your type by name
@NiagaraSingleton
public final class BMyTypeExt
    extends BBajaScriptTypeExt
    implements BIOffline {

    @Override
    public JsInfo getTypeExtJs(Context cx) {
        return JsInfo.make(
            BOrd.make("module://myModule/rc/baja/MyType.js"),   // the JS file
            BMyModuleJsBuild.TYPE);                              // the built bundle
    }
}

// BMyModuleJsBuild.java — declares the minified bundle
@NiagaraSingleton
public class BMyModuleJsBuild extends BJsBuild {
    public BMyModuleJsBuild() {
        super("myModule",
            BOrd.make("module://myModule/rc/myModule.built.min.js"));
    }
}
```

JavaScript side (`src/rc/baja/MyType.js`) [ev: corpus B957]:

```javascript
define(['baja!'], function(baja) {
    class MyType extends baja.Simple {
        encodeToString() { return this.$value; }
        // same codec as Java BSimple
    }
    return MyType;
});
```

The browser registration is **implicit** — driven by the Java `@AgentOn`, never by a
`baja.registerType()` call in JS.

### 5.4 The JS Build (ux `.gradle.kts`)

```kotlin
plugins {
    id("com.tridium.niagara-module")
    id("com.tridium.niagara-signing")
    id("com.tridium.niagara-grunt")     // Grunt/JS tooling
}

moduleManifest {
    moduleName.set("myModule")
    runtimeProfile.set("ux")
}

dependencies {
    api("Tridium:bajaScript-ux")
    api("Tridium:js-ux")
    api("Tridium:web-rt")   // provides BIOffline, JsInfo, BJsBuild
}

tasks.named<GruntBuildTask>("gruntBuild") {
    tasks("babel:dist", "copy:dist", "requirejs")
}
```

`package.json` devDependencies: `grunt` + `grunt-niagara` (Tridium's Grunt plugin providing
karma/requirejs/babel/eslint tasks) + `babel` + `babel-plugin-istanbul`.

[ev: corpus B957]

---

## 6. Testing

### 6.1 The Two Testing Tiers

| Test type | Framework | When it works | What it needs |
|-----------|-----------|---------------|---------------|
| Pure-Java unit test | plain JUnit | WSL, no station needed | Zero Baja imports in the subject class |
| Niagara moduleTest | `BTestNg` + TestStationHandler | Windows station, or niagaraTest task | Running NRE station |

The offline-instantiation boundary [memory `baja-offline-instantiation-boundary`]: a `BComponent`
cannot be constructed outside the NRE. `new BMyComponent()` in a bare JUnit test will fail
because `Sys.loadType(...)` requires the kernel initialized.

### 6.2 Pure-Java Unit Tests

Keep the subject's algorithm in a plain-Java class (zero Baja imports — the pure-model seam,
§3.6). Test that class with standard JUnit:

```java
// src/test/java/com/example/MyModule/MyControlTest.java
public class MyControlTest {
    @Test
    public void testComputeOutput() {
        assertEquals(3.0, MyControl.computeOutput(17.0, 20.0), 0.001);
    }
}
```

Run with `./gradlew :<part>:test` or via `run-pure-tests.sh` in WSL.
The audited ModuleA and ModuleB have 24+ pure tests this way [ev: corpus B817].

### 6.3 Niagara moduleTest — BTestNg

For testing `BComponent` behaviour (link constraints, lifecycle, slot interaction), you need
a real station [ev: corpus B958]:

```java
// srcTest/com/example/MyModule/test/BMyComponentTest.java
@NiagaraType
@Test(groups = {"mymodule"})
public class BMyComponentTest extends BTestNg {

    private TestStationHandler handler;
    private BIComponentSpace station;

    @BeforeClass
    public void setupBeforeClass() throws Exception {
        handler = createTestStation();
        handler.startStation();
        station = handler.getStation();
        // Add your component under test:
        root = new BMyComponent();
        station.getComponent("/").add("root", root);
    }

    @AfterClass
    public void teardownAfterClass() throws Exception {
        handler.releaseStation();
    }

    @Test
    public void testSetpointChange() {
        root.setSetpoint(BDouble.make(25.0));
        Assert.assertEquals(root.getSetpoint().getDouble(), 25.0, 0.001);
    }
}
```

Registration: add a SEPARATE `moduleTest-include.xml` (NOT in the main `module-include.xml`):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<module>
  <types>
    <type name="MyComponentTest"
          class="com.example.MyModule.test.BMyComponentTest"/>
  </types>
</module>
```

And add to `.gradle.kts`:

```kotlin
moduleTestImplementation("Tridium:test-wb")     // BTestNg, TestStationHandler
moduleTestImplementation("Tridium:bajaui-wb")
```

[ev: corpus B958] This is the exact wiring ModuleA-rt and ModuleB-rt were missing.

### 6.4 Browser/UX Tests — Jasmine + Karma

For a `-ux` module with custom JS types or complex client-side logic [ev: corpus B957]:

```javascript
// srcTest/rc/spec/MyTypeSpec.js
describe("MyType", function() {
    var MyType;
    beforeAll(function(done) {
        require(['baja!myModule:MyType'], function(t) {
            MyType = t;
            done();
        });
    });
    it("encodes and decodes round-trip", function() {
        var t = new MyType(42.0);
        expect(t.encodeToString()).toBe("42.0");
    });
});

// srcTest/rc/browserMain.js — Karma entry
setupAndRunSpecs({
    user: 'admin', pass: 'test',
    specs: ['spec/MyTypeSpec'],
    // Stub the built bundle so Karma loads unminified sources:
    define: { 'myModule.built.min': { /* stub */ } }
});
```

The harness needs a minimal test station in `srcTest/rc/stations/`. `grunt-niagara` deploys
it automatically before running Karma.

### 6.5 The niagaraTest Gap (Known Issue)

As of gradle-niagara plugin **7.6.17** (N4.14), the `moduleTestAnnotationProcessor` does not
generate the metadata XML that `writeTestModuleXml` needs for `@NiagaraType` classes in
`srcTest/`. Result: `niagaraTest` runs 0 tests silently.

**Workaround**: pure-Java tests run fine via `./gradlew test`. For `BTestNg` moduleTests,
run them from Workbench's `Tools → Run Tests` against a live station until the plugin issue
is resolved.

---

## 7. The Dev Loop — Edit → Build → Deploy → Verify

### 7.1 Full Loop

```bash
# 1. EDIT .java — write @Niagara* annotations outside the AUTO region
#    If it's a NEW type: also add <type name="..." class="..."/> to module-include.xml

# 2. SLOTOMATIC — only when a @Niagara* annotation changed:
./gradlew :<part>:slotomatic

# 3. BUILD + auto-sign:
./gradlew :<part>:build

# 4. DEPLOY (backup → copy JARs → verify types):
./scripts/ng-deploy.sh   # shop wrapper — backup→gradlew→copy→verify types vs EXPECTED

# 5. RESTART the station/module so the registry rebuilds and new types load
```

[ev: corpus B711]

### 7.2 When to Run Slotomatic

| Situation | Mode |
|-----------|------|
| No `@Niagara*` annotation changed | Skip slotomatic; just Build |
| Added/changed a `@NiagaraProperty`, `@NiagaraAction`, or `@NiagaraTopic` | Run `:slotomatic` then Build |
| Cache corrupt / want full regen | `./gradlew :<part>:slotomatic --force` |

Slotomatic reads `module-include.xml` as INPUT and writes the AUTO region into `.java` files.
It is NOT an annotation processor. The AUTO region carries a hash — a stale hash causes
compile errors or silent missing-slot bugs [ev: corpus B711].

**Never hand-edit inside the `/*+ BEGIN BAJA AUTO GENERATED CODE +*/` markers.**

### 7.3 Mode Decision by `git diff`

```bash
# Quick check: did any @Niagara* annotation change since last commit?
git diff --name-only HEAD | xargs grep -l '@Niagara' 2>/dev/null
```

If the grep hits: run Slotomatic. Otherwise: skip it.

### 7.4 Failure → Fix Quick Reference

| Symptom | Cause | Fix |
|---------|-------|-----|
| Compile error in slot constant | Stale AUTO region | Run `:slotomatic` |
| Type not found / resolve fails | Class not in `module-include.xml` | Add `<type>` entry |
| Feature missing on headless JACE | Logic in `-wb` | Move to `-rt` |
| Module won't load | Signing / verify mode | Check keystore alias; try `moduleVerificationMode=low` |
| Slot change silent, no crash | Exception swallowed on engine thread | Read `LogHistory` (engine thread never throws) |
| `niagaraTest` runs 0 tests | Plugin 7.6.17 discovery bug | Test from Workbench or pure JUnit |
| `BComponent` instantiation fails in WSL JUnit | Baja offline boundary | Use `BTestNg`+`createTestStation()` |

### 7.5 Target Version

Build against the SDK home matching the target station version by pointing `niagara_home`
at that SDK install (4.13/4.14/4.15) [ev: corpus B711]. A module built against 4.14 will
not load on a 4.13 station if you reference any 4.14+ API.

---

## 8. Signing, Permissions, and Hardening

### 8.1 Why Signing Is Mandatory

All N4 modules must be signed to load on a production station. The station classloader
verifies each JAR at add/class-load time against the module trust anchor in
`security/truststore.jks` [ev: corpus B817].

The signing uses a **raw RSA-2048 signature** (NOT standard `jarsigner` PKCS#7) —
a `.sig` sidecar file alongside the JAR. Standard `jarsigner` will not produce the right
format; the `com.tridium.niagara-signing` Gradle plugin is the only correct tool [ev: corpus B18].

### 8.2 The Signing Gradle Plugin

In the ROOT `build.gradle.kts`:

```kotlin
plugins {
    id("com.tridium.niagara-signing")
}
```

No explicit `niagaraSigning{}` block required in the default convention — the plugin reads
the signing keys from `niagara_user_home/security/keystore.jceks` automatically [ev: corpus B18].

For a dev/lab self-signed key:

```kotlin
// build.gradle.kts
niagaraSigning {
    aliases.set(listOf("mykey"))
    signingProfileFile.set(file("my-module-dev.jceks"))
    keystorePassword.set("<store-password>")
    keyPassword.set("<store-password>")
}
```

Generate the key:

```bash
keytool -genkeypair \
  -alias mykey -keyalg RSA -keysize 2048 \
  -dname "CN=My Dev, O=My Org, C=XX" \
  -validity 365 \
  -keystore ~/my-module-dev.jceks \
  -storetype JCEKS -storepass <store-password> -keypass <store-password>
```

Import the cert into the station's user-level trust store (NOT the install-level
`security/truststore.jks` — that would break the install integrity) [ev: corpus B18]:

```bash
keytool -exportcert -alias mykey -keystore ~/my-module-dev.jceks \
  -storetype JCEKS -storepass <store-password> -file mydev.cer

# User-level (safe — affects only this Workbench user):
keytool -importcert -alias mydev -file mydev.cer \
  -keystore <niagara_user_home>/security/cacerts.jceks \
  -storetype JCEKS -storepass <user-keystore-password>
```

### 8.3 moduleVerificationMode

The station defaults to `moduleVerificationMode=low` [ev: corpus B18]:

| Mode | Self-signed cert | Unsigned module |
|------|------------------|-----------------|
| `low` | Warning, loads | Warning, loads (except specific permission groups) |
| `high` | Rejected | Rejected |
| `highSecurity` | Rejected, station exits (-6) | Rejected |

For a production station, set `high` or `highSecurity` in `defaults/system.properties`
and plan a restart window.

### 8.4 module-permissions.xml

Most modules do NOT need `module-permissions.xml`. When the New Module Wizard generates
an empty scaffold — delete it. An empty permissions block adds no value and creates
confusion.

Use `@AgentOn(requiredPermissions=...)` on the view/extension annotations for view-level
access control. Enforce writes server-side with `BPermissions.has(...)`.

```xml
<!-- module-permissions.xml — ONLY if your module grants specific permissions -->
<?xml version="1.0" encoding="UTF-8"?>
<modulePermissions>
  <!-- Keep this empty or delete the file entirely.
       Use @AgentOn(requiredPermissions=...) for view access control.
       Use BPermissions.has(OPERATOR_WRITE) for write authorization. -->
</modulePermissions>
```

### 8.5 RBAC on Write Paths

```java
// Server-side write gate — first line of every POST/write handler:
if (!BPermissions.has(op, BPermissions.OPERATOR_WRITE)) {
    op.getResponse().sendError(403, "Not authorized");
    return;
}
// Run the mutation AS the authenticated user, so canWrite() applies:
Sys.getStation().runAsUser(user, () -> {
    target.set(newValue, cx);
});
```

Check the **bit**, not a role name string. Role names are forgeable and subject to rename;
the bit is the stable authoritative check [ev: corpus B755].

---

## 9. Conformance Checklist and Real Gotchas

### 9.1 Structure Conformance Checklist (L1–L11)

From [ev: corpus B817]:

| # | Check | Example result (audited modules) |
|---|-------|-------------------|
| L1 | Every `.java` package is `com.<vendor>.<Module>[.<sub>]`, consistent | PASS — all `com.<vendor>.*` |
| L2 | Exactly one public `@NiagaraType` per `.java` file | PASS |
| L3 | A pure-model package (`…/model/` or equivalent) with 0 baja imports, tested in WSL | ModuleD-wb PASS; ModuleA/ModuleB are flat (no `model/` pkg) |
| L4 | `module.lexicon` present AND non-empty (≥1 key=value line) | ModuleD rt+ux FAIL (empty lexicons) |
| L5 | `module.palette` present AND non-empty | ModuleC-wb FAIL (empty palette) |
| L6 | Source ships `module-include.xml`, not a hand-authored `META-INF/module.xml` | PASS |
| L7 | `<dependency>` versions are 3-part floors, not the 4-part self-stamp | verify on each module |
| L8 | Signed jar (NIAGARA4 or vendor `.SF`+`.RSA`) present | PASS |
| L9 | No empty skeleton part (declared `-wb`/`-ux` with 0 `.java` AND empty palette/lexicon) | ModuleC-wb FAIL |
| L10 | No absolute host paths in tracked `gradle.properties` | ModuleA/ModuleB FAIL — hardcoded `C:\…` paths |
| L11 | A module with both pure-JUnit and `BTestNg` tests declares BOTH `moduleTestImplementation("junit:junit")` AND `moduleTestImplementation(":test-wb")` | ModuleA-rt/ModuleB-rt partial |

### 9.2 The Dependency Floor Rule

In `module-include.xml`, write a **3-part floor** (minimum version), not a 4-part
build-stamp [ev: corpus B817]:

```xml
<!-- CORRECT — 3-part minimum -->
<dependency vendor="Tridium" vendorVersion="4.14.0"/>

<!-- WRONG — 4-part self-stamp means only that exact build works -->
<dependency vendor="Tridium" vendorVersion="4.14.0.162"/>
```

### 9.3 BOG Schema Change Safety Matrix

When upgrading an existing module, know which changes are safe [ev: corpus B754]:

| Change | Verdict |
|--------|---------|
| ADD a frozen Property/Action/Topic | **SAFE** — old .bog has no entry; new slot takes its default |
| REORDER frozen slots | **SAFE** — resolution is by name, not index |
| Change default/flags/facets | **SAFE** (semantics may shift) |
| ADD an enum tag | **SAFE** |
| REMOVE a frozen complex Property | **SAFE-ish** — shunts to a dynamic slot |
| REMOVE a frozen simple Property | **LOSSY-SAFE** — value dropped, boots |
| RENAME a frozen slot | **SAFE-but-orphaned** — old name becomes dynamic, new name gets default |
| RETYPE a simple Property (e.g. BDouble → BString) | **OUTAGE** — parse fails, station won't boot |
| REMOVE or RENAME an enum tag already in a .bog | **OUTAGE** — `InvalidEnumException` at decode |
| Class missing (removed from module) | **OUTAGE** if the .bog references it |

**Rule**: always ADD, never retype or remove a slot/tag with saved station data. If you must
change a slot's shape: ADD-new + migrate in `started()` + leave old deprecated [ev: corpus B754].

### 9.4 Real Gotchas

1. **BComponent not linkable directly as a Property value.** Use `BOrd` (a `BSimple`); resolve
   it at read time with `resolve()`. [ev: corpus B4]

2. **`equals()` default = identity, not value.** Use `equivalent()` for semantic equality
   on `BObject`. Only `BSimple` and subclasses compare by value. [ev: corpus B4]

3. **Faulted sensor → 0.0 is fail-dangerous in high-limit protection.** Always guard
   `BStatusNumeric` with `isFault() || isNull()` before using the double. Returning 0.0
   for a faulted amp sensor DISABLES overload protection.

4. **Re-entering `.add()` inside an `added()` callback → deadlock.** The add/remove/rename
   operations are synchronized in BComponent. [ev: corpus B4]

5. **`module-include.xml` is an INPUT you author, not auto-generated by the build.**
   A class not listed in `<type>` is dead bytecode. No build error warns you. [ev: corpus B711]

6. **Indirect links for restart-order safety.** When creating a programmatic link in
   `added()`, use an indirect (ORD-based) link: `new BLink(sessionOrd, sourceSlot, targetSlot, true)`.
   A direct link breaks if the target starts before the source. [ev: corpus B958]

7. **`TRANSIENT` on a config slot you want persisted.** The `.bog` will silently not save it;
   the slot resets to default on every restart. Check Workbench's property sheet for the
   slot's flag letter codes (`t`=TRANSIENT, `r`=READONLY, etc.). [ev: corpus B755]

8. **Empty `-wb` skeleton parts** cost a boot load + signature verify for nothing, and
   confuse structure checks. Either fill them or delete the part declaration. [ev: corpus B817]

9. **Slotomatic skipped after annotation change.** The AUTO region hash goes stale. You get
   compile errors or, worse, a module that builds but the slot field is missing at runtime.
   Always run `:slotomatic` when you change any `@NiagaraProperty`, `@NiagaraAction`, or
   `@NiagaraTopic`.

10. **CSRF header missing on `/api/*` fetch calls.** If your servlet dispatches a 302 for
    requests missing `X-Requested-With`, every fetch that omits it silently redirects to the
    login page and `res.json()` throws. Symptom: page loads, all values show `--`. Put the
    header in your shared fetch wrapper so it can't be forgotten.

---

## 10. Pitfalls and Version Notes

### 10.1 4.13 vs 4.14 Differences

| Concern | 4.13 | 4.14 |
|---------|------|------|
| Gradle plugin version | 7.3.40 (settings 7.3.0) | 7.6.17 |
| `niagaraTest` discovery | Works (?) | Broken — 0 tests silently |
| API surface | Stable base | Minor additions; drivers SPI stable |

The SDK example modules ([ev: corpus B955]–[ev: corpus B960]) are at N4.13.2.18.5 but the driver SPI,
ux type-extension, and moduleTest framework are stable across 4.13→4.14 [ev: corpus B961].

### 10.2 `defaultModuleVersion` Location

`defaultModuleVersion("X.Y.Z")` belongs in the GROUP/ROOT `build.gradle.kts`, inside the
`vendor {}` block — not in the per-part `.gradle.kts`, not in the module manifest:

```kotlin
// root build.gradle.kts
vendor {
    defaultVendor("Angeles")
    defaultModuleVersion("2.1.0")    // ← HERE only
}
```

[ev: corpus B960]. Bump this on every schema or
behaviour change so the manifest/backup creates an audit trail [ev: corpus B754].

### 10.3 No Per-Module Migration Hook

There is **no** "my saved data was written by an older version — run my migrator" callback.
`BModule` is final and has no `upgrade()` or `moduleStarted()` override point [ev: corpus B754].

If a component must survive its own schema change, detect the stranded slots in `started()`
or `atSteadyState()` and rewrite them:

```java
@Override
public void started() throws Exception {
    super.started();
    // Self-migration example: old slot "temperature" renamed to "supplyTemp"
    Property old = getDynamicProperty("temperature");
    if (old != null && get(supplyTemp).equals(BDouble.DEFAULT)) {
        setSupplyTemp((BDouble) get(old));
        remove(old, Context.commit);
    }
}
```

### 10.4 AX vs N4 Breaking Changes

If migrating from Niagara AX [ev: corpus B12]:

- `BICollection` does not exist in N4 — use `BITable<T>` (typed).
- Batch Alarm/History calls → connection-oriented (AutoCloseable statement objects).
- `build.xml` → `build.gradle.kts`.
- Old XML `<slot>` definitions → `@NiagaraProperty` annotations.
- Modules as a single directory → per-profile parts in separate folders.

### 10.5 Slot Freeze Rule

After deploying to a live station with data, treat existing frozen slots as **frozen forever**.
Never retype a simple Property or rename/remove an enum tag on a module that has saved stations.
The only safe evolution path is ADD-new + optional self-migration in `started()`.

### 10.6 The `.bog` Bind-by-Name Rule

The `.bog` file records slot names, not versions or hashes. When the station boots it
reconciles the saved data against WHATEVER version of the module is installed — purely
by slot name [ev: corpus B754]. There is no "this slot was renamed" metadata to help. This
is why the rename-is-safe-but-orphaned row in the matrix (§9.3) does not auto-migrate:
the old name becomes a dynamic slot carrying the old value; you must write the migration
yourself in `started()`.

---

## Quick Start Summary

1. **Create**: Workbench `Tools → New Module`; set name, symbol, vendor, rt profile. Import in IntelliJ with JDK 8.
2. **Scaffold**: edit `module-include.xml` to list your `<type>` entries; write `@NiagaraType`/`@NiagaraProperty` on your `BComponent` subclass.
3. **Codegen**: `./gradlew :<part>:slotomatic` fills the AUTO region.
4. **Build**: `./gradlew :<part>:build` — compiles, JARs, and signs automatically.
5. **Deploy**: `./scripts/ng-deploy.sh` — backup → copy → verify types.
6. **Test pure logic**: plain JUnit in WSL; `BTestNg` + `createTestStation()` for station-dependent tests.
7. **Evolve safely**: ADD slots only; never retype or remove with live data; bump `defaultModuleVersion` on every change.

---

*Sources: synthesis of the kit's corpus blocks, cited inline by block number.*
*Per-session procedure: [`../BUILD-LOOP.md`](../BUILD-LOOP.md). Module-kind guides: [`../types/`](../types/).*
*Prerequisites of the tools: [`../PREREQS.md`](../PREREQS.md).*
