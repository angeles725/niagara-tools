#!/usr/bin/env python3
"""Tests for pure_timing.py: the #1748 stage timing of run-pure-test --all, pinned Stable vs NEXT.

Run it in the clean environment of docs/PURE-TIMING.md. Every write goes to one fresh
n4-platform/.lab/java-fixture-timing-* directory, kept as evidence. Needs the real Go, Java 8 and the two public jars.
"""
import os
import re
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402
import java_fixture as jf  # noqa: E402
import pure_timing as pt  # noqa: E402

LAB = Path(__file__).resolve().parent / ".lab"
REPO = LAB.parent.parent
STDOUT_OK = re.compile(r"JUnit version 4\.13\.2\n\.{14}\nTime: [0-9.,]+\n\nOK \(14 tests\)\n\n")
PROBE = """import java.lang.management.ManagementFactory;
import com.sun.management.HotSpotDiagnosticMXBean;
public class Probe { public static void main(String[] a) {
  String perf = ManagementFactory.getPlatformMXBean(HotSpotDiagnosticMXBean.class).getVMOption("UsePerfData").getValue();
  System.out.println(System.getProperty("java.io.tmpdir") + "|" + System.getProperty("user.home") + "|" + perf);
} }
"""
S = 10 ** 9
# The known fixture inputs: what each compile writes under its -d directory (java_fixture `pass`).
TEST_CLASSES = ["./com/example/synth/DeadbandCore.class", "./com/example/synth/DeadbandCoreLimitsTest.class",
                "./com/example/synth/DeadbandCoreStateTest.class"]
ADAPTER_CLASSES = ["./com/example/synth/DeadbandCore.class"]


def status_porcelain():
    return dispatch.git(REPO, "status", "--porcelain")


def setUpModule():
    global RUN, SIDES, REC, SINGLE, REC_SINGLE, JARS, GIT_STATUS
    GIT_STATUS, JARS = status_porcelain(), jf.source_hashes(jf.default_gradle_files())
    dispatch.preflight(REPO)
    RUN = Path(tempfile.mkdtemp(prefix=pt.PREFIX, dir=LAB))
    go = dispatch.select_real_go(os.environ.get("PATH", ""))
    # The strict historical oracle: by default the runner's own pinned Stable on both sides; a historical NEXT is pinned
    # at run time with PURE_TIMING_CANDIDATE, never in the tests.
    ref = os.environ.get("PURE_TIMING_CANDIDATE", dispatch.BASELINE)
    cand = dispatch.git(REPO, "rev-parse", "--verify", f"{ref}^{{commit}}").decode().strip()
    SIDES = pt.build_sides(REPO, RUN, go, cand)
    REC = pt.measure(RUN, SIDES, rounds=2, timeout=120)
    # The optimized NEXT: HEAD end to end under --single-probe, in its own subdirectory.
    head = dispatch.git(REPO, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
    SINGLE = pt.build_sides(REPO, RUN / "single", go, head)
    REC_SINGLE = pt.measure(RUN / "single", SINGLE, rounds=2, timeout=120, single=True)
    print(f"pure-timing run dir: {RUN.relative_to(REPO)} (single-probe: single/)", file=sys.stderr)


def kid(tool, a, b, rc=0, rss=1000):
    return {"tool": tool, "start_ns": a, "end_ns": b, "rc": rc, "rss_kb": rss}


class Units(unittest.TestCase):
    def test_normalize_replaces_only_the_junit_elapsed_line(self):
        out = b"JUnit version 4.13.2\n..\nTime: 0,012\n\nOK (2 tests)\n\n"
        self.assertEqual(b"JUnit version 4.13.2\n..\nTime: <elapsed>\n\nOK (2 tests)\n\n", pt.normalize(out))
        self.assertEqual(b"x Time: 1.5\nTime: 1.5s\n", pt.normalize(b"x Time: 1.5\nTime: 1.5s\n"))
        self.assertEqual(1234.5, pt.junit_time(b"Time: 1,234.5\n"))
        self.assertIsNone(pt.junit_time(b"no time\n"))

    def test_parse_log_pairs_start_rss_and_end_and_keeps_an_unfinished_child(self):
        log = ("S javac 100\nR javac 5000\nE javac 300 0\nS java 400\nCommand exited with non-zero status 1\n"
               "R java 7000\nE java 900 1\nS javac 950\n")
        self.assertEqual([kid("javac", 100, 300, 0, 5000), kid("java", 400, 900, 1, 7000),
                          {"tool": "javac", "start_ns": 950, "end_ns": None, "rc": None, "rss_kb": None}],
                         pt.parse_log(log))

    def test_plan_alternates_side_and_home_order_and_marks_each_cell_first_sample_cold(self):
        p = pt.plan(4)
        self.assertEqual(16, len(p))
        firsts = [(side, home) for _, side, home, _ in p[::4]]
        self.assertEqual([("baseline", False), ("candidate", False), ("baseline", True), ("candidate", True)], firsts)
        self.assertEqual([(0, "baseline", False, True), (0, "candidate", False, True), (0, "baseline", True, True),
                          (0, "candidate", True, True)], p[:4])
        self.assertFalse(any(cold for r, _, _, cold in p if r > 0))

    def test_stages_partition_the_wall_interval_and_name_each_child(self):
        kids = [kid("javac-version", 2 * S, 3 * S), kid("javac", 3 * S, 5 * S), kid("javac-version", 6 * S, 7 * S),
                kid("javac", 7 * S, 8 * S), kid("java", 9 * S, 12 * S)]
        st = pt.stages(1 * S, 13 * S, kids)
        self.assertEqual(["go_pre_child", "javac_probe_tests", "go_between_children", "javac_tests",
                          "go_between_children", "javac_probe_adapters", "go_between_children", "javac_adapters",
                          "go_between_children", "java_junit", "go_post_child"], [s["stage"] for s in st])
        self.assertEqual([1, 1, 0, 2, 1, 1, 0, 1, 1, 3, 1], [s["s"] for s in st])
        self.assertEqual(set(pt.STAGES) - {"go_no_child"}, {s["stage"] for s in st})  # each one is defined
        self.assertEqual((2, None), (pt.stage_total({"stages": st}, "go_between_children"),
                                     pt.stage_total({"stages": st}, "go_no_child")))

    def test_a_timed_out_run_keeps_its_open_child_or_says_no_child_started(self):
        st = pt.stages(0, 10 * S, [kid("javac", 1 * S, 3 * S), {"tool": "java", "start_ns": 4 * S, "end_ns": None}],
                       timed_out=True)
        self.assertEqual(("java_junit", 6.0, True), (st[-1]["stage"], st[-1]["s"], st[-1]["open_at_end"]))
        self.assertFalse(any(x["open_at_end"] for x in st[:-1]))
        self.assertEqual([{"stage": "go_no_child", "s": 2.0, "open_at_end": True}],
                         pt.stages(0, 2 * S, [], timed_out=True))
        self.assertEqual([{"stage": "go_no_child", "s": 2.0, "open_at_end": False}], pt.stages(0, 2 * S, []))

    def test_margin_is_one_sided_and_inconclusive_without_clean_quiet_samples(self):
        ok = [1.0, 1.0, 1.0]
        self.assertEqual("WITHIN_MARGIN", pt.margin(ok, [1.5, 1.5, 1.5], True, True)[0])
        self.assertEqual("OUTSIDE_MARGIN", pt.margin(ok, [1.6, 1.6, 1.6], True, True)[0])
        self.assertEqual("WITHIN_MARGIN", pt.margin(ok, [0.1, 0.1, 0.1], True, True)[0])
        for args, why in (((ok, [1.0, 1.0], True, True), "fewer than 3"), ((ok, ok, False, True), "failed or timed out"),
                          ((ok, ok, True, False), "load average")):
            verdict, reason = pt.margin(*args)
            self.assertEqual("INCONCLUSIVE", verdict)
            self.assertIn(why, reason)

    def test_paired_ratios_show_a_slowdown_the_absolute_margin_hides(self):
        base, cand = [0.5, 0.5, 0.5, 0.5], [0.7, 0.7, 0.7, 0.7]
        self.assertEqual("WITHIN_MARGIN", pt.margin(base, cand, True, True)[0])  # the declared margin is unchanged
        self.assertEqual({"rounds": 4, "median": 1.4, "min": 1.4, "max": 1.4, "slower_every_round": True},
                         pt.dispatch.paired_ratio(base, cand, pt.MARGIN_FACTOR))
        mixed = pt.dispatch.paired_ratio([1.0, 2.0, 1.0], [2.0, 2.0, 1.5], pt.MARGIN_FACTOR)  # by round, not sorted
        self.assertEqual({"rounds": 3, "median": 1.5, "min": 1.0, "max": 2.0, "slower_every_round": False}, mixed)
        for b, c in (([], []), ([1.0], [1.0, 1.0]), ([None, 1.0], [1.0, 1.0]), ([0.0, 1.0], [1.0, 1.0])):
            self.assertIsNone(pt.dispatch.paired_ratio(b, c, pt.MARGIN_FACTOR))

    def test_compare_detects_any_changed_byte_except_the_junit_elapsed_value(self):
        a = {"status": 0, "stdout": b"Time: 0.5\nOK (1 test)\n", "stderr": b"e\n", "effects": {"changed": []},
             "tools": ["javac", "java"]}
        self.assertEqual([], pt.compare(a, {**a, "stdout": b"Time: 9.75\nOK (1 test)\n"}))
        self.assertEqual(["stdout"], pt.compare(a, {**a, "stdout": b"Time: 0.5\nOK (2 tests)\n"}))
        self.assertEqual(["status", "stderr", "effects", "tools"],
                         pt.compare(a, {**a, "status": 1, "stderr": b"", "effects": {"changed": ["x"]},
                                        "tools": ["java"]}))
        self.assertEqual(["timeout"], pt.compare(a, {**a, "timed_out": True}))

    def test_single_probe_expects_one_probe_only_in_a_candidate_home_cell(self):
        self.assertEqual(["javac-version", "javac", "javac", "java"], pt.expectation(True, True)["tools"])
        self.assertEqual(pt.expectation(False), pt.expectation(False, True))
        self.assertEqual(["javac-version", "javac", "javac-version", "javac", "java"], pt.expectation(True)["tools"])

    def test_parse_log_attaches_class_hashes_to_their_compile(self):
        log = "S javac 1\nR javac 9\nE javac 2 0\nC aa ./A.class\nC bb ./p/B.class\nS java 3\nR java 9\nE java 4 0\n"
        k = pt.parse_log(log)
        self.assertEqual({"./A.class": "aa", "./p/B.class": "bb"}, k[0]["classes"])
        self.assertNotIn("classes", k[1])

    def test_single_probe_compare_ignores_only_the_probe_count_and_needs_equal_class_hashes(self):
        a = {"status": 0, "stdout": b"Time: 0.5\n", "stderr": b"", "effects": {}, "classes": [{"./A.class": "aa"}],
             "tools": ["javac-version", "javac", "javac-version", "javac", "java"]}
        one = {**a, "tools": ["javac-version", "javac", "javac", "java"]}
        self.assertEqual([], pt.compare(a, one, True))
        self.assertEqual(["tools"], pt.compare(a, one))  # the default stays exact
        self.assertEqual(["classes"], pt.compare(a, {**one, "classes": [{"./A.class": "ab"}]}, True))
        self.assertEqual(["tools"], pt.compare(a, {**one, "tools": ["javac-version", "javac", "java"]}, True))
        for missing in ([None], [], None):  # a missing hash set never matches, even on both sides
            self.assertEqual(["classes"], pt.compare({**a, "classes": missing}, {**one, "classes": missing}, True))

    def test_a_stage_absent_from_a_sample_is_never_compared_as_zero(self):
        ok = [1.0, 1.0, 1.0]
        self.assertEqual("NOT_COMPARABLE", pt.margin(ok, [None, None, None], True, True)[0])
        self.assertEqual("NOT_COMPARABLE", pt.margin([None, 1.0, 1.0], ok, True, True)[0])
        self.assertEqual("INCONCLUSIVE", pt.margin(ok, [None, None, None], False, True)[0])  # the default order holds

    def test_trial_applies_the_l20_criteria_declared_before_any_trial(self):
        base, j8 = {True: [1.0] * 8, False: [1.0] * 8}, "javac 1.8.0_412"
        met = pt.trial(base, {True: [0.94] * 8, False: [1.07] * 8}, 9, True, True, j8)
        self.assertEqual(("TARGET_MET", 0.06, 0.07), (met["verdict"], met["home_gain"], met["nohome_change_s"]))
        self.assertEqual("TARGET_NOT_MET", pt.trial(base, {True: [0.96] * 8, False: [1.0] * 8}, 9, True, True, j8)["verdict"])
        self.assertEqual("TARGET_NOT_MET", pt.trial(base, {True: [0.5] * 8, False: [1.08] * 8}, 9, True, True, j8)["verdict"])
        good = {True: [0.5] * 8, False: [1.0] * 8}
        for args, why in (((8, True, True, j8), "fewer than 9 rounds"), ((9, False, True, j8), "functional"),
                          ((9, True, False, j8), "concurrent"), ((9, True, True, "javac 11.0.2"), "not Java 8")):
            t = pt.trial(base, good, *args)
            self.assertEqual("INCONCLUSIVE", t["verdict"])
            self.assertTrue(any(why in r for r in t["reasons"]), t)


class Measured(unittest.TestCase):
    """One measure(rounds=2) on both exported sides; the assertions read its record."""

    def test_the_timing_wrapper_keeps_the_fixture_jvm_isolation_and_logs_each_child(self):
        f = jf.prepare(Path(tempfile.mkdtemp(prefix="probe-", dir=RUN)) / "fx", "pass")
        log = f.root / "t.log"
        tbin = pt.timing_bin(f.root / "tbin", f.jvm_bin, log)
        probe = f.root / "probe"
        jf.write(probe / "Probe.java", PROBE)
        env = {"PATH": f"{tbin}:/usr/bin:/bin", "HOME": str(f.user_home)}
        c = dispatch.run(["javac", "-d", probe, probe / "Probe.java"], env, probe, 300)
        r = dispatch.run(["java", "-cp", probe, "Probe"], env, probe, 300)
        self.assertEqual((0, b"", b""), (c.status, c.stdout, c.stderr))
        self.assertEqual((0, f"{f.root}/jvm/tmp|{f.user_home}|false\n".encode(), b""), (r.status, r.stdout, r.stderr))
        v = dispatch.run(["javac", "-version"], env, probe, 300)
        self.assertEqual((0, b""), (v.status, v.stdout))
        self.assertRegex(v.stderr, rb"^javac 1\.8\.0_\d+\n$")  # the banner passes through the wrapper unchanged
        kids = pt.parse_log(log.read_text())
        self.assertEqual(["javac", "java", "javac-version"], [k["tool"] for k in kids])
        self.assertEqual([0, 0, 0], [k["rc"] for k in kids])
        self.assertTrue(all(k["end_ns"] > k["start_ns"] and k["rss_kb"] > 0 for k in kids))
        self.assertEqual(["javac", "javac", "java", "javac"], [c.split()[0] for c in pt.calls(f)])  # stub + three
        self.assertEqual([], os.listdir(f.root / "jvm" / "tmp"))

    def test_both_sides_are_built_alike_from_their_own_exports(self):
        for name in pt.SIDES:
            s = SIDES[name]
            self.assertEqual(0, s["build"]["status"])
            self.assertTrue(Path(s["binary"]).is_relative_to(RUN / name))
            self.assertRegex(s["binary_sha256"], r"^[0-9a-f]{64}$")
            self.assertIn("-trimpath", s["build_argv"])
        self.assertEqual(SIDES["baseline"]["build_argv"][1:], SIDES["candidate"]["build_argv"][1:])
        self.assertEqual(dispatch.BASELINE, SIDES["baseline"]["commit"])
        self.assertEqual(SIDES["baseline"]["go_tree"] == SIDES["candidate"]["go_tree"], REC["identical"]["go_tree"])
        self.assertRegex(REC["java_version"], r"^javac 1\.8\.0_\d+$")

    def test_every_sample_meets_the_exact_expectations_with_and_without_the_target_home(self):
        self.assertEqual(8, len(REC["samples"]))
        for s in REC["samples"]:
            self.assertEqual([], s["failures"], s)
            out = (RUN / s["evidence"] / "stdout").read_text()
            err = (RUN / s["evidence"] / "stderr").read_text()
            self.assertRegex(out, STDOUT_OK)
            self.assertEqual(pt.expectation(s["home"])["stderr"].decode(), err)
            probe_and_compile = ["javac-version", "javac"]
            self.assertEqual(probe_and_compile * (2 if s["home"] else 1) + ["java"], s["tools"])
            self.assertEqual({"added": [], "removed": [], "changed": ["jvm/calls.log"]}, s["effects"])
            self.assertEqual([], s["residue"])
            self.assertNotIn("classes", s)  # the default wrapper hashes nothing
        self.assertNotIn("trial", REC)

    def test_optimized_head_single_probe_meets_exact_counts_and_class_hashes_end_to_end(self):
        head = dispatch.git(REPO, "rev-parse", "HEAD^{commit}").decode().strip()
        self.assertEqual((dispatch.BASELINE, head), (SINGLE["baseline"]["commit"], SINGLE["candidate"]["commit"]))
        self.assertEqual("PASS", REC_SINGLE["verdict"], REC_SINGLE["checks"])
        self.assertTrue(all(REC_SINGLE["checks"].values()))
        self.assertEqual((8, 4), (len(REC_SINGLE["samples"]), len(REC_SINGLE["pairs"])))
        self.assertEqual([[]] * 4, [p["mismatches"] for p in REC_SINGLE["pairs"]])
        self.assertEqual({"stdout byte": ["stdout"], "junit elapsed only": [], "class hash": ["classes"]},
                         {c["control"]: c["mismatches"] for c in REC_SINGLE["negative_controls"]})
        self.assertTrue(all(c["detected"] for c in REC_SINGLE["negative_controls"]))
        tools = {("baseline", False): ["javac-version", "javac", "java"],
                 ("candidate", False): ["javac-version", "javac", "java"],
                 ("baseline", True): ["javac-version", "javac", "javac-version", "javac", "java"],
                 ("candidate", True): ["javac-version", "javac", "javac", "java"]}
        names, hashes = {False: [TEST_CLASSES], True: [TEST_CLASSES, ADAPTER_CLASSES]}, {False: [], True: []}
        for s in REC_SINGLE["samples"]:
            self.assertEqual([], s["failures"], s)
            self.assertEqual(tools[(s["side"], s["home"])], s["tools"])
            self.assertEqual(names[s["home"]], [sorted(c) for c in s["classes"]])
            self.assertTrue(all(re.fullmatch("[0-9a-f]{64}", v) for c in s["classes"] for v in c.values()))
            self.assertEqual(s["side"] == "baseline" and s["home"],
                             "javac_probe_adapters" in [x["stage"] for x in s["stages"]])
            self.assertAlmostEqual(s["interval_s"], sum(x["s"] for x in s["stages"]), delta=0.001)
            hashes[s["home"]].append(s["classes"])
        self.assertEqual({False: 4, True: 4}, {h: len(v) for h, v in hashes.items()})
        for v in hashes.values():  # both sides and both rounds compiled the same bytes
            self.assertTrue(all(c == v[0] for c in v), v)
        self.assertEqual(hashes[False][0][0], hashes[True][0][0])  # the test compile does not depend on the home
        t = REC_SINGLE["trial"]
        self.assertEqual("INCONCLUSIVE", t["verdict"])
        self.assertIn("fewer than 9 rounds", t["reasons"])
        self.assertFalse({"a functional difference or a failed sample", "not Java 8"} & set(t["reasons"]))

    def test_the_pinned_stable_held_to_one_probe_is_reported_exactly(self):
        f = jf.prepare(Path(tempfile.mkdtemp(prefix="single-", dir=RUN)) / "fx", "pass")
        s = SIDES["baseline"]  # always the runner's pinned Stable, which probes before each compile
        v = pt.run_sample(Path(s["binary"]), f, f.root.parent / "sample", True, Path(s["kit_java"]), 120,
                          one_probe=True, hashes=True)[0]
        self.assertEqual(pt.expectation(True)["tools"], v["tools"])
        self.assertEqual([f"tools: {v['tools']} != {pt.expectation(True, True)['tools']}"], v["failures"])
        self.assertEqual(next(x["classes"] for x in REC_SINGLE["samples"] if x["home"]), v["classes"])

    def test_paired_samples_match_and_the_negative_controls_are_detected(self):
        self.assertEqual(4, len(REC["pairs"]))
        self.assertTrue(all(p["mismatches"] == [] for p in REC["pairs"]), REC["pairs"])
        self.assertEqual({"stdout byte": ["stdout"], "junit elapsed only": []},
                         {c["control"]: c["mismatches"] for c in REC["negative_controls"]})
        self.assertTrue(all(c["detected"] for c in REC["negative_controls"]))

    def test_stages_sum_to_the_sample_interval_and_the_junit_time_bounds_the_rest_of_its_jvm(self):
        for s in REC["samples"]:
            self.assertAlmostEqual(s["interval_s"], sum(x["s"] for x in s["stages"]), delta=0.001)
            java = next(x["s"] for x in s["stages"] if x["stage"] == "java_junit")
            self.assertLessEqual(s["junit_reported_s"], java)
            self.assertAlmostEqual(java - s["junit_reported_s"], s["java_outside_junit_upper_s"], delta=0.001)
            self.assertTrue(all(k["rss_kb"] > 0 for k in s["children"]))
            self.assertGreater(s["cpu_s"], 0)

    def test_timing_is_advisory_and_inconclusive_with_fewer_than_three_warm_samples(self):
        self.assertEqual("PASS", REC["verdict"])
        self.assertTrue(REC["speed_claim"].startswith("none"))
        self.assertEqual({"WITHOUT_HOME", "WITH_HOME"}, set(REC["margin"]))
        for per_home in REC["margin"].values():
            self.assertEqual({"INCONCLUSIVE"}, {m["verdict"] for m in per_home.values()})
            self.assertEqual(1, per_home["wall_s"]["paired_ratio"]["rounds"])
        self.assertEqual({"cold": 1, "warm": 1}, {k: REC["cells"]["baseline/home"][k]["n"] for k in ("cold", "warm")})
        for key in ("discovery", "classpath", "shutdown"):
            self.assertIn(key, REC["unobservable"])

    def test_a_timeout_is_retained_as_a_failed_sample_with_its_open_stage(self):
        f = jf.prepare(Path(tempfile.mkdtemp(prefix="timeout-", dir=RUN)) / "fx", "pass")
        s = SIDES["candidate"]
        view, out, err = pt.run_sample(Path(s["binary"]), f, f.root.parent / "sample", True, Path(s["kit_java"]), 0.4)
        self.assertTrue(view["timed_out"])
        self.assertIn("timed out", view["failures"])
        self.assertTrue(view["stages"][-1]["open_at_end"])
        self.assertAlmostEqual(view["interval_s"], sum(x["s"] for x in view["stages"]), delta=0.001)
        self.assertTrue((f.root.parent / "sample" / "stdout").exists())

    def test_the_run_wrote_nothing_outside_its_lab_directory(self):
        self.assertEqual(GIT_STATUS, status_porcelain())
        self.assertEqual(JARS, jf.source_hashes(jf.default_gradle_files()))
        self.assertTrue(REC["checks"]["side exports unchanged"])
        self.assertTrue(REC["checks"]["fixture inputs identical across rounds"])

    def test_cli_rejects_a_round_count_below_one_with_exit_2(self):
        p = subprocess.run([sys.executable, "-I", "-B", pt.__file__, "--rounds", "0"], capture_output=True,
                           env=dict(os.environ))
        self.assertEqual((2, b""), (p.returncode, p.stdout))
        self.assertIn(b"--rounds: must be at least 1", p.stderr)

    def test_cli_documents_the_single_probe_mode(self):
        p = subprocess.run([sys.executable, "-I", "-B", pt.__file__, "--help"], capture_output=True,
                           env=dict(os.environ))
        self.assertEqual(0, p.returncode)
        self.assertIn(b"--single-probe", p.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
