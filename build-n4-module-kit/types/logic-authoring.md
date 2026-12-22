<!-- audience: framework-extension authoring — SPIs, point extensions, containers, queries, templates, jobs, watchdogs, action protection, minimal module -->
<!-- For rt control authoring (safety/timers, staging/interlocks, kitControl patterns): see `types/logic.md` -->
<!-- Split from types/logic.md at ## Author-side SPIs (line 91 in the pre-split file); content is verbatim — nothing rewritten or lost. -->
## Author-side SPIs

- **The N4 extension idiom (one shape for most SPIs):** to extend the framework, *subclass a framework base + register a `<type>`/agent in `module.xml` + hand back a self-describing SPI object* — there is NO central registry the author edits. Learn it once; B778 (service/ORD-scheme/subscription), B782 (query providers), and B785 (rdb dialect) are three instances. `[ev: corpus B778/B782/B785/B777]`
- **Custom SERVICE:** `extends BAbstractService`, override `getServiceTypes(){return new Type[]{TYPE};}` → registered by dropping it under `/Services` (auto at bootstrap); hook `serviceStarted()`; look up via `Sys.getService(Type)`. `[ev: corpus B778]` The full card (placement, lookup, callback order on start, drop, disable, removal and station stop, licence behaviour, tests): `types/service.md`.
- **New ORD SCHEME:** `extends BOrdScheme` (a `BSingleton`) + `@NiagaraType(ordScheme="<id>")` + `@NiagaraSingleton`; ctor `super("<id>")`; override `resolve()`; javac's `@NiagaraType` annotation processor, not Slot-o-Matic, writes `<type … ordScheme="<id>"/>` into `module-include.xml` (devguide `slot-o-matic.txt:193`); registry resolves via `BOrdScheme.lookup`; `resolve()` throws `UnresolvedException` for a missing or unreadable target (never returns null) and must tolerate unmounted or offline components. `[ev: corpus B778]` `[ev: retro n4-course-drivers-bql-ords-files Δ4]` `[ev: corpus B1237 §1237.3]`
- **Server-side SUBSCRIPTION:** subclass `javax.baja.sys.Subscriber`, override `event(BComponentEvent)`, call `subscribe(component, depth, cx)` and `unsubscribeAll()` on stop (the SERVER complement to the BOX client). A plain `Subscriber` defaults to the `PROPERTY_EVENTS` mask (a `TypeSubscriber` to `SELF_EVENTS`). For a timed read without teardown use a **lease**: `lease()`, `lease(depth)`, `lease(depth, millis)`; the default is 60 s per space (`BComponentSpace.getDefaultLeaseTime()` returns `60000L`; a Fox proxy space takes the server's value) and the first read after `lease()` is stale: `lease()` returns once the subscription is registered, and a proxy value arrives later, when the driver's asynchronous read (poll cycle or COV) calls `readOk()` — lease early, or wait for a `changed` event or a non-stale status before reading. `[ev: corpus B1420 §1420.6]` `[ev: retro course-coverage Δ5]` `[ev: corpus B778]` `[ev: corpus B1306 §1306.1 rows 1-2, 5]` `[ev: corpus B1418 §1418.4]` [ev: retro devguide415-nav-subscriptions-tags-ords Δ2]
- **Observed-side `subscribed()` / `unsubscribed()` — demand activation on the WATCHED component:** these callbacks fire ON a component when a remote client (Workbench, BOX browser) STARTS/STOPS watching it — distinct from `Subscriber.subscribe()` (which is the OBSERVER API: *I am watching*). Override to do demand-based resource acquisition/release (e.g., open a serial port only while someone is watching the status component). Caveat: fires only at the 0↔1 subscriber-count crossing, not on every client join/leave. **A watching client is only one of three causes:** a component is subscribed when it is permanently subscribed, when any `Subscriber` holds it, or when it has knobs (outgoing links) while running — `isPermanentlySubscribed() || getSubscribers().length > 0 || (getKnobs().length > 0 && isRunning())` (`BComponent.java:408-414`). A LINKED point is therefore subscribed for good, with no client, and keeps propagating even a stale value; demand activation keyed on "someone is looking" also fires for every linked component. Subscribing to proxy points adds poll load: each subscribed polled point joins the poll scheduler (a course student reported a station restart at about 5000 subscribed points; the cause is unconfirmed — a bounded driver worker queue throws `QueueFullException` to the caller that posts, it does not restart the station; open gap B1420-G2) — subscribe what you use, and size the poll buckets (`types/driver-authoring.md` § 4). `[ev: corpus B4 §4.3.1, B408 §408.4.2]` `[ev: corpus B1306 §1306.2 C2]` `[ev: corpus B1418 §1418.4]` `[ev: corpus B1420 §1420.7]` `[ev: retro course-coverage Δ1]` [ev: retro devguide415-nav-subscriptions-tags-ords Δ2]
- **BOX→SubscribeCallbacks→subscribed() causal chain:** browser/Workbench BOX `sub` op → `ProxyBroker.subscribeOp` → space subscriber-count 0→1 → `SubscribeCallbacks.subscribe()` fires → `component.subscribed()` fires. This is WHY `subscribed()` and `SubscribeCallbacks` fire when a remote client starts a live subscription; a local `Subscriber`, or an outgoing link while running, subscribes the component the same way (`BComponent.java:408-414`). A `BComponent` author who overrides `subscribed()` is therefore reacting to a Workbench panel or browser SPA opening a live view on that component, or to a local subscriber or link. `[ev: corpus B408 §408.4.2, B512 §512.3–512.4]`
- **TYPE-LEVEL SUBSCRIPTION (`TypeSubscriber`) — watch every instance of a type across the space:** to receive events for EVERY mounted instance of a `BComponent` subtype T (vs instance-depth `Subscriber` which watches one component tree): (1) subclass `TypeSubscriber`; the protected constructor takes a `BComponentSpace` — call `super(space)` (the base class stores it, `TypeSubscriber.java:22-25`); (2) override `abstract void event(BComponentEvent)` to handle each event; (3) in `started()`, call `subscribe(new Type[]{T.TYPE}, cx)` — the framework validates `t.is(BComponent.TYPE)` (throws on a non-component type) and calls `space.subscribe(t, this)`; (4) call `unsubscribeAll()` in `stopped()`. `[ev: corpus B867 §867.2-3]`
- **`TypeSubscriber` supertype-walk gotcha — subscribing to a BASE type catches ALL subtypes across the space:** `BComponentSpace.event()` recurses up `getSuperType()` — a `TypeSubscriber` on a BASE type (e.g., `BNumericPoint.TYPE`) catches ALL subtype instances' events across the ENTIRE space; subscribing to `BComponent.TYPE` = "watch everything" for the masked event-ids. Rule: be specific about the Type; profile event volume before subscribing to ANY framework base type; a too-broad base type causes a silent event flood with no compile-time warning. `[ev: corpus B867 §867.3]`
- **`TypeSubscriber` event-mask gotcha — default `SELF_EVENTS` covers lifecycle ONLY, not value changes:** `BComponentEventMask.SELF_EVENTS` (= 1 701 888) covers component lifecycle event ids 11–16, 19 and 20 (`parented`, `started`, `stopped`, …; 17 and 18 are `RELATION_KNOB_ADDED/REMOVED` and are left out, `BComponentEventMask.java:319-327`, `[ev: corpus B1306 §1306.2 C4]`). It does **NOT** include `PROPERTY_CHANGED` (id = 0) or the `PROPERTY_EVENTS` set (mask 395 263). A default-mask `TypeSubscriber` receives **no** value-change callbacks. To receive value-change notifications, call `setMask(BComponentEventMask.PROPERTY_EVENTS)` (or compose masks with bitwise OR) before subscribing. Using the default mask while expecting value changes is a **silent miss**: compiles, passes the verify gate, never fires. `[ev: corpus B867 §867.4, B900 §900.1]`
### Subscribe / unsubscribe symmetry rule `[ev: retro module-hardening-failure-modes-deltas Δ3]`

Every `subscribe()` call in `started()` MUST have a matching `unsubscribe()` (or `unsubscribeAll()`) in `stopped()`. Omitting the teardown has three compounding effects:

1. **Memory leak** — `subscribe()` holds a **bidirectional reference** between the observer and the watched component; neither can be GC'd while the reference exists.
2. **Handler fires after removal** — the subscriber continues receiving events even after the component is removed from the station tree.
3. **Duplicate subscriptions on re-enable** — each `started()` adds another subscription; `enable → disable → enable` stacks duplicate subscriptions with no error.

**Preferred alternatives:**
- Use `lease()` for a transient one-time read (self-manages its subscription; no teardown needed). The Java lease
  lasts 60 000 ms unless `lease(depth, millis)` says otherwise; the sweeper runs every 5 s. `types/queries.md` § 7.
- Prefer `BLink` for value propagation across slots (self-manages its subscription; correct by design).
- Use `TypeSubscriber.subscribe(...)` / `unsubscribeAll()` (see §Author-side SPIs) when watching all instances of a type.

**Lint:** `toolbelt/lint-subscribe-without-unsubscribe.sh` WARNs a `.subscribe(` call in a file with no `unsubscribe` / `unsubscribeAll` anywhere in it (a per-file check, not a `started()`/`stopped()` pairing). `report-module.sh` runs it on each `-rt` part as WARN rows only (`--strict` makes the lint itself exit 1); `verify-module.sh` does not run it.

[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/remoteProgramming.txt:86,92`: a component stays subscribed
while "There are one or more active Subscribers"; `Subscriber` keeps the list of components and `unsubscribeAll()`
cleans it up.

**Size:** a subscribed proxy costs more than a loaded one. Unsubscribe when done.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/remoteProgramming.txt:72` `[ev: issue #1207]`
Each BOX session has its own subscribers. The kit recommends a constant or checked limit for `subscribe(` in a loop.
`toolbelt/lint-subscribe-in-loop.sh` WARNs if it sees no bound. Note other bounds with `// subscribe-bound: <reason>`.
`report-module.sh` runs it on each artifact's `src/`. `[ev: corpus B1474 §1474.7 K10]` `[ev: corpus B1271 §1271.3.3]`

**Template — subscribe what is visible:** `templates/subscriber/` (README, a component and a pure test) is the shape to
copy when a view shows rows of components. `show(rows, cx)` subscribes the rows that are new, at depth 0, in one batch
call, and unsubscribes the rows that left; `hide(cx)` and `stopped()` release all of it before `super.stopped()`. A
bounded `VisibleSet` holds the rows and counts what its limit cut, so a long view never becomes a subscription on a
whole tree: do not subscribe a parent at a depth to reach its points. A value that only has to reach a slot needs a
`BLink`, not this. `[ev: issue #1559]` `[ev: code javax/baja/sys/Subscriber.java:215-220]`

**What a subscription costs, and how to find a leak or a flood** `[ev: corpus B1306 §1306.1 row 6, row 12]`
`[ev: issue #1559]`: a proxy component is Unloaded, Loaded or Subscribed, and Subscribed is "an expensive state compared
to just being loaded", so unsubscribe when the work is done. Diagnose in this order, before reading code:

1. **The component's spy page** lists why it is subscribed: its knobs (links) and its registered `Subscriber`s. A
   right-click on a proxy in Workbench takes a local lease, which changes what you measure; bookmark the spy page
   instead of right-clicking.
2. **The `LeaseManager` spy page** lists the leases outstanding in the VM: a lease you did not expect is a
   `lease()` call somewhere that nobody repeats or lets run out (a lease is "typically for one minute").
3. **The `fox.broker` log** (turn it on in the Log Setup spy page, `types/diagnostics.md` § 2) writes the network
   calls of a Fox session: loads, `sub`, `unsub` and `syncToMaster`. Turn it on, repeat the action, count the calls;
   many small calls instead of one batch is "the most common performance problem".
4. **A `Subscriber` your module forgot to release** shows in item 1 as a registered Subscriber on a component nobody
   should be watching; the fix is the symmetry rule above (`unsubscribeAll()` in `stopped()`).

The number of subscribed points at which a station slows down is not in the devguide or the corpus (a course student
saw a restart near 5000 and the cause is unconfirmed), and the cost per connected client is open: both need a lab run.
`[ev: corpus B1420 §1420.7]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/remoteProgramming.txt:72` (Subscribed is the expensive state;
unsubscribe when finished), `:76` (keeping components synchronized "is usually computationally expensive"), `:82-90`
(the three causes of Subscribed, the first being a running component with an active link), `:96` (the lease),
`:102` (network calls are "extremely expensive"), `:128-132` (spy pages, LeaseManager, `fox.broker`).

- **`BEventService` routing — routing IS the Baja link graph, no imperative registry:** `BEventSource.routeTo(name, routable)` = `add(name, consumer)` + `linkTo(source.event → consumer.process)`. `BEventFilter` chains (consumer = process action, producer = event topic). `BEventRecipient` is terminal async delivery via `ThreadPoolWorker`. The event envelope is a uniform `BEvent` (uuid / timestamp / source ORD / open value). Cross-station delivery uses `BStationRecipient` (Fox `EventChannel`). `BComponentEventSource` wraps a `Subscriber.event(BComponentEvent)` into a `BEvent`; `BComponentTypeEventSource` uses `TypeSubscriber` internally — the event module is an OVERLAY on the B867 subscription primitives. **License required:** `tridium:eventService`. `[ev: corpus B873 §873.1-4]`
- **EXCEPTION — analytics nodes register by TYPE, not by an agent:** a custom analytics node is a `@NiagaraType` subclass of `javax.bajax.analytics.algorithm.BOutputBlock` (implement `getValue`/`getTrend`, or `BFunctionBlock.apply` for single-input); inputs are `BBlockPin` `@NiagaraProperty` wired by `BLink` DAG edges; registered by a plain `module.xml <type>` with NO `@AgentOn`; external feed = the duck-typed `AnalyticDataSource.Provider`. `[ev: corpus B773]`
  **Documented scope** `[ev: retro devguide415-r2-security-tags-analytics Δ9]`: the 4.15.6.20 developer guide covers only
  data-processing blocks (extend `BAlgorithmBlock` or `BOutputBlock`, pins are `BBlockPin`;
  `DeveloperAnalytics/buildingAlgorithmBlocks.txt:8,22,28-30` "Developer guide on how to develop algorithmic blocks."). `AnalyticDataSource.Provider` lives in the internal
  `com.tridiumx.analytics.data` package (analytics-rt 4.15.6.20 jar listing) and is undocumented: a design that
  depends on it is [INFER] and needs a version pin. Consume results through an analytic proxy ext on a point or the
  ORD schemes (§ ORD scheme typology), not by reaching into the framework. **Licence:** every point the framework
  uses carries the `a:a` tag and counts against the licence; when the count exceeds it the framework stops, so turn
  `AutoTagAnalyticPoint` off after commissioning (`AnalyticsGuide/AboutLicensing-2CF33B35.txt:7-11` "For a point to be used by the",
  `ConfiguringTheServiceForLicensing-2D096CAA.txt:17`). An alert raises no alarm unless its `Alarm` property is set
  (default false, `AnalyticsGuide/CreatingAnAlert-4506D8F3.txt:42` "Alarm controls alarm generation. The default is false"). Corpus B1338.

### Nav-tree ordering and visibility `[ev: corpus B757 §757.3–757.4]`

Two independent levers control whether a slot appears in the nav sidebar:

- **`isNavChild()→false`** hides the component from the nav sidebar ONLY. The slot still exists, is wireable, and is visible everywhere else (property sheet, wireboard). Override this when a child should not clutter the nav tree but must remain accessible for configuration. Contrast with `Flags.HIDDEN`, which removes the slot from ALL UI (nav, property sheet, wireboard) — use `HIDDEN` only for truly internal machinery.
- **Nav order = slot declaration order:** the nav tree lists `getNavChildren()` in the same order as slots are declared with `@NiagaraProperty`. Reorder the field declarations to reorder the nav sidebar entries. There is no separate nav-order property.
- **Virtual nav node recipe:** to expose a nav node that has no backing `@NiagaraProperty` slot (e.g. a synthetic grouping folder), implement `BINavNode` manually — override `getNavChildren()`, `getNavOrd()` (must return a stable `BOrd`), and `getNavIcon()`. Return the synthetic instance from the parent's `getNavChildren()` alongside its real child components. Canonical example: `BModulePaletteNode`. `getNavOrd()` must be stable across renames and restarts; a `BOrd` based on a constant string or handle is preferred over a computed slot path. For a container of virtual nodes extend `BNavContainer`/`BNavFolder` (`addNavChild`, `removeNavChild`, `reorderNavChildren`) instead of hand-writing the list.
- **`getNavChildren()` ignores permissions** (its javadoc, `BINavNode.java:96-98`): a servlet or `-ux` walk that returns nav children to a user filters them with `BNavContainer.filter(nodes, cx)` (`BNavContainer.java:364`). Logic walks do not use the nav tree at all: `getChildren(Class)`, `getChildComponents()` or `getProperties()` + `SlotCursor.next(Class)` (`BComponent.java:1526,1552`). All [CERT] niagara-help 4.15.6.20 source, corpus B1307 §1307.1 rows 1-4, 7. `[ev: retro devguide415-nav-subscriptions-tags-ords Δ6]`

## Link lifecycle callbacks `[ev: corpus B958 §958.1–958.2]`

The full `doCheckLink` / `added` / `removed` / INDIRECT-link recipe lives in `types/logic.md
§Linking across custom modules → Link lifecycle — gating and reacting`.  That section is the
canonical reference (with code examples) and is not duplicated here.

**Summary of the three hooks:**

- `doCheckLink(source, sourceSlot, targetSlot, cx)` — return `LinkCheck.makeInvalid("reason")` to
  reject a proposed link before it is created; `LinkCheck.makeValid()` to accept.
- `added(Property, Context)` — fires when a link is added to the component (guard: `bValue instanceof
  BLink && isRunning()`).
- `removed(Property, BValue, Context)` — fires when a link is removed; use symmetrically to tear down
  any state `added()` set up.

**INDIRECT-link rule (see `logic.md` for the full code snippet):** a back-link created inside
`added()` MUST be an indirect (ORD-based) link — `new BLink(sessionOrd, srcSlot, mySlot, true)`, where the
`BOrd` constructor makes the link indirect and `true` is the `enabled` flag (`BLink.java:267-276`) —
so a station restart that starts the target before the source does not leave the link dangling.
`[ev: corpus B958 §958.2]`

**Link `enabled` semantics:** disabling a link does not release its target; re-enabling it propagates the source
value at once. Any set of a running link's property re-activates it (`ComplexSlotMap.java:815-818`), and activation
propagates a property-to-property link once with no `enabled` check (`BLink.java:208-209`); only later changes skip a
disabled link (`SlotKnobs.java:41`). So the disable itself writes the source value one last time. A module that
switches a schedule or any other driver off by disabling a link must write the target slot null AFTER the disable, or
the target keeps the source's last value (`types/dashboard.md` § Write path). `[ev: issue #920]` (retro R11 ΔB5)

→ See `types/moduleTest.md` for the station-test recipe that covers `doCheckLink` and `added`/`removed`
  (the only tier that can exercise these hooks in WSL-equivalent isolation with a real NRE).

## Inter-module communication `[ev: corpus B802]`
- **Within a station, runtime comms is module-AGNOSTIC:** `BLink`, service discovery (`Sys.getService(Type)`), and `Subscriber` NEVER check the source module — a cross-module link / lookup / subscription is identical to a same-module one. The only real boundaries are (a) the COMPILE-TIME `<dependency>` on the other module's `Type`, and (b) the `fox:` ORD hop to a SEPARATE station (a real JVM boundary). Extends B778 (same-space services + `Subscriber.event`) with the cross-module + distributed picture. `[ev: corpus B802]`

## ORD resolution — calling BOrd from rt/ux code `[ev: corpus B5 §5.1.4–5.1.5]`

### Call-site recipe

```java-pseudo
BOrd ord = BOrd.make(BOrd.make("station:|slot:/MyComp"), "slot:mySlot");  // compose, never concatenate
OrdTarget target = ord.resolve(base, cx);         // narrowest base you have + the caller's Context
if (!target.canRead()) throw new PermissionException("…");  // when the caller's permissions matter
BObject result = target.get();
```

- `BOrd.make(string)` only wraps the string (`"null"` → `BOrd.NULL`); a malformed ORD fails at `resolve`, and
  `parse()` is not cached, so keeping a `BOrd` in a field does not save parsing. [CERT] `javax/baja/naming/BOrd.java:32-34`
  (baja vineflower) `[ev: corpus B1308 §1308.2 C1]`
- `resolve(base, cx)` runs: parse → normalize → iterate query chain → `OrdTarget`; `get()` then yields the `BObject`.
  The one-argument `get(base)`/`resolve(base)` and the no-argument forms pass a **null Context** (`BOrd.java:90-107`):
  no user, no permission filter. Always pass the caller's Context, and pick the form by what the ORD yields:
  a single target (a `slot:`/`h:` component ORD) → `resolve(base, cx)`, then `canRead()` on the `OrdTarget`
  before using it when the caller's permissions matter (the recipe above); a `bql:` query → `get(base, cx)`,
  where the Context filters the rows and there is no single target to check (§ BQL from code).
  `toolbelt/lint-null-context-write.sh` checks the Context argument, not the form. Resolve against the
  narrowest base you hold (the component, not the station root). `[ev: retro n4-course-drivers-bql-ords-files Δ4]` `[ev: corpus B1237 §1237.3]`
- A target resolved with a null Context answers `canRead()`/`canWrite()`/`canInvoke()` with true (no user →
  `BPermissions.all`; no security target → true): the check above only bites with the caller's Context.
  Code and the custom-scheme contract: `types/security.md` § 4.4. `[ev: retro devguide415-r2-runtime-contracts-formats Δ2]`
- Store a portable ORD with `relativizeToSession()` (`station:|slot:…`), not the absolute host form.
  `[ev: retro devguide415-nav-subscriptions-tags-ords Δ7]`
- **Absolute ORD** (host-anchored, starts with a host-type scheme): `base` may be `null`.
- **Relative ORD**: requires a non-null `base` component; resolution starts from the base context.
- **Normalization rule:** when a host-query fragment is encountered mid-chain, all prior fragments are trimmed — `slot:/a|ip:host|slot:/b` resolves as `ip:host|slot:/b` (the `ip:` fragment resets the root). Build cross-station ORDs from the host query outward. `[ev: corpus B5 §5.1.5]`

### Error types

| Exception | Meaning in practice |
|---|---|
| `UnresolvedException` | Target not reachable (access denied or node not found) |
| `UnknownSchemeException` | Scheme module not loaded in the JVM |
| `InvalidOrdBaseException` | Wrong or missing base for a relative ORD |
| `SyntaxException` | Malformed ORD string |
| `NullOrdException` | Empty (null) ORD supplied |

### ORD scheme typology `[ev: corpus B5 §5.1.1; B38 §38.1]`

29 registered schemes (B5 §5.1.1, which also names path, transform and test kinds; this table folds the path
schemes into space and query):

| Type | Description | Key examples |
|---|---|---|
| **host** | Identifies a network node (absolute; no base needed) | `local:`, `ip:host` |
| **session** | Identifies a connected session | `fox:` (after host), `station:` |
| **space** | Navigates within a space (component tree, file system, JAR) | `slot:/path`, `h:N`, `module://mod/path` |
| **lookup** | Resolves a named service or type instance | `service:baja:AlarmManager`, `type:baja:Component` |
| **query** | Runs a search or query | `bql:`, `neql:`, `hierarchy:`, `nav:` |

Custom schemes register via `@NiagaraType(ordScheme="id")` — see §Author-side SPIs for the authoring recipe.

**Analytics schemes** `[ev: retro devguide415-r2-security-tags-analytics Δ9]`: `analyticValue:` and `analyticRollup:` give a
`BStatusValue`, `analyticTrend:` and `alerts:` a `BITable` (4.15.6.20 `DeveloperAnalytics/ordSchemes.txt:14-36` "Value requests (analyticValue:)").
There is no `analytic:` scheme: `BAnalyticOrdScheme` is registered without an `ordScheme` id (analytics-rt
`organized/analytics/analytics-rt/extracted/META-INF/module.xml:106`, the 4.14.0.162 copy; no 4.15.6.20 jar on this host). Analytic values cannot be subscribed like points; the bindings poll them
(`ordSchemes.txt:24`), so do not hang a fast control loop on one. No kit lint flags `analytic:` yet: owed G82
`analytic-ord-scheme` (`ledger.d/2026-10-23-r8-u8-sec-tags-analytics.md`).
`[deferred: retro devguide415-r2-security-tags-analytics Δ9]`

### `service:` lookup scheme `[ev: corpus B5 §5.1.1; B38 §38.1]`

`service:baja:AlarmManager` resolves the running service instance by type. Use this as a **configurable ORD pointer** stored in a `@NiagaraProperty` instead of a hardcoded `Sys.getService(Type)` call:

```java-pseudo
// property: BOrd serviceRef = "service:mymod:FooService"
// at resolve time (null base OK — service: is a lookup scheme, hence absolute):
BObject svc = serviceRef.resolve(null, cx).get();
```

Warning: resolves the **first-registered** instance — same semantics as `Sys.getService`. Avoid if multiple instances may be registered and you need a specific one.

To find the instances of a service type (to count them, or to add one only when none exists), do not use
`Sys.getServices(type)`: an instance placed outside the service container is not registered and is not returned.
Walk the component tree or run a BQL query instead (`types/service.md` § 3). `[ev: retro wymx-planta3-module Δ7]`

### `h:` handle scheme — BOG-document-local links `[ev: corpus B5 §5.2.4]`

- A handle (`h:N`) is **unique within one component space, not globally** (devguide `naming.txt:100`) — the same `h:5` in two BOG files or two stations refers to two distinct entities. `[ev: corpus B1308 §1308.2 C2]`
- `BOrd` properties that link to another component in the same BOG file serialize as `v="h:N"`.
- `h:` ORDs are **path-independent**: rename or move the target component within the document without breaking the reference — contrasts with `slot:` which breaks on rename.
- Use `h:` for palette template intra-document links; use `slot:` for human-readable cross-document references.

### Cross-station ORD pipe composition `[ev: corpus B5 §5.1.1, §5.1.5]`

Chain fragments left-to-right with `|`:

```
ip:192.168.1.10|fox:|station:|slot:/MyComp/mySlot
```

- `ip:host` — establishes the TCP connection (host scheme; resets the chain root)
- `fox:` — opens the N4 tunneled Fox session (the real JVM boundary)
- `station:` — enters the remote station component space
- `slot:/path` — navigates the remote component tree

Compose programmatically with string concatenation or `BOrd.make(base, suffix)`. Because the normalization rule trims prior fragments when `ip:` appears, always build cross-station ORDs from the host query outward; do not prepend a `slot:` path before `ip:`. This extends the `fox:` boundary concept from §Inter-module communication with the full fragment pipe form.

### `nav:` ORD scheme — nav tree walk `[ev: corpus B35 §35.5.2]`

`BNavScheme` (4.13+) resolves against a **nav-node base** and rejects a leading `/`: write `root:|nav:Station/Floor1/Zone`,
never a bare `nav:` path. [CERT] `javax/baja/nav/BNavScheme.java:80-124` (corpus B1307 §1307.2 C3)
`[ev: retro devguide415-nav-subscriptions-tags-ords Δ6]` It walks `getNavChild()` segment-by-segment:

- Each path segment calls `getNavChild(name)` on the current node until the leaf is reached.
- Permission enforcement is **inline**: a node without operator read raises `PermissionException` (a missing node raises `UnresolvedException`, `BNavScheme.java:114-133`) — the UI silently fails to expand that branch with **no error shown to the user**.
- A `nav:` ORD in a PX graphics binding targets a nav-file node, not a station component directly; the nav node's `getNavOrd()` provides the onward ORD to the actual component.

### `hierarchy:` ORD — stable cross-tree references `[ev: corpus B587 §587.1]`

`BHierarchyScheme extends BSpaceScheme` (`ordScheme="hierarchy"`); body parses as `HierarchyQuery extends SlotPath`.

- **`hierarchy:` ORDs resolve only in a client** (Workbench, browser): "the resulting hierarchies only exist in the client environment" (devguide `hierarchy.txt:63-66`). Station code calls `BHierarchyService.resolveHierarchyLevelElem(new HierarchyQuery("/<hierarchy>"))`, which throws unless it runs in the station (`BHierarchyService.java:404-406`, hierarchy-rt vineflower), and caches the result. `[ev: retro devguide415-nav-subscriptions-tags-ords Δ10]` `[ev: corpus B1311 §1311.2 C3]`
- In a client, a `hierarchy:` ORD **survives component-tree reorganisation** — it resolves through tags/relations to the real component, not through slot paths.
- The last path segment encoded as `station$3a$7c` (URL-escaped `station:|`) is the **ENTITY seam**: it dereferences to the real station component with an inline permission check.
- Choose `hierarchy:` when the reference must be stable across renames and tree moves; choose `slot:` when you control the component path and human readability of the ORD matters more than stability.

## Authoring a point extension

- **Extend `javax.baja.control.BPointExtension`** (there is NO `BAbstractPointExt`, no `onExtended`/`onRetracted`); implement the sole abstract `onExecute(BStatusValue out, Context cx)` — mutate `out` (control), or leave it (notification-only). Override `requiresPointSubscription()`→true only to see every change; reach the point via `final getParentPoint()`; restrict hosting with `isParentLegal`/`isSiblingLegal`; execution is slot-declaration order, proxyExt always first. `[ev: corpus B772]`

## Child-tree containers — pick by cardinality

- **Frozen `@NiagaraProperty`** (BComponent-typed) for fixed/known children; **runtime `add(name, BValue)` + `reorder(Property[])`** for data-driven children; **a typed `BFolder` subclass** for a homogeneous growable collection. There is NO `BComponentList`. Enforce a typed tree by overriding `isChildLegal`/`isParentLegal` (both default `true`) with `instanceof` vetoes. `[ev: corpus B779]`

## Grouping and relating declaration surfaces (three postures)

- **Categories:** author NOTHING — every `BComponent` is `BICategorizable`; categories are operator-runtime via `BCategoryService`. Emit NO category scaffold. `[ev: corpus B781]`
- **Relations:** never subclass `BRelation` (a concrete carrier); define a relation type by registering a `RelationInfo`/`BCustomRelation` in a tag dictionary. Full `BCustomRelation` recipe — declare a `BCustomRelation extends BRelationInfo` with source scope (`entity` or `station`), target `BTypeSpec`, and inbound/outbound relation-id facet maps; override `addRelations(Entity entity, Collection<Relation> relations)` and add one `BasicRelation` per target. It gets no Context, so walk the tree from the entity, the way Tridium's own relation infos do, rather than run a station-wide query per entity:

  ```java-pseudo
  public void addRelations(Entity entity, Collection<Relation> relations) {
      if (!(entity instanceof BMyEquip)) return;
      for (BMyPoint p : ((BComponent) entity).getChildren(BMyPoint.class))
          relations.add(new BasicRelation(getRelationId(), p, /*inbound=*/false));
  }
  ```

  [CERT] `com/tridium/tagdictionary/relation/BChildPointRelation.java:42-54` (tagdictionary-rt vineflower). Check every
  snippet against the real overloads and callback signatures: the previous one called a non-existent `BOrd.get(cx)`.
  `[ev: retro r8-t9g-nav Δ1]`

  Consume with `entity.relations().get(Id, dir)` / `getAll(Id, dir)` — each `Relation`'s endpoint is the far component. Register it through the dictionary's slots, not its constructor: define it in `relationDefinitions` (`BRelationInfoList`) and attach it to a `BTagRule`'s `relationList`, the same no-override recipe as the tags (`types/logic.md` § Ship a tag dictionary). [CERT] `tagdictionary-rt/decompiled/javax/baja/tagdictionary/BTagDictionary.java:116`, `BTagRule.java:74`. `[ev: corpus B758 §758.2]` `[ev: corpus B1311 §1311.2 C1]`
- **Relation IDs come from a tag dictionary; the System DB is a station-home store:** the Relation Manager (web editor) accepts only a relation ID defined in an installed tag dictionary the user can read — an invented ID fails validation, so define a custom relation in a dictionary first. The SystemDb service (palettes `systemDb` / `niagaraSystemIndex`, a Supervisor) keeps an embedded OrientDB under `<station home>/orientSystemDb`, which station backups exclude. `[ev: corpus B1420 §1420.9]` `[ev: corpus B1419 §1419.2 d-e]` `[ev: retro course-coverage Δ7]`
- **Hierarchy:** compose a `BHierarchy` root + ordered `BLevelDef` children (`BQueryLevelDef`/`BRelationLevelDef` entity levels, `BGroupLevelDef`/`BListLevelDef` grouping) under `BHierarchyService`; subclass `BLevelDef`+`getElements` only for a bespoke level. `[ev: corpus B781]`
- **A hierarchy cache is a snapshot you build yourself:** one action per hierarchy definition. An edit to the definition
  or to permissions does not reach it until it is built again, so a user keeps seeing what was taken away. It costs
  station heap and is not saved; Cache On Station Started rebuilds it at start. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/Hierarchies/CachingHierarchies-174DDD3A.txt:9,11,22`.

## Query/search/index surface

- Declare a typed `BQuery`/NEQL payload + plug the matching `BIAgent` provider (`BQueryEngine` execute / `BColumnsProvider` table columns / `BISearchProvider` station search [`@AgentOn` scope×scheme] / `BSystemIndexer`+`BIIndexQueryProvider` station index [scope = a `BOrdList` of NEQL queries]) → read the resulting `BITable` cursor. `[ev: corpus B782]`

## BQL from code — consumer cursor pattern `[ev: corpus B758 §758.4]` `[ev: corpus B1237 §1237.7]`

The CONSUMER side of BQL — used by a dashboard servlet or service method that runs a query from code:

```java-pseudo
BITable<?> t = (BITable<?>) BOrd.make("station:|slot:/|bql:select * from <module:Type> where …")
    .get(Sys.getStation(), cx);                 // the CALLER's Context: a Context-less get() makes BQL ignore the user's read permissions (corpus B1237 §1237.7)
try (TableCursor<?> c = t.cursor()) {           // TableCursor is AutoCloseable
  while (c.next()) {
    BObject cell = (BObject) c.cell(t.getColumns().get(columnIndex));  // cell(Column), no int overload
    // … process cell; history/alarm record kept past next(): record.newCopy()
  }
}
```

- **The Context is the access control.** Workbench hides unreadable components from a query; code does so only
  when it passes the user's Context. `get(base)`, `get()` and a `null` Context run with no user (`BOrd.java:90-107`),
  so a servlet that omits it leaks every component and counts differ from Workbench. `toolbelt/lint-null-context-write.sh`
  WARNs on a `bql:` ORD resolved that way. `[ev: retro n4-course-drivers-bql-ords-files Δ1]`
- `from <module:Type>` finds every mounted instance of `module:Type` in the station space.
- Case rules (`LIKE` and slot names are case-sensitive, keywords are not; NEQL `(?i)` for a case-insensitive match): `types/dashboard.md` § BQL case rules `[ev: corpus B1418 §1418.3]`.
- **Close with try-with-resources** (an unclosed cursor "may result in a resource leak and degraded system
  performance", devguide `collections.txt:101`). The cursor is iterable
  (`for`, `stream()`); `Tables.slurp(t)` gives a `BIRandomAccessTable` when random access is needed
  (`javax/baja/collection/Tables.java:51`, docSource). N4 has no `BICollection`/`BIList`.
  `[ev: retro devguide415-runtime-api-corrections Δ9]` `[ev: corpus B1310 §1310.2 rows 10-11]`
- **A single value:** append `|cell:0,0` to the ORD instead of iterating.
- **Cursor records are reused:** call `newCopy()` on a history/alarm record you keep past the next `next()`.
- **BQL never subscribes.** A proxy point's value is only as fresh as its last subscription: `BComponent.lease(points, 0)`
  for a one-off fresh snapshot, `Subscriber` + `subscribe(points, 0, cx)` and `unsubscribeAll()` when done for a
  stream. The Java lease is 60 000 ms by default (`BComponent.java:281-283`, `BComponentSpace.java:121-123`, baja
  vineflower 4.14.0.162). Do not read a leased proxy point in the callback that leased it: `lease` subscribes on your
  thread, but the driver reads asynchronously and answers with `readOk()`, so read it on a later tick or from the
  `Subscriber` event. `[CERT]` `com/tridium/sys/engine/LeaseManager.java:32-34`; `[CERT-doc]` docSource driver-rt
  `javax/baja/driver/point/BProxyExt.java:851-859`. `[ev: corpus B1420 §1420.6]`
- **Cost, history and alarm reads, paging:** `types/queries.md` (what each query scans, `top`/window bounds, the
  history and alarm recipes, the snippet bank).
- **Remote stations:** `ip:…|foxs:|…|bql:…` works in Workbench (it prompts) but not through `BOrd.get` in code;
  open a `BFoxProxySession.make(host, port, useFoxs, credentials)` (`javax/baja/fox/BFoxProxySession.java:28-36`,
  fox-rt vineflower) and resolve against it. The code that calls `make` owns the session: `connect()` before
  resolving and `disconnect()` in a `finally` when done (`BFoxProxySession.java:101-105` also declares `close()`;
  which of the two frees the session for good is not traced). The course instructor adds that the session can reuse a NiagaraNetwork
  station's stored credentials, machine-to-machine only — a spoken claim, not traced in code [CERT-a] (corpus B1418 §1418.4);
  such claims stay marked until a code or doc read backs them. `[ev: retro r8-t9g-nav Δ2]`
- oBIX exposes the same query as `/obix/bql/<url-encoded-query>`.
- **Contrast with the PROVIDER surface** (`§Query/search/index surface` above): implementing `BQueryEngine` / `BColumnsProvider` is the server side that declares what a query can return; the cursor pattern here is the CALLER side that drives a query from Java code (a servlet, a `serviceStarted()` scan, a background job). Both sides are needed to build a full query-driven feature.

## File export — history to CSV `[ev: corpus B1254 §1254.5]`

A third-party module writes only under Station Home, `file:^…` = `stations/<name>/shared/`; the rest of the station
folder is Protected Station Home, framework-only (devguide `directoryRestructure.txt:103,109`). A history goes to
CSV without an exporter class (course certification exam `BHistoryExportService.doExport`, run live):

```java
// pseudo: a sketch (the slots, cx and StationFiles are the caller's); the compiled copy is templates/service-job
BOrd target = getOutputFile();                                  // e.g. BOrd.make("file:^export/history.csv")
if (target.isNull()) throw new IllegalArgumentException("output file not set");
BOrd src = BOrd.make("history:" + getHistoryId().encodeToString() + "|bql:select *");
BITable<BHistoryRecord> table = (BITable<BHistoryRecord>) src.get(this, cx);   // caller's Context
// Power-safe write: the rows go to <name>.tmp, which is synced and only then swapped over <name>
BIFile tmp = BajaFileUtil.createFileToOverwrite(BOrd.make(target.toString() + ".tmp"), cx);   // own temp: re-runnable
try (OutputStream os = tmp.getOutputStream();
     Writer w = new BufferedWriter(new OutputStreamWriter(os, StandardCharsets.UTF_8));
     TableCursor<BHistoryRecord> c = table.cursor()) {
  while (c.next()) {
    BHistoryRecord r = c.get();
    w.write(r.getTimestamp() + "," + r.get("operation") + "\n");   // audit history: columns by name
  }
  w.flush();
  if (os instanceof FileOutputStream) ((FileOutputStream) os).getFD().sync();   // bytes on storage before any rename
}
String tmpPath = tmp.getFilePath().toString();
String dest = tmpPath.substring(0, tmpPath.length() - ".tmp".length());
replace(tmpPath, dest, dest + ".bak", new StationFiles(tmp.getFileSpace(), cx));   // Windows-safe, below
```

- **Never write the export in place:** a power cut, a cancel or a full disk in the middle of
  `createFileToOverwrite(target)` leaves a truncated `target` and no copy of the last good export
  (`lint-power-safe-write.sh` WARNs it, `types/logic.md` § Restart & persistence, "Atomic file replace"). Write
  `<name>.tmp`, flush and sync it, then replace `<name>` by the Windows-safe protocol of that bullet: clear a stale
  `.bak`, move `<name>` to `.bak`, move `.tmp` to `<name>`, delete `.bak` last; on a failed move put `.bak` back and
  keep `.tmp`. `BFileSpace.move` refuses an existing destination on Windows, so never "delete `<name>`, then move".
- **The working copy is `templates/service-job`** (`ModuleA-rt/src/com/example/ModuleA/BModuleAExportJob.java` and
  `…/model/ModuleAExport.java`): `BModuleAExportJob.run` writes the temp file through a buffered
  writer and syncs it; `ModuleAExport.replace(tmp, dest, bak, FileOps)` is the pure protocol (no Baja class) and
  `BModuleAExportJob.StationFiles` backs `FileOps` with the station's `BFileSpace`, every call carrying the
  submitter's Context. `ModuleAExportTest` runs the protocol against a fake with Windows rename semantics, so a
  failed move is proved to restore the old export and keep the temp file.
- **`createFileToOverwrite`, not `createFile`:** `createFile` throws `FileAlreadyExistsException` when the file
  exists, so the second run fails; both throw `IllegalArgumentException("Filename required")` for a null or empty
  ORD (`baja/…/javax/baja/file/BajaFileUtil.java:82-121`, vineflower) — guard `isNull()` first.
- **Only the temp file is re-runnable:** a second Export Now refuses an existing export file unless the service's
  `overwrite` slot is true (`ModuleAExport.requireMayWrite`, `templates/service-job`; the job fails before any row).
- **Explicit charset:** `getBytes()` and a bare `OutputStreamWriter` use the platform charset; pass
  `StandardCharsets.UTF_8`. Close the stream and the cursor with try-with-resources (§ BQL from code).
  `lint-charset-default.sh` WARNs on a charset-less `getBytes()`, `new String(bytes)`, reader, writer or FileReader.
- **Exporters:** `ExportOp` is public (`javax.baja.file`), but `BHistoryToCsv` is `com.tridium.history.exporters`
  — private API; the course itself says it "could change between minor version updates" (Lab Instructions p83).
  Write the loop above instead.
- Owed advisory lints G68 `file-export` (bare `getBytes()`, `BajaFileUtil.createFile(`) and G69, the
  `lint-bql-string-concat.sh` precision fix that stops it WARNing on the `history:<id>|bql:` literal above
  (`ledger.d/2026-10-23-r8-u5-c59-c62.md`). [ev: retro n4-course-drivers-bql-ords-files Δ5]
  [ev: retro n4-course-handson-services-history-threading Δ1]

## Templates are artifact production, not a type SPI

- A "template type" is an `.ntpl` ZIP (a `.bog` + `template-manifest.xml`) produced by a make-job (`BMakeTemplateJob`/`NiagaraTemplate.createFrom().save()`) from a component subtree marked with a `BTemplateConfig` (+ `BConfigBinding` children + tagged parameter slots). Do NOT scaffold a `BTemplate` subclass — there is no such SPI. `[ev: corpus B783]`
- A palette entry (`module.palette`) is a drop of components, not a `.ntpl`; only a `.ntpl` has a manifest, a
  deployed-template status and an upgrade path (`types/structure.md` § Palette assembly templates).

### Shipping a template module `[ev: corpus B1325 §1325.1 rows 1-3]` [ev: retro devguide415-r2-packaging-platform-signing Δ2]

- **Package:** select the templates in the Template sidebar → **Make Module**; the result is one `.jar` named by
  `moduleName` in Sys Home `modules/`. A template inside a module is read-only (the Template view shows
  `ReadOnly`; Save As copies it to `~templates` to edit) (guide `Templates/MakingATemplateModule-8A3D4B56.txt:7,16,21,31` "A template module is a group of templates").
- **Jar layout (what Make Module writes):** a plain ZIP, no signature, with `META-INF/module.xml` first, then each
  `.ntpl` under its path relative to the user's `templates` directory (`template-wb` `BTemplateSideBar.java:246-276`).
  The manifest is fixed text: `<module name description vendor vendorVersion bajaVersion="0" templateJar="true">`
  with empty `<dependencies/>`, `<dirs/>` and `<types/>` (`:349-358`). `templateJar="true"` makes the module loader
  skip the jar (`baja` `DefaultModulesFileManager.java:193-194`, `notManaged`): no `runtimeProfile`, no certificate
  check, no classes, so it is not a build-n4-module part and `build.sh` does not make it. Workbench's template
  manager lists it; a deploy copies the `.ntpl` to the station (`^template/<vendor>`), not the jar. To package
  without Workbench, write that `module.xml` and zip it with the `.ntpl` files under the same name rules
  (`moduleName.jar`, put in Sys Home `modules/`), then run the check below on the jar.
  `[ev: issue #991]`
- **Dependencies:** the `.ntpl` carries `template-manifest.xml` (the guide spells it `template.manifest.xml`;
  shipped `.ntpl` files use the hyphen) whose `<dependencies>` holds one `<dependency name vendor vendorVersion rel>`
  per module (`template-rt` `ManifestXMLWriter.java:129-140`). List every module the component tree AND the Px
  need, both `-rt` and `-ux` (guide `ExampleTemplate.manifest.xmlFileTem-9BAE5349.txt:11`): an application-template
  install hard-fails on a missing module and only warns on a missing Px module (`template-rt`
  `ApplicationTemplateInstaller.java:81-85`, corpus B578). Its `signature` attribute detects a modified template (`:13`).
- **Version pinning:** set **Use Minor Version On Deployment** on purpose: `true` pins the minor version; `false`
  pins only the major, so a template built on a later minor deploys to stations on an earlier one
  [CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Templates/TemplateOptions-49093F67.txt:9-11`.
- **Check:** `toolbelt/lint-ntpl-manifest-deps.sh [--niagara-home <dir>] <module-root | template-module.jar>` (Go
  lint G92) FAILs a shipped `.ntpl` that lacks `template.bog` or a manifest (`template-manifest.xml`, or the guide's
  `template.manifest.xml` when the hyphenated entry is absent), a manifest that is not a well-formed
  `<template>` manifest, and a `<dependency>` that no `*.gradle.kts` of the module declares with `api`, `nre` or
  `implementation` and that the installation does not ship; a module that ships no `.ntpl` passes with one row.
  Give it the installation (`--niagara-home`, or `NIAGARA_HOME`): a template lists stock modules that no build file
  declares, and without the installation's `modules/` the lint cannot tell them from a missing module, so it
  reports undeclared dependencies as WARN and exits 0. The archive is read as untrusted input (size bounds, unsafe
  entry names refused). A symlink is followed only when its real target is inside the module root (a symlinked `.ntpl`
  or directory is read through the link, each directory once); a link to a sibling module or to `/` is one `WARN ntpl-link`
  row, never "nothing to check", and a `.ntpl` link that leads nowhere, or a `.ntpl` that is no regular file, is exit 3;
  an empty `--niagara-home ""` is a usage error (exit 3) and a module jar ships only when it is a readable regular file.
  `report-module` runs it once per module root, relayed whole, with the installation `build.sh` passes
  (`--niagara-home <dir>`, else `NIAGARA_HOME`), so a stock module a station template lists is no finding there.
  `[ev: retro gate-followups-and-template-lints Δ7]` `[ev: retro gate-followups-and-template-lints Δ12]`
  `[ev: retro gate-followups-and-template-lints Δ11]` `[ev: retro gate-followups-and-template-lints Δ18]`
  `[ev: retro ntpl-lint-walk-k-rows Δ2]` `[ev: retro ntpl-lint-walk-k-rows Δ5]`
  Given a template module `.jar` (the Make Module output), it checks each `*.ntpl` and `*.napl` entry as a shipped
  template, each row naming `<jar>!/<entry>`, within the bounds of a `.ntpl` (32 MiB per template inflated, 128 MiB
  for all, and at most 100,000 entries read in the whole run: past it one FAIL row `100000 entries read in all, the
  bound of one run -- <entry> and everything after it not read`, since each tiny entry still costs an open and a
  parse); a jar declares no build dependencies, so its dependencies are judged against the installation alone.
  A second sub-check, `ntpl-uses`, reads what the template itself uses: a module that `template.bog` (each
  `m="<alias>=<module>"`, each `module://` ORD) or a `*.px` entry (imports, `module://` ORDs) names, that no
  `<dependency>` names (a part counts) and the installation does not ship, is one row per entry (FAIL with the
  installation's list, WARN without); `baja` and the module's own parts are exempt, an entry that does not parse is a
  FAIL row, and `.napl` application archives are read like `.ntpl` (any letter case). `[ev: retro gate-followups-and-template-lints Δ13]`
  `[ev: retro ntpl-alias-napl-k4 Δ3]` The entries of one run draw on one 128 MiB inflate budget and at most 1000
  templates are read per run (past them one FAIL `ntpl-entries` row), so a jar of many tiny, highly inflating
  templates stops at a count and a byte bound, not at wall time. `[ev: retro ntpl-jar-manifest-k4b Δ5]`
  `[ev: retro ntpl-alias-napl-k4 Δ4]` Both items the first G92 spec left owed (`ledger.d/2026-10-23-r8-u10-platform-templates.md`) are delivered: a
  module the bog or a Px uses with no `<dependency>` row, and the template module jar as input.
  `[ev: retro ntpl-jar-manifest-k4b Δ2]` `[ev: retro ntpl-jar-manifest-k4b Δ3]`

### What breaks on a module or template upgrade `[ev: corpus B1325 §1325.1 rows 4-6]` [ev: retro devguide415-r2-packaging-platform-signing Δ3]

- Template changes are never applied to deployed copies; redeploy is the only path
  (guide `Templates/DeployingTemplates-054F175F.txt:13` "NOTE: To avoid future problems, make sure that").
- Upgrade, downgrade and redeploy of a deployed template remove it and install the new one: local edits to those
  objects are lost (guide `Templates/UpgradingADeployedTemplateTemplates-9A17381D.txt:12,22` "CAUTION: Upgrading deployed templates wipes out any local"); links and history names
  survive by handle (corpus B579). Record which edits an operator made before an upgrade.
- An application template install is destructive (existing station components are deleted), needs the `-wb`
  profile, and has no version or change tracking — record the installed version in the site ledger
  (guide `Templates/InstallingAnApplicationTemplate-B8DEEB83.txt`).
- `[INFER]` renaming a slot of a type used by a deployed template breaks an exposed `BConfigBinding` on the next
  template upgrade (open: niagara-research B1325-G1). Treat a slot rename as a breaking change (`types/distribution.md` § 6).

### What a template upgrade keeps and what it wipes `[ev: retro gate-followups-and-template-lints Δ9]`

Read from the decompiled 4.14 template modules and the official Templates guide for 4.15 (its pages on the deploy
process, on upgrading a deployed template and on bulk deployment). The method bodies were not re-verified on 4.15:
confirm on the target release before a site depends on a detail below. The 4.15 re-check (the upgrade job's save
and restore list, which module holds deploy, whether a station without the Workbench template module can upgrade)
needs a 4.15 installation to decompile and a station to run it on, neither of which a repository change has: parked
out of repo until a session has that installation (the caveat stays until then).
`[deferred: retro gate-followups-and-template-lints Δ17]`

- **Deploy is Workbench client code.** Deploying a component or device template, and bulk deploy from the
  spreadsheet, run in the Workbench template module: it copies the template's root component into the target,
  transfers the `.ntpl`, its Px files and images, then runs the post-deploy steps (the template tags, configuration
  propagation, input and output binding, the configuration prompt, the default-password check). The station
  offers no action that deploys a `.ntpl` under a parent, so a session without Workbench cannot deploy one.
  Bulk deploy creates every instance first and wires them afterwards, and works online only.
- **Upgrade is remove, then redeploy.** Upgrade, downgrade and redeploy are one path: Workbench pushes the new
  `.ntpl` to the station and asks the station's template service to run the upgrade job, which saves state,
  removes the deployed root, deploys the new one under the same name and restores what it saved.

  | Kept (saved and restored by the job) | Wiped |
  |---|---|
  | links into and out of the template | every other local edit to the deployed objects |
  | relations | |
  | the exposed configurations (the values set on `templateConfig`) | |
  | tags | |
  | history names | |

  Record the local edits before an upgrade and re-apply them afterwards; an edit that must survive belongs in an
  exposed configuration.
- **The station needs the template service.** The deployed-template records, the signatures and the upgrade job
  belong to `template:TemplateService`; a station without it cannot upgrade a deployed template. An application
  template install also needs the `-wb` profile (above).
- **The manifest `signature` is a structure checksum, not a code signature.** It lets the station tell a modified
  template from the one that was deployed (the service keeps the signature of the `.ntpl` and the one of the local
  copy, and a difference marks a changed instance). It says nothing about who built the template and is unrelated to module signing
  (`types/distribution.md` § 5).
- `toolbelt/lint-ntpl-manifest-deps.sh` checks the archive and its manifest before it ships, never what an upgrade
  does on a station.

## Background jobs

- Subclass **`BSimpleJob`** + implement **`run(Context)`** for the normal async case (dedicated thread + auto success/fail + interrupt-cancel are free); report `progress(pct)` + `log().*`; submit with `job.submit(cx)` (a convenience for `BJobService.getService().submit(job, cx)` — `submit` is an instance method, not a static one) and track the returned `BOrd` (poll `getJobState()`/`getProgress()` — no join). For a one-line job use `new BRunnableJob(() -> exportNow()).submit(cx)` — `BRunnableJob(Runnable)` is a `BSimpleJob` whose `run(Context)` calls the runnable, so no subclass is needed. Use raw `BJob` (`doRun`+`doCancel`) only to own threading. Multi-step = `BJobStep`/`BDeviceJobStep` under a `BBatchJob`. `[ev: corpus B774]` [ev: retro devguide415-runtime-api-corrections Δ2]

### BJob submission rule `[ev: retro module-hardening-failure-modes-deltas Δ5]`

There is no `BJobs` class. `job.submit(cx)` invokes the JobService's HIDDEN `submitAction` (no `OPERATOR` flag, so a user Context needs admin invoke on the JobService), which adds the job as a TRANSIENT child and calls `doSubmit`. A `BSimpleJob` then runs `run(Context)` on its OWN `JobThread`, named after the job's slot path; it never touches the JobService `ForkJoinPool` (`getExecutor()`, sized `availableProcessors × niagara.job.threadsPerCPU`, default 2, or `niagara.job.threads`). That pool matters only to code that hands work to `getExecutor()` itself, so a `BSimpleJob` submit has no pool to saturate and no `RejectedExecutionException` to catch. [ev: retro n4-course-threading-jobs-doctrine Δ6] [ev: corpus B1238 §1238.8] [ev: corpus B1304 §1304.2]

- **Never submit from a high-frequency callback (`changed()`, timer tick):** every submission adds a job component to the JobService and starts one more thread; a 1 s timer that submits a new job every tick piles up job threads and job records.
- **`submit()` itself is an `invoke` action (RUN6 RBAC rule applies):** the job runs under the submitted context. If the caller uses `post()` to defer submission, the RBAC context is dropped (see `types/security.md §2` for the post()-drops-context rule).
- **`toolbelt/lint-job-submit-in-callback.sh <src-root>` WARNs that submit:** a one-argument `.submit(` on a job (a
  `new <Job>(...)` or a variable typed as `BJob`, `BSimpleJob`, `BRunnableJob` or a `...Job` class) inside `changed`,
  `added` or `removed` (with a `Property` parameter), the handler `do<Name>` of an action that a `Clock.schedule*` call
  names, a poll or ping callback (`doPing`, `ping`, `pingOk`, `pingFail`, `poll`, `pollOk`, `pollFail`, `readOk`,
  `readFail`) or a same-class method they call. Submit from an operator action (`doRun`) instead, or coalesce the events
  and hand them to one worker. `// job-submit-ok: <reason>` on the line above silences one submit; the `submit(null)`
  case stays with `lint-driver-scaffold`. The admin invoke a user Context needs is `[INFER]`, not run.
  [ev: issue #1268] [ev: corpus B1238 §1238.8] [ev: code BJobService.java:164-167] [ev: code BSimpleJob.java:87-102]
  [CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/job/BJob.txt:8-17`: a job is for background
  tasks that "require user visibility", is mounted under the JobService on `submit()`, and does its work on another
  thread. Not documented by Tridium (`lint-job-submit-in-callback`): the thread-per-event cost of a submit from a hot
  callback.

### Job results

A job that adds one component per result to itself keeps the whole result set in the heap until the JobService sweeps
it. The sweep removes finished jobs of one type only when more than three exist and the oldest finished at least 10
minutes ago, and it runs when another job is submitted, never on a timer, so a discovery of a large network or a job
that mirrors a big table can hold thousands of components for ten minutes or more. Bound what a job keeps: a cap
constant or a `maxResults` slot, a break on a count, or a page of the query. `toolbelt/lint-job-result-cap.sh
<src-root>` WARNs an `add(` on the job itself (two, three or five arguments) inside a `for`, `while`, `do` or
`forEach(` of a class that extends `BSimpleJob` or `BJob` (or a same-file subclass), with no cap identifier (a name
like `max`, `limit` or `cap`) and no break on a count in the class and a loop not bounded by a number or a constant.
`// job-cap-ok: <the bound>` on the line above names why a set is bounded. One class, no data flow.
`[ev: issue #1328]` `[ev: corpus B1489 §1489.4]` `[ev: code ServiceManager.java:383-423]`
[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/job/BJob.txt:12-13,26-28`: the job is mounted as
a dynamic slot under the JobService and removed only at `doDispose()`. Not documented by Tridium
(`lint-job-result-cap`): the sweep rule (more than three, oldest finished 10 minutes ago) and the heap cost of one
component per result.

### Job contract — `BSimpleJob.run(Context)`

- **Return = success, throw = failure.** `failed(cause)` records a CANCEL instead when the state is `canceling` or the cause is an `InterruptedException` or a `JobCancelException` (unchecked, a `BajaRuntimeException`).
- **Cancel is cooperative.** `doCancel` sets `canceling` and interrupts the job thread, which only reaches a thread blocked in I/O or `sleep`; every loop checks `if (!isAlive()) throw new JobCancelException();` (`isAlive()` = state is `running`).
- **Report liveness.** `progress(pct)` sets the percent and heartbeats; call `heartbeat()` when the percent is unknown; completion forces progress to 100.
- **Log through the job log.** `log().message(<module>, <lexKey>, <args>)` with the key present in that module's `module.lexicon` (`log().message(String)` for a non-localized line).
- **Snapshot inputs in the constructor.** Copy the service properties the job needs when it is built; Tridium's Lab 10 job reads them live from the job thread, so an edit in the middle of an export changes the later files. [ev: corpus B1242 §1242.4]
- **Unit test without a station:** `job.setJobState(BJobState.running); job.run(null);` then assert on `job.log().getItems()`.
- **Worked example:** the course Lab 10 `BHistoriesToCsvJob.java:90-96,108` (`isAlive()` → `JobCancelException`, `progress()`, `log().message(...)` per history), run live on 4.15.6.20. [ev: retro n4-course-handson-services-history-threading Δ6]

**Pattern:**
```java-pseudo
public final class BExportJob extends BSimpleJob {
  public BExportJob() {}                                  // Type loading needs the no-arg constructor
  public BExportJob(BExportService svc) { this.names = svc.getPointNames().split(","); }  // snapshot
  @Override
  public void run(Context cx) throws Exception {
    for (int i = 0; i < names.length; i++) {
      if (!isAlive()) throw new JobCancelException();     // cooperative cancel
      // cx is the submitter's Context: pass it to every set and invoke, so each write has a user and an audit record
      exportOne(names[i], cx);
      progress((int) Math.round((i + 1) * 100.0 / names.length));
    }
  }
  private String[] names = new String[0];
}
// caller, e.g. an action handler: BOrd jobOrd = new BExportJob(this).submit(cx);
```

`toolbelt/lint-context-unused.sh` WARNs a `run(Context cx)` that sets another component and never names `cx`
(`types/security.md` § 1.1). `toolbelt/lint-timers.sh` `job-cancel` WARNs a `BSimpleJob` `run()` loop with no `isAlive()` check; `tests/kit-doc-api-names.bats` fails a core kit doc that names the non-existent `BJobs` class, a static job-service submit, a `BWorker` post method or `makeDouble`.

### Long RT operation → WB job-bar (PD-04 cross-reference) `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ4]`

Any operation whose RT side takes >1 s (firmware upload, device scan, mass config write) MUST be authored as a `BSimpleJob` (see `§Background jobs` above) and exposed via a `BOrd` action. The WB side then follows the job-bar recipe (`submit → sync → resolve → registerForEvents → jobBar.load`). See `types/wb-widgets.md §Vendor-grade -wb UX patterns PD-04` for the full WB implementation. `[ev: corpus B1060]`

## @NiagaraTopic typed event payloads — live RT→WB state (PD-09) `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ9]`

When an RT component changes state in a way the WB view needs to reflect live (e.g. a device discovered, a scan completed, an alarm condition toggled), fire a typed `@NiagaraTopic` payload from the RT component rather than polling.

**Pattern:**
```java-pseudo
// RT side — declare the topic; Slot-o-Matic generates `public static final Topic stateChanged`
@NiagaraType
@NiagaraTopic(name = "stateChanged", flags = Flags.HIDDEN)
public class BMyNetwork extends BBasicNetwork {
    // Fire a typed snapshot whenever relevant state changes
    private void notifyStateChange(BMyStateSummary snapshot) {
        fire(stateChanged, snapshot, null);   // BComponent.fire(Topic, BValue, Context)
    }
}

// WB side (a BWbComponentView) — register in doLoadValue(), filter in handleComponentEvent()
registerForComponentEvents(network);
// handleComponentEvent(BComponentEvent e): e.getId() == BComponentEvent.TOPIC_FIRED
//   && "stateChanged".equals(e.getSlotName()) → (BMyStateSummary) e.getValue()
```

**Rules:**
- The topic payload type (`BMyStateSummary`) must be a `BStruct` or `BSimple` serializable as Baja — no Java-only types.
- Unregister when the view unloads: there is no `doUnloadValue()`; `deactivated()` runs when the view is unloaded
  from the shell (`javax/baja/workbench/view/BWbView.java:129-133`, docSource), so call `unregisterForAllComponentEvents()`
  there (`BWbComponentView.java:151`) — see `types/logic-authoring.md §Subscribe / unsubscribe symmetry rule`.
- This is the correct alternative to a WB-side polling timer when the RT component already has the state; see `types/observability.md` for the observability angle.

`[ev: corpus B1058]`

## Poller robustness `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ18]`

A polling component (a service or rt component that calls a remote URL on a `Clock.Ticket`) MUST guard its outbound request on both a non-empty URL AND an `enabled` flag before attempting the poll:

```java-pseudo
// In the timer callback or poll() method
if (!isEnabled()) return;                         // skip when component disabled
String url = getUrl().trim();
if (url.isEmpty()) {
    setLastPollStatus(BPollStatus.UNCONFIGURED);  // or equivalent slot
    logWarning("poller: url not configured — skipping");
    return;
}
// ... perform the poll
```

- A blank `url` with no guard causes the poll to attempt a connection to `""` and log a bare `"poll error:"` with a null-message exception — unhelpful for triage.
- An `enabled=false` component that still polls wastes I/O and may interfere with commissioning.
- Set `lastPollStatus=UNCONFIGURED` (or equivalent) so operators can distinguish "not configured" from "working" or "faulted".
- Observed LIVE: `[apillm] poll error:` (empty cause) at station boot 01:55 with a blank `url`. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ18]`

## Watchdogs and timers

- **Watchdog/monitor:** subclass `BAbstractAlarmMonitor` (override `doRunCheck()`/domain `checkX()` + `getToNormal/OffnormalText`; maintain `status`/`lastAlarmTime`; edge-latch via `raiseAlarm(...)`). Cadence is a configurable `BIntervalTriggerMode` (default 15 min), NOT a 2s poll; distinguish from the native `EngineWatchdog` (engine/process heartbeat, a separate layer). `[ev: corpus B775]`
- **Timer:** `Clock.schedule` (one-shot) vs `Clock.schedulePeriodically` (repeating) — KEEP the returned `Clock.Ticket` in a field; cancel it in `stopped()`; re-arm in `changed()` when the interval is configurable (`BRandom` exemplar). `BTimer` is a clHVAC wiresheet block, NOT a scheduler. `[ev: corpus B775]`
- **A `Clock` ticket can be ~3 s late on 4.15.6 / Windows; never rely on sub-3 s accuracy:** a 5 s operator pulse
  released from a ticket was ~3 s late in 6 of 47 presses (the ledger drop, the point fallback and `out` changed
  together at ~7.9 s) while the engine's peak scan was 282 ms. Moving the release from a 5 s one-shot ticket (medium
  queue) to a 1 s periodic ticket (short queue) did NOT remove it. `TicketQueue` bounds a short-queue ticket to <= 1 s
  late (`TicketQueue.check/scan`, `EngineManager.execute:197-199`), so the cause is outside the queue code read;
  `Clock.ticks` is a native tick count (`Clock.java:35-38`) that is not in the corpus [INFER: tick source pause].
  A pulse or timeout design states its accuracy, and a timing test reads the ledger, fallback and `out` at <= 4 Hz
  through ONE observer (`BUILD-LOOP.md` § 6.b item 11). `[ev: issue #986]` What a module that holds an output for
  a time must do on a failed release, a stop and a restart is in § Holding an output for a time. `[ev: issue #1262]`
- **Reuse kitControl before hand-rolling a block:** `OneShot` for a pulsed command (`Time` default 0.5 s, `Fire`
  action; `KitControl/kitControl-OneShot.txt`), `MinMaxAvg` for a zone minimum or maximum, `Reset` for a reset curve,
  `StatusDemux` for the health flags of a point (the retro names these four; only `OneShot` was read in the guide).
  Further kitControl rules: `types/logic.md` LC7. A dynamic slot's display name falls back to
  `SlotPath.unescape(name)` (a frozen slot's to `toFriendly`), and a dynamic `BEnumRange` takes its lexicon from the
  `lexicon=<module>` option (`devguide localization.txt:36-44,64-70`; `types/value-types.md`).
  `[ev: retro client-e-dashboard-live-check Δ26]`

## Holding an output for a time (a pulse, an override, a hold) `[ev: issue #1262]`

A module that switches an output on and releases it later keeps a record of what it must release. Three failures are
easy to write and the ticket-accuracy bullet above does not cover them: the record is dropped although the release
failed, so the output stays on; the component stops (service disabled, module removed, station stop) with a hold open
and nothing releases it; a persisted record is re-armed with a fresh timer after a restart, so the output stays on for
the outage, plus the start time, plus the full delay. A read-only review of a production module found all three, with
the bodies read and nothing run `[ev: issue #1262]`. The design answers five items:

1. **Remove the record only after a successful release.** On a failure keep it, retry on the next tick with a bounded
   count, and surface the failure (a status slot or an alarm). A record removed in a `finally` block after a failed
   release leaves the output on with nothing left to release it; when the writable's fallback holds the pulse value
   (`types/logic-authoring.md` § Authoring a driver, the `fallback` item), only a successful release turns the output
   off. `[ev: issue #1262]`
2. **At `stopped()` release every open hold**, or log each one that could not be released; a `stopped()` that only
   cancels the ticker releases nothing. Gate the ticker on `isOperational()` (`types/security.md` § 5.1), so a disabled
   service stops acting. `stopped()` runs on the console thread or on the platform service thread, by how the station
   stops (`types/logic.md`, callback threads). `[ev: issue #1262]` `[ev: corpus B1420 §1420.10]`
3. **A persisted record re-armed at start has one stated meaning:** re-arm with the time left (store the due time as a
   `BAbsTime`, a clock that survives the outage, `types/logic.md` timer layer 1 `[INFER]`), or release at
   `atSteadyState()`. State the longest time the output can stay on across a restart. Steady state is 10 s after start
   (`organized/baja/baja/vineflower/com/tridium/sys/station/Station.java:330-333`), so a record re-armed with the full
   delay keeps the output on for the outage plus that time plus the delay `[INFER]`. The outage duration of an output
   was not run: it needs a station (gap B1481-G1, the same question for tuning writes). `[ev: issue #1262]`
   `[ev: corpus B1481 §1481.3]`
4. **The release writes with the user's Context when there is one, or records one audit event.** An invoke with a null
   Context has no permission check and writes no audit row: the slot map checks the invoke permission only when the
   Context holds a user
   (`organized/baja/baja/vineflower/com/tridium/sys/schema/ComponentSlotMap.java:1322-1326`) and writes the `Invoked`
   record only then (same file, `:1365-1366`) `[ev: corpus B1129 §2]`. An automatic change writes its own audit
   record (`types/logic.md`; `ORCHESTRATION.md` § 3.b item 9).
5. **Say which of the four a lab check proved.** A failed release is tested by making the writable refuse the write.
   `[ev: issue #1262]`

No lint checks this yet (a later lint could flag a persisted-record removal inside `finally` in a method that writes a
writable). `ORCHESTRATION.md` § 3.b item 15 asks the five at design time.

## Schedule integration `[ev: corpus B874]`

Rules for integrating a control component with a `BControlSchedule`:

- **A link on `schedule.in` OUTRANKS ALL tree rules:** `BControlSchedule.doExecute()` checks the `in` slot FIRST — if anything is linked to `in`, its value wins over every week/special/event entry in the schedule tree. Always check whether a `schedule.in` link is active before assuming the schedule tree is driving output.
- **Composite priority = FIRST SLOT WINS (positional, no numeric field):** `getOutputSource(now)` does a positional walk and returns the FIRST slot whose time range covers `now`. There is no numeric priority field — slot order is the only arbitrator. `BWeeklySchedule` places `specialEvents` at slot 0 (beats `week` at slot 1 by the positional rule).
- **ONE `Clock.Ticket` per transition — no polling loop:** the scheduler arms a single `Clock.Ticket` at each transition and reschedules it at the NEXT transition boundary. There is no polling loop. A custom component that wraps a schedule must not substitute a periodic poll for this ticket.
- **Scan horizon = 90 days:** `scanLimit` defaults to 90 days and bounds only the forward search for the next change (`nextTime`/`nextVal`); with no matching entry `getOutputSource` returns the schedule itself and `out` takes `defaultOutput`, never null (schedule-rt vineflower `javax/baja/schedule/BControlSchedule.java:89,218-227,259-271`).
- **Out of every effective period a weekly schedule outputs its `defaultOutput`:** false for a Boolean schedule, null (relinquish the linked level) for the others; In > special event > weekly > default. Specials rank by list order, and `cleanupExpiredEvents` (default true) deletes past one-time events (4.15.6.20 guides, corpus B1335 rows 5-6). `[ev: retro devguide415-r2-control-alarms-schedules Δ10]`
- **One schedule, many rooms:** fan the one schedule's `out` to each room's input, or use a `BooleanScheduleSelector`/`EnumScheduleSelector` (container ORD + schedule choice; it makes and type-checks the link, corpus B1335 row 7). Never one schedule copy per room.
- **Wall-clock triggers:** a `TriggerSchedule` fires `trigger` at listed times (`addTime(h, m)`), keeps a persisted `nextTrigger` and fires `triggerMissed` after a missed time; rule and code lines in `types/logic.md` § Safety fail-modes & timers. `[ev: retro devguide415-r2-control-alarms-schedules Δ9]`

## Action protection

- Gate an action DECLARATIVELY: `@NiagaraAction(name="…", flags=Flags.OPERATOR)` = operator-invoke (256); OMIT the flag = admin-invoke (the DEFAULT); enforced by `BComponent.canInvoke` + the fox/box `PermissionException` — no permission code in the body. Reserve operator for low-privilege writes; config/emergency stay admin-only. Use `AccessController.doPrivileged` ONLY for a JVM permission (read a `BPassword`, `setDefault` an authenticator, set a system property) — NEVER wrap a Niagara RBAC check. `[ev: corpus B776]`

## Minimal module (copy-start)

### Security module skeleton `[ev: corpus B777 §777.2–777.6]`

A **security module** provides a custom authentication scheme (e.g. LDAP, RADIUS, custom SSO) as a
first-class Niagara service.  The pattern is the same N4-extension idiom — subclass + register — but
with a few module-specific rules:

1. **Class hierarchy:** `extends BAuthenticationScheme`. It is an abstract class (`extends BComponent implements
   BIAgent`), not an interface, so the scheme cannot also extend `BAbstractService`; shipped schemes such as
   `BLdapAuthenticationScheme` and `BBacnetScAuthenticationScheme` extend it directly.
   `[CERT: baja javax/baja/authn/BAuthenticationScheme.java:26]`

2. **Permissions file (`module-permissions.xml`):** declare the scheme's required permissions in a
   `module-permissions.xml` alongside `module-include.xml` in the source tree.  The Gradle plugin
   **INLINES this file's content into the generated `META-INF/module.xml`** at build time — do NOT
   author a `META-INF/module.xml` manually, and do NOT ship `module-permissions.xml` as a separate
   resource; the plugin merges it.  Example:

   ```xml
   <?xml version="1.0" encoding="UTF-8"?>
   <!-- <part>/module-permissions.xml -->
   <permissions>
     <niagara-permission-groups type="station">
       <req-permission>
         <name>AUTHENTICATION</name>
         <purposeKey>Log users in through the custom scheme</purposeKey>
       </req-permission>
     </niagara-permission-groups>
   </permissions>
   ```

   The NRE reads only a `<permissions>` root (`<java-permissions>` / `<niagara-permission-groups>` children);
   any other root is silently ignored. `AUTHENTICATION` grants `AuthPermission("modifyPrincipals")`,
   `MODIFY_SESSION_IDS` and `GET_AUTHENTICATED_USER`, and its risk text calls it "normal for a module that
   offers a custom authentication scheme". The `purposeKey` is shown to the user who grants it; a lexicon key
   works too. `[CERT: baja com/tridium/sys/module/NModule.java (manifest.elem("permissions")),
   com/tridium/security/AuthenticationPermissionGroup.java, baja.lexicon:517]`

3. **`@AgentOn` registration:** in `module-include.xml`, register the scheme as an agent on
   `"baja:AuthenticationScheme"` so `AuthenticationService` discovers it:

   ```xml
   <type name="MyAuthScheme"
         class="com.vendor.mymod.BMyAuthScheme"
         agentOn="baja:AuthenticationScheme"/>
   ```

4. **Signing:** a security module MUST be signed — same signing path as any production jar: a
   `META-INF/<ALIAS>.SF` with its `.RSA`/`.DSA`/`.EC` signature block, named after the signing alias
   (`NIAGARA4` default profile, `CODESIGN` course profile, `SERVER1` Honeywell). `toolbelt/verify-module.sh`
   `signed` accepts any alias and reports it, but checks PRESENCE only: the station decides by its module
   verification mode and the signer's cert chain, never by the entry name. An unsigned scheme is rejected
   at load time. [ev: retro n4-course-handson-build-signing-windows Δ1]

- **Every class listed as a `<type>` in `module-include.xml` MUST carry `@NiagaraType`** (so Slotomatic generates `TYPE = Sys.loadType(…)`). A class listed as a `<type>` without `@NiagaraType` is caught at registry-build time with a named SEVERE: `"Missing Sys.loadType()"` — it is NOT a silent NPE, but it BLOCKS the module from loading at station start. Fix: add `@NiagaraType` to the class. `[ev: retro module-hardening-failure-modes-deltas Δ15]`
- **The SMALLEST correct module (proven by build in B793)** = a SOURCE tree the gradle plugin turns into a signed jar: `<MOD>-rt/module-include.xml` (the `<type>` list — the plugin GENERATES `META-INF/module.xml`, you do NOT author it) + `<MOD>-rt/module.lexicon` (SOURCE name; the plugin renames it to `<MOD>-rt.lexicon` in the jar) + a non-empty `module.palette` (one `<p>` per component) + `<MOD>-rt.gradle.kts` (the profile gradle file — findProjects convention, NOT `build.gradle.kts`) + one `B<Comp> extends BComponent` with one `Flags.SUMMARY|Flags.OPERATOR` property + one `Flags.HIDDEN` engine action whose handler the developer HAND-WRITES as `do<Action>()` (Baja calls `doTickExpired()`, not the generated `tickExpired()` wrapper) + one `Clock.Ticket` armed in `started()`+`atSteadyState()`, cancelled in `stopped()`. Slot-o-matic markers use the `//region /*+ … +*/ … //endregion` form. `preferredSymbol` in source is ignored (the plugin assigns the profile-dir name). Built with Java 8 (bytecode 52) + SIGNED. **Verified GREEN by an actual build (B793, a7396ec06): gate exit 0, ALL PASS.** `[ev: corpus B790, B793]`

## New-type authoring checklists `[ev: corpus B4 §4.2.3 §4.2.7]`

**Three-question decision rule** — answer in order, stop at the first yes:

1. Atomic and indivisible (a single value, no sub-slots)? → **`BSimple`**
2. Compound but no actions, no lifecycle, no dynamic children at runtime? → **`BStruct`**
3. Needs actions, children, or lifecycle (`started`/`stopped`)? → **`BComponent`**

### BSimple boilerplate

```java-pseudo
public final class BMyValue extends BSimple {
    public static final BMyValue DEFAULT = new BMyValue(0);
    public static final Type TYPE = ...;  // Slot-o-matic emits this region

    private int raw;

    private BMyValue(int raw) { this.raw = raw; }

    public static BMyValue make(int raw) { return new BMyValue(raw); }

    @Override public void encode(DataOutput out)  throws IOException { out.writeInt(raw); }
    @Override public void decode(DataInput in)    throws IOException { raw = in.readInt(); }

    @Override public String encodeToString()              { return String.valueOf(raw); }
    @Override public BMyValue decodeFromString(String s)  { return make(Integer.parseInt(s)); }

    @Override public boolean equals(Object o) { return o instanceof BMyValue && ((BMyValue)o).raw == raw; }
    @Override public int    hashCode()        { return raw; }

    @Override public Type getType() { return TYPE; }
}
```

Rules: private constructor + static `make()` factory; must implement `encode`/`decode`, `encodeToString`/`decodeFromString`, `equals`/`hashCode`, and a `DEFAULT` constant.

### BStruct boilerplate

```java-pseudo
public class BMyConfig extends BStruct {
    public static final Type TYPE = ...;

    // frozen @NiagaraProperty slots only — NO dynamic slots, NO @NiagaraAction, NO topics
    public BMyConfig() {}  // public no-arg constructor required

    @Override public Type getType() { return TYPE; }
}
```

Rules: extend `BStruct`; frozen `@NiagaraProperty` slots only; `add(name, value)` is FORBIDDEN (no dynamic slots); no `@NiagaraAction` or topics; public no-arg constructor.

### BFrozenEnum boilerplate

```java-pseudo
public final class BMyEnum extends BFrozenEnum {
    // EXPLICIT ordinals — never rely on auto-numbering; inserting a new value
    // later shifts subsequent ordinals and corrupts serialized .bog data.
    public static final int ORD_OFF    = 0;
    public static final int ORD_AUTO   = 1;
    public static final int ORD_MANUAL = 2;

    public static final BMyEnum OFF    = new BMyEnum(ORD_OFF);
    public static final BMyEnum AUTO   = new BMyEnum(ORD_AUTO);
    public static final BMyEnum MANUAL = new BMyEnum(ORD_MANUAL);

    public static final Type TYPE = ...;

    private BMyEnum(int ordinal) { super(ordinal); }

    public static BMyEnum make(int ordinal) {
        switch (ordinal) {
            case ORD_OFF:    return OFF;
            case ORD_AUTO:   return AUTO;
            case ORD_MANUAL: return MANUAL;
            default: throw new IllegalArgumentException("invalid ordinal: " + ordinal);
        }
    }

    public static BMyEnum make(String tag) {
        return (BMyEnum) OFF.getRange().get(tag);
    }

    @Override public Type getType() { return TYPE; }
}
```

Rules: static `int ORD_*` constants with EXPLICIT ordinals; one static instance per ordinal; private constructor `super(ordinal)`; `make(int)` + `make(String)` factories; register the type in `module-include.xml`; declare `@Range` entries in the type annotation with matching ordinal values. `@Range` keys must be in `module.lexicon` (SP6 known set). Use `BFrozenEnum` for an INTERNAL, single-module discrete selector — a value shared across custom modules via a link stays a plain `double` (see `logic.md §Linking across custom modules`).

### BEnumRange authoring grammar `[ev: corpus B1109]`

`BEnumRange` carries the {ordinal → tag} map for a **dynamic enum slot** — one whose value set is configured at runtime or driven by protocol metadata (DIFFERENT from `BFrozenEnum`, which bakes ordinals into the class at compile time). Use it when the options vary by hardware or installation.

**Inline BNF (`BEnumRange` javadoc; a BOG facet stores it after an `E:` type tag):**
```
range    ::= [frozen "+"] dynamic ["?" facets]
frozen   ::= typeSpec                (e.g. baja:Weekday)
dynamic  ::= "{" pair ("," pair)* "}"
pair     ::= slotName "=" ordinal
```

Example: `{auto=0,hand=1,off=2}` — three ordinals, not frozen.  
Frozen example: `baja:Month+{Never=13}` — the frozen `baja:Month` range extended with one dynamic pair (`frozen` is a type spec, not a keyword).

**`make()` overload catalogue:**

| Overload | When to use |
|----------|-------------|
| `BEnumRange.make(String[] tags)` | Sequential ordinals 0..n-1 — ONLY when ordinals are truly contiguous |
| `BEnumRange.make(int[] ordinals, String[] tags)` | Non-contiguous ordinals — REQUIRED for protocol enums with gaps |
| `BEnumRange.make(Type frozenType)` | Frozen range of a `BFrozenEnum` type |

**Non-contiguous-ordinal gotcha:** `make(String[])` FORCES ordinals 0..n-1. If a BACnet Multi-state object or Modbus register defines non-sequential codes (e.g. values 1, 3, 7), you MUST use `make(int[], String[])` — using `make(String[])` silently remaps ordinals and breaks any control logic that compares them. `[ev: retro module-hardening-reference-cards-deltas Δ4]`

## Programmatic slot-name rules `[ev: corpus B1110]`

When adding dynamic slots (`add(name, value)`) or forming `SlotPath` strings from external data (BACnet device names, meter IDs, spreadsheet rows), the name must satisfy the slot-name grammar or `add()` throws `IllegalNameException`.

**Grammar:**
- First character: MUST be alphabetic (`[a-zA-Z]`) — no leading digit, no leading underscore, no space
- Subsequent characters: `[a-zA-Z0-9_]` — only underscore is allowed unescaped
- `$` prefix: used to escape special characters (e.g. `$20` for space)

**Failure mode:** `add()` rejects a name with a leading digit, a leading underscore or a space: `ComponentSlotMap.add` calls `SlotPath.verifyValidName`, which throws `IllegalNameException` (baja vineflower `com/tridium/sys/schema/ComponentSlotMap.java:1739`, `javax/baja/naming/SlotPath.java:125-129`), so a raw external name fails at the first `add()`.

**Rule:** always call `SlotPath.escape(name)` on any name derived from external data before passing it to `add()` or embedding it in a `SlotPath`:

```java-pseudo
String escaped = SlotPath.escape(bacnetDeviceName);  // handles spaces, leading digits, special chars
add(escaped, BDouble.DEFAULT);
```

`toolbelt/lint-dynamic-slot-store.sh <src-root>` WARNs an `add(name, ...)` on `this` or a component whose name is not a
string literal, not `null` and not wrapped in `SlotPath.escape(...)` (`unescaped-name`; `getTypeName()` and a literal or
constant followed by int indexes or `"?"` are legal and give no row, and `add(int, x)` is a collection's add), and the
same add with a
non-literal name and no `Flags.TRANSIENT` inside `changed()`, a `do<Action>` handler, a poll or message callback (or a
same-class method they call) in a class with no `remove(` call (`add-in-callback`): one saved slot per event turns the
component tree into a database that is saved and reloaded for ever. Keep data in a history or a file, or add it
transient and remove it. `// slot-store-ok: <reason>` on the line above silences one add. [CERT-doc]
`niagara-help/bajadoc-clean/javax/baja/naming/SlotPath.txt:10-17` (the name grammar). `[ev: issue #1254]`
`[ev: issue #1254]`

**Keep author-set flags when an action rebuilds slots** `[ev: retro devguide415-r2-security-tags-analytics Δ10]`: a
refresh or rediscover action that removes and re-adds dynamic slots must carry over the flags an integrator set
(HIDDEN, OPERATOR, READONLY): read `getFlags(slot)` before removing and `setFlags` after re-adding, or update the
slot in place. Tridium's counter-example is scoped narrowly: `forceUpdate` resets hidden or changed action flags to
defaults only on R2 oBIX proxy points ("Niagara R2 to AX via oBIX", 4.15.6.20 `EngNotes/aForceUpdateAction.txt:2,13` "However, sometimes you may wish to hide the";
corpus B1353 §1353.2 row 8), not on N4 drivers in general. The rule itself is a design note [INFER].

**Display name is INDEPENDENT of slot name:** the slot name is the programmatic key; the display name (shown in Workbench and oBIX) is set separately. Setting a human-readable display name does not require a human-readable slot name. `[ev: retro module-hardening-reference-cards-deltas Δ5]`

## Generated accessors and slot declaration order

**Simple `B*` types get primitive accessors.** Slot-o-Matic picks the accessor pair from the `type` string
(devkit-wb 4.14.0.162 vineflower `com/tridium/slottool/processor/PropertyProcessor.java:40-91`):

| `type` | Generated getter / setter |
|---|---|
| `BBoolean`, `BInteger`, `BLong`, `BFloat`, `BDouble` (or `boolean` … `double`) | `boolean`/`int`/`long`/`float`/`double` via `getBoolean`/`getInt`/`getLong`/`getFloat`/`getDouble` and the matching `set*` |
| `BString` (or `String`) | `String` via `getString`/`setString` |
| `BValue` | `BValue` via `get`/`set` |
| any other type | a cast, `(T) get(x)`, and `set(x, v, null)` |

So logic reads and writes `double`, never `BDouble`: the 4.15.6.20 course exam's `BLimiter` (`type = "BDouble"`,
`defaultValue = "BDouble.DEFAULT"`) generated `newProperty(0, BDouble.DEFAULT.as(BDouble.class).getDouble(), null)`,
`public double getMax() { return getDouble(max); }` and `public void setMax(double v) { setDouble(max, v, null); }`
(`sources/n4-dev-course/solutions/cert-exam/Cristian_Angeles_Cert/Cristian_Angeles_Cert-rt/src/com/certexam/Cristian_Angeles_Cert/BLimiter.java:99-111`). `[ev: retro n4-course-handson-slotomatic-authoring Δ2]`

**Declare paired bounds low before high.** Slot-o-Matic writes the `Property` fields in annotation order (`BLimiter`:
annotations `out`, `in`, `max`, `min` at `:17-38`, fields at `:53`, `:76`, `:99`, `:122`), and the Type's slot list
follows the field order, superclass first (baja 4.14.0.162 vineflower `ComplexIntrospector.resolveFields`
`:104-133`, which reads `getDeclaredFields()`; that this keeps source order is HotSpot behaviour, not a JVM-spec
guarantee `[INFER]`). The property sheet (observed in the exam, engram obs 11478) and the nav tree (§ Nav-tree
ordering) show that order, so `max` above `min` is what the operator sees. Declare `min`/`low`/`lo` before
`max`/`high`/`hi`, and the inputs the operator edits before outputs. A later reorder keeps saved data (a `.bog`
binds by name: `types/distribution.md` § 6, `toolbelt/schema-risk.sh` `reorder_slot,SAFE`), but it changes every
operator's view, so decide it at first authoring. The pair-order WARN is owed Go lint G96 `slot-pair-order`.
`[ev: retro n4-course-handson-slotomatic-authoring Δ3]`

## `@NiagaraProperty` source comment → generated Javadoc (slotomatic keeps only the LAST line)

slotomatic builds the generated Javadoc of a `@NiagaraProperty` / `newProperty(...)` field from the `//` comment block directly above the declaration, but keeps ONLY the LAST line of a multi-line block — every earlier line is discarded. A three-line comment whose last line is a sentence fragment ("compressors. 0 (default) = disabled, same convention as …") becomes a mid-sentence, near-meaningless Javadoc; it recurred on several slots in one feature before being recognized as structural.

**Authoring rule:** write the LAST line of any multi-line source comment above a `@NiagaraProperty` as a complete, standalone sentence (what the slot is, its unit, what `0`/default means) — it is the only line slotomatic keeps. Put longer rationale ABOVE it, or in the class doc, knowing it will not reach the generated Javadoc. Check the regenerated AUTO region after slotomatic runs; `toolbelt/lint-slotomatic-markers.sh` WARNs `slotomatic-doc-line` on a block whose last line continues the line before it (a report-module member, so every build shows it). `[ev: retro comppan-fase2-amps-alarms Δ7]`

[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/slot-o-matic.txt:544-582`: the example shows the `BEGIN
BAJA AUTO GENERATED CODE` / `END` region with one `/*@ $...$ @*/` stamp line; the guide says nothing of the doc-line
rule.

## BFacets key reference card `[ev: corpus B1106]`

`BFacets` (`final`, `implements Context`) is the property-metadata map. Its keys are the `public static final String` constants of `javax.baja.sys.BFacets`: name them by constant (`BFacets.UNITS`), never by a hand-typed literal. 4.15.6.20 declares **34**; releases before 4.15u2 declare 32 (no `showHours`/`showMinutes`). The table is that list in declaration order, with the value type the source javadoc names. [ev: retro devguide415-runtime-api-corrections Δ8] [ev: corpus B1310 §1310.3]

| Constant | Key | Value | Purpose |
|---|---|---|---|
| `MIN` | `"min"` | `BNumber` | Inclusive minimum; enforced on the client AND the station on a value change |
| `MAX` | `"max"` | `BNumber` | Inclusive maximum; enforced like `min` |
| `TRUE_TEXT` | `"trueText"` | `BString` (a BFormat) | Display text for `true`; a `%lexicon(<module>:<key>)%` script localizes it |
| `FALSE_TEXT` | `"falseText"` | `BString` (a BFormat) | Display text for `false` |
| `PRECISION` | `"precision"` | `BInteger` | Digits after the decimal point |
| `UNITS` | `"units"` | `BUnit` | Engineering unit of an integer or float |
| `RADIX` | `"radix"` | `BInteger` | Base radix of an integer |
| `RANGE` | `"range"` | `BEnumRange` | Enum range |
| `SHOW_DATE` | `"showDate"` | `BBoolean` | Abs time: show the date |
| `SHOW_HOURS` | `"showHours"` | `BBoolean` | Abs time: show hours (4.15u2+) |
| `SHOW_TIME` | `"showTime"` | `BBoolean` | Abs time: show the time |
| `SHOW_MINUTES` | `"showMinutes"` | `BBoolean` | Abs time: show minutes (4.15u2+) |
| `SHOW_SECONDS` | `"showSeconds"` | `BBoolean` | Abs time: show seconds |
| `SHOW_MILLISECONDS` | `"showMilliseconds"` | `BBoolean` | Abs and rel time: show milliseconds |
| `SHOW_TIME_ZONE` | `"showTimeZone"` | `BBoolean` | Abs time: show the time zone |
| `TIME_ZONE` | `"TimeZone"` | `BTimeZone` | Abs time: display time zone (the key starts with a capital `T`) |
| `MULTI_LINE` | `"multiLine"` | `BBoolean` | String: multi-line editor (e.g. one ORD per line on a `BOrdList`) |
| `FIELD_WIDTH` | `"fieldWidth"` | `BInteger` | String: columns of the text field |
| `ALLOW_NULL` | `"allowNull"` | `BBoolean` | Simple: allow or disallow null |
| `ORD_RELATIVIZE` | `"ordRelativize"` | `BBoolean` | ORD: relativize to the session on save (default true) |
| `FIELD_EDITOR` | `"fieldEditor"` | `BString` | Type spec of the Workbench field editor; also used for action arguments |
| `UX_FIELD_EDITOR` | `"uxFieldEditor"` | `BString` | `web:IJavaScript` type spec, or a RequireJS module ID, of the browser field editor |
| `INPLACE_EDITOR` | `"inplaceEditor"` | `BString` | Type spec of the inplace editor |
| `CELL_EDITOR` | `"cellEditor"` | `BString` | Type spec of the cell editor |
| `TARGET_TYPE` | `"targetType"` | `BString` (a TypeSpec) | Target type of an ORD chooser; `"baja:IDirectory"` gives a folder-only picker |
| `UNIT_CONVERSION` | `"unitConversion"` | dynamic enum over `BUnitConversion` (`none`/`metric`/`english`) | Unit SYSTEM for display; `none` = no conversion (not a conversion factor) |
| `REALMS` | `"realms"` | `BString` | Semicolon-separated realm names (see `BStation`) |
| `SHOW_UNITS` | `"showUnits"` | `BBoolean` | Numeric: display the unit |
| `SHOW_SEPARATORS` | `"showSeparators"` | `BBoolean` | Numeric: separator every 3 digits (10,000 vs 10000) |
| `FORCE_SIGN` | `"forceSign"` | `BBoolean` | Numeric, radix 10: always show `+`/`-` |
| `ENCODER_FILE` | `"encoderFile"` | ORD string | `BComplex`: persist the child slots to a different `BIDataFile` |
| `MAX_OVERRIDE_DURATION` | `"maxOverrideDuration"` | `BRelTime` | Control point or sysInfo facets: longest override allowed |
| `NAMESPACE` | `"namespace"` | `BString` | Entity queries: default namespace for tags and relations |
| `SECURITY` | `"security"` | `BBoolean` | Slot is security-related; its changes go to the security history (4.9+) |

**Not `BFacets` keys** (an older card listed them): `editorTemplate`, `editorClass`, `editorArgs`, `editorColumns`, `editorRows`, `nullText`, `format`, `icon`, `help`, `category`, `history`, `alarm`, `trended`, `locked`, `persistent`, `sparse`, `summary`. The framework gives them no meaning; a facet with one of these names is read only by code that looks it up itself.

**Override limits are a facet:** `maxOverrideDuration` is a facet of a control point (or sysInfo), not a slot. Read
`facets` for it: a BQL select of an unknown column returns `NULL`, not an error, so
`select maxOverrideDuration` looks like a point with no value. In one audit 30 of 30 power and setpoint points
held only units, precision, min and max in `facets`. `[ev: issue #902]` (retro R7 ΔK12)

**Factory methods** (all `static` on `BFacets`; a `BFacets` is immutable, so every "change" returns a new instance):
- `make(String key, BIDataValue value)` (plus `boolean` / `int` / `long` / `String` value overloads); `make(String[] keys, BIDataValue[] values)`; `make(Map<String, ? extends BIDataValue>)`; `make(String encoding)`
- `make(BFacets orig, String key, BIDataValue value)`, `make(BFacets orig, BFacets toAdd)`, `makeRemove(BFacets orig, String key)` / `makeRemove(BFacets orig, String[] keys)`
- `makeNumeric(BUnit unit, int precision)` — the numeric convenience (also `makeNumeric(int precision)`, `makeNumeric(BUnit, int precision, double min, double max)`, `makeNumeric(BUnit, BNumber min, BNumber max)`). There is **no** `makeDouble`.
- `makeInt(BUnit unit, int min, int max)` (also with a trailing `int radix`, `makeInt(BUnit)`, `makeInt(int min, int max)`)
- `makeBoolean(String trueText, String falseText)`
- `makeEnum(BEnumRange range)`

**`@Facet` syntax (slotomatic):** `name` is a Java constant expression and `value` is a Java expression, so a string value carries escaped quotes. [ev: retro n4-course-build-deps-permissions-signing Δ6]

```java-pseudo
@NiagaraProperty(name = "destinationFolder", type = "BOrd", defaultValue = "BOrd.make(\"file:^\")",
  facets = @Facet(name = "BFacets.TARGET_TYPE", value = "\"baja:IDirectory\""))     // folder-only picker
@NiagaraProperty(name = "excludedHistoryIds", type = "BOrdList", defaultValue = "BOrdList.NULL",
  facets = @Facet(name = "BFacets.MULTI_LINE", value = "true"))                    // one ORD per line
@NiagaraProperty(name = "enabled", type = "boolean", defaultValue = "true",
  facets = { @Facet(name = "BFacets.TRUE_TEXT",  value = "\"%lexicon(<module>:enabled.value)%\""),
             @Facet(name = "BFacets.FALSE_TEXT", value = "\"%lexicon(<module>:disabled.value)%\"") })
```

Check the card after a Niagara upgrade: `toolbelt/check-facets-card.sh types/logic-authoring.md <BFacets.java>` diffs the Constant and Key columns against the source in declaration order; `tests/check-facets-card.bats` pins it to the 4.15.6.20 list.

**Rule:** build facets only with the factory methods above (the `BFacets` constructors are private). For a slot projection, use `getSlotFacets()` (see `types/logic.md §Tridium rt idioms`) to apply config-slot facets to outputs once rather than hardcoding them per output. `[ev: retro module-hardening-reference-cards-deltas Δ1]`

## Logging a point to history `[ev: corpus B804]`

- **`BHistoryExt` IS a point extension** (`extends BPointExtension`), not a service or component child. Drop it as a child of a `BControlPoint` (e.g. `BNumericPoint`); it intercepts `onExecute` and records the point's value on every applicable event. `[ev: corpus B804]`
- **Interval vs COV** — `BIntervalHistoryExt` records on a timer (default 15 min; configure `interval`); `BCovHistoryExt` records on Change-Of-Value above a `changeTolerance` deadband. Pick COV for setpoints and slow-moving analog values that change infrequently; use Interval for continuous telemetry where a regular time-series is required. `[ev: corpus B804]`
- **`BHistoryConfig` capacity + `fullPolicy`** — `capacity` is the ring-buffer depth (record count, not bytes); `fullPolicy` is `roll` (overwrite oldest, default) or `stop` (reject new records when full). For an always-running production module, use `roll` so the history never silently stops accumulating. `[ev: corpus B804]`
- **One ext per logged slot** — attach exactly ONE `BHistoryExt` child per logged slot; two extensions on the same point log duplicate records and double the storage cost. `[ev: corpus B804]`
- **Changing a shipped history's record type or interval splits it.** When a non-empty history's config changes
  `recordType` or `interval`, the database RENAMES the old records to `<name>_cfg0` (then `_cfg1`, …) and creates a
  new, empty history under the original name (vineflower history-rt 4.14.0.162
  `javax/baja/history/db/HistoryDatabaseConnection.java:194-221`, `com/tridium/history/db/LocalDbConnection.java:213-238`;
  4.15 not verified). Every trend and dashboard reading `<name>` then starts from zero, and the old data sits
  under a name nobody reads: never change a shipped interval default without a migration note. `[ev: retro devguide415-horizons-authoring-security Δ3]`
- **A custom record's byte layout is yours to version: the station never notices it changed.** A module upgrade
  that keeps the history config reopens the same history and appends to it, old records intact. A changed
  `doRead`/`doWrite` gives no `_cfg0`, no error and no log row: a new trailing field read `0` from every older
  record (seen live on 4.14.0.162, module 1.0 to 1.3). From the first release, write a layout version first in
  `doWrite` and branch on it in `doRead`, or ship a new record type in a new history; never insert a field before
  an existing one.
  `[ev: corpus B1462 §1462.10]`
- **A history extension records nothing until enabled.** `enabled` defaults false with DEFAULT_ON_CLONE (flags 64,
  `javax/baja/history/ext/BHistoryExt.java:119`, same copy), so a palette-shipped ext is dead until commissioning
  enables it or code calls `setEnabled(true)`; a Paste Special copy also arrives disabled with an empty History
  Name (corpus B1257 row L10.20, §1257.10). `[ev: retro devguide415-r2-control-alarms-schedules Δ3]` `[ev: retro n4-course-parity-observability-horizons Δ5]`
- **Keep `historyName` a script** (default `%parent.name%`, same file `:122`): a literal name collides on a copy,
  because a copy resolves the same string; the station adds no suffix (`resolveHistoryName` is a pure format,
  `javax/baja/history/ext/BHistoryExt.java:516-519`; the "NumericWritable1" of the help,
  `Histories/aHistoryNames.txt:7-9`, is the point's own slot name, which the Workbench makes unique when it adds or
  pastes the point `[INFER]`); never rename a history from the History space (it splits too, corpus B1324 row 9).
  The six rules of the history id: `### History identity` below. `[ev: corpus B1485 §1485.4, §1485.7 row 6]`
- **Two lints read this:** `toolbelt/lint-history-literal-name.sh <src-root>` WARNs a literal `historyName`:
  `setHistoryName(BFormat.make("Boiler"))` in Java, or a `<p name="historyName" v="Boiler"/>` line of an XML, bog or
  palette file the module ships, when the text holds no `%`; a copy then resolves the same id and the second one
  faults. `toolbelt/lint-history-id-from-name.sh <src-root>` WARNs a `BHistoryId.make(` built by concatenation from
  `getName()`, `getDisplayName()`, a slot path or a variable named like a name, in a class with no `BHistoryId`
  property that stores the id: an id built from a name changes with the name, and imports and exports key on it. A
  `history-name-ok: <reason>` or `// history-id-name-ok: <reason>` comment on the line above waives a row (an id derived
  from a name by design, a fixture of the duplicate-id fault). One class, no data flow; a template (`.ntpl`) is not
  opened. `[ev: issue #1302]` `[ev: corpus B1485 §1485.4]` `[ev: corpus B1485 §1485.6]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/history.txt:20`: a history is identified by its source
  device name plus its history name (`BHistoryId`), so a literal name repeats the id (`lint-history-literal-name`) and
  an id built from a component name moves with it (`lint-history-id-from-name`). Not documented by Tridium: the
  `Duplicate history id` fault on enabling.
- **Size it:** `capacity` defaults to 500 records (`javax/baja/history/BHistoryConfig.java:93`, same copy) — at a
  15 min interval that is about five days; set it for defrost and compressor trends.
- **On the history of a station totalizer leave Min and Max Rollover unspecified.** The delta view treats a lower
  value as a rollover only when a maximum is specified (vineflower history-rt
  `com/tridium/history/DeltaCursor.java:105-114`, read in 4.14.0.162 only). A station totalizer never wraps on its
  own, so with a maximum every reset (`resetTotal`) and every fall-back to the last save after a power cut becomes a
  false spike: 1000 to 0 with a maximum of 999,999 gives +998,999, and 1000 to 950 gives +999,949. With no maximum the
  same two events give -1000 and -50: read a negative delta as "a reset or a loss happened here". Set Min and Max only
  for a field meter counter that really wraps. The spike is computed from the formula, not measured on a station
  [INFER] (gap B1478-G4). No lint checks this yet. `[ev: corpus B1478 §1478.4]` `[ev: corpus B1324 row 10]`
- **Capacity × interval must cover the window a view reads:** a dashboard view of N days (run hours, a chart) needs
  `capacity` × `interval` ≥ N days (500 records at 5 min hold 42 h, not 7 days). Check it for every history a view
  uses, raise `capacity` or move the view to a longer interval, and say so when a window is not covered
  (`types/dashboard.md` § Charts on an HMI). `[ev: issue #911]` (retro R9 ΔB3)
- **Readers use `out.value`** in BQL, not the `out` display string; units and min/max facets on the point give the
  implied tags `h4:minVal`/`maxVal` for free on 4.14.0.162 and 4.15.6.20, and `n:qudtUnit` on 4.15 and later only
  (read on 4.15.6.20; 4.14.0.162 has no such tag) (corpus B1256 §1256.2, §1256.6). `[ev: corpus B1488 §1488.4]`
- **CSV export needs no servlet code:** the stock `…|view:file:ITableToCsv?fileName=<name>` ORD view downloads any
  table, a history query included (devguide 4.15.6.20 `servlets/exporters.txt:24`).
- **A history ext cannot sit on a custom `BComponent`:** `BPointExtension.isParentLegal` accepts only a `BControlPoint` (control-rt vineflower `javax/baja/control/BPointExtension.java:64-66`), and the typed exts narrow it further (`BNumericIntervalHistoryExt` → `BNumericPoint`, history-rt vineflower `javax/baja/history/ext/BNumericIntervalHistoryExt.java:78-80`). Log a custom component's value through a point linked to it [INFER].

### History identity: six rules for a module that adds, copies, renames or drives history extensions

Read on 4.14.0.162 (the classes are identical in 4.15.6.20 by bytecode); no station was restarted, so each timing
below is by code reading until the live check of gap B1485-G1 runs. `BHistoryExt` is
`javax/baja/history/ext/BHistoryExt.java` of history-rt. `[ev: corpus B1485 §1485.1]`

1. **The id is stored, not computed.** It is `/<station name>/<historyName pattern formatted against the extension>`,
   written to `historyConfig.id`; everything that asks for a point's history id reads that stored value
   (`BHistoryExt.java:516-519,572-575`). `%name%` is the extension's own name and `%parent.name%` the point's `[INFER]`.
   Check: the History Ext Manager's id column, or the extension's `historyConfig.id` on the property sheet.
2. **A rename resolves later.** Renaming the point, a folder above it, or the extension changes nothing at once: the open
   history keeps its old id. The pattern is resolved again at the next start of the extension (on a JACE a reboot),
   when `enabled` goes false to true, when `historyName` is edited, or by the `updateHistoryId` action
   (`BHistoryExt.java:264-275,307-309,320-325,685-692`). If the new id is free, the existing history is renamed in
   place with its records; it splits only when the target id is already held, or when someone renames it in the
   History space. A disabled extension waits for the day it is enabled. Check: after the rename the id column still
   shows the old name; run `updateHistoryId` and it shows the new one.
3. **A move restarts the extension.** The component and its handle stay; the extension stops and starts, so a pattern
   with a literal or `%parent.name%` keeps the id, and a pattern that names an ancestor (`%parent.parent.name%`)
   renames the history at once (`BHistoryExt.java:567-575`). Check: the id column right after the move.
4. **A copy arrives disabled with no id.** `enabled` and `historyConfig.id` are default-on-clone, so a Paste Special
   copy collides with nothing until someone enables it; then a second extension that resolves the same id (a literal
   name, or the same point name in another folder) goes to fault `Duplicate history id: <id>` and writes nothing
   (`BHistoryExt.java:595-613`). The Workbench Duplicate command is read as the same copy `[INFER]`. Check: the
   extension's status and fault text, and an empty History Name in the Ext Manager before it is enabled.
5. **A delete leaves the history orphaned for good.** Nothing in the station removes it; it stops growing and keeps its
   disk space and its place in the history limit. A new extension that resolves the same id adopts it, only when it is
   enabled, has the same record type and has the same interval; with another type or interval the old data is renamed
   `<name>_cfg0` and a new history starts under the old name (`BHistoryExt.java:593-633`;
   `javax/baja/history/db/HistoryDatabaseConnection.java:194-222`). Check: the History space still lists the
   history after the delete; after the new extension is enabled, its id column and the record count.
6. **An import descriptor stores the remote id.** A Supervisor's import descriptor uses the one stored id both to ask
   the JACE and to name the local copy; when the JACE resolves a new name, the descriptor faults at every run, and the
   local history keeps its old records and gets none new (`BHistoryExt.java:685-692`;
   `com/tridium/nd/history/BNiagaraHistoryImport.java:92-107`). Check: the descriptor's status after the JACE
   resolves, and the History space of the Supervisor.

The decision comes before the rename: if a consumer (import, export, chart, PX binding) keys on the id, set
`historyName` to a literal equal to the stored name first, then rename; if the ids should follow, rename, run
`updateHistoryId` the same day, and re-point the consumers. Never create a new point with the old name before the old
one resolved. A template upgrade restores the extension and its id under the conditions of rule 5
(`types/distribution.md` § Upgrading a deployed template). `[ev: corpus B1485 §1485.2 to §1485.6, §1485.9]`

## Slot types for externally written values `[ev: corpus B823]`
When a value is written by an EXTERNAL client (oBIX/write-server, the -ux servlet, a fox/BajaScript client), the slot
TYPE decides whether the write is even possible and whether it lands safely. Pick by value class: `[ev: corpus B823]`

| Value class | Recommended slot | Flags | How it is written externally | Audit path | Anti-pattern |
|---|---|---|---|---|---|
| numeric setpoint / config | plain `double` (if oBIX writes it) — or `BStatusNumeric` ONLY when the status must display | `SUMMARY\|OPERATOR` | `double`: oBIX bare `<real val="..">`. `BStatusNumeric`: the WRAPPED body `<obj is="…:StatusNumeric"><real name="value" val=".."/></obj>` (LIVE-verified) — NEVER attr-only `<obj … val>` (200 but writes 0.0); OR the servlet `POST /api/setpoint`; OR an OPERATOR action | servlet `auditLog` / write-server audit / a Niagara event when via an action | a bare `BStatusNumeric` written by external clients → the silent-zero footgun `[ev: corpus B823]` |
| timing / delay | `BRelTime` | `SUMMARY\|OPERATOR` | oBIX `<reltime val="PT..S"/>` | as above | a `double` seconds field that skips the reltime unit `[ev: corpus B823]` |
| switch / on-off | `boolean` | `SUMMARY\|OPERATOR` | oBIX `<bool val="true">` | as above | a `BStatusBoolean` (complex) written bare → "Cannot translate" `[ev: corpus B823]` |
| mode / HOA | today `double` 0/1/2 written as `<real>`; for future modules a **FROZEN enum** (`BFrozenEnum` via `@NiagaraEnum`/`@Range`, e.g. a `BHoaMode` auto/hand/off = 0/1/2) carries its range INTRINSICALLY — no explicit facet needed | `SUMMARY\|OPERATOR` | `double`: `<real val="2"/>`. FROZEN enum: renders `<enum val="hand" display=… range=…/>` and decodes `<enum val="hand"/>` with NO explicit `BFacets.RANGE` — the encoder (`ObixUtils:358`) and decoder (`ObixDecoder:184/245/333`, `setFromVal`) fall back to the value's `getRange()`. A DYNAMIC enum is the only case that needs an explicit range facet. The `@Range` tags need `module.lexicon` keys (SP6 known set). `[ev: corpus B828]` | as above | a `double`→enum switch is a LOSSY retype (OUTAGE) → future modules only; existing RoomPanel modes stay `double` 0/1/2 `[ev: corpus B828]` Carve-out: a FROZEN enum HOA is for an INTERNAL, single-module slot (it self-describes over oBIX); a value LINKED across custom modules stays a plain `double` (see `logic.md` §Linking) — a shared enum forces the cross-module dependency and risks a registry `SEVERE … Missing class` once the owning type is gone (B818: a dangling `<type>` for the never-built `BHoaMode` logged `Missing class for "ModuleA:HoaMode"` on every module reload). `[ev: corpus B828]` `[ev: corpus B818]` |
| button / command | an OPERATOR `@NiagaraAction` | `Flags.OPERATOR` | oBIX `<op>` — POST → `BComponent.invoke` under `OPERATOR_INVOKE`, arg from `<real>`/`<bool>` `[ev: corpus B822]` | the Niagara invoke event (attributed) | a `HIDDEN` action (0 oBIX exposure) or a boolean "pulse" slot |

**The rule:** a slot that EXTERNAL clients write is **either a SIMPLE value or has an ACTION — never a bare complex
property.** A bare complex (`BStatusNumeric`/`BStatusBoolean`/`BStatusEnum`) either rejects the write ("Cannot
translate") or, via the wrapped-`obj` shorthand, silently writes a DEFAULT (the live silent-zero: a setpoint set to
0.0 on a 200 OK). If the status MUST be displayed (so the slot has to be complex), expose an `OPERATOR` action that
writes it, or accept the exact wrapped-`obj` contract in the client — never leave a bare complex OPERATOR property as
the write target. `[ev: corpus B823]`

**Cleaner alternative — now PREFERRED `[CERT-live]` (B826-G1/G2 CLOSED):** the child ORD `…/setpoint/value` is NOT
advertised (the agent collapses the struct to a leaf `<real>`) but IS structurally resolvable
(`BStationLobbyAgent.decodeSlotPath`) — and the façade DOES serve it: a GET returns `200 <real … writable="true"/>` on
BOTH the RoomPanel and the Room (B826-G1, record §8 `b4e6d8a4f`), and a bare `<real val="N"/>` PUT to it writes AND
propagates to control in ~1.5 s (B826-G2, record §9 `f99f2e45b`), via the nested-child bubbling path (B825 §825.3, now
live-proven end-to-end). So the child bare-`<real>` is a `BSimple` write with NO silent-zero hazard, and is the
PREFERRED external write for a `BStatusNumeric`; the wrapped-`obj`-to-parent-slot form (B825) is the proven FALLBACK.
Rule: **a complex property is writable externally through its child leaf ORD (bare `<real>`); the parent slot needs the
wrapped `<obj>` and carries the silent-zero hazard.** `[ev: corpus B826]` `[ev: corpus B825]`

**Propagates through links? YES, synchronously (mechanism settled by [Block 825]):** an external write that lands as a
TOP-SLOT REPLACEMENT (an oBIX wrapped `<obj>` PUT, the servlet, or fox — all decode into a detached copy then
`parent.set(slot, copy)`, `ObixUtils.java:543/:558`) fires the slot's outgoing links SYNCHRONOUSLY on the writing
thread (`SlotKnobs.propagate:31-46`, <1 ms). So a write to the façade SOURCE (`Cuarto1/setpoint`) propagates to the
control TARGET (`Room_1/setpoint`) in <1 ms — the read-back "settle" is the READER's poll cadence (~1 s a
control-slot poll / ~6 s the dashboard poller), NOT a propagation delay. Rule: an external write must land on the slot
the control READS (or its link SOURCE), or on an action — a write to a display-only mirror with no link, or to the
link-TARGET side (which the next source propagation overwrites, B816 §816.2), does not move the plant.
`[ev: corpus B823]` `[ev: corpus B825]` `[ev: corpus B823]`

**Overlap caveat:** if the written slot is a link TARGET (driven BY a link, not a source), the external write is
EPHEMERAL — the next propagation overwrites it (B816 §816.2). Confirm write-source vs write-target before relying on
the write sticking. `[ev: corpus B816]`

**`BRelTime` wire encoding is raw milliseconds, NOT ISO-8601:** `BRelTime.encodeToString()` emits `String.valueOf(millis)` — a plain decimal integer. This is ASYMMETRIC with `BAbsTime`, whose `encodeToString()` emits ISO-8601 with an offset (`2026-10-24T10:00:00.000-06:00`, or `Z` for UTC; baja vineflower `javax/baja/sys/BAbsTime.java:669-704`). An external client (oBIX/REST/JSON) receiving a `BRelTime` value must explicitly convert: divide by 1000 for seconds, by 60000 for minutes, etc. Never assume ISO-8601 duration format (`PT30M` etc.) from a `BRelTime`. When exposing a duration slot to external clients, document the unit in the slot's facets or in the API contract. `[ev: retro module-hardening-reference-cards-deltas Δ6]`

[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/sys/Flags.txt:30-34` defines `OPERATOR` as a slot
security level, inherited by the children of an operator `BStruct`. That flag does not specify a write action.
The following check is a kit rule for exposing a write path, not a requirement of the flag itself.
`toolbelt/lint-ext-writable-shape.sh <src>` flags the anti-shape (an OPERATOR complex property with no `@NiagaraAction` whose body writes the slot). The exemption is per-slot: action `x` maps to `doX()` (B831-G1 convention); a `doAckAlarm` body writing `alarmAck` must NOT exempt `faultReset` — the write-target must match the OPERATOR slot being checked. The adapter→pure follow uses the `B<Pure>` naming pair only (prepend `"B"` to the pure class name). `[ev: retro campaign9-ext-writable-shape]` `[ev: retro campaign10-ext-writable-per-slot]`

## Control model limits and design patterns `[ev: retro control-model-limits-live-commissioning]`

### Split / sequenced-unit pattern (fan-first, reverse shutdown) `[ev: retro control-model-limits-live-commissioning Δ1]`

The `BEvaporatorUnit` model is **refrigeration-shaped** (valve-first: open the expansion valve, then start the fans, then call compressors). A split A/C unit or fan-coil unit is the **opposite**: fans must start BEFORE the compressor, and the compressor must stop BEFORE the fans (fan outlasts the compressor to clear residual heat).

**Pattern:** build a wire-sheet sequencer in the Niagara station (not in code): use timed gates and comparators (`COMPdelay`, `FANruns`) to: (1) prove fans are running before enabling the compressor, (2) stop the compressor N seconds before stopping the fans. This cannot be done through the `BEvaporatorUnit` slots — it requires a standalone sequencer component or a parallel override relay. State this in the module design up front so the integrator knows they need the sequencer.

**Multi-stage by demand = per-stage thresholds:** to stage two units by temperature, define per-stage setpoints/differentials. The second stage's differential must be DERIVED from the first (via `Add`/`Subtract` kitControl blocks linked into the second stage's `diffUp`/`diffDown`) so operator edits to the first stage automatically propagate — never hardcode the second stage's differential as a constant offset.

### Derived-differential staging `[ev: retro control-model-limits-live-commissioning Δ2]`

- **Pattern:** `stageUpDiff = Add(stage1.evapDifferentialUp, offsetUp)` and `stageDownDiff = Subtract(stage1.evapDifferentialDown, offsetDown)` linked into `EvaporatorUnit2.diffUp`/`diffDown`. The operator only edits the primary stage's band; the secondary tracks it automatically.
- **Anti-pattern:** hardcoding the secondary stage's thresholds. An operator edit to the primary breaks the staging relationship silently.

### Defrost has priority over HOA — there is no disable `[ev: retro control-model-limits-live-commissioning Δ5]`

- **Defrost overrides HOA unconditionally:** while a `BDefrostController` is active (`inDefrost=true`), `applyHoaOutputs` returns early — the HOA setting is ignored. This is by design: defrost must complete to prevent ice buildup.
- **There is no `enabled` slot on `BDefrostController`:** `BDefrostMode` has only `interval` and `schedule` variants (no `off`). "Turn off defrost" requires a code change (add a `defrostEnable` slot) or an out-of-band relay OR to keep the valve open.
- **Integrators must know this upfront:** a "keep the valve open" requirement during defrost cannot be solved through HOA. The options are: (a) add a per-evaporator `defrostEnable` slot to `BDefrostController`/`BEvaporatorUnit` (code change); (b) use an out-of-band valve OR relay; (c) gate the defrost schedule to never fire when the operator needs the valve open.
- **Relay-OR trap:** feeding a multi-state `valveMode` (double 0=auto/1=on/2=off) directly into a boolean `Or` block converts `!=0` to `true`, so BOTH `Encender(1)` AND `Apagar(2)` force the valve ON. Always use `Equal(valveMode, 1)` to isolate the ON state.
- **This is the concrete instance of the general rule:** every output with an HOA needs an explicit precedence matrix, and a field wire-sheet bypass like the one above is a requirements signal, not a workaround to leave in place — see `types/logic.md` "RT control logic" § HOA precedence contract and `types/issues-and-gotchas.md` §J1. `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ4]`

## Cross-field invariants and transient-flag recovery `[ev: retro live-commissioning-verification-gaps]`

### Cross-field invariants must be enforced in code or a lint `[ev: retro live-commissioning-verification-gaps Δ4]`

A constraint that relates two or more configuration fields (e.g. `hasDefrost` + `airDefrost` must both be `true` to enable air defrost; `interval` must exceed `duration`) is a **cross-field invariant**. Leaving it ONLY in a code comment is a commissioning hazard: there is no signal when the constraint is violated, and the defect is silent (defrost silently disabled, or defrosts non-stop).

**Enforce at one of these layers (in preference order):**
1. **Code derivation:** derive one field from the other so the invalid combination is structurally impossible (e.g. `airDefrostEnabled = hasDefrost && airDefrost` computed in the engine, not stored separately).
2. **Code rejection:** validate in the `changed()` handler and reset the field to a safe value, logging the reason.
3. **Lint:** add a `lint-config-sanity.sh` rule that detects the bad combination in source or in the live bog via `bog-audit.sh`.
4. **NEVER:** leave it in a comment only. `BEvaporatorUnit.java:182` is the live example — `hasDefrost=false` + `airDefrost=true` silently disabled air defrost on 3 rooms.

### Transient mode flag gating output writers must have unconditional recovery `[ev: retro live-commissioning-verification-gaps Δ5]`

A boolean flag that gates ALL output writers (e.g. `if(inDefrost) return;` at the top of `applyRunCmd` and `applyHoaOutputs`) creates a recovery gap: if the module stops while the flag is `true`, the outputs are left in their last state, and no subsequent code path writes them back because the flag still reads `true` from the stale transient.

**Rule:** any output writer that the module owns must have a guaranteed recovery path that does NOT depend on the flag:
- Clear protection/heater outputs unconditionally in `started()` and/or when the guarded flag is cleared, regardless of the flag's current value.
- The ONLY safe exit for a mode flag is: when the mode ends (e.g. `exitDefrost()`), clear the flag AND drive all guarded outputs to their safe default in one atomic step.
- `stopped()` must NOT be the sole recovery path for a flag that can be `true` when the module stops — `stopped()` deliberately skips output writes in some patterns (e.g. ModuleA's `stopped()` clears `inDefrost` but does NOT write `resistanceOut`), leaving the output stuck ON until the next `started()` + `execute()` cycle.

**Lint:** `toolbelt/lint-recovery-path.sh` FAILs a protection or heat output slot (`*Out`, `*Resistance`, `*Heat`, `*Resistencia`) that a file writes off/safe only inside a method other than `started`/`atSteadyState`/`changed`/`enable`/`start`, with no unconditional write in those methods, behind an `if` or `switch` that reads something else than the slot; with no such condition it WARNs, since the file cannot tell what gates the call. `report-module.sh` runs it on each `-rt` part and relays its FAIL rows; `verify-module.sh` does not run it. It is a grep-level, per-file check: it does not track the transient flag itself, and it does not follow a reset made in a helper that `started()` calls. Review every `if(flagField) return;` guard by hand to confirm an exit path writes the output.

## Authoring a driver `[ev: corpus B810]`

When a module WRITES to a proxy point (a `BBooleanWritable` or `BNumericWritable` that sits above a driver point), follow these rules to avoid silent command loss and stuck relays.

- **Write to `in8`, not `in1`:** Niagara's priority-16 array arbitrates commands; level 8 is the MANUAL/OPERATOR write level (persisted across restarts). Writing to `in1` (supervisor override) can lock out the operator; writing to `in8` is the correct level for our own module's command. (`BBooleanWritable.java:490` — `in8` is the persisted manual level.)
- **`in8` is a local choice, not a guarantee on BACnet:** the winning N4 level is the BACnet `WriteProperty`
  priority, so a device program at priority 1-7 still wins in the device, and panels differ (`in10`/`in16`,
  corpus B846). Never tick a BACnet export priority our module drives (`types/driver-authoring.md` § 11.1).
  `[ev: corpus B1327 §1327.2 C2]` `[ev: retro devguide415-r2-drivers-protocols Δ5]`
- **Choose the input level on purpose, release by setting that input to null, and never repeat a write on a timer to
  make it stick.** The N4 level is the BACnet priority, so pick `in8`, `in16` or an emergency override for a reason
  you can state. To give control back, set that input to null: the driver writes the new winner first and then a NULL
  at the old level (`PointCmd` `clr > 0 && clr != lvl`, `[ev: code docSource PointCmd.java:215-233]`). A neutral value
  (0, off, a "normal" setpoint) gives nothing back: through the `set` action it only rewrites the Fallback
  (`[ev: code docSource WritableSupport.java:261-269]`), and through an input it is a command that keeps its level,
  because only a null input is skipped by the scan `[INFER]`. Do not rewrite an unchanged command every few seconds
  "so it sticks": the Fallback write reaches a BACnet device with no priority, which the device reads as 16, under
  every `InN` the station also drives (`[ev: code docSource PointCmd.java:186-197]`), and a loop hides which level is
  winning. For a field-bus driver let the tuning policy replay a write instead: Write On Start, Write On Up and Write
  On Enabled default true (`[ev: code docSource BTuningPolicy.java:177,206,235]`). A NiagaraNetwork proxy has none of
  the three (false and hidden, `[ev: code niagaraDriver-rt com/tridium/nd/point/BNiagaraTuningPolicy.java:55-59]`):
  a write is sent once, when it is invoked, and nothing replays it `[ev: corpus B1470 §1470.3]`.
  A non-null `fallback` with a linked `in16` on a prioritized BACnet point shares device slot 16 and needs a lab
  check: that effect on a device is not run `[INFER]`. 4.15.6.20 adds an `ignoreFallback` switch that 4.14.0.162 does
  not have `[ev: corpus B1467 §1467.6]`.
  `[ev: corpus B1467 §1467.4]` `[ev: corpus B1467 §1467.5]` It extends the in8 rules at `:1061-1065` and the non-null
  `fallback` rule at `:1095`, the Fallback note at `types/driver-authoring.md:1013-1017` and the tuning-policy flags at
  `types/driver-authoring.md:395-397`. The design-checklist line is in `skill/SKILL.md` (Design checklist item — a
  write to a writable). No lint checks this yet (a periodic handler that invokes `set` or `override`
  without comparing the output first).
- **A pulse source (`BBooleanWritable`) keeps `minActiveTime` = `minInactiveTime` = 0:** a minimum timer holds each
  change of `out` at priority level 6 for its duration (`User/aMinOnMinOffTimes.txt:9-11`; both default to zero). With
  a nonzero timer the release a fallback writes is held at level 6 and the next press reads "masked (6)". A UI may
  name level 6 as a minimum timer. `[CERT-doc]` 4.15.6.20 `guides-clean/User/aMinOnMinOffTimes.txt`.
  `[ev: retro client-e-dashboard-live-check Δ5]`
- **`in1` and `in8` are READONLY link targets (and `in6` on a `BBooleanWritable`):** Workbench refuses a link into a
  READONLY slot (`BNumericWritable.java:47-51,110-115`, `BBooleanWritable.java:47-51,92-96,111-115` in 4.15.6.20).
  Our own code still sets `in8` (rule above); a commissioning note tells the integrator to link logic into
  `in9`-`in16`. `[ev: retro client-e-dashboard-live-check Δ6]`
- **Set a non-null `fallback`:** the `fallback` slot is the value the writable holds when ALL 16 priority levels are null (the relinquished state). (`BBooleanWritable.java:726`: `fallback = newProperty(0, new BStatusBoolean(false, ...))`.) A null `fallback` writes nothing, and what the output does then depends on WHEN:
  1. **While the station runs, the output stays where it is.** An NRIO point whose write value is null skips the write,
     and the image keeps its last bit (`com/tridium/nrio/points/BNrio16WriteProxyExt.java:216-221`, 4.14.0.162
     docSource). This is the case of the 22 field relays: a run-time observation on a running station, not a
     restart. `[ev: corpus B1481 §1481.4]`
  2. **Across a station restart, an NRIO output that nothing writes is sent as OFF or 0 V in the first frame.** The
     module's output image starts at 0 (`com/tridium/nrio/BNrio16Module.java:906-907`), is marked for a forced write
     at start and at steady state (`:915`, `:705-709`), and one thread sends the whole image from steady state plus
     30 s (`com/tridium/nrio/BNrioNetwork.java:1497-1511`, `:1537`). `[INFER]` composed from those lines, NOT
     measured (gap B1481-G2: it needs an IO module). `[ev: corpus B1481 §1481.4]`
  3. **A prioritized BACnet point with a null output sends a NULL with no priority** (the code comment: "no level (=16
     for prioritized points)"), which clears the module's slot 16 on the device
     (`[ev: code docSource BBacnetProxyExt.java:932-946]`, `[ev: code docSource PointCmd.java:186-211]`);
     the device then falls to its own Relinquish Default `[INFER]`.
  4. **With the station stopped, the output follows the module's own comm-loss setting, not the station.** With Enable
     Comm Loss Defaults false (the default) the DOs and AOs go OFF and 0.0 V 8 seconds after communication with the
     controller is lost (`niagara-help/guides-clean/Nrio/NdioBoardIOproperties.txt:20`).

  The advice stands: a writable that drives equipment gets a non-null `fallback` equal to the safe value. The time
  line of a restart (when the first write reaches the field) is in § Output across restart.
- **`writeOnUp=true` (verify it is set):** `BTuningPolicy.writeOnUp` defaults `true` (`BTuningPolicy.java:206`), so a proxy point whose TuningPolicy uses the default is self-correcting — on device-UP it replays the last desired write. If `writeOnUp` is `false`, a write that was issued while the device was DOWN is silently dropped and the relay never receives the command. (`Tuning.java:201-204`.) Do NOT override `writeOnUp=false`.
- **Verify the write landed — read the DOWN/STALE status bit:** `set()` returning normally does NOT mean the device received the command; it means Niagara queued it. Always check the proxy point's `BStatus.isDown()` / `isStale()` bit after a write and surface it via an alarm or a health-status slot.
- **Device-side `relinquishDefault`:** configure the field device's own relinquish-default so the device falls back safely (e.g. valve closed) when the network drops, independent of the Niagara priority array.
- **`pingEnabled` monitor — never disable it:** `<network>/monitor/pingEnabled` is ON by default (`BPingMonitor.java:128`, `newProperty(0, true, null)`); tune `pingFrequency` and `numRetriesUntilPingFail` for prompt DOWN detection instead. A disabled monitor leaves a stale ping-less point UP in Niagara while the physical relay is unresponsive. `[ev: corpus B1348 C1]` [ev: retro devguide415-r3-drivers-integration Δ2]
- **Logic that reads NiagaraNetwork proxy points assumes four things** (4.14.0.162; the five-item checklist with code
  lines is in `types/driver-authoring.md` § 5, "Consuming NiagaraNetwork points"): (1) a link that drops leaves the
  last value with status `down`, so test `status.isDown()` before using it and say what the output does meanwhile;
  (2) `stale` does not come by default (Stale Time 0); (3) values return at the next ping, default 5 min, and an
  import history trigger that fired in the outage is dropped until the next trigger, daily; (4) a write made while
  the link was down is not replayed, because the NiagaraNetwork tuning policy forces `writeOnUp` to false
  (`organized/niagaraDriver/niagaraDriver-rt/vineflower/com/tridium/nd/point/BNiagaraTuningPolicy.java:57-59`), so the
  `writeOnUp=true` self-correction above applies to a field-bus driver, not to a NiagaraNetwork.
  `[ev: corpus B1479 §1479.6]` `[ev: corpus B1470 §1470.3]`

- **Demand-based native-COV subscription via `SubscribeCallbacks`:** when the driver should register a native device COV subscription only while at least one client is watching a space component, subclass `SubscribeCallbacks` (a class with no-op methods, `javax/baja/space/SubscribeCallbacks.java:5`) and set it via `space.setSubscribeCallbacks(impl)`. Override `subscribe(BComponent[] c, int depth)` to register the native subscription when subscriber count goes 0→1; override `unsubscribe(BComponent[] c)` to deregister on 1→0. Use `BComponentSpace.update(c, depth)` for a one-time snapshot (no ongoing subscription). Rule: the framework tracks the subscriber count — one `subscribe()` call per 0→1 crossing, not per individual client joining. `[ev: corpus B408 §408.4]`
- **DDF driver: pick the transaction manager to match device concurrency:** DDF comm splits solicited (request→response) from unsolicited via two SPI managers. **`defaultComm`** (serialized, one-outstanding-at-a-time, `Clock.Ticket` timeout, blocking-queue dequeue) is for devices that cannot handle overlapping requests. **`multipleTransaction`** (tag-correlated concurrent, `Hashtable<tag, requests>` two-level map) is for capable protocols that can pipeline. Wrong pick = poll jams (serialized device overwhelmed by pipelined requests) or framing errors (pipelined device receiving one request at a time in the wrong order). `[ev: corpus B909 §909.1-3]`
- **`BPollScheduler` diagnostics — ONE thread per network, three rate buckets:** `BPollScheduler` runs ONE poll thread per `BDeviceNetwork`, named `"Poll:<networkName>"`. Three rate buckets: fast = 1 000 ms, normal = 5 000 ms, slow = 30 000 ms (defaults). `dibs` stack = immediate first-poll on subscribe (the proxy point is polled once right away before entering the regular bucket). Debugging a non-updating proxy point: (1) check which `BPollFrequency` bucket it is in; (2) check `pollEnabled` on the network's poll service — a `BAbstractPollService` property, not a network one (`javax/baja/driver/util/BAbstractPollService.java:26`, driver-rt vineflower; `types/driver-authoring.md` § 6); (3) confirm the `"Poll:<networkName>"` thread is alive in JVM diagnostics. `[ev: corpus B872 §872.1]`

- **Type-factory hooks: a `BPointDeviceExt` subclass must override three hooks** to tell the framework which concrete types to instantiate for the driver subtree: `getDeviceType()→BMyDevice.TYPE`, `getProxyExtType()→BMyProxyExt.TYPE`, `getPointFolderType()→BMyPointFolder.TYPE`. Pair these with trivial `extends BDeviceFolder` / `extends BPointFolder` subclasses (empty body + generated `TYPE`) — they exist solely to supply a driver-specific concrete `Type` handle; copy them verbatim, no business logic belongs in them. Without these hooks the framework cannot build the driver-specific subtree. `[ev: corpus B955 §955.1]`

- **Discovery learn-entry: discovery jobs `extend BSimpleJob`; each discovered entity is a `B<X>LearnEntry extends BStruct`** (fields: deviceName/deviceId or pointName/pointId/pointType) added to a `HIDDEN|READONLY|TRANSIENT BFolder` held on the job itself. The wb manager reads this transient folder after the job completes and builds the real component tree from it. **Rule:** the learn-entry must carry enough state to reconstruct the full device/point representation at instantiation time — device address, type discriminator, and any runtime-fixed config the wizard dialog cannot infer. `[ev: corpus B955 §955.2]`

- **Async write via `CoalesceQueue`:** `write(Context)` posts an `ASYNC` action (`postWrite`) and returns `true` ("a write is now pending": finish it with `writeOk`/`writeFail`) — NEVER block the engine thread in `write()`. `[ev: corpus B1239 §1239.9]` Override `post(Action, BValue, Context)` to wrap each incoming action as an `Invocation` and route it to `getWriteHandler().postWork(...)`. The handler is a `BWorker` subclass holding a `CoalesceQueue(1000)` backed by a background `Worker` thread; `CoalesceQueue` collapses duplicate-key pending writes that have not yet been sent, so rapid setpoint changes coalesce instead of flooding the wire. This is the canonical "never block the calling thread" write pattern. `[ev: corpus B955 §955.5]`

- **Value-type-agnostic proxy poll:** in `poll()`, inspect `getParentPoint().getOutStatusValue() instanceof BStatusNumeric|BStatusBoolean|BStatusString|BStatusEnum` to select the matching `readOk(...)` overload. The proxy ext MUST be value-type-agnostic — the parent control point owns the output type; never hardcode a single response type in the proxy ext. A hardcoded type forces a specific control point kind, breaks the generic proxy pattern, and produces type errors silently when the parent is a different point type. `[ev: corpus B955 §955.6]`

**Lints (from `verify-module.sh --src` + `bog-audit.sh`):**
- HARD — null `fallback` on an own-module-driven `BBooleanWritable` / `BNumericWritable` (CHECK11 in `bog-audit.sh`): a null fallback writes nothing, so the output stays where it is while the station runs and goes to the module's own state across a restart or a station stop (NRIO: OFF / 0 V), masking the fault; see the `fallback` item above.
- WARN — three restart rows of `bog-audit.sh`, beside CHECK11, for an output of the module linked into a writable
  (a slot absent from the file is read as its code default; none of them fails the run) `[ev: issue #1250]`: CHECK22 a
  `BooleanWritable` with a Min Inactive Time set and Set Min Inactive Time On Start false (the memory of the last state
  is a field, false after a restart, so the first start is not delayed; `BBooleanWritable.java:1229`); CHECK23 a
  writable under an NRIO network whose tuning policy has Write On Start false (the image restarts at 0 and is sent
  whole, so an unchanged command is never put back; inferred, not run: gap B1481-G2); CHECK24 (INFO) a device saved as
  down, for which the up write, not the start write, applies after a restart (inferred, not run: gap B1481-G4).
  `[ev: corpus B1481 §1481.2]` `[ev: corpus B1481 §1481.7]`
- HARD — no `pingEnabled` on the device network / no `tuningPolicies` slot referencing our policy.
- WARN — `writeOnUp=false` on any tuning policy we control (defaults true; explicit false is a hazard).
- REVIEW — synchronous I/O in the write path (a `write()` callback that blocks on device I/O can freeze the engine thread).

**NOTE:** `writeOnUp`, `writeOnStart`, and `writeOnEnabled` all default `true` in `BTuningPolicy` — the DOWN self-correction behavior is ON by default. A fresh out-of-box proxy point is self-correcting: keep Write On Up and Write On Enabled true, and choose Write On Start by rule 6 of § Output across restart.

## Output across restart `[ev: corpus B1481 §1481.8]`

What reaches the field after a station start, for a module that drives outputs through a writable and a proxy point.
The `fallback` item of § Authoring a driver answers "the logic has no valid input"; this section only links to it.
Code lines are in the Tridium source of 4.14.0.162 under `organized/docSource/docSource-doc/extracted`: `driver-rt`
(`Tuning.java`, `BTuningPolicyMap.java`), `control-rt` (`BBooleanWritable.java`), `nrio-rt` (`BNrioNetwork.java`) and
`bacnet-rt` (`BBacnetProxyExt.java`, `PointCmd.java`). The tuning, start and NRIO write code is unchanged in
4.15.6.20 `[ev: corpus B1481 §1481.10]`.

**Time line, from code reading.** Every figure marked [INFER] is a sum of cited lines, not a measurement; the gaps are
B1481-G1 (time and value of the first field write), G2 (NRIO), G3 (the BACnet level left on the device) and G4 (a
device saved as down) `[ev: corpus B1481 §1481.3]`:

- Steady state is 10 000 ms after start (`organized/baja/baja/vineflower/com/tridium/sys/station/Station.java:330-333`).
  Before it no proxy point writes: the point is in the `stop` state (`Tuning.java:516`) and the write path returns
  (`Tuning.java:253`, `:332`) `[ev: corpus B1481 §1481.3]`.
- The start, up and enabled writes are each scheduled 5 s ahead (`Tuning.java:201-217`, `:725`) and served by a
  tuning pass of 200 ms to 20 s (`BTuningPolicyMap.java:185-212`): the start write goes out 5 to 25 s after steady
  state, so 15 to 35 s after Station Started `[INFER]` (G1) `[ev: corpus B1481 §1481.2]`.
- NRIO sends no output frame until steady state plus 30 s (`BNrioNetwork.java:1497-1511`), so 40 s or more after
  Station Started `[INFER]` (G1, G2) `[ev: corpus B1481 §1481.3]`.
- The BACnet proxy's remembered write level restarts at 0 (`BBacnetProxyExt.java:1935`, set at `:966`) and the clear
  step needs a level above 0 (`PointCmd.java:215-216`): the station sends no NULL to the level it used before the
  restart, which leaves it as it was on the device `[INFER]` (G3) `[ev: corpus B1481 §1481.5]`.
- `setMinInactiveTimeOnStart` is false by default (`BBooleanWritable.java:837`), and a `BooleanWritable` keeps its
  last state in a field, `wasActive`, that restarts false (`BBooleanWritable.java:1229`)
  `[ev: corpus B1481 §1481.7]`.

**The eleven rules** (each is from code reading, none measured on a station) `[ev: corpus B1481 §1481.8]`:

1. **Decide the safe state per output, on paper, before choosing settings:** what it does (a) while the station is
   down, (b) in the first minute after it starts, (c) when the logic has no valid input.
   `ORCHESTRATION.md` § 3.b item 16 asks the three at design time.
2. **(c) is the Fallback.** See the `fallback` item of § Authoring a driver; nothing is repeated here.
3. **(a) belongs to the device, not to the station.** NRIO: set Enable Comm Loss Defaults and the per-output values
   (default off: OFF and 0 V 8 s after the controller is lost,
   `niagara-help/guides-clean/Nrio/NdioBoardIOproperties.txt:20`). A BACnet controller: its own program or comm-loss
   feature, because the priority array keeps the last command. Modbus: a device watchdog or a hard-wired interlock.
4. **BACnet Relinquish Default:** set it on the device to the safe value. A point that must hand control back to the
   device is the exception to the `fallback` item (null Fallback, device Relinquish Default); a non-null Fallback keeps
   slot 16 written `[INFER]`.
5. **One level per writer on BACnet.** Keep automatic logic on one fixed level per point, never move it between
   levels, and after an outage read the device's active level (the `priorityArray` facet) on points where operators
   use overrides (the time line above, G3).
6. **Write On Start per point.** The default is true. Keep it true on critical proxy points: outputs whose device may
   have lost its value or that must follow the schedule at once (setpoints, enables); the cost is one write per point 5
   to 25 s after steady state `[INFER]` (G1). On a large network consider false for the other points, because the start
   writes can overflow the write queue (the BACnet guide's advice). `[CERT-doc]`
   `niagara-help/versions/4.15.6.20/guides-clean/Bacnet/bacnet-BacnetTuningPolicy.txt:17`. False also fits where a start-up
   write is harmful. With false, that point gets no write at steady state: after a station restart the device keeps what
   it already holds (on BACnet, the old command in its priority array; its own start value if it restarted too) until
   the command changes `[INFER]`. A device saved as down still gets the up write (rule 7). Never false on NRIO outputs:
   the image restarts at OFF and 0 V (G2).
7. **Write On Up true** on anything that commands (the `writeOnUp` item of § Authoring a driver); after a restart it is
   also the flag that acts for a device saved as down (G4).
8. **Min on and off.** For compressors and motors set Min Active Time, Min Inactive Time and Set Min Inactive Time On
   Start on the `BooleanWritable`, or enforce the delay in the device. With the third one false, the first start after a
   restart is not delayed `[INFER]`. When it is true and Min Inactive Time is above 0, `started()` writes false on In6
   for that time (`BBooleanWritable.java:1016-1036`).
9. **Do not let a start-up value from stale inputs reach equipment:** set `propagateFlags` on the logic so a stale or
   down sensor makes the command invalid and the writable drops to its Fallback (`types/logic.md` LC4).
10. **Overrides:** give the station a `maxOverrideDuration` so no permanent override returns after a restore of an old
    bog; save the station after releasing a long override; after an unclean stop, list the overrides.
11. **Module code:** gate writes to hardware on `Sys.atSteadyState()` and expect the first field write 15 to 35 s after
    Station Started (40 s or more on NRIO), the time line above `[INFER]` (G1, G2).

No lint checks this yet. The one-line version for the fail-safe checklist is in `types/logic.md` LC4.

## A module that keeps data must survive a restore `[ev: corpus B1486 §1486.2]` `[ev: issue #1306]`

A module that writes its own files into the station folder, or encrypts its own files with a keyring alias, loses them
silently at a restore unless it asks five questions. The online backup is a whole-name filter over the station folder,
not a copy of it, and a restore onto another host opens only what the backup re-keyed. Read on 4.14.0.162; a restore
onto another host was not rehearsed (gap B1486-G1).

1. **Is the file's name one no default exclude matches?** The defaults are `*.hdb;*.adb;*.lock;*backup*;console.*;
   config.bog.b*;config_backup*`, each a whole-name glob where `*` matches any run of characters
   (`BBackupService.java:129-158`, name test `:1002-1008`, `PatternFilter.java:56-99`). So `run-backup.json` and
   `mybackup.csv` are in no backup; name the file `<instance>-<name>.json`. Whether the match ignores case was not
   read `[INFER]`. Check: list the module folder and the exclude list on the BackupService property sheet.
   `[ev: corpus B1486 §1486.2]`
2. **Is it outside the four excluded folders?** `history`, `alarm` and `webFileCache` are excluded online, and
   `dataRecovery` too when a DataRecoveryService exists (`BBackupService.java:241-262`). A history or alarm a client
   must keep is exported, not backed up. Check: the folder the file sits in. `[ev: corpus B1486 §1486.2]`
3. **Are passwords `BPassword` values or keyring aliases created exportable?** A station password field is sealed
   with the host keyring, transcoded to the passphrase source at backup and back at install
   (`BBackupService.java:1089-1103`); only keyring entries flagged exportable travel in the file
   (`SimpleKeyRing.java:165`). The key that protects station passwords is created non-exportable and stays on the
   source host (`Aes256PasswordManager.java:197`), while the store passwords of `keystore` and `cacerts` use aliases
   created exportable (`CoreStore.java:29`). A module that encrypts its own file with an alias created the way
   `Aes256PasswordManager` creates its key holds a key that does not leave the host `[INFER]`. Check: the call that
   creates the alias and its exportable argument. `[ev: corpus B1486 §1486.5]`
4. **Is a module-owned encrypted file listed to the operator as "enter again after a restore onto another host"?**
   The file opens only where its key is; the commissioning notes of the module say which values are entered again.
   Check: the notes name each such file. `[ev: corpus B1486 §1486.5]`
5. **Is nothing kept in a `!` folder or in `~daemon`?** The installer cleans `~stations`, `~lexicon` and the platform
   folders it finds in the target, so a file a module keeps there is deleted by a restore
   (`BBackupService.java:779-780`, `:970-977`). Check: no module path starts with a `!` folder or `~daemon`.
   `[ev: corpus B1486 §1486.4]`

`toolbelt/lint-backup-excluded-names.sh <src-root>` WARNs questions 1 and 2 where a name is literal: a string literal
in a class that works on station files whose file name contains `backup`, ends in `.hdb`, `.adb` or `.lock` or starts
with `console.` or `config.bog.b`, and a literal under `file:^^history`, `alarm`, `webFileCache` or `dataRecovery`.
`// backup-excluded-ok: <reason>` on the line above waives a row. A name built at run time is not judged, and a file
that is exported first is not seen. The lab proof of the case question (one file named with `backup` listed or not by
the BackupService page) is open: until it runs, the case is the one inferred part. `[ev: issue #1306]`

## Adding a block icon `[ev: corpus B738 §738.4]`

Every `BComponent` subclass can override `getIcon()` to return a custom icon shown in Workbench's
component tree, property sheet, and palette.

### Directory convention

| Path | Usage |
|------|-------|
| `icons/x16/` | 16×16 raster PNG — the normal Workbench icon size |
| `icons/x32/` | 32×32 raster PNG — high-DPI / larger-format views |
| `icons/<file>.svg` | Single scalable file, replaces both raster sizes |

These are **module resource directories** (bundled into the jar root), distinct from `rc/` which
holds servlet static web assets (HTML/JS/CSS for the `-ux` browser view). Using `rc/icon16.png`
works at runtime because `module://` ORDs resolve any packaged path, but it conflates two different
resource purposes. **Use `icons/x16/` for component icons; use `rc/` for browser assets.**

### Raster icon recipe (two sizes)

```java-pseudo
// Cache in a static final field — NEVER construct per-call (BIcon is not free to build).
private static final BIcon ICON = BIcon.std("myicon.png");
// BIcon.std(fileName) resolves to module://icons/x16/<fileName> (BIcon.java:69-71).

@Override
public BIcon getIcon() { return ICON; }
```

Place `myicon.png` (16×16) in `icons/x16/` and `myicon.png` (32×32) in `icons/x32/`. The
framework automatically picks the appropriate size.

### SVG icon recipe (single scalable file)

When a single vector file is preferred over raster pairs:

```java-pseudo
private static final BIcon ICON =
    BIcon.make(BOrd.make("module://mymod/icons/myicon.svg"));

@Override
public BIcon getIcon() { return ICON; }
```

Place `myicon.svg` in `icons/` (module root, not in a sub-directory). SVG scales to any display
density without separate raster pairs. `BIcon.make(BOrd)` is the path for any non-`icons/x16/`
ORD. `[ev: BIcon.java:40-56]`

### Layered / badge icons

To compose a base icon with an overlay badge (e.g. a small lock for read-only, an alarm badge):

```java
private static final BIcon ICON = BIcon.make(
    BOrdList.make(new BOrd[]{
        BOrd.make("module://mymod/icons/x16/base.png"),
        BOrd.make("module://mymod/icons/x16/badge-alarm.png")
    })
);
```

`BIcon.make(BOrdList)` renders the ORDs as stacked layers (base first, overlay on top).
`[ev: corpus B738 §738.4]`

### Static-final caching rule

A `BIcon` instance must be held in a `private static final` field. Constructing a new `BIcon` on
every `getIcon()` call creates unnecessary object churn and, for SVG/ORD-resolved icons, triggers a
module resource lookup on every call. The `static final` pattern is enforced by the idiomatic
`BIcon.std(fileName)` shorthand, which itself returns a cached instance.

`[ev: corpus B738 §738.4]`

## BSingleton + @NiagaraSingleton + @AgentOn — general agent pattern `[ev: code BLocalAlarmResolver.java]`

When the framework needs an implementation for a given target type (resolvers, providers, search agents), it looks up a registered `BIAgent` via `@AgentOn`. The canonical shape:

```java
@NiagaraType(agent = {@AgentOn(types = {"baja:LocalHost"})})
@NiagaraSingleton
public final class BLocalAlarmResolver extends BSingleton
        implements BIAlarmResolver, BIAgent {

    public static final BLocalAlarmResolver INSTANCE = new BLocalAlarmResolver();
    public static final Type TYPE = Sys.loadType(BLocalAlarmResolver.class);

    @Override public Type getType() { return TYPE; }

    private BLocalAlarmResolver() {}   // private constructor — singleton only

    @Override
    public OrdTarget resolve(BISession session, OrdTarget base, AlarmQuery query) {
        // implementation …
        return null;
    }
}
```

Rules:
- **`extends BSingleton`** — `BIAgent` implementors that have no state extend `BSingleton`; stateful agents that need a lifecycle extend `BComponent` or `BAbstractService` instead.
- **`@NiagaraSingleton`** — tells Slot-o-Matic to emit a `public static final INSTANCE` field next to `TYPE` (devguide `slot-o-matic.txt:427`).
- **`@AgentOn(types = {"module:TypeName"})`** — the target type the framework looks up; multiple targets are an array. Agents are registered on their target types in the module manifest and queried through the Registry (`getAgents(cx).filter(AgentFilter.is(T.TYPE))`, devguide `registry.txt:36-40`); `module.xml` carries `<agent><on type="baja:LocalHost"/></agent>` (alarm-rt `organized/alarm/alarm-rt/extracted/META-INF/module.xml:91-95`).
- **Private constructor + static `INSTANCE`** — enforces single-instance contract; the framework calls `INSTANCE` directly, never `new`.
- **Does NOT appear in a palette** — a `BSingleton` cannot be dropped by the operator; it is registered in `module.xml` only. `[ev: code BLocalAlarmResolver.java]`

## Lifecycle guard contract `[ev: <client-path>/site-a/ModuleA/ModuleA-rt/src/com/angeles/ModuleA/BRoom.java:624-627,754-764; <client-path>/site-a/Compresores/CompPan/CompPan-rt/src/com/angeles/CompPan/BCompressorControl.java:3828-3845]`

Every `changed` / `added` / `removed` override in a `BComponent` subclass must follow the same guard contract:

```java-pseudo
@Override
public void changed(Property p, Context cx) {
    super.changed(p, cx);       // (1) ALWAYS call super FIRST
    if (!isRunning()) return;   // (2) guard — do nothing if not running
    try {
        // (3) business logic here
    } catch (Throwable t) {
        logError("changed", t); // (4) NEVER let an exception escape to the thread that set the slot
    }
}

@Override
public void added(Property property, Context context) {
    super.added(property, context);   // super FIRST
    if (!isRunning()) return;
    // react to the newly added child / link
}

@Override
public void removed(Property property, BValue oldValue, Context context) {
    super.removed(property, oldValue, context);   // super FIRST
    if (!isRunning()) return;
    // tear down whatever added() set up
}
```

`stopped()` inverts the order — cancel tickets FIRST, call super LAST:

```java-pseudo
@Override
public void stopped() throws Exception {
    if (tickTicket != null) { tickTicket.cancel(); tickTicket = null; }
    // release any other resources / clear transient state
    super.stopped();            // super LAST in stopped()
}
```

Summary of the three rules:
1. **`super` FIRST in `changed`/`added`/`removed`**, `super` **LAST in `stopped`** — the framework uses these calls to maintain its own internal state; violating the order leaves the component in a half-initialized or half-stopped state.
2. **`if (!isRunning()) return;`** immediately after `super.*` in `changed`/`added`/`removed` — guards against calls that arrive during start-up or shut-down before the component is fully operational.
3. **Wrap the body in `try/catch(Throwable)`** in `changed` and related callbacks — an `Exception` from `changed` does not kill the thread that set the slot (the engine thread, a Fox circuit thread or a driver thread; `types/logic.md` first bullet): `ComponentSlotMap.fireComponentEvent` catches it and only calls `printStackTrace()` (`com/tridium/sys/schema/ComponentSlotMap.java:770-823`, baja vineflower; corpus B1113), so the rest of the callback is skipped and the trace never reaches the module log. `[ev: <client-path>/site-a/ModuleA/ModuleA-rt/src/com/angeles/ModuleA/BRoom.java:641-648; <client-path>/site-a/Compresores/CompPan/CompPan-rt/src/com/angeles/CompPan/BCompressorControl.java:3838-3844]`
4. **Reject a bad value by reverting it and logging why — never by throwing.** `changed()` runs after the value is
   already set, so a throw does not undo it; write the previous or safe value back and log the reason (the course's
   TLS-version slot: `READONLY` + `HIDDEN` + a reverting `changed()`). [CERT-a] corpus B1416 §1416.4 row d
5. **The guard is load-bearing at start-up:** the engine activates a component's links — and a property→property
   link propagates at once — BEFORE its `started()` (`EngineManager.start`: `activateLinks` → `activateRelations` →
   `started()` → children in slot order → `descendantsStarted()`; [CERT] `com/tridium/sys/engine/EngineManager.java:74-90`,
   `javax/baja/sys/BLink.java:168,214-215`, baja vineflower). So `changed()` can fire for a linked slot before
   `started()`, with the source's decoded `config.bog` value; this is why the `isRunning()` guard and "no scheduling
   or I/O before `started()`" matter. Never rely on sibling start order (N4 starts depth-first in slot order).
   The course instructor guessed the opposite order; the code read wins over a hedged spoken answer.
   `[ev: corpus B1416 §1416.1]` `[ev: retro r8-t9g-lifecycle Δ2]`

### Lifecycle callback contract `[ev: retro module-hardening-failure-modes-deltas Δ2]`

The full lifecycle callback contract for a `BComponent` subclass:

- **`started()` / `stopped()` follow the RUNNING state, not `enabled`.** A station start and a component drop onto a running station fire `started()`; station stop and unmount fire `stopped()` ("called when a component's running state is set to false", `javax/baja/sys/BComponent.java:353-361`, docSource). **Disabling does not call `stopped()`**: a `BAbstractService` subclass overrides `disabled()`/`enabled()`, which `updateStatus()` calls when `enabled` flips (`javax/baja/sys/BAbstractService.java:234-245,466,474,530-540`); a plain component with its own `enabled` slot reacts in `changed()`. [CERT] corpus B1416 §1416.2 (this replaces the earlier "fires on enable/disable" rule; a lifecycle rule names the engine call that fires it). `[ev: retro r8-t9g-lifecycle Δ1]`
- **Start-up logic goes in `started()`, not `stationStarted()`:** `stationStarted()` is called once by the station bootstrap (`com/tridium/sys/station/Station.java:324`), so it never runs for a component dropped into a running station; `started()` runs on every start. [CERT] corpus B1416 §1416.3
- **`save` (bog serialize) does NOT fire `stopped()` / `started()`** — a save writes the component to disk without touching the lifecycle. There is no `saving()` / `saved()` callback.
- **`started()` runs on EVERY start, so it must be IDEMPOTENT.** It may run several times per station session (unmount/remount, a parent's stop/start). Arm timers in exactly ONE place (`started()` only); do NOT use `atSteadyState()` as the sole arm point (see issues-and-gotchas.md §B1).
- **Tear down in `stopped()` — match every acquire in `started()` with a release in `stopped()`:** cancel `Clock.Ticket`s, call `unsubscribeAll()`, release resources. If the acquire path in `started()` is conditional, make the release in `stopped()` unconditional (null-safe cancel).
  - **Order of the release:** timers, then executors with a bounded wait, then subscriptions, every step run even if an
    earlier one threw, `super.stopped()` last. The engine has already set `isRunning()` false and deactivated the
    component's own links before it calls `stopped()`. The reasons, the bound (`ExecutorUtil.shutdown` can hold
    `stopped()` for 20 s) and a tested sequence are in `templates/stopped-cleanup/`. `[ev: issue #1561]`
    `[ev: code EngineManager.java:115-123]` `[ev: code javax/baja/util/ExecutorUtil.java:43-67]`
- **super order:** `super.started()` FIRST; cancel resources BEFORE `super.stopped()` (super LAST in stopped).
- **Veto illegal placement with `isParentLegal`/`isChildLegal`** (both default `true`): a palette drop under the wrong
  parent otherwise goes unnoticed for years. [CERT-a] corpus B1416 §1416.4 row e; `§ Child-tree containers` above.

### Frozen-slot facts the lifecycle depends on `[ev: corpus B1416 §1416.4]` `[ev: corpus B1417 §1417.3]`

All spoken by the course instructor ([CERT-a]) unless a code cite is given.

- **`HIDDEN` is not a lock:** a user can clear `HIDDEN` on a frozen slot at runtime, unlike `READONLY`; if hiding
  matters, re-assert it in a flags-changed callback (B1416 row a; B1416-G2 closed by B1420 §1420.2: veto in `checkSetFlags`, or re-assert from `flagsChanged`).
- **Frozen slots keep declaration order:** the Reorder dialog (and Sort by name) moves only dynamic slots, so declare
  frozen properties in the order the operator should read them (B1416 row c).
- **A frozen action without a `do<Action>()` handler fails the type**, so the component also disappears from the
  palette; Slot-o-Matic never writes the handler (B1417 row j; type-load rule in `types/actions.md` § 1).
- **Compare with the declared default, not a literal:** `((BString) id.getDefaultValue()).getString()` — a literal
  copy drifts from the annotation ("hidden bug", B1417 row k; `Property.getDefaultValue`, `javax/baja/sys/Property.java:50`).
- **A default whose type differs from the declared type compiles and fails at runtime:** an `int` property with
  `defaultValue = "false"` throws `ClassCastException` when read (B1417 row l, child gap B1417-G4); Slot-o-Matic
  copies `defaultValue` verbatim (see `types/logic.md` § Regenerating slots) [INFER for the mechanism].

## Wire-sheet placement of code-created components `[ev: corpus B1172]` `[ev: retro ws-placement]`

A component a module adds from code (`parent.add(name, child)` in a sync action, `started()` seeding,
an inventory builder) has no `wsAnnotation` slot, so the wire sheet gives it an in-memory diagonal
stagger (`+4`, wrap to 2, width 8, `WsController.java:398-405`) — every sibling created that way lands
on the same diagonal and overlaps. Place it yourself:

- **Grid, stable index:** compute `p,q` with the Baja-free `WsGrid` of `templates/kit-common` (kitCommon-rt,
  the kit's one copy; a module that ships kit-common imports it, any other copies it into its rt package;
  `WsGrid.standard()` = 8 columns, 14×10 cells, margins 3, width 8). Index
  by the child's row in the STABLE data order (seed table, inventory row), not the add order, so a
  re-sync that creates one missing child puts it in its own cell.
- **Row spacing from the SUMMARY count, not a fixed 10:** a glyph is 2 + visible SUMMARY slot bars + 1
  wixels tall (B1194 §1194.8), so `standard()`'s 10 only clears children with up to 4 SUMMARY slots. For
  taller children use `WsGrid.forSummaryCount(n)` with `n` = the largest SUMMARY count among the children
  it places: row spacing `rowSpacingFor(n)` = max(10, 2 + n + 1 + 3), the same 3-wixel gap `standard()`
  leaves under a 4-bar glyph. A 22-SUMMARY facade (DashboardFord `BVavPanel`, 25 wixels) gets 28; with 10
  its rows overlap. Pin `n` in the module's pure test against the facade's SUMMARY slots, so a new SUMMARY
  slot that outgrows the spacing fails a test instead of the wire sheet. `[ev: retro ws-row-spacing Δ1]`
  `rowSpacingFor` rejects `n > WsGrid.MAX_SUMMARY_COUNT` (591, no row fits the sheet) with `IllegalArgumentException`. `[ev: retro n4-course-sample-check-precision Δ5]`
- **Add if absent, READONLY, never re-place:** Workbench adds the slot with flags `1` = `Flags.READONLY`
  only when it is absent and otherwise `set`s it (`WsController.java:189-200`). A module does the add half
  only — an existing annotation is the user's layout and is never overwritten:

  ```java-pseudo
  if (child.getProperty("wsAnnotation") == null)
    child.add("wsAnnotation", BWsAnnotation.make(GRID.p(i), GRID.q(i), GRID.width()), Flags.READONLY);
  if (parent.getProperty(name) == null) parent.add(name, child);
  ```

  (`javax.baja.util.BWsAnnotation`, `javax.baja.sys.Flags`.) Annotating before the parent `add` stores the
  child with its position in one add (B1172 §1172.5). A bare `add("wsAnnotation", …)` with no exists-check
  fails on a child that already carries the slot (the name is taken) and omits the READONLY flag Workbench
  uses (the my-module `BChiUpMonitor.ensureUps` shape, safe there only because it annotates brand-new children).
- **Stay inside the sheet:** the sheet clamps `p+w` / `q+h` to `BWsOptions` maxWidth / maxHeight (default
  600) at display time; `WsGrid` clamps the same way and `fits(i)` reports a cell that had to be clamped.
  More children than one sheet holds belong in sub-folders, not a clamped pile.
- **Frozen children need a position too:** a `@NiagaraProperty` of a component type (a service holding fixed
  children, such as 10 transmitters with 5 sensors each) gets no `wsAnnotation` from the framework either, and
  Workbench stacks the lot on the diagonal; the `add(` rule above never sees them (a build passed
  `lint-ws-placement` clean while a station showed ten stacked transmitters). Place them where the type starts, with
  the same add-if-absent, READONLY, never-re-place rule, in slot order, and descend into the children that hold
  frozen children of their own:

  ```java-pseudo
  // started() or stationStarted() of the type that holds the frozen children
  BComponent[] kids = getChildComponents();                  // slot order
  for (int i = 0; i < kids.length; i++)
    if (kids[i].getProperty("wsAnnotation") == null)
      kids[i].add("wsAnnotation", BWsAnnotation.make(GRID.p(i), GRID.q(i), GRID.width()), Flags.READONLY);
  ```

  `[ev: retro wymx-planta3-module Δ5]`
- **Advisory lint:** `toolbelt/lint-ws-placement.sh` WARNs a method that adds a freshly created component
  (`new B…()`, `create(…)`, `newInstance(…)`) and never mentions `wsAnnotation` / `BWsAnnotation` / `WsGrid`
  (WSP1), and, as WSP2, a type extending `BComponent`, `BAbstractService` or `BFolder` that declares a frozen
  property of a component type (`@NiagaraProperty(type = "B…")` or `newProperty(…, new B…(), …)`) and mentions
  none of those words anywhere in the file: one row per type, at its first such property. Value types, primitives
  and `<module>:<Type>` specs are not read, a driver-framework base (`BNNetwork`, `BNDevice`, …) is skipped, and a
  `B…` enum or struct property type is not told from a component, so the reviewer confirms the row.
  `[ev: retro wymx-planta3-module Δ5]`

### Relayout of existing nodes — collision-checked, real heights, links and the user's layout kept `[ev: issue #1353]`

The add-if-absent rule above never re-places a node, so a node an older sync created (before placement existed, or on
an older grid) stays on Workbench's diagonal for good, and a relayout action that places by index puts two blocks in
one cell. A relayout of the nodes the module created follows these rules. Under `templates/ws-placement/`:
`WsRelayout.java` is the Baja-free planner (pure test `WsRelayoutTest`), `WsRelayoutRun.java` the Baja-free runner (plan,
`setAnnotation` per move, log; pure test `WsRelayoutRunTest`), `BajaWsSheet.java` the Baja adapter (reads every child's
`wsAnnotation` and SUMMARY slots, sets or adds the annotation), and `station-test/BWsRelayoutLinkTest.java` the station test
that a real node keeps its links.

1. **Real size per block:** height = 2 + SUMMARY slots + 1 wixels (`WsRelayout.mine(name, p, q, w, summaryCount)`;
   `[ev: corpus B1194]`), width from the annotation; the grid's row spacing is `WsGrid.forSummaryCount(n)` for the
   tallest block.
2. **Occupancy of ALL siblings** before placing: the rectangle of every module-created, foreign and user node, with a
   1-wixel margin. A taken cell sends the block to the next free cell of the one grid. A node the module did not
   create is never moved; it only occupies space.
3. **Every module-created node is reviewed**, also those of older syncs and older grids. A block that no free cell can
   hold is left where it is and logged (`Plan.unplaced()`), never stacked.
4. **The user's layout stays:** a block that collides with nothing and is not on Workbench's default diagonal (`p == q`,
   2 + 4k, width 8; `[ev: code WsController.java:398-405]`) is not moved, whichever grid it sits on. Only an overlapping
   block or one still on the diagonal moves, so a block of an older grid that collides with nothing stays too.
5. **Move only by `set("wsAnnotation", BWsAnnotation.make(p, q, w))`** (the READONLY flag stays): the component, its
   handle and every link into and out of it survive. Never remove, re-add or rename a node to move it; the links
   that target it go with it. `lint-ws-placement` row WSP3 flags a method that sets positions and both removes and adds.
6. **Run it automatically**, once the station is steady (`atSteadyState()` of the type that owns the sheet, not
   `stationStarted()`, where siblings may not exist yet) and after every sync, and keep the manual action:
   `BajaWsSheet.relayout(this, c -> c instanceof BMyBlock, WsGrid.forSummaryCount(n))`. The plan of its own result has
   no move, so a second run moves 0. A child with no `wsAnnotation` yet is read at Workbench's stagger cell and gets the
   annotation added READONLY, as the add-if-absent rule does.
7. **Log** (logger `ws-relayout`): `ws-relayout: moved <node> <oldP>,<oldQ> -> <newP>,<newQ>` per move, last the summary
   `ws-relayout: <n> moved, <u> unplaced, <f> failed`, a WARNING for each unplaced block and each move that threw (the
   others still run). A read-only slot with the last run time and the moved count is optional and not in the template.
8. **Tests:** the pure `WsRelayoutTest` (no two rectangles overlap after a relayout: small and tall glyphs, mixed old and
   new grids, foreign nodes, random sheets; a hand-placed block stays; a second run moves 0; the plan names only the
   nodes it was given) and `WsRelayoutRunTest` (the run reaches the sheet only through `setAnnotation`, so the links and
   the order of the nodes are as they were; a second run moves 0; a failed move is a warning and the rest still run; an
   unplaceable block is a warning). A pure test holds no real link, so `station-test/BWsRelayoutLinkTest.java` (copy it
   to `srcTest/test/<package>/`, register it in `moduleTest-include.xml`) runs one relayout in a test station: the same
   component, handle and link, a link that still carries a source change, no overlap, a second run that moves 0.
9. **Live check** on a lab station: run the relayout twice (the second moves 0), read every sibling's `wsAnnotation` and
   assert that no two rectangles overlap, and read the links of one moved node before and after (same count, same ends).
10. **Lint:** `lint-ws-placement` WSP4 flags a method named `*relayout*` that sets positions and mentions no collision
    or occupancy check (`WsRelayout`, overlap, collision, occupied, `isFree`); both rows are advisory.

## Dynamic-slot lifecycle — orphan hygiene and schema migration

### Dynamic-slot orphan hygiene rule `[ev: retro module-hardening-reqexec-closed-deltas Δ5]`

If a component adds **dynamic slots** at runtime (`add(name, value)` → a non-frozen slot), its
`started()` **MUST** prune orphans — dynamic slots that the current schema no longer recognizes.

**Why orphans accumulate silently:** non-transient dynamic slots are persisted in the `.bog` and
re-instantiate on every station start. There is **NO framework prune-orphans utility** — the only
bulk removal is `removeAll()` (`BComponent.java:976`), which drops ALL dynamic slots
non-selectively. Orphans silently bloat the `DynamicTable` (memory + BOG size) with no error or
warning.

**Iteration API (safe snapshot):**

```java-pseudo
// getDynamicPropertiesArray() returns a snapshot — safe to remove during the loop
for (Property p : getDynamicPropertiesArray()) {          // BComplex.java:606
    if (!isKnownSlot(p.getName())) {                      // your schema check
        try { remove(p); } catch (FrozenSlotException e) { /* skip frozen */ }
    }
}
```

- `getDynamicPropertiesArray()` returns a defensive copy; mutating during the iteration is safe.
- `remove(Property)` (`BComponent.java:957`) throws `FrozenSlotException` on a frozen slot —
  guard with try/catch or check `p.isDynamic()` first.
- `removeAll()` (`:976`) removes ALL dynamic slots; use only when a full reset is intended.

**Mark ephemeral dynamic slots `TRANSIENT`:** if a dynamic slot carries only in-memory state that
need not survive a restart, create it with `Flags.TRANSIENT` (`0x00000002`) — the BOG encoder
skips transient dynamic slots (`Flags.java:184`; `javax/baja/io/ValueDocEncoder.java:326-328`, baja vineflower), so they are never persisted and never become orphans.

**Proposed lint candidate:** `dynamic-slot-orphan-prune` — flag a component that calls `add(name,
value)` without a corresponding orphan-prune loop in `started()`.

`[ev: corpus B1137]`

### `started()` slot-migration recipe (schema-evolution) `[ev: retro module-hardening-reqexec-closed-deltas Δ6]`

To migrate a renamed or restructured dynamic slot across module versions — without an OUTAGE — use
this pattern in `started()`:

```java-pseudo
@Override
public void started() throws Exception {
    super.started();
    // Detect the orphan by old name (null if already migrated or never existed)
    Property orphan = getProperty("oldSlotName");         // BComplex.java:527
    if (orphan != null && orphan.isDynamic()) {           // Slot.java:59
        Object oldValue = get(orphan);                    // BComplex.java:666
        set(newSlotProperty, (BValue) oldValue);          // BComplex.java:854 — copy to new frozen slot
        remove(orphan);                                   // BComponent.java:957 — prune the orphan
    }
}
```

**Contract:**
- `getProperty(name)` returns `null` after the first migration — the block is **idempotent** (no-op
  on later starts).
- `started()` runs on every start (station start, a drop onto a running station, a parent's stop/start; disabling does not stop it, B1416 §1416.2),
  so idempotence is a requirement, not just a convenience.
- For **many slots**, snapshot `getDynamicPropertiesArray()` FIRST — never remove a slot while
  iterating a live cursor.
- **Type-guard the copy** when the migration also changes the slot's value type; a direct cast
  without checking will throw `ClassCastException` silently if the stored type differs.

**Pairing with the orphan-hygiene rule:** run the migration step BEFORE the orphan-prune loop so
that a renamed slot's value is safely copied before it is pruned as "unknown".

`[ev: corpus B1138]`

---

## BProgram / BRobotCode scripting SPI `[ev: corpus B541]`

`BProgram` is a `BComponent` that hosts a signed `BProgramCode` (which hosts `BRobotCode`). The execution entry point is `BProgramService`:

```java-pseudo
// Look up the service and run a robot synchronously (blocks until done):
BProgramService svc = (BProgramService) Sys.getService(BProgramService.TYPE);
BRobotResult result = svc.runRobot(myRobotCode);  // null Context: no super-user check

// Or run a batch routine (returns a log string):
BString log = svc.runBatchRoutine(myBatchRoutine);
```

Security model:
- **Program and robot code SHOULD be signed; an unsigned blob is only refused when the station requires it.** `BCode`
  verifies a class signature when one is present, or when the system property `program.requireSigning` is true;
  a bad or untrusted signature then fails (`handleVerificationFailed` throws `program.certNotTrusted` /
  `program.failedVerification`, `:254-268`),
  while an unsigned blob without that property only logs `program.notSigned` as a WARNING (vineflower program-rt
  4.14.0.162 `com/tridium/program/BCode.java:202-215`; 4.13/4.15 not verified). The 4.15.6.20 guide agrees that
  enforcement is off by default and asks for signing anyway (`User/ProgramObjectSigning-10F25D1D.txt:7,16` "Any code that can run in a station,"); sign
  existing objects with the Program Service's Program Recompile Tool (`:46`). An earlier version of this line said
  an unsigned blob is rejected at instantiation; the code does not. `[ev: retro devguide415-r2-packaging-platform-signing Δ7]`
- **`compactProfile` = `"compact3"` (default)** — the Workbench program compiler builds a program that depends only on `-rt` modules with `javac -profile compact3` (a `-ux`/`-wb` dependency drops the profile), so code outside compact3 fails to compile (program-wb `com/tridium/program/ui/Compiler.java:385-399,423`, vineflower); no runtime reader of the service slot was found [INFER].
- **`allowProgramRuntimeExec` gate** — `BProgramService` has a `HIDDEN` boolean property `allowProgramRuntimeExec` (default `false`). It gates the exec path a program gets, `ProgramRuntime.getRuntime().exec(this, …)`, which throws `RuntimeException("ProgramRuntime.exec() not allowed")` while it is `false` (`com/tridium/program/ProgramRuntime.java:55-57`, program-rt vineflower; corpus B541); when `true`, the station administrator has explicitly opened that gate. Leave it `false` for normal automation scripts.
- **`doRunRobot` checks `cx.getUser().getPermissions().isSuperUser()`** — a non-super-user Context gets `PermissionException("Run Robot not allowed by this user.")`, which the handler's own `catch (Throwable)` turns into a failed `BRobotResult`; a null Context (the `runRobot(code)` convenience) skips the check (`BProgramService.java:102-135`, program-rt vineflower).
- **`BProgramService` is `BIRestrictedComponent`** — it can only be placed under `/Services` (see `§BIRestrictedComponent` below). `[ev: corpus B541]`

## BBatchRoutine mass-edit SPI `[ev: code BRenameBatchRoutine.java]`

`BBatchRoutine` is the SPI for mass-edit operations that apply a transformation to a list of target components. Distinct from `BJobStep` (which is part of a sequenced job) — a batch routine is submitted as one atomic action against a `BOrdList` of targets.

```java-pseudo
// 1. Subclass BBatchRoutine — declare your config slots + implement run():
public class BMyBatchRoutine extends BBatchRoutine {
    // @NiagaraProperty config slots here (e.g. String find, String replace)
    public static final Type TYPE = Sys.loadType(BMyBatchRoutine.class);

    @Override
    public void run(BComponent component, PrintWriter log, Lexicon lex, Context cx) {
        // called once per resolved target; log.println() for the report;
        // catch here to skip one target: a throw stops runAll for every remaining target
    }
}

// 2. Populate targets and submit via ProgramService:
BMyBatchRoutine routine = new BMyBatchRoutine();
routine.setTargets(BOrdList.make(new BOrd[]{ ... }));
BProgramService svc = (BProgramService) Sys.getService(BProgramService.TYPE);
BString report = svc.runBatchRoutine(routine);  // returns the log as a string
```

Contract:
- **`targets: BOrdList`** (the one property inherited from `BBatchRoutine`) holds the component ORDs to iterate.
- **`runAll(BObject base, PrintWriter log, Context cx)`** resolves each ORD against `base`, calls `run(component, log, lex, cx)` for each; there is no per-target catch, so the first throw stops the loop and `doRunBatchRoutine` prints its stack trace into the returned report (`batch/BBatchRoutine.java:43-49`, `BProgramService.java:138-149`, program-rt vineflower).
- **Abstract `run(BComponent, PrintWriter, Lexicon, Context)`** is the only method you must implement; log each action to `PrintWriter` so the returned report is useful.
- **`runBatchRoutine` is `HIDDEN` on `BProgramService`** (flags = 4); invoke it programmatically, not from a Workbench action. `[ev: code BRenameBatchRoutine.java]`

## BEmailService.send(BEmail) `[ev: code BEmailService.java]`

Send an email from a `BSimpleJob` or service method:

```java
BEmailService emailSvc = (BEmailService) Sys.getService(BEmailService.TYPE);

BEmail email = new BEmail("ops@example.com", "Alarm notification", "Sensor fault detected on room 3.");
// Optional attachment: a BBlobPart(filename, blob) in getAttachments()

emailSvc.send(email);  // queues the message; delivery is async via the outgoing account
```

Rules:
- **`BEmailService` is license-gated** — `getLicenseFeature()` returns the `tridium`/`email` license feature (`BEmailService.java:111-112`); without it the service goes fatal-fault with fault cause `Unlicensed: …` at service start (`BAbstractService.java:332-392`, docSource); `doSend` does no license check.
- **`send(BEmail)` is an `@NiagaraAction`** — it calls `invoke(send, email, null)` internally; the actual delivery runs in `doSend(BEmail, Context)` through the first registered `BOutgoingAccount`.
- **`doSend` uses the FIRST `BOutgoingAccount` child** (`getDefaultOutgoingAccount`, `BEmailService.java:119-126`); if none exists `doSend` throws `BajaRuntimeException`.
- **`BEmailService` is `BIRestrictedComponent`** — it may only be placed under `/Services`; any other parent rejects the add with a framework diagnostic (see `§BIRestrictedComponent` below). `[ev: code BEmailService.java]`

## BIRestrictedComponent — placement constraint `[ev: code BEmailService.java]`

Implement `BIRestrictedComponent` on any service or component that must only live in a specific parent context (e.g., directly under `/Services`). The framework calls `checkParentForRestrictedComponent(parent, cx)` on every `add` — a mis-drop fails with a diagnostic before the component is attached.

```java-pseudo
public class BMyRestrictedService extends BAbstractService
        implements BIRestrictedComponent {

    @Override
    public final void checkParentForRestrictedComponent(BComponent parent, Context cx) {
        // Delegate to the static helper; it throws a descriptive runtime exception
        // if parent is not the expected container type.
        BIRestrictedComponent.checkParentForRestrictedComponent(parent, this);
    }
}
```

Rules:
- **Always delegate to the static `BIRestrictedComponent.checkParentForRestrictedComponent(parent, this)`** unless you need a custom placement rule — the static form checks that `parent` is a `BServiceContainer` and that no instance of the same type, or a super/sub type, already lives under the station's Services; each failure throws `IllegalChildException` (`javax/baja/util/BIRestrictedComponent.java:92-135`, docSource).
- **The check is `final` by convention** — mark `checkParentForRestrictedComponent` as `final` so subclasses cannot accidentally remove the constraint.
- **No explicit placement description needed** — the framework exception message names the required parent type automatically.
- Used by: `BEmailService`, `BProgramService`, and any service whose mis-placement would cause a silent malfunction. `[ev: code BEmailService.java]`

## Provider-in-service pattern `[ev: code BWeatherService.java]`

When a service needs to manage a growable set of typed children that each perform periodic or on-demand work, use the provider-in-service shape: the service holds a `BFolder` of typed provider children and dispatches work to them via `CoalesceQueue` + `Worker` + a periodic `Clock.Ticket`.

```java-pseudo
public class BWeatherService extends BAbstractService {
    // slots: updatePeriod (BRelTime), provider children live in the default BFolder
    private final CoalesceQueue queue = new CoalesceQueue();
    private Worker worker;
    private Clock.Ticket updateTicket;

    @Override
    public void serviceStarted() throws Exception {
        if (worker == null) {
            worker = new Worker(queue);
            worker.start("WeatherService");   // names the background thread
        }
    }

    @Override
    public void stationStarted() {
        if (getEnabled()) {
            updateTicket = Clock.schedulePeriodically(
                this, getUpdatePeriod(), updateWeatherReports, null);
        }
    }

    @Override
    public void serviceStopped() throws Exception {
        if (updateTicket != null) { updateTicket.cancel(); updateTicket = null; }
        if (worker != null) { worker.stop(); worker = null; }
        super.serviceStopped();
    }

    @Override
    public void changed(Property property, Context context) {
        super.changed(property, context);
        if (isRunning()) {
            if (property.equals(enabled) || property.equals(updatePeriod)) {
                if (updateTicket != null) { updateTicket.cancel(); updateTicket = null; }
                if (getEnabled() && getUpdatePeriod().getMillis() != 0L)
                    updateTicket = Clock.schedulePeriodically(
                        this, getUpdatePeriod(), updateWeatherReports, null);
            }
        }
    }

    public void doUpdateWeatherReports() {
        if (getEnabled()) {
            for (BWeatherReport report : getReports()) {
                // CoalesceQueue collapses duplicate-key pending work
                queue.enqueue(new Invocation(report, BWeatherReport.updateWeatherReport, null, null));
            }
        }
    }
}
```

Key decisions in this pattern:
- **`serviceStarted` vs `stationStarted`** — start the `Worker` thread in `serviceStarted` (runs early, before the station is fully up); arm the periodic `Clock.Ticket` in `stationStarted` so it fires only after all services are running.
- **`CoalesceQueue`** — collapses pending work items with the same key; if a provider is slow and a new tick fires before the previous dispatch completes, the duplicate is merged rather than queued twice.
- **Give every queue behind a worker a size, and decide what happens when it is full.** `new Queue()` and `new
  CoalesceQueue()` have a max size of `Integer.MAX_VALUE` (`javax/baja/util/Queue.java:13-15`,
  `javax/baja/util/CoalesceQueue.java:15-17`, 4.14.0.162 vineflower): behind one blocked worker they grow in the heap
  without limit, which is how the station's own alarm service fails (one shared worker, an unbounded `CoalesceQueue`:
  a recipient that blocks stalls all routing and the queue grows). `[ev: corpus B667 §667.2]` `[ev: corpus B667
  §667.3]` Pass a size to either, `new Queue(200)` or `new CoalesceQueue(200)`; use the plain `Queue(n)` when
  coalescing is not needed. A full queue throws `QueueFullException` from `enqueue` (`Queue.java:93-95`;
  `CoalesceQueue.enqueue` merges a duplicate first and throws only when it has to add: `CoalesceQueue.java:47-58`), so
  the module chooses the policy: drop the oldest, drop the new item, or refuse the caller with a fault. The
  `BWeatherService` excerpt above shows `new CoalesceQueue()` as shipped; size it in your own code.
  `types/platform.md` asks for the same ("bounded caches and queues"). `[ev: corpus B1474 §1474.7]` `toolbelt/lint-unbounded-queue.sh`
  WARNs a `new Queue()` or `new CoalesceQueue()` with no size in a file that uses a `Worker`; it does not follow the
  queue to the worker, so a queue handed to a worker in another file is not seen.
  `templates/bounded-queue/` is the copy-in form: `IngestQueue.sized(n, policy)` builds the `Queue(n)` and a pure
  `BoundedOffer` applies the policy (`DROP_NEW`, `DROP_OLDEST` or `REFUSE`) with the counters, so the `catch` block is
  one tested piece of code. The racing producer is in its tests: after a drop the add can fail again, and both items
  count as lost. `lint-unbounded-queue` passes on it. `[ev: issue #1561]`

```java
private final Queue queue = new Queue(200);                  // plain FIFO, sized

void offer(Runnable work) {                                  // policy: drop the OLDEST when full
    try { queue.enqueue(work); }
    catch (QueueFullException full) { queue.dequeue(); queue.enqueue(work); }
}

private final CoalesceQueue latest = new CoalesceQueue(200);  // duplicates merge, sized

boolean offer(Invocation inv) {                              // policy: refuse the NEW one with a fault
    try { latest.enqueue(inv); return true; }
    catch (QueueFullException full) { return false; }       // the caller reports the refusal
}
```
- **`changed()` re-arms the ticket** — cancels and re-creates the ticket when `updatePeriod` or `enabled` changes so the new interval takes effect immediately.
- **Provider children in a `BFolder`** — retrieve via `getChildren(BProviderType.class)` or by walking sub-folders; each provider handles its own HTTP/network call or polling logic independently.
- **`serviceStopped()` must cancel the ticket AND stop the worker** — in that order; failing to stop the worker leaves a daemon thread running after the service is torn down. `[ev: code BWeatherService.java]`

## BSimpleJob + Fox file-channel streaming `[ev: code BFoxBackupJob.java]`

To stream large output (e.g., a backup archive) to a remote file space over an existing Fox session — without opening a new connection — use `BFileChannel.write(BFoxFileStore)`:

```java-pseudo
public class BFoxBackupJob extends BSimpleJob {
    // HIDDEN slots: postSessionId (String), postPath (String)

    @Override
    public void run(Context cx) throws Exception {
        BBackupService service = (BBackupService) Sys.getService(BBackupService.TYPE);

        // 1. Retrieve the caller's existing Fox session by its opaque ID
        FoxSession session = Fox.getSession(getPostSessionId());
        if (session == null) throw new Exception("Invalid fox session id");

        Object pauseToken = null;
        try {
            pauseToken = session.pauseSessionTimeout(); // prevent idle timeout during transfer

            // 2. Navigate to the file channel on the already-connected Fox session
            BFoxConnection conn = (BFoxConnection) session.conn();
            BFileChannel chan = conn.getChannels().getFileChannel();
            Context sessionCx = chan.getSessionContext();

            // 3. Permission check using the session's credentials
            if (!service.getPermissions(sessionCx).has(48 /*ADMIN_READ|ADMIN_WRITE*/))
                throw new PermissionException();

            FilePath path = new FilePath(getPostPath());

            // 4. Create the target file on the REMOTE file space, then open a write stream
            chan.makeFile(null, path);
            OutputStream out = chan.write(new BFoxFileStore(null, path));

            // 5. Stream the content — here a ZIP backup — directly into the Fox channel
            service.zip(this, out, true /*includeStation*/, null);

        } finally {
            session.resumeSessionTimeout(pauseToken); // always restore the timeout
        }
    }
}
```

Rules:
- **Reuse an existing Fox session, never open a new one** — `Fox.getSession(id)` finds an already-authenticated session by an opaque string ID the caller embedded in the job; the job does not authenticate, so no credentials are stored in the job itself.
- **`session.pauseSessionTimeout()` / `resumeSessionTimeout()`** — a long-running stream can exceed the session idle timeout; pause it for the duration of the transfer and restore it in a `finally` block.
- **`chan.write(new BFoxFileStore(null, path))`** returns an `OutputStream` backed by the remote file; write any `byte[]` or stream directly into it; the Fox channel handles chunking and delivery.
- **Permission check via `sessionCx`** — check permissions using the session's `Context`, not the job's `Context`; the job runs under the scheduler's context, not the remote caller's credentials.
- **`BSimpleJob` provides the thread + progress + log infrastructure** — `this.log().message(...)` records to the job's progress log; `progress(pct)` is optional but useful for large transfers. `[ev: code BFoxBackupJob.java]`

## Chunked Base64 transfer for firmware/file OTA [ev: retro honeywell-wb-rt-wb-deltas Δ5]

When an rt action accepts only small arguments, send a file as 5 000-byte chunks, each Base64-encoded, one action
invocation per chunk. The shipped Honeywell HMI menu (`honPlantControllerHMI`) uses three actions on the device:
`initiateFileCopy(fileName)` deletes any old `<stationHome>/firmware/<fileName>` and creates it empty;
`copyBinaryString` carries one `{fileName, binaryString}` parameter per chunk, and its handler decodes the chunk and
APPENDS the bytes to that file, answering `"SUCCESS"` (the WB loop stops at the first other reply);
`firmwareUpdateHMI(fileName)` then installs. There is no terminal sentinel: each chunk is decoded when it arrives.
`[ev: corpus B1080 §3.3]`

```java-pseudo
// WB side, after honPlantControllerHMI-wb BHonPlantControllerHMIMenuAgent.java:155-179 (vineflower)
BString reply = device.initiateFileCopy(BString.make(fileName));
for (int i = 0; i < bytes.length && "SUCCESS".equals(reply.getString()); i += 5000) {
    byte[] chunk = Arrays.copyOfRange(bytes, i, Math.min(i + 5000, bytes.length));
    String b64 = new String(Base64.getEncoder().encode(chunk), StandardCharsets.ISO_8859_1);
    reply = device.copyBinaryString(BHMIFirmwareDownloadConfig.make(fileName, b64));
}
if ("SUCCESS".equals(reply.getString())) device.firmwareUpdateHMI(BString.make(fileName));
```

```java-pseudo
// rt side, the chunk handler (honPlantControllerHMI-rt BHonHMIDevice.java:1828-1847, vineflower)
public BString doCopyBinaryString(BHMIFirmwareDownloadConfig config) {
    try {
        byte[] bytes = Base64.getDecoder().decode(config.getBinaryString());
        Path file = Sys.getStationHome().toPath().resolve("firmware").resolve(config.getFileName());
        Files.write(file, bytes, StandardOpenOption.APPEND);
    } catch (IOException e) {
        return BString.make("copy failed: " + e);
    }
    return BString.make("SUCCESS");
}
```

Install only after every chunk answered `"SUCCESS"`: the shipped menu calls `firmwareUpdateHMI` even after a failed
copy (`BHonPlantControllerHMIMenuAgent.java:209-214`). B1080 does not say why 5 000 was chosen. For your own module
use your own action names and a two-field parameter type; run the WB loop in a `BSimpleJob` so it stays off the EDT
and reports progress [INFER — kit advice].

See also: `types/distribution.md §11` for the distribution-side note on this pattern.

## AtomicBoolean single-run guard for UI-triggered async jobs [ev: retro honeywell-wb-rt-wb-deltas Δ6]

When a WB button or action triggers a background job (firmware upload, device discovery, OTA), guard entry with an `AtomicBoolean` to prevent duplicate submissions from rapid clicks or concurrent manager opens:

```java-pseudo
private final AtomicBoolean running = new AtomicBoolean(false);

public void startJob(Context cx) throws Exception {
    if (!running.compareAndSet(false, true)) {
        LOG.warning("Job already running — ignoring duplicate trigger");
        return;
    }
    try {
        doHeavyWork(cx);
    } finally {
        running.set(false);   // always reset, even on exception
    }
}
```

`compareAndSet(false, true)` is atomic — if two threads race, exactly one proceeds; the other returns immediately. Reset in `finally` so the guard resets even on exception. For jobs launched from a manager toolbar button, also disable the button while `running.get()` is true and re-enable in the job's completion callback. `[ev: corpus B1082]`

## Write-path test matrix `[ev: corpus B816]`
Every writable slot a dashboard/operator can hit gets a ROW: (writable slot × writer × timing) → the invariant it must hold, and the TEST that proves it. The template is 5 columns — slot · writer · timing · invariant · test. `lint-write-path.sh` parses only the 4 STRUCTURAL columns (slot · writer · timing · test); **`Invariant` is a human-facing column the lint does NOT parse** (a lint cannot decide a semantic invariant). The `≤0`-delay class is OWNED by `lint-delays.sh` (PR1, B820 §820.1c) — `lint-write-path.sh` does NOT re-implement the `Clock.schedule` ≤0 scan; it cross-references it so the two lints never double-bite the same site. For the LINK_TARGET ephemeral-write fact that motivates the WARN row, see §Slot types for externally written values above. `[ev: corpus B816]`

| Writable slot | Writer | Timing | Invariant | Test |
|---|---|---|---|---|
| `setpoint` | Dashboard / Workbench | mid-cycle (latched) | cv in new band → HOLD, no chatter; crosses → flip exactly once; INVALID status → fail-safe HOLD | `w1_setpointChangeWhileLatched` |
| `hoaMode` | Dashboard operator | mid-cycle | HAND→ON, OFF→OFF, AUTO→autoValue | `w3_hoaFlipMidCycle` |
| `defrostInterval` | Workbench | mid-cycle, shortened → overdue | new interval < elapsed → `1L`, never `Clock.schedule(0)` | `w6_intervalWriteMidCycleOverdue` |
| a LINK-TARGET slot | Dashboard | any | write is EPHEMERAL (overwritten next propagation) — UI must not imply it stuck | `TODO(test)` |
| `resistanceMode` (HOA) | Dashboard operator | mid-defrost | OFF LOCKS OUT the heater even during the defrost sequence (OFF > sequence > HAND > AUTO); re-applies after exitDefrost | `❌ C9` |

(All rows above credited to `[ev: corpus B816]` — the section header token covers the table.)

A row for a control that has no facade slot (a sibling device point the dashboard writes) says `(no facade slot)` in
its text, any case: `lint-write-path` then prints no STALE for a slot absent from source. `[ev: issue #900]`

**Coverage legend for the Test cell:** a real `srcTest/` test name (lint checks it exists); `🔶` an earlier-campaign test; `❌ C9` for an invariant that needs the rt-lifecycle seam (issue #815 — `changed()`-ordering, minOff/minOn, seedRestart). `[ev: corpus B816]`

## rt point READ path — reference card (Δ4) `[ev: retro apillm-wb-subscription-refresh-and-points-deltas Δ4]`

Reading a control point's current value/status from rt code (station-side, not `-wb`). `[ev: corpus B1141]`

- **Generic accessor:** `BControlPoint.getOutStatusValue()` returns the type-erased `BStatusValue` — use it when you only hold a `BControlPoint` reference. Concrete subtypes narrow the return type via `getOut()`: `BNumericPoint`/`BNumericWritable` → `BStatusNumeric`, `BBooleanPoint`/`BBooleanWritable` → `BStatusBoolean`, `BEnumPoint`/`BEnumWritable` → `BStatusEnum`, `BStringPoint`/`BStringWritable` → `BStatusString`. `[ev: corpus B1141 §1141.1]`
- **Typed value extraction:** `BStatusNumeric.getValue()` (or `.getNumeric()` / `point.getNumeric()`); `BStatusBoolean.getValue()` (or `.getBoolean()`); `BStatusString.getValue()`. For enum, `BStatusEnum.getValue()` returns a `BDynamicEnum`: `dyn.getOrdinal()`, `dyn.getTag()` (stable machine key, not locale-sensitive), `dyn.getDisplayTag(cx)` (locale-sensitive label). `[ev: corpus B1141 §1141.2]`
- **`BStatus.isValid()` vs `isOk()` — do not use them interchangeably:** `isValid()` passes when the DATA-QUALITY bits are clear (fails on DISABLED/FAULT/DOWN/STALE/NULL); `isOk()` passes only when ALL bits are zero, including ALARM/OVERRIDDEN/UNACKED_ALARM. A point in ALARM but otherwise communicating normally is `isValid()==true`, `isOk()==false`. **Rule for rt code:** use `isValid()` to decide whether a value is usable for control logic; reserve `isOk()` for a case that genuinely needs a fully clean status (no override, no alarm). `[ev: corpus B1141 §1141.3]`
- **`BOrd.get()` and dangling resolution:** `ord.get()` resolves against `BLocalHost.INSTANCE` with a null Context (`javax/baja/naming/BOrd.java:201-212`, docSource), so use an absolute `station:|slot:` ORD; `ord.get(myComponent)` resolves relative to `myComponent`. A dangling ORD (deleted/moved slot) throws `UnresolvedException` — always wrap a resolve in `try/catch` and log-and-skip rather than letting the exception propagate out of a control callback. `[ev: corpus B1141 §1141.5–1141.6]`

```java-pseudo
// Canonical rt resolve + typed read + validity check
// LOG = java.util.logging.Logger.getLogger("<module>") (types/observability.md)
BOrd ord = BOrd.make("station:|slot:/Services/CompControl/setpointOut");
try {
    BObject obj = ord.get();
    if (obj instanceof BNumericPoint) {   // a re-pointed ORD must not throw ClassCastException
        BNumericPoint pt = (BNumericPoint) obj;
        if (pt.getOut().getStatus().isValid()) {
            double val = pt.getOut().getValue();
            // ... use val
        }
    } else {
        LOG.warning("ord is not a numeric point: " + ord);
    }
} catch (UnresolvedException e) {
    LOG.log(Level.WARNING, "dangling ord: " + ord, e);
}
```
