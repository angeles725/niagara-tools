#!/usr/bin/env python3
"""Tests for java_fixture.py: the generator itself and the existing Go run-pure-test --all on its output.

Run it in the clean environment of docs/JAVA-FIXTURE.md. Every write goes to one fresh n4-platform/.lab/java-fixture-*
directory, kept as evidence. Needs the real Go (first ELF `go` on PATH), Java 8 and the two public cached jars.
"""
import json
import os
import re
import subprocess
import sys
import tempfile
import unittest
import zipfile
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402  (reused: real Go selection, the timed runner, the tree manifest)
import java_fixture as jf  # noqa: E402

LAB = Path(__file__).resolve().parent / ".lab"
REPO = LAB.parent.parent
STDOUT_OK = re.compile(r"JUnit version 4\.13\.2\n\.{14}\nTime: [0-9.,]+\n\nOK \(14 tests\)\n\n")
SUMMARY = "run-pure-test: 2 classes, 14 tests, {} failures\n"
NOTICE = ("run-pure-test: NOTICE the Baja adapters under src/ were not compiled (NIAGARA_HOME is not set): a helper "
          "deleted by a refactor passes these tests and fails only at gradle — export NIAGARA_HOME=<mirror> to compile "
          "them here\n")


PROBE = """import java.lang.management.ManagementFactory;
import com.sun.management.HotSpotDiagnosticMXBean;
public class Probe { public static void main(String[] a) {
  String perf = ManagementFactory.getPlatformMXBean(HotSpotDiagnosticMXBean.class).getVMOption("UsePerfData").getValue();
  System.out.println(System.getProperty("java.io.tmpdir") + "|" + System.getProperty("user.home") + "|" + perf);
} }
"""


def calls(f):
    """The Java children the fixture's lab wrappers ran, one `<tool> <args>` line each."""
    log = f.root / "jvm" / "calls.log"
    return log.read_text().splitlines() if log.exists() else []


def setUpModule():
    global RUN, BIN, SOURCE_JARS
    RUN = Path(tempfile.mkdtemp(prefix="java-fixture-", dir=LAB))
    for d in ("gocache", "gopath", "bin", "tmp"):
        (RUN / d).mkdir()
    go = dispatch.select_real_go(os.environ.get("PATH", ""))
    BIN = RUN / "bin" / "run-pure-test"
    env = {"HOME": str(RUN / "tmp"), "TMPDIR": str(RUN / "tmp"), "GOCACHE": str(RUN / "gocache"),
           "GOPATH": str(RUN / "gopath"), "PATH": f"{os.path.dirname(go)}:/usr/bin:/bin", "GOTOOLCHAIN": "local",
           "GOPROXY": "off", "GOFLAGS": "-p=1", "GOMAXPROCS": "2"}
    build = dispatch.run([go, "build", "-buildvcs=false", "-o", BIN, "./cmd/run-pure-test"], env, REPO / "go", 900)
    if build.status != 0:
        raise RuntimeError(f"go build run-pure-test failed: {build.stderr.decode(errors='replace')}")
    SOURCE_JARS = jf.source_hashes(jf.default_gradle_files())
    print(f"java-fixture run dir: {RUN.relative_to(REPO)} (go build {build.wall_s}s)", file=sys.stderr)


def fresh(name):
    return Path(tempfile.mkdtemp(prefix=f"java-fixture-{name}-", dir=RUN))


class Generator(unittest.TestCase):
    def test_default_is_one_pure_class_and_two_test_classes_of_seven_tests(self):
        f = jf.prepare(fresh("gen"), "pass")
        src = sorted(p.relative_to(f.module / "src") for p in (f.module / "src").rglob("*.java"))
        tests = sorted((f.module / "srcTest").rglob("*.java"))
        self.assertEqual([Path("com/example/synth/DeadbandCore.java")], src)
        self.assertEqual(["DeadbandCoreLimitsTest.java", "DeadbandCoreStateTest.java"], [p.name for p in tests])
        self.assertEqual([7, 7], [p.read_text().count("@Test") for p in tests])
        self.assertNotIn("import", (f.module / "src" / src[0]).read_text())

    def test_generation_is_deterministic_and_variants_differ_only_where_named(self):
        a, b = jf.prepare(fresh("a"), "pass"), jf.prepare(fresh("b"), "pass")
        self.assertEqual(dispatch.manifest(a.module), dispatch.manifest(b.module))
        self.assertEqual(dispatch.manifest(a.home), dispatch.manifest(b.home))
        fail = dispatch.effects(dispatch.manifest(a.module), dispatch.manifest(jf.prepare(fresh("f"), "failing-assertion").module))
        self.assertEqual({"added": [], "removed": [], "changed": ["srcTest/test/com/example/synth/DeadbandCoreStateTest.java"]}, fail)
        dep = dispatch.effects(dispatch.manifest(a.module), dispatch.manifest(jf.prepare(fresh("d"), "missing-dependency").module))
        self.assertEqual({"added": ["src/com/example/synth/BSynthPoint.java"], "removed": [], "changed": []}, dep)

    def test_target_home_holds_one_jar_built_from_scratch(self):
        f = jf.prepare(fresh("home"), "pass")
        self.assertEqual(["synth-rt.jar"], sorted(os.listdir(f.home / "modules")))
        with zipfile.ZipFile(f.home / "modules" / "synth-rt.jar") as z:
            self.assertEqual(["META-INF/MANIFEST.MF", "synth/baja/BStub.class"], z.namelist())

    def test_staged_jars_are_the_verified_public_jars(self):
        f = jf.prepare(fresh("stage"), "pass")
        staged = {p.name: jf.sha_file(p) for p in (f.user_home / ".gradle").rglob("*.jar")}
        self.assertEqual({name: digest for _, name, digest in jf.DEPENDENCIES}, staged)
        self.assertEqual(SOURCE_JARS, jf.source_hashes(jf.default_gradle_files()))

    def test_a_wrong_digest_or_a_link_in_the_cache_is_refused_and_nothing_is_staged(self):
        cache = fresh("cache")
        group, name, _ = jf.DEPENDENCIES[0]
        (cache / group / "x").mkdir(parents=True)
        (cache / group / "x" / name).write_bytes(b"not junit")
        dest = fresh("wrong")
        with self.assertRaisesRegex(jf.FixtureError, f"{name}: no regular cached copy with sha256"):
            jf.prepare(dest, "pass", gradle_files=cache)
        self.assertFalse((dest / "user").exists())
        os.remove(cache / group / "x" / name)
        os.symlink(jf.load_dependency(jf.default_gradle_files(), *jf.DEPENDENCIES[0])[0], cache / group / "x" / name)
        with self.assertRaisesRegex(jf.FixtureError, "no regular cached copy"):
            jf.prepare(fresh("link"), "pass", gradle_files=cache)

    def test_a_destination_outside_a_fresh_lab_directory_is_refused(self):
        for dest, why in ((RUN.parent / "elsewhere", "java-fixture-"), (RUN, "not empty")):
            with self.assertRaisesRegex(jf.FixtureError, why):
                jf.prepare(dest, "pass")
        self.assertFalse((RUN.parent / "elsewhere").exists())

    def test_cli_refuses_the_lab_root_itself_with_exit_3_and_writes_nothing(self):
        before = sorted(os.listdir(LAB))
        p = subprocess.run([sys.executable, "-I", "-B", jf.__file__, str(LAB)], capture_output=True,
                           env=dict(os.environ))
        expected = f"java_fixture: {LAB}: the destination must be under {LAB}/java-fixture-*, reached through no link\n"
        self.assertEqual((3, b"", expected.encode()), (p.returncode, p.stdout, p.stderr))
        self.assertEqual(before, sorted(os.listdir(LAB)))

    def test_every_fixture_jvm_keeps_tmpdir_and_home_in_the_lab_with_perfdata_off(self):
        f = jf.prepare(fresh("jvm"), "pass")
        self.assertEqual(["javac -g:none"], [" ".join(c.split()[:2]) for c in calls(f)])  # the stub jar build
        probe = f.root / "probe"
        jf.write(probe / "Probe.java", PROBE)
        env = {"PATH": f"{f.jvm_bin}:/usr/bin:/bin", "HOME": str(RUN / "tmp")}
        c = dispatch.run(["javac", "-d", probe, probe / "Probe.java"], env, probe, 300)
        self.assertEqual((0, b"", b""), (c.status, c.stdout, c.stderr))
        r = dispatch.run(["java", "-cp", probe, "Probe"], env, probe, 300)
        self.assertEqual((0, f"{f.root}/jvm/tmp|{f.user_home}|false\n".encode(), b""), (r.status, r.stdout, r.stderr))
        self.assertEqual([], os.listdir(f.root / "jvm" / "tmp"))

    def test_cli_prints_the_paths_and_input_digests_and_rejects_an_unknown_variant(self):
        dest = fresh("cli")
        p = subprocess.run([sys.executable, "-I", "-B", jf.__file__, "--variant", "missing-dependency", str(dest)],
                           capture_output=True, env=dict(os.environ))
        self.assertEqual((0, b""), (p.returncode, p.stderr))
        out = json.loads(p.stdout)
        self.assertEqual(str(dest / "module" / "Synth-rt"), out["module"])
        self.assertEqual(SOURCE_JARS, out["inputs"]["dependencies"])
        bad = subprocess.run([sys.executable, "-I", "-B", jf.__file__, "--variant", "nope", str(fresh("bad"))],
                             capture_output=True, env=dict(os.environ))
        self.assertEqual((2, b""), (bad.returncode, bad.stdout))
        self.assertIn(b"invalid choice: 'nope'", bad.stderr)


class RunPureTestAll(unittest.TestCase):
    """The existing Go run-pure-test --all on the generated module, with and without the synthetic target home."""

    def run_all(self, variant, with_home, junit_runs=1):
        f = jf.prepare(fresh(variant), variant)
        scratch = f.root / "scratch"
        scratch.mkdir()
        # The lab wrappers come first and the JDK is not on PATH: every java/javac child goes through them.
        env = {"HOME": str(f.user_home), "TMPDIR": str(scratch), "PATH": f"{f.jvm_bin}:/usr/bin:/bin",
               "JAVA_HOME": jf.JDK, "RUN_PURE_TEST_KIT_JAVA": str(REPO / "build-n4-module-kit/toolbelt/java")}
        if with_home:
            env["NIAGARA_HOME"] = str(f.home)
        before, prior_calls = dispatch.manifest(f.root), calls(f)
        built = len(prior_calls)
        r = dispatch.run([BIN, "--all", f.module], env, f.root, 300)
        self.assertEqual({"added": [], "removed": [], "changed": ["jvm/calls.log"]},
                         dispatch.effects(before, dispatch.manifest(f.root)))
        self.assertEqual(prior_calls, calls(f)[:built], "the run rewrote prior calls")
        self.assertEqual([], os.listdir(scratch), "the run left its compile directory")
        self.assertEqual([], os.listdir(f.root / "jvm" / "tmp"), "a JVM left a file in its lab tmpdir")
        children = [c.split()[0] for c in calls(f)[built:]]
        self.assertEqual(junit_runs, children.count("java"), children)
        self.assertIn("javac", children)
        self.assertEqual({"java", "javac"}, set(children) | {"java"})
        self.assertFalse(r.timed_out)
        return r.status, r.stdout.decode(), r.stderr.decode()

    def test_pass_without_home_runs_14_tests_and_says_the_adapters_were_not_compiled(self):
        status, out, err = self.run_all("pass", False)
        self.assertEqual((0, NOTICE + SUMMARY.format(0)), (status, err))
        self.assertRegex(out, STDOUT_OK)

    def test_pass_with_home_runs_14_tests_with_no_notice(self):
        status, out, err = self.run_all("pass", True)
        self.assertEqual((0, SUMMARY.format(0)), (status, err))
        self.assertRegex(out, STDOUT_OK)

    def test_failing_assertion_is_exit_1_with_one_failure_of_14(self):
        status, out, err = self.run_all("failing-assertion", True)
        self.assertEqual((1, SUMMARY.format(1)), (status, err))
        self.assertIn("Tests run: 14,  Failures: 1", out)
        self.assertIn("1) percent_of_span(com.example.synth.DeadbandCoreStateTest)", out)
        self.assertIn("expected:<51.0> but was:<50.0>", out)

    def test_missing_dependency_with_home_is_exit_3_before_any_test(self):
        status, out, err = self.run_all("missing-dependency", True, junit_runs=0)
        self.assertEqual((3, ""), (status, out))
        self.assertIn("BSynthPoint.java", err)
        # Only BMissing is unresolved: BStub, which the synthetic jar holds, resolved through NIAGARA_HOME/modules.
        self.assertEqual(["class BMissing", "variable BMissing"], re.findall(r"symbol: +(\w+ \w+)", err))
        self.assertIn("\n2 errors\n", err)
        self.assertRegex(err, r"run-pure-test: adapter sources do not compile: \S+/BSynthPoint\.java ")
        self.assertNotIn("classes,", err)

    def test_missing_dependency_without_home_skips_the_adapter_and_passes(self):
        status, out, err = self.run_all("missing-dependency", False)
        self.assertEqual((0, NOTICE + SUMMARY.format(0)), (status, err))
        self.assertRegex(out, STDOUT_OK)


def tearDownModule():
    if "SOURCE_JARS" in globals():
        assert SOURCE_JARS == jf.source_hashes(jf.default_gradle_files()), "the public cached jars changed"


if __name__ == "__main__":
    unittest.main(verbosity=2)
