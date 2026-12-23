#!/usr/bin/env python3
"""Synthetic Java 8 fixture for the #1748 pure-test workload: one module part, one target home, one isolated HOME.

prepare(dest, variant) writes, under a fresh n4-platform/.lab/java-fixture-* directory:
  module/Synth-rt   a pure production class (src/) and two JUnit 4 classes of 7 tests each (srcTest/test/)
  home/modules      synth-rt.jar, compiled from a generated stub with the real Java 8 and zipped reproducibly
  user/.gradle      junit 4.13.2 and hamcrest-core 1.3, copied from the read-only Gradle cache after a sha256 check
  jvm/bin           java and javac wrappers: every fixture JVM runs with java.io.tmpdir=jvm/tmp, user.home=user and
                    -XX:-UsePerfData, and is logged in jvm/calls.log; put jvm/bin first on a child's PATH
Variants: pass · failing-assertion (one wrong expectation) · missing-dependency (an adapter in src/ uses a class the
target jar lacks). Usage and limits: docs/JAVA-FIXTURE.md. CLI exits: 0 written · 2 usage · 3 refused (FixtureError).
"""
import argparse
import dataclasses
import hashlib
import json
import os
import pwd
import shlex
import subprocess
import sys
import zipfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))  # -I omits the script directory
import fixture_cache  # noqa: E402
from fixture_cache import FixtureError  # noqa: E402

GENERATOR_VERSION = 1
JDK = "/usr/lib/jvm/java-8-openjdk-amd64"
LAB = Path(__file__).resolve().parent / ".lab"
PREFIX = "java-fixture-"
VARIANTS = ("pass", "failing-assertion", "missing-dependency")
# (Maven path under files-2.1, file name, sha256): the only dependency inputs, public and pinned.
DEPENDENCIES = (
    ("junit/junit/4.13.2", "junit-4.13.2.jar", "8e495b634469d64fb8acfa3495a065cbacc8a0fff55ce1e31007be4c16dc57d3"),
    ("org.hamcrest/hamcrest-core/1.3", "hamcrest-core-1.3.jar",
     "66fdef91e9739348df7a096aa384a5685f4e875584cce89386a7a47251c4d8e9"),
)
PKG = "com/example/synth"
ZIP_TIME = (1980, 1, 1, 0, 0, 0)

CORE = """package com.example.synth;

/** Synthetic pure decision core: java.lang only, no Baja type. */
final class DeadbandCore {
  private DeadbandCore() {}
  static double clamp(double v, double lo, double hi) { return v < lo ? lo : v > hi ? hi : v; }
  static boolean inBand(double v, double setpoint, double band) { return Math.abs(v - setpoint) <= band / 2; }
  static boolean next(boolean on, double v, double onAt, double offBelow) { return on ? v >= offBelow : v >= onAt; }
  static double percent(double v, double lo, double hi) {
    if (hi <= lo) throw new IllegalArgumentException("empty span");
    return 100.0 * (clamp(v, lo, hi) - lo) / (hi - lo);
  }
  static double mean(double[] values) {
    if (values.length == 0) return Double.NaN;
    double sum = 0;
    for (double v : values) sum += v;
    return sum / values.length;
  }
}
"""
LIMITS = (
    ("clamp_raises_a_low_value", "assertEquals(0.0, DeadbandCore.clamp(-5, 0, 10), 0.0);"),
    ("clamp_lowers_a_high_value", "assertEquals(10.0, DeadbandCore.clamp(12, 0, 10), 0.0);"),
    ("clamp_keeps_an_inner_value", "assertEquals(4.5, DeadbandCore.clamp(4.5, 0, 10), 0.0);"),
    ("band_includes_its_edge", "assertTrue(DeadbandCore.inBand(21.0, 20.0, 2.0));"),
    ("band_excludes_beyond_its_edge", "assertFalse(DeadbandCore.inBand(21.5, 20.0, 2.0));"),
    ("mean_of_values", "assertEquals(2.5, DeadbandCore.mean(new double[] {1, 2, 3, 4}), 1e-9);"),
    ("mean_of_nothing_is_nan", "assertTrue(Double.isNaN(DeadbandCore.mean(new double[0])));"),
)
STATE = (
    ("turns_on_at_threshold", "assertTrue(DeadbandCore.next(false, 30, 30, 25));"),
    ("stays_off_below_threshold", "assertFalse(DeadbandCore.next(false, 29.9, 30, 25));"),
    ("stays_on_inside_hysteresis", "assertTrue(DeadbandCore.next(true, 26, 30, 25));"),
    ("turns_off_below_release", "assertFalse(DeadbandCore.next(true, 24.9, 30, 25));"),
    ("percent_of_span", "assertEquals(50.0, DeadbandCore.percent(15, 10, 20), 1e-9);"),
    ("percent_is_clamped", "assertEquals(100.0, DeadbandCore.percent(99, 10, 20), 1e-9);"),
    ("percent_rejects_an_empty_span", "try { DeadbandCore.percent(1, 5, 5); fail(\"no exception\"); }"
     " catch (IllegalArgumentException e) { assertEquals(\"empty span\", e.getMessage()); }"),
)
ADAPTER = """package com.example.synth;

import synth.baja.BMissing;
import synth.baja.BStub;

/** Adapter beside the pure core: compiled only against a target home, whose jar has BStub but not BMissing. */
public final class BSynthPoint {
  double read() { return DeadbandCore.clamp(BStub.id(BMissing.value()), 0, 100); }
}
"""
STUB = """package synth.baja;

public final class BStub {
  private BStub() {}
  public static double id(double v) { return v; }
}
"""


@dataclasses.dataclass(frozen=True)
class Fixture:
    root: Path
    module: Path
    home: Path
    user_home: Path
    jvm_bin: Path
    inputs: dict


def sha_bytes(data):
    return hashlib.sha256(data).hexdigest()


def sha_file(path):
    return sha_bytes(Path(path).read_bytes())


def junit_class(name, cases):
    body = "".join(f"\n  @Test\n  public void {m}() {{\n    {code}\n  }}\n" for m, code in cases)
    return (f"package com.example.synth;\n\nimport org.junit.Test;\nimport static org.junit.Assert.*;\n\n"
            f"public class {name} {{{body}}}\n")


def default_gradle_files():
    """The Gradle module cache of the account's own home (from the passwd entry, not HOME, which a lab replaces)."""
    return Path(pwd.getpwuid(os.getuid()).pw_dir) / ".gradle/caches/modules-2/files-2.1"


def load_dependency(files_root, group, name, digest):
    """Return (path, bytes) of the first cached copy, in name order, that is a regular file reached through no link
    and whose content has the pinned digest. Nothing else in the cache is opened."""
    base = Path(files_root) / group
    try:
        with fixture_cache.directory(base) as parent:
            copies = sorted(os.listdir(parent))
    except (FileNotFoundError, NotADirectoryError):
        copies = []
    for copy in copies:
        try:
            with fixture_cache.directory(base / copy) as parent, fixture_cache.regular(parent, name) as f:
                data = f.read()
        except (FileNotFoundError, NotADirectoryError, FixtureError):
            continue
        if sha_bytes(data) == digest:
            return base / copy / name, data
    raise FixtureError(f"{name}: no regular cached copy with sha256 {digest} under {base}")


def source_hashes(files_root):
    return {name: sha_bytes(load_dependency(files_root, g, name, d)[1]) for g, name, d in DEPENDENCIES}


def check_dest(dest):
    """dest must be an empty or new directory under n4-platform/.lab/java-fixture-*, reached through no link. Only
    checks: the caller creates it once every input is verified. The lab itself is refused, like any other path."""
    if LAB.is_symlink():
        raise FixtureError(f"{LAB} is a symlink")
    dest = Path(os.path.abspath(dest))
    parts = dest.relative_to(LAB).parts if dest.is_relative_to(LAB) else ()
    if os.path.realpath(dest) != str(dest) or not parts or not parts[0].startswith(PREFIX):
        raise FixtureError(f"{dest}: the destination must be under {LAB}/{PREFIX}*, reached through no link")
    if dest.exists() and (not dest.is_dir() or any(dest.iterdir())):
        raise FixtureError(f"{dest}: the destination is not empty")
    return dest


def make_jvm(root, user):
    """Write jvm/bin/{java,javac}: the real JDK 8 tool with a lab tmpdir and user.home and no hsperfdata file (which
    HotSpot writes under /tmp whatever java.io.tmpdir says). They add nothing to stdout or stderr."""
    jbin, tmp = root / "jvm/bin", root / "jvm/tmp"
    for d in (jbin, tmp, user):
        d.mkdir(mode=0o700, parents=True)
    flags = ("-XX:-UsePerfData", f"-Djava.io.tmpdir={tmp}", f"-Duser.home={user}")
    log = shlex.quote(str(root / "jvm/calls.log"))
    for tool, pre in (("java", ""), ("javac", "-J")):
        args = " ".join(shlex.quote(pre + f) for f in flags)
        (jbin / tool).write_text(f'#!/bin/sh\nprintf "%s\\n" "{tool} $*" >> {log}\n'
                                 f'exec {shlex.quote(f"{JDK}/bin/{tool}")} {args} "$@"\n')
        (jbin / tool).chmod(0o700)
    return jbin


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def module_paths(module, variant):
    src, tests = module / "src" / PKG, module / "srcTest/test" / PKG
    paths = [src / "DeadbandCore.java", tests / "DeadbandCoreLimitsTest.java", tests / "DeadbandCoreStateTest.java"]
    if variant == "missing-dependency":
        paths.append(src / "BSynthPoint.java")
    return paths


def generate(module, variant):
    core, limits, state_test, *adapter = module_paths(module, variant)
    write(core, CORE)
    write(limits, junit_class("DeadbandCoreLimitsTest", LIMITS))
    state = STATE
    if variant == "failing-assertion":
        state = tuple((m, c.replace("50.0", "51.0") if m == "percent_of_span" else c) for m, c in STATE)
    write(state_test, junit_class("DeadbandCoreStateTest", state))
    if adapter:
        write(adapter[0], ADAPTER)


def build_home(root, jvm_bin, user):
    """Compile the stub with the real Java 8 and zip it with fixed entry order and times: same bytes on every run."""
    src, classes = root / "build/stub/synth/baja/BStub.java", root / "build/classes"
    write(src, STUB)
    classes.mkdir(parents=True)
    env = {"PATH": f"{jvm_bin}:/usr/bin:/bin", "HOME": str(user), "TMPDIR": str(root / "jvm/tmp"), "LC_ALL": "C"}
    p = subprocess.run([str(jvm_bin / "javac"), "-g:none", "-encoding", "UTF-8", "-d", str(classes), str(src)],
                       env=env, capture_output=True, timeout=300)
    if p.returncode != 0:
        raise FixtureError(f"javac of the synthetic stub failed: {p.stderr.decode(errors='replace')}")
    jar = root / "home/modules/synth-rt.jar"
    jar.parent.mkdir(parents=True)
    entries = (("META-INF/MANIFEST.MF", b"Manifest-Version: 1.0\r\nCreated-By: java_fixture\r\n\r\n"),
               ("synth/baja/BStub.class", (classes / "synth/baja/BStub.class").read_bytes()))
    with zipfile.ZipFile(jar, "w", zipfile.ZIP_DEFLATED) as z:
        for name, data in entries:
            z.writestr(zipfile.ZipInfo(name, ZIP_TIME), data, zipfile.ZIP_DEFLATED)
    return root / "home"


def prepare(dest, variant="pass", gradle_files=None):
    import lab_space

    lab_space.require_space()
    if variant not in VARIANTS:
        raise FixtureError(f"unknown variant {variant!r}; one of {', '.join(VARIANTS)}")
    root = check_dest(dest)
    files_root = Path(gradle_files) if gradle_files else default_gradle_files()
    deps = [(g, n, *load_dependency(files_root, g, n, d)) for g, n, d in DEPENDENCIES]  # even on hits
    user, module, home = root / "user", root / "module/Synth-rt", root / "home"
    paths = module_paths(module, variant) + [
        root / "build/stub/synth/baja/BStub.java", root / "build/classes/synth/baja/BStub.class",
        home / "modules/synth-rt.jar",
    ]
    log = root / "jvm/calls.log"
    identity = (GENERATOR_VERSION, sha_file(__file__), sha_file(fixture_cache.__file__), variant, DEPENDENCIES, fixture_cache.toolchain(JDK))

    def start():
        check_dest(root).mkdir(mode=0o700, exist_ok=True)
        return make_jvm(root, user)

    def build():
        jbin = start()
        generate(module, variant)
        build_home(root, jbin, user)
        # Keep the actual stub invocation as provenance, not the original run's paths or later calls.
        trace = log.read_bytes().replace(os.fsencode(root), b"<template>")
        return [p.read_bytes() for p in paths] + [trace]

    cached = fixture_cache.template(LAB, identity, paths + [log], build)
    if cached is not None:
        start()
        for path, data in zip(paths + [log], cached, strict=True):
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
    jvm_bin = root / "jvm/bin"
    for group, name, path, data in deps:
        staged = user / ".gradle/caches/modules-2/files-2.1" / group / path.parent.name / name
        staged.parent.mkdir(parents=True)
        staged.write_bytes(data)
    inputs = {"variant": variant, "dependencies": {n: sha_bytes(data) for _, n, _, data in deps},
              "home_jar_sha256": sha_file(home / "modules/synth-rt.jar"),
              "module_sha256": {str(p.relative_to(module)): sha_file(p) for p in sorted(module.rglob("*.java"))}}
    return Fixture(root, module, home, user, jvm_bin, inputs)


def main(argv=None):
    ap = argparse.ArgumentParser(prog="java_fixture.py", description="Write the synthetic Java 8 pure-test fixture.")
    ap.add_argument("--variant", choices=VARIANTS, default="pass")
    ap.add_argument("--gradle-files", help="Gradle files-2.1 cache to copy the pinned jars from (default: the "
                    "account's ~/.gradle/caches/modules-2/files-2.1, read only)")
    ap.add_argument("dest", help=f"new or empty directory under n4-platform/.lab/{PREFIX}*")
    args = ap.parse_args(argv)
    os.umask(0o077)
    try:
        f = prepare(args.dest, args.variant, args.gradle_files)
    except (FixtureError, OSError, subprocess.SubprocessError) as e:
        print(f"java_fixture: {e}", file=sys.stderr)
        return 3
    print(json.dumps({"root": str(f.root), "module": str(f.module), "home": str(f.home),
                      "user_home": str(f.user_home), "jvm_bin": str(f.jvm_bin), "inputs": f.inputs}, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
