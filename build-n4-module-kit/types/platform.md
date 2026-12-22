# Platform — runtime profiles, Software Manager install rules, NRE memory on a JACE

What the host platform decides before a module's code runs: which profile jars a host holds, when an install stops
the station, and how much memory `-rt` code gets on a JACE. Packaging and `.dist` files: `types/distribution.md`;
profile meanings and the `se` host rule: `types/structure.md` § Layout.

Guides: `G/` = `niagara-help/versions/4.15.6.20/guides-clean/Platform/` (under niagara-research).

## 1 · Runtime profiles on a host `[ev: corpus B1341 §1341.1 rows 1-2]` [ev: retro devguide415-r2-packaging-platform-signing Δ9]

- A JACE has `-ux` and `-wb` jars only if the **Configure Runtime Profiles** wizard enabled those profiles. Before
  blaming a deploy for a missing `-ux` dashboard jar on a JACE, read the enabled profiles in Platform Administration.
- The wizard installs or uninstalls the profile jars and stops and restarts a running station; disabling down to
  rt+ux only is refused; for N4.0 the guide says UX and WB were selected together (`G/ChangingAModulesProfile-2D2BEE6C.txt:19-36` "The figure above shows typical settings for controllers").
  Whether 4.15 still ties them is open (niagara-research B1341-G1).
- A Windows host normally enables every profile, plus `doc` when it runs Workbench (`G/aPlat4PlatformAdminConfigureRuntimeProfiles.txt:9` "For any Windows-based host (provided it has a").

## 2 · Software Manager install and upgrade rules `[ev: corpus B1341 §1341.1 rows 4-6]` [ev: retro devguide415-r2-packaging-platform-signing Δ9]

| Operation | Station / host effect | Guide |
|---|---|---|
| Install a NEW module | can install with the station running, no reboot ("in some cases") | `G/aSoftwareManager.txt:18` "In some cases, you can install a new" |
| Upgrade or downgrade an installed module | the station stops and the host reboots | `G/aSoftwareManager.txt:18` "In some cases, you can install a new", `G/InstallingModulesInARemotePlatform-2C3324A0.txt:50` "If you are upgrading or downgrading modules, a" |
| Module needs a dependency not installed | Installing Additional Software flags the dependencies too | `…InstallingModulesInARemotePlatform-2C3324A0.txt:36-41` |
| Uninstall a module others depend on | Cannot Uninstall Module, unless the dependents are flagged too | `G/RemovingModulesFromARemotePlatform-2C318A1E.txt:7,20-22` "Modules you remove from a remote platform may" |
| Uninstall a module whose types the station still uses | the components are skipped at the next boot and lost at the next save | checklist: `types/distribution.md` § 10a |
| Status "Requires Commissioning" | install only after the Commissioning Wizard | `G/aSoftwareManager.txt:15` "Module statuses of Out of Date and Not" |
| A module with a signature error | the install fails; a warning opens a dialog | `…InstallingModulesInARemotePlatform-2C3324A0.txt:20` |
| Station Copier: a needed module needs a core or QNX upgrade | the station install stops at station selection | `G/aStationCopier_35_changes.txt:9` "If any module needed by the station has" |

So: put controlled equipment in manual before any upgrade (the guide's own precondition, `…InstallingModulesInARemotePlatform-2C3324A0.txt:9`),
keep `<dependency>` lists to what the code uses (each one is pulled in and pins uninstall), and copy stations with
the Station Copier, which transcodes user passwords (`G/aStationCopier.txt:9` "Note: To copy stations, it is strongly recommended"). Recovery of a station that will
not boot: `types/distribution.md` § 10; File Transfer Client is not an install path (same §).

## 3 · NRE memory and flash on a JACE `[ev: corpus B1341 §1341.1 row 7]` `[ev: corpus B1284]` [ev: retro devguide415-r2-packaging-platform-signing Δ10]

- One fixed memory footprint serves every NRE pool; growing one pool shrinks another. Defaults on the Configure NRE
  Memory Pools window: System Reserve 0 MB, Heap 384 MB, Meta Space 128 MB (classes from every installed module),
  Code Cache 32 MB, about 352 MB free (`G/aPlatformQNX_ConfigureNreMemory.txt`). A change asks for a station
  restart, not a controller reboot (next bullet); too little memory can stop the station from starting or make it
  fail and restart
  (`G/ConfiguringMemoryToImprovePerforman-2993BF3C.txt:11` "CAUTION: Configuring a controller").
- **A pool change asks for a station restart; a reboot only when the RAM disk changed or station restart is not
  allowed.** After Configure NRE Memory the Workbench dialog says "Running station(s) must be restarted for the
  configuration to become effective. Restart now?" and restarts the apps when the host property `allowStationRestart`
  is true; it asks for a host reboot when the RAM disk changed or `allowStationRestart` is false; with no station
  running it only reports success. Code in `organized/platDaemon/platDaemon-wb/vineflower/`:
  `com/tridium/platDaemon/ui/config/BPlatformAdministration.java:1318-1345` and `platDaemon-wb.lexicon:167-168`
  (4.14.0.162). `allowStationRestart` defaults to true for the Java and Tridium (JACE-8000) providers
  (`sources/decompiled/nre-ext/com/tridium/nre/platform/NJavaPlatformProvider.java:84-86`,
  `sources/decompiled/nre-ext/com/tridium/nre/platform/NativePlatformProviderTridium.java:124-126`);
  the JACE-9000 answer is native and not read (gap B1489-G3). The vendor page says otherwise: "you must reboot the
  controller for the new configuration to become effective"
  (`G/aPlatformQNX_ConfigureNreMemory.txt:15` "you must reboot the controller for"). Code and doc differ; the code
  decides what the dialog does. `[INFER]` Whether a station restart is enough for the JVM to take the new sizes
  depends on a native launcher that is not read (gap B1489-G2). `[ev: corpus B1489 §1489.2.3]`
- Budget `-rt` code against that heap: bounded caches and queues, no per-poll allocation that grows with points
  (Full-GC pauses on a JACE heap: `types/math-control-libraries.md`). Every extra module jar costs Meta Space.
  A `Queue` or `CoalesceQueue` takes a size (`new Queue(200)`); the no-argument form is unbounded
  (`types/logic-authoring.md`, provider-in-service pattern). `[ev: corpus B667 §667.3]`
- On a controller the file system writes alarm and history data straight to flash, to free RAM
  (`G/ConfiguringMemoryToImprovePerforman-2993BF3C.txt:21` "The file system writes the alarm and history"). `[INFER]` flash has finite write endurance: keep
  history intervals and alarm rates at what the site needs; never log a fast-changing value COV without a tolerance.
- **A history or alarm extension added per instance multiplies its cost by the instance count** `[ev: issue #1211]`: the
  flash bytes of a numeric history are `1664 + ceil(capacity / 340) x 4096` (the default of 500 records takes 9 856
  bytes, 8 640 records take 108 160), and Tridium's recommended JACE-9000 limit is 10 000 histories of 8 640 records
  (about 1 GiB of the 7.28 GiB eMMC) `[ev: corpus B1463 §1463.3]`. Each history also counts against the licence's
  history limit, and the Audit and Log histories are among them. A numeric COV history has `changeTolerance` 0 by
  default, so every change is a record (`BNumericCovHistoryExt.java:99`); a history defaults to 500 records, roll, 15
  min `[ev: code BNumericCovHistoryExt.java:99]` `[ev: corpus B1474 §1474.4]`. State count x capacity x interval and a
  tolerance in the design (`ORCHESTRATION.md` § 3.b item 17); `bog-audit.sh` CHECK21 lists a numeric COV history at
  tolerance 0 and, with `--controller`, an unlimited capacity in a saved station file.
- A Supervisor's station heap is `-Xmx` in `station.java.options` of Daemon Home `etc/nre.properties` — one key for
  every daemon-started station (corpus B1284 §1284.2.1) — **unless the licence carries a heap limit.** On a host that
  is not a controller the daemon reads the `globalCapacity` feature at every station launch; when `heap.limit` is
  above 0 it removes every `-Xmx` token from `station.java.options` and appends `-Xmx<heap.limit>M`, so a hand edit
  of the file does not survive the next start
  (`sources/decompiled/niagarad-ext/com/tridium/niagarad/app/StationApp.java:333-344`, `:380-397`, `:402`).
  The station then exits with code -3 if its maximum heap is above the limit
  (`organized/baja/baja/vineflower/com/tridium/sys/resource/ResourceManager.java:80-103`). A Supervisor with a heap
  limit is therefore sized by the licence, not by the file `[INFER]`. `[ev: corpus B1489 §1489.2.1]`
- Shipped `station.java.options` differ by version: 4.14.0.162 `-Dfile.encoding=UTF-8 -Xss512K -Xmx1024M`
  (`sources/probes/B1489-heap/q09-nre-properties-defaults.txt:47`); 4.15.6.20 `-Dfile.encoding=UTF-8 -Xmx1G`, with no
  `-Xss` (`sources/probes/B1489-heap/q09-nre-properties-defaults.txt:98`). `[ev: corpus B1489 §1489.7]`
- **A Spyder load, learn or engineering-mode start that is refused for memory is the Spyder tool's heap guard, not a
  controller memory error.** The tool forces a garbage collection and refuses (`HeapLimitReached`: "Cannot perform
  action. Heap space has reached the configured Limit.") when the free share of the station heap is not above
  `freeHeapToMaintain`, default 30 % (4.14.0.162; not verified on 4.15). The controller's own limit reads "Exceeded
  available resources for selected model". Raise the pools or move work off the station; nothing in `baja` itself
  refuses work for lack of heap. `[ev: corpus B1489 §1489.3.1]` `[ev: corpus B1489 §1489.3.2]`
  Code (module `honeywellSpyderTool`, vineflower copy):
  `vineflower/com/honeywell/honeywellXL10NextGen/services/BSpyderConfigurationService.java:50,116-125`;
  callers `vineflower/com/honeywell/honeywellXL10NextGen/xl10Controller/device/BDeviceModeActions.java:243-245`,
  `.../xl10Controller/device/BLearnLogicJob.java:55-57`, `.../xl10Controller/ui/command/EngineeringMode.java:47-49`.
  Lexicon: `organized/honeywellSpyderTool/honeywellSpyderTool/extracted/honeywellSpyderTool.lexicon:154,1546`.

## 4 · Which installation a module belongs in `[ev: retro deploy-target-version Δ4]`

A host can hold several Niagara installations side by side (one directory per version, plus the WSL mirrors a build uses). A built module jar goes into the `modules/` directory of the installation whose Niagara version it was compiled against.

- **Installation side:** `modules/baja.jar` → `META-INF/module.xml`, root tag `vendorVersion="<major.minor.patch.build>"` (the same number is in `nre-core-*`). That, not the directory name, is the version of the installation.
  Two examples, not fixed values: a 4.14 installation reads `vendorVersion="4.14.0.162"`; the Niagara-4.15.6.20
  installation reads `vendorVersion="4.15.6.20"` (`<module name="baja" ... vendor="Tridium" vendorVersion="4.15.6.20"
  ...>`, read from its `modules/baja.jar`).
- **Jar side:** the niagara-module plugin writes a `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>` floor (major.minor) for every Tridium module the code uses; the highest one is the version the jar was compiled against. No `niagara_home` path, JDK or plugin version is in the jar. A floor is a minimum, so a 4.15 station satisfies a 4.14 floor (`BVersion.MEETS_MINIMUM`, `build-verify.md` § Module versioning & release); the kit still installs a jar only into the installation of its own major.minor, because that is the API it was compiled against.
- **Both at once:** `toolbelt/check-target-version.sh <jar> <niagara_home | its modules directory>` prints one PASS or FAIL row with both versions; `ng-deploy.sh` runs the same comparison before the copy (exit 55).
- **A mirror is not the installation it was made from** (`toolbelt/mirror-niagara-home.sh`): a build against a mirror leaves its jars in the mirror's `modules/`, and `build.sh` ends by naming the installation the mirror was made from and the command that installs them there. Stop that installation's station (a Windows service, or `station.exe`) and its Workbench first: a running one holds the jars open and the copy fails with Permission denied (`BUILD-LOOP.md` § 6).

## 5 · Stopping a station that was started from a shell `[ev: issue #986]`

- **Without `niagarad` there is no ordered stop.** A station started by hand from WSL has no local daemon, and
  `restartStation` needs one (`BSystemPlatformService.java:782-798`); the console has no stdin to type `quit` on.
  Killing the process is then the only stop, and it skips the save.
- **Start and stop it with `toolbelt/lab-station.sh`.** It runs the station with its console on a named pipe and
  `stop` writes `quit` there and waits for the shutdown line; it stops only a station it started itself.
  `[ev: retro client-e-dashboard-live-check Δ32]`
- **A station started any other way: save first.** `n4_save_station` with persistence evidence (verdict
  `verified`, `config.bog` sha256 changed) comes before any forced stop (`mcp-n4-kit/METHODOLOGY.md` section 4,
  step 5).

## 6 · Calling the platform from module code `[ev: issue #1554]`

Station code can reach the host two ways: the platform service of the station (`BSystemPlatformService`) and a client
session to the platform daemon (`PlatformDaemon.make`). Neither asks who is calling.

- **The convenience methods invoke with a null Context.** `reboot()` and `restartStation()` are `invoke(action, null,
  null)`, and a null Context has no user to check, so the action's permission is never tested. `restartStation` carries
  CONFIRM_REQUIRED, which is a client prompt and not a gate; `reboot` is hidden in the property sheet. `[CERT]`
  `[ev: code BSystemPlatformService.java:781-799]` `[ev: corpus B1454 §1454.3]` `[ev: corpus B1129 §2]`
- **A daemon session acts as a platform user, and that user reaches the host.** `PlatformDaemon.make` takes the user
  name and password, and `secure` is `port != 3011`. The daemon's reach is full host administration (18 commands), and
  the JACE-9000 guide says every platform user has the same privileges. `[CERT]` `[ev: code PlatformDaemon.java:9-19]`
  `[ev: corpus B626 §626.4]` `[ev: corpus B660 §660.2]`
- **`make` connects before it returns, and waits.** It opens the session in the call, and each message waits up to
  `niagara.daemonsession.timeout`, 60 000 ms unless the property or debug mode says otherwise. In `started()` or
  `changed()` that holds the engine thread, which every timer of the station shares. `[CERT]`
  `[ev: code NiagaraPlatformDaemon.java:44]` `[ev: code BDaemonSession.java:2851-2853]` `[ev: corpus B1470 §1470.4]`

`toolbelt/lint-platform-call.sh <src-root>` WARNs a restart, reboot or daemon-session call in a method that has a caller
(a servlet method, a `WebOp` or HTTP request handler, `@NiagaraRpc`, or a `do<Action>(…, Context)`) with no permission
check before it: check `checkInvoke` or `hasAdminInvoke` on the caller's user first, as `lint-post-permission` reads
them. A private method of the same class that such a method or callback calls is judged from it (one level). It also
WARNs a `PlatformDaemon.make(` in `changed()`, `started()`, `stopped()`, `atSteadyState()` or
`onExecute()`; a lambda or anonymous class there is the hand-off to a worker and is not read. [CERT-doc]
`niagara-help/versions/4.15.6.20/guides-clean/J9Startup/Commissioning-30E1CE0B.txt:39`: the extra platform users "all
have full equal privileges". Not documented by Tridium (`lint-platform-call`): the rule that a handler checks its caller
before it restarts the host, which is the kit's. A timer or a lifecycle callback that restarts the station has no caller
to check and is not judged; a `-wb` part is the daemon's own client and is not read. A check made in a helper of another
class is not seen: put `// platform-call-ok: <reason>` on the line above.
