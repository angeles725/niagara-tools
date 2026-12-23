#!/usr/bin/env python3
"""Focused tests for dispatch.py: the comparator, its negative control and the isolation guards.

Run it in the clean environment of docs/DISPATCH.md, with TMPDIR inside n4-platform/.lab: no Go build, no git, and its
only writes are scratch directories under that TMPDIR, removed by each test. Outside the lab it refuses to start (exit 2).
"""
import contextlib
import io
import json
import os
import shutil
import signal
import subprocess
import sys
import tarfile
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

sys.dont_write_bytecode = True  # never leave __pycache__ beside the runner
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # -I does not add the script directory

import dispatch  # noqa: E402

TABLE = b"| 0 | ok |\n"


def good(args):
    """A result that meets the reference expectations of case args."""
    if args == ("bad-verb",):
        return dispatch.Result(2, b"", b'n4kit: unknown verb "bad-verb"\n')
    if args == ("exit-codes", "--markdown"):
        return dispatch.Result(0, TABLE, b"")
    return dispatch.Result(0, ("out " + " ".join(args) + "\n").encode(), b"")


def replay():
    return {args: good(args) for args in dispatch.CASES}


@contextlib.contextmanager
def deadline(seconds=5):
    """Turn a read that would block (a FIFO opened for reading) into a test failure instead of a hang."""
    def expire(*_):
        raise TimeoutError(f"blocked for {seconds} s")
    old = signal.signal(signal.SIGALRM, expire)
    signal.alarm(seconds)
    try:
        yield
    finally:
        signal.alarm(0)
        signal.signal(signal.SIGALRM, old)


def tar_of(*members):
    """An in-memory tar of (name, type) members, as git archive would return it."""
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w") as tar:
        for name, kind in members:
            info = tarfile.TarInfo(name)
            info.type = kind
            if kind in (tarfile.SYMTYPE, tarfile.LNKTYPE):
                info.linkname = "/etc/hostname"
            data = b"x\n" if kind == tarfile.REGTYPE else b""
            info.size = len(data)
            tar.addfile(info, io.BytesIO(data))
    return buf.getvalue()


class Scratch(unittest.TestCase):
    def setUp(self):
        if not scratch_in_lab():
            raise RuntimeError("test scratch must stay in the NEXT lab")
        self.tmp = tempfile.TemporaryDirectory(dir=os.environ["TMPDIR"])
        self.root = Path(os.path.realpath(self.tmp.name))

    def tearDown(self):
        self.tmp.cleanup()


class CasesTest(unittest.TestCase):
    def test_the_twelve_reference_cases(self):
        self.assertEqual(len(dispatch.CASES), 12)
        self.assertEqual(len(set(dispatch.CASES)), 12)
        for verb in ("new", "build", "deploy", "lint", "state", "doctor", "verify"):
            self.assertIn(("help", verb), dispatch.CASES)
        for args in (("help",), ("completion", "bash"), ("exit-codes",), ("exit-codes", "--markdown"), ("bad-verb",)):
            self.assertIn(args, dispatch.CASES)


class CompareTest(unittest.TestCase):
    def test_identical_results_match(self):
        r = dispatch.Result(0, b"a\n", b"")
        self.assertEqual(dispatch.compare(r, dispatch.Result(0, b"a\n", b"")), [])

    def test_stdout_mismatch_is_reported_alone(self):
        self.assertEqual(dispatch.compare(dispatch.Result(0, b"a", b"e"), dispatch.Result(0, b"b", b"e")), ["stdout"])

    def test_stderr_mismatch_is_reported_alone(self):
        self.assertEqual(dispatch.compare(dispatch.Result(0, b"a", b"e"), dispatch.Result(0, b"a", b"f")), ["stderr"])

    def test_status_mismatch_is_reported_alone(self):
        self.assertEqual(dispatch.compare(dispatch.Result(0, b"a", b"e"), dispatch.Result(2, b"a", b"e")), ["status"])

    def test_streams_are_not_merged(self):
        # The same bytes moved from stdout to stderr must not compare equal.
        self.assertEqual(dispatch.compare(dispatch.Result(0, b"x", b""), dispatch.Result(0, b"", b"x")), ["stdout", "stderr"])

    def test_a_timeout_never_matches(self):
        r = dispatch.Result(0, b"", b"")
        self.assertEqual(dispatch.compare(r, dispatch.Result(0, b"", b"", timed_out=True)), ["timeout"])


class NegativeControlTest(unittest.TestCase):
    def test_each_perturbation_changes_exactly_its_field(self):
        r = dispatch.Result(0, b"a", b"")
        for field in dispatch.FIELDS:
            with self.subTest(field=field):
                self.assertEqual(dispatch.compare(r, dispatch.perturb(r, field)), [field])

    def test_clean_replay_passes_with_detected_controls(self):
        rows, controls = dispatch.evaluate(replay(), replay(), TABLE, TABLE)
        self.assertEqual([row["mismatches"] for row in rows], [[]] * 12)
        self.assertEqual([row["expectation_failures"] for row in rows], [[]] * 12)
        self.assertEqual([c["field"] for c in controls], list(dispatch.FIELDS))
        self.assertTrue(all(c["detected"] for c in controls))
        self.assertEqual(dispatch.verdict(rows, controls, {"build": True}), "PASS")

    def test_injected_mismatch_fails_the_replay_per_stream_and_status(self):
        for field in dispatch.FIELDS:
            with self.subTest(field=field):
                rows, controls = dispatch.evaluate(replay(), replay(), TABLE, TABLE, inject=field)
                self.assertEqual(rows[0]["mismatches"], [field])
                self.assertEqual([row["mismatches"] for row in rows[1:]], [[]] * 11)
                self.assertEqual(rows[0]["verdict"], "FAIL")
                self.assertEqual(dispatch.verdict(rows, controls, {"build": True}), "FAIL")

    def test_undetected_control_or_failed_check_fails(self):
        rows, controls = dispatch.evaluate(replay(), replay(), TABLE, TABLE)
        self.assertEqual(dispatch.verdict(rows, controls, {"build": False}), "FAIL")
        controls[1]["detected"] = False
        self.assertEqual(dispatch.verdict(rows, controls, {"build": True}), "FAIL")


class ExpectationsTest(unittest.TestCase):
    def test_reference_results_meet_expectations(self):
        for args in dispatch.CASES:
            self.assertEqual(dispatch.expectations(args, good(args), TABLE), [], args)

    def test_invalid_verb_must_exit_2(self):
        fails = dispatch.expectations(("bad-verb",), dispatch.Result(0, b"", b"x"), TABLE)
        self.assertEqual(fails, ["invalid verb must exit 2"])

    def test_markdown_must_equal_the_tracked_table(self):
        fails = dispatch.expectations(("exit-codes", "--markdown"), dispatch.Result(0, b"| 1 |\n", b""), TABLE)
        self.assertEqual(fails, ["exit-codes --markdown differs from EXIT-CODES.md"])

    def test_help_must_not_run_a_tool(self):
        fails = dispatch.expectations(("help", "build"), dispatch.Result(3, b"", b"n4kit: build: tool not found\n"), TABLE)
        self.assertEqual(fails, ["help must exit 0 with an empty stderr"])

    def test_both_sides_are_checked(self):
        cand = replay()
        cand[("bad-verb",)] = dispatch.Result(1, b"", b"x")
        base = dict(cand)
        rows, _ = dispatch.evaluate(base, cand, TABLE, TABLE)
        row = rows[dispatch.CASES.index(("bad-verb",))]
        self.assertEqual(row["expectation_failures"], ["baseline: invalid verb must exit 2", "candidate: invalid verb must exit 2"])
        self.assertEqual(row["verdict"], "FAIL")


    def test_a_new_exit_code_is_judged_by_the_tracked_table_not_by_the_baseline(self):
        base, cand, new = replay(), replay(), TABLE + b"| 129 | cut |\n"
        cand[("exit-codes",)] = dispatch.Result(0, b"new row\n", b"")
        cand[("exit-codes", "--markdown")] = dispatch.Result(0, new, b"")
        rows, _ = dispatch.evaluate(base, cand, TABLE, new)
        self.assertEqual({r["verdict"] for r in rows}, {"PASS"})
        rows, _ = dispatch.evaluate(base, cand, TABLE, TABLE)  # the document was not updated
        self.assertEqual([r["args"] for r in rows if r["verdict"] == "FAIL"], ["exit-codes --markdown"])
        cand[("exit-codes",)] = dispatch.Result(1, b"new row\n", b"")
        rows, _ = dispatch.evaluate(base, cand, TABLE, new)
        self.assertEqual([r["mismatches"] for r in rows if r["verdict"] == "FAIL"], [["status"]])


class IsolationTest(Scratch):
    def test_select_real_go_skips_wrapper_scripts(self):
        wrap, real = self.root / "wrap", self.root / "real"
        wrap.mkdir(), real.mkdir()
        (wrap / "go").write_text("#!/usr/bin/env bash\nexec go \"$@\"\n")
        (real / "go").write_bytes(b"\x7fELF fake")
        for p in (wrap / "go", real / "go"):
            p.chmod(0o755)
        self.assertEqual(dispatch.select_real_go(f"{wrap}:{real}"), str(real / "go"))

    def test_select_real_go_blocks_without_a_binary(self):
        (self.root / "go").write_text("#!/bin/sh\n")
        (self.root / "go").chmod(0o755)
        with self.assertRaises(dispatch.Blocked):
            dispatch.select_real_go(str(self.root))

    def test_check_tree_rejects_any_symlink(self):
        tree = self.root / "tree"
        (tree / "go").mkdir(parents=True)
        (tree / "go" / "main.go").write_text("package main\n")
        dispatch.check_tree(tree)
        (tree / "go" / "escape").symlink_to("/etc")
        with self.assertRaisesRegex(dispatch.Blocked, "go/escape"):
            dispatch.check_tree(tree)

    def test_run_dir_is_private_and_prefixed(self):
        run = dispatch.make_run_dir(self.root / ".lab")
        self.assertEqual(run.parent, self.root / ".lab")
        self.assertTrue(run.name.startswith("dispatch-"))
        self.assertEqual(run.stat().st_mode & 0o777, 0o700)

    def test_run_dir_refuses_a_symlinked_lab(self):
        (self.root / "elsewhere").mkdir()
        (self.root / ".lab").symlink_to(self.root / "elsewhere")
        with self.assertRaises(dispatch.Blocked):
            dispatch.make_run_dir(self.root / ".lab")
        self.assertEqual(list((self.root / "elsewhere").iterdir()), [])

    def test_sanitize_hides_lab_and_repo_paths(self):
        rec = {"cmd": ["/r/n4/.lab/dispatch-1/base/src/x", "/r/n4/y"], "n": 3}
        self.assertEqual(dispatch.sanitize(rec, {"/r/n4/.lab/dispatch-1": "<run>", "/r/n4": "<repo>"}),
                         {"cmd": ["<run>/base/src/x", "<repo>/y"], "n": 3})


class UsageTest(unittest.TestCase):
    def test_unknown_injection_is_usage(self):
        with self.assertRaises(SystemExit) as cm, open(os.devnull, "w") as null:
            stderr, sys.stderr = sys.stderr, null
            try:
                dispatch.main(["--inject", "exit"])
            finally:
                sys.stderr = stderr
        self.assertEqual(cm.exception.code, 2)


class ManifestTest(Scratch):
    def tree(self, name="tree"):
        tree = self.root / name
        (tree / "go").mkdir(parents=True)
        (tree / "go" / "main.go").write_text("package main\n")
        return tree

    def test_manifest_hashes_regular_files(self):
        self.assertEqual(dispatch.manifest(self.tree()), {"go/main.go": dispatch.sha(b"package main\n")})

    def test_manifest_refuses_links_and_specials_before_reading_them(self):
        outside = self.root / "outside"
        outside.write_text("not in the tree\n")
        makers = {"file link": lambda p: p.symlink_to(outside), "directory link": lambda p: p.symlink_to(self.root),
                  "fifo": os.mkfifo}
        for kind, make in makers.items():
            with self.subTest(kind=kind):
                tree = self.tree(kind)
                make(tree / "go" / "entry")
                with deadline(), self.assertRaisesRegex(dispatch.Blocked, "go/entry"):
                    dispatch.manifest(tree)

    def test_manifest_refuses_a_root_that_is_a_link_or_not_a_directory(self):
        tree = self.tree()
        (self.root / "link").symlink_to(tree)
        os.mkfifo(self.root / "fifo")
        for root in (self.root / "link", self.root / "fifo", tree / "go" / "main.go"):
            with self.subTest(root=root.name), deadline(), self.assertRaises(dispatch.Blocked):
                dispatch.manifest(root)


class RunTest(Scratch):
    def test_streams_and_status_are_captured_separately(self):
        r = dispatch.run(["/bin/sh", "-c", "printf out; printf err >&2; exit 3"], {"PATH": "/usr/bin:/bin"}, self.root, 10)
        self.assertEqual((r.status, r.stdout, r.stderr, r.timed_out), (3, b"out", b"err", False))

    def test_a_timeout_kills_the_whole_process_group(self):
        # The background sleep keeps the pipes open: the run returns early only if the group is killed.
        t0 = time.monotonic()
        r = dispatch.run(["/bin/sh", "-c", "sleep 30 & sleep 30"], {"PATH": "/usr/bin:/bin"}, self.root, 1)
        self.assertTrue(r.timed_out)
        self.assertEqual(r.status, -signal.SIGKILL)
        self.assertLess(time.monotonic() - t0, 10)
        self.assertEqual(dispatch.compare(r, r), ["timeout"])


class ExportTest(Scratch):
    def export(self, data):
        with mock.patch.object(dispatch, "git", return_value=data):
            return dispatch.export(Path("/repo"), "c0ffee", self.root)

    def test_regular_entries_are_extracted(self):
        self.assertEqual(self.export(tar_of(("go", tarfile.DIRTYPE), ("go/main.go", tarfile.REGTYPE))),
                         dispatch.sha(tar_of(("go", tarfile.DIRTYPE), ("go/main.go", tarfile.REGTYPE))))
        self.assertEqual((self.root / "go" / "main.go").read_bytes(), b"x\n")

    def test_link_and_special_entries_are_refused_before_extraction(self):
        for kind in (tarfile.SYMTYPE, tarfile.LNKTYPE, tarfile.FIFOTYPE, tarfile.CHRTYPE):
            with self.subTest(kind=kind), self.assertRaisesRegex(dispatch.Blocked, "go/entry"):
                self.export(tar_of(("go/main.go", tarfile.REGTYPE), ("go/entry", kind)))
            self.assertEqual(list(self.root.iterdir()), [])

    def test_an_unreadable_archive_is_blocked(self):
        with self.assertRaisesRegex(dispatch.Blocked, "c0ffee: archive"):
            self.export(b"not a tar archive" * 64)

    def test_extraction_without_the_data_filter_is_blocked(self):
        with mock.patch.dict(tarfile.__dict__):
            del tarfile.data_filter
            with self.assertRaisesRegex(dispatch.Blocked, "data filter"):
                self.export(tar_of(("go/main.go", tarfile.REGTYPE)))
        self.assertEqual(list(self.root.iterdir()), [])


class ReplaySideTest(Scratch):
    """replay_side with git, the export and every process faked: after_test runs as the effect of go test."""

    def side(self, after_test=lambda src, base: None):
        run_dir, go = Path(tempfile.mkdtemp(prefix="run-", dir=self.root)), "/fake/go"
        base, src = run_dir / "baseline", run_dir / "baseline" / "src"

        def export(repo, commit, dest):
            for rel in ("go/main.go", "go/go.mod", "go/go-tool.sh", dispatch.LAUNCHER, dispatch.EXIT_TABLE):
                (dest / rel).parent.mkdir(parents=True, exist_ok=True)
                (dest / rel).write_bytes(TABLE if rel == dispatch.EXIT_TABLE else b"x\n")
            return "archive"

        def run(argv, env, cwd, timeout):
            verb = str(argv[1]) if len(argv) > 1 else ""
            if verb == "build":
                out = Path(argv[argv.index("-o") + 1])
                out.parent.mkdir(parents=True, exist_ok=True)
                out.write_bytes(b"\x7fELF")
            elif verb == "test":
                after_test(src, base)
                return dispatch.Result(0, b"--- PASS: TestCommittedTableIsCurrent\n", b"")
            return dispatch.Result(0, b"ok\n", b"")

        which = {"go": go, "java": f"{dispatch.JDK}/bin/java", "bash": "/bin/bash"}
        inputs = run_dir / "inputs"
        entry = inputs, {"archive_sha256": export(None, None, inputs)}
        with mock.patch.object(dispatch, "run", run), \
                mock.patch.object(dispatch.shutil, "which", lambda t, path=None: which[t]), deadline():
            return dispatch.replay_side("baseline", entry, run_dir, go)

    def test_a_clean_side_passes_every_check(self):
        results, table, facts, checks = self.side()
        self.assertEqual(len(results), 12)
        self.assertEqual(table, TABLE)
        self.assertEqual(facts["test_effects"], {"added": [], "removed": [], "changed": []})
        self.assertIn("baseline: tests left the export unchanged", checks)
        self.assertIn("baseline: tests left no shared link", checks)
        self.assertTrue(all(checks.values()), checks)

    def test_a_file_left_by_the_tests_fails(self):
        _, _, facts, checks = self.side(lambda src, base: (src / "go" / "stray").write_text("x"))
        self.assertEqual(facts["test_effects"]["added"], ["go/stray"])
        self.assertFalse(checks["baseline: tests left the export unchanged"])

    def test_a_shared_link_made_by_the_tests_fails(self):
        for make in (lambda src, base: (base / "cache" / "niagara-tools").mkdir(),
                     lambda src, base: (src / "go" / "bin" / ".n4kit.srchash").write_text("x")):
            with self.subTest(make=make):
                checks = self.side(make)[3]
                self.assertFalse(checks["baseline: tests left no shared link"])
                self.assertTrue(checks["baseline: launcher used the lab binary, no shared link"])

    def test_a_link_or_special_file_left_by_the_tests_is_refused_unread(self):
        outside = self.root / "outside"
        outside.write_text("not in the export\n")
        for make in (lambda src, base: (src / "go" / "entry").symlink_to(outside),
                     lambda src, base: os.mkfifo(src / "go" / "entry")):
            with self.subTest(make=make), self.assertRaisesRegex(dispatch.Blocked, "go/entry"):
                self.side(make)


class MainTest(Scratch):
    """main() with preflight, git and the replay faked: only the exit code, stdout, stderr and record are observed."""

    def main(self, error, at="replay_side"):
        self.run_dir = self.root / "dispatch-x"
        self.run_dir.mkdir(exist_ok=True)
        fakes = {"preflight": mock.Mock(return_value={}), "select_real_go": mock.Mock(return_value="/fake/go"),
                 "git": mock.Mock(return_value=b"c0ffee\n"), "make_run_dir": mock.Mock(return_value=self.run_dir),
                 "export_pair": mock.Mock(return_value={"baseline": None}), "replay_side": mock.Mock()}
        fakes[at].side_effect = error
        out, err = io.StringIO(), io.StringIO()
        with contextlib.ExitStack() as stack:
            stack.enter_context(mock.patch("lab_space.require_space"))
            for name, fake in fakes.items():
                stack.enter_context(mock.patch.object(dispatch, name, fake))
            stack.enter_context(contextlib.redirect_stdout(out))
            stack.enter_context(contextlib.redirect_stderr(err))
            code = dispatch.main([])
        return code, out.getvalue(), err.getvalue()

    def record(self):
        return json.loads((self.run_dir / "record.json").read_text())

    def test_blocked_exits_3_with_a_record(self):
        self.assertEqual(self.main(dispatch.Blocked("no Java 8")), (3, "", "dispatch: BLOCKED: no Java 8\n"))
        self.assertEqual((self.record()["verdict"], self.record()["blocked"]), ("BLOCKED", "no Java 8"))

    def test_infrastructure_errors_exit_3_with_sanitized_evidence(self):
        cases = [
            (PermissionError(13, "Permission denied", "{run}/baseline/src/" + dispatch.LAUNCHER),
             "PermissionError: [Errno 13] Permission denied: '<run>/baseline/src/" + dispatch.LAUNCHER + "'"),
            (OSError(28, "No space left on device", "{run}/candidate/src"),
             "OSError: [Errno 28] No space left on device: '<run>/candidate/src'"),
            (FileNotFoundError(2, "No such file or directory", "{run}/baseline/src/go"),
             "FileNotFoundError: [Errno 2] No such file or directory: '<run>/baseline/src/go'"),
            (tarfile.ReadError("empty file"), "ReadError: empty file"),
            (subprocess.SubprocessError("spawn"), "SubprocessError: spawn"),
        ]
        for error, shown in cases:
            with self.subTest(error=type(error).__name__):
                if isinstance(error, OSError):
                    error.filename = error.filename.format(run=self.root / "dispatch-x")
                self.assertEqual(self.main(error), (3, "", f"dispatch: BLOCKED: {shown}\n"))
                record = self.record()
                self.assertEqual((record["verdict"], record["blocked"]), ("BLOCKED", shown))
                self.assertNotIn(str(self.root), (self.run_dir / "record.json").read_text())

    def test_an_error_before_the_lab_exists_exits_3_without_a_record(self):
        error = FileNotFoundError(2, "No such file or directory", "git")
        self.assertEqual(self.main(error, at="preflight"),
                         (3, "", "dispatch: BLOCKED: FileNotFoundError: [Errno 2] No such file or directory: 'git'\n"))
        self.assertFalse((self.run_dir / "record.json").exists())

    def test_an_unwritable_run_dir_still_exits_3(self):
        self.run_dir = self.root / "dispatch-x"
        self.run_dir.mkdir()
        self.run_dir.chmod(0o500)
        try:
            code, out, err = self.main(dispatch.Blocked("no Java 8"))
        finally:
            self.run_dir.chmod(0o700)
        self.assertEqual((code, out), (3, ""))
        self.assertEqual(err, "dispatch: BLOCKED: no Java 8\ndispatch: record not written: PermissionError: [Errno 13] "
                              "Permission denied: '<run>/record.json'\n")
        self.assertFalse((self.run_dir / "record.json").exists())


class PreflightBranchTest(unittest.TestCase):
    """A real repository: main -> phase 1 of NEXT -> work, and an unrelated line from main."""

    def setUp(self):
        self.repo = Path(tempfile.mkdtemp(prefix="branch-"))
        self.addCleanup(shutil.rmtree, self.repo)
        self.git("init", "-q", "-b", "main")
        self.commit()
        self.git("switch", "-q", "-c", dispatch.BRANCH)
        self.phase1 = self.commit()

    def git(self, *args):
        env = {"PATH": "/usr/bin:/bin", "HOME": str(self.repo), "GIT_CONFIG_NOSYSTEM": "1"}
        return subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@example.com", *args], cwd=self.repo,
                              env=env, check=True, capture_output=True, text=True).stdout.strip()

    def commit(self):
        self.git("commit", "-q", "--allow-empty", "-m", "x")
        return self.git("rev-parse", "HEAD")

    def branch(self):
        with mock.patch.object(dispatch, "PHASE1", self.phase1):
            return dispatch.next_branch(self.repo)

    def test_next_and_a_branch_cut_from_it_are_accepted(self):
        self.assertEqual(dispatch.BRANCH, self.branch())
        self.git("switch", "-q", "-c", "feature/next-anything")
        self.commit()
        self.assertEqual("feature/next-anything", self.branch())

    def test_every_other_checkout_is_blocked(self):
        def blocked(reason):
            with self.assertRaisesRegex(dispatch.Blocked, reason):
                self.branch()
        self.git("switch", "-q", "main")
        blocked("branch is 'main'")
        self.git("switch", "-q", "-c", "feature/unrelated")
        blocked("does not contain NEXT")
        self.git("branch", "-q", "-D", dispatch.BRANCH)
        self.git("switch", "-q", "-c", dispatch.BRANCH)  # the right name on the wrong history
        blocked("does not contain NEXT")
        self.git("branch", "-q", "-f", "main", self.phase1)
        self.git("switch", "-q", "main")  # even when main contains NEXT
        blocked("branch is 'main'")
        self.git("switch", "-q", "--detach", self.phase1)
        blocked("branch is ''")


def scratch_in_lab():
    """TMPDIR names an existing directory inside the lab. Checked on the variable, not with tempfile.gettempdir(),
    which writes a probe file into whatever directory it picks."""
    lab = os.path.join(os.path.dirname(os.path.realpath(__file__)), ".lab")
    tmp = os.environ.get("TMPDIR", "")
    return os.path.isdir(tmp) and os.path.realpath(tmp).startswith(lab + os.sep)


if __name__ == "__main__":
    if not scratch_in_lab():
        print("test_dispatch: TMPDIR must be inside n4-platform/.lab: run it as docs/DISPATCH.md shows", file=sys.stderr)
        sys.exit(2)
    unittest.main()
