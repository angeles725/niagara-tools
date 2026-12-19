#!/usr/bin/env python3
"""Focused tests for dispatch.py: the comparator, its negative control and the isolation guards.

Run: python3 -I -B n4-platform/test_dispatch.py   (no Go build, no git, no lab write; scratch lives in the system temp dir)
"""
import os
import sys
import tempfile
import unittest
from pathlib import Path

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


class IsolationTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(os.path.realpath(self.tmp.name))

    def tearDown(self):
        self.tmp.cleanup()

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


if __name__ == "__main__":
    unittest.main()
