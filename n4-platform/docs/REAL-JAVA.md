# Real Java 8 A/B — MinimalDash against named 4.15.6.20 jars, Stable vs NEXT

A bounded offline compatibility experiment for [next-certification](../../odd/tasks/next-certification.md) T1 (S1,
S4) and the comparison part of T3 (S3). It compiles the tracked synthetic `MinimalDash` fixture with the real JDK 8
against four jars from the Niagara 4.15.6.20 distribution, and runs the real `run-pure-test` CLI (#1748) built from
each side. It adds no product code, CLI option or tracked runner. The runner and its raw records are private in
`n4-platform/.lab/real-java-*` (ignored, mode 0700). This document is the record.

**Result: Stable and NEXT match on every case.** The status, normalized stdout and stderr, class hashes and child
sequence match in 8 of 8 direct `javac` cases and 8 of 8 `run-pure-test` cases, in two runs. The only difference is
the expected one: NEXT runs one `javac -version` probe per build, and Stable runs two when adapters are compiled
(L20, [PURE-TIMING](PURE-TIMING.md)). The real jars compile both pristine parts to Java 8 classes (major 52). This is
a compatibility check only. **No speed claim is made, and no Gradle, Slot-o-Matic, packaging, signing or station
step is certified here.**

## Inputs

| Input | Value |
|---|---|
| Stable | `2dfa6344b600b1ce6c5eea40416b0395ae3d450b`, `go/` tree `9dcd2db2…` |
| NEXT | `5b258ff278a53a73a456334e5539156dd7e19b66`, `go/` tree `d5a967ee…` (adds the `javacProbe` of `release.go`) |
| Fixture | `build-n4-module-kit/fixtures/MinimalDash`, tree `f24b2b9c…` on both sides, from `git archive`. Pristine: no Slot-o-Matic region, nothing generated |
| Kit Java helper | `build-n4-module-kit/toolbelt/java`, tree `4605ea1a…` on both sides (`RUN_PURE_TEST_KIT_JAVA`) |
| JDK | `/usr/lib/jvm/java-8-openjdk-amd64`, `javac 1.8.0_514`. Every JVM went through a lab wrapper |
| Go | `go1.27.2` from `/home/linuxbrew/.linuxbrew/bin`. The flags are the kit's own (`go-tool.sh`): `go build -buildvcs=false ./cmd/run-pure-test` |
| Distribution jars (copied, read only) | `bin/ext/nre.jar` `0a9c1259…19b4` · `modules/baja.jar` `d3566d6e…aad5` · `modules/web-rt.jar` `8760a0a6…6a03` · `bin/ext/javax.servlet-api-3.1.0.jar` `a68705ea…ae56` |
| Test jars | `junit-4.13.2.jar` `8e495b63…57d3` and `hamcrest-core-1.3.jar` `66fdef91…d8e9`. These are the pinned public copies of the account Gradle cache, the same as [JAVA-FIXTURE](JAVA-FIXTURE.md) |

The four distribution jars are exactly what the two gradle files declare: `nre`, `baja`, `web-rt` and
`javax.servlet-api:3.1.0`. `control-rt` and `test-wb` were not needed: no compiled source imports them, and the
TestNG station tests are not compiled here. No modules wildcard over the distribution was used, and no other file of
the distribution was opened. The sha256 of each source jar was the same before and after both runs.

## Isolation

- Each run used a clean `env -i` with `umask 077`. `HOME`, `TMPDIR`, XDG, `GRADLE_USER_HOME`, `GOCACHE`, `GOPATH`,
  `GOMODCACHE` and `GOTMPDIR` were all set to a fresh `n4-platform/.lab/real-java-{env,run}-*` directory. It also used
  `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOENV=off`, `GOTELEMETRY=off`, `-p=1` and `GOMAXPROCS=2`.
- The JVM wrappers (`<run>/jvm/bin/{java,javac}`) add `-XX:-UsePerfData`, `-Djava.io.tmpdir=<run>/jvm/tmp` and
  `-Duser.home=<run>/user`. A probe through the wrapper showed exactly these values, with `UsePerfData := false`.
  `PATH` for `run-pure-test` was `<run>/jvm/bin:/usr/bin:/bin`, with no JDK directory, so every Java child went through
  a wrapper. The wrapper also logs each child, and after each compile it logs the sha256 of every class under `-d`.
- No station, signing, Gradle, kit script, install or network was used, and Git was not mutated. Git was used only
  for `rev-parse`, `status` and `archive`. After every case the fixture files were byte-identical to the archive, and
  `scratch/` and `jvm/tmp` were empty. The only new `/tmp` entries during the run belonged to the harness and to
  systemd.

## Direct `javac -proc:none`

The flags are `compileOnly`'s fallback flags: `-source 8 -target 8 -nowarn -proc:none -encoding UTF-8`. Each
dependency is named one by one with `-cp`. ux compiles against the rt classes of the same side.

| Case | Class path | Status (both sides) | Result |
|---|---|---|---|
| rt | nre, baja | 0, empty output | `BMinimalDash.class` `8d880890…2734`, `MinimalDashLogic.class` `30ad5220…2eea` |
| ux | nre, baja, web-rt, servlet-api, rt classes | 0, empty output | 10 classes, for example `BMinimalDashServlet.class` `3a89c42a…a1f`, `MinimalDashDispatch.class` `7e13b64b…b1a7` |
| `-verbose` rt / ux | the same | 0 | Classes were loaded from exactly `baja.jar` and `nre.jar` (rt), and from those plus `web-rt.jar` and `javax.servlet-api-3.1.0.jar` (ux). The minimal list is also the complete one |
| rt without baja | nre | 1, 10 errors, no classes | `package javax.baja.sys does not exist` |
| rt without nre | baja | 1, 6 errors, no classes | `package javax.baja.nre.annotations does not exist` |
| ux without web-rt | nre, baja, servlet-api, rt | 1, 11 errors, no classes | `package javax.baja.web does not exist` |
| ux without servlet-api | nre, baja, web-rt, rt | 1, 6 errors, no classes | `package javax.servlet.http does not exist` |

The per-file class hashes were identical across the two sides and the two runs. The pristine rt facade compiles
because `-proc:none` needs no generated `TYPE` or slot code. Compiling is not proof that the type works at runtime:
without Slot-o-Matic it has no generated region.

## `run-pure-test` (#1748 CLI)

Each side's binary ran directly with `HOME`, `TMPDIR`, `PATH`, `JAVA_HOME`, `RUN_PURE_TEST_KIT_JAVA` and, in the home
cells, `NIAGARA_HOME`. Each sample had a 120 s timeout. None timed out, and each sample took 0.5–1.6 s.
`NIAGARA_HOME` was one of three lab homes made only from the copied jars:

- **faithful**: the distribution layout, with `modules/{baja,web-rt}.jar` and `bin/ext/{nre,javax.servlet-api-3.1.0}.jar`.
- **flat** (a lab adapter, not a real layout): all four jars under `modules/`.
- **noweb**: flat without `web-rt.jar`.

| Case | Status | stdout / stderr (both sides equal) | Children, Stable → NEXT |
|---|---|---|---|
| rt `MinimalDashLogicTest`, no home | 0 | `OK (6 tests)` · adapter NOTICE | probe, javac, java (same) |
| rt `MinimalDashLogicTest`, faithful | **3** | 6 javac errors: `package javax.baja.nre.annotations does not exist`, then `adapter sources do not compile: …BMinimalDash.java (… class path NIAGARA_HOME/modules …)` | 2 probes → 1 |
| rt `MinimalDashLogicTest`, flat | 0 | `OK (6 tests)`, empty stderr | 2 probes → 1 |
| ux `--all`, no home | 0 | `OK (12 tests)` · NOTICE · `3 classes, 12 tests, 0 failures` | same |
| ux `--all`, faithful | **3** | 8 errors (`nre.annotations` and `javax.servlet.http` missing), adapter failure line | 2 probes → 1 |
| ux `--all`, flat | 0 | `OK (12 tests)` · `3 classes, 12 tests, 0 failures` | 2 probes → 1 |
| ux `--all`, noweb (negative) | 3 | 11 errors, `package javax.baja.web does not exist`, adapter failure line | 2 probes → 1 |
| rt `--all`, no home | 3 | 64 errors: the TestNG station tests `BMinimalDashLink*` need baja/test-wb, then `… does not compile … a compile error is not a RED` | same |

The class hashes logged by the wrapper were equal between the sides. The adapter compile in the flat cells produced
the same `BMinimalDash.class`, `BMinimalDashServlet.class` and pure classes as the direct compile above. Both runs
gave the same statuses, streams, children and hashes. The `run-pure-test` binaries differ between runs because the
kit's flags do not include `-trimpath`, so the build directory is embedded.

### How far #1748 gets

- The pure tests compile and pass on both sides with the real JDK 8: rt with a single class (6 tests) and ux with
  `--all` (3 classes, 12 tests).
- The adapter compile against real jars succeeds only in the lab's flat layout. With the faithful layout,
  `adapterClassPath` (`siblings.go`) uses `<home>/modules/*` only. So `nre.jar` (the `@NiagaraType` annotations) and
  the servlet API, which both live in `bin/ext/`, are not on it, and both sides exit 3. This is the same on Stable
  and NEXT, so it is not a regression. This run did not test whether a full real home or a `mirror-niagara-home`
  mirror would supply these classes another way.
- Follow-up: `adapterClassPath` now
  appends `<home>/bin/ext/nre.jar` and then `<home>/bin/ext/javax.servlet-api-3.1.0.jar` after `modules/*` and the
  sibling part jars. Each is added only when it is a regular file, so a symlink, a directory or a missing jar adds
  nothing. Linked `bin` or `ext` directories are skipped. No other `bin/ext` jar and no wildcard is added. `-proc:none`, the no-home NOTICE and the exit 3 for a
  home without `modules/*.jar` are unchanged. A compile error's class path note names the extension jars that
  were on the class path. This change is covered by the `go/internal/puretest` tests with fake `javac`. The
  faithful-layout cells above describe the original comparison, not the fixed candidate.
- `--all` cannot be used on MinimalDash-rt: its `srcTest/` mixes the pure JUnit test with TestNG station tests.

## Original-layout recheck (Java 8, Niagara 4.15.6.20)

The original failure reproduced at `a7962e71f` and on Stable. Repeating the same eight direct compilations and eight CLI cases per side with `9d034843f` changed only two CLI outcomes:

| Original directories, no flattening | Stable | NEXT | Control |
|---|---:|---:|---|
| rt single | 3 | 0, 6 tests | 4 class hashes match flat |
| ux `--all` | 3 | 0, 12 tests | 22 class hashes match flat |

Normalized output, child sequence and class hashes matched the earlier NEXT flat controls. Direct cases matched across versions. The missing web dependency and mixed rt test suite still failed with exit 3. Vendor inputs and fixture hashes stayed intact. Records: `real-java-run-6nh4rrzn` (before), `real-java-run-oss31m4d` (after), `closure-9Ix8zCEW/compare.py` (private lab).

This covers only the four named real JARs in their original directories. A mirror whose `bin` is a symlink does **not** gain these dependencies. This does not establish full-home behavior, Gradle ux packaging, or a cause for timeout #1748.

## Limits

- An A/B of identical fixture sources. Only `go/` differs between the sides, so the `javac` half shows the same
  inputs giving the same bytes, not a compiler change.
- Pristine sources only. The Slot-o-Matic output of the parent's Gradle lab was not needed for these compiles and was
  not used. Gradle, the vendor plugin, Slot-o-Matic, jar packaging, signing and the station are outside this record.
- The four named jars are copies. No full distribution, `/mnt/c` mount timing or modules wildcard was measured.
- `wall_s` values are incidental, not measurements. The load average was 1.4–4.1 on 16 CPUs.
- JUnit and hamcrest come from the account Gradle cache, pinned by sha256. They are not distribution files.

## Reproduce (from the NEXT root)

Use the clean subshell from [JAVA-FIXTURE](JAVA-FIXTURE.md#run-the-tests-from-the-next-root), with
`E=$(mktemp -d "$PWD/n4-platform/.lab/real-java-env-XXXXXX")` and a new
`R=$(mktemp -d "$PWD/n4-platform/.lab/real-java-run-XXXXXX")`. Its last command is
`/usr/bin/python3 -I -B n4-platform/.lab/real-java-tools/realjava.py "$R"` (sha256 `c5441892…5229`, private and not
committed), under `timeout 1500`. Each run writes about 218 MiB, most of it Go caches, and its `record.json`. The
recorded runs are `real-java-run-vymw5Q` and `real-java-run-RzCQlZ`. Each took about 50 s.

## Cross-check on generated code

Separately from the pristine A/B above, the [Gradle fixture](GRADLE-415.md) generated slots for both parts. With the two Gradle-built rt classes plus `baja.jar`, `web-rt.jar`, `nre.jar` and `javax.servlet-api-3.1.0.jar` on the explicit classpath, Java 8 `javac -proc:none` compiled the four generated-tree ux source files into ten classes including `BMinimalDashServlet`. All ten were major 52 (`gradle415-o2akYRng/ux-check`). This does not replace Gradle packaging, annotation processing, signature verification or a station test.
