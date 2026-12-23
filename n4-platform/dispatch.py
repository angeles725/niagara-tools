#!/usr/bin/env python3
"""P2 dispatch replay: compare the n4kit dispatch surface of the pinned Stable commit with a NEXT revision.

Each side is read from an immutable Git export, with fresh private outputs under n4-platform/.lab/dispatch-*,
built with the real Go binary and run through its own toolbelt/n4kit.sh in a clean offline environment.
Usage, record format and limits: n4-platform/docs/DISPATCH.md.
Exits: 0 PASS · 1 FAIL (a mismatch, a failed expectation, build or test) · 2 usage · 3 BLOCKED (prerequisite, isolation
or infrastructure error).
"""
import argparse
import dataclasses
import hashlib
import io
import json
import os
import resource
import shutil
import signal
import stat
import statistics
import subprocess
import sys
import tarfile
import tempfile
import time
from pathlib import Path

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I omits the script directory
import lab_exports  # noqa: E402

BASELINE = "2dfa6344b600b1ce6c5eea40416b0395ae3d450b"
BASELINE_TREE = "fad5954ba8010f464db28725dc57fef0fe1f305e"
BRANCH = "feature/n4-engineering-platform"
PHASE1 = "e439ec287c424f460967546f5fb6e668ba778d13"  # the first NEXT commit: every NEXT branch contains it
LAUNCHER = "build-n4-module-kit/toolbelt/n4kit.sh"
EXIT_TABLE = "build-n4-module-kit/EXIT-CODES.md"
# Common inputs for all three replays; still no verb tools. Optional docs depend on the revision.
EXPORT_PATHS = ("go", LAUNCHER, EXIT_TABLE, lab_exports.KIT_JAVA)
VERBS = ("new", "build", "deploy", "lint", "state", "doctor", "verify")
CASES = (("help",), ("completion", "bash"), ("exit-codes",), ("exit-codes", "--markdown"), ("bad-verb",)) \
    + tuple(("help", v) for v in VERBS)
FIELDS = ("status", "stdout", "stderr")
JDK = "/usr/lib/jvm/java-8-openjdk-amd64"
LAB_DIRS = ("home", "tmp", "cache", "config", "data", "state", "gradle", "src", "out")
CASE_TIMEOUT, TOOL_TIMEOUT = 60, 900
EXIT_PASS, EXIT_FAIL, EXIT_BLOCKED = 0, 1, 3


class Blocked(Exception):
    """A prerequisite or isolation check failed: the run proves nothing (exit 3)."""


# Infrastructure failures (a missing or unexecutable program, a full disk, a broken archive): like Blocked, they prove
# nothing about Stable or NEXT, so they exit 3 and never look like a FAIL.
INFRA_ERRORS = (Blocked, OSError, tarfile.TarError, subprocess.SubprocessError)


@dataclasses.dataclass(frozen=True)
class Result:
    status: int
    stdout: bytes
    stderr: bytes
    timed_out: bool = False
    wall_s: float = 0.0
    cpu_s: float = 0.0


def sha(data):
    return hashlib.sha256(data).hexdigest()


def compare(base, cand):
    """Return the fields of cand that differ from base, status first; a timeout on either side never matches."""
    diff = [f for f in FIELDS if getattr(base, f) != getattr(cand, f)]
    if base.timed_out or cand.timed_out:
        diff.append("timeout")
    return diff


def perturb(result, field):
    """The deliberate mismatch of the negative control: a copy of result with exactly one field changed."""
    if field == "status":
        return dataclasses.replace(result, status=result.status + 1)
    return dataclasses.replace(result, **{field: getattr(result, field) + b"\n# negative control\n"})


def expectations(args, result, exit_table):
    """Return the reference expectations result fails: help runs no tool, an unknown verb is usage (2), and the
    generated exit table is the tracked document."""
    fails = []
    if args[0] == "help" and (result.status != 0 or result.stderr):
        fails.append("help must exit 0 with an empty stderr")
    if args == ("bad-verb",) and result.status != 2:
        fails.append("invalid verb must exit 2")
    if args == ("exit-codes", "--markdown") and result.stdout != exit_table:
        fails.append("exit-codes --markdown differs from EXIT-CODES.md")
    if result.timed_out:
        fails.append("timed out")
    return fails


def paired_ratio(base, cand, factor):
    """Candidate / baseline of each round, both lists in round order: advisory, it changes no verdict. A slowdown
    above factor in every round is visible here even when an absolute margin hides it. None without full pairs."""
    if not base or len(base) != len(cand) or None in base + cand or min(base) <= 0:
        return None
    r = [c / b for b, c in zip(base, cand)]
    return {"rounds": len(r), "median": round(statistics.median(r), 3), "min": round(min(r), 3),
            "max": round(max(r), 3), "slower_every_round": min(r) > factor}


def slower(ratio):
    """A note for the console when every round was slower than the factor."""
    return f" (slower in every round, median x{ratio['median']})" if ratio and ratio["slower_every_round"] else ""


def side_view(r):
    return {"status": r.status, "stdout_sha256": sha(r.stdout), "stderr_sha256": sha(r.stderr),
            "stdout_bytes": len(r.stdout), "stderr_bytes": len(r.stderr), "timed_out": r.timed_out,
            "wall_s": r.wall_s, "cpu_s": r.cpu_s}


def evaluate(base, cand, base_table, cand_table, inject=None):
    """Compare two replays ({args: Result}). inject perturbs the candidate's first case (a run that must FAIL).
    Every run also replays the negative control: each field of the baseline's first case, perturbed in a scratch
    copy, must be reported as exactly that field."""
    rows = []
    for args in CASES:
        b, c = base[args], cand[args]
        if inject and args == CASES[0]:
            c = perturb(c, inject)
        fails = [f"baseline: {f}" for f in expectations(args, b, base_table)] \
            + [f"candidate: {f}" for f in expectations(args, c, cand_table)]
        mismatches = compare(b, c)
        if args[0] == "exit-codes" and "stdout" in mismatches:  # the table grows on purpose: its tracked copy judges it
            mismatches.remove("stdout")
        rows.append({"args": " ".join(args), "baseline": side_view(b), "candidate": side_view(c),
                     "mismatches": mismatches, "expectation_failures": fails,
                     "verdict": "FAIL" if mismatches or fails else "PASS"})
    first = base[CASES[0]]
    controls = []
    for field in FIELDS:
        got = compare(first, perturb(first, field))
        controls.append({"field": field, "case": " ".join(CASES[0]), "mismatches": got, "detected": got == [field]})
    return rows, controls


def verdict(rows, controls, checks):
    ok = all(r["verdict"] == "PASS" for r in rows) and all(c["detected"] for c in controls) and all(checks.values())
    return "PASS" if ok else "FAIL"


def is_elf(path):
    try:
        with open(path, "rb") as f:
            return f.read(4) == b"\x7fELF"
    except OSError:
        return False


def select_real_go(search_path):
    """Return the first `go` on search_path that is an ELF binary, resolved: wrapper scripts (the memcap shim) are
    skipped, and the resolved directory holds only the toolchain, not a shared bin directory."""
    for d in search_path.split(os.pathsep):
        cand = os.path.join(d, "go")
        if d and os.access(cand, os.X_OK) and is_elf(cand):
            return os.path.realpath(cand)
    raise Blocked("no real go binary on PATH (wrapper scripts are skipped)")


def _raise(error):
    raise error


def regular_files(root):
    """Yield (relative path, path) of every regular file under root, checking the root and each entry with lstat
    first: a symlink or a special file anywhere, the root included, is refused before anything is opened."""
    root = Path(root)
    if os.path.realpath(root) != str(root):
        raise Blocked(f"{root} is not its own real path")
    if not stat.S_ISDIR(os.lstat(root).st_mode):
        raise Blocked(f"{root} is not a directory")
    for dirpath, dirnames, filenames in os.walk(root, onerror=_raise):
        for name in sorted(dirnames + filenames):
            p = os.path.join(dirpath, name)
            mode = os.lstat(p).st_mode
            if not (stat.S_ISDIR(mode) or stat.S_ISREG(mode)):
                raise Blocked(f"not a regular file or directory in an isolated tree: {os.path.relpath(p, root)}")
            if stat.S_ISREG(mode):
                yield os.path.relpath(p, root), p


def check_tree(root):
    """Refuse a tree that holds a symlink or a special file: nothing under root may resolve outside it."""
    for _ in regular_files(root):
        pass


def make_run_dir(lab):
    """Create a fresh private dispatch-* directory under lab; refuse a lab that is or crosses a symlink."""
    lab = Path(lab)
    if lab.is_symlink() or os.path.realpath(lab) != str(lab):
        raise Blocked(f"lab {lab} is a symlink or crosses one")
    lab.mkdir(mode=0o700, exist_ok=True)
    return Path(tempfile.mkdtemp(prefix="dispatch-", dir=lab))


def sanitize(obj, repl):
    """Replace private absolute paths (longest first) in every string of obj."""
    if isinstance(obj, dict):
        return {k: sanitize(v, repl) for k, v in obj.items()}
    if isinstance(obj, (list, tuple)):
        return [sanitize(v, repl) for v in obj]
    if isinstance(obj, str):
        for old in sorted(repl, key=len, reverse=True):
            obj = obj.replace(old, repl[old])
    return obj


def git(repo, *args):
    """Read-only git with no system or personal configuration, so the export does not depend on the user."""
    exe = shutil.which("git") or "git"
    env = {"PATH": "/usr/bin:/bin", "LC_ALL": "C", "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull,
           "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_REPLACE_OBJECTS": "1", "GIT_NO_LAZY_FETCH": "1"}
    p = subprocess.run([exe, "-C", str(repo), *args], env=env, capture_output=True)
    if p.returncode != 0:
        raise Blocked(f"git {' '.join(args)}: {p.stderr.decode(errors='replace').strip()}")
    return p.stdout


def run(argv, env, cwd, timeout):
    """Run argv with no stdin and stdout/stderr captured separately; a timeout kills its process group."""
    before, t0 = resource.getrusage(resource.RUSAGE_CHILDREN), time.monotonic()
    p = subprocess.Popen([str(a) for a in argv], cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = p.communicate(timeout=timeout)
        timed_out = False
    except subprocess.TimeoutExpired:
        os.killpg(p.pid, signal.SIGKILL)
        out, err = p.communicate()
        timed_out = True
    after = resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu = (after.ru_utime - before.ru_utime) + (after.ru_stime - before.ru_stime)
    return Result(p.returncode, out, err, timed_out, round(time.monotonic() - t0, 3), round(cpu, 3))


def manifest(root):
    """sha256 of every file under a checked tree. A file is opened without following a link and without blocking,
    and read only if it is still regular, so an entry swapped after the check is refused, not read."""
    files = {}
    for rel, p in regular_files(root):
        with open(os.open(p, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as f:
            if not stat.S_ISREG(os.fstat(f.fileno()).st_mode):
                raise Blocked(f"not a regular file or directory in an isolated tree: {rel}")
            files[rel] = sha(f.read())
    return files


def effects(before, after):
    return {"added": sorted(after.keys() - before.keys()), "removed": sorted(before.keys() - after.keys()),
            "changed": sorted(k for k in before.keys() & after.keys() if before[k] != after[k])}


def export(repo, commit, dest, paths=EXPORT_PATHS):
    """Extract selected paths into dest; refuse any link or special entry. Returns the archive's sha256."""
    data = git(repo, "archive", "--format=tar", commit, "--", *paths)
    if not hasattr(tarfile, "data_filter"):
        raise Blocked(f"Python {sys.version.split()[0]} has no tar data filter for a safe extraction")
    try:
        with tarfile.open(fileobj=io.BytesIO(data)) as tar:
            for m in tar.getmembers():
                if not (m.isfile() or m.isdir()):
                    raise Blocked(f"{commit}: {m.name} is not a regular file or directory")
            tar.extractall(dest, filter="data")
    except tarfile.TarError as e:
        raise Blocked(f"{commit}: archive: {e}") from e
    check_tree(dest)
    return sha(data)


def export_pair(repo, candidate):
    pair = lab_exports.pair(repo, BASELINE, candidate, EXPORT_PATHS, git, export)
    for _, facts in pair.values():
        facts["tree"] = git(repo, "rev-parse", f"{facts['commit']}^{{tree}}").decode().strip()
    return pair


def clean_env(base, go_dir):
    """The lab README's environment, with private directories per side and the real Go first."""
    env = {"HOME": base / "home", "TMPDIR": base / "tmp", "XDG_CACHE_HOME": base / "cache",
           "XDG_CONFIG_HOME": base / "config", "XDG_DATA_HOME": base / "data", "XDG_STATE_HOME": base / "state",
           "GRADLE_USER_HOME": base / "gradle", "JAVA_HOME": JDK, "PATH": f"{JDK}/bin:{go_dir}:/usr/bin:/bin",
           "GOCACHE": base / "cache/go-build", "GOPATH": base / "gopath", "GOENV": "off", "GOWORK": "off",
           "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOMAXPROCS": "2", "GOFLAGS": "-p=1", "GOCACHE_TRIM": "0"}
    return {k: str(v) for k, v in env.items()}


def save(out, name, r):
    (out / f"{name}.stdout").write_bytes(r.stdout)
    (out / f"{name}.stderr").write_bytes(r.stderr)


def shared_links(base, bin_path):
    """What the launcher's go-tool.sh leaves when it hashes or links a binary into the shared niagara-tools cache."""
    stamps = [p for p in (bin_path.parent / ".n4kit.srchash", base / "cache" / "niagara-tools") if os.path.lexists(p)]
    return stamps + ([bin_path] if bin_path.is_symlink() else [])


def replay_side(name, exported, run_dir, go):
    """Build and test in the sealed export; run the launcher beside a private go/bin."""
    base = run_dir / name
    for d in LAB_DIRS:
        (base / d).mkdir(mode=0o700, parents=True)
    src, out, go_dir = base / "src", base / "out", os.path.dirname(go)
    inputs, facts = exported
    # n4kit.sh resolves its own real path to find go/bin. Stage just its entry points, never link into the cache.
    for path in (LAUNCHER, "go/go-tool.sh", "go/go.mod"):
        (src / path).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(inputs / path, src / path)

    def snapshot():
        return {**manifest(src), **{"<export>/" + k: v for k, v in manifest(inputs).items()}}

    env = clean_env(base, go_dir)
    resolved = {t: shutil.which(t, path=env["PATH"]) for t in ("go", "java", "bash")}
    if resolved["go"] != go or resolved["java"] != f"{JDK}/bin/java":
        raise Blocked(f"{name}: clean PATH resolves {resolved}")
    facts["resolved"] = resolved
    facts["go_version"] = run([go, "version"], env, src, CASE_TIMEOUT).stdout.decode().strip()
    java = run([f"{JDK}/bin/java", "-version"], env, src, CASE_TIMEOUT)
    facts["java_version"] = java.stderr.decode().strip().splitlines()[:1]
    bin_path = src / "go" / "bin" / "n4kit"
    bin_path.parent.mkdir(mode=0o700)
    # Built here, after the export, so go-tool.sh finds a binary newer than every source and neither hashes nor
    # links it into a shared cache (go_tool_bin, unstamped binary rule).
    initial = snapshot()
    build = run([go, "build", "-buildvcs=false", "-o", bin_path, "./cmd/n4kit"], env, inputs / "go", TOOL_TIMEOUT)
    save(out, "build", build)
    facts["build"] = side_view(build)
    checks = {f"{name}: build": build.status == 0 and not build.timed_out}
    if not checks[f"{name}: build"]:
        return None, None, facts, checks
    before = snapshot()
    checks[f"{name}: build wrote only go/bin/n4kit"] = effects(initial, before) == {
        "added": ["go/bin/n4kit"], "removed": [], "changed": []}
    results = {}
    for i, args in enumerate(CASES):
        results[args] = run([src / LAUNCHER, *args], env, src, CASE_TIMEOUT)
        save(out, f"case{i:02d}", results[args])
    after = snapshot()
    checks[f"{name}: launcher used the lab binary, no shared link"] = not shared_links(base, bin_path)
    facts["case_effects"] = effects(before, after)
    checks[f"{name}: cases left the export unchanged"] = not any(facts["case_effects"].values())
    test = run([go, "test", "-v", "./internal/n4kit"], {**env, "N4KIT_CHECK": "1"}, inputs / "go", TOOL_TIMEOUT)
    save(out, "test", test)
    facts["test"] = side_view(test)
    facts["test_effects"] = effects(after, snapshot())
    checks[f"{name}: tests left the export unchanged"] = not any(facts["test_effects"].values())
    checks[f"{name}: tests left no shared link"] = not shared_links(base, bin_path)
    table_ran = b"--- PASS: TestCommittedTableIsCurrent" in test.stdout
    checks[f"{name}: N4KIT_CHECK=1 go test -v ./internal/n4kit passed with the table check run"] = \
        test.status == 0 and not test.timed_out and table_ran
    return results, (inputs / EXIT_TABLE).read_bytes(), facts, checks


def fingerprint(results):
    rows = [[" ".join(a), r.status, sha(r.stdout), sha(r.stderr)] for a, r in results.items()]
    return sha(json.dumps(rows).encode())


def next_branch(repo):
    """The current branch, when it is NEXT's or was cut from it. The history decides, not the name alone; main and a
    detached HEAD are refused whatever they contain."""
    branch = git(repo, "branch", "--show-current").decode().strip()
    if branch in ("", "main"):
        raise Blocked(f"branch is {branch!r}, expected {BRANCH} or a branch cut from it")
    try:
        git(repo, "merge-base", "--is-ancestor", PHASE1, "HEAD")
    except Blocked:
        raise Blocked(f"branch {branch!r} does not contain NEXT ({PHASE1[:9]})") from None
    return branch


def preflight(repo):
    if git(repo, "rev-parse", "--show-toplevel").decode().strip() != str(repo):
        raise Blocked(f"{repo} is not the top of its worktree")
    branch = next_branch(repo)
    tree = git(repo, "rev-parse", f"{BASELINE}^{{tree}}").decode().strip()
    if tree != BASELINE_TREE:
        raise Blocked(f"baseline tree {tree} is not the pinned {BASELINE_TREE}")
    git(repo, "check-ignore", "-q", "n4-platform/.lab/dispatch-probe")  # raises when the lab is not ignored
    if not os.access(f"{JDK}/bin/javac", os.X_OK):
        raise Blocked(f"no Java 8 at {JDK}")
    return {"branch": branch, "worktree_dirty": bool(git(repo, "status", "--porcelain").strip()),
            "git": git(repo, "version").decode().strip()}


def du(root):
    return sum(os.lstat(os.path.join(d, n)).st_blocks * 512 for d, ds, fs in os.walk(root) for n in ds + fs)


def blocked(error, record, repo, run_dir):
    """Report a run that proves nothing: the reason on stderr and, when the lab takes it, in record.json, with the
    run and repository paths hidden in both."""
    repl = {str(repo): "<repo>", **({str(run_dir): "<run>"} if run_dir else {})}
    reason = sanitize(str(error) if isinstance(error, Blocked) else f"{type(error).__name__}: {error}", repl)
    record["verdict"], record["blocked"] = "BLOCKED", reason
    print(f"dispatch: BLOCKED: {reason}", file=sys.stderr)
    if run_dir:
        try:
            (run_dir / "record.json").write_text(json.dumps(sanitize(record, repl), indent=2) + "\n")
        except OSError as e:
            print(sanitize(f"dispatch: record not written: {type(e).__name__}: {e}", repl), file=sys.stderr)
    return EXIT_BLOCKED


def main(argv=None):
    ap = argparse.ArgumentParser(prog="dispatch.py", description="P2 dispatch replay: Stable (pinned) vs NEXT.")
    ap.add_argument("--candidate", default="HEAD", help="NEXT revision to export (default HEAD; a commit, never the "
                    "working tree)")
    ap.add_argument("--inject", choices=FIELDS, help="perturb the candidate's first case: the run must FAIL")
    args = ap.parse_args(argv)
    os.umask(0o077)
    repo = Path(__file__).resolve().parents[1]
    run_dir, record = None, {"scenario": "P2 dispatch replay: 12 n4kit dispatch cases", "verdict": "BLOCKED"}
    try:
        import lab_space
        lab_space.require_space()
        record["preflight"] = preflight(repo)
        go = select_real_go(os.environ.get("PATH", ""))
        cand = git(repo, "rev-parse", "--verify", f"{args.candidate}^{{commit}}").decode().strip()
        run_dir = make_run_dir(repo / "n4-platform" / ".lab")
        sides = {name: replay_side(name, entry, run_dir, go) for name, entry in export_pair(repo, cand).items()}
    except INFRA_ERRORS as e:
        return blocked(e, record, repo, run_dir)
    checks = {k: v for s in sides.values() for k, v in s[3].items()}
    rows, controls = [], []
    if sides["baseline"][0] and sides["candidate"][0]:
        rows, controls = evaluate(sides["baseline"][0], sides["candidate"][0], sides["baseline"][1],
                                  sides["candidate"][1], inject=args.inject)
        # Of the captured results, before any --inject: equal across clean repeats when the replay is reproducible.
        record["fingerprints"] = {k: fingerprint(s[0]) for k, s in sides.items()}
    else:
        checks["both sides built"] = False
    record.update({
        "baseline": {**sides["baseline"][2], "expected_tree": BASELINE_TREE},
        "candidate": {**sides["candidate"][2], "rev": args.candidate},
        "exported_paths": list(EXPORT_PATHS), "inject": args.inject,
        "invocation": {"runner": ["python3", "-I", "-B", "n4-platform/dispatch.py", *(argv or sys.argv[1:])],
                       "case": ["<side>/src/" + LAUNCHER, "<args>"], "env": clean_env(run_dir / "<side>",
                                                                                     os.path.dirname(go))},
        "environment_class": "env -i, offline (GOPROXY=off, GOTOOLCHAIN=local), private HOME/XDG/TMPDIR per side",
        "target_distribution": "not applicable: the dispatch cases run no Niagara build",
        "gradle_wrapper_and_plugin": "not applicable: no Gradle invocation",
        "state": {"build": "cold: fresh GOCACHE per side", "cases": "warm: the launcher reuses the prebuilt binary",
                  "timings": "informational, one sample per run; not a benchmark"},
        "repetitions": 1, "cases": rows, "negative_controls": controls, "checks": checks,
        "resources": {"lab_bytes": None, "max_child_rss_kb": resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss,
                      "note": "max_child_rss_kb is the largest single child so far, not a process-tree sum"},
        "model_usage": "not applicable: no model runs in this replay",
        "evidence": {"raw_streams": "<run>/<side>/out/{build,caseNN,test}.{stdout,stderr}", "record": "<run>/record.json"},
    })
    record["verdict"] = verdict(rows, controls, checks) if rows else "FAIL"
    try:
        record["resources"]["lab_bytes"] = du(run_dir)
        (run_dir / "record.json").write_text(
            json.dumps(sanitize(record, {str(run_dir): "<run>", str(repo): "<repo>"}), indent=2) + "\n")
    except INFRA_ERRORS as e:  # without its record the verdict has no evidence
        return blocked(e, record, repo, run_dir)
    for row in rows:
        print(f"{row['verdict']}  {row['args']}" + "".join(f"  {k}" for k in row["mismatches"] + row["expectation_failures"]))
    for c in controls:
        print(f"{'PASS' if c['detected'] else 'FAIL'}  negative control {c['field']}: {c['mismatches']}")
    for name, ok in checks.items():
        print(f"{'PASS' if ok else 'FAIL'}  {name}")
    for k, v in record.get("fingerprints", {}).items():
        print(f"fingerprint {k} {v}")
    print(f"{record['verdict']}  record {run_dir.relative_to(repo)}/record.json")
    return EXIT_PASS if record["verdict"] == "PASS" else EXIT_FAIL


if __name__ == "__main__":
    sys.exit(main())
