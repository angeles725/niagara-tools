#!/usr/bin/env python3
"""P2 #1748 timing slice: run-pure-test --all on 2 classes / 14 tests, pinned Stable vs NEXT, with and without a target.

Each side's go/ and toolbelt/java/ are exported from Git into a fresh n4-platform/.lab/java-fixture-timing-* directory
and built alike (real Go, offline, -trimpath). Every round prepares one java_fixture `pass` fixture and runs both
binaries on it, with and without its synthetic NIAGARA_HOME, in alternating order. Lab-local wrappers around the
fixture's java/javac wrappers (whose Java 8 isolation flags stay in force) log each child's start, end and max RSS.
Usage, declared tolerance, stage definitions and limits: n4-platform/docs/PURE-TIMING.md.
Exits: 0 PASS · 1 FAIL (an expectation, a pair, a timeout or a build) · 2 usage · 3 BLOCKED. Timing never sets them.
"""
import argparse
import io
import json
import os
import re
import resource
import shlex
import statistics
import sys
import tarfile
import tempfile
import time
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402  (reused: preflight, git, real Go, runner, manifests, sanitizer)
import java_fixture as jf  # noqa: E402  (reused: the fixture and its Java 8 wrappers)

LAB = Path(__file__).resolve().parent / ".lab"
REPO = LAB.parent.parent
PREFIX = "java-fixture-timing-"
EXPORT_PATHS = ("go", "build-n4-module-kit/toolbelt/java")
KIT_JAVA = "build-n4-module-kit/toolbelt/java"
SIDES = ("baseline", "candidate")
HOMES = (False, True)
TIMEOUT_S = 120.0  # the bound #1748 reports
# Declared before the first run (docs/PURE-TIMING.md): one-sided margin, minimum warm samples, quiet-host limit.
MARGIN_FACTOR, MARGIN_ABS_S, MIN_WARM, LOAD_FRACTION = 1.25, 0.25, 3, 0.5
# --single-probe trial criteria, declared before any trial (L20): rounds, home gain, no-home regression, noise.
TRIAL_ROUNDS, TRIAL_GAIN, TRIAL_REGRESSION, TRIAL_NOISE_S = 9, 0.05, 0.05, 0.025
JAVA8 = re.compile(r"javac 1\.8\.0_\d+")
SUMMARY = "run-pure-test: 2 classes, 14 tests, 0 failures\n"
NOTICE = ("run-pure-test: NOTICE the Baja adapters under src/ were not compiled (NIAGARA_HOME is not set): a helper "
          "deleted by a refactor passes these tests and fails only at gradle — export NIAGARA_HOME=<mirror> to compile "
          "them here\n")
STDOUT_OK = re.compile(rb"JUnit version 4\.13\.2\n\.{14}\nTime: [0-9.,]+\n\nOK \(14 tests\)\n\n")
JUNIT_TIME = re.compile(rb"(?m)^Time: ([0-9.,]+)$")
# Every interval is an upper bound of the work named: no probe runs inside the Go process or a JVM.
STAGES = {
    "go_pre_child": "Popen, Go start, tool and jar checks (Gradle-cache search), test discovery, source path, "
                    "outer wrapper start",
    "javac_probe_tests": "`javac -version` before the test compile (compileFlags): a whole JVM start and exit",
    "javac_tests": "test compile: fixture wrapper, JVM start, test + pure-core compile, JVM exit",
    "go_between_children": "Go between two children (adapter directory, sibling jars), wrapper start/end",
    "javac_probe_adapters": "`javac -version` before the adapter compile (NIAGARA_HOME only)",
    "javac_adapters": "adapter compile (NIAGARA_HOME only): JVM start, compile against home/modules/* "
                      "(expanded inside javac), JVM exit",
    "java_junit": "java JUnitCore: JVM start, class loading, JUnit run, JVM exit",
    "go_post_child": "Go after the last child: summary line, scratch removal, exit, pipe drain",
    "go_no_child": "the whole run: no child started",
}
UNOBSERVABLE = {
    "discovery": "test-source walk and class naming run inside Go: part of go_pre_child, not split out",
    "classpath": "Gradle-cache jar search (go_pre_child) and javac's modules/* expansion (javac_adapters) are not "
                 "separable; javac reports no phase times without extra flags, and adding them would change stdout",
    "shutdown": "JVM exit is inside each child interval and Go cleanup is go_post_child; java_outside_junit_upper_s "
                "is JVM start + class loading + JVM exit together, an upper bound",
}


class Usage(Exception):
    pass


def normalize(stdout):
    """The one declared normalization: the value of JUnit's `Time:` line, the run's own elapsed time."""
    return JUNIT_TIME.sub(b"Time: <elapsed>", stdout)


def junit_time(stdout):
    m = JUNIT_TIME.search(stdout)
    return float(m.group(1).replace(b",", b"")) if m else None


def plan(rounds):
    """(round, side, home, cold): sides swap every round, home order every two; a cell's first sample is cold."""
    out, seen = [], set()
    for r in range(rounds):
        sides = SIDES if r % 2 == 0 else SIDES[::-1]
        homes = HOMES if (r // 2) % 2 == 0 else HOMES[::-1]
        for home in homes:
            for side in sides:
                out.append((r, side, home, (side, home) not in seen))
                seen.add((side, home))
    return out


def timing_bin(dest, jvm_bin, log, hashes=False):
    """Write dest/{java,javac}: log `S tool ns`, run the fixture wrapper under GNU time (`R tool maxrss_kib`), log
    `E tool ns status`; a lone `javac -version` is logged as javac-version. stdin, stdout, stderr and the status pass
    through unchanged. With hashes, javac then logs `C sha256 ./path` for every file under its -d directory, after
    its E line and before Go removes that directory."""
    dest.mkdir(mode=0o700, parents=True)
    q = shlex.quote(str(log))
    for tool in ("java", "javac"):
        probe = 'test "$#" = 1 && test "$1" = -version && t=javac-version\n' if tool == "javac" else ""
        digest = ('d=; p=; for a in "$@"; do test "$p" = -d && d=$a; p=$a; done\n'
                  f'test -n "$d" && test -d "$d" && (cd "$d" && find . -type f -exec sha256sum {{}} +) | '
                  f'LC_ALL=C sort -k2 | sed "s/^/C /" >> {q}\n') if hashes and tool == "javac" else ""
        (dest / tool).write_text(
            f'#!/bin/sh\nt={tool}\n{probe}printf "S %s %s\\n" "$t" "$(date +%s%N)" >> {q}\n'
            f'/usr/bin/time -a -o {q} -f "R $t %M" {shlex.quote(str(jvm_bin / tool))} "$@"\n'
            f'rc=$?\nprintf "E %s %s %s\\n" "$t" "$(date +%s%N)" "$rc" >> {q}\n{digest}exit "$rc"\n')
        (dest / tool).chmod(0o700)
    return dest


def parse_log(text):
    kids = []
    for f in (line.split() for line in text.splitlines()):
        if f[:1] == ["S"] and len(f) == 3:
            kids.append({"tool": f[1], "start_ns": int(f[2]), "end_ns": None, "rc": None, "rss_kb": None})
        elif f[:1] == ["R"] and len(f) == 3 and kids:
            kids[-1]["rss_kb"] = int(f[2])
        elif f[:1] == ["E"] and len(f) == 4 and kids:  # children are sequential: Go waits for each
            kids[-1]["end_ns"], kids[-1]["rc"] = int(f[2]), int(f[3])
        elif f[:1] == ["C"] and len(f) == 3 and kids:
            kids[-1].setdefault("classes", {})[f[2]] = f[1]
    return kids


def stages(t0, t1, kids, timed_out=False):
    """Partition [t0, t1] (ns) into Go intervals and child intervals; the last one is open when the run timed out."""
    out, cur, compiles = [], t0, 0

    def add(name, a, b, open_=False):
        out.append({"stage": name, "s": round((b - a) / 1e9, 4), "open_at_end": open_})

    if not kids:
        add("go_no_child", t0, t1, timed_out)
        return out
    for i, k in enumerate(kids):
        add("go_pre_child" if i == 0 else "go_between_children", cur, k["start_ns"])
        part = "tests" if compiles == 0 else "adapters"
        name = {"java": "java_junit", "javac-version": f"javac_probe_{part}"}.get(k["tool"], f"javac_{part}")
        compiles += k["tool"] == "javac"
        cur = k["end_ns"] if k["end_ns"] is not None else t1
        add(name, k["start_ns"], cur, k["end_ns"] is None)
    if kids[-1]["end_ns"] is not None:
        add("go_post_child", cur, t1, timed_out)
    return out


def expectation(home, one_probe=False):
    """one_probe (--single-probe, candidate side): a home run probes once before both real compiles."""
    tools = (["javac-version", "javac", "javac"] if one_probe else ["javac-version", "javac"] * 2) if home else \
        ["javac-version", "javac"]
    return {"status": 0, "stderr": (SUMMARY if home else NOTICE + SUMMARY).encode(), "tools": tools + ["java"],
            "effects": {"added": [], "removed": [], "changed": ["jvm/calls.log"]}}


def compare(a, b, single=False):
    """Fields of b that differ from a: exact, except the JUnit elapsed value; a timeout never matches. single
    (--single-probe): tools are compared without their probes (each sample's own count is checked against its
    expectation) and the class hashes must be present on both sides and equal."""
    def val(x, k):
        if k == "stdout":
            return normalize(x[k])
        return [t for t in x[k] if t != "javac-version"] if k == "tools" and single else x[k]

    def bad(x):
        return not x.get("classes") or None in x["classes"]
    diff = [k for k in ("status", "stdout", "stderr", "effects", "tools") if val(a, k) != val(b, k)]
    if single and (bad(a) or bad(b) or a["classes"] != b["classes"]):
        diff.append("classes")
    return diff + (["timeout"] if a.get("timed_out") or b.get("timed_out") else [])


def margin(base, cand, clean, quiet):
    """Advisory only: NEXT's median within 1.25 x Stable's + 0.25 s, given enough clean samples on a quiet host."""
    if min(len(base), len(cand)) < MIN_WARM:
        return "INCONCLUSIVE", f"fewer than {MIN_WARM} warm samples per side"
    if not clean:
        return "INCONCLUSIVE", "a sample failed or timed out"
    if not quiet:
        return "INCONCLUSIVE", f"load average above {LOAD_FRACTION} x CPUs (concurrent load)"
    if None in base + cand:  # a stage one side does not run is reported, never counted as 0 s
        return "NOT_COMPARABLE", "the stage is absent from a sample"
    mb, mc = statistics.median(base), statistics.median(cand)
    verdict = "WITHIN_MARGIN" if mc <= MARGIN_FACTOR * mb + MARGIN_ABS_S else "OUTSIDE_MARGIN"
    return verdict, f"median {mc:.4f} vs {mb:.4f} s"


def trial(base, cand, rounds, functional, quiet, java_version):
    """L20 criteria, declared before any trial; advisory. base/cand map home (bool) to warm wall_s lists."""
    why = [m for bad, m in ((rounds < TRIAL_ROUNDS, f"fewer than {TRIAL_ROUNDS} rounds"),
                            (not functional, "a functional difference or a failed sample"),
                            (not quiet, "concurrent load"), (not JAVA8.fullmatch(java_version or ""), "not Java 8"))
           if bad]
    if why or not all(base[h] and cand[h] for h in HOMES):
        return {"verdict": "INCONCLUSIVE", "reasons": why or ["no warm samples"]}
    (bh, ch), (bn, cn) = [(statistics.median(base[h]), statistics.median(cand[h])) for h in (True, False)]
    gain, kept = ch <= (1 - TRIAL_GAIN) * bh, cn <= (1 + TRIAL_REGRESSION) * bn + TRIAL_NOISE_S
    return {"verdict": "TARGET_MET" if gain and kept else "TARGET_NOT_MET", "home_gain": round(1 - ch / bh, 4),
            "nohome_change_s": round(cn - bn, 4), "home_target_met": gain, "nohome_within": kept}


def calls(f):
    log = f.root / "jvm" / "calls.log"
    return log.read_text().splitlines() if log.exists() else []


def residue(f):
    return sorted(str(p.relative_to(f.root)) for d in ("scratch", "jvm/tmp") for p in (f.root / d).iterdir())


def run_sample(binary, f, sample_dir, home, kit_java, timeout, one_probe=False, hashes=False):
    """One run-pure-test --all on fixture f. Returns (view, stdout, stderr); raw streams stay in sample_dir."""
    sample_dir.mkdir(mode=0o700, parents=True)
    log = sample_dir / "timing.log"
    tbin = timing_bin(sample_dir / "bin", f.jvm_bin, log, hashes)
    scratch = f.root / "scratch"
    scratch.mkdir(mode=0o700, exist_ok=True)
    # As test_java_fixture: the JDK is not on PATH, so every Java child goes through both wrappers.
    env = {"HOME": str(f.user_home), "TMPDIR": str(scratch), "PATH": f"{tbin}:/usr/bin:/bin", "JAVA_HOME": jf.JDK,
           "RUN_PURE_TEST_KIT_JAVA": str(kit_java), **({"NIAGARA_HOME": str(f.home)} if home else {})}
    before, prior = dispatch.manifest(f.root), len(calls(f))
    t0 = time.time_ns()
    r = dispatch.run([binary, "--all", f.module], env, f.root, timeout)
    t1 = time.time_ns()
    kids = parse_log(log.read_text()) if log.exists() else []
    (sample_dir / "stdout").write_bytes(r.stdout)
    (sample_dir / "stderr").write_bytes(r.stderr)
    st = stages(t0, t1, kids, r.timed_out)
    java = next((x["s"] for x in st if x["stage"] == "java_junit" and not x["open_at_end"]), None)
    jt = junit_time(r.stdout)
    view = {"home": home, "status": r.status, "timed_out": r.timed_out, "wall_s": r.wall_s, "cpu_s": r.cpu_s,
            "interval_s": round((t1 - t0) / 1e9, 4), "tools": [k["tool"] for k in kids],
            "children": [{"tool": k["tool"], "rc": k["rc"], "rss_kb": k["rss_kb"]} for k in kids],
            "stages": st, "junit_reported_s": jt,
            "java_outside_junit_upper_s": round(java - jt, 4) if java is not None and jt is not None else None,
            "stdout_sha256": dispatch.sha(r.stdout), "stdout_normalized_sha256": dispatch.sha(normalize(r.stdout)),
            "stderr_sha256": dispatch.sha(r.stderr), "effects": dispatch.effects(before, dispatch.manifest(f.root)),
            "wrapped_calls": len(calls(f)) - prior, "residue": residue(f), "evidence": str(sample_dir)}
    if hashes:
        view["classes"] = [k.get("classes") for k in kids if k["tool"] == "javac"]
    exp, fails = expectation(home, one_probe), []
    if r.timed_out:
        fails.append("timed out")
    for k in ("status", "tools", "effects"):
        if view[k] != exp[k]:
            fails.append(f"{k}: {view[k]} != {exp[k]}")
    if r.stderr != exp["stderr"]:
        fails.append("stderr differs from the expected summary")
    if not STDOUT_OK.fullmatch(r.stdout):
        fails.append("stdout is not JUnit OK (14 tests)")
    if view["residue"]:
        fails.append("scratch or jvm/tmp not empty")
    if view["wrapped_calls"] != len(kids) or any(k["end_ns"] is None or k["rss_kb"] is None for k in kids):
        fails.append("a Java child bypassed or did not finish the timing wrapper")
    if hashes and (not view["classes"] or None in view["classes"]):
        fails.append("a compile left no class hashes")
    view["failures"] = fails
    return view, r.stdout, r.stderr


def export(repo, commit, dest):
    """dispatch.export for EXPORT_PATHS: regular entries only, tar data filter, no link in the extracted tree."""
    data = dispatch.git(repo, "archive", "--format=tar", commit, "--", *EXPORT_PATHS)
    if not hasattr(tarfile, "data_filter"):
        raise dispatch.Blocked("this Python has no tar data filter for a safe extraction")
    with tarfile.open(fileobj=io.BytesIO(data)) as tar:
        for m in tar.getmembers():
            if not (m.isfile() or m.isdir()):
                raise dispatch.Blocked(f"{commit}: {m.name} is not a regular file or directory")
        tar.extractall(dest, filter="data")
    dispatch.check_tree(dest)
    return dispatch.sha(data)


def build_sides(repo, run_dir, go, candidate):
    """Export and build run-pure-test per side, each with a fresh offline GOCACHE/GOPATH and identical flags."""
    sides = {}
    for name, commit in zip(SIDES, (dispatch.BASELINE, candidate)):
        base = run_dir / name
        for d in ("src", "gocache", "gopath", "tmp", "bin"):
            (base / d).mkdir(mode=0o700, parents=True)
        facts = {"commit": commit, "archive_sha256": export(repo, commit, base / "src"),
                 "go_tree": dispatch.git(repo, "rev-parse", f"{commit}:go").decode().strip(),
                 "kit_java_tree": dispatch.git(repo, "rev-parse", f"{commit}:{KIT_JAVA}").decode().strip()}
        env = {"HOME": str(base / "tmp"), "TMPDIR": str(base / "tmp"), "GOCACHE": str(base / "gocache"),
               "GOPATH": str(base / "gopath"), "PATH": f"{os.path.dirname(go)}:/usr/bin:/bin", "GOTOOLCHAIN": "local",
               "GOPROXY": "off", "GOFLAGS": "-p=1", "GOMAXPROCS": "2", "GOENV": "off"}
        binary = base / "bin" / "run-pure-test"
        argv = [go, "build", "-trimpath", "-buildvcs=false", "-o", str(binary), "./cmd/run-pure-test"]
        b = dispatch.run(argv, env, base / "src" / "go", 900)
        (base / "build.stderr").write_bytes(b.stderr)
        facts.update(build=dispatch.side_view(b), build_argv=["<go>", *argv[1:5], "<bin>", argv[6]],
                     go_version=dispatch.run([go, "version"], env, base, 60).stdout.decode().strip(),
                     binary=str(binary), kit_java=str(base / "src" / KIT_JAVA),
                     binary_sha256=jf.sha_file(binary) if b.status == 0 else None,
                     src_manifest=dispatch.manifest(base / "src"))
        sides[name] = facts
    return sides


def stage_total(sample, name):
    """The seconds a sample spent in stage name (go_between_children occurs several times), None when absent."""
    v = [x["s"] for x in sample["stages"] if x["stage"] == name]
    return round(sum(v), 4) if v else None


def stat(values):
    v = [x for x in values if x is not None]
    return {"n": len(v), "median": statistics.median(v), "min": min(v), "max": max(v)} if v else {"n": 0}


def cells(samples):
    out = {}
    for side in SIDES:
        for home in HOMES:
            cell = {}
            for temp in ("cold", "warm"):
                ss = [s for s in samples if s["side"] == side and s["home"] == home and s["cold"] == (temp == "cold")]
                names = [n for n in STAGES if any(x["stage"] == n for s in ss for x in s["stages"])]
                cell[temp] = {"n": len(ss), "failed": sum(bool(s["failures"]) for s in ss),
                              "wall_s": stat([s["wall_s"] for s in ss]), "cpu_s": stat([s["cpu_s"] for s in ss]),
                              "junit_reported_s": stat([s["junit_reported_s"] for s in ss]),
                              "stages": {n: stat([stage_total(s, n) for s in ss]) for n in names},
                              "max_rss_kb": stat([max((k["rss_kb"] or 0 for k in s["children"]), default=None)
                                                  for s in ss])}
            out[f"{side}/{'home' if home else 'nohome'}"] = cell
    return out


def measure(run_dir, sides, rounds, timeout, single=False):
    """Run the plan; return the comparison part of the record (samples, pairs, controls, cells, margin, checks)."""
    load0, samples, raw, fixtures = os.getloadavg()[0], [], {}, {}
    for i, (rnd, side, home, cold) in enumerate(plan(rounds)):
        if rnd not in fixtures:
            (run_dir / "rounds" / f"r{rnd}").mkdir(mode=0o700, parents=True)
            fixtures[rnd] = jf.prepare(run_dir / "rounds" / f"r{rnd}" / "fixture", "pass")
            if rnd == 0:  # through the fixture wrapper, before any sample's manifest: the banner compileFlags reads
                f = fixtures[0]
                v = dispatch.run([f.jvm_bin / "javac", "-version"], {"PATH": "/usr/bin:/bin", "HOME": str(f.user_home)},
                                 f.root, 300)
                java_version = (v.stdout + v.stderr).decode(errors="replace").strip()
        d = run_dir / "rounds" / f"r{rnd}" / f"{i:02d}-{side}-{'home' if home else 'nohome'}"
        s = sides[side]
        view, out, err = run_sample(Path(s["binary"]), fixtures[rnd], d, home, Path(s["kit_java"]), timeout,
                                    one_probe=single and side == "candidate", hashes=single)
        view.update(round=rnd, order=i, side=side, cold=cold, evidence=str(d.relative_to(run_dir)))
        samples.append(view)
        raw[(rnd, side, home)] = {**view, "stdout": out, "stderr": err}
    load1, cpus = os.getloadavg()[0], os.cpu_count() or 1
    pairs = [{"round": r, "home": h, "mismatches": compare(raw[(r, "baseline", h)], raw[(r, "candidate", h)], single)}
             for r in range(rounds) for h in HOMES]
    first = raw[(0, "baseline", False)]
    perturbed = {"stdout byte": {**first, "stdout": first["stdout"].replace(b"OK (14", b"OK (15")},
                 "junit elapsed only": {**first, "stdout": JUNIT_TIME.sub(b"Time: 99.999", first["stdout"])}}
    want = {"stdout byte": ["stdout"], "junit elapsed only": [], "class hash": ["classes"]}
    if single:
        perturbed["class hash"] = {**first, "classes": [{"./X.class": "0" * 64}]}
    controls = []
    for name, cand in perturbed.items():
        got = compare(first, cand, single)
        controls.append({"control": name, "mismatches": got, "detected": got == want[name]})
    clean = not any(s["failures"] for s in samples)
    quiet = max(load0, load1) <= LOAD_FRACTION * cpus
    mrg = {}
    for home in HOMES:
        per = {}
        warm = {side: [s for s in samples if s["side"] == side and s["home"] == home and not s["cold"]]
                for side in SIDES}
        names = ["wall_s"] + [n for n in STAGES if any(x["stage"] == n for x in warm["baseline"][0]["stages"])] \
            if warm["baseline"] else ["wall_s"]
        for n in names:
            vals = {side: [s["wall_s"] if n == "wall_s" else stage_total(s, n) for s in warm[side]]
                    for side in SIDES}
            v, why = margin(vals["baseline"], vals["candidate"], clean, quiet)
            per[n] = {"verdict": v, "reason": why}
        mrg["WITH_HOME" if home else "WITHOUT_HOME"] = per
    inputs = [f.inputs for f in fixtures.values()]
    checks = {"both sides built": all(s["build"]["status"] == 0 for s in sides.values()),
              "every sample met its exact expectations": clean,
              "every pair matched": all(not p["mismatches"] for p in pairs),
              "negative controls behaved": all(c["detected"] for c in controls),
              "fixture inputs identical across rounds": all(x == inputs[0] for x in inputs),
              "side exports unchanged": all(dispatch.manifest(run_dir / n / "src") == sides[n]["src_manifest"]
                                            for n in SIDES)}
    same_go = sides["baseline"]["go_tree"] == sides["candidate"]["go_tree"]
    extra = {} if not single else {
        "trial": trial(*[{h: [s["wall_s"] for s in samples if s["side"] == side and s["home"] == h and not s["cold"]]
                          for h in HOMES} for side in SIDES], rounds, all(checks.values()), quiet, java_version),
        "trial_declared": f"L20: TARGET_MET when NEXT's warm home median <= {1 - TRIAL_GAIN:.2f} x Stable's and its "
                          f"no-home median <= {1 + TRIAL_REGRESSION:.2f} x Stable's + {TRIAL_NOISE_S} s; INCONCLUSIVE "
                          f"with < {TRIAL_ROUNDS} rounds, a failed check, concurrent load or no Java 8"}
    return {**extra,
        "verdict": "PASS" if all(checks.values()) else "FAIL", "checks": checks, "samples": samples, "pairs": pairs,
        "negative_controls": controls, "cells": cells(samples), "margin": mrg, "fixture_inputs": inputs[0],
        "java_version": java_version, "target_distribution": "synthetic home: one jar (java_fixture), no Niagara",
        "identical": {"go_tree": same_go, "kit_java_tree": sides["baseline"]["kit_java_tree"]
                      == sides["candidate"]["kit_java_tree"],
                      "binary": sides["baseline"]["binary_sha256"] == sides["candidate"]["binary_sha256"]},
        "load": {"loadavg_1m_start": load0, "loadavg_1m_end": load1, "cpus": cpus, "quiet": quiet},
        "speed_claim": "none: advisory samples from a development host" + (
            "; go/ is the same tree on both sides, so any difference is run-to-run noise" if same_go else ""),
        "declared": {"functional_tolerance": "none, except the value of JUnit's Time: line",
                     "margin": f"WITHIN_MARGIN when NEXT median <= {MARGIN_FACTOR} x Stable median + {MARGIN_ABS_S} s",
                     "inconclusive": f"< {MIN_WARM} warm samples per side, any failed/timed-out sample, or 1-min load "
                                     f"> {LOAD_FRACTION} x CPUs", "timeout_s": timeout, "rounds": rounds,
                     "cold": "first sample of each side/home cell (round 0); the OS page cache is not dropped",
                     "warm": "every later round", "order": "sides swap every round, home order every two rounds"},
        "stage_definitions": STAGES, "unobservable": UNOBSERVABLE,
        "resources": {"cpu": "cpu_s: user+sys of reaped descendants (Go and JVMs); a lower bound after a timeout",
                      "rss": "children[].rss_kb: per-JVM max RSS (GNU time, KiB); the Go parent's and the "
                             "process-tree peak are not observed",
                      "max_child_rss_kb_all_runs": resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss,
                      "disk": "scratch peak not observed; residue after each sample is checked; lab_bytes at the end"},
    }


def make_run_dir():
    if LAB.is_symlink() or os.path.realpath(LAB) != str(LAB):
        raise dispatch.Blocked(f"lab {LAB} is a symlink or crosses one")
    LAB.mkdir(mode=0o700, exist_ok=True)
    return Path(tempfile.mkdtemp(prefix=PREFIX, dir=LAB))


def rounds_arg(text):
    n = int(text)
    if n < 1:
        raise argparse.ArgumentTypeError("must be at least 1")
    return n


def main(argv=None):
    ap = argparse.ArgumentParser(prog="pure_timing.py", description="#1748 stage timing: Stable (pinned) vs NEXT.")
    ap.add_argument("--candidate", default="HEAD", help="NEXT revision to export (default HEAD)")
    ap.add_argument("--rounds", type=rounds_arg, default=5, help="rounds of 4 samples; round 0 is cold (default 5)")
    ap.add_argument("--timeout", type=float, default=TIMEOUT_S, help=f"per-sample timeout in s (default {TIMEOUT_S})")
    ap.add_argument("--single-probe", action="store_true",
                    help="NEXT home runs must probe javac once; hash classes on both sides; apply the L20 trial")
    args = ap.parse_args(argv)
    os.umask(0o077)
    run_dir, record = None, {"scenario": "P2 #1748: run-pure-test --all, 2 classes / 14 tests, +/- NIAGARA_HOME",
                             "verdict": "BLOCKED"}
    try:
        record["preflight"] = dispatch.preflight(REPO)
        dispatch.git(REPO, "check-ignore", "-q", f"n4-platform/.lab/{PREFIX}probe")
        go = dispatch.select_real_go(os.environ.get("PATH", ""))
        cand = dispatch.git(REPO, "rev-parse", "--verify", f"{args.candidate}^{{commit}}").decode().strip()
        run_dir = make_run_dir()
        sides = build_sides(REPO, run_dir, go, cand)
        if all(s["build"]["status"] == 0 for s in sides.values()):
            record.update(measure(run_dir, sides, args.rounds, args.timeout, args.single_probe))
        else:
            record.update(verdict="FAIL", checks={"both sides built": False})
        record["sides"] = {n: {k: v for k, v in s.items() if k != "src_manifest"} for n, s in sides.items()}
        record["invocation"] = {"runner": ["python3", "-I", "-B", "n4-platform/pure_timing.py", *sys.argv[1:]],
                                "sample": ["<bin>", "--all", "<fixture>/module/Synth-rt"],
                                "env": ["HOME", "TMPDIR", "PATH", "JAVA_HOME", "RUN_PURE_TEST_KIT_JAVA",
                                        "NIAGARA_HOME (home cells)"]}
        record.setdefault("resources", {})["lab_bytes"] = dispatch.du(run_dir)
        repl = {str(run_dir): "<run>", str(REPO): "<repo>", os.path.dirname(go): "<go>"}
        (run_dir / "record.json").write_text(json.dumps(dispatch.sanitize(record, repl), indent=2) + "\n")
    except (*dispatch.INFRA_ERRORS, jf.FixtureError) as e:
        repl = {str(REPO): "<repo>", **({str(run_dir): "<run>"} if run_dir else {})}
        print("pure_timing: BLOCKED: " + dispatch.sanitize(f"{type(e).__name__}: {e}", repl), file=sys.stderr)
        return dispatch.EXIT_BLOCKED
    for name, ok in record.get("checks", {}).items():
        print(f"{'PASS' if ok else 'FAIL'}  {name}")
    for home, per in record.get("margin", {}).items():
        print(f"timing {home}: " + ", ".join(f"{n} {m['verdict']}" for n, m in per.items()))
    if "trial" in record:
        print(f"trial (L20): {record['trial']['verdict']}")
    print(f"speed claim: {record.get('speed_claim', 'none')}")
    print(f"{record['verdict']}  record {run_dir.relative_to(REPO)}/record.json")
    return dispatch.EXIT_PASS if record["verdict"] == "PASS" else dispatch.EXIT_FAIL


if __name__ == "__main__":
    sys.exit(main())
