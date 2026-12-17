# Observability — logging, spy pages, fault surfacing, audit

Four diagnostic surfaces: **logger** (async, BQL-queryable), **spy page** (live snapshot,
adminRead), **fault slot** (wire-sheet visible), **audit trail** (attributed user-action log).

---

## 1 · Logging — `java.util.logging.Logger`

`javax.baja.log.Log` is `@Deprecated`. Use the JDK logger exclusively.

```java
// One static field per class; name = module short name, NOT the FQCN.
private static final Logger LOG = Logger.getLogger("modbusCore");
```

**Kit convention:** name the logger after `moduleName` so an integrator can tune a module as one category.
The course examples use `Logger.getLogger("slides")` (`Slide Code/…/BLoggingExample.java:89`) and
`Logger.getLogger("training")` (Lab 7 `BWorkOrderService.java:271`) (corpus B1236).
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Platform/workbench-LoggerConfiguration.txt:7-13`
shows how to configure a category such as `bacnet.client` at `FINE` in DebugService. The name check is ours:
`toolbelt/lint-logger-name.sh <module-root>` WARNs on a literal outside `moduleName` or `<moduleName>.<child>`
and on `Logger.getLogger(X.class.getName())`. `[ev: retro n4-course-parity-observability-horizons Δ3]`

Default level, raising one category at FINE, and the console's localized level names: `types/diagnostics.md` § 2.

A `BDevice` inherits the network's logger name + device path automatically:
`device.getLogger()` returns a logger named `"<moduleShortName>.<deviceName>"` —
do not construct a separate one in the device class. [ev: code modbusCore-rt `BModbusClientPollGroup.java` `device.getLogger()`; code bacnetAws-rt `BacnetAwsServlet.java` `Logger.getLogger("bacnetAws")`]

### Level mapping

| `java.util.logging.Level` | Meaning |
|---|---|
| `FINE` / `FINEST` | Trace — normally off in production |
| `INFO` | Operational message (startup, major state change) |
| `WARNING` | Recoverable problem; kept by `BLogHistoryService` (so is `INFO`: default `minimumSeverity`, below) |
| `SEVERE` | Error |
| `CONFIG` | Rarely used — prefer `INFO` or `FINE` |

**Message vs stack trace:** log the one-line message at `SEVERE`/`WARNING`/`INFO`; attach the stack trace
(`LOG.log(Level.FINE, msg, ex)`) only from `FINE` down, so a production station shows the reason without the trace.
`[ev: corpus B1418 §1418.2 a]`

**Check the station's `LogHistoryService.minimumSeverity`.** This single threshold filters history for all
loggers. Lowering it to `fine` with Unlimited capacity can fill the disk. Restore the previous level after tracing.
The 4.15.6.20 guides disagree on the default:
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Histories/history-LogHistoryService.txt:27` lists Error;
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Platform/ConfiguringStationLogHistory-291ACA42.txt:16`
lists Info. For 4.14.0.162 the code establishes `info` [CERT] `com/tridium/history/log/BLogHistoryService.java:78`
(corpus B1418 §1418.2 b). That does not establish the 4.15 runtime default or a station's configured level.

**Kit convention: log a state change, not every call.** `toolbelt/lint-log-flood.sh` WARNs on an unguarded call.
At an `info` threshold, repeated `INFO` messages from `changed()`, a periodic tick or a driver handler can flood
history. One message accounted for 214 of 456 system-log lines on a station. On a controller, that history writes
to flash. Remember the last state and log only when it changes
(`if (state != lastState) { LOG.info(...); lastState = state; }`).
`[ev: issue #1205]` `[ev: corpus B1474 §1474.7 K4]` `[ev: corpus B1295 §1295.1]`

**Guard expensive strings** at `FINE`/`FINEST`:

```java-pseudo
if (LOG.isLoggable(Level.FINE)) {
    LOG.fine("poll: device=" + device.toPathString() + " bytes=" + Arrays.toString(data));
}
```

[ev: code clientCertAuth-rt `ClientCertAuthUtils.java` `if (log.isLoggable(Level.FINE))`]

**Why `System.out.println` is wrong:** bypasses `BLogHistoryService`; output lands only
in `stdout.txt`, is not BQL-queryable, not level-filtered, and unmonitored on a headless JACE.
Users cannot turn it off — tech support has traced station console spam to third-party modules that print.
`toolbelt/lint-no-system-out.sh` enforces the rule.
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Platform/workbench-LoggerConfiguration.txt:7-13` shows how operators
set a category's level through DebugService. Use a logger so that control applies. The ban on direct console output
is kit policy, not a Java restriction; the Developer Guide itself prints query results in `devguide-clean/collections.txt:72-77`.
[ev: corpus B92/B106] `[ev: corpus B1418 §1418.2 c]`

**`module-permissions.xml`:** declare `java.util.logging.LoggingPermission "control"` so
station admins can change log levels at runtime via the Workbench log viewer. The Gradle
plugin inlines this into `META-INF/module.xml` at build time.

---

## 2 · Spy pages — `spy:/` diagnostic tree

The spy tree is open to a super user, or to a Context with no user (in-process); a user with admin read alone is
refused. `BSpyScheme.resolve` throws an `UnresolvedException` ("You need to have Super User Permissions to view a SPY
Page.") for a Context whose user is not a super user, and passes a Context with no user; `BSpySpace.canRead` asks for
admin read on top of that, which a super user has (4.14.0.162).
`[ev: code baja javax/baja/spy/BSpyScheme.java:43-52]` `[ev: code baja javax/baja/spy/BSpySpace.java:94-96]`
`[ev: corpus B1484 §1484.7]` Register in `started()`:

```java-pseudo
@Override
public void started() throws Exception {
    super.started();
    Spy.ROOT.add("myMod", new MyModuleSpy(this));  // key = module short name
}
```

[ev: code workbench-wb `NavMonitor.java` `Spy.ROOT.add("navMonitor", ...)`; code fox-rt `BFoxConnection.java` `Spy.ROOT.add("fox", ...)`]

A custom driver's comm or write queue depth and overflow count, shown like the stock MS/TP diagnostics: `types/driver-authoring.md` § 11.4.

### Leaf page for `Spy.ROOT`: extend `Spy`, override `write(SpyWriter)`

`Spy.ROOT.add(name, page)` takes a `Spy`, an abstract class with one abstract method, `write(SpyWriter)`; `SpyDir`
is a class (`SpyDir extends Spy`), not an interface to implement. The method is `public abstract void write(SpyWriter out)
throws Exception` (docSource 4.14.0.162 `javax/baja/spy/Spy.java:45-46`). `Spy.ROOT` is a `SpyDir` and `SpyDir.add`
takes a `Spy`. `[ev: code baja javax/baja/spy/Spy.java:3-10]` `[ev: code baja javax/baja/spy/SpyDir.java:8,40]`
`[ev: corpus B1484 §1484.2, §1484.4]`

```java-pseudo
private static class MyModuleSpy extends Spy {
    private final BMyNetwork net;
    MyModuleSpy(BMyNetwork net) { this.net = net; }

    @Override
    public void write(SpyWriter out) throws Exception {
        out.startProps();
        out.trTitle("MyNetwork", 2);
        out.prop("CRC errors", net.totalCrcErrors);
        out.prop("Queue depth", net.queue.size());
        out.endProps();
        out.startTable(true);
        out.trTitle("Device stats", 3);
        out.w("<tr>").th("Device").th("Requests").th("NoResponse").w("</tr>\n");
        for (BMyDevice d : net.getDeviceList())
            out.w("<tr>").td(d.getName()).td(d.requests).td(d.noResponse).w("</tr>\n");
        out.endTable();
    }
}
```

`startProps`/`endProps` = two-column key-value table. `startTable(true)`/`endTable` = full HTML
table. [ev: code modbusCore-rt `BModbusNetwork.java` spy() — startProps/trTitle/prop/endProps + startTable; code knxnetIp-rt `BConnection.java`; code cloudIotHubDep-rt `BMessageQueue.java`]

### A component's own page: override `spy(SpyWriter)` — on `BDeviceNetwork` / `BDevice` call `super` first

`spy(SpyWriter)` is a method of `BObject`, not of `Spy`: it is how a component prints its own page, and it is not
what `Spy.ROOT.add` calls. `[ev: code baja javax/baja/sys/BObject.java:145]` `[ev: corpus B1484 §1484.2, §1484.4]`

Every component already prints a base page: `BComplex.spy` prints its slots, knobs and relations, and `BDeviceNetwork`
adds a "License Limits" table before it calls `super.spy(out)`; `BDevice` adds no override of its own. Always call
`super.spy(out)` first, so the framework rows come before yours:
`[ev: code baja javax/baja/sys/BComplex.java:475]` `[ev: code driver-rt javax/baja/driver/BDeviceNetwork.java:470-484]`

```java-pseudo
@Override
public void spy(SpyWriter out) throws Exception {
    super.spy(out);      // framework rows first
    out.startProps();
    // … your counters …
    out.endProps();
}
```

[ev: code modbusCore-rt `BModbusNetwork.java` and `BModbusDevice.java` — both call `super.spy(out)`]

`tests/spy-recipes-compile.bats` compiles both recipes above, and the registration in `started()`, against the
platform jars (`baja.jar`, `driver-rt.jar`, `alarm-rt.jar`) with `javac --release 8`, and checks that the old
`implements SpyDir` form is refused. It skips when no Niagara install is on the host.

### Cost of a spy page: five checks before you add one

A page is code the station runs on someone else's request. Check each item before you publish a page; the evidence line
of each is a platform page that follows it or one that does not. (4.14.0.162; nothing was measured on a large station,
gap B1484-G9, and no row threshold exists beyond the platform's own 1000.) `[ev: corpus B1484 §1484.7]`

1. **It runs on a web-server thread, for a super user, and must finish fast.** `BSpyServlet.doGet` calls
   `spy.write(out)` on the request thread, never on `Nre:Engine`, and the servlet has no row or byte limit, so only your
   page bounds the work. `[ev: code web-rt com/tridium/web/servlets/BSpyServlet.java:37,90]`
2. **Take no lock that other threads hold while they work: not the component's own monitor, not a queue's.** Copy the
   numbers under a short lock, release it, then print. The platform pages that hold one: `Metrics` holds `Metrics.lock`
   for the whole page `[ev: code baja com/tridium/sys/metrics/Metrics.java:325-336]`; the engine's async queue page
   holds the monitor of the queue the engine itself uses
   `[ev: code baja com/tridium/sys/engine/EngineManager.java:510-535]`;
   a BACnet network's page holds `synchronized (this)`, its own monitor, while it prints one row per device id
   `[ev: code bacnet-rt javax/baja/bacnet/BBacnetNetwork.java:731-742]` `[ev: corpus B1470 §1470.4]`.
3. **No I/O, no ORD resolve, no job and no remote call while the page is written.** The data recovery page holds two
   monitors and resolves each source ORD while it writes, so one slow source holds the page and both monitors
   `[ev: code platDataRecovery-rt com/tridium/platDataRecovery/BDataRecoveryService.java:2777-2800]`.
4. **Cap the rows and say when a cap cut the list.** The engine's queue and timer pages stop at 1000 rows and print a
   `more...` row `[ev: code baja com/tridium/sys/engine/EngineManager.java:510-535,718-748]`; the proxy-point list stops
   at 1000 and prints the full count in its title
   `[ev: code driver-rt javax/baja/driver/point/BTuningPolicyMap.java:127-163]`. `super.spy(out)` is not capped: the
   base page prints one row per slot `[ev: code baja javax/baja/sys/BComplex.java:489-520]`,
   so on a folder of thousands of children its size is unknown `[INFER]`.
5. **Print counters from fields that are maintained anyway,** so the page costs a read and not a computation or a scan.
   The basic network prints its totals from fields the driver already updates
   `[ev: code basicDriver-rt com/tridium/basicdriver/BBasicNetwork.java:297-312]`. That page also moves its per-second
   baseline on every print, so its rate depends on who reads it: a page should not change the state it reports.

An mcp-n4 read of a spy page runs the same `write` on the station, so a slow page hurts every tool that reads it
`[ev: issue #1277]`. The scaffold (`--type driver`, `logic`) emits no component with a spy page (a grep of
`build-n4-module-kit/fixtures` for `spy` finds nothing, 2026-12-12), so there is no template to copy: start from the
component recipe above and keep to these five.

### A spy page is removed when the component stops, and never changes state

`SpyDir.add(name, child)` is a map put plus a list add, so a second add of the same name leaves a duplicate in the index
list; `remove(name)` exists, and two platform owners call it `[ev: code baja javax/baja/spy/SpyDir.java:40-56]`
`[ev: corpus B1484 §1484.2]`. A page registered in `started()` is therefore removed in `stopped()` (or
`serviceStopped()`) with the same name: `Spy.ROOT.remove("myMod")`. The effect on a module that stops and starts, a
duplicate index row and a page object that keeps its component alive, is `[INFER]`.

A page shows state and does not change it. It is written on the web-server request thread for a super user, so a change
made from it has no operator permission check and no audit record of the kind a component action has; that is a design
reason, not a platform rule `[ev: corpus B1484 §1484.7]`. The platform's own pages that change state are a GET link with
a token in 4.14.0.162 (`SpyWriter.addCsrfToken`, `verifyNameAndCsrfToken` and `getNameWithoutCsrfToken` are public
statics, `SpyWriter.java:169`, `:174`, `:200`) and a POST button in 4.15.6.20, where `addCsrfToken` throws
`UnsupportedOperationException("addCsrfToken deprecated")`; a module that calls the old helper fails when the page is
written (`[INFER]`) `[ev: corpus B1484 §1484.6]` `[ev: corpus B1484 §1484.8]`. Make the change a component action.

`toolbelt/lint-spy-page.sh <src-root>` WARNs three rows (advisory, `--strict` makes it exit 1): `spy-root-no-remove` (a
`Spy.ROOT.add(name, ...)` with no `Spy.ROOT.remove(name)` in `stopped()` or `serviceStopped()`), `spy-csrf-helper` (a call
of the three helpers) and `spy-mutation` (a `set...` call, `.invoke(`, `.post(`, `System.gc()` or a file writer inside
`write(SpyWriter)` of a `Spy` or inside `spy(SpyWriter)`). `// spy-page-ok: <reason>` on the line above waives a row.
[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/spy/SpyDir.txt:8-19` documents adding a
child and removing it by name. Pairing those calls at start and stop, avoiding old helpers and keeping the page
read-only are kit policies, not requirements of the directory API. `[ev: issue #1290]`

**HogsPage:** `/spy/sysManagers/engineManager/hogs` (a child page `hogs` of the engine manager,
`com/tridium/sys/engine/EngineManager.java:441`; live check 2026-11-30, lab station 4.14.0.162: the path
`sysManagers/engineManager/hogs` answered HTTP 200 with the table "Engine Hogs"; the old query-string form was not
tried and finds nothing by code, `SpyDir.find` being an exact name lookup in a map `[INFER]`)
lists top CPU consumers on the engine thread (long `ASYNC` handlers, expensive `execute()` cycles). The page builds
an array of every component and sorts all of them before it prints 100, so do not open it in a loop on a large
station. `[ev: code baja javax/baja/spy/SpyDir.java:36-38]`
`[ev: code baja com/tridium/sys/engine/EngineManager.java:580-625]` `[ev: corpus B1484 §1484.7]`

---

## 3 · Fault surfacing — `appFail` / `configFail` / `configFatal`

| Method | Auto-recovery | Use |
|---|---|---|
| `appFail(msg)` | Yes, when condition clears | Runtime error (poll timeout, decode failure) |
| `configFail(cause)` | Yes, on config change | Invalid or missing configuration |
| `configFatal(cause)` | **No** — stays faulted until reset/reconfigured | License missing, irrecoverable init |

```java-pseudo
try { readDevice(); statusOk(); }
catch (IOException e) { appFail("read timeout: " + device.getAddress()); }

// In started() for a license check:
if (!licensed) { configFatal("Unlicensed: " + toPathString()); return; }
```

[ev: code bacnetAws-rt `BBacnetAwsNetwork.java` `configFatal("Unlicensed: " + ...)`; code maxpro-rt `BMaxproCamera.java` `configFatal(cameraLimitFault)`]

**Lexiconize the fault cause:** the `configFail(cause)` / `appFail(msg)` text shows on the property sheet, so build
it from a lexicon key (`lex.getText("fault.readTimeout")`), not a hard-coded English literal. `[ev: corpus B1419 §1419.4 c]`
The `LexiconModule` idiom, MessageFormat quoting and `LocalizableRuntimeException`: `types/lexicon.md` § 3.

Pair `appFail`/`configFail` with `READONLY|TRANSIENT|SUMMARY` status and `faultCause` slots
so the wire-sheet color-codes the component's health and operators see a one-line reason:

```java-pseudo
@NiagaraProperty(name="status",     type="BStatus", defaultValue="BStatus.ok",
                 flags=Flags.READONLY|Flags.TRANSIENT|Flags.SUMMARY)
@NiagaraProperty(name="faultCause", type="String",  defaultValue="",
                 flags=Flags.READONLY|Flags.TRANSIENT|Flags.SUMMARY)
```

[ev: code tagdictionary-rt `BTagDictionary.java` `faultCause` String `flags = 67` = `READONLY|TRANSIENT|DEFAULT_ON_CLONE`; code devIpDriver-rt `BDdfUdpMulticastHelper.java` (`status` + `faultCause`, no flags)]; `SUMMARY` is a kit choice [INFER]

---

## 4 · Audit vs logger — decision table

| | Logger (`java.util.logging`) | Audit trail (`AuditHistory`) |
|---|---|---|
| Trigger | Internal / autonomous | User-initiated only |
| Delivery | Async, non-blocking | Synchronous |
| Storage | `BLogHistoryService` (ring buffer, BQL-queryable) | Append-only, attributed (user + before/after) |
| BQL alarm support | Yes — WARNING+ auto-appear | No |
| Framework handles it | No | **Yes** — slot writes via oBIX/Fox/Workbench are attributed automatically |

A custom servlet writing a slot out-of-band (not through a `@NiagaraAction`) must call
`Sys.getAuditor().audit(...)` explicitly. **Fire-and-forget: a failed audit must NOT fail
the write.**

```java-pseudo
Auditor a = Sys.getAuditor();
if (a != null)
    a.audit(new AuditEvent("setpointChanged", component.toPathString(),
                           "setpoint", oldVal, newVal, cx.getUser().toString()));
```

[ev: code exportTags-rt `BSupervisorJoinJob.java` `auditor.audit(new AuditEvent(...))`; code bacnet-rt `BVirtualPropertyWrite.java`; corpus B167/B30/B31]

---

## 5 · Exposing runtime state — summary

Prefer these surfaces in order:

1. **`READONLY|TRANSIENT` property slots** — wire-sheet visible, linkable, serialized as
   zero/false on restart. Use for cycle counters, error counts, last-poll timestamp.
   Example: the `logic` scaffold's `BMinimalPan` ships `lastCycleMs`, `maxCycleMs` and `cycleCount` as
   `READONLY|TRANSIENT` `long` slots the tick updates (the maximum through the pure helper `maxCycle`); copy that shape.
   The engine statistics of the whole station sit on a spy page only a super user reads `[ev: issue #1206]`; these
   slots are the module's own cost, readable without one. `BUILD-LOOP.md` § 6.d reads both before and after a lab
   install.
2. **`faultCause` string slot** — one-liner for the current fault; keep it actionable.
3. **Spy page** — live snapshot of internal structures too large or volatile for a slot.
4. **`INFO`+ log messages** — kept by `BLogHistoryService` (`minimumSeverity` default `info`, so INFO is kept
   too `[ev: code com/tridium/history/log/BLogHistoryService.java:78]`); a BQL alarm rule
   can pattern-match them [INFER — B33 §33.17.3 only shows LogHistory is BQL-queryable]. Use `WARNING` for any recoverable condition operators should know.
   [ev: corpus B33; code bacnetAws-rt `BBacnetAwsNetwork.java`]

---

## Lint worth adding

**`no-System.out`** — grep `System.out.print` in `*.java` under the module source tree:

```sh
find "$SRC" -name "*.java" | xargs grep -l "System\.out\.print" \
  && echo "HARD: System.out bypasses BLogHistoryService — use java.util.logging.Logger"
```

[ev: odd/tasks/kit-improvement-candidates-2026-09-19.md OBS-2]

---

---

## Credential header redaction in logging [ev: retro honeywell-wb-rt-wb-deltas Δ7]

Redact `Authorization`, `X-Api-Key`, and similar credential headers **at every log level, including `FINEST`**. Cloud/HTTP connectors that log the full `HttpURLConnection` request properties at FINEST leak Bearer tokens to the station log history, where they are visible to anyone with `BLogHistoryService` read access.

```java-pseudo
private static final Set<String> REDACT_HEADERS = new HashSet<>(Arrays.asList(
    "Authorization", "X-Api-Key", "X-Auth-Token"));

// Build a safe copy before logging
Map<String, List<String>> safe = new LinkedHashMap<>();
for (Map.Entry<String, List<String>> e : conn.getRequestProperties().entrySet()) {
    safe.put(e.getKey(),
             REDACT_HEADERS.contains(e.getKey())
                 ? Collections.singletonList("***")
                 : e.getValue());
}
if (LOG.isLoggable(Level.FINEST)) LOG.finest("request headers: " + safe);
```

Add this guard to any code that iterates HTTP headers or logs connection state — even at FINEST, because a support engineer enabling fine tracing must not accidentally capture credentials. See `types/security.md §3.3` for the full security context. `[ev: corpus B1082]`

## AtomicBoolean guard for UI-triggered async jobs — observability note [ev: retro honeywell-wb-rt-wb-deltas Δ6]

When a WB button or manager command launches a background job, use an `AtomicBoolean` to prevent duplicate submissions and log the guard firing at `WARNING` so duplicate triggers are visible in the log history:

```java-pseudo
if (!running.compareAndSet(false, true)) {
    LOG.warning("Job already running — ignoring duplicate trigger from user " +
                (cx != null ? cx.getUser() : "unknown"));
    return;
}
```

Log the guard trip at `WARNING` (not FINE): `BLogHistoryService` captures WARNING+ automatically, so a repeated trigger shows up in the station log without requiring fine tracing to be enabled. See `types/logic-authoring.md §AtomicBoolean single-run guard` for the full recipe. `[ev: corpus B1082]`

---

**See also:** `types/actions.md` (`Flags.NO_AUDIT` on internal callback actions),
`types/logic-authoring.md` (`BHistoryExt` point logging), `types/driver-authoring.md`
(`configFail`/`doPing`, poll health counters).
