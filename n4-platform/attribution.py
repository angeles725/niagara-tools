#!/usr/bin/env python3
"""Offline attribution and reconciliation of pre-sanitized model-call metadata.

Reads allowlisted JSON Lines from stdin and writes one JSON report to stdout. Calls are validated and summed by the
unchanged metrics.py; this adds explicit request boundaries, a lifecycle check, a model/provider breakdown and a
reconciliation at settlement. It reads no file other than metrics.py, no environment variable, session or network,
and an error names a line and a fixed reason, never input content. Contract: n4-platform/docs/ATTRIBUTION.md.
Exits: 0 report · 1 rejected input (stdout empty) · 2 usage.
"""
from decimal import Decimal
import importlib.util
import json
import os
import sys

_spec = importlib.util.spec_from_file_location("metrics", os.path.join(os.path.dirname(os.path.abspath(__file__)),
                                                                       "metrics.py"))
m = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(m)

SCHEMA = "n4-attribution/1"
CALL_FIELDS = m.CALL_FIELDS | {"model", "provider"}
START_FIELDS = {"event", "request", "t_ns"}
SETTLE_FIELDS = {"event", "request", "calls", "totalTokens", "t_ns"}
USAGE_TEXT = "usage: attribution.py < events.jsonl   (sanitized metadata; see n4-platform/docs/ATTRIBUTION.md)\n"
Rejected = m.Rejected


def _load(raw):
    """metrics.py's own line guards and strict JSON hooks, reused as they are."""
    if len(raw.encode("utf-8")) > m.MAX_LINE:
        raise Rejected("line too long")
    if m._too_deep(raw):
        raise Rejected("not valid JSON")
    try:
        return json.loads(raw, object_pairs_hook=m._pairs, parse_float=m._decimal, parse_constant=m._constant)
    except (ValueError, RecursionError):
        raise Rejected("not valid JSON") from None


def _optional(v, limit):
    return v is None or m._int(v, limit)


def _boundary(ev, fields, requests):
    m._fields(ev, fields)
    r = ev["request"]
    if not (isinstance(r, str) and m.TOKEN.fullmatch(r) and _optional(ev["t_ns"], m.MAX_NS)
            and all(_optional(ev.get(k), m.MAX_COUNT) for k in ("calls", "totalTokens"))):
        raise Rejected("invalid value")
    return r, requests.get(r)


def step(raw, seen, state, requests, by_model, projected):
    ev = _load(raw)
    kind = ev.get("event") if isinstance(ev, dict) else None
    if kind == "batch":
        m.parse(raw, seen, state)
        projected.append(raw)
    elif kind == "request_start":
        r, req = _boundary(ev, START_FIELDS, requests)
        if req is not None:
            raise Rejected("duplicate request start")
        requests[r] = {"start": ev["t_ns"], "calls": 0, "tokens": 0, "settled": None}
    elif kind == "request_settled":
        r, req = _boundary(ev, SETTLE_FIELDS, requests)
        if req is None:
            raise Rejected("settlement before request start")
        if req["settled"] is not None:
            raise Rejected("double settlement")
        if None not in (req["start"], ev["t_ns"]) and ev["t_ns"] < req["start"]:
            raise Rejected("request ends before it starts")
        req["settled"] = ev
    elif kind == "model_call":
        m._fields(ev, CALL_FIELDS)
        if not all(isinstance(ev[k], str) and m.TOKEN.fullmatch(ev[k]) for k in ("model", "provider")):
            raise Rejected("invalid value")
        # Preserve decimal bounds until metrics.parse validates the original amount.
        # A binary float could round a negative amount to -0.0 or hide an overrun.
        cost = ev["cost"]
        if cost is not None and type(cost) not in (int, Decimal):
            raise Rejected("invalid value")
        amount = "null" if cost is None else str(cost)
        fields = {k: ev[k] for k in m.CALL_FIELDS if k != "cost"}
        line = json.dumps(fields, separators=(",", ":"), default=float)[:-1] + ',"cost":' + amount + '}'
        rec = m.parse(line, seen, state)  # every call rule, including duplicate id across requests and roles
        req = requests.get(rec["request"])
        if req is None:
            raise Rejected("call before request start")
        if req["settled"] is not None:
            raise Rejected("call after request settlement")
        req["calls"] += 1
        tokens = rec["totalTokens"]
        req["tokens"] = None if req["tokens"] is None or tokens is None else req["tokens"] + tokens
        m.add(by_model.setdefault(ev["provider"], {}).setdefault(ev["model"], m.empty()), rec)
        projected.append(line)
    else:
        raise Rejected("unknown event")


def _field(expected, observed):
    status = "unknown" if None in (expected, observed) else ("match" if expected == observed else "mismatch")
    return {"expected": expected, "observed": observed, "status": status}


def reconcile(req):
    done = req["settled"] or {}
    out = {"calls": _field(done.get("calls"), req["calls"]),
           "totalTokens": _field(done.get("totalTokens"), req["tokens"]),
           "elapsed_ns": None if None in (req["start"], done.get("t_ns")) else done["t_ns"] - req["start"]}
    statuses = {out["calls"]["status"], out["totalTokens"]["status"]}
    out["status"] = ("unsettled" if not done else "mismatch" if "mismatch" in statuses
                     else "unknown" if "unknown" in statuses else "match")
    return out


def build(data):
    if len(data) > m.MAX_INPUT:
        raise Rejected("input too large")
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        raise Rejected("input is not UTF-8") from None
    lines = text[:-1].split("\n") if text.endswith("\n") else (text.split("\n") if text else [])
    seen, state, requests, by_model, projected = set(), {"elapsed_ns": None}, {}, {}, []
    for n, raw in enumerate(lines, 1):
        try:
            step(raw, seen, state, requests, by_model, projected)
        except Rejected as e:
            raise Rejected(f"line {n}: {e}") from None
    report = m.build("".join(line + "\n" for line in projected).encode("utf-8"))
    return {"schema": SCHEMA, "metrics": report, "by_model": by_model,
            "requests": {r: reconcile(req) for r, req in requests.items()}}


def main(argv, stdin, out, err):
    if argv in (["-h"], ["--help"]):
        out.write(USAGE_TEXT)
        return 0
    if argv:
        err.write(USAGE_TEXT)
        return 2
    try:
        report = build(stdin.read(m.MAX_INPUT + 1))
    except Rejected as e:
        err.write(f"attribution: {e}\n")
        return 1
    out.write(json.dumps(report, indent=2, sort_keys=True, default=float) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:], sys.stdin.buffer, sys.stdout, sys.stderr))
