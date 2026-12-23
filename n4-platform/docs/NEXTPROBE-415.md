# NextProbe 1.0.0 — local Supervisor trial

**NextProbe passed both conversions in `Prueba_4_15` and was saved in `WsDemo`. The separate NRE run reported a certificate-chain warning.** [NextProbe](../fixtures/NextProbe/README.md) is a standalone rt module with two fixed simulation cases. It does not link to equipment, write station data or depend on MinimalDash. Installing the JAR into the shared distribution is distinct from creating an instance in a station.

## Mounted verification — 2026-12-19

Open `Config → WsDemo → Wire Sheet` and refresh. The live `NextProbe:NextProbe` component at `station:|slot:/WsDemo/NextProbe` returned `32,0 °F` and `212,0 °F` before and after saving. Both properties are transient defaults; the component and its placement persist, not sampled measurements. The test did not restart the station or visually inspect the rendered sheet.

| MCP operation | Verified result |
|---|---|
| Save and backup `85e8bc92d60845319f248703d27e826b` | Protected ZIP `Prueba_4_15-20261219T222851Z.zip`; archive digest matched. Recovered `config.bog` matched the pre-insertion file; XML CRC passed. Not a live restore. |
| Create `eb52e38028dc462ab75eac2bf818d6da` | `WsDemo` retained its five existing children and gained `NextProbe`, handle `71391`, with no links. |
| Save `bd6bda5555b4408d8fc8cb0919247f77` | `verified`, `persisted: true`. The saved BOG contains exactly one matching child with `wsAnnotation=4,40,22`. `bognav handle` confirmed the path; `bognav slot` did not show the annotation, so the XML child was checked directly. |

The project MCP connection checked the station name and version using the existing lab policy. An external strict TLS check is not an MCP login attempt. A successful MCP connection does not establish strict HTTPS certificate trust.

## Delivery evidence

| Boundary | Result |
|---|---|
| Input | NEXT `6c71cb50d`, kit `2c42ef02`, Niagara 4.15.6.20, Java 8, Gradle wrapper 7.6, plugin 7.6.22. The private mirror excluded `NextProbe-rt.jar`. |
| Build | Slot-o-Matic generated the properties. The first two handoff checks stopped delivery on console output, then strict structure and test mapping. The corrected report recorded 39 passes, no failures or warnings, eight skips and one API inventory advisory. |
| Signature | Five payload entries verified with one matching, current code-signing leaf, `angelessigner`. `jarsigner` verified the signature but warned about the trust path and the `META-INF/` directory entry. Signature verification alone is not a runtime test. |
| Isolated rehearsal | Mode C built and installed a staged copy, then removal returned that directory to its prior state. This was not a live rollback or a backup of station data. |
| Supervisor | The initial Windows idle check stopped the procedure before copying. After confirming process exit and free listeners, `ng-deploy` mode C with Slot-o-Matic verified 1/1 registered type, passed the normal gate and the additional source, signer and target checks. The backup step found no prior NextProbe artifact. The installed file matched the new build byte for byte. Both existing MinimalDash hashes were unchanged. |

Installed file: `modules/NextProbe-rt.jar`. SHA-256: `b1240c63bb79f54e11c7205d056209543a9f64616b029bac27a65e76a2f716b4`. Deployment rebuilds and signs again. The two Java 8 classes, palette and lexicon matched the rehearsal; the module descriptor differed only by `buildMillis`, with a corresponding manifest digest change.

The report skipped stored-format input, Workbench scaffolding, two index-dependent lints, the missing previous schema on first installation, the write-path matrix, UX-specific save checks and console triage at build time. The normal deploy gate reported 16 passes and three skips; the additional target-aware gate reported 17 passes and two skips. No verification or backup bypass was used.

## Runtime evidence and limitations

Workbench reported the addition of `NextProbe-rt`. The test station restarted normally (172,633 ms total) and its console returned 4.15.6.20. A single station process owned ports 8443 and 4911. The first 54 station log lines included the startup marker at line 47 and no reference to NextProbe. Startup alone did not prove the component worked.

The distribution's `nre.exe` ran `NextProbe:com.angeles.NextProbe.NextProbeCheck` against the installed JAR. It resolved `NextProbe:NextProbe`, constructed a detached component, checked both getters and exited 0. The transcript verifier accepted exactly one result:

```text
NextProbe PASS: 0 C -> 32 F; 100 C -> 212 F
```

The verifier rejected empty, duplicated and altered transcripts. The runtime test checks numbers and registration, not rendered units, slot metadata or a mounted component. A plain Java invocation had failed at `Sys.loadType` without the Niagara runtime.

**Trust check remains open.** The separate NRE log reported `Could not validate cert chain` for `NextProbe-rt` immediately before the successful result. The strict log check flagged that warning. The signature is intact, but this installation did not establish a trusted path to the signer. This is separate from HTTPS server identity. No trust settings were changed. Do not use this result as production approval. The subsequent mounted test above used the existing MCP session policy. No equipment was operated.
