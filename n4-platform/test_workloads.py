#!/usr/bin/env python3
"""Focused tests for workloads.py: the workload table, expected verdicts, the Stable/NEXT comparison with its declared
tolerance, the performance margin, the negative controls and the interruption of an own synthetic child.

Run it as docs/WORKLOADS.md shows, with TMPDIR inside n4-platform/.lab/workloads-*: no Go, Git or Java runs; the only
child is a Python sleeper in its own process group, and every scratch directory is removed by its test.
"""
import dataclasses
import os
import signal
import sys
import tempfile
import textwrap
import time
import unittest
from pathlib import Path
from unittest import mock

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402
import workloads  # noqa: E402

W = {w.name: w for w in workloads.WORKLOADS}
NO_EFFECTS = {"added": [], "removed": [], "changed": []}
GOOD = {
    "compile-ok": (0, b"==> compile-only: 2 source file(s) of rt against <work>/home/modules/*.jar and "
                      b"<work>/home/bin/ext/*.jar (no gradle, no signing, no jar written)\n"
                      b"==> compile-only: 2 source file(s) compile\n",
                   b"Picked up JAVA_TOOL_OPTIONS: -Djava.io.tmpdir=<side>/tmp -Duser.home=<side>/home -XX:-UsePerfData\n"),
    "interrupt-compile": (143, b"==> compile-only: 400 source file(s) of rt against <work>/home/modules/*.jar and "
                               b"<work>/home/bin/ext/*.jar (no gradle, no signing, no jar written)\n",
                          b"Picked up JAVA_TOOL_OPTIONS: -Djava.io.tmpdir=<side>/tmp -Duser.home=<side>/home "
                          b"-XX:-UsePerfData\n"),
}


def sample(name="compile-ok", **change):
    status, out, err = GOOD[name]
    s = workloads.Sample(dispatch.Result(status, out, err, wall_s=1.0), NO_EFFECTS, [],
                         True if W[name].interrupt else None, False)
    if "result" in change:
        change["result"] = dataclasses.replace(s.result, **change["result"])
    return dataclasses.replace(s, **change)


def samples(n=3, **cand_change):
    names = ("compile-ok", "interrupt-compile")
    return {"baseline": {k: [sample(k) for _ in range(n)] for k in names},
            "candidate": {k: [sample(k, **cand_change) for _ in range(n)] for k in names}}


class Scratch(unittest.TestCase):
    def setUp(self):
        if not scratch_in_lab():
            raise RuntimeError("test scratch must stay in the NEXT lab")
        self.tmp = tempfile.TemporaryDirectory(dir=os.environ["TMPDIR"])
        self.root = Path(os.path.realpath(self.tmp.name))

    def tearDown(self):
        self.tmp.cleanup()


class TableTest(unittest.TestCase):
    def test_families_statuses_and_commands(self):
        self.assertEqual(len(W), len(workloads.WORKLOADS))
        self.assertEqual({w.family for w in workloads.WORKLOADS},
                         {"compile-only", "lint", "invalid dependency", "interrupted operation"})
        want = {"compile-ok": 0, "compile-error": 30, "dep-missing-class": 30, "dep-corrupt-jar": 30,
                "dep-no-jars": 10, "lint-warn": 0, "lint-strict": 1, "lint-clean": 0, "lint-empty-root": 3,
                "interrupt-compile": 143}
        self.assertEqual({w.name: w.status for w in workloads.WORKLOADS}, want)
        self.assertEqual([w.name for w in workloads.WORKLOADS if w.interrupt], ["interrupt-compile"])
        for w in workloads.WORKLOADS:
            self.assertIn(w.tool, ("build-module", "n4lint"))
            if w.tool == "build-module":  # temporaries in the sample's scratch, never the default TMPDIR
                self.assertEqual(w.args[:3], ("--compile-only", "--scratch", "{work}/scratch"), w.name)
        self.assertEqual(workloads.argv(W["lint-strict"], "/b", "/w"),
                         ["/b/n4lint", "lint-null-context-write", "--strict", "/w/lint/warn"])

    def test_declared_tolerance_and_margin(self):
        self.assertEqual(workloads.UNCOMPARED, {})  # every field is compared, the interrupt's stderr included
        self.assertEqual(workloads.PRIOR_EXCLUSIONS[0]["uncompared"], {"interrupt-compile": ["stderr"]})
        self.assertEqual(W["interrupt-compile"].stderr_is, GOOD["interrupt-compile"][2])
        self.assertEqual(W["interrupt-compile"].stdout_is, GOOD["interrupt-compile"][1])
        self.assertEqual(W["compile-ok"].stderr_is, GOOD["interrupt-compile"][2])
        self.assertEqual((workloads.MARGIN_RATIO, workloads.MARGIN_ABS_S, workloads.MIN_SAMPLES,
                          workloads.LOAD_PER_CPU), (1.25, 0.25, 3, 0.5))
        self.assertEqual((workloads.SAMPLE_TIMEOUT, dispatch.TOOL_TIMEOUT), (120, 900))


class SourcesTest(Scratch):
    def test_fixture_sources(self):
        workloads.write_sources(self.root)
        rt = self.root / "mod/Foo/Foo-rt/src/com/x"
        self.assertEqual(sorted(p.name for p in rt.iterdir()), ["BBar.java", "BFoo.java"])
        self.assertIn("import synth.api.Api;", (rt / "BFoo.java").read_text())
        self.assertIn("missing()", (self.root / "bad/Foo/Foo-rt/src/com/x/BFoo.java").read_text())
        self.assertEqual(len(list((self.root / "many/Foo/Foo-rt/src/com/x").iterdir())), 400)
        self.assertEqual((self.root / "home-corrupt/modules/broken.jar").read_bytes(), b"not a zip\n")
        self.assertEqual(list((self.root / "home-empty/modules").iterdir()), [])
        self.assertEqual((self.root / "lint/warn/src/A.java").read_text(),
                         "class A { void f(){ c.set(p, v, null); } }\n")
        self.assertEqual(list((self.root / "lint/empty").iterdir()), [])
        self.assertEqual(list((self.root / "scratch").iterdir()), [])


class NormalizeTest(unittest.TestCase):
    def test_longest_path_first(self):
        repl = {"/r/side": "<side>", "/r/side/work/c-0": "<work>"}
        self.assertEqual(workloads.normalize(b"/r/side/work/c-0/x and /r/side/tmp", repl), b"<work>/x and <side>/tmp")


class ExpectTest(unittest.TestCase):
    def test_good_samples_pass(self):
        self.assertEqual(workloads.expect(W["compile-ok"], sample()), [])
        self.assertEqual(workloads.expect(W["interrupt-compile"], sample("interrupt-compile")), [])

    def test_each_failure_is_reported(self):
        cases = [
            (sample(result={"status": 30}), "status 30, expected 0"),
            (sample(result={"stdout": b""}), "stdout lacks '2 source file(s) compile'"),
            (sample(effects={**NO_EFFECTS, "changed": ["mod/x"]}), "effects on the inputs: "),
            (sample(scratch_left=["tmp.x"]), "scratch not empty: ['tmp.x']"),
            (sample(result={"timed_out": True}), "timed out"),
        ]
        for s, want in cases:
            self.assertTrue(any(f.startswith(want) for f in workloads.expect(W["compile-ok"], s)), (want, s))
        i = sample("interrupt-compile", signal_sent=False, result={"status": 0, "stdout": b"2 source file(s) compile"})
        got = workloads.expect(W["interrupt-compile"], i)
        for want in ("status 0, expected 143", "interrupt not delivered", "stdout holds 'source file(s) compile'"):
            self.assertIn(want, got)
        self.assertIn("process group still alive", workloads.expect(W["interrupt-compile"],
                                                                    sample("interrupt-compile", group_left=True)))
        raced = sample("interrupt-compile", result={"stderr": GOOD["interrupt-compile"][2] + b"build.sh: javac failed\n"})
        self.assertEqual(workloads.expect(W["interrupt-compile"], raced), ["stderr is not the expected text"])


class CompareTest(unittest.TestCase):
    def test_fields_effects_and_tolerance(self):
        a = sample()
        self.assertEqual(workloads.differ(W["compile-ok"], a, sample()), [])
        self.assertEqual(workloads.differ(W["compile-ok"], a, sample(result={"stderr": b"x"})), ["stderr"])
        self.assertEqual(workloads.differ(W["compile-ok"], a, sample(effects={**NO_EFFECTS, "added": ["f"]})),
                         ["effects"])
        self.assertEqual(workloads.differ(W["compile-ok"], a, sample(scratch_left=["t"])), ["effects"])
        self.assertEqual(workloads.differ(W["compile-ok"], a, sample(result={"timed_out": True})), ["timeout"])
        i = sample("interrupt-compile")
        self.assertEqual(workloads.differ(W["interrupt-compile"], i, sample("interrupt-compile", result={"stderr": b"y"})),
                         ["stderr"])
        self.assertEqual(workloads.differ(W["interrupt-compile"], i, sample("interrupt-compile", result={"status": 30})),
                         ["status"])
        self.assertEqual(workloads.differ(W["interrupt-compile"], i, sample("interrupt-compile", group_left=True)),
                         ["effects"])


class PerfTest(unittest.TestCase):
    def walls(self, xs):
        return [sample(result={"wall_s": x}) for x in xs]

    def test_margin(self):
        p = workloads.perf(self.walls([1.0, 2.0, 1.1]), self.walls([1.6, 1.0, 1.5]), loaded=False, failed=False)
        self.assertEqual((p["verdict"], p["baseline_median_s"], p["candidate_median_s"]), ("WITHIN_MARGIN", 1.1, 1.5))
        self.assertEqual(p["candidate_range_s"], [1.0, 1.6])
        self.assertEqual(p["paired_ratio"], {"rounds": 3, "median": 1.364, "min": 0.5, "max": 1.6,
                                             "slower_every_round": False})
        self.assertEqual(workloads.perf(self.walls([1.0] * 3), self.walls([1.51] * 3), False, False)["verdict"],
                         "OUTSIDE_MARGIN")

    def test_inconclusive(self):
        good = self.walls([1.0] * 3)
        for b, c, loaded, failed in ((good, good, True, False), (good, good, False, True),
                                     (good[:2], good[:2], False, False)):
            self.assertEqual(workloads.perf(b, c, loaded, failed)["verdict"], "INCONCLUSIVE")


class EvaluateTest(unittest.TestCase):
    def test_pass_and_controls(self):
        rows, controls = workloads.evaluate(samples(), loaded=False)
        self.assertEqual([r["verdict"] for r in rows], ["PASS", "PASS"])
        self.assertEqual([(c["field"], c["detected"]) for c in controls],
                         [("status", True), ("stdout", True), ("stderr", True), ("expected verdict", True)])
        self.assertEqual(workloads.verdict(rows, controls, {"x": True}), "PASS")
        self.assertEqual(workloads.verdict(rows, controls, {"x": False}), "FAIL")

    def test_mismatch_instability_and_inject(self):
        rows, _ = workloads.evaluate(samples(result={"stdout": b"other\n"}), loaded=False)
        self.assertEqual(rows[0]["verdict"], "FAIL")
        self.assertEqual(rows[0]["mismatches"], [[0, ["stdout"]], [1, ["stdout"]], [2, ["stdout"]]])
        s = samples()
        s["baseline"]["compile-ok"][2] = sample(result={"status": 1})
        rows, _ = workloads.evaluate(s, loaded=False)
        self.assertIn("baseline: repetition 2 differs from repetition 0: ['status']", rows[0]["stability"])
        self.assertEqual(rows[0]["verdict"], "FAIL")
        rows, controls = workloads.evaluate(samples(), loaded=False, inject="stderr")
        self.assertEqual(rows[0]["mismatches"], [[0, ["stderr"]]])
        self.assertEqual(rows[0]["performance"]["verdict"], "INCONCLUSIVE")  # no margin for a failed workload
        self.assertEqual(workloads.verdict(rows, controls, {}), "FAIL")

    def test_missing_side_sample_fails(self):
        s = samples()
        s["candidate"]["compile-ok"].pop()
        rows, _ = workloads.evaluate(s, loaded=False)
        self.assertIn("sample counts differ: baseline 3, candidate 2", rows[0]["stability"])


class InterruptTest(Scratch):
    """The runner signals only its own child's process group, after the sentinel, and waits for the group to empty."""

    def child(self, body):
        script = textwrap.dedent(body)
        return [sys.executable, "-I", "-c", script, str(self.root / "scratch")]

    def go(self, argv, timeout=20, marker=b""):
        (self.root / "scratch").mkdir()
        env = {"PATH": "/usr/bin:/bin"}
        return workloads.interrupt_run(argv, env, self.root, self.root / "scratch", self.root / "o", self.root / "e",
                                       timeout, marker)

    def test_signal_after_sentinel_reaches_the_group(self):
        argv = self.child("""
            import os, subprocess, sys, time
            g = subprocess.Popen([sys.executable, "-I", "-c", "import time; time.sleep(60)"])
            open(sys.argv[1] + "/grandchild", "w").write(str(g.pid))
            os.mkdir(sys.argv[1] + "/tmp.1"); open(sys.argv[1] + "/tmp.1/sources.list", "w").close()
            print("started", flush=True); time.sleep(60)
        """)
        t0 = time.monotonic()
        r, sent, left = self.go(argv)
        self.assertLess(time.monotonic() - t0, 15)
        self.assertEqual((r.status, r.timed_out, sent, left), (-signal.SIGTERM, False, True, False))
        self.assertEqual(r.stdout, b"started\n")
        self.assertEqual((self.root / "o").read_bytes(), b"started\n")
        grandchild = int((self.root / "scratch/grandchild").read_text())
        with self.assertRaises(ProcessLookupError):
            os.kill(grandchild, 0)

    def test_signal_waits_for_the_stderr_marker(self):
        argv = self.child("""
            import os, sys, time
            os.mkdir(sys.argv[1] + "/tmp.1"); open(sys.argv[1] + "/tmp.1/sources.list", "w").close()
            print("started", flush=True); time.sleep(0.5)
            print("JVM up", file=sys.stderr, flush=True); time.sleep(60)
        """)
        r, sent, left = self.go(argv, marker=b"JVM up")
        self.assertEqual((r.status, r.stderr, sent, left), (-signal.SIGTERM, b"JVM up\n", True, False))
        self.assertGreaterEqual(r.wall_s, 0.5)

    def test_error_in_ready_never_orphans_the_child(self):
        argv = self.child("""
            import os, sys, time
            open(sys.argv[1] + "/pid", "w").write(str(os.getpid())); time.sleep(5)
        """)
        pid_file = self.root / "scratch/pid"

        def broken(*_):
            if pid_file.exists() and pid_file.read_text():
                raise RuntimeError("scratch unreadable")
            return False
        with mock.patch.object(workloads, "ready", broken), self.assertRaises(RuntimeError):
            self.go(argv)
        with self.assertRaises(ProcessLookupError):  # killed while owned, then reaped
            os.kill(int(pid_file.read_text()), 0)

    def test_no_signal_when_the_child_ends_first(self):
        r, sent, left = self.go(self.child("print('done')"))
        self.assertEqual((r.status, r.stdout, sent, left), (0, b"done\n", False, False))

    def test_timeout_kills_the_group_and_is_kept(self):
        r, sent, left = self.go(self.child("import time; time.sleep(60)"), timeout=1)
        self.assertEqual((r.timed_out, sent, left), (True, False, False))
        self.assertEqual(r.status, -signal.SIGKILL)


class FakeChild:
    """A Popen stand-in for one already-exited child: wait() and poll() reap it, as the kernel's waitpid does."""
    pid, returncode = 4242, 143

    def __init__(self, log):
        self.log = log

    def poll(self):
        self.log.append("reaped")
        return self.returncode

    wait = poll


class OwnershipTest(Scratch):
    """Deterministic: no real process. After the leader is reaped its PGID may be recycled, so no signal (not even a
    probe) may name it; a member left in the group is killed only while the leader is unreaped, and reported."""

    def run_fake(self, members):
        (self.root / "scratch").mkdir()
        log = []
        with mock.patch.object(workloads.subprocess, "Popen", lambda *a, **k: FakeChild(log)), \
                mock.patch.object(workloads.os, "waitid", lambda *a: object(), create=True), \
                mock.patch.object(workloads, "group_members", lambda pgid: members, create=True), \
                mock.patch.object(workloads, "ready", lambda *a: False), \
                mock.patch.object(workloads, "GROUP_WAIT", 0.05), \
                mock.patch.object(workloads.os, "killpg", lambda pgid, sig: log.append(("killpg", pgid, sig))):
            r = workloads.interrupt_run(["x"], {}, self.root, self.root / "scratch", self.root / "o", self.root / "e", 5)
        return r, log

    def test_group_left_is_killed_before_reaping_and_reported(self):
        (r, sent, left), log = self.run_fake([999])
        self.assertEqual((r.status, sent, left), (143, False, True))
        self.assertEqual(log, [("killpg", 4242, signal.SIGKILL), "reaped"])

    def test_empty_group_gets_no_signal(self):
        (r, sent, left), log = self.run_fake([])
        self.assertEqual((sent, left, log), (False, False, ["reaped"]))


class RunDirTest(Scratch):
    def test_private_run_dir(self):
        lab = self.root / "lab"
        run = workloads.make_run_dir(lab)
        self.assertTrue(run.name.startswith("workloads-"))
        self.assertEqual(run.parent, lab)
        self.assertEqual(run.stat().st_mode & 0o777, 0o700)

    def test_symlinked_lab_refused(self):
        (self.root / "real").mkdir()
        (self.root / "lab").symlink_to(self.root / "real")
        with self.assertRaises(dispatch.Blocked):
            workloads.make_run_dir(self.root / "lab")
        self.assertEqual(list((self.root / "real").iterdir()), [])


def scratch_in_lab():
    """TMPDIR names an existing directory inside n4-platform/.lab/workloads-*."""
    lab = os.path.join(os.path.dirname(os.path.realpath(__file__)), ".lab")
    tmp = os.path.realpath(os.environ.get("TMPDIR", "") or "/nonexistent")
    rel = os.path.relpath(tmp, lab)
    return os.path.isdir(tmp) and not rel.startswith("..") and rel.split(os.sep)[0].startswith("workloads-")


if __name__ == "__main__":
    if not scratch_in_lab():
        print("test_workloads: TMPDIR must be inside n4-platform/.lab/workloads-*: run it as docs/WORKLOADS.md shows",
              file=sys.stderr)
        sys.exit(2)
    unittest.main()
