#!/usr/bin/env python3
"""P2 matched workloads: compile-only, lint, invalid dependency and interrupted operation, on the pinned Stable commit
and a NEXT revision, each checked against the other side and against an expected verdict.

Reuses dispatch.py (preflight, Git export, real Go, clean environment, runner, manifests, comparator) and the public
Go commands build-module (--compile-only) and n4lint, built from each side's own export. Inputs are synthetic; the
jars are built with the real Java 8. Usage, declared tolerance and margin, record and limits: docs/WORKLOADS.md.
Exits: 0 PASS · 1 FAIL · 2 usage · 3 BLOCKED (prerequisite, isolation or infrastructure error).
"""
import argparse
import dataclasses
import json
import os
import resource
import shutil
import signal
import statistics
import subprocess
import sys
import tempfile
import time
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402
from dispatch import JDK, Blocked  # noqa: E402

# Declared before the first run (docs/WORKLOADS.md): zero functional tolerance except the fields named here, and an
# informational performance margin that never changes the verdict.
UNCOMPARED = {}  # every field of every workload is compared byte for byte
# Superseded declarations, kept so earlier records are read with the tolerance they ran under.
PRIOR_EXCLUSIONS = ({"uncompared": {"interrupt-compile": ["stderr"]}, "superseded": "interrupt stderr compared exactly",
                     "records": ["workloads-3a63jdl4", "workloads-25qg48p3", "workloads-q7bn7wdv", "workloads-j0a3u2ki",
                                 "workloads-uw5kfqaa"]},)
MARGIN_RATIO, MARGIN_ABS_S, MIN_SAMPLES, LOAD_PER_CPU = 1.25, 0.25, 3, 0.5
SAMPLE_TIMEOUT, GROUP_WAIT, POLL = 120, 10.0, 0.01
TOOLS = ("build-module", "n4lint")
MANY = 400
SIDE_DIRS = dispatch.LAB_DIRS + ("bin", "work")


@dataclasses.dataclass(frozen=True)
class Workload:
    name: str
    family: str
    tool: str
    args: tuple
    status: int
    stdout_is: bytes = None
    stderr_is: bytes = None
    stdout_has: tuple = ()
    stdout_lacks: tuple = ()
    stderr_has: tuple = ()
    interrupt: bool = False


@dataclasses.dataclass(frozen=True)
class Sample:
    result: dispatch.Result  # streams normalized: <work>, <side>
    effects: dict
    scratch_left: list
    signal_sent: object  # None when the workload is not interrupted
    group_left: bool


COMPILE = ("--compile-only", "--scratch", "{work}/scratch")
NCW = "lint-null-context-write"
OK_LINE = "source file(s) compile"
JAVAC_FAILED = "javac failed (exit 1)"
# The first stderr line of the compiling javac's JVM (the -version probe before it is captured, not printed): once it
# is on stderr, the compile itself is running.
JVM_STARTED = b"Picked up JAVA_TOOL_OPTIONS:"
JVM_LINE = JVM_STARTED + b" -Djava.io.tmpdir=<side>/tmp -Duser.home=<side>/home -XX:-UsePerfData\n"
COMPILING = b"==> compile-only: %d source file(s) of rt against <work>/home/modules/*.jar and <work>/home/bin/ext/*.jar " \
    b"(no gradle, no signing, no jar written)\n"
ROW = b"WARN  lint-null-context-write  <work>/lint/warn/src/A.java:1  null-Context write: class A { void f(){ c.set(p, v, null); } }\n"
WORKLOADS = (
    Workload("compile-ok", "compile-only", "build-module", COMPILE + ("{work}/mod", "Foo", "{work}/home"), 0,
             stdout_is=COMPILING % 2 + b"==> compile-only: 2 source file(s) compile\n", stderr_is=JVM_LINE,
             stdout_has=("2 source file(s) of rt against", "2 source file(s) compile")),
    Workload("compile-error", "compile-only", "build-module", COMPILE + ("{work}/bad", "Foo", "{work}/home"), 30,
             stdout_lacks=(OK_LINE,), stderr_has=("error: cannot find symbol", JAVAC_FAILED, "gradle was not run")),
    Workload("dep-missing-class", "invalid dependency", "build-module",
             COMPILE + ("{work}/mod", "Foo", "{work}/home-other"), 30, stdout_lacks=(OK_LINE,),
             stderr_has=("error: package synth.api does not exist", JAVAC_FAILED)),
    Workload("dep-corrupt-jar", "invalid dependency", "build-module",
             COMPILE + ("{work}/mod", "Foo", "{work}/home-corrupt"), 30, stdout_lacks=(OK_LINE,),
             stderr_has=("modules/broken.jar; error in opening zip file", JAVAC_FAILED)),
    Workload("dep-no-jars", "invalid dependency", "build-module", COMPILE + ("{work}/mod", "Foo", "{work}/home-empty"),
             10, stdout_is=b"", stderr_has=("whose modules/ holds jars",)),
    Workload("lint-warn", "lint", "n4lint", (NCW, "{work}/lint/warn"), 0, stdout_is=ROW),
    Workload("lint-strict", "lint", "n4lint", (NCW, "--strict", "{work}/lint/warn"), 1, stdout_is=ROW),
    Workload("lint-clean", "lint", "n4lint", (NCW, "{work}/lint/clean"), 0, stdout_is=b""),
    Workload("lint-empty-root", "lint", "n4lint", (NCW, "{work}/lint/empty"), 3,
             stdout_has=("no *.java sources found",)),
    Workload("interrupt-compile", "interrupted operation", "build-module",
             COMPILE + ("{work}/many", "Foo", "{work}/home"), 128 + signal.SIGTERM,
             stdout_is=COMPILING % MANY, stderr_is=JVM_LINE, stdout_lacks=(OK_LINE,), interrupt=True),
)

SOURCES = {
    "mod/Foo/Foo-rt/src/com/x/BFoo.java":
        "package com.x;\n\nimport synth.api.Api;\n\npublic class BFoo {\n  int f() { return Api.one() + new BBar().g(); }\n}\n",
    "mod/Foo/Foo-rt/src/com/x/BBar.java": "package com.x;\n\npublic class BBar {\n  int g() { return 2; }\n}\n",
    "bad/Foo/Foo-rt/src/com/x/BFoo.java": "package com.x;\n\npublic class BFoo {\n  int f() { return missing(); }\n}\n",
    "home-corrupt/modules/broken.jar": "not a zip\n",
    "lint/warn/src/A.java": "class A { void f(){ c.set(p, v, null); } }\n",
    "lint/clean/src/B.java": "class B { int f() { return 1; } }\n",
}
EMPTY_DIRS = ("home/modules", "home-other/modules", "home-empty/modules", "lint/empty", "scratch")
JARS = {  # name: (source path, source, jar path in the fixture)
    "synth": ("synth/api/Api.java", "package synth.api;\n\npublic class Api {\n  public static int one() { return 1; }\n}\n",
              "home/modules/synth.jar"),
    "other": ("synth/other/Other.java", "package synth.other;\n\npublic class Other {\n  public static int two() { return 2; }\n}\n",
              "home-other/modules/other.jar"),
}


def argv(w, bindir, work):
    return [f"{bindir}/{w.tool}", *(a.replace("{work}", str(work)) for a in w.args)]


def uses(w):
    """The top-level fixture directories a workload reads: only those are copied for its sample."""
    return sorted({a.split("/")[1] for a in w.args if a.startswith("{work}/")})


def write_sources(root):
    root = Path(root)
    for d in EMPTY_DIRS:
        (root / d).mkdir(parents=True, exist_ok=True)
    files = dict(SOURCES)
    for i in range(MANY):
        files[f"many/Foo/Foo-rt/src/com/x/C{i:03d}.java"] = \
            f"package com.x;\n\npublic class C{i:03d} {{\n  int f() {{ return synth.api.Api.one() + {i}; }}\n}}\n"
    for rel, text in files.items():
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        (root / rel).write_text(text)


def normalize(data, repl):
    for old in sorted(repl, key=len, reverse=True):
        data = data.replace(old.encode(), repl[old].encode())
    return data


def expect(w, s):
    """The expected-verdict failures of one sample."""
    r, fails = s.result, []
    out, err = r.stdout.decode(errors="replace"), r.stderr.decode(errors="replace")
    if r.timed_out:
        fails.append("timed out")
    if r.status != w.status:
        fails.append(f"status {r.status}, expected {w.status}")
    if w.stdout_is is not None and r.stdout != w.stdout_is:
        fails.append("stdout is not the expected text")
    if w.stderr_is is not None and r.stderr != w.stderr_is:
        fails.append("stderr is not the expected text")
    fails += [f"stdout lacks {t!r}" for t in w.stdout_has if t not in out]
    fails += [f"stdout holds {t!r}" for t in w.stdout_lacks if t in out]
    fails += [f"stderr lacks {t!r}" for t in w.stderr_has if t not in err]
    if any(s.effects.values()):
        fails.append(f"effects on the inputs: {s.effects}")
    if s.scratch_left:
        fails.append(f"scratch not empty: {s.scratch_left}")
    if w.interrupt and not s.signal_sent:
        fails.append("interrupt not delivered")
    if s.group_left:
        fails.append("process group still alive")
    return fails


def differ(w, a, b):
    """The fields in which two samples differ, under the declared tolerance; a timeout never matches."""
    d = [f for f in dispatch.compare(a.result, b.result) if f not in UNCOMPARED.get(w.name, ())]
    if (a.effects, a.scratch_left, a.signal_sent, a.group_left) != (b.effects, b.scratch_left, b.signal_sent, b.group_left):
        d.append("effects")
    return d


def perf(base, cand, loaded, failed):
    bw, cw = [s.result.wall_s for s in base], [s.result.wall_s for s in cand]
    p = {"samples": [len(bw), len(cw)], "margin": f"candidate median <= {MARGIN_RATIO} x baseline median + {MARGIN_ABS_S} s"}
    for side, xs in (("baseline", bw), ("candidate", cw)):
        p[f"{side}_median_s"] = round(statistics.median(xs), 3) if xs else None
        p[f"{side}_range_s"] = [min(xs), max(xs)] if xs else None
    why = [m for m, bad in (("concurrent load", loaded), ("a failed or timed-out sample", failed),
                            (f"fewer than {MIN_SAMPLES} samples", min(len(bw), len(cw)) < MIN_SAMPLES)) if bad]
    if why:
        p["verdict"], p["why"] = "INCONCLUSIVE", why
    else:
        ok = p["candidate_median_s"] <= p["baseline_median_s"] * MARGIN_RATIO + MARGIN_ABS_S
        p["verdict"] = "WITHIN_MARGIN" if ok else "OUTSIDE_MARGIN"
    return p


def view(s):
    return {**dispatch.side_view(s.result), "effects": s.effects, "scratch_left": s.scratch_left,
            "signal_sent": s.signal_sent, "group_left": s.group_left}


def evaluate(samples, loaded, inject=None):
    """Compare {side: {workload: [Sample]}} pair by pair and within each side, check the expected verdicts, and replay
    the negative controls on the first baseline sample of the first workload. inject perturbs the candidate's."""
    rows, first = [], WORKLOADS[0]
    for w in (w for w in WORKLOADS if w.name in samples["baseline"]):
        b, c = list(samples["baseline"][w.name]), list(samples["candidate"].get(w.name, []))
        if inject and w is first and c:
            c[0] = dataclasses.replace(c[0], result=dispatch.perturb(c[0].result, inject))
        stability = [f"sample counts differ: baseline {len(b)}, candidate {len(c)}"] if len(b) != len(c) else []
        for side, xs in (("baseline", b), ("candidate", c)):
            stability += [f"{side}: repetition {i} differs from repetition 0: {d}"
                          for i, s in enumerate(xs[1:], 1) if (d := differ(w, xs[0], s))]
        mismatches = [[i, d] for i, (x, y) in enumerate(zip(b, c)) if (d := differ(w, x, y))]
        fails = [f"{side} {i}: {f}" for side, xs in (("baseline", b), ("candidate", c))
                 for i, s in enumerate(xs) for f in expect(w, s)]
        rows.append({"workload": w.name, "family": w.family, "command": [w.tool, *w.args],
                     "expected_status": w.status, "uncompared": list(UNCOMPARED.get(w.name, ())),
                     "samples": {"baseline": [view(s) for s in b], "candidate": [view(s) for s in c]},
                     "mismatches": mismatches, "stability": stability, "expectation_failures": fails,
                     "performance": perf(b, c, loaded, bool(fails or mismatches or stability)),
                     "verdict": "FAIL" if mismatches or stability or fails or not b else "PASS"})
    controls = []
    if samples["baseline"].get(first.name):
        s0 = samples["baseline"][first.name][0]
        for field in dispatch.FIELDS:
            got = differ(first, s0, dataclasses.replace(s0, result=dispatch.perturb(s0.result, field)))
            controls.append({"field": field, "mismatches": got, "detected": got == [field]})
        bad = expect(first, dataclasses.replace(s0, result=dispatch.perturb(s0.result, "status")))
        controls.append({"field": "expected verdict", "failures": bad,
                         "detected": any(f.startswith("status ") for f in bad)})
    return rows, controls


def verdict(rows, controls, checks):
    ok = rows and controls and all(r["verdict"] == "PASS" for r in rows) and all(c["detected"] for c in controls)
    return "PASS" if ok and all(checks.values()) else "FAIL"


def ready(scratch, out_path, err_path, marker):
    """--compile-only wrote its sources.list under scratch, printed its compile line, and marker is on stderr."""
    started = any((d / "sources.list").exists() for d in Path(scratch).iterdir() if d.is_dir())
    return started and os.path.getsize(out_path) > 0 and marker in Path(err_path).read_bytes()


def leader_exited(pid):
    """The child has exited; it is left unreaped (WNOWAIT), so its pid, and the group named by it, stay its own."""
    return os.waitid(os.P_PID, pid, os.WEXITED | os.WNOHANG | os.WNOWAIT) is not None


def group_members(pgid):
    """Live processes of group pgid other than its leader, read from /proc/<pid>/stat (no signal is sent)."""
    live = []
    for name in os.listdir("/proc"):
        if not name.isdigit() or int(name) == pgid:
            continue
        try:
            fields = Path(f"/proc/{name}/stat").read_text().rsplit(")", 1)[1].split()
        except (OSError, IndexError):
            continue  # gone meanwhile
        if int(fields[2]) == pgid and fields[0] not in ("Z", "X"):
            live.append(int(name))
    return live


def interrupt_run(cmd, env, cwd, scratch, out_path, err_path, timeout, marker=b"", sig=signal.SIGTERM):
    """Run cmd in its own process group with its streams in files; once ready(), signal that group (and only it). A
    timeout kills the group. Returns (Result, signal_sent, group_left). Every signal is sent while the leader is
    unreaped, so the group id cannot have been recycled: a member still alive GROUP_WAIT after the leader exited is
    killed then and reported (group_left), an error in the loop kills the group before it is re-raised, and after
    the reap nothing is sent to that id again."""
    before, t0 = resource.getrusage(resource.RUSAGE_CHILDREN), time.monotonic()
    with open(out_path, "wb") as out, open(err_path, "wb") as err:
        p = subprocess.Popen([str(a) for a in cmd], cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=out,
                             stderr=err, start_new_session=True)
    sent = timed_out = group_left = False
    try:
        while not leader_exited(p.pid):
            if not timed_out and time.monotonic() - t0 > timeout:
                os.killpg(p.pid, signal.SIGKILL)
                timed_out = True
            if not sent and not timed_out and ready(scratch, out_path, err_path, marker) \
                    and os.getpgid(p.pid) == p.pid:
                os.killpg(p.pid, sig)
                sent = True
            time.sleep(POLL)
        end = time.monotonic() + GROUP_WAIT
        while group_members(p.pid):
            if time.monotonic() > end:
                group_left = True
                os.killpg(p.pid, signal.SIGKILL)
                break
            time.sleep(POLL)
    except BaseException:
        os.killpg(p.pid, signal.SIGKILL)  # still unreaped: the group is this child's
        p.wait()
        raise
    p.wait()  # the reap: from here on p.pid may name another process group
    after = resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu = (after.ru_utime - before.ru_utime) + (after.ru_stime - before.ru_stime)
    r = dispatch.Result(p.returncode, Path(out_path).read_bytes(), Path(err_path).read_bytes(), timed_out,
                        round(time.monotonic() - t0, 3), round(cpu, 3))
    return r, sent, group_left


def make_run_dir(lab):
    """A fresh private workloads-* directory under lab; a lab that is or crosses a symlink is refused."""
    lab = Path(lab)
    if lab.is_symlink() or os.path.realpath(lab) != str(lab):
        raise Blocked(f"lab {lab} is a symlink or crosses one")
    lab.mkdir(mode=0o700, exist_ok=True)
    return Path(tempfile.mkdtemp(prefix="workloads-", dir=lab))


def java_env(base, go_dir):
    """dispatch's clean environment plus the JDK 8 for build-module and JVM options that keep every JVM in the lab."""
    if any(c.isspace() for c in str(base)):
        raise Blocked(f"{base} holds whitespace: JAVA_TOOL_OPTIONS cannot carry it")
    return {**dispatch.clean_env(base, go_dir), "JAVA8": JDK,
            "JAVA_TOOL_OPTIONS": f"-Djava.io.tmpdir={base}/tmp -Duser.home={base}/home -XX:-UsePerfData"}


def tool_ok(r, what):
    if r.status != 0 or r.timed_out:
        raise Blocked(f"{what}: exit {r.status}{' (timed out)' if r.timed_out else ''}: "
                      f"{r.stderr.decode(errors='replace').strip()[-300:]}")


def build_inputs(run_dir, go):
    """Write the synthetic fixture and build its two jars with the real Java 8. Returns (fixture, manifest)."""
    base = run_dir / "inputs"
    for d in ("home", "tmp", "out", "jar-src", "classes"):
        (base / d).mkdir(mode=0o700, parents=True)
    fixture = base / "fixture"
    write_sources(fixture)
    env = java_env(base, os.path.dirname(go))
    for name, (rel, text, jar) in JARS.items():
        src, cls = base / "jar-src" / name / rel, base / "classes" / name
        src.parent.mkdir(parents=True)
        cls.mkdir(parents=True)
        src.write_text(text)
        r = dispatch.run([f"{JDK}/bin/javac", "-source", "8", "-target", "8", "-d", cls, src], env, base, SAMPLE_TIMEOUT)
        dispatch.save(base / "out", f"javac-{name}", r)
        tool_ok(r, f"javac of the synthetic {name} jar")
        r = dispatch.run([f"{JDK}/bin/jar", "cf", fixture / jar, "-C", cls, "."], env, base, SAMPLE_TIMEOUT)
        dispatch.save(base / "out", f"jar-{name}", r)
        tool_ok(r, f"jar of the synthetic {name} jar")
    return fixture, dispatch.manifest(fixture)


def prepare_side(repo, name, commit, run_dir, go):
    """Export one side and build its build-module and n4lint. Returns (base, env, facts, checks)."""
    base = run_dir / name
    for d in SIDE_DIRS:
        (base / d).mkdir(mode=0o700, parents=True)
    src = base / "src"
    facts = {"commit": commit, "tree": dispatch.git(repo, "rev-parse", f"{commit}^{{tree}}").decode().strip(),
             "archive_sha256": dispatch.export(repo, commit, src)}
    env = java_env(base, os.path.dirname(go))
    resolved = {t: shutil.which(t, path=env["PATH"]) for t in ("go", "java", "javac")}
    if resolved != {"go": go, "java": f"{JDK}/bin/java", "javac": f"{JDK}/bin/javac"}:
        raise Blocked(f"{name}: clean PATH resolves {resolved}")
    facts["resolved"] = resolved
    facts["go_version"] = dispatch.run([go, "version"], env, src, 60).stdout.decode().strip()
    java = dispatch.run([f"{JDK}/bin/java", "-version"], env, src, 60).stderr.decode()
    facts["java_version"] = [ln for ln in java.splitlines() if "version" in ln]
    before = dispatch.manifest(src)
    build = dispatch.run([go, "build", "-buildvcs=false", "-o", f"{base}/bin/", *(f"./cmd/{t}" for t in TOOLS)],
                         env, src / "go", dispatch.TOOL_TIMEOUT)
    dispatch.save(base / "out", "build", build)
    facts["build"] = dispatch.side_view(build)
    checks = {f"{name}: go build of {', '.join(TOOLS)}": build.status == 0 and not build.timed_out,
              f"{name}: the build left the export unchanged": not any(dispatch.effects(before, dispatch.manifest(src)).values())}
    return base, env, facts, checks


def run_sample(w, base, env, fixture, rep):
    work = base / "work" / f"{w.name}-{rep}"
    work.mkdir(mode=0o700)
    for top in uses(w):
        shutil.copytree(fixture / top, work / top)
    before, cmd, out = dispatch.manifest(work), argv(w, base / "bin", work), base / "out"
    if w.interrupt:
        r, sent, left = interrupt_run(cmd, env, work, work / "scratch", out / f"{w.name}-{rep}.stdout",
                                      out / f"{w.name}-{rep}.stderr", SAMPLE_TIMEOUT, JVM_STARTED)
    else:
        r, sent, left = dispatch.run(cmd, env, work, SAMPLE_TIMEOUT), None, False
        dispatch.save(out, f"{w.name}-{rep}", r)
    effects = dispatch.effects(before, dispatch.manifest(work))
    repl = {str(work): "<work>", str(base): "<side>"}
    norm = dataclasses.replace(r, stdout=normalize(r.stdout, repl), stderr=normalize(r.stderr, repl))
    scratch = work / "scratch"  # copied only for a workload that names it
    return Sample(norm, effects, sorted(os.listdir(scratch)) if scratch.exists() else [], sent, left)


def blocked(error, record, repo, run_dir):
    repl = {str(repo): "<repo>", **({str(run_dir): "<run>"} if run_dir else {})}
    reason = dispatch.sanitize(str(error) if isinstance(error, Blocked) else f"{type(error).__name__}: {error}", repl)
    record["verdict"], record["blocked"] = "BLOCKED", reason
    print(f"workloads: BLOCKED: {reason}", file=sys.stderr)
    if run_dir:
        try:
            (run_dir / "record.json").write_text(json.dumps(dispatch.sanitize(record, repl), indent=2) + "\n")
        except OSError as e:
            print(dispatch.sanitize(f"workloads: record not written: {type(e).__name__}: {e}", repl), file=sys.stderr)
    return dispatch.EXIT_BLOCKED


def main(argv_=None):
    ap = argparse.ArgumentParser(prog="workloads.py", description="P2 matched workloads: Stable (pinned) vs NEXT.")
    ap.add_argument("--candidate", default="HEAD", help="NEXT revision to export (default HEAD)")
    ap.add_argument("--repeat", type=int, default=3, help="samples per workload and side (default 3)")
    ap.add_argument("--inject", choices=dispatch.FIELDS, help="perturb NEXT's first compile-ok sample: must FAIL")
    args = ap.parse_args(argv_)
    if args.repeat < 1:
        ap.error("--repeat must be at least 1")
    os.umask(0o077)
    repo = Path(__file__).resolve().parents[1]
    t0, run_dir = time.monotonic(), None
    record = {"scenario": "P2 matched workloads: compile-only, lint, invalid dependency, interrupted operation",
              "verdict": "BLOCKED"}
    try:
        record["preflight"] = dispatch.preflight(repo)
        dispatch.git(repo, "check-ignore", "-q", "n4-platform/.lab/workloads-probe")
        go = dispatch.select_real_go(os.environ.get("PATH", ""))
        cand = dispatch.git(repo, "rev-parse", "--verify", f"{args.candidate}^{{commit}}").decode().strip()
        load = {"cpus": os.cpu_count(), "start": os.getloadavg()}
        run_dir = make_run_dir(repo / "n4-platform" / ".lab")
        fixture, inputs = build_inputs(run_dir, go)
        sides = {"baseline": prepare_side(repo, "baseline", dispatch.BASELINE, run_dir, go),
                 "candidate": prepare_side(repo, "candidate", cand, run_dir, go)}
        checks = {k: v for s in sides.values() for k, v in s[3].items()}
        samples = {n: {w.name: [] for w in WORKLOADS} for n in sides}
        quiet = {n: (dispatch.manifest(s[0] / "home"), dispatch.manifest(s[0] / "tmp")) for n, s in sides.items()}
        if all(checks.values()):
            for w in WORKLOADS:
                for rep in range(args.repeat):  # alternate the side order: Stable first, then NEXT first
                    for n in (("baseline", "candidate") if rep % 2 == 0 else ("candidate", "baseline")):
                        samples[n][w.name].append(run_sample(w, sides[n][0], sides[n][1], fixture, rep))
        for n, s in sides.items():
            checks[f"{n}: HOME and TMPDIR unchanged by the workloads"] = \
                quiet[n] == (dispatch.manifest(s[0] / "home"), dispatch.manifest(s[0] / "tmp"))
        checks["inputs unchanged by the workloads"] = dispatch.manifest(fixture) == inputs
        load["end"] = os.getloadavg()
    except dispatch.INFRA_ERRORS as e:
        return blocked(e, record, repo, run_dir)
    loaded = max(load["start"][0], load["end"][0]) > LOAD_PER_CPU * load["cpus"]
    rows, controls = evaluate(samples, loaded, inject=args.inject)
    record.update({
        "baseline": sides["baseline"][2], "candidate": {**sides["candidate"][2], "rev": args.candidate},
        "inputs": {"manifest_sha256": inputs, "jars": {k: v[2] for k, v in JARS.items()}},
        "invocation": {"runner": ["python3", "-I", "-B", "n4-platform/workloads.py", *(argv_ or sys.argv[1:])],
                       "sample": ["<side>/bin/<tool>", "<args with {work}>"], "cwd": "<work>",
                       "env": java_env(run_dir / "<side>", os.path.dirname(go))},
        "environment_class": "env -i, offline Go, private HOME/XDG/TMPDIR per side, JVMs in the lab without perfdata",
        "state": {"go_build": "cold: fresh Go cache per side", "samples": "warm binaries, a fresh input copy each"},
        "declared": {"functional_tolerance": "none; uncompared fields: " + json.dumps(UNCOMPARED),
                     "prior_exclusions": PRIOR_EXCLUSIONS,
                     "performance": {"ratio": MARGIN_RATIO, "abs_s": MARGIN_ABS_S, "min_samples": MIN_SAMPLES,
                                     "load_per_cpu": LOAD_PER_CPU, "affects_verdict": False},
                     "timeouts_s": {"sample": SAMPLE_TIMEOUT, "go_build": dispatch.TOOL_TIMEOUT}},
        "load": {**load, "concurrent": loaded}, "repetitions": args.repeat, "inject": args.inject,
        "workloads": rows, "negative_controls": controls, "checks": checks,
        "unsupported_toolchains": {"gradle": "BLOCKED: no approved Niagara distribution with its wrapper and plugin in "
                                             "this lab; no workload runs Gradle, Slot-o-Matic, signing or a jar build",
                                   "niagara_home": "synthetic: one synthetic jar, no vendor module"},
        "not_covered": ["pure Java tests and the #1748 timing: a separate slice"],
        "resources": {"max_child_rss_kb": resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss,
                      "note": "largest single child, not a process-tree sum"},
        "model_usage": "not applicable: no model runs",
        "evidence": {"raw_streams": "<run>/<side>/out/<workload>-<rep>.{stdout,stderr}", "record": "<run>/record.json"},
    })
    record["verdict"] = verdict(rows, controls, checks)
    record["elapsed_s"] = round(time.monotonic() - t0, 1)
    try:
        record["resources"]["lab_bytes"] = dispatch.du(run_dir)
        (run_dir / "record.json").write_text(
            json.dumps(dispatch.sanitize(record, {str(run_dir): "<run>", str(repo): "<repo>"}), indent=2) + "\n")
    except dispatch.INFRA_ERRORS as e:
        return blocked(e, record, repo, run_dir)
    for r in rows:
        p = r["performance"]
        print(f"{r['verdict']}  {r['workload']}  perf {p['verdict']} (median s {p['baseline_median_s']} -> "
              f"{p['candidate_median_s']})" + "".join(f"  {x}" for x in r["stability"] + r["expectation_failures"])
              + "".join(f"  rep {i}: {d}" for i, d in r["mismatches"]))
    for c in controls:
        print(f"{'PASS' if c['detected'] else 'FAIL'}  negative control {c['field']}")
    for name, ok in checks.items():
        print(f"{'PASS' if ok else 'FAIL'}  {name}")
    print(f"load {load['start'][0]:.2f}/{load['end'][0]:.2f} on {load['cpus']} CPUs: "
          f"{'concurrent load, no speed claim' if loaded else 'quiet, margins informational'}")
    print(f"{record['verdict']}  record {run_dir.relative_to(repo)}/record.json  elapsed {record['elapsed_s']} s")
    return dispatch.EXIT_PASS if record["verdict"] == "PASS" else dispatch.EXIT_FAIL


if __name__ == "__main__":
    sys.exit(main())
