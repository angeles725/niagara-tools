# Niagara 4.15.6.20: offline fixture checks

This is the original unsigned experiment. See the [later authorized Supervisor trial](SUPERVISOR-415.md) for signed artifacts, verification, installation and startup.

**The wrapper, vendor plugins, Slot-o-Matic and rt compiler worked. No signed module was built.** The aggregate `compileJava` task requires an rt JAR before compiling ux. The signing guard rejected the JAR because `signingAwareArchive.aliases` was unset. This is not an invalid certificate diagnosis. Neither an alias nor a profile was supplied in that run. Do not disable the guard.

**Separate negative control:** the [historical build record](../../build-n4-module-kit/BUILD-STATE.src.md) names `angelessigner` for ModuleE, not as a default for every module. With that explicit `niagaraSigningAlias` and a deliberately nonexistent `niagaraSigningProfile` in the isolated export, `:MinimalDash-rt:jar` exited 1 because the profile file was absent. No JAR appeared in `build/libs`; all six generated-source hashes stayed unchanged. This tests the guard, not signer availability or validity. No real signing profile was opened. Local evidence: `operations-check-LpJlBfhT/no-profile.log`.

## Inputs and isolation

The checked-in `build-n4-module-kit/fixtures/MinimalDash` sources and build scripts match at `2dfa6344b` and `5b258ff27`. This was one common toolchain compatibility test, not two independent Gradle speed measurements. The private lab export included the wrapper, Gradle scripts and properties, six production Java files and module XML inputs, not test sources or the complete static asset tree.

- Use a disposable export under `n4-platform/.lab/` with mode 0700 and a fresh environment. The recorded Linux run used `bwrap` with a private network and PID namespace, no Windows or personal home mounts, JVM `-XX:-UsePerfData`, Java 8, two workers and a 150-second external limit per command. `/tmp`, JVM home, Gradle cache and build outputs mapped into the lab. No private signing store was mounted.
- Mount only the lab distribution subset read-only: `etc/m2` from 4.15.6.20, `bin/ext/{nre,javax.servlet-api-3.1.0}.jar` and `modules/{baja,control-rt,web-rt,alarm-rt,history-rt}.jar`. Do not point Gradle at the actual installation. The installed `baja.jar` manifest and descriptor identify 4.15.6.20.
- Seed the lab wrapper cache with the unpacked Gradle 7.6 binary distribution and its matching completion marker from the existing local wrapper cache. No system Gradle. Specify `-PniagaraPluginVersion=7.6.22`; the fixture defaults to 7.6.17. Settings plugins use 7.6.3.

## Offline resolution and replay

A cold wrapper configuration could not resolve public dependencies. The lab used a private supplemental `flatDir` for exact cached binaries, not a change to the fixture. Cache directory SHA-1 values were compared after left-padding to 40 hex digits; this checks cache consistency, not publisher provenance. The local repository is not a complete Maven mirror and does not prove all transitive dependencies for other tasks.

- `javaparser-core` 3.25.5, `gson` 2.10.1, `commons-io` 2.15.1, `commons-compress` 1.26.0, `commons-configuration2` 2.9.0, `velocity-engine-core` 2.3 and `bc{pkix,prov,tls,util}-jdk18on` 1.81.
- Add the `commons-parent` 66 and `org.apache:apache` 31 POMs under the lab Maven repository. A second attempt identified a missing `org.junit:junit-bom` 5.10.1 POM. Adding that POM resolved configuration without a network connection.

In the isolated namespace only, `/lab/public.gradle` contained `beforeSettings { s -> s.pluginManagement.repositories { flatDir { dirs "/lab/dist/public" } } }`. Invoke the wrapper from `/lab` with the following prefix and append the tasks below:

```sh
./gradlew --offline --no-daemon --max-workers 2 --console=plain \
  -PniagaraPluginVersion=7.6.22 -Pniagara_home=/lab/dist \
  -Pniagara_user_home=/lab/user -I /lab/public.gradle tasks --all
```

| Task sequence | Observed result |
|---|---|
| `tasks --all` | Both parts expose `slotomatic` and `compileJava`. |
| `slotomatic` | Generated the facade and servlet regions plus imports in the disposable export. Four other Java files unchanged. |
| `compileJava` | rt compiled and wrote module XML, then `:MinimalDash-rt:jar` failed on the missing signing configuration. No Gradle ux compile claim. |
| `--rerun-tasks :MinimalDash-rt:slotomatic :MinimalDash-ux:slotomatic :MinimalDash-rt:compileJava :MinimalDash-rt:writeModuleXml` | Four tasks executed, all six source hashes unchanged from the first generation. Two rt classes, both major 52, and `BMinimalDash` in `module.xml`. |

Local evidence: `gradle415-o2akYRng` under the ignored lab (`run`, `tasks.log`, `public.log`, `bom-*.log`, `repeat.log`, `before.sha256`, `generated.sha256`). No generated regions were edited by hand. For a signed build use a complete export and an independently authorized protected signing workflow. Verify the signer, types, bytecode and assets before considering installation. No station action was part of this test.

## Timeout follow-up (#1748)

The [paired runner](PURE-TIMING.md) was also exercised separately with 55 selected distribution JARs alongside the one synthetic dependency. A local driver used `build_sides` for `2dfa6344b` and `5b258ff27`, `java_fixture.prepare`, then `run_sample` with home enabled, class hashes, a 120-second deadline and the single-probe expectation on NEXT only. It alternated Stable/NEXT, NEXT/Stable, Stable/NEXT. All three `compare` calls matched; input home and exported source trees were unchanged.

| Seconds | Pair 1 | Pair 2 | Pair 3 |
|---|---:|---:|---:|
| Stable | 1.625 | 1.248 | 1.271 |
| NEXT | 1.628 | 1.148 | 1.179 |

This is not a speed trial. No timeout was reproduced, and neither the entire installation nor the original incident environment was exercised. Do not attribute a cause. The local record `java-fixture-vendor1748-2ohm6vp1/results.json` includes the selected filenames, hashes, samples and mismatches. The first scratch path was refused by the fixture guard before sampling; the accepted path used the mandatory `java-fixture-` prefix.
