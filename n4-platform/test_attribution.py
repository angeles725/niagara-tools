#!/usr/bin/env python3
"""Tests for attribution.py, through its public CLI only (stdin in, stdout/stderr/exit out).

Run: bash n4-platform/.lab/check-VVgsofpO/run /usr/bin/python3 -I -B n4-platform/test_attribution.py
Writes nothing: every case is a subprocess fed from memory. Contract: n4-platform/docs/ATTRIBUTION.md.
"""
import json
import os
import subprocess
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
USAGE = "usage: attribution.py < events.jsonl   (sanitized metadata; see n4-platform/docs/ATTRIBUTION.md)\n"
SECRET = "SECRET-CONVERSATION-TEXT"


def run(stdin, *args, tool="attribution.py"):
    data = stdin if isinstance(stdin, bytes) else stdin.encode()
    p = subprocess.run([sys.executable, "-I", "-B", os.path.join(HERE, tool), *args], input=data,
                       capture_output=True, timeout=30)
    return p.returncode, p.stdout.decode(), p.stderr.decode()


def use(i, o, total):
    return {"input": i, "output": o, "cacheRead": 0, "cacheWrite": 0, "totalTokens": total, "reasoning": 0}


def call(cid, request="r1", role="main", stop="stop", usage=None, cost=0.1, model="m1", provider="p1"):
    return {"event": "model_call", "id": cid, "request": request, "role": role, "stop": stop,
            "usage": use(1, 1, 2) if usage is None else usage, "cost": cost, "model": model, "provider": provider}


def start(request, t_ns=None):
    return {"event": "request_start", "request": request, "t_ns": t_ns}


def settle(request, calls=None, total=None, t_ns=None):
    return {"event": "request_settled", "request": request, "calls": calls, "totalTokens": total, "t_ns": t_ns}


def jsonl(*events):
    return "".join(json.dumps(e) + "\n" for e in events)


def field(expected, observed, status):
    return {"expected": expected, "observed": observed, "status": status}


def req(status, elapsed, calls, total):
    return {"status": status, "elapsed_ns": elapsed, "calls": calls, "totalTokens": total}


def metrics_of(*events):
    """What the unchanged metrics.py reports for the same calls without the attribution metadata."""
    strip = [{k: v for k, v in e.items() if k not in ("model", "provider")} for e in events
             if e["event"] in ("model_call", "batch")]
    code, out, err = run(jsonl(*strip), tool="metrics.py")
    assert (code, err) == (0, ""), err
    return json.loads(out)


class Report(unittest.TestCase):
    def report(self, *events):
        code, out, err = run(jsonl(*events))
        self.assertEqual((code, err), (0, ""))
        return json.loads(out)

    def test_interleaved_requests_attribute_roles_and_reconcile_at_settlement(self):
        events = [start("r1", 100), start("r2", 150),
                  call("c1", stop="error", usage=use(100, 0, 100)), call("c2", request="r2"),
                  call("c3", role="retry", usage=use(10, 5, 15), model="m2"),
                  call("c4", role="child", usage=use(5, 5, 10), provider="p2"),
                  settle("r2", calls=1, total=2, t_ns=400),
                  call("c5", role="compaction", usage=use(30, 4, 34), cost=None),
                  settle("r1", calls=4, total=159, t_ns=1100), {"event": "batch", "start_ns": 50, "end_ns": 1200}]
        rep = self.report(*events)
        self.assertEqual(rep["schema"], "n4-attribution/1")
        self.assertEqual(rep["metrics"], metrics_of(*events))  # the existing aggregates, unchanged
        self.assertEqual(rep["requests"], {
            "r1": req("match", 1000, field(4, 4, "match"), field(159, 159, "match")),
            "r2": req("match", 250, field(1, 1, "match"), field(2, 2, "match"))})
        m1 = {"calls": 3, "errors": 1, "input": 131, "output": 5, "cacheRead": 0, "cacheWrite": 0, "reasoning": 0,
              "totalTokens": 136, "cost": None}
        self.assertEqual(rep["by_model"]["p1"]["m1"], m1)
        self.assertEqual(sorted((p, m, a["calls"]) for p, ms in rep["by_model"].items() for m, a in ms.items()),
                         [("p1", "m1", 3), ("p1", "m2", 1), ("p2", "m1", 1)])

    def test_missing_data_is_unknown_never_zero(self):
        rep = self.report(start("r1"), call("c1"), settle("r1", calls=2),
                          start("r2", 9), call("c2", request="r2", usage=None) | {"usage": None},
                          settle("r2", calls=1, total=5, t_ns=20),
                          start("r3", 5), call("c3", request="r3"),
                          start("r4"), settle("r4", calls=0, total=0))
        self.assertEqual(rep["requests"], {
            "r1": req("mismatch", None, field(2, 1, "mismatch"), field(None, 2, "unknown")),
            "r2": req("unknown", 11, field(1, 1, "match"), field(5, None, "unknown")),
            "r3": req("unsettled", None, field(None, 1, "unknown"), field(None, 2, "unknown")),
            "r4": req("match", None, field(0, 0, "match"), field(0, 0, "match"))})

    def test_a_cost_keeps_every_digit_it_was_given(self):
        given = "0.1234567890123456789"
        code, out, err = run(jsonl(start("r1"), call("c1")).replace('"cost": 0.1', '"cost": ' + given))
        self.assertEqual((code, err), (0, ""))
        self.assertIn(f'"cost": {given}', out)
        self.assertNotIn('"cost": 0.12345678901234568', out)

    def test_output_is_deterministic_and_sorted(self):
        stdin = jsonl(start("r2"), start("r1"), call("b", request="r2"), call("a"))
        first = run(stdin)
        self.assertEqual(first, run(stdin))
        self.assertEqual(first[1], json.dumps(json.loads(first[1]), indent=2, sort_keys=True) + "\n")


class Rejects(unittest.TestCase):
    """Fail closed: exit 1, empty stdout, one fixed stderr line that never echoes the input."""
    CASES = {
        "mirrored call under another request": (
            jsonl(start("r1"), start("r2"), call("c1", request="r2"), call("c1", role="child")),
            "line 4: duplicate id"),
        "call before request start": (jsonl(call("c1")), "line 1: call before request start"),
        "call after settlement": (jsonl(start("r1"), settle("r1"), call("c1")),
                                  "line 3: call after request settlement"),
        "settlement before start": (jsonl(settle("r1")), "line 1: settlement before request start"),
        "double settlement": (jsonl(start("r1"), settle("r1"), settle("r1", calls=0)), "line 3: double settlement"),
        "duplicate request start": (jsonl(start("r1"), start("r1")), "line 2: duplicate request start"),
        "request ends before it starts": (jsonl(start("r1", 9), settle("r1", t_ns=8)),
                                          "line 2: request ends before it starts"),
        "pending call": (jsonl(start("r1"), call("c1", stop="pending")), "line 2: call not completed"),
        "message text field": (jsonl(start("r1"), call("c1") | {"text": SECRET}),
                               "line 2: unexpected or missing field"),
        "missing model": (jsonl(start("r1"), {k: v for k, v in call("c1").items() if k != "model"}),
                          "line 2: unexpected or missing field"),
        "text as model": (jsonl(start("r1"), call("c1", model=SECRET + " says hi")), "line 2: invalid value"),
        "text as request": (jsonl(start(SECRET + " ?")), "line 1: invalid value"),
        "settlement text count": (jsonl(start("r1"), settle("r1", calls=SECRET)), "line 2: invalid value"),
        "negative underflow": (jsonl(start("r1"), call("c1")).replace('"cost": 0.1', '"cost": -1e-999'),
                               "line 2: invalid value"),
        "over cost limit": (jsonl(start("r1"), call("c1")).replace('"cost": 0.1', '"cost": 1000000.00000000001'),
                            "line 2: invalid value"),
        "bool total": (jsonl(start("r1"), settle("r1", total=True)), "line 2: invalid value"),
        "unknown event": (jsonl({"event": "message", "text": SECRET}), "line 1: unknown event"),
        "role from text": (jsonl(start("r1"), call("c1", role=SECRET)), "line 2: invalid value"),
        "not UTF-8": (b'{"event": "\xff"}\n', "input is not UTF-8"),
        "too large": ("x" * ((1 << 20) + 1), "input too large"),
    }

    def test_rejections_never_echo_input(self):
        for name, (stdin, reason) in self.CASES.items():
            with self.subTest(name):
                result = run(stdin)
                self.assertEqual(result, (1, "", f"attribution: {reason}\n"))
                self.assertNotIn(SECRET, result[1] + result[2])  # canary


class Cli(unittest.TestCase):
    def test_help_and_usage_errors(self):
        self.assertEqual(run("", "--help"), (0, USAGE, ""))
        self.assertEqual(run("", "-h"), (0, USAGE, ""))
        self.assertEqual(run("", "--session", "file.jsonl"), (2, "", USAGE))


if __name__ == "__main__":
    unittest.main()
