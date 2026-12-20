# Local Supervisor 4.15.6.20 — what ran

**Installed and started; application behavior not yet certified.** The operator authorized one Windows lab Supervisor, not a client or production station. This record is evidence, not permission to repeat the deployment. The installation's module directory is shared by stations using that distribution.

## What this establishes

| Boundary | Result | Evidence |
|---|---|---|
| Full fixture | PASS | `MinimalDash` from NEXT `0c5f48156`, including rt, ux, palette, lexicon and SPA. An isolated checkout of the official kit resolved to `2c42ef02`. No edits to installed tools or the source fixture. |
| Build | PASS | Java 8, Gradle wrapper 7.6, Niagara plugin 7.6.22 and Slot-o-Matic on a private 4.15.6.20 mirror that excluded the two output JARs. The 1280×800 preview showed the fixture placeholder, with `undefined` on an empty mock and the expected text on a status mock. Neither preview exercised the station. |
| Signing | PASS for the artifacts | The protected build selected the operator-approved leaf explicitly, with default signing disabled. `verify-module` matched `angelessigner` / `ANGELESS` on both parts. Reading every payload entry with Java verification enabled checked 5 rt and 26 ux entries, one consistent current code-signing leaf, module descriptors and SPA resources. The unsigned control failed. This does not assert that a station trusts the issuer. |
| Installation | PASS | Workbench and station processes were absent at precheck. `ng-deploy` mode A rebuilt on the mirror, checked the two type counts (1/1 each), ran the gate, checked for old artifacts and copied both parts into the real installation. Rechecked signer, payloads and byte equality at the destination. |
| Workbench and registry | PASS for discovery | Workbench booted the selected runtime and reported the new rt part. The installation's `nre-tool deps MinimalDash` resolved `MinimalDash-rt`, `baja`, `file-rt`, `net-rt`, `web-rt`. This is not application execution. |
| Station | PASS for startup only | With separate authorization for direct console control, `lab-station` launched the distribution's `station.exe` with a FIFO. The log identified the expected config, emitted `*** Station Started`, and the console `version` response confirmed 4.15.6.20. The process listened on 8443 and 4911. No daemon or UAC intervention was needed for this route. |
| Lab access | PASS via MCP | The original `verify-live --no-receipt` exited 3 without credentials; strict HTTPS rejected the self-signed endpoint. The operator-configured local MCP session subsequently authenticated, backed up and saved [NextProbe](NEXTPROBE-415.md) and tested [linked control](NEXTTHERMOSTAT-415.md). No shared trust change. |
| MinimalDash live behavior | PARTIAL | [The follow-up trial](MINIMALDASH-LIVE-415.md) verified placement, editing, servlet health and offline configuration restoration. Anonymous redirects do not certify the authenticated dashboard or XHR. |

## Reproduce the decision, not the installation

1. Resolve the official kit and read the build loop. Use a clean complete export, approved protected signing and the [normal gates](NEXT-GATES.md). The first build produced signed JARs but exited 53: no deployed schema baseline. Confirming this was a first installation justified `--first-deploy`. Never select it for an upgrade with a missing baseline.
2. The corrected gate reported 33 passed, 0 failed, 5 skipped. `report-module` reported 69 passes, 0 failures, 0 warnings, 16 skips and one API inventory advisory. Skips included optional stored-format checks, other profiles, first-install schema comparisons, absent type index, non-applicable plano, no ESLint, no matching JS test files, no write-path matrix and no console at build time. The later deployment gate omitted the optional target check by default, so an additional source-aware `--target-version 4.15` gate ran before copy. The branch had no upstream backup.
3. Before the actual install, rehearse on a disposable destination. This rehearsal verified a return to the original state (both JARs absent) by moving only the staged artifacts aside and checking hashes. On the real target there were no previous module JARs to archive. The backup phase ran and correctly produced no archive. **This is not a station backup or a live rollback test.** Do not downgrade a loaded module. For the lab, preserve the pre-change backup, define scope, dry-run and read back. Checking the extracted configuration is not a full restore.
4. Inspect both console streams. Seven early station certificate-path warnings referred to other modules. The station also reported daemon-session and default TLS warnings, and a severe BACnet transaction timeout after startup. The kit's `triage-console --site` reported one site row and no own-module row at inspection. Neither silence nor a successful startup certifies MinimalDash. Do not change shared trust, drivers or other modules on that evidence.
5. Use the operator-configured lab connection; do not extrapolate its TLS policy to other targets. Confirm station identity, target version, health, loaded parts, registered types and module-specific logs. The fixture declares `MinimalDash` and `MinimalDashServlet`; installation alone does not place instances. The facade has two properties and no custom Niagara action. Verify service placement before checking the authenticated dashboard and its XHR status response. Do not fabricate a writable action to satisfy a checklist. Leave recovery unverified until a controlled read-back succeeds.

## Follow-up: artifact removal and return

**Both original JARs are back. This removal trial alone did not verify station configuration recovery or application behavior.** See the later [configuration restore](MINIMALDASH-LIVE-415.md#offline-configuration-restore-and-rollback). The follow-up on the same lab installation tested file removal and return, not a downgrade, a restore from a station backup or a repeatable deployment procedure.

- After an orderly station shutdown and Workbench closure, both installed files were absent. The retained pair matched the deployment digests. The next boot reported `Module removed` for ux and reached `Station Started` (141,137 ms total).
- After another orderly shutdown the original pair was returned. The next boot reported `Module added` for rt and reached `Station Started` (159,627 ms total). Each separate startup capture contained one startup marker. Registry notices do not establish runtime use of either part. These are single observations, not a performance comparison.
- Independent read-back found exactly the two expected files, byte-identical to the retained pair and matching the digests below. One station process from the expected distribution owned ports 8443 and 4911. Its console returned 4.15.6.20. Strict TLS still rejected the self-signed endpoint before authentication.

The pre-shutdown copy of `config.bog` was made while the station was running. The checksum check compared the copy with its own earlier digest, **not** with the live configuration. No configuration was restored or verified. Do not repeat this trial as a recovery procedure: it operated on the shared module directory without first proving a restorable backup or checking instance dependencies. Before further changes, verify an operator-approved backup, scope, dependencies and a recovery plan that remains usable if a startup fails.

## Console evidence at a fixed cutoff

The [console summary](CONSOLE-SUMMARY.md) accepted the short `INFO [nre]` preamble and localized headers. The first 85 station lines contained 66 headers (45 informational, 16 warnings and 5 errors), 18 unclassified lines and one blank. Startup appeared at line 47. All five error headers were BACnet timeouts. Eleven BACnet timeout mentions across levels are not eleven distinct failures. Seven certificate-path warnings named other modules. The first 13 Workbench stderr lines contained 12 informational headers and one certificate warning. Neither log proved a successful servlet request.

The counts are a snapshot, not cumulative health. Use the original private logs for authorized local diagnosis; do not put raw messages or credentials into the report. The workstation and station captures have separate lifetimes.

## Checks against the installed bytes

- A separate Java 8 process loaded both signed classes without initialization from the installed JARs. `BMinimalDash` resolved to a `BComponent` subclass and `BMinimalDashServlet` to a `BWebServlet` subclass. The packaged model accepted three finite setpoints and rejected NaN and both infinities. No value was sent to the station.
- All 13 files under the fixture's `src/rc` matched the installed ux archive byte for byte. Running `tests/fixtures/minimaldash-store/poll-behavior.js` on the shipped `rc/js/store.js` passed 12 assertions with a fake clock and document, including no overlapping reads and pausing while hidden. This checks the packaged JavaScript, not the live servlet.

## Installed artifacts (1.0.0)

| JAR | SHA-256 after the real deploy |
|---|---|
| `MinimalDash-rt.jar` | `41b2a2625e2d741d90bb48df78b57a7531176266ef77942bde61ded224df9062` |
| `MinimalDash-ux.jar` | `395ed5b4315cfb118b30003c3cf9dabcc1d986219a717920b2e07e8d3fa38e34` |

The deploy rebuilt and signed the parts again. Compare these digests with the deployed artifacts, not an earlier signed build. Never commit operator logs, signing material or station configuration.
