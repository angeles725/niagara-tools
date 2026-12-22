# Driver authoring — network/device/proxy SPI reference

Custom Niagara driver in N4: four classes to subclass, one comm engine to wire, one tuning policy
to configure. This doc is the author-side reference; protocol-specific wire format is out of scope.

---

## 1 · Class ladder — which base to extend

### 1.1 · The four required subclasses

| Class | Your subclass base | What you override |
|---|---|---|
| Network | `BDeviceNetwork` / `BBasicNetwork` / `BLoadableNetwork` (§1.2) | `getDeviceType()`, `getDeviceFolderType()` |
| Device | `BDevice` / `BBasicDevice` / `BLoadableDevice` | `getNetworkType()`, `void doPing()` (§5) |
| Point folder | `BPointDeviceExt` | `getProxyExtType()` |
| Proxy ext | `BProxyExt` | `getMode()`, `readSubscribed(cx)`, `readUnsubscribed(cx)`, `write(cx)` |

`BProxyExt` is a point extension (`extends BAbstractProxyExt`) — it sits as a child of a
`BControlPoint`, not as a standalone component. [ev: code BProxyExt.java:120; corpus B810 §810.1]

### 1.2 · Which network base?

| Base | When to use |
|---|---|
| `BDeviceNetwork` | Raw: you own the full comm layer from scratch |
| `BLoadableNetwork` | Same as `BDeviceNetwork` but adds upload/download SPI (`BUploadParameters`/`BDownloadParameters`) for config round-trips to the device |
| `BBasicNetwork extends BLoadableNetwork` | Add this when you need the basicDriver request/response dispatch engine (§3): `makeComm()`, transaction retry, three Niagara workers, coalescing write queue. 12 Tridium drivers ride it. |
| `BSerialNetwork extends BBasicNetwork` | Narrows to serial: adds `serialPortConfig` (`BSerialHelper`), `interMessageDelay`, and a `SerialRcv` rx thread. Use for RS-485/TTY fieldbus. |

**Gotcha:** `BBasicNetwork` ships **no TCP transport**. TCP is each driver's own `Comm` subclass.
[ev: corpus B517 §517.5]

### 1.3 · WB device-manager presence rule and plugin-extensible SPI [ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ1]

**Every `BBasicNetwork` driver ships a `-wb` device manager (WB-presence rule, PD-01):** a driver that adds a `BBasicNetwork` subclass MUST register a WB view via `@AgentOn` on the network or device type — at minimum a `BAbstractManager` or `BWbComponentView`. Relying on the default property-sheet view forces operators into raw slot editing. See `types/wb-widgets.md §Vendor-grade -wb UX patterns`. `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ1]` `[ev: corpus B1061 PD-01; corpus B1057 (CCN example)]`

**Driver modules with NO Hx/UX intent MUST state that explicitly (PD-13):** when a driver module deliberately ships no `-ux` profile and relies entirely on the base Niagara hx-wb for its browser view, add a comment in the module's `SKILL.md` / README: `# UX: none — relies on base hx-wb`. This prevents a future developer from adding a redundant `-ux` scaffold when the driver's intent is station-side only. `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ13]` `[ev: corpus B1061]`

**Deploying the `-wb` jar:** the `driver` scaffold builds `-rt` and `-wb`, and `scripts/ng-deploy.sh --mode D` is the mode for that pair: the same build, backup, type-count verify, `verify-module.sh` gate and all-or-nothing copy as mode A, for `<MOD>-rt.jar` and `<MOD>-wb.jar`, with `EXPECTED_RT_TYPES` and `EXPECTED_WB_TYPES` in the env file (before it, mode C copied `-rt` only and mode A failed on the missing `-ux` project). The deploy's closing lines (the station restart for the `-rt` classes) are those of mode C. `[ev: retro build-kit-bench-session Δ5]`

### 1.4 · Plugin-extensible manager SPI — multi-device-family alternative [ev: retro honeywell-wb-rt-wb-deltas Δ1]

When multiple device families share one `BAbstractManager` container (wb side), avoid subclassing the manager once per family. Instead, implement a **plugin SPI** (`BIHonDeviceModel` or equivalent `BIHonBacnetDeviceModel`) per family module; the shared framework discovers all registered implementations via Honeywell's own helper `NiagaraRegistryUtil.instance().getImplementersOfTypeSpec(String)`.

- Each SPI implementer declares `getSupportedModels()`, `getSupportedColumns()`, `getSupportedDiscoveryColumns()`, `getSupportedCommands(BWidget)`, and `getDeviceType()`.
- Register via a plain `<type>` in `module.xml` — no `@AgentOn`.
- Prefer this over a Manager subclass when the manager framework already exists and you are contributing a new device-family module on top of it.

Full wb-side recipe in `types/wb-widgets.md §Plugin-extensible device-type manager via SPI`. `[ev: corpus B1077]`

---

### 1.5 · Browser-side managers (`-ux`) — the JavaScript twin of the Workbench manager `[ev: retro t9c-reference-gaps Δ4]`

The Java `BAbstractManager` framework (corpus B1088–B1093, `types/wb-widgets.md`) has a browser twin in
webEditors-ux / driver-ux that renders the same device/point manager in the HTML5 (hx) profile. Paths below
are under niagara-research `organized/`; `W=webEditors/webEditors-ux/extracted/rc/wb/mgr`.

- **AMD ids:** `nmodule/webEditors/rc/wb/mgr/Manager`, `.../mgr/model/MgrModel`, `.../mgr/model/MgrColumn`,
  `nmodule/driver/rc/wb/mgr/DeviceMgr`, `DeviceMgrModel`, `PointMgr`, `PointMgrModel`. [CERT-doc]
  `niagara-help/versions/4.15.6.20/devguide-clean/jsdoc/driver-ux/module-nmodule_driver_rc_wb_mgr_DeviceMgrModel.txt:34`
- **Extend `DeviceMgr`/`PointMgr` and `DeviceMgrModel`/`PointMgrModel`, never `Manager`/`MgrModel`** — Tridium
  marks the base framework incubating. [CERT] `W/Manager.js:72-75`, `W/model/MgrModel.js:44-48`
- **View contract:** constructor `{moduleName, keyName}` (lexicon + saved state); `makeModel(value)` returns
  a `Promise<MgrModel>` (the base throws, `W/Manager.js:415-417`); extra commands go in `makeCommands()`, which
  is async since 4.14 (`frontend-standard.md` § UI API changes). [CERT] `W/Manager.js:77-85`
- **Model contract:** `DeviceMgrModel` wraps the network in a `ContainerComponentSource` filtered to
  `driver:Device` and overrides `makeRow(subject)`; `MgrModel` adds `newTypes` and `newInstance(typeInfo)`.
  [CERT] `driver/driver-ux/extracted/rc/wb/mgr/DeviceMgrModel.js:8-11,91`; `W/model/MgrModel.js:54-66,160`.
  Columns hook `buildCell`, `mgrValidate`, `commit` (`W/model/MgrColumn.js:82` and below); ready-made
  columns live in `W/model/columns/`.
- **Discovery:** the manager provides `makeLearnModel()` and `doDiscover()`, and maps a dragged discovery
  node with `getProposedValuesFromDiscovery()`. [CERT] `W/MgrLearn.js:45-97`
- **Registration needs a small Java class in the `-ux` jar:** a `BSingleton implements BIJavaScript`
  (optionally `BIFormFactorMax`, `BIOffline`) with `@AgentOn(types=...)` on your network/folder type and
  `getJsInfo()` → `JsInfo.make(BOrd.make("module://<mod>/rc/.../MyMgr.js"), <your BJsBuild>.TYPE)`. Worked
  example: [CERT] `modbusCore/modbusCore-ux/vineflower/com/tridium/modbusCore/ux/mgr/BModbusClientPointUxManager.java:17-38`.
  The agent's `requiredPermissions` controls visibility only, not server-side access. `[ev: corpus B752 §752.5]`
- **Which one to build** [INFER]: the Java manager when Workbench is the only client or you need its mature
  learn/edit transactions; the ux manager when operators manage devices/points from a browser. A bespoke
  dashboard is neither — it stays a servlet-SPA (`dashboard.md`).

### 1.6 · NDriver — comm config, managers and discovery

New drivers are written on NDriver (`com.tridium.ndriver`); Tridium's older driver frameworks are deprecated or slated
to be, per the course `[CERT-a]` `[ev: corpus B1419 §1419.4 row f]`. Device-specific write permissions (a device PIN or
password level) are configuration of the proxy ext, not of the point or the network. `[ev: retro course-coverage Δ16]`

- **Client drivers keep `serverEnabled` false.** `BTcpCommConfig.serverEnabled` defaults to `false` in the framework
  `[CERT]` `organized/docSource/docSource-doc/extracted/ndriver-rt/com/tridium/ndriver/datatypes/BTcpCommConfig.java:32-36,94`;
  when true, the link layer opens a listening socket on the configured port (`TcpLinkLayer.java:123`, vineflower). A
  network that came up with it true (course Lab 11) faulted `Address already in use: JVM_Bind` because the real
  server held the port, with Health `Can not connect to local:0`. A client driver's `B<X>TcpCommConfig` never
  overrides the default to true, and commissioning checks Tcp Config › Server Enabled = false before the first ping.
  [ev: retro n4-course-handson-ndriver Δ4] [ev: retro r8-t9e-drivers Δ2]
- **Manager columns and discovery** (verified live on the course driver): a device column comes from a property facet
  `SfUtil.incl(SfUtil.MGR_EDIT)` (or `MGR_EDIT_READONLY`) (`ndriver-rt/…/util/SfUtil.java:15,28`, vineflower); a point
  manager is `@NiagaraType(agent = @AgentOn(types = {"<mod>:<X>PointDeviceExt", "<mod>:<X>PointFolder"}))` extending
  `BNPointManager` with `NPointModel`/`NPointController` (`ndriver-wb/…/ui/point/BNPointManager.java:36-41,70,98`, docSource); a
  proxy-ext column is `new MgrColumn.PropPath(new Property[] {BControlPoint.proxyExt, B<X>ProxyExt.<slot>}, MgrColumn.EDITABLE)`
  (`workbench-wb/…/mgr/MgrColumn.java:730`); `getNewTypes()` restricts the New menu. `doSubmitDiscoveryJob(prefs, cx)`
  submits with `job.submit(cx)` — the wizard's `job.submit(null)` runs the job with no user (`lint-driver-scaffold.sh`
  WARN). Discovery and learn jobs run on their own job threads: a Workbench freeze during discovery is not the engine
  thread, and no driver I/O ever runs on the engine thread `[ev: corpus B1419 §1419.3]`.
  [ev: retro n4-course-handson-ndriver Δ6]

### 1.7 · NDriver — layers, threads and request/response correlation `[ev: corpus B1239 §1239.12-§1239.13]`

Paths are `ndriver-rt/com/tridium/ndriver/…` (docSource) unless named.

- **Layers** (course Lab 11 `[CERT]`): the network owns the comm stack (a `BCommConfig` subclass such as
  `BTcpCommConfig`, driving `NComm`); one `NMessage` subclass per message type; one `LinkMessage` subclass frames
  every message on the wire.
- **Threads:** `doPoll` runs on the scheduler's `Poll:<network>` thread (`BNPollScheduler extends BPollScheduler`,
  `driver-rt/…/util/BPollScheduler.java:809`); `BNDevice.postPing()` posts the ping to the network's `BNWorker`
  (`BNDevice.java:72-79`, `BNNetwork.java:101,145-149`). Post proxy-ext I/O there with `postAsync(Runnable)` and
  return `true` from `write()` (§ 2).
- **Correlation rule.** Open transactions are keyed by `NMessage.getTag()` (`comm/NCommTimer.java:162`) and a
  response is matched the same way (`comm/NComm.java:356`). The default tag is the shared `nullTag`
  (`comm/NMessage.java:63-68`) while `BCommConfig.getMaxOutstandingTransactions()` returns 32
  (`datatypes/BCommConfig.java:436-444`). So: a protocol with a request id overrides `getTag()` on requests and
  responses; a protocol without one returns 1 from `getMaxOutstandingTransactions()` in its comm-config subclass.
  With neither, the poll thread, the worker and a discovery job share one key, and a response can complete the
  wrong request `[INFER]` (B1239 §1239.12 row 1).
- **Timeouts:** a request waits `getResponseTimeOut()` (default 0) plus `getRespTimePadding()` (1000 ms) and
  retries `getRetryCount()` (default 0) times (`comm/NMessage.java:151-200,233`, `comm/NCommTimer.java:524-527`):
  1 s, no retry. Set both per message (`setResponseTimeOut`, `setRetryCount`) from the device's real latency.
- **Defect checklist** — the course reference driver ships each one (B1239 §1239.12): keep subscription bookkeeping
  per instance (the reference holds `private static final Set<String> subscribedPoints`,
  course `…/Lab11 NDriver/4 Reading and Writing Points/BTrafficLightDriverDevice.java:317`, shared by every device); bounds-check `LinkMessage.receive` against the
  buffer; check a response's error flag before parsing its payload; log frames at FINE, not INFO; guard every
  proxy-ext cast with `instanceof` (`BNPollScheduler.doPoll` catches it and only calls `printStackTrace()`,
  `poll/BNPollScheduler.java:48-59`).
- Advisory lints (both also run by `report-module.sh` on the module root): `lint-ndriver-static-collection.sh`
  (G66) WARNs a static collection field in a network, device or point-device-ext class, module-local subclasses
  included `[ev: retro r10-dr3-driver-lints Δ2]`; `lint-ndriver-tagless-correlation.sh` (G67) WARNs a module whose
  `NMessage` subclasses declare no `getTag()` while no comm config's `getMaxOutstandingTransactions()` returns 1
  `[ev: retro r10-dr3-driver-lints Δ3]`. [ev: retro n4-course-drivers-bql-ords-files Δ3]
  [ev: retro n4-course-handson-ndriver Δ7]

### 1.8 · Which driver framework `[ev: corpus B877 §877.6]` [ev: retro r10-dr1-driver-doctrine Δ2]

Three generic chassis share the `javax.baja.driver` root; pick one before the first class.

| Framework | Network base | Transport plug-in | You write | Pick it when |
|---|---|---|---|---|
| NDriver (`ndriver`) | `BNNetwork extends BDeviceNetwork` | a `BCommConfig` subclass: `makeLinkLayer(NComm)` → shipped TCP, UDP, serial and HTTP link layers | messages, a link message, a message factory, the comm config subclass (§ 1.9-§ 1.10) | **a new driver.** The New Driver Wizard scaffolds it, and the course says the older frameworks are deprecated or will be `[CERT-a]` `[ev: corpus B1419 §1419.4 row f]` |
| basicDriver (`basicDriver`) | `BBasicNetwork extends BLoadableNetwork` | `makeComm()` → a `Comm` subclass; serial through `BSerialNetwork`; no TCP transport (§ 1.2) | the `Comm` subclass, messages, the receiver | maintaining or extending a driver already on it (§ 3) |
| DDF (`devDriver` + `devIpDriver` / `devSerialDriver` / `devHttpDriver`) | `BDdfNetwork extends BLoadableNetwork` | a `communicator` slot holding a `BIDdfCommunicator`; TCP, UDP, serial and HTTP networks ship (`BDdfUdpNetwork`, …) | the DDF request/response and discovery classes | maintaining or extending a driver already on it |
| raw `javax.baja.driver` | `BDeviceNetwork` | none: you own sockets and threads | everything, including the worker threads | only to wrap an existing protocol stack that brings its own threads `[INFER]` |

Chassis and transport columns: `[ev: corpus B877 §877.1]` `[ev: corpus B877 §877.5]`. There is no
`BIpNetwork` class in the corpus: an NDriver IP driver uses `BTcpCommConfig` / `BUdpCommConfig`, a DDF one
`BDdfTcpNetwork` / `BDdfUdpNetwork` (`organized/devIpDriver/devIpDriver-rt/vineflower/com/tridium/ddfIp/udp/BDdfUdpNetwork.java`).

### 1.9 · NDriver comm config — TCP, UDP, serial [ev: retro r10-dr1-driver-doctrine Δ3]

Paths are `ndriver-rt/com/tridium/ndriver/…` (docSource) unless named; wizard templates are
`organized/devkit/devkit-wb/extracted/gradle/ndriver/`.

- **Hang the config on the network** as a property (`tcpConfig`, `udpConfig`, `serialConfig`) and reach the
  stack with `(NComm) getUdpConfig().comm()`; call `statusUpdate()` on it when the network's `status` changes
  (wizard `BNfooNetwork.java.vm:60-79,169-180,222-240`). `comm()` starts the stack on first use
  (`datatypes/BCommConfig.java:250-260`).
- **Subclass the config; never ship a bare `BUdpCommConfig`.** The wizard's UDP option declares a plain
  `BUdpCommConfig` (`BNfooNetwork.java.vm:67-72`), which keeps the base message factory: it builds a plain
  `NMessage` (`datatypes/BCommConfig.java:413-425`) whose `fromInputStream` throws "not implemented"
  (`comm/NMessage.java:49-54`), so every received datagram fails. Override `makeMessageFactory()` (your
  `IMessageFactory`) and `makeLinkMessageFactory()` (your `LinkMessage` subclass and its maximum length), as the
  wizard's TCP template does (`BNfooTcpCommConfig.java.vm:25,44-57`).
- **The config's `address` is the LOCAL side; the peer travels on each message.** `BTcpCommConfig.address`
  (default `local:0`) is the listen address used only with `serverEnabled` (§ 1.6); `BUdpCommConfig.address`
  (default `local:-1`) is the bind address: `local` binds every interface, a port ≤ 0 an ephemeral port
  (`comm/udp/UdpLinkLayer.java:59-77,126-139`, `datatypes/BTcpCommConfig.java:28-36`). Both link layers send to
  `(BIpAddress) msg.address`, which `LinkMessage.setMessage` copies from `NMessage.getAddress()`
  (`comm/udp/UdpLinkLayer.java:164-172`, `comm/tcp/TcpLinkLayer.java:206-209`, `comm/LinkMessage.java:62-66`).
  So keep the device's host and port on the DEVICE and set it on every request. A TCP connect is bounded at
  1000 ms (`comm/tcp/TcpLinkLayer.java:432`).
- **UDP: one datagram is one frame.** The UDP receiver sets the frame length and the source address from the
  packet and never calls `LinkMessage.receive` (`comm/udp/UdpLinkLayer.java:193-208`); the TCP and serial
  receivers do call it, so a stream protocol frames there (`comm/tcp/TcpLinkLayer.java:355`,
  `comm/serial/SerialLinkLayer.java:322`). The receive buffer is the link message's array, 1500 bytes with the
  default factory (`datatypes/BCommConfig.java:474-477`); size it to the protocol's largest datagram, since a longer
  one is cut to the buffer `[INFER]` (Java `DatagramPacket`).
- **UDP: check the sender.** A response is matched by tag alone (`comm/NComm.java:355`), so any host that
  sends a matching tag completes the transaction; in `validateResponse` check
  `getAddress().sameDevice(resp.getAddress())` and return `FAILED_RESPONSE` on a mismatch (`comm/NMessage.java:94-103`).
  **`sameDevice` is implemented only by `BIpAddress`**: the base `BAddress.sameDevice` throws
  `BajaRuntimeException("sameDevice not implemented")`, so a network with its own `BAddress` subclass (serial, a custom
  address) must override it or the call throws on the first response. `BIpAddress` compares the host, not the port, and
  returns false for any other address type. `[CERT]` `ndriver/datatypes/BAddress.java:55-57`;
  `ndriver/datatypes/BIpAddress.java:208-216`.
- **DNS per send.** `BIpAddress.getInetAddress()` calls `InetAddress.getByName` on every call and returns `null`
  on failure (`ndriver/datatypes/BIpAddress.java:178-188`); prefer IP literals for devices, and see § 5 for a cached
  resolve.

### 1.10 · NDriver message framing — the skeleton [ev: retro r10-dr1-driver-doctrine Δ4]

One request class and one response class per message type, one `LinkMessage` subclass for the wire frame, one
factory. Shape (write the codec yourself; course Lab 11 is example code only and ships the defects of § 1.7).
**`XCodec`, `XReadReq`, `XResp`, `seq` and `reg` are placeholders for your own protocol, not Tridium classes**: no
`XCodec` exists in the 4.15.6.20 docSource or in the decompiled modules, so `XCodec.encodeRead` and `XCodec.decode`
stand for the Baja-free codec you write (§ 12). The Tridium names here are `NMessage` (`toOutputStream`, `getTag`,
`validateResponse`, `isResponse`, `fromInputStream`), `LinkMessage` and `BAddress`. `[CERT]`
`ndriver/comm/NMessage.java:37,49,63,75,94`:

```java-pseudo
// PSEUDO-CODE for the module's own codec (XCodec is not a Tridium class). Request: encode, tag, timeout. Keep the byte layout in a Baja-free codec class (§ 12).
public class XReadReq extends NMessage {
    public XReadReq(BIpAddress to, int seq, int reg) { super(to); this.seq = seq; this.reg = reg;
        setResponseTimeOut(2000); setRetryCount(1); }               // real device latency, § 1.7
    @Override public boolean toOutputStream(OutputStream out) throws Exception {
        out.write(XCodec.encodeRead(seq, reg)); return false; }     // false = no more fragments
    @Override public Object getTag() { return seq; }                 // same key on the response
    @Override public int validateResponse(NMessage resp) {
        if (!getAddress().sameDevice(resp.getAddress())) return FAILED_RESPONSE;   // UDP: § 1.9
        return ((XResp) resp).isError() ? FAILED_RESPONSE : SUCCESS_RESPONSE; }
    private final int seq, reg;
}
// Response: isResponse() true, decode, the same tag.
public class XResp extends NMessage {
    @Override public boolean isResponse() { return true; }
    @Override public void fromInputStream(InputStream in) throws Exception { frame = XCodec.decode(in); }
    @Override public Object getTag() { return frame.seq; }
    public boolean isError() { return frame.error; }
    XCodec.Frame frame;
}
// Factory: pick the class from the frame; return null for a frame you do not handle (NComm drops it).
public NMessage makeMessage(LinkMessage lm) throws Exception {
    NMessage m = new XResp(); m.setAddress((BAddress) lm.address);
    m.fromInputStream(lm.getInputStream()); return m; }
```

- **Stream transports frame in `LinkMessage.receive(InputStream)`**: return true only for a complete frame,
  bounds-check every write into `buffer` against its length, and resynchronise on a start byte; `setMessage`
  writes start byte, payload and end byte to `getOutputStream()` (`comm/LinkMessage.java:36-66,140`).
  `initReceive(msgToSend)` lets a streaming link layer constrain the next receive with the request just sent
  (`comm/LinkMessage.java:105-118`). UDP skips `receive` (§ 1.9).
- **Correlation:** a request with an id overrides `getTag()` on both classes; without one, return 1 from
  `getMaxOutstandingTransactions()` (§ 1.7). `NComm.sendRequest(msg)` blocks for the matched response and
  returns `msg.modifyResponse(resp)`; `sendMessage(msg)` sends with no response (`comm/NComm.java:150,226-240`).
  A response with no open transaction is logged SEVERE and dropped (`comm/NComm.java:355-360`).
- **Unsolicited frames** (`isResponse()` false) go to the config's default listener, set in the network's
  `started()` with `setDefaultListener(...)` (`datatypes/BCommConfig.java:377-384`; wizard
  `BNfooNetwork.java.vm:102-120`). The factory, the listener and the codec run on the comm receive thread, never
  the engine thread.
- **Filtered listeners; no listener means dropped and counted** `[CERT-a]` course Day 4 transcript: a COV or event
  frame is unsolicited because `msg.isResponse()` is false, a test your own `NMessage` subclass answers `[INFER]`
  (`comm/NComm.java:221`). `NComm.registerCommListener(listener, ICommFilter, exclusive)` adds a listener that gets
  only the frames its `ICommFilter.accept(msg)` takes, so a listener skips the frames it does not parse; the
  default listener still runs unless an accepting listener was `exclusive`; with neither, the frame is dropped and
  `stats.noListener++` (`comm/NComm.java:275-298,303`) `[CERT]`. The method is on `NComm`, not on `IComm`, which
  has only `setDefaultListener` (`comm/IComm.java:17`). A device that pushes data nobody consumes shows as a growing
  `noListener` in Spy, "NCom Statistics" (`comm/NComm.java:347,388`) `[CERT]`.
- Course reference for the shape only: `sources/n4-dev-course/course/Labs/Lab11 NDriver/1 Creating Common Classes/TrafficLightDriverLinkMessage.java:30-61`
  (its `receive` has no bounds check) `[ev: corpus B1239 §1239.6]`.

### 1.11 · NDriver discovery — the job body [ev: retro r10-dr1-driver-doctrine Δ5]

You do not write a `BJob`. `BNDiscoveryJob.doRun` starts a `JobThread` that calls your
`BINDiscoveryHost.getDiscoveryObjects(prefs)`, adds what it returns, and repeats while `prefs.isMultiStep()` is
true, the call returned non-null and the job is running; `end()` then sets failed (an exception), canceled, or
success (`discover/BNDiscoveryJob.java:150-157,186-210,256-271`). Cancel sets `canceling` and interrupts the
thread (`discover/BNDiscoveryJob.java:163-173`). The network implements `BINDiscoveryHost` for devices, the
point device ext for points (`point/BNPointDeviceExt.java:54,177-186`).

Your `getDiscoveryObjects(prefs)`:
1. Return `null` at once when `!prefs.getJob().isAlive()` (not running: canceled or done,
   `baja/javax/baja/job/BJob.java:450-453`), and check it again between requests in a long scan.
2. Send with the blocking `sendRequest` (this is the job thread, not the engine thread).
3. Report progress: the job never calls `progress()` itself, so call `prefs.getJob().progress(pct)` per step
   (it also heartbeats), or `heartbeat()` when the total is unknown (`baja/javax/baja/job/BJob.java:30-38,510-521`).
   Log per item with `prefs.getJob().log()`.
4. On a bad reply call `prefs.getJob().discoverFail(reason)` and return `null`: `discoverFail` only logs a
   message (`discover/BNDiscoveryJob.java:282-288`), so the job still ends in success unless you throw.
5. Return one discovery leaf per object. A `BNDiscoveryLeaf` subclass maps it to a component:
   `getValidDatabaseTypes()` (first entry = best type), `getDiscoveryName()`, `updateTarget(target)` copies the
   discovered address and settings, `isExisting(component)` greys rows already in the station
   (`discover/BNDiscoveryLeaf.java:53-95`). The Workbench manager calls them
   (`organized/ndriver/ndriver-wb/vineflower/com/tridium/ndriver/ui/NMgrLearn.java:91,121-122,145`); the browser
   manager's `getProposedValuesFromDiscovery` asks the station for the same name and types over RPC
   (`organized/ndriver/ndriver-ux/extracted/rc/Automanager.js:370,439-449`).
6. Multi-step scans (an address range, a paged browse) return `true` from `isMultiStep()` in their preferences
   and return `null` when finished (`discover/BNDiscoveryPreferences.java:104-108`).

The framework's own `BNPointDeviceExt.doSubmitDiscoveryJob` submits with `job.submit(null)`
(`point/BNPointDeviceExt.java:185`), and a subclass cannot change that: Baja binds an action to
`do<Action>(param)` first and only falls back to `do<Action>(param, Context)` when the one-argument form is missing
(`organized/baja/baja/vineflower/com/tridium/sys/schema/ComplexIntrospector.java:316-333`), so a Context overload
next to the inherited one-argument method is never called. The Context form works only on an action you declare
yourself, as the network's `submitDiscoveryJob` (§ 1.6); point discovery runs with the framework's null Context.
`[ev: retro r10-dr2-driver-scaffold Δ2]`
Course device and point discovery: `[ev: corpus B1239 §1239.11]`.

## 2 · `BProxyExt` point SPI

Three overrides — the framework calls them, never call them yourself. Neither read callback may block: do the
I/O on another thread and report each result with `readOk(value)` / `readFail(cause)` `[CERT]`
`organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver/point/BProxyExt.java:851-869`.
`getPollScheduler()` and `postWrite(...)` stand for your network's own accessors (`getNetwork()` returns `BDeviceNetwork`,
which has neither; cast to your network type, e.g. a `BBasicNetwork`); `BPollScheduler.subscribe(p)` / `unsubscribe(p)` are
`util/BPollScheduler.java:1130,1154`. [ev: retro devguide415-nav-subscriptions-tags-ords Δ1] `[ev: corpus B1306 §1306.2 C1]`

```java-pseudo
// The point ENTERS the subscribed state (a watcher, a link, or permanent subscription — see
// logic-authoring.md § Author-side SPIs): start polling or register a native COV subscription.
@Override
public void readSubscribed(Context cx) throws Exception {
    getNetwork().getPollScheduler().subscribe(this);     // or COV register
}

// The point EXITS the subscribed state: stop polling or unregister. Never read here.
@Override
public void readUnsubscribed(Context cx) throws Exception {
    getNetwork().getPollScheduler().unsubscribe(this);   // or COV unregister
}
```

`readUnsubscribed` stops the work, it does not do it: the contract is "cease polling or unregister for changes"
(`BProxyExt.java:889-897`), so a body that calls `send`, `poll` or `buildPollRequest` keeps loading the device for a
point nobody reads. `toolbelt/lint-read-unsubscribed.sh` WARNs a `readUnsubscribed` that polls or sends with no
unregister. `[CERT-doc]` `niagara-help/versions/4.15.6.20/devguide-clean/driverPoint.txt:40` `[ev: corpus B1306 §1306.1]`
`[ev: issue #1558]`

```java-pseudo
// Called when our control logic BLinks a value into a proxy writable point.
// NEVER block here — post to an async worker instead (§3 CoalesceQueue).
@Override
public boolean write(Context cx) throws Exception {
    getNetwork().postWrite(buildWriteRequest(cx));
    return true;    // true = write enqueued: call writeOk()/writeFail() when it completes
}
```

Callback pair: `readOk(value)` / `readFail(cause)` and `writeOk()` / `writeFail(cause)` — call
these from your comm thread to update the point's `out` slot. [ev: code BProxyExt.java:895,923,937,970;
corpus B810 §810.3]

**`write()` returns whether a write is pending.** `true` = enqueued, the driver later calls `writeOk()` or
`writeFail()`; `false` = cancelled at once, and `Tuning` clears the pending flag (`driver-rt/…/point/BProxyExt.java:872-883`,
`Tuning.java:346-351`, docSource). An async driver that returns `false` reports "not pending" for a write it
still sends. NDriver threading: § 1.7. [ev: retro n4-course-drivers-bql-ords-files Δ3]

**Enum proxy points show state names only with a frozen-enum range.** Set the point's `range` facet through
"Use Frozen Enum in Range (module:name)" (`EnumRangeEditor.useFrozen`, `webEditors-ux.lexicon:92`) with the
driver's enum type, e.g. `trafficLightDriver:TrafficLightState`; without it the course Lab 11 points showed ordinals
`[CERT-live]` (corpus B1257 L11.40). Commissioning checks the range of every enum proxy before handover.
[ev: retro n4-course-handson-ndriver Δ5]

**BACnet: a field alarm or fault reaches Niagara status only with the `statusFlags` facet**
`[ev: retro devguide415-r2-drivers-protocols Δ4]` `[ev: retro devguide415-r3-drivers-integration Δ3]` `[ev: corpus B1348 §1348.2]`.
`useStatusFlags()` is true only for a Present_Value proxy whose object type has Status_Flags AND whose point facets
carry `statusFlags=true` (or the ext's own override); with the facet absent it is false (vineflower bacnet-rt
4.14.0.162 `javax/baja/bacnet/point/BBacnetProxyExt.java:808-822`). Without it a point that is in alarm, faulted or
overridden in the controller reads `{ok}` in Niagara. With it, polled and COV proxies alike take ALARM, FAULT and
OVERRIDDEN from the flags; the cost is one extra Status_Flags read per poll, or a metadata read when a COV
notification omits the flags (corpus B1348 §1348.2 rows 4-7). A dashboard health read is only as good as this facet
(`types/dashboard.md` § Facade contract). Check a station with `lint-bacnet-status-flags.sh <station-dir>` (G36): one
WARN per device counting its Present_Value proxies without the facet `[ev: retro r10-dr3-driver-lints Δ4]`.
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Bacnet/TroubleshootingBACnet-4FF09FBA.txt:47-49`: without the
`statusFlags` key in the point's facets "the driver returns only the default Framework status", so an object in alarm
"may be" reported as `{ok}` (`lint-bacnet-status-flags`).

**Gotcha:** a write to a DOWN, DISABLED or fatally faulted device is **silently dropped** — `Tuning.write()`
calls `isOperational()` first and returns without queuing if false. The write is NOT retried unless
`BTuningPolicy.writeOnUp=true` (default true). [ev: code Tuning.java:332-333, :549-552, :629; corpus B810 §810.4]

---

## 3 · `BBasicNetwork` comm layer

```
makeComm() → Comm { CommReceiver rx + CommTransmitter tx + CommTransactionManager }
                        ↑ unsolicited frames          ↑ request→response tag matching
```

Three Niagara worker threads the network owns:

| Worker | Purpose |
|---|---|
| `worker` | `post`/`sendAsync` requests (a `BBasicCoalescingWorker`) |
| `writeWorker` | `postWrite`/`sendAsyncWrite` requests; a `CoalesceQueue` sized by `maxQueueSize` (default 256), so queued writes with the same coalesce key collapse |
| `dispatcher` | runs every transmit: `sendSync` dispatches to it and waits; unsolicited frames go from the receiver to registered listeners (`comm/Comm.java:240-251`) |

[ev: code basicDriver-rt vineflower `BBasicNetwork.java:30-66,240-278`, `util/BBasicWorker.java:17-22,48-54`, `util/BBasicCoalescingWorker.java:19-20`]

Retry loop lives in `Comm.transmit(msg, timeout, retryCount)`: sends → waits `responseTimeout`
on a `CommTransaction` → tries `retryCount+1` times in all (`comm/Comm.java:146-160`, vineflower). [ev: corpus B517 §517.2]

Send API:

```java-pseudo
network.sendAsync(msg, listener);        // reads — never block; the MessageListener gets the response
network.sendAsyncWrite(msg, listener);   // writes — routes through writeWorker
```

**Gotcha:** `sendSync` exists but blocks the calling thread until the dispatcher returns the response
(`BBasicNetwork.java:257-262,281-294`, vineflower). Call it only from your own background
`BWorker`, never from the engine thread or a timer callback `[INFER]`. [ev: corpus B517 §517.2]

---

## 4 · `BTuningPolicy` map

Place a `BTuningPolicyMap` named `tuningPolicies` on your network. The map always contains a
`defaultPolicy` child; add more by name. Per-point binding: `BProxyExt.tuningPolicyName` (String,
default `"defaultPolicy"`).

| Slot | Default | Effect |
|---|---|---|
| `minWriteTime` | 0 (off) | Minimum gap between device writes; closer writes suppressed |
| `maxWriteTime` | 0 (off) | Heartbeat: force re-write even if value unchanged |
| `staleTime` | 0 (timer off) | Mark point STALE when this long passes without a `readOk` |
| `writeOnStart` | **true** | Write on station/point start; set `false` except for critical points on a large network (write-queue overflow) |
| `writeOnUp` | **true** | Re-write when device returns UP after comm loss |
| `writeOnEnabled` | **true** | Write when point re-enabled |

[ev: code BTuningPolicy.java:112,146,177,206,235,268 (docSource); corpus B872 §872.2; corpus B1327 §1327.1 row 2 (writeOnStart advice)]

**Gotcha:** the Tuning scan thread runs at `min(minWriteTime/2, maxWriteTime/2, staleTime/2)`
clamped to `[200 ms, 20 000 ms]`. With all-zero defaults the scan fires every 20 s — this is
correct; the policy kicks in only when specific slots are set. [ev: corpus B872 §872.2]

**A pulse source needs `minWriteTime` 0 on its policy:** with 5 s or more the framework only marks the write as
desired and a background thread sends it later, so a `true`/`false` pair inside the window coalesces and only
`false` is sent (`Tuning.writeDesired`, `Tuning.java:248-264` in 4.15.6.20, the retro read `:248-270`). A pulse
point (a momentary command) takes its own policy with Min Write Time 0 (the table's default).
`[ev: retro client-e-dashboard-live-check Δ15]`

**When the first write comes after a restart, and an output image that starts at zero** `[ev: issue #1249]`: the proxy
extension's `write()` is not called at start. A new `Tuning` starts stopped, and "stopped" includes "not at steady
state" (`Tuning.java:43`, `:516`); up, enabled and start are tested in that order and each schedules the write for now
plus 5000 ms (`:201-217`, `:725`), so the first write comes 5 s plus one tuning pass after steady state, and the first
proxy pass stores the value and does not write (`BProxyExt.java:758-770`). With `writeOnStart` false, a value computed
before steady state is not sent (inferred from `BProxyExt.java:772-774`, not run: gap B1481-G1). A driver that keeps its
outputs as an image in memory and sends the whole image must not start that image at zero: seed it from the device or
mark each channel unknown, never zero. The stock NRIO driver starts its image at 0 (`BNrio16Module.java:906-907`), a
point write only sets its bit or value in the image (`:672-689`), and the whole image is sent when forced or changed
and is forced at start (`:718-735`, `:915`, `:705-709`), so an output nobody wrote yet goes out as OFF or 0 V after a
restart (inferred, not run: gap B1481-G2). A custom driver that copies the pattern commands equipment off without any
command. `toolbelt/lint-output-image-default.sh <src-root>` WARNs a field of that shape: a primitive array or an int bit
field named like an output image, initialised to a constant, passed whole to a send or write call from a ticket
handler, a poll callback or `run()`, with no written mark tested before the send and no seeding of the field; it is
names and shape only, so it is advisory, and `// output-image-ok: <reason>` above the field waives a row. The tuning and
NRIO write code is unchanged in 4.15.6.20. `[ev: corpus B1481 §1481.2]` `[ev: corpus B1481 §1481.4]`
`[ev: code Tuning.java:516]` `[ev: code BNrio16Module.java:906-907]`

**Stale time.** The generic framework applies a stale timer only when `staleTime > 0` (`Tuning.java:484`); 0 = no
timer. The guides add "0 = stale immediately when unsubscribed" (the `BTuningPolicy.staleTime` javadoc says the same),
but no code in driver-rt, basicDriver or bacnet-rt implements it — keep it out of a design `[ev: corpus B1365 §1365.4]`
`[ev: corpus B1419 §1419.4 row e]`. COV points keep the default 0; a polled point gets a few poll periods (a 1-min poll →
a 3-min stale time, course practice `[CERT-a]`). [ev: retro devguide415-r2-drivers-protocols Δ3]

**Sizing.** Keep the poll scheduler's busy time ≤ ~75 % with only the permanent subscriptions running (linked points,
points with history or alarm extensions). Ship a few named policies (Slow / Normal / Fast, and a no-`writeOnStart`
variant) and bind them per point; keep `defaultPolicy` for the rest and add a custom one only for a problem point.
COV sensitivity is never a display facet, and it is driver-specific: the base `BTuningPolicy` has no COV slot (only
`minWriteTime`, `maxWriteTime`, `writeOnStart`, `writeOnUp`, `writeOnEnabled`, `staleTime`), so a driver without its
own policy subclass has no COV knob. BACnet's tuning policy adds `covPropertyIncrement` (default 1.0), which applies
to COV-Property subscriptions only; ordinary COV uses the remote device's own COV_Increment (or an export descriptor's
Cov Increment). `[ev: corpus B1420 §1420.7]` `[ev: retro course-coverage Δ2]` Proxy points have no inputs: put history and alarm
extensions on the SOURCE point, not on the proxy. `[ev: corpus B1337 §1337.1 rows 5-7]` `[ev: corpus B1418 §1418.4]`
`[ev: corpus B1419 §1419.4 row e]` [ev: retro devguide415-r2-drivers-protocols Δ8]

**Poll budget.** The 75 % line above is arithmetic to do for your own driver: § 6 "Poll budget" lists the six lines to
write down (time per poll and items per bucket, `(retries + 1) x timeout`, down after N unanswered requests, no longer
timeout to hide a slow device, packing, counters). `[ev: issue #1247]`

---

## 5 · Health — `doPing` and fault reporting

The API is `public abstract void doPing() throws Exception`; `pingOk()` and `pingFail(String cause)` are void calls
routed to the device's health `[CERT]` `organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver/BDevice.java:552,570,580`.
A device with no protocol of its own (reachability only) pings with a bounded socket connect (`getHost()`/`getPort()`
stand for the device's own address slots; a real slot cannot be named `host`, because `BComponent` already has
`BISpaceNode.getHost()` (`organized/docSource/docSource-doc/extracted/baja/javax/baja/space/BISpaceNode.java:44`) and the
generated `String getHost()` does not compile, so name it e.g. `ipAddress` `[ev: retro r10-dr2-driver-scaffold Δ3]`); the timeout bounds the
connect on the `Ping:` thread (not a DNS lookup, below), and the module needs the station-scoped `NETWORK_COMMUNICATION` permission:

```java-pseudo
@Override
public void doPing() throws Exception {
    try (Socket s = new Socket()) {
        s.connect(new InetSocketAddress(getHost(), getPort()), 2000);   // 2000 ms bounds the connect, not DNS
        pingOk();                                  // clears DOWN, fires offnormal→normal alarm
    } catch (IOException e) {
        pingFail(e.getLocalizedMessage());         // sets DOWN on the device + all its proxy points
    }
}
```

[ev: retro n4-course-handson-ndriver Δ1] [ev: retro n4-course-handson-ndriver Δ3]

**The timeout does not bound DNS.** `new InetSocketAddress(host, port)` resolves a host name in its constructor
("An attempt will be made to resolve the hostname into an InetAddress"), before `connect` and its 2000 ms start
`[CERT-doc]` (https://docs.oracle.com/javase/8/docs/api/java/net/InetSocketAddress.html), so a slow resolver holds
the `Ping:` thread for the resolver's own timeout. An IP-literal `host` costs no lookup: `InetAddress.getByName`
only checks the format of a literal `[CERT-doc]` (https://docs.oracle.com/javase/8/docs/api/java/net/InetAddress.html),
and the constructor going through that path is `[INFER]`. For a host-name device, never resolve in `changed()`
(that blocks the engine thread): resolve on the `Ping:` thread, keep the `InetAddress`, ping
`new InetSocketAddress(addr, getPort())`, and drop the cache when `host` changes or a connect fails, so DNS costs one
lookup per change instead of one per ping. That lookup is still bounded only by the OS resolver `[INFER]`.
`InetSocketAddress.createUnresolved` is no way out: `Socket.connect`'s javadoc does not say what an unresolved
endpoint does `[CERT-doc]`. [ev: retro r8-276-driver-scaffold Δ1]

**Never ship the wizard's ping.** The NDriver wizard generates a `doPing()` whose only statement is `pingOk();` under
`// TODO - add ping implementation` (`devkit-wb.jar!gradle/ndriver/BNfooDevice.java.vm:102-111`): every device then
reports UP forever. `toolbelt/lint-driver-scaffold.sh <src-root>` FAILs that stub (WARNs it in an abstract class, whose
subclass may override it) and WARNs on the wizard's other
placeholders (poll TODO, `TODO - convert linkMessage`, a message factory that only returns null, a discovery job
submitted with a null Context). It names a method from its header with annotations dropped, at any class depth, so an
annotated or nested-class stub is caught too. [ev: retro n4-course-handson-ndriver Δ2] [ev: retro r8-t9e-drivers Δ1]
[ev: retro r8-276-driver-scaffold Δ2]

`pingFail` propagates DOWN to every `BProxyExt` under the device via:
`BDevice.updateStatus()` → `BPointDeviceExt.updateStatus()` → `BProxyExt.updateStatus()` sets
`BStatus.DOWN`. [ev: code BDevice.java:400; BProxyExt.java:475; corpus B810 §810.2]

**A failed poll is not a failed ping** `[ev: retro devguide415-r3-drivers-integration Δ1]` `[ev: corpus B1348 §1348.1]`. The
4.15.6.20 guide says "in most drivers" a point poll with no response makes the monitor note a ping fail
(`Drivers/driver-PingMonitor.txt:13` "A successful ping response updates an object’s Health"); that is driver policy, not framework behaviour. `BProxyExt.readFail(cause)`
only records the fault on the point and re-executes it (vineflower driver-rt 4.14.0.162
`javax/baja/driver/point/BProxyExt.java:463-469`); nothing in driver-rt calls the device's ping from there. Code wins
for behaviour: in a custom driver, on a transport timeout in the poll path call `device.ping()` (a fresh ping now) or
`pingFail(cause)`, and fail the points only after N consecutive timeouts — the BACnet pattern: `this.ping()`, then
`readFail` on the poll list once `++pollTimeouts > getMaxPollTimeouts()` (vineflower bacnet-rt 4.14.0.162
`javax/baja/bacnet/BBacnetDevice.java:1093-1101`; `maxPollTimeouts` default 0, `:201`). In 4.15.6.20 that BACnet timeout
path (ping, `pollTimeouts`, `readFail`) and the bodies of `BProxyExt` and `BPollScheduler` are the same by bytecode;
`poll` there adds only one assignment, `maxAPDU = 50`, in its buffer-overflow branch, away from the timeout path
`[ev: corpus B1480 §1480.8]`. 4.13 is not verified. `toolbelt/lint-poll-no-ping.sh <src-root>` WARNs a `BProxyExt`
subclass (or a `BIPollable` class) that calls `readFail(` in the catch of a timeout or I/O exception, or in a branch on
a null response, when no class of the module calls `pingFail(` or `ping()` outside `doPing`; the rule is per module, so
a `pingFail` anywhere else clears it. `[ev: issue #1246]`
[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Drivers/driver-PingMonitor.txt:9,13`: a device that fails the
monitor ping is marked down and normal communication to it is suspended, and "in most drivers" a poll with no response
makes the monitor note a ping failure at once. Contradiction recorded: the framework's `BProxyExt.readFail` does not
do that (B1480 §1480.8), so the sentence holds for the drivers that call `pingFail`, and a custom driver must call it
(`lint-poll-no-ping`).

**Ping monitor rules** `[ev: retro devguide415-r2-drivers-protocols Δ7]` `[ev: corpus B1337 rows 1-3]` (vineflower driver-rt
4.14.0.162 `javax/baja/driver/ping/BPingMonitor.java`):
- A disabled or faulted device is never pinged (`isPingEnabled`, `:216-218`), so its recovery must come from the
  config or read path, not from the ping.
- DOWN is set on the first failed ping; the ping ALARM waits for more than `numRetriesUntilPingFail` consecutive fails
  (default 0) and for `startupAlarmDelay` after station start (default 5 min, `:65-66`).
- A failing device is retried once per `pingFrequency` counted from the last ATTEMPT, not the last success
  (corpus B1337 row 3).

### Consuming NiagaraNetwork points — design checklist `[ev: corpus B1479 §1479.6]`

Module logic on a Supervisor often reads points that arrive through the NiagaraNetwork. When the link to the remote
station drops, such a point keeps its last value with status `down`, it is not marked `stale` by default, and it comes
back only at the next ping. Items 1 to 4 are for code that reads or writes those points, item 5 for code that opens
its own TLS client; a module that does either answers them in its design shard. Facts are 4.14.0.162. Extra path
prefixes, all under niagara-research:
`ND=organized/niagaraDriver/niagaraDriver-rt/vineflower/com/tridium/nd`,
`FX=organized/fox/fox-rt/vineflower/com/tridium/fox`,
`NV=organized/niagaraVirtual/niagaraVirtual-rt/vineflower/com/tridium/nv`,
`DRV=organized/driver/driver-rt/vineflower/javax/baja/driver`,
`PC=organized/platCrypto/platCrypto-rt/vineflower/com/tridium/platcrypto`, and `D` as in § 7.5.
`[ev: corpus B1479 §1479.1]`

1. **Test `status.isDown()` before using a proxy value, and say in the design what the output does meanwhile.**
   Without the test the module computes on the last value for as long as the link is down. While the station is
   down its point worker is stopped (`ND/point/BNiagaraPointDeviceExt.java:95-98`, `:118-125`), and a session close
   tells every proxy that the session closed (`:220-235`) [CERT]; `pingFail` then gives the proxies `down` with the
   last value kept (above; `[ev: corpus B1365 §1365.1]`). `[ev: corpus B1479 §1479.6]`
2. **Do not count on `stale` for NiagaraNetwork points.** Without that a module waits for a status that never comes:
   Stale Time 0 starts no timer (§ 4), and the close of the session clears the subscription error, so the points do
   not go `fault` either (`NV/point/NiagaraProxyExtSupport.java:77-87`) [CERT].
   If the logic must see `stale`, set a Stale Time on the NiagaraNetwork's tuning policy (not run).
   `[ev: corpus B1479 §1479.7]` `[ev: corpus B1365 §1365.4]`
3. **Expect up to one Ping Frequency before values return, and up to a day for imported histories.** Without it a
   check run right after the remote station is back sees `down`, and a night outage leaves a day missing in the
   Supervisor copy. While the station is down only the ping tries to connect: `doPing` calls
   `engageNoRetry(pingInterest, 0L)` (`ND/BNiagaraStation.java:671-690`; `FX/sys/BFoxClientConnection.java:396-413`),
   once per Ping Frequency, default 5 min (`D/driver-rt/javax/baja/driver/ping/BPingMonitor.java:155`); the
   connection's Retry Period is also 5 min (`FX/sys/BFoxClientConnection.java:118`). A history import whose trigger
   fires while the station is down is dropped (`DRV/util/BAbstractDescriptor.java:211-213`, `:229-233`), and
   the next trigger is daily at 02:00 (`:82`; `[ev: corpus B1470 §1470.3]`) [CERT], so the copy can be a day late,
   `[INFER]`. The timings were not run (gap B1479-G4). `[ev: corpus B1479 §1479.6]`
4. **Writes made while the link was down are not replayed.** Without it a command given during the outage is gone
   when the link returns, and the module believes it was applied. The NiagaraNetwork tuning policy forces Write On
   Start, Write On Up and Write On Enabled to false (`ND/point/BNiagaraTuningPolicy.java:57-59`), so the `writeOnUp`
   self-correction of a field-bus driver (`types/logic-authoring.md`, Authoring a driver) does not exist here, and a
   proxy is read-only with a `write()` that returns false (`ND/point/BNiagaraProxyExt.java:163-165`, `:323-325`)
   [CERT]. A proxy write is a Fox action sent once when it is invoked, `[INFER]`: when the status goes from `down`
   to up, send again the command the logic still wants. `[ev: corpus B1470 §1470.3]` `[ev: corpus B1479 §1479.6]`
5. **A module's own TLS client uses the station's socket factory, reports the exception text through
   `pingFail(cause)`, and lists the Allowed Hosts approval as a commissioning step.** Without it a refusal reads as
   a generic offline, or the module ships a trust-all manager. The station's own Fox client asks
   `CertManagerFactory.getInstance()` for `getClientSocketFactory(ClientTlsParameters.DEFAULT)`
   (`FX/sys/BFoxClientConnection.java:673`, `:707`, `:711`), which `BCertManagerService` answers
   (`PC/core/BCertManagerService.java:222-227`).
   On a connect failure that client stores the exception text as the last failure cause and calls
   `pingFail(cause)` (`FX/sys/BFoxClientConnection.java:760-780`, `:524-526`) [CERT]; the `doPing` template above does
   the same with the exception text, never a fixed string. A station-to-station connection with a certificate
   problem fails with no prompt and the cause is on the ClientConnection
   (`niagara-help/guides-clean/Platform/SSLAllowedHostsTab.txt:15`) [CERT-doc]; the integrator approves the host in
   Allowed Hosts (`types/security.md` § 10.1). `[ev: corpus B1479 §1479.2]`

No lint checks this yet (the trust-all lint is proposed in #1237).

### `configFatal` vs `configFail` — recovery reference card

| Call | Status bit | Recovery | Cleared by |
|---|---|---|---|
| `configFail(cause)` | FAULT | **Transient** — cleared on next successful operation | `configOk()` |
| `readFail(cause)` | FAULT | Transient | `readOk(value)` |
| `writeFail(cause)` | FAULT | Transient | `writeOk()` |
| `configFatal(cause)` | FAULT | **Permanent** — cleared ONLY by a full station restart | station restart |

**`configFatal` is permanent:** `configOk()` clears `configFault` but returns early before
`fatalFault` (`BDevice.java:425,431`); no code path resets `fatalFault`; `checkFatalFault()`
short-circuits component restart (`BProxyExt.java:577-578`, `BDevice.java:484-485`); the proxy ext's `FATAL_FAULT`
flag is locked until station stop (`BProxyExt.java:1134`).
The following do NOT clear a fatal fault: `configOk()`, a config-slot change, a re-ping, an enable
cycle, or a component restart. A point in `fatalFault` is permanently unoperational — tuning stops
dispatching to it.

**Valid uses for `configFatal`:** licensing failure, invalid parentage. Do NOT call `configFatal`
for transient comm conditions (device unreachable, timeout, protocol error) — those belong to
`configFail()` / `pingFail()` so the point self-recovers when the device returns.

**Neither `configFail` nor `configFatal` sets `DOWN`** — `DOWN` is exclusively ping-owned
(`pingFail()` propagates DOWN to every `BProxyExt` under the device).

`[ev: retro module-hardening-reqexec-closed-deltas Δ4]`

### Licensing — how device and point counts are enforced [ev: retro r10-dr1-driver-doctrine Δ6]

Facts only, from docSource driver-rt (`D=organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver`
below; full paths in the citations). The guide says only that "Licensing failures can also trigger fatal faults"
(devguide `driverFramework.txt:48`).

- **Two counts run when each component starts.** On `Fw.STARTED` a device calls
  `checkFatalFault(Metrics.incrementDevice(this))` and a proxy ext `checkFatalFault(Metrics.incrementPoint(this))`
  (`organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver/BDevice.java:630-633`,
  `organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver/point/BProxyExt.java:1055-1059`). The
  first is the station's global capacity count; over it, the component goes fatal with "Exceeded device limit
  for …" / "Exceeded point limit for …" (`BDevice.java:471-479`; `point/BProxyExt.java:564-571`, which calls
  `configFatal`).
- **The driver's own limits apply only if the network names a feature.** `BDeviceNetwork.getLicenseFeature()`
  returns `null` by default, and then no driver limit is checked
  (`organized/docSource/docSource-doc/extracted/driver-rt/javax/baja/driver/BDeviceNetwork.java:581-589,678-681`).
  When it returns a feature, the network checks it (`feature.check()`; a failure makes the network fatal with
  "Unlicensed: …"), and turns every `*.limit` attribute of that feature into a counter, `none` meaning unlimited
  (`BDeviceNetwork.java:594-655`). The counters are pooled per `vendor:feature` for the whole station, so several
  network instances share one limit (`BDeviceNetwork.java:613-625`). Feature attributes are name/value pairs of a
  signed, host-bound license file (devguide `licensing.txt:14,54-58`) `[ev: corpus B14]` `[ev: corpus B301]`.
- **What is counted.** Each started device whose type is the network's `getDeviceType()` adds to `device.limit`;
  each started proxy ext whose type is its point device ext's `getProxyExtType()` adds to `point.limit`
  (`BDevice.java:520-531`; `point/BProxyExt.java:647-658`). The increment is 1; the sub-licence prefix and other
  increments apply only to a fixed list of Tridium types
  (`organized/baja/baja/vineflower/com/tridium/sys/metrics/BISubLicenseable.java:17-34,42-56`), so a custom
  driver's keys are plain `device.limit` / `point.limit`.
- **The faults.** A key missing from the feature counts as limit 0 and faults "Unlicensed: point.limit"; going
  over faults "Exceeded point.limit of N" (`BDeviceNetwork.java:678-697`). Both set the component's fatal fault
  (`BDevice.java:526-531`; `point/BProxyExt.java:653-657`), which only a station restart clears (card above). In
  `BDeviceNetwork` the counter is only ever incremented (`BDeviceNetwork.java:690`): deleting points does not
  return headroom before a restart `[INFER]` (no decrement in that file; other driver-rt paths not searched).
- **Commissioning:** a point or device in fault with one of these causes is a licence problem, not a comm problem;
  fix the licence or the count, then restart the station.

---

## 6 · Poll — rate buckets and subscription lifecycle

Implement `BIPollable` (or `BIBasicPollable` for basicDriver networks) on your proxy ext and
override `getPollFrequency()`:

```java-pseudo
@Override
public BPollFrequency getPollFrequency() {
    return BPollFrequency.normal;   // fast=1000ms / normal=5000ms / slow=30000ms
}
```

| Bucket | `BPollFrequency` | Default rate |
|---|---|---|
| fast | `fast` (ordinal 0, DEFAULT) | 1 000 ms |
| normal | `normal` (ordinal 1) | 5 000 ms |
| slow | `slow` (ordinal 2) | 30 000 ms |
| dibs | immediate (LIFO priority stack) | — |

[ev: code BPollFrequency.java:25-27,38-47,70; BPollScheduler.java:247,273,299,1222 (docSource); corpus B872 §872.1]

Lifecycle rule: **register in `readSubscribed`, unregister in `readUnsubscribed`**. The scheduler
pushes the point onto the `dibs` stack immediately on subscribe for a first-poll before the bucket
cadence starts. [ev: corpus B872 §872.1]

One poll thread per network, named `"Poll:<networkName>"`. `pollEnabled` is a property of the network's POLL
SERVICE (`BAbstractPollService.java:62`, default true) and gates the entire loop. [ev: corpus B872 §872.1;
corpus B810 §810.3] (B810 is cited in `logic-authoring.md §Authoring a driver`) `[ev: corpus B1337 §1337.2 C1]` [ev: retro devguide415-r2-drivers-protocols Δ8]

### Poll budget — six lines to write down before a driver ships `[ev: issue #1247]`

A poll scheduler that cannot keep up sets no status, no fault and no alarm: it only stretches the cycle. There is one
poll thread per network, a late cycle stretches and nothing is skipped or queued, and the scheduler has no status,
fault or alarm term, so an overloaded custom driver looks healthy `[ev: code BPollScheduler.java:826-866]` `[ev:
corpus B1480 §1480.2]`. The arithmetic below is inferred from the certified loop and the defaults and was not run
(gaps B1480-G1, G5); the numbers to put in it come from the driver's own `averagePoll`, never from a manual.

1. **Time per poll and items per bucket.** State the time per poll and the item count per bucket the driver is
   designed for, and compute `busy = sum(items x time per poll / rate)` over the three buckets; keep it at or under
   0.75 with only the permanently subscribed points running (linked points, history and alarm extensions). One bucket
   alone holds `rate / time per poll` items. `[ev: corpus B1480 §1480.7]`
2. **`(retries + 1) x timeout`.** Each of `retryCount + 1` tries waits a full timeout `[ev: code basicDriver-rt
   com/tridium/basicdriver/comm/Comm.java:157-162]`, so one unanswered request costs 2 s on a serial trunk and 4 s on
   TCP at the Modbus defaults, and the one poll thread waits, so all three buckets of that network stop. Keep the
   product below the fastest rate the driver ships, or say why not. `[ev: corpus B1480 §1480.5]`
3. **Down after N unanswered requests of any kind.** Count a poll, a ping and a write alike, mark the device down
   after N in a row and stop polling it (the stock Modbus network does, default 2, so the third failure; a point of a
   down device is not read). A device that answers one request in three never goes down and adds to every cycle. `[ev:
   corpus B1480 §1480.5]`
4. **Never lengthen a timeout to hide a slow device.** A longer timeout lengthens every cycle the device is in; fix
   the cause or move the device to a slower bucket. `[ev: corpus B1480 §1480.5]`
5. **Packing.** If the driver packs several points per request, shrink the packing only on a "too big" answer, never
   on a timeout, and re-pack when the device is back: the BACnet poll list doubles its size estimate on a failure and
   returns to the start value only when polling starts, so a device that times out now and then ends with many small
   requests `[INFER]`. `[ev: corpus B1480 §1480.4]`
6. **Counters.** Keep the messages sent and timed out as slots a BQL query can read, not on a spy page only (the stock
   Modbus driver keeps them on a spy page, where no query reads them): the driver scaffold's network type has the
   read-only transient slots `messagesSent`, `messagesTimedOut` and `lastTimeoutDevice`, plain increments in `send()`.
   `[ev: code basicDriver-rt com/tridium/basicdriver/BBasicNetwork.java:297-312]` `[ev: corpus B1480 §1480.3]`

The design-shard checklist of a driver points here (`ORCHESTRATION.md` § 3.b item 18).

---

## 7 · Advanced — history, schedule, virtual, serial

### 7.1 · `BHistoryDeviceExt` + `BHistoryPollScheduler`

A separate `BHistoryPollScheduler` (default rates: fast 10 000 / normal 45 000 / slow 120 000 ms)
drives `BHistoryImport` children that read records from the field device and append them to the
local history DB. Drop a `BHistoryDeviceExt` on your `BDevice` class to opt in.
[ev: code BHistoryPollScheduler.java:72,84,96 (docSource); corpus B872 §872.3]

### 7.2 · `BScheduleDeviceExt` — makeExport / makeImportExt

Abstract; implement both abstract methods to make your driver push/pull schedules.
`processImport` (export down to device) is version-gated: only pushes when `lastModified` differs
from the device's cached version. `subscribeWindow` staggers the initial subscribe to spread
network load. [ev: code BScheduleDeviceExt.java:34; corpus B872 §872.4]

### 7.3 · `BVirtualComponent` / `BVirtualGateway` (virtual: scheme)

`BVirtualGateway extends BComponent` exposes a lazy, transient-only `BVirtualComponentSpace`.
A point inside resolves as the gateway's ORD followed by `|virtual:/A/B/point` — NOT `virtual:/gw/device/point` and NOT
`slot:` (devguide 4.15.6.20 `virtualComponents.txt:68-79`). Each virtual slot is named `SlotPath.escape(virtualPath)`; a load
can add a slot under a parent that is already subscribed, so register the new point with the poll scheduler too. The
space forbids links and structure edits, not property writes; it is not persisted and is GC-cached, tuned by
`niagara.virtual.cache.{maxLifeDefault,minLifeDefault,threshold,thresholdScanRate,threadPoolSize,spacesPerThread}`
(45 s / 25 s / 1000 / 1000 ms / 10 / 5, `VirtualCacheCallbacks.java:941-972`). `[CERT-doc]`
`niagara-help/versions/4.15.6.20/devguide-clean/virtualComponents.txt:68-79`
Use it for on-demand browsing of large address spaces (e.g. a BACnet router with thousands of objects) where creating
a full proxy tree would be prohibitive. [ev: corpus B28 §28.9-28.12] `[ev: corpus B1306 §1306.1 rows 7-8]`
[ev: retro devguide415-nav-subscriptions-tags-ords Δ3]

### 7.4 · `BSerialNetwork` / `SerialComm` — RS-485 twists

`BSerialNetwork extends BBasicNetwork` adds `serialPortConfig` (`BSerialHelper`:
baud/data/stop/parity/port) and `interMessageDelay`. `SerialComm.performInterMessageDelay()`
sleeps the deficit since the last received message (min 10 ms) before each transmit — a
fixed-ms gap, NOT the baud-relative silence prescribed by Modbus RTU spec.
[ev: code basicDriver-rt vineflower BSerialNetwork.java:34-38, SerialComm.java:146-160; corpus B517 §517.3]

---

### 7.5 · `BAlarmDeviceExt` — alarms raised by the device, not by points `[ev: retro t9c-reference-gaps Δ2]`

Use it when the field device sends its own alarm/event notifications (BACnet event notifications, SNMP traps,
an oBIX alarm feed); per-point `BAlarmSourceExt` stays the choice for limits the station evaluates itself.
Official page: devguide `driverAlarm`. Worked client example: opcUa `AlarmExt`, corpus B1226.
Paths below: `D=organized/docSource/docSource-doc/extracted` (original Tridium source), all under niagara-research.

- **Contract** [CERT] `D/driver-rt/javax/baja/driver/alarm/BAlarmDeviceExt.java`: `public abstract class
  BAlarmDeviceExt extends BDeviceExt implements BIRemoteAlarmSource, BIRemoteAlarmRecipient` (`:66-68`); slots
  `alarmClass` (String, default `defaultAlarmClass`) and `lastReceivedTime`, hidden actions `routeAlarm` /
  `ackAlarm` (`:40-65`); implement `doRouteAlarm(BAlarmRecord)` and `doAckAlarm(BAlarmRecord): BBoolean`
  (`:170-174`); `isChildLegal` returns false (`:179-182`) — override it if the ext holds feeds/processors.
- **Declare it on your device** with your own property — `BDevice` has no alarm-ext hook. BACnet:
  `@NiagaraProperty name="alarms" type="BBacnetAlarmDeviceExt"`. [CERT] `D/bacnet-rt/javax/baja/bacnet/BBacnetDevice.java:155-156,372`
- **Recipe — receive:** build the record with the ext as source, `new BAlarmRecord(ext, ext.getAlarmClass(),
  alarmData, BUuid.make())`, put the field point in the `sourceName` facet, `ext.routeAlarm(record)`, then
  `setLastReceivedTime`. `doRouteAlarm` hands it to `BAlarmService.routeAlarm(record)`. [CERT]
  `organized/bacnet/bacnet-rt/vineflower/com/tridium/bacnet/stack/server/BEventHandler.java:893-895,1330-1335`;
  `D/bacnet-rt/javax/baja/bacnet/alarm/BBacnetAlarmDeviceExt.java:121-163`
- **Recipe — ack:** the alarm service routes an ack to a `BIRemoteAlarmSource` source (`doRouteToSource` →
  `ackAlarm` → your `doAckAlarm`). [CERT] `D/alarm-rt/javax/baja/alarm/BAlarmService.java:1003-1006,1108-1114`.
  `doAckAlarm` sends the ack and returns; route the record again only when the device confirms. [CERT]
  `D/alarm-rt/javax/baja/alarm/BIRemoteAlarmSource.java:10-16`. A device with no remote ack (SNMP) sets
  ackTime, `BAckState.acked`, `ackRequired=false` itself and routes. [CERT]
  `organized/snmp/snmp-rt/vineflower/com/tridium/snmp/alarm/BSnmpAlarmDeviceExt.java:197-203`
- **Pitfalls:**
  - The ext must be the record source, or acks never come back to it; carry the real point in `sourceName`
    or `alarmData`. [CERT-doc] `niagara-help/devguide-clean/driverAlarm.txt:10`
  - Offnormal and normal are two states of ONE alarm: without `AlarmSupport` you transition each offnormal
    record to normal yourself. [CERT-doc] `driverAlarm.txt:12`
  - `BDevice.alarmSourceInfo` / `ackAlarm` are the ping-health alarms, not this ext. [CERT] `D/driver-rt/javax/baja/driver/BDevice.java:590-593,689-696`
  - Catch `ServiceNotFoundException` when the station has no alarm service. [CERT] `BBacnetAlarmDeviceExt.java:163-165`
  - Sending station alarms TO a device is a `BAlarmRecipient` whose `handleAlarm` works off the engine
    thread and skips down/disabled devices. [CERT-doc] `driverAlarm.txt:16` Design it against the
    checklist in § 7.5.1.

### 7.5.1 · Custom alarm recipient — design checklist `[ev: corpus B1476 §1476.5]`

A recipient that sends alarms out of the station (a webhook, a message bus, a device) is a `BAlarmRecipient`
subclass. The stock recipients lose an alarm at each step below, and a module recipient repeats each loss unless
its design closes it. Facts are 4.14.0.162. Extra path prefixes, all under niagara-research:
`AL=organized/alarm/alarm-rt/vineflower`, `ND=organized/niagaraDriver/niagaraDriver-rt/vineflower/com/tridium/nd`.
Once the alarm class has stored the record and before it fires the recipients, each loss is of the delivery or of
the stored record [CERT] `D/alarm-rt/javax/baja/alarm/BAlarmClass.java:701-707`, `:720`. A module that ships a
recipient answers the seven items in its design shard. `[ev: corpus B1476 §1476.1]`

1. **Deliver off the alarm worker thread: `handleAlarm` only queues.** Without it one slow send stalls the routing
   of every alarm class and every recipient, and the queue behind the worker grows in the heap. `routeAlarm` is an
   `ASYNC` action queued on the service queue that one worker, `Alarm:ServiceWorker`, drains [CERT]
   `D/alarm-rt/javax/baja/alarm/BAlarmClass.java:482`, `:644-651`; `D/alarm-rt/javax/baja/alarm/BAlarmService.java:587`,
   `:1736`. The recipient's `doRouteAlarm` calls `handleAlarm` (`BAlarmRecipient.java:283-287`); that this runs
   inline on the same worker follows from the action flags (`:239`), `[INFER]`. Hand the alarm to your own bounded
   queue and worker (`types/logic-authoring.md`, bounded `Queue`). `[ev: corpus B667 §667.1]`
   `[ev: corpus B667 §667.2]` `[ev: corpus B1476 §1476.1]`
2. **Never drop without a log line and a failure slot.** Without it an alarm disappears and nothing tells the
   operator. The stock Station recipient ends `handleAlarm` in an empty `catch`
   (`AL/com/tridium/alarm/BStationRecipient.java:76-77`) and does nothing while the station is disabled or in fault
   (`ND/alarm/BNiagaraAlarmDeviceExt.java:229`, `:263`, `:275`);
   in `BRecoverableRecipient`, `sendAlarm` returning false ends the attempt with no queue and no status change
   (`D/alarm-rt/javax/baja/alarm/BRecoverableRecipient.java:435-436`) [CERT]. Its javadoc: false means "failed and no
   retry is needed", and only a thrown exception adds the alarm to the retry queue
   (`D/alarm-rt/javax/baja/alarm/BRecoverableRecipient.java:583-587`) [CERT]. `[ev: corpus B1476 §1476.4]`
   `toolbelt/lint-alarm-recipient-swallow.sh` FAILs an empty or comment-only `catch` in `handleAlarm`, `sendAlarm` or
   `doRouteAlarm` of a class that extends `BAlarmRecipient`, `BAlarmDeviceExt` or `BRecoverableRecipient`;
   `toolbelt/lint-recoverable-recipient.sh` WARNs a `return false` inside a `catch` of `sendAlarm` and, given
   `--target-version` below 4.15.6, a recoverable recipient with no queue of its own and no comment that an alarm gets
   one retry (the 4.14.0.162 disk retry reading is from the source, not run: gap B1476-G3). Both read `extends` in the
   same file: a recipient that inherits through a base class in another file is not seen. `[ev: issue #1238]`
   [CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/alarm/BRecoverableRecipient.txt:8-9`: the
   recipient "allows alarms that could not be sent to be queued and resent at a later time". Not documented by Tridium
   (`lint-recoverable-recipient`, `lint-alarm-recipient-swallow`): the `sendAlarm` return contract, which is read from
   the source above.
3. **Show queue size, last send and last failure as slots on the recipient itself.** Without them the state of the
   delivery is somewhere else: the stock Station recipient declares only `transitions`, `routeAcks` and
   `remoteStation` (`AL/com/tridium/alarm/BStationRecipient.java:43-48`), and its state sits on the station's
   `alarms` extension. Copy the slots of `BRecoverableRecipient`: `status`, `lastSendTime`, `lastFailureTime`,
   `lastFailureCause`, `queuedAlarmCount` (`AL/javax/baja/alarm/BRecoverableRecipient.java:85-91`) [CERT].
   `[ev: corpus B1476 §1476.5]`
4. **If delivery must survive an outage, keep a mark and replay from the alarm database; move the mark only to the
   oldest unsent record.** Without a mark, what waited in memory is gone at a restart; with a mark that jumps, a
   record below it is never sent. The stock Station path keeps `lastSendTime` in a persisted slot (flags 9 =
   READONLY|SUMMARY: `ND/alarm/BNiagaraAlarmDeviceExt.java:107`; `D/baja/javax/baja/sys/Flags.java:183-186`) and
   replays the records with `lastUpdate` above it (`BNiagaraAlarmDeviceExt.java:533`, `:352-368`), but it sets the mark
   to the largest `lastUpdate` of a batch (`ND/alarm/BAlarmChannel.java:257-261`, `:276`) and its queue is memory
   only (`BNiagaraAlarmDeviceExt.java:113`) [CERT]. A record dropped while the station was disabled, one queued at a
   restart and the tail of a failed batch then sit below the mark, `[INFER]` (gap B1476-G1, not run); the rule "mark
   = oldest unsent" is the design answer to that. `[ev: corpus B1476 §1476.3]`
5. **Do not delete a queued item before the send succeeded.** Without it a failure leaves nothing to retry. The 4.14
   disk retry of `BRecoverableRecipient` calls `handleAlarm` and then deletes the file, and `handleAlarm` catches its
   own exception, so the delete does not depend on the send having worked
   (`D/alarm-rt/javax/baja/alarm/BRecoverableRecipient.java:442-452`, `:569-573`) [CERT]; 4.15.6.20 deletes first and
   sends after (bytecode, `[ev: corpus B1476 §1476.5]`). In your own queue, delete or advance the mark only after
   the send returned success.
6. **State the alarm database capacity the design needs.** Without it a waiting record can be evicted: at the default
   500 records the trim removes the oldest alarm time on every append over capacity and reads neither ack state nor
   delivery (`AD=AL/com/tridium/alarm/db/file`: `AD/AlarmStore.java:680-690`; `AD/BFileAlarmDbConfig.java:39-46`)
   [CERT]. The replay of item 4 works only while the record is still in the database, so the loss threshold is a
   count of alarms, not a length of time. Write in the module's commissioning notes the capacity the design needs
   (`Services/AlarmService/alarmDbConfig/capacity`), above the alarms a site can raise in its longest outage.
   `[ev: corpus B1476 §1476.2]` `[ev: corpus B1476 §1476.3]`
7. **On 4.14 do not rely on the persistent queue of `BRecoverableRecipient`.** Without that care a failed alarm may
   get one retry and then be deleted, and files a previous run left are not sent until a new failure counts the
   directory again, `[INFER]`: the order of the calls is certain
   (`D/alarm-rt/javax/baja/alarm/BRecoverableRecipient.java:373-382`, `:405-421`, `:569-573`), the outcome was never
   run (gap B1476-G3). No shipped class extends it (0 of 53 510 files). Build the queue of items 4 and 5 yourself,
   or test the behaviour on the real recipient before relying on it. `[ev: corpus B1476 §1476.5]`

No lint checks this yet (two lints are proposed in #1238).
## 8 · Transport-specific twists — KNX and Z-Wave

### 8.1 · KNX (`eibnetIp` driver)

```java-pseudo
public class BEibnetIpNetwork extends BLoadableNetwork implements EibnetConst, BIService
```

KNX addressing is by **group address**, not by object/property (unlike BACnet). Each proxy ext holds
its group addresses in a `groupAddresses` slot, a `BGroupAddressFolder` (a `BVector`, eibnetIp-rt `com/tridium/eibnetIp/point/BKnxProxyExt.java:54`). The network owns two stack layers as
`@NiagaraProperty` children: `linkLayer` (`BEibnetIpLinkLayer`) for UDP multicast/unicast
EIBnet/IP discovery, and `tunnelLayer` (`BEibnetIpTunnelLayer`) for the tunneled connection.
Per-datatype proxy families: `BKnxBooleanProxyExt`, `BKnxEnumProxyExt`, `BKnxStringProxyExt` —
pick by KNX DPT, not by a single generic proxy ext. Point discovery reads an ETS export (`.esf` session file)
chosen in the point manager's Discover (eibnetIp-wb `com/tridium/eibnetIp/ui/BKnxPointManager.java:367-379`); `BKnxDiscoverDevicesJob`
is a KNXnet/IP device search. [ev: code eibnetIp-rt vineflower BEibnetIpNetwork.java:28-35; corpus B1357]

### 8.2 · Z-Wave (`zwave` driver)

```java-pseudo
public class BZWaveNetwork extends BBasicNetwork implements ZWaveMessageConst
```

Z-Wave device discovery ("inclusion") is not a one-shot job — it is a persistent lifecycle.
Each `BZWaveDevice` adds a `BInclusionMonitor extends BComponent` as a hidden, transient `inclusionMonitor`
slot (flags 71, `BZWaveDevice.java:1783-1786`), so it is not persisted; it tracks completion flags
(`commandClassParsingComplete`, `wakeUpDataRetrievalComplete`, `associationsRetrevalComplete`,
etc.) as readonly properties. Inclusion succeeds only when all complete and every command class is processed
(`getIsInclusionSucessful`, `BInclusionMonitor.java:477-479`). [ev: code BInclusionMonitor.java:26-52; corpus B1384]

Command classes: the network maps each class id to a registered `BCmdClassObject` subtype
(`getCommandClassInstance`, `BZWaveNetwork.java:2292-2299`), whose `addCmdClass` adds the matching proxy points
under the device (`BZWaveDevice.java:1081-1084`); `BZWaveCommandClass` is a frozen enum of class IDs. Firmware
upgrade is for the Z-Wave option card: the `.hex` image ships in the jar and is copied to `/tmp` before upload
(`comm/serial/fw/BZWaveFirmwareUpgrade.java:41-54`); device templates (`.info`) are read from the station's
`^zwaveDevTemplates/` first, then from the jar (`BZWaveDevice.java:588-600`). [ev: corpus B1102] [ev: corpus B1384]

---

### `getDeviceManagerSubscribeDepth()` — deep slot-tree discovery `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ20]`

**Override `getDeviceManagerSubscribeDepth()` in a `BNNetwork` subclass to return >1 for deep slot trees (PD-20):** the default implementation is hardcoded to return `1` (`BNNetwork.java:174-183`, docSource). It is the subscribe depth of the auto device manager (`NDeviceModel.getSubscribeDepth()`, ndriver-wb `device/NDeviceModel.java:84-87`, docSource; also sent to the ux manager as `sd`). When the manager's columns must show values deeper in the device tree, return that depth (e.g. `3`). It does not drive discovery or polling: proxy points subscribe through their own exts `[INFER]`.

```java-pseudo
@Override
public int getDeviceManagerSubscribeDepth() {
    return 3;  // levels below the network the device manager subscribes
}
```

`[ev: corpus B1072]`

**`NMgrControllerUtil.makeCommands()` turns the network's agents into device-manager commands — the NATIVE device-manager-agent extension point (PD-14):** it filters `network.getAgents()` with `AgentFilter.is(BINDeviceMgrAgent.TYPE)` and wraps each agent in an `NDeviceMgrAgentCommand`; the point-manager variant filters the device and point-ext agents for `BINPointMgrAgent` (ndriver-wb `ui/NMgrControllerUtil.java:92-98,121-141`, docSource). This is NOT CCN-specific — any `BNNetwork` subclass may override `getAgents()` to add or drop agents, or register a `BINDeviceMgrAgent` on the network type through the standard agent registry `[INFER]`. `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ14]` `[ev: corpus B1066]`

---

## 9 · Vendor/platform driver reference patterns (wave-3 survey)

Reference archetypes from obixDriver, lonworks, honBACnetUtilities, niagaraDriver, mbus, and opc modules. Our own modules stay at rung 0–1; these sections exist for scope discussions and as copy references only.

### 9.1 · oBIX driver vs. servlet — local-export-discover idiom [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ1]

**Driver vs. servlet decision:** use the Network/Device/ProxyExt driver pattern for bidirectional telemetry where the external system initiates reads/writes and the driver provides subscription + polling. Use a `BWebServlet` / SPA when you need a browser-facing UI on top of data that already lives in the station.

**Local-export-discover idiom** (pushing local N4 data outward, e.g. oBIX export): resolve the `slot:/` ORD to the station component space, then filter children by `BIWritablePoint` to discover exportable points. Iterate the filtered set to build the export payload; no separate Network subclass is needed for a pure-export path `[INFER]`.

```java-pseudo
// Resolve the local station root and collect its writable points for export
BOrd root = BOrd.make("slot:/");
BComponent space = (BComponent) root.get(base, cx);   // base: any mounted component
for (BComponent child : space.getChildComponents()) {
    if (child instanceof BIWritablePoint) {
        BControlPoint wp = (BControlPoint) child;
        // push wp.getOutStatusValue() to the external system
    }
}
```

Separate the discovery walk from the push loop — discovery is a one-time enumeration; push is per-cycle. [ev: corpus B1094]

### 9.2 · LonWorks — NV-binding UX is not a point list [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ2]

LonWorks commissioning requires three **distinct** manager patterns — do NOT collapse them into a single point-list table:

| Phase | Pattern |
|-------|---------|
| **XIF/LNML typing** | The `.xif` / `.lnml` interface file types each network variable (NV): `BLocalNvManager` keeps the LNML ORD and the parsed type as slot facets (`LnmlOrd`, `XType`), and a device's NV table is learned when the device is added (`learnNv()`), not by a separate scan. A manager that shows raw values before typing misleads `[INFER]`. |
| **Changeable-NV type editing** | NVs whose SNVT type is declared changeable get their own panel, `BChangeableNvManager` (a `BWbComponentView`, not a table manager), which changes the NV type and offers to delete the links and proxy points the change breaks. NV bindings live in `BLonLinkManager`. |
| **Service-pin commissioning** | Pressing the device's service pin raises `BLonNetmgmt.servicePinReceived`; the device manager matches the Neuron ID to a table row and selects it, and `doCommission()` then maps that Neuron ID to a subnet/node. |

NV-binding UX is a separate workflow from point-list monitoring. Merging them into one manager produces a table that is either incomplete (pre-typing) or misleading (post-typing polluted by unbound NVs) `[INFER]`. [ev: corpus B1095]

### 9.3 · OEM-on-stock-driver patterns (honBACnetUtilities) [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ3]

When building an OEM module on top of a stock Tridium driver (e.g. the stock BACnet driver), four patterns avoid duplicating the stock driver's architecture:

| Pattern | Mechanism |
|---------|-----------|
| **Type-float slot** | The OEM device manager (`BHonBacnetDeviceManager extends BBacnetDeviceManager`) floats the OEM device type to index [0] in `getNewTypes()`, `doAdd()` and `doNew()`, so it is the default choice — no Manager subclass per device family. |
| **Two-anchor manager mount** | One manager is `@AgentOn` two tree locations (`BHonBacnetAlarmManager` on `HonBacnetAlarmDeviceExt` and `HonBacnetNotificationClassFolder`) and dispatches on `instanceof` in `doLoadValue()`. |
| **Dual FE registration** | A thin subclass of the stock FE is `@AgentOn` the stock type (`BHonBacnetBitStringEditor extends BBacnetBitStringFE`, WB render path only) next to a fresh `BWbFieldEditor` `@AgentOn` the OEM wrapper type (`BHonBacnetBitStringFE`); each FE is registered on its own type, so they coexist. |
| **ORD-carrier navigation** | rt point types carry an ORD (`getAlarmViewHyperlink()`); a WB dialog reads it per point and `BHonWbService.hyperlink(ord)` syncs the space on a background thread, then hyperlinks. |

See also `types/wb-widgets.md §Plugin-extensible device-type manager via SPI` for the complementary WB-side pattern. [ev: corpus B1096]

### 9.4 · Command-driven manager SPI — BStationMgrCommand registry discovery [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ4]

`BStationMgrCommand` is a registry-discovered command SPI for adding toolbar commands to the Niagara-driver station manager (`BStationManager`, `@AgentOn niagaraDriver:NiagaraNetwork`). Key points:

- Implementers register via a plain `<type>` in `module.xml`; `makeCommands()` discovers them via `Sys.getRegistry().getConcreteTypes(BStationMgrCommand.TYPE.getTypeInfo())` and keeps those whose `isCommandActive(mgr)` is true (niagaraDriver-wb vineflower `BStationManager.java:302-311`) — no static registration call required.
- **Session-keyed learn state:** `BNiagaraFileManager`'s `State` saves the Fox session id it learned under and drops the cached learn roots when the id changes on restore (`file/BNiagaraFileManager.java:238-266`), so a reconnect never shows a stale learn table. Do NOT keep session learn state in a static map.
- **Offline `.bog` guard:** `BStationMgrTable.reload()` checks `getSpace().getType().is(BBogSpace.TYPE)` and never subscribes `FoxService.serverConnections` against an offline `.bog` (`BStationMgrTable.java:43-48`); gate live-only work the same way.
- **`CredentialsColumn` lease + `newCopy`:** the column's `load()` leases the `BClientCredentials` and returns `val.newCopy()` with the `BPassword` copied in; `save()` copies the same way (`BStationManager.java:330-370`). Never hand the live `BCredentials` to the edit row.
- **History ids an import descriptor stores:** a driver that creates, copies or renames history extensions, or imports
  histories, reads `types/logic-authoring.md` § History identity (six rules: the stored id, rename, move, copy, delete,
  import). `[ev: corpus B1485 §1485.6]`
- **Shorthand `HistoryId`:** match an existing import with `id.equals(impId) || impId.equals(id.toShorthand(stationName))` (`history/NiagaraImportLearn.java:85-86`); `BHistoryId.make(deviceName, historyName)` builds an id (history-rt `BHistoryId.java:54`).

[ev: corpus B1097]

### 9.5 · Field-bus protocol driver archetype — dual-addressing discovery wizard (M-Bus) [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ7]

M-Bus and similar field-bus drivers require a **dual-addressing discovery wizard**: `BMbusDeviceManager.doDiscover()` offers five discovery modes (database scan, single device, primary-address range, full secondary scan, secondary-address scan) across both address spaces (B1100); the scan shapes below are protocol background `[INFER]`:

| Phase | Address type | Range | Manager pattern |
|-------|-------------|-------|----------------|
| **Primary scan** | Primary address (1 byte, 0–250) | Linear; one request per address | Progress bar; abort on first valid response per address |
| **Secondary scan** | Secondary address (8 bytes: manufacturer + ident + medium + version) | 2³² filtered bitmask walk | Wildcarded broadcast; narrows on each confirmed response |

Additional patterns for field-bus protocol drivers:
- **Multi-baud scan:** the wizard must iterate across supported baud rates (300 to 38400, mbus-rt `BMbusBaudRate.java:47-54`) if the device baud rate is unknown at commissioning; cache the confirmed baud on the device component.
- **Manufacturer-specific data model:** `DataRecord` (DIF + VIF + data) is decoded differently per manufacturer extension code; the driver keeps manufacturer-specific layouts as station data: a `ManuSpecDataNetworkExt` holds `ManuSpecDef` components whose elements give `offset`/`length`/`byteMask`/`bitMask`/`orFlag`, edited by `BManuSpecDefManager`/`BManuSpecDefElementManager` and referenced via `manuSpecDefElementOrd`, so a new manufacturer needs no code change.
- **Hardcoded-facet lint candidate:** when a history import assigns `facet precision=4` independently of the proxy point's `-exponent` facet, the two can diverge silently. Flag this mismatch in import-learn flows (see `types/issues-and-gotchas.md §H1` for the proposed lint). [ev: corpus B1100]

[ev: corpus B1100]

### 9.6 · Protocol-adapter manager — action-slot bridge and structured error decode (OPC) [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ10]

This section is about the classic OPC DA (COM) manager. For OPC UA client/server and for choosing a data-egress channel see § 10. `[ev: retro t9c-reference-gaps Δ7]`

OPC and similar protocol-adapter drivers expose three recurring WB patterns that differ from standard BACnet/Modbus drivers:

**Action-slot bridge:** OPC items are proxy points (`OpcPointModel.newInstance()` auto-attaches a `BOpcProxyExt`); the WB→rt→COM bridge is action-slot invocation (`submitDeviceDiscoveryJob`, `discover()`, `invoke(BOpcDaClient.setSecurity)`). Keep the COM/native error handling inside the driver layer: the JNI bridge throws `HresultException` (an `OpcException`) whose `toString()` decodes the HRESULT with `OpcEnv.getDescription` (opc-rt vineflower `jni/HresultException.java:6-24`), and the point device ext turns a failure into `writeFail(msg)` on the points (`client/point/BOpcPointDeviceExt.java:668-681`).

```java-pseudo
// Inside the driver comm layer: a failed COM call through the JNI bridge (peer is an OpcGroup, opc-rt)
try {
    syncIo = peer.getSyncIo();               // OpcGroup.getSyncIo() throws OpcException
} catch (Exception e) {                                   // HresultException: "[hex - description] msg"
    for (BOpcProxyExt ext : points) ext.writeFail(e.getMessage());
    return;
}
// The WB view never sees the exception; it reads the point's fault cause
```

`getSyncIo()` is an `OpcGroup` method of the OPC driver, not a general driver API, and the opc module is not in the
4.15.6.20 docSource: the cites are the decompiled opc-rt `jni/client/da/OpcGroup.java:40` (`public OpcSyncIo
getSyncIo() throws OpcException`) and `client/point/BOpcPointDeviceExt.java:666-668` (`this.peer` is the `OpcGroup`).
`[ev: code OpcGroup.java:40]` `[ev: code BOpcPointDeviceExt.java:666-668]`

**Lazy hierarchical browse:** OPC address spaces can contain millions of nodes; do NOT eagerly expand the full tree on manager open. `OpcPointLearn.getChildren()` checks a lazy flag (`getKidCheck()`) and only then calls `r.discover()` (COM `IOPCBrowse.Browse()`) under a 10 s lease; the manager clears the learn table on focus because COM browse sessions expire.

**Security-gated state:** OPC security (DCOM, certificate-based OPC-UA) may leave the connection in a partially authenticated state. `BOpcPointManager.isFocusTraversable()` reads `BOpcDaClient.getServerSecured`; if it is set, it clears it and marks `IsUserLoggedIn`, and saved learn state is never restored while `IsUserLoggedIn` is set. There is no `SECURITY_FAULT` status in `BStatus`; security edits go through `BOpcDASecurityView`. [ev: corpus B1103]

## 10 · OPC UA and the data-egress choice `[ev: retro t9c-reference-gaps Δ7]`

Full guides (read them, do not re-derive): niagara-research `docs/opc-n4-guide.md` (recipes §2-§4, type and
status mapping §5, pitfalls §8, 4.15 differences §11) and `docs/n4-data-access-guide.md` (decision table §1,
channel families §4, security baseline §5). Corpus blocks B1222-B1281. Code paths below are under
niagara-research `organized/`; `C=opcUaClient/opcUaClient-rt/vineflower/com/tridium/opcUaClient`,
`S=opcUaServer/opcUaServer-rt/vineflower/com/tridium/opcUaServer`.

- **Two stacks.** OPC DA = module `opc` (COM/DCOM, Windows only, licence `tridium:opc`; § 9.6). OPC UA =
  `opcUaCore` + `opcUaClient` + `opcUaServer` (`opc.tcp`, JACE and Windows). [CERT]
  `opc/opc-rt/vineflower/com/tridium/opc/client/BOpcNetwork.java:323-324`; `docs/opc-n4-guide.md` §7; `[ev: corpus B1222]`
- **Client** is an ndriver stack: `BOpcUaNetwork extends BNNetwork` (licence `tridium:opcUaClient`),
  `BOpcUaDevice`, `BOpcUaClientPointDeviceExt`, `BOpcUaClientProxyExt`. Reads are subscriptions only
  (`publishInterval`), no poll. [CERT] `C/BOpcUaNetwork.java:42,70-71`; `docs/opc-n4-guide.md` §3, §7
- **Server** is a driver network too, not a service: `BOpcUaServer extends BNNetwork` (licence
  `tridium:opcUaServer`) → `BOpcUaNamespace extends BNDevice` → server proxy exts. It exposes ONLY the points
  you add; each is Export (links the source `out`, read-only node) or Import (links into an `inN`, offered
  only for writable sources). [CERT] `S/BOpcUaServer.java:175,344-345`; `S/BOpcUaNamespace.java:121`;
  `S/point/BOpcUaServerProxyExt.java:148-152`; `S/point/BOpcUaServerLearnPointEntry.java:121-128`
- **Namespace-index drift is handled for discovered points:** on subscribe the client rewrites `ns=` from
  the stored `nameSpaceUri`; a hand-made point with an empty `nameSpaceUri` is not remapped. [CERT]
  `C/point/PointSubscribeCmd.java:34-40`
- **Certificates** live in the station's CertManagerService key/trust stores; approve the peer per
  `host:port` in Allowed Hosts, again after a cert is regenerated; use Basic256Sha256 + SignEncrypt and turn
  off Basic128Rsa15 and anonymous tokens. `docs/opc-n4-guide.md` §3, §4, §8 `[ev: corpus B1244]`
- **Server status and authorization differ by release:** 4.14 publishes every value as Good and has no
  per-user authorization; 4.15.3.28+ sends Bad/Good_NoData and has RBAC for user-name sessions only.
  `docs/opc-n4-guide.md` §5, §11 `[ev: corpus B1280]`

**Egress decision** — the full per-job table is `docs/n4-data-access-guide.md` §1; the module builder's cut:

| Consumer | Channel | Who initiates | Note |
|---|---|---|---|
| SCADA / third-party read-only | OPC UA server, curated namespace | client pulls/subscribes | UserName + SignEncrypt; RBAC only on 4.15.3+ |
| Off-station app, BI, alarm feed to systems | oBIX server `/obix` | client pulls (Watch, history query, `alarmFeed`) | a read user sees the whole tree; needs the oBIX export licence |
| Cloud, outbound only | MQTT (`types/cloud-connector.md`) or an edge poller | the station pushes | strings only; publishes drop while disconnected |
| Another BMS | BACnet/IP export | peer reads/writes | no auth on BACnet/IP; writes run as station user `BACnet` |
| On-site HMI, narrow write API | custom `BWebServlet` (`dashboard.md`) | browser pulls JSON | write with the real user Context; CSRF is yours |
| Station-served page, few live values | BajaScript (`dashboard.md` § Reading the station directly) | browser subscribes | the user's own permissions |

## 11 · Field-bus rules — BACnet export, MS/TP and Modbus

Rules that decide field behaviour when our module's points sit on, or are exposed through, the stock BACnet and
Modbus drivers. Guide paths are `niagara-help/versions/4.15.6.20/guides-clean/`.

### 11.1 · Exposing values over BACnet `[ev: retro devguide415-r2-drivers-protocols Δ5]`

- **Never enable an export priority our module drives.** Each priority level ticked in a writable export
  descriptor's `bacnetWritable` links that `inN` of the source point to the descriptor; the guide warns "Do not
  select any priority level already linked or in use by the system, otherwise control contention occurs"
  (`Bacnet/AddandEditExportObjectsWindow-540E5726.txt:27` "cannot be edited"). Reserve our level (`in8`, `types/logic-authoring.md`
  § Authoring a driver) and list the levels left to remote writers in the module README.
- **Remote writes run as the station user `BACnet`,** which has no permissions until granted: give it Operator
  write on the category that holds the exported points and a non-blank password
  (`Bacnet/ConfiguringExportedObjectsForWriteB-5410ADDB.txt:7-29` "By default, the BACnet driver provides external BACnet").
- **Exported enums need ordinals 1..n with no gaps.** An `EnumPoint`/`EnumWritable` whose range starts at 0 or
  has gaps "does not export to BACnet", with no error (`Bacnet/TypesOfObjectsToExportBACnet-540D731F.txt:17` "Multi State Input").
  Import-side non-contiguous ranges: `types/logic-authoring.md` § BEnumRange authoring grammar (its Non-contiguous-ordinal gotcha). Gotcha H5.
- **The N4 level is the BACnet priority.** A proxy write goes out as `WriteProperty` at the winning N4 level and
  relinquishes the old level (vineflower bacnet-rt 4.14.0.162 `javax/baja/bacnet/point/BBacnetProxyExt.java:528-547`;
  corpus B544 §544.5), so a device program writing at priority 1-7 beats our `in8` in the device's own array.
  A Px virtual-point write goes out at priority 16 unless the ORD carries `;priority=N`
  (`Bacnet/ConfiguringVirtualPointsInPxViewsBA-5398ED55.txt:29` "By default, in the case of a write", `Bacnet/VirtualComponentsBACnet-53942D00.txt:59-60` "priority=X, which indicates the priority at which the"). `[ev: corpus B1327 rows 4-7]`
- **A Fallback (`set`) write reaches a BACnet device at priority 16:** `PointCmd` sends a write at the fallback level,
  or to a non-prioritized point, with no priority tag (`WriteProperty` without a level, which the device reads as 16;
  `PointCmd.java:186-198` in 4.15.6.20, the retro read `:206-215`). A controller holding the object at priority 1-15
  ignores it while Niagara shows ok. Commissioning reads each writable's device priority array once.
  `[ev: retro client-e-dashboard-live-check Δ14]`
- Owed Go lints G85 `bacnet-export-inN-contention` and G86 `bacnet-export-enum-range` (ledger).

### 11.2 · MS/TP and COV `[ev: retro devguide415-r2-drivers-protocols Δ6]`

- **COV is a tuning-policy setting:** `Use Cov`, `Cov Subscription Lifetime` (default 15 min) and `Accept
  Unsolicited Cov` (default false) live on the BACnet tuning policy (`Bacnet/bacnet-BacnetTuningPolicy.txt:24-29` "Cov Subscription Lifetime");
  bind MS/TP and IP devices to separate policies (`Bacnet/AddingATuningPolicyBACnet-4FD602EE.txt:11` "Configuring BACnet proxy points to reference different tuning").
- **Plan MS/TP addresses with `toolbelt/mstp-plan.sh`, never by hand:** for controllers addressed by DIP
  switches it prints MAC, switches ON and device ID (`--id-base` + MAC) per device, and refuses a reserved MAC
  (0-3: the JACE and spare masters), one above the trunk's `maxMaster`, one the switches cannot set, or a MAC /
  device ID already on the trunk (`--existing` CSV `mac,device_id`). One field job recomputed the table by hand
  three times. `[ev: retro mstp-plan Δ1]`
- **What `mstp-plan` checks against Max Master, and on what that rests** `[ev: issue #1292]`: by default one value
  (`--max-master`, 127) and a MAC above it is refused; that is a plan rule, not a station one, because the station's
  Java link layer compares nothing and only forwards Max Master to the coprocessor or the native daemon
  (`BBacnetMstpLinkLayer.java:92-101`, `:305`, `:391`) `[ev: corpus B1483 §1483.2]`. The value that decides whether a
  device at a high MAC joins the ring is, in the vendor texts, the one held by a master whose Poll For Master range
  reaches that MAC, in practice the highest-MAC master. That is vendor text and an inference, not the standard (its
  text is not on disk: gap B1483-G3). Niagara's own page says "Set the Max Master to the highest known master device on
  the network with possible room for expansion" [CERT-doc] `niagara-help/guides-clean/Bacnet/ConfiguringTheMSTPPort-4DD0ADFC.txt:36`.
  `--max-masters mac:max,mac:max` lists the known masters (the station is one, at `--station-mac`, default 0, holding
  `--max-master`): a device MAC is then refused only when no master below it has a Max Master at or above it, and the
  table names the master that covers it ("covered by 62"). When the station is the highest-MAC master, its own value is
  the one that counts. A highest-MAC master whose Max Master is more than `--max-gap` (default 10, a figure of ours: the
  sources say "with room", not how much) above the highest MAC is a warning, since the gap makes every wrap-around scan
  long (a dead neighbour costs a usage timeout per address scanned). Without the option nothing changes.
  `[ev: corpus B1483 §1483.2]`
- **BACnet Discover finds nothing on a second trunk until its network is selected:** the Discover dialog's
  Networks filter defaults to the first network; select the MS/TP network (Send Global, wait ~20 s) before
  concluding the controllers are offline. A point's `binaryInput:N` / `analogInput:N` is the BACnet object
  instance, not the controller's terminal number: map terminals from the controller's own IO configuration.
  `[ev: retro field-commissioning-notes Δ2]`
- **A Spyder's Load from Library moves the FILT input to DI1:** after loading a library application, read the
  controller's input assignments again before trusting a point that was mapped earlier; the Discover Networks filter
  (Send Global, ~20 s), `binaryInput:N` as the object instance and the stock Modbus Async Device Manager are the
  rules above and under § 11.3. `[ev: issue #881]` (retro R3 ΔU21)
- **Large MS/TP trunks:** a Boolean `skipUpload=true` slot on a `BacnetDevice` skips the device-object upload
  at station start (`Bacnet/TroubleshootingBACnet-4FF09FBA.txt:27,57-58` "Any BacnetDevice with a Boolean slot named Skip"); a duplicate Device ID faults the
  device (`:17`).
- **Worst-case wait per request = `apduTimeout` × (`numberOfApduRetries` + 1)** — defaults 3000 ms and 3 on
  `BLocalBacnetDevice`; ping and poll threads queue behind it (corpus B1190 §1190.2, live on the client A TC500:
  10 s × 4 = 40 s). Raise the timeout only with the retry count in view.

**MS/TP trunk sheet — one table to fill in per trunk** `[ev: issue #1293]`: the numbers a trunk design needs, each row
marked **vendor** (a printed figure of a manual, not the standard), **code** (a value the Java side sets or forwards),
**derived** (arithmetic on those, not measured) or **unknown**. No figure is called "from the standard" without a clause:
the manuals cite the standard and a wiring guideline without one, and the standard's text is not on disk
(requires-source, gap B1483-G3). `[ev: corpus B1483 §1483.3]` `[ev: corpus B1483 §1483.4]` `[ev: corpus B1483 §1483.5]`

| Row of the sheet | What to write | Class and source |
|---|---|---|
| Station MAC and Max Master | the station's MAC (0 to 127) and its Max Master; both are slots with facets 0 to 127 that the station forwards to the coprocessor or the native daemon | code (`BBacnetMstpLinkLayer.java:92-101`, `:305`, `:391`); what a value does for the ring is vendor text and an inference (see the `mstp-plan` bullet above) |
| Each device: MAC and Max Master | one row per device; judge the MACs with `toolbelt/mstp-plan.sh --max-masters` | vendor (the device's own manual) |
| Baud | 9600, 19200, 38400, 57600, 76800 or 115200 | code (the baud enum); every rotation figure below depends on it |
| Length, in metres, and its class | write the printed figure and its class "vendor": 1200 m (4000 ft) up to 76.8 kbps and 800 m at 115.2 kbps are the lowest printed (products print 800 m, 1000 m, 2400 ft and 2600 ft at 115.2 kbps) | vendor; "about 200 m at 115200 baud" has no source: no document on disk gives it |
| Loads, in unit loads | count unit loads, not devices: Niagara's page says 31 devices at full load up to 127 at quarter load, an electrical statement with no performance figure | vendor and Niagara help (`[CERT-doc]`); vendor figures of 40 to 45 devices per segment depend on traffic (one manual states 450 messages per minute per channel) |
| Max Info Frames and usage timeout | leave 20 frames (range 1 to 100) and 20 ms (20, 35 or 85) unless a measurement says otherwise | code defaults (`BBacnetMstpLinkLayer.java:97-100`); the station's poll service keeps 2 requests in flight, so a value above a few frames cannot raise its poll rate `[INFER]` |
| Idle rotation, tokens per second, dead-neighbour recovery, poll-list ceiling | run `toolbelt/mstp-rotation.sh --baud B --masters N`: 30 masters give 430 ms and 2.3 tokens per second at 9600 baud and 91 ms and 11.0 at 76800; a dead neighbour costs 0.46 to 0.62 s, nearly flat across bauds, because the usage timeout dominates | derived, not measured (gap B1483-G5); the script labels every line |
| `Tokens` baseline | read the `Tokens` rate after commissioning and write it beside the derived figure; a large difference means traffic from other masters or postponed replies | measured on the trunk; unknown until read |

"Max Master above the highest MAC adds scan time to every cycle" is not what the sources say: the extra scan is one Poll
For Master per 50 tokens at the top node, and the cost shows in recovery after a neighbour dies. `[ev: corpus B1483 §1483.5]`

### 11.3 · Modbus data `[ev: retro devguide415-r2-drivers-protocols Δ6]`

Lint scope: Modbus traps are station configuration, not module source, so no source lint covers them;
`toolbelt/bog-audit.sh` CHECK27-29 read a station's `.bog` for three of them (a 2- or 4-register writable on single-register
writes, a master-writable slave range with `criticalData` false, a five-digit reference in the `hex` address format); see
[drivers-modbus.md](drivers-modbus.md) for the decision, the evidence and what is not checked. `[ev: issue #1554]`
`[ev: issue #1621]`

- Integer is unsigned 16-bit; Long/Float take two registers; Double and Long 64-bit take four (new in 4.15)
  (`Modbus/ModbusData-5FD097AE.txt:18,23,28,34,37` "Integer represents an unsigned 16-bit numeral using a").
- Byte order for 32/64-bit values is set on the network or the device, default `Order3210` (big-endian)
  (`Modbus/modbusAsync-ModbusAsyncNetwork.txt:25-28` "the byte-order used to assemble or receive floating-point"). Modbus carries no type metadata, so a wrong order still
  reads `{ok}` with a zero or absurd value `[INFER]` — check one known value at commissioning. Gotcha H4.
- Writes are rounded and clamped by data type (Integer 0..65535, Signed Integer -32768..32767; Float and Double
  not rounded) (`Modbus/ModbusData-5FD097AE.txt:64-79` "The Modbus driver’s NumericWritable proxy points, which write").
- Wire addresses are zero-based: holding register 108 in a vendor sheet is address 107
  (`Modbus/ModbusRegisters-5E427D5B.txt:33` "Data addressing (at least in decimal and hex").
- **One writable proxy point per register per device:** `BModbusClientProxyExt` checks it in `started()` and
  `changed(dataAddress)`; a second writable point on the same register logs "Duplicate Writable point for register
  address" and its address is reset to `Hex:-1` (fault "Illegal Modbus address"). A copy of a writable point on
  its own device therefore lands at `Hex:-1` until it gets its own register; read-only points are not checked
  (live 4.15 lab). Add Modbus devices and points with the stock Modbus Async Device/Point Manager — a vendor
  manager view can throw on a device without the vendor's device config. `[ev: retro field-commissioning-notes Δ3]`
- Modbus has no priority array: the 16 N4 levels resolve to one value before the wire (corpus B544 §544.5).
  `[ev: corpus B1327 row 10]`

### 11.4 · Weak peers — capability overrides and queue depth `[ev: retro devguide415-r2-drivers-protocols Δ10]`

- **Capability overrides are a last resort.** For a BACnet device that claims what it cannot deliver, the
  bacnetUtil children `RpmOverride`, `SegmentationOverride`, `ApduSizeOverride` and `ServicesSupportedOverride`
  correct the claim; the guide calls them "features of last resort", temporary until firmware or network fixes
  (guide 4.15.6.20 `EngNotes/BACnetOverridingADevice.txt:19` "Device overrides provide temporary solutions to problems that"). Record each one in the site runbook.
- **Expose bounded queues as diagnostics.** Stock MS/TP diagnostics count queue-full events (`rxQ_full`,
  `apptxq_overflow`; `EngNotes/bacnetUtil-Tokens.txt:18-20,59-60` "The number of times that both positions of"). A custom driver should show its own comm or
  write queue depth and overflow count the same way (the spy page in `types/observability.md` § 2, plus a
  read-only transient slot when a dashboard or alarm must see it `[INFER]`) and baseline it per trunk.
  `[ev: corpus B1336 rows 4,6]` Watch-client leases and 503 back-off: `types/cloud-connector.md` § 10.

---

## 12 · Testing a driver [ev: retro r10-dr1-driver-doctrine Δ7]

The Baja offline boundary decides the tier: a `BComponent` needs a running NRE (`types/moduleTest.md`
intro), and the network, device, point device ext, proxy ext and comm configs are all components, and
`BIpAddress` is a `BStruct` (`ndriver/datatypes/BAddress.java:21`). Nothing NDriver-shaped is constructed in a WSL
JUnit run until it has been proven to load there `[INFER]`. The devkit wizard ships no NDriver test template (its
only driver test template is the video driver's,
`organized/devkit/devkit-wb/extracted/gradle/videodriver/BNfooVideoDriverTest.java.vm`).

| What | Tier | How |
|---|---|---|
| Frame encode/decode, checksum, escaping, length and bounds checks, error flag, tag extraction | **pure JUnit (WSL)**, `toolbelt/run-pure-test.sh` | Keep the byte layout in a Baja-free codec (`byte[]` ↔ plain fields, as `XCodec` in § 1.10); the `NMessage` / `LinkMessage` classes only delegate. Feed truncated, oversized and resynchronising frames. |
| Correlation rules: which request a response completes, error → `FAILED_RESPONSE`, wrong sender | pure JUnit on the codec's tag and sender fields; the `NComm` path in a station test | § 1.7, § 1.9 |
| Ping, read, write, timeout and retry against a device | **`BTestNgStation` + loopback mock** (`types/moduleTest.md` § TEST-G1) | The test opens a `DatagramSocket` / `ServerSocket` on `127.0.0.1` port 0 that answers with canned frames, adds the network and a device pointing at that port under the station's driver container, and waits with `TestHelper.assertWillBeTrue` (§ TEST-G2), never a fixed sleep. A mock that stops answering drives the timeout and DOWN paths. |
| Proxy-ext status (`readOk` / `readFail`, DOWN propagation, tuning, fatal licence faults) | `BTestNgStation` | assert on the point's `status` and `faultCause` slots |
| Discovery leaves and the manager | leaf mapping (`updateTarget`, `isExisting`) in `BTestNgStation`; the manager by hand in Workbench | § 1.11 |

- Never point a test at a real device or a site address; the mock binds an ephemeral loopback port, so two
  suites can run at once. The course's traffic-light simulator (`Lab11 NDriver/trafficLightServer.zip`) is an
  out-of-process mock for a manual check, not a test fixture `[ev: corpus B1239 §1239.4]`.
- Each codec test must bite: drop a bounds check or the tag override and see a test go red before calling the
  suite done (`types/moduleTest.md` § What to test in a moduleTest vs pure JUnit).
- `toolbelt/scaffold-module.sh <Name> <out> --vendor <v> --type driver` emits an NDriver module (fixture `fixtures/MinimalDriver`)
  whose codec srcTest runs with `run-pure-test.sh`. Its `-rt` part needs `api(":alarm-rt")` (BDevice is an alarm
  source, javac stops without it) and its `-wb` part `api(":bajaui-wb")` for the manager's widget base
  `[ev: retro r10-dr2-driver-scaffold Δ1]`.
- **Verify gate, driver mode.** `toolbelt/verify-module.sh --src <module-dir> <jar>` treats a profile dir as a driver
  module when a class under its `src` extends a network or device base (`BDeviceNetwork`, `BLoadableNetwork`,
  `BBasicNetwork`, `BSerialNetwork`, `BNNetwork`; `BDevice`, `BLoadableDevice`, `BBasicDevice`, `BNDevice`), directly or
  through its own classes, and adds five rows: `driver-scaffold` (lint-driver-scaffold, always on, § 5),
  `driver-comm-config` (no network or device slot holds a bare `BUdpCommConfig`/`BTcpCommConfig`, § 1.9),
  `driver-discovery-alive` (every `getDiscoveryObjects` calls `isAlive()`, § 1.11), `driver-server-enabled` (a
  `BTcpCommConfig` subclass never defaults `serverEnabled` to true, § 1.6) and `driver-manager` (a point manager is
  `@AgentOn` the driver's point device ext, § 1.6; a `BBasicNetwork` driver ships a manager `@AgentOn` its network or
  device, PD-01 § 1.3). Any other module prints no driver row. The enum-proxy range (§ 2) is a station facet set at
  commissioning, so the gate does not check it `[ev: retro r10-dr4-verify-driver Δ1]`.

### 12.1 · The scaffold's station test, and how it ran `[ev: retro r10-dr5-driver-exemplar Δ1]`

The driver scaffold ships `srcTest/test/com/<vendor>/<Mod>/B<Mod>LoopbackTest.java` (a `BTestNgStation`, registered
only in `moduleTest-include.xml`) and `<Mod>LoopbackDevice.java`, a plain-Java mock on `127.0.0.1` port 0 that
answers with the driver's own codec and records every request, answered or not. Six cases, each waiting with
`TestHelper.assertWillBeTrue`: an answered ping calls `pingOk` (a fresh `health.lastOkTime`; a new device is not
down before its first ping, so `!isDown()` alone proves nothing), an unanswered ping makes the device down, a
subscribed proxy reads the register with status ok, a write reaches the mock, a poll timeout faults the point and
is followed by a ping, and the network's `submitDiscoveryJob` action finds the mock.

What ran (2026-10-24, OptimizerSupervisor 4.14.0.162, scaffold `DemoDriver`, throwaway signer):
- `build.sh` into a mirror: `verify-module: 27 passed, 0 failed, 9 skipped, 0 warned -> ALL PASS`, the moduletest
  row `PASS  moduletest … moduleTest-include.xml present` (DR2's WARN is gone); `./gradlew :<Mod>-rt:moduleTestJar`
  (same mirror isolation) compiles the test and installs `<Mod>-rtTest.jar`.
- `niagaraTest` only execs `<niagara_home>/bin/test <target> [-groups:…] [-output:…]`
  (`RunNiagaraTestTask`, niagara-plugins 7.6.17), so the run used `bin\test.exe DemoDriver -v:2 -output:…` directly:
  `Total tests run: 6, Failures: 0, Skips: 0`, the six cases in about 20 s after the boot.
- RED: the mock answering every request with device-error status 1 failed the suite; the mock answering with the
  wrong sequence number failed 5 of 6 (see the aliasing note below).

Running it from WSL — each step is a failure seen on the way:
- **A symlink mirror is invisible to Windows:** through `\\wsl.localhost` its `bin\` is a dangling junction. Copy the
  real files (`bin etc jre lib security defaults modules`, 1.3 GB) into a scratch dir, add the built jars and
  `<Mod>-rtTest.jar` to its `modules\`, and reach it with `pushd \\wsl.localhost\<distro>\<path>` in a `.cmd`
  (cmd.exe maps a drive letter; it rejects a UNC cwd).
- **The user home must be on a Windows-local drive:** `test.exe` honours the `niagara_user_home` environment
  variable, but on the UNC drive the NRE stops with `FileLockException: error obtaining lock for …\security\.km`.
  Point it at a fresh scratch dir under `%TEMP%`, never the real `Niagara4.x` user home, and delete it afterwards.
- **Pass `niagara_user_home` to Windows with `WSLENV=niagara_user_home/w`, never through `cmd /c "set …"`:** run
  `bin/test.exe` straight from WSL with `niagara_user_home=<Windows path>` and `niagara_user_home/w` appended to
  `WSLENV`. WSL escapes the inner quotes of a `cmd /c "set "niagara_user_home=…" && …"` line, so the variable never
  arrives and the NRE writes the real user home (its registry and signers cache). Verify every run: afterwards the
  scratch home holds `security\` and `etc\`, and the real `Niagara4.x` homes are unchanged (`run-niagara-test run`
  checks both, `types/moduleTest.md` § Running from WSL) `[ev: retro r10-rnt-run-live-fixes Δ2]`.
- **First boot is slow:** about 16 min (registry rebuilt, 14206 types, plus the module signature registry); later
  boots about 10 min over `\\wsl.localhost`. A stray jar whose module name has a dot (`nmodsreflow.77-rt.jar`) made
  every boot rebuild the registry (`Out-of-date: Module added …`); leave such jars out of the copy.
- **`BTestNgStation.startStation` requires a serving Fox service** (`BTestNgStation.java:191-192` takes the first
  `BFoxService` child): `makeDefaultAuthFoxServices = false` fails setup with `ArrayIndexOutOfBoundsException: 0`
  and skips every test. Keep Fox and give it a free port (`foxPort`, default 1911, is taken whenever a station or
  platform runs on the host).
- **A loopback-only station test turns Fox off:** the Windows NRE never binds Fox to 127.0.0.1 alone, so a test
  that must listen on loopback only sets `foxEnabled`, `foxsEnabled`, multicast and announcement all false. Its
  fixture then tolerates only `BTestNgStation`'s exact `Fox service did not start in time` failure, and only while
  the station itself is running; any other setup failure still fails the run. This refines the free-port step
  above, which still works when loopback-only is not required (a module's station-test run on test.exe).
  `[ev: retro r10-run-niagara-test-testng Δ4]` The driver scaffold's loopback test (`fixtures/MinimalDriver`)
  keeps Fox on a free port, so it listens on every interface; a loopback-only policy takes the Fox-off base that
  `scaffold-module.sh --type logic|dashboard` emits from `templates/station-test`. `[ev: retro r10-scaffold-station-test Δ4]`
- **`test.exe` exits -1 when a test fails, 0 when all pass:** `cmd /c "… & echo %ERRORLEVEL%"` showed 0 for failing
  runs because `%ERRORLEVEL%` expands at parse time, before test.exe runs; read `!ERRORLEVEL!` under `cmd /v:on`.
  Judge the run from its output anyway: `Total tests run: N, Failures: F` on stderr, or `testng-results.xml`
  with `-output:` (§ `types/moduleTest.md` Known gotchas). A third-party thread the runner cannot stop (`Thread.stop()`
  warning after the summary) is install noise. `[ev: retro r10-run-niagara-test-testng Δ3]`
- **An untrusted signer did not block the run here:** the loader WARNed `Could not validate cert chain` for both
  jars and still loaded and ran them (fresh user home, this install's default verification mode).
- **On 4.15 the same jar is rejected:** 4.14 ships `niagara.moduleVerificationMode=low` in
  `defaults/system.properties`; 4.15 ships it commented out, so the code default `medium` fails the jar with
  `failed signature validation` and test.exe prints `invalid test target(s)` and exits 0. For a station test on a
  disposable copy only, `run-niagara-test run --module-verification low` appends the 4.14 line to the copy (never
  the install, whose file it hashes before and after). TEST-ONLY: never on a commissioning or production home, and
  `low` still rejects a module that requests one of the six signature-required permission groups
  (`types/moduleTest.md` § Running from WSL) `[ev: retro r10-rnt-module-verification Δ2]`.
- **The signing key needs the code-signing usage:** a plain `keytool -genkeypair` key fails `:jar` with
  `Certificate for <alias> is not valid for code signing`; add `-ext EKU=codeSigning -ext KU=digitalSignature`.

**Context-form discovery, checked live:** the network declares `submitDiscoveryJob` and implements only
`doSubmitDiscoveryJob(BNDiscoveryPreferences, Context)`; neither `BNNetwork` nor its supers declare a one-argument
form, so the introspector falls back to the Context form (`ComplexIntrospector.java:316-333`, `doTakesContext`).
Invoked with `new BasicContext(getTestSuperUser())`, the action returned the job ord, the job ended `success` and
found the mock's device id: that do method is the one Baja calls. `[ev: retro r10-dr5-driver-exemplar Δ2]`

**Tag aliasing seen in the RED run:** with the mock answering request `n` with tag `n + 1`, the answered-ping case
still passed. The likely cause is a late reply to an earlier ping (the network's own startup ping) carrying the
next ping's tag and completing it, since no frame field tells the two apart `[INFER]`. A real device that echoes stale replies does the same; only a per-request nonce in the frame closes
it. `[ev: retro r10-dr5-driver-exemplar Δ3]`

---

**See also:** `types/logic.md` (BStatus bits, BControlPoint), `types/logic-authoring.md`
(§Authoring a driver — write-path safety checklist, writeOnUp/fallback lints).
