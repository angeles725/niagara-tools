#!/usr/bin/env python3
"""Offline, metrics-only aggregation of normalized model-call events.

Reads allowlisted JSON Lines from stdin and writes one JSON report to stdout. It reads no file, environment variable,
session or network, and an error names a line and a fixed reason, never input content.
Input contract, the mapping from Pi's public events and the limits: n4-platform/docs/METRICS.md.
Exits: 0 report · 1 rejected input (stdout empty) · 2 usage.
"""
import json
import re
import sys
from decimal import Decimal, InvalidOperation

SCHEMA = "n4-metrics/1"
MAX_INPUT, MAX_LINE, MAX_DEPTH = 1 << 20, 4096, 16  # line size in UTF-8 bytes; the schema nests 2 deep
ROLES = {"main", "retry", "compaction", "child"}
STOPS = {"stop", "length", "toolUse", "error", "aborted", "deferred"}  # Pi's terminal stopReason values
FAILED = {"error", "aborted"}
TOKEN = re.compile(r"[A-Za-z0-9._:-]{1,64}")  # short ids; they can still spell words: send synthetic ids
CALL_FIELDS = {"event", "id", "request", "role", "stop", "usage", "cost"}
BATCH_FIELDS = {"event", "start_ns", "end_ns"}
USAGE_REQUIRED = {"input", "output", "cacheRead", "cacheWrite", "totalTokens"}
USAGE_FIELDS = USAGE_REQUIRED | {"reasoning"}
TOKENS = ("input", "output", "cacheRead", "cacheWrite", "reasoning", "totalTokens")
MAX_COUNT, MAX_NS, MAX_COST = 1 << 53, 1 << 63, Decimal(10) ** 6
USAGE_TEXT = "usage: metrics.py < events.jsonl   (normalized events; see n4-platform/docs/METRICS.md)\n"


class Rejected(Exception):
    pass


def _pairs(pairs):
    if len({k for k, _ in pairs}) != len(pairs):
        raise Rejected("duplicate key")
    return dict(pairs)


def _constant(_name):
    raise Rejected("not valid JSON")


def _decimal(text):
    try:
        return Decimal(text)
    except InvalidOperation:  # an exponent decimal cannot represent
        raise Rejected("not valid JSON") from None


def _too_deep(raw):
    """Bracket depth outside strings, checked before parsing so no interpreter recursion limit is reached."""
    depth, in_str, esc = 0, False, False
    for ch in raw:
        if in_str:
            esc, in_str = (False, True) if esc else (ch == "\\", ch != '"')
        elif ch == '"':
            in_str = True
        elif ch in "[{":
            depth += 1
            if depth > MAX_DEPTH:
                return True
        elif ch in "]}":
            depth -= 1
    return False


def _int(v, limit):
    return type(v) is int and 0 <= v < limit


def _fields(obj, required, allowed=None):
    if not isinstance(obj, dict) or not required <= set(obj) <= (allowed or required):
        raise Rejected("unexpected or missing field")


def _usage(u):
    """Pi Usage, normalized: totalTokens is taken as reported, never rebuilt from its parts."""
    if u is None:
        return dict.fromkeys(TOKENS)
    _fields(u, USAGE_REQUIRED, USAGE_FIELDS)
    if not all(_int(v, MAX_COUNT) for v in u.values()):
        raise Rejected("invalid value")
    if u.get("reasoning", 0) > u["output"]:
        raise Rejected("reasoning exceeds output")  # reasoning is a subset of output
    return {k: u.get(k) for k in TOKENS}  # an absent reasoning is unknown, not zero


def parse(raw, seen, state):
    """One line: a completed call record, or None for the batch event."""
    if len(raw.encode("utf-8")) > MAX_LINE:
        raise Rejected("line too long")
    if _too_deep(raw):
        raise Rejected("not valid JSON")
    try:
        ev = json.loads(raw, object_pairs_hook=_pairs, parse_float=_decimal, parse_constant=_constant)
    except (ValueError, RecursionError):
        raise Rejected("not valid JSON") from None
    kind = ev.get("event") if isinstance(ev, dict) else None
    if kind == "batch":
        _fields(ev, BATCH_FIELDS)
        if not (_int(ev["start_ns"], MAX_NS) and _int(ev["end_ns"], MAX_NS)):
            raise Rejected("invalid value")
        if state["elapsed_ns"] is not None:
            raise Rejected("duplicate batch")
        if ev["end_ns"] < ev["start_ns"]:
            raise Rejected("batch ends before it starts")
        state["elapsed_ns"] = ev["end_ns"] - ev["start_ns"]
        return None
    if kind != "model_call":
        raise Rejected("unknown event")
    _fields(ev, CALL_FIELDS)
    words = [ev[k] for k in ("id", "request", "role", "stop")]
    cost = ev["cost"]
    if (not all(isinstance(w, str) for w in words) or not (TOKEN.fullmatch(ev["id"]) and TOKEN.fullmatch(ev["request"]))
            or ev["role"] not in ROLES or ev["stop"] not in STOPS | {"pending"}
            or not (cost is None or (type(cost) in (int, Decimal) and 0 <= cost <= MAX_COST))):
        raise Rejected("invalid value")
    if ev["stop"] == "pending":
        raise Rejected("call not completed")
    rec = _usage(ev["usage"])
    if ev["id"] in seen:
        raise Rejected("duplicate id")
    seen.add(ev["id"])
    rec.update(request=ev["request"], role=ev["role"], failed=int(ev["stop"] in FAILED), cost=cost)
    return rec


def empty():
    return {"calls": 0, "errors": 0, "cost": Decimal(0), **dict.fromkeys(TOKENS, 0)}


def add(acc, rec):
    acc["calls"] += 1
    acc["errors"] += rec["failed"]
    for k in (*TOKENS, "cost"):
        acc[k] = None if acc[k] is None or rec[k] is None else acc[k] + rec[k]  # unknown absorbs


def build(data):
    if len(data) > MAX_INPUT:
        raise Rejected("input too large")
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        raise Rejected("input is not UTF-8") from None
    lines = text[:-1].split("\n") if text.endswith("\n") else (text.split("\n") if text else [])
    seen, state = set(), {"elapsed_ns": None}
    totals, by_role, by_request = empty(), {}, {}
    for n, raw in enumerate(lines, 1):
        try:
            rec = parse(raw, seen, state)
        except Rejected as e:
            raise Rejected(f"line {n}: {e}") from None
        if rec is None:
            continue
        req = by_request.setdefault(rec["request"], {"totals": empty(), "by_role": {}})
        for acc in (totals, by_role.setdefault(rec["role"], empty()), req["totals"],
                    req["by_role"].setdefault(rec["role"], empty())):
            add(acc, rec)
    return {"schema": SCHEMA, "totals": totals, "by_role": by_role, "by_request": by_request,
            "elapsed_ns": state["elapsed_ns"]}


def dumps(report):
    """The report as JSON; a Decimal keeps every digit, where a float would round it."""
    text = json.dumps(report, indent=2, sort_keys=True, default=lambda d: f"\0{d}\0")  # no input text holds NUL
    return re.sub(r'"\\u0000([^"\\]*)\\u0000"', r"\1", text) + "\n"


def main(argv, stdin, out, err):
    if argv in (["-h"], ["--help"]):
        out.write(USAGE_TEXT)
        return 0
    if argv:
        err.write(USAGE_TEXT)
        return 2
    try:
        report = build(stdin.read(MAX_INPUT + 1))
    except Rejected as e:
        err.write(f"metrics: {e}\n")
        return 1
    out.write(dumps(report))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:], sys.stdin.buffer, sys.stdout, sys.stderr))
