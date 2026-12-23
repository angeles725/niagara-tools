# Evidence required before a station test

Keep Stable in service. The [offline Gradle check](GRADLE-415.md) establishes compiler compatibility for a fixture, not an installable module. The [metrics reader](METRICS.md) establishes how to total normalized calls, not a measurement of the earlier agent trial.

The [separate Supervisor trial](SUPERVISOR-415.md) reached signed installation and station startup. [Later lab work](NEXTTHERMOSTAT-415.md) established MCP access, saved links and NextProbe restart behavior. The [MinimalDash follow-up](MINIMALDASH-LIVE-415.md) verified facade and servlet placement, a saved edit and offline configuration recovery. Authenticated web behavior and booting an isolated restored runtime remain unverified.

## Package first

1. Re-export the complete fixture, including resources. Use the matching wrapper and vendor plugins in a controlled signing environment, not a personal profile copied into NEXT. The operator must identify an approved signer and profile through the protected build process. No keys, passwords, profile contents or signing stores belong in the lab or in reports.
2. Keep `allowDefaultProfile=false`. A missing alias must fail. Build rt and ux, confirm the expected public signer on each artifact, run the normal module verification gate, and check type counts, Java 8 class versions, servlet registration and static resources. Preserve the build log without private material and record artifact digests. A successful compilation alone is insufficient.
3. Stop on any mismatch. Do not introduce an unsigned placeholder, skip verification or reuse an old installed JAR as the new result.

## Live work is a separate decision

- Before a live test, confirm an explicit test window and a restorable backup outside the [authorized local lab](ISOLATION-POLICY.md). In that lab, preserve backups and report verification limits. Confirm the exact station and exclude production targets.
- Use the distribution's `bin/console.exe` for supported Workbench and station commands when authorized. Check the running instance first; never start a second copy or restart an unrelated station. The existence of `console.exe`, `wb.exe` and `station.exe` does not establish a running station.
- Prefer the operator's registered MCP-N4 test connection. A local executable is not proof of an active server. Check `n4_describe_session`, then `n4_connect` with the expected 4.15.6.20 version; stop on name, version, capability or tier mismatch. Use `n4_station_health` for the initial read-only baseline. Do not collect private configuration or station contents into telemetry.
- Installation requires its own authorization (granted for the named lab only). Keep build → prechecks → verification → gate → backup → copy in order. Confirm scope, dry run, operator approval and read-back for station changes. Verify health and behavior. Roll back only from an approved backup and recheck the baseline. Offline checks imply no station write.

For an explicitly authorized local lab, the kit's `lab-station.sh` can launch the exact distribution's `station.exe` without controlling a privileged Workbench window. Use a private `--state` directory and keep its path for `status`, `console` and orderly shutdown. Confirm the station name and home, check existing processes and port ownership, and use `--dry-run` first. The controller must not stop another operator's process. Both output streams go to `out.log`; preserve evidence before restarting because only one previous log is retained.

## What to measure next

For each new paired request, record an opaque request ID, model/provider identity separately from content, monotonic start and settled times, retries, compactions and child calls. Pick one accounting source per call. Compare the result with the public session counters, never add the session total on top. Treat unreported costs and missing child attribution as unknown. Do not read historical conversations to reconstruct the pilot. The [two-request sample](ATTRIBUTION.md#two-request-experiment) is not a paired pilot. Do not send settings changes through a telemetry client.

## Diagnose before acting

Reproduce the failing step offline before assigning a cause. Record the command, distribution, plugin, exit status and first sanitized diagnostic. Compare the same inputs with Stable. Check the kit, relevant Engram decisions and niagara-research evidence for that version; treat missing evidence as unknown. Distinguish dependency resolution, compilation, signing, packaging and timeouts. Do not infer a station fault or retry against a live target.
