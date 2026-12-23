# Synthetic Java 8 fixture for the #1748 pure-test workload

`n4-platform/java_fixture.py` writes one reproducible pure-test workload: the input that a later controlled #1748
timing run needs. It is the input only, not the timing run. It contains no benchmark, comparator or customer
material.

## What it writes

`prepare(dest, variant)`, or `java_fixture.py [--variant V] [--gradle-files DIR] DEST`, needs `DEST` to be a new or
empty directory under `n4-platform/.lab/java-fixture-*` that is reached through no link. Any other `DEST` is refused
before anything is read or written: the lab root itself, a path outside the lab, a link or a non-empty directory. The
CLI then exits 3 with one `java_fixture: …` line on stderr and nothing on stdout. It writes:

| Path under `DEST` | Content |
|---|---|
| `module/Synth-rt/src/com/example/synth/DeadbandCore.java` | A pure `final class` that uses only `java.lang` |
| `module/Synth-rt/srcTest/test/com/example/synth/DeadbandCore{Limits,State}Test.java` | Two JUnit 4 classes with 7 tests each (14 tests in total) |
| `home/modules/synth-rt.jar` | A synthetic target home. It is compiled from a generated `synth.baja.BStub` with `/usr/lib/jvm/java-8-openjdk-amd64` and zipped with a fixed entry order and fixed times, so every run produces the same bytes |
| `user/.gradle/caches/modules-2/files-2.1/…` | `junit-4.13.2.jar` and `hamcrest-core-1.3.jar`, copied into an isolated HOME |
| `build/` | The stub source and class files that produced the jar |
| `jvm/bin/{java,javac}` | Wrappers that exec the real JDK 8 tool with `-XX:-UsePerfData`, `-Djava.io.tmpdir=DEST/jvm/tmp` and `-Duser.home=DEST/user` (`-J` for javac). Each wrapper adds one line to `jvm/calls.log` and writes nothing to stdout or stderr |

Every JVM of the fixture runs through these wrappers: the stub compile, and the `javac` and `java` children of
`run-pure-test` when `jvm/bin` comes first on their `PATH`. The wrappers are scoped to that one child environment and
change no global setting. They exist because a bare JVM takes `user.home` from the passwd entry (not `HOME`), defaults
`java.io.tmpdir` to `/tmp`, and writes `/tmp/hsperfdata_<user>/<pid>` whatever `java.io.tmpdir` says. The wrappers
are used instead of `JAVA_TOOL_OPTIONS` because that variable makes every JVM print `Picked up …` on stderr, which
would change the runner's streams.

The two jars are the only dependency inputs. They come read-only from the account's
`~/.gradle/caches/modules-2/files-2.1`, located through the passwd entry because a lab replaces `HOME`. A cached copy
is used only when it is a regular file, reached through no link and its sha256 matches the pinned value:
`8e495b63…57d3` for junit and `66fdef91…d8e9` for hamcrest. Both jars are checked before anything is written.
Anything else in the cache is never opened. If no copy qualifies, the generator raises `FixtureError` (CLI exit 3)
and writes nothing.

The CLI prints JSON with the paths and the input digests: the dependencies, the home jar and every generated source.

Variants (each one is opt-in; the default is `pass`):

- `failing-assertion`: `DeadbandCoreStateTest.percent_of_span` expects `51.0`, and the code returns `50.0`.
- `missing-dependency`: adds the adapter `src/…/BSynthPoint.java`. It uses `synth.baja.BStub`, which is in the
  synthetic jar, and `synth.baja.BMissing`, which is not.

## What is reused

`prepare` compiles the stub once per template, not once per destination. A hit still needs both verified Gradle
inputs and a fresh `DEST`. Every run gets its own files, wrappers, HOME, JVM scratch space and log. The first line of
`jvm/calls.log` records the stub build: on a hit, `<template>` marks the original compiler invocation, **not** a
new JVM. Later lines belong only to this run.

- `.lab/.java-fixture-cache/` is a private cache, not a run. The key covers the generator version and source,
  variant, dependency pins and JDK file hashes (launchers, release metadata and Java 8 libraries when present).
- A directory lock serializes fills. A successful build publishes one read-only file atomically. It holds the
  generated module, stub source and class, target jar and normalized build trace, never the wrappers or Gradle jars.
- A hit checks owner, permissions, file type, link count and a checksum covering the key and payload. Links or
  invalid entries cause a refusal before staging; the generator never repairs them or uses cache data as paths.
  The checksum detects corruption, not deliberate forgery by the account that owns this private lab.

## Run the tests (from the NEXT root)

For just the reuse and isolation contract, use the lab's existing private `tmp` directory. This test creates and
cleans up a disposable fake lab, with synthetic pinned bytes and shell stand-ins for the JDK. It runs no real builds.

```bash
TMPDIR="$PWD/n4-platform/.lab/tmp" /usr/bin/python3 -I -B n4-platform/test_fixture_cache.py
```

On WSL, the CLI checks for at least 60 GB free on `/mnt/c` before preparing the fixture. A refusal exits 3.
For the full Java and Go checks, use the clean subshell from the [lab README](../README.md) with `go` taken
from the real toolchain directory. Its
`HOME`/XDG/`TMPDIR` directories are a fresh `n4-platform/.lab/java-fixture-env-*`:

```bash
(
  set -eu; umask 077
  E=$(mktemp -d "$PWD/n4-platform/.lab/java-fixture-env-XXXXXX"); mkdir -p "$E"/{home,tmp,cache,config,data,state,gradle}
  jdk=/usr/lib/jvm/java-8-openjdk-amd64
  env -i HOME="$E/home" TMPDIR="$E/tmp" XDG_CACHE_HOME="$E/cache" XDG_CONFIG_HOME="$E/config" \
    XDG_DATA_HOME="$E/data" XDG_STATE_HOME="$E/state" GRADLE_USER_HOME="$E/gradle" JAVA_HOME="$jdk" \
    PATH="$jdk/bin:/home/linuxbrew/.linuxbrew/bin:/usr/bin:/bin" \
    GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOFLAGS=-p=1 GOCACHE_TRIM=0 \
    /usr/bin/python3 -I -B n4-platform/test_java_fixture.py
)
```

`test_java_fixture.py` creates one fresh `n4-platform/.lab/java-fixture-*` directory and keeps it as evidence. Its
`gocache` (about 58 MB) is the bulk of it. In that directory the tests build the existing `go/cmd/run-pure-test`
with the real Go: a fresh `GOCACHE`, offline. Then they run `run-pure-test --all <module>` directly with only
`HOME` (the staged `user/`), `TMPDIR`, `PATH` (`DEST/jvm/bin:/usr/bin:/bin`, with no JDK directory, so every Java child
goes through a wrapper), `JAVA_HOME` and `RUN_PURE_TEST_KIT_JAVA` (the value that the launcher sets). They also set
`NIAGARA_HOME` for the cases that use the synthetic home. Each case checks the exit code and the stdout and stderr
that it produced. Each case also checks:

- `module/`, `home/`, `user/`, `build/` and `jvm/bin/` are byte-identical before and after.
- The scratch directory and `jvm/tmp` are empty after.
- `calls.log` shows `javac` and exactly one `java` (JUnitCore), or none when the adapter compile stops the run.
- The public cached jars still have their pinned digests.

Two more tests:

- The CLI on `n4-platform/.lab` exits 3 with the exact refusal line and leaves the lab listing unchanged.
- A probe compiled and run through the wrappers prints `java.io.tmpdir` = `DEST/jvm/tmp`, `user.home` = `DEST/user`
  and the VM option `UsePerfData` = `false`. The probe's stdout and stderr are checked exactly.

| Variant | `NIAGARA_HOME` | Exit | Observed |
|---|---|---|---|
| `pass` | unset | 0 | `OK (14 tests)`; stderr is exactly the adapter NOTICE followed by `run-pure-test: 2 classes, 14 tests, 0 failures` |
| `pass` | synthetic | 0 | `OK (14 tests)`; stderr is exactly the summary line |
| `failing-assertion` | synthetic | 1 | `Tests run: 14,  Failures: 1`, `expected:<51.0> but was:<50.0>`; summary `… 1 failures` |
| `missing-dependency` | synthetic | 3 | empty stdout; the only unresolved symbols are `class BMissing` and `variable BMissing` (`2 errors`); `adapter sources do not compile: …/BSynthPoint.java`; no summary line |
| `missing-dependency` | unset | 0 | The adapter is skipped with the NOTICE, and the 14 tests pass |

## Limits

- **It does not reproduce #1748.** The workload has the reported shape: two classes, 14 tests, with and without a
  target home. No timeout was observed, and none is claimed. This fixture also does not yet separate discovery,
  class path, compiler, test and shutdown time. The `wall_s` and `cpu_s` values from `dispatch.run` are single
  samples.
- The launcher `toolbelt/run-pure-test.sh` is not used because its `go-tool.sh` writes `go/bin` and a shared binary
  cache. The tests run the binary built from the working tree, with the environment that the launcher would add.
- The target home is a single synthetic jar, not a Niagara distribution. This work uses no Gradle wrapper, vendor
  plugin, Slot-o-Matic or station. The real-distribution and wrapper/plugin parts of S7 still need their own fixtures.
- The JVM settings are proven by the probe and by `calls.log`, which shows that every Java child of a case went
  through a wrapper. No test runs a JVM without `-XX:-UsePerfData` as a negative control, because that run would
  write `/tmp`. A tool that starts the JDK by absolute path, rather than by name through `PATH`, would bypass the
  wrappers. `run-pure-test` starts it by name.
- The test process itself runs no JVM. The `PATH` in its outer clean environment still lists the JDK only because
  of the lab README template.
- Lab directories are not removed automatically. Remove only known `java-fixture-*` outputs of a finished run.
