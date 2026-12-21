#!/usr/bin/env python3
"""Tests for metrics.py, through its public CLI only (stdin in, stdout/stderr/exit out).

Run: bash n4-platform/.lab/check-VVgsofpO/run /usr/bin/python3 -I -B n4-platform/test_metrics.py
Writes nothing: every case is a subprocess fed from memory. Contract: n4-platform/docs/METRICS.md.
"""
import json
import os
import subprocess
import sys
import unittest

METRICS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "metrics.py")
USAGE = "usage: metrics.py < events.jsonl   (normalized events; see n4-platform/docs/METRICS.md)\n"
SECRET = "SECRET-CONVERSATION-TEXT"


def run(stdin, *args):
    data = stdin if isinstance(stdin, bytes) else stdin.encode()
    p = subprocess.run([sys.executable, "-I", "-B", METRICS, *args], input=data, capture_output=True, timeout=30)
    return p.returncode, p.stdout.decode(), p.stderr.decode()


def usage(i, o, cr, cw, total, reasoning=None):
    u = {"input": i, "output": o, "cacheRead": cr, "cacheWrite": cw, "totalTokens": total}
    if reasoning is not None:
        u["reasoning"] = reasoning
    return u


def call(cid, request="r1", role="main", stop="stop", use=None, cost=0.01):
    return {"event": "model_call", "id": cid, "request": request, "role": role, "stop": stop,
            "usage": usage(1, 1, 0, 0, 2, 0) if use is None else use, "cost": cost}


def jsonl(*events):
    return "".join(json.dumps(e) + "\n" for e in events)


def padded(size):
    """One valid model_call line of exactly `size` UTF-8 bytes, newline excluded."""
    line = json.dumps(call("c1"))
    return line[:-1] + " " * (size - len(line.encode())) + "}\n"


def agg(calls, errors, i, o, cr, cw, reasoning, total, cost):
    return {"calls": calls, "errors": errors, "input": i, "output": o, "cacheRead": cr, "cacheWrite": cw,
            "reasoning": reasoning, "totalTokens": total, "cost": cost}


class Report(unittest.TestCase):
    def report(self, stdin):
        code, out, err = run(stdin)
        self.assertEqual((code, err), (0, ""))
        return json.loads(out)

    def test_aggregates_by_request_and_role_counting_total_tokens_once(self):
        events = jsonl(
            call("c1", stop="error", use=usage(100, 0, 0, 0, 100, 0), cost=0.1),
            call("c2", role="retry", use=usage(10, 50, 1000, 200, 1260, 20), cost=0.2),
            call("c3", role="compaction", use=usage(300, 40, 0, 0, 340, 0), cost=0.05),
            call("c4", role="child", stop="toolUse", use=usage(5, 5, 0, 0, 10, 0), cost=0.01),
            call("c5", request="r2", use=usage(1, 2, 3, 4, 10, 1), cost=0.3))
        r1 = {"main": agg(1, 1, 100, 0, 0, 0, 0, 100, 0.1), "retry": agg(1, 0, 10, 50, 1000, 200, 20, 1260, 0.2),
              "compaction": agg(1, 0, 300, 40, 0, 0, 0, 340, 0.05), "child": agg(1, 0, 5, 5, 0, 0, 0, 10, 0.01)}
        self.assertEqual(self.report(events), {
            "schema": "n4-metrics/1", "elapsed_ns": None,
            # totalTokens is the sum of the reported totals: reasoning (in output) and cache are not added again
            "totals": agg(5, 1, 416, 97, 1003, 204, 21, 1720, 0.66),
            "by_role": {"main": agg(2, 1, 101, 2, 3, 4, 1, 110, 0.4), "retry": r1["retry"],
                        "compaction": r1["compaction"], "child": r1["child"]},
            "by_request": {"r1": {"totals": agg(4, 1, 415, 95, 1000, 200, 20, 1710, 0.36), "by_role": r1},
                           "r2": {"totals": agg(1, 0, 1, 2, 3, 4, 1, 10, 0.3),
                                  "by_role": {"main": agg(1, 0, 1, 2, 3, 4, 1, 10, 0.3)}}}})

    def test_a_cost_keeps_every_digit_it_was_given(self):
        given = "0.1234567890123456789"
        code, out, err = run(jsonl(call("c1")).replace('"cost": 0.01', '"cost": ' + given))
        self.assertEqual((code, err), (0, ""))
        self.assertEqual(4, out.count(f'"cost": {given}'))  # totals, by role, by request, by request and role

    def test_unknown_usage_cost_or_reasoning_stays_null(self):
        rep = self.report(jsonl(call("c1", use=None, cost=None) | {"usage": None},
                                call("c2", request="r2", use=usage(1, 2, 3, 4, 10), cost=0.5)))
        self.assertEqual(rep["by_request"]["r1"]["totals"], agg(1, 0, None, None, None, None, None, None, None))
        self.assertEqual(rep["by_request"]["r2"]["totals"], agg(1, 0, 1, 2, 3, 4, None, 10, 0.5))
        self.assertEqual(rep["totals"], agg(2, 0, None, None, None, None, None, None, None))

    def test_empty_input_and_monotonic_batch(self):
        self.assertEqual(self.report(""), {"schema": "n4-metrics/1", "elapsed_ns": None, "by_role": {},
                                           "by_request": {}, "totals": agg(0, 0, 0, 0, 0, 0, 0, 0, 0.0)})
        batch = {"event": "batch", "start_ns": 1000, "end_ns": 3500}
        self.assertEqual(self.report(jsonl(call("c1"), batch))["elapsed_ns"], 2500)


class Rejects(unittest.TestCase):
    """Fail closed: exit 1, empty stdout, one fixed stderr line that never echoes the input."""
    CASES = {
        "extra field": (jsonl(call("c1") | {"prompt": SECRET}), "line 1: unexpected or missing field"),
        "extra usage field": (jsonl(call("c1", use=usage(1, 1, 0, 0, 2) | {"content": SECRET})),
                              "line 1: unexpected or missing field"),
        "missing field": (jsonl({k: v for k, v in call("c1").items() if k != "stop"}),
                          "line 1: unexpected or missing field"),
        "duplicate id": (jsonl(call("c1"), call("c1", request="r2")), "line 2: duplicate id"),
        "pending call": (jsonl(call("c1", stop="pending")), "line 1: call not completed"),
        "reasoning over output": (jsonl(call("c1", use=usage(1, 1, 0, 0, 2, 2))), "line 1: reasoning exceeds output"),
        "payload as id": (jsonl(call(SECRET + " with spaces")), "line 1: invalid value"),
        "unknown role": (jsonl(call("c1", role=SECRET)), "line 1: invalid value"),
        "bool count": (jsonl(call("c1", use=usage(True, 1, 0, 0, 2))), "line 1: invalid value"),
        "negative cost": (jsonl(call("c1", cost=-1)), "line 1: invalid value"),
        "NaN": ('{"event": "model_call", "cost": NaN}\n', "line 1: not valid JSON"),
        "duplicate key": ('{"event": "batch", "event": "batch"}\n', "line 1: duplicate key"),
        "blank line": (jsonl(call("c1")) + "\n" + jsonl(call("c2")), "line 2: not valid JSON"),
        "unknown event": (jsonl({"event": "message", "text": SECRET}), "line 1: unknown event"),
        "duplicate batch": (jsonl(*[{"event": "batch", "start_ns": 1, "end_ns": 2}] * 2), "line 2: duplicate batch"),
        "batch backwards": (jsonl({"event": "batch", "start_ns": 5, "end_ns": 4}), "line 1: batch ends before it starts"),
        "not UTF-8": (b'{"event": "\xff"}\n', "input is not UTF-8"),
        # 2,113 characters but 4,213 UTF-8 bytes: the limit counts bytes
        "multibyte line over 4096 bytes": ('{"event": "' + "é" * 2100 + '"}\n', "line 1: line too long"),
        "line of 4097 bytes": (padded(4097), "line 1: line too long"),
        # deep nesting inside 4096 bytes (RecursionError on interpreters with a low C recursion limit)
        "deep nesting": ('{"event": ' + "[" * 2040 + "]" * 2040 + "}\n", "line 1: not valid JSON"),
        "brackets inside a string do not nest": (jsonl(call("[" * 40)), "line 1: invalid value"),
        "unclosed nesting": ("[" * 4096 + "\n", "line 1: not valid JSON"),
        # an exponent decimal cannot represent (decimal.InvalidOperation)
        "extreme exponent": (jsonl(call("c1")).replace('"cost": 0.01', '"cost": 1e1000000000000000000'),
                             "line 1: not valid JSON"),
    }

    def test_rejections(self):
        for name, (stdin, reason) in self.CASES.items():
            with self.subTest(name):
                self.assertEqual(run(stdin), (1, "", f"metrics: {reason}\n"))


class Limits(unittest.TestCase):
    def test_line_of_exactly_4096_bytes_is_accepted(self):
        code, out, err = run(padded(4096))
        self.assertEqual((code, err, json.loads(out)["totals"]["calls"]), (0, "", 1))


class Cli(unittest.TestCase):
    def test_help_and_usage_errors(self):
        self.assertEqual(run("", "--help"), (0, USAGE, ""))
        self.assertEqual(run("", "-h"), (0, USAGE, ""))
        self.assertEqual(run(jsonl(call("c1")), "--session", "file.jsonl"), (2, "", USAGE))


if __name__ == "__main__":
    unittest.main()
