#!/usr/bin/env python3
"""Offline, sanitized summary of a Niagara station or Workbench console capture.

Reads the console bytes from stdin and writes one JSON report to stdout made only of fixed labels, counts and line
numbers: no message text, logger name, path, address or stack frame is ever echoed. It reads no file, environment
variable, station or network. It complements triage-console, which prints messages; it does not replace it.
Contract, patterns and limits: n4-platform/docs/CONSOLE-SUMMARY.md.
Exits: 0 report · 1 rejected input (stdout empty) · 2 usage.
"""
import json
import re
import sys

SCHEMA = "n4-console-summary/1"
MAX_INPUT, MAX_LINES, MAX_LINE, MAX_LIST = 8 << 20, 200_000, 16384, 200  # line size in bytes, without the EOL
SOURCES = ("station", "workbench")
USAGE_TEXT = ("usage: console_summary.py --source station|workbench < console.txt"
              "   (see n4-platform/docs/CONSOLE-SUMMARY.md)\n")
# java.util.logging SimpleFormatter level names as the console prints them (English and the es bundle), plus the
# WARN, ERROR and FATAL tokens other loggers use. Matching is exact and case-sensitive.
LEVELS = {"INFO": "info", "INFORMACIÓN": "info", "WARNING": "warning", "WARN": "warning", "ADVERTENCIA": "warning",
          "SEVERE": "error", "GRAVE": "error", "ERROR": "error", "FATAL": "error",
          "CONFIG": "fine", "FINE": "fine", "FINER": "fine", "FINEST": "fine", "CONFIGURAR": "fine",
          "DETALLADO": "fine", "MUY DETALLADO": "fine", "MÁS DETALLADO": "fine"}
_ALT = "|".join(sorted(map(re.escape, LEVELS), key=len, reverse=True))
HEADER_LIKE = re.compile(rf"({_ALT}) \[")
HEADER = re.compile(rf"({_ALT}) \[[^\[\]]{{1,64}}\]\[([^\[\]\s]{{1,128}})\](?: (.*))?")
NRE_HEADER = re.compile(rf"({_ALT}) \[(nre)\](?: (.*))?")  # the launcher's own lines: no timestamp, logger nre only
# A method ends before the first parenthesis; never retry each '(' as a possible delimiter.
FRAME = re.compile(r"\s+at [^\s()]+\(.*\)\s*|\s*at [\w$.<>/]+\(.*\)\s*")
CAUSE = re.compile(r"\s*(?:Caused by|Suppressed): \S.*")
MORE = re.compile(r"\s*\.\.\. \d+ (?:more|common frames omitted)\s*")
THROWABLE = re.compile(r"\s*[A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)+(?:Exception|Error|Throwable)(?::.*)?")
CONTROL = re.compile(r"[\x00-\x08\x0a-\x1f\x7f]")
SIGNATURE = re.compile(r"(?i)could not validate certificate path|\bunsigned\b|\bnot signed\b"
                       r"|\bsignature\b.*\b(?:invalid|missing|failed|not (?:valid|verified|trusted))\b")
BACNET_TIMEOUT = re.compile(r"(?i)\btimed out\b|\btimeout\b")
MARKERS = {  # (startup, shutdown), matched on the message of a header line only
    "station": (re.compile(r"(?i)\bstation started\b"),
                re.compile(r"(?i)\b(?:station stopped|stopping station|station shutdown|shutting down)\b")),
    "workbench": (re.compile(r"(?i)\bworkbench (?:started|ready)\b"),
                  re.compile(r"(?i)\b(?:workbench (?:exiting|closing|stopped)|shutting down)\b")),
}


class Rejected(Exception):
    pass


class Item:
    """A count and its first MAX_LIST line numbers."""

    def __init__(self):
        self.count, self.lines = 0, []

    def add(self, n):
        self.count += 1
        if len(self.lines) < MAX_LIST:
            self.lines.append(n)

    def report(self):
        return {"count": self.count, "lines": self.lines, "truncated": self.count > len(self.lines)}


def decode(raw, n, used):
    if len(raw) > MAX_LINE:
        raise Rejected(f"line {n}: line too long")
    try:
        text = raw.decode("utf-8")
        if not raw.isascii():
            used.add("utf-8")
    except UnicodeDecodeError:
        try:
            text = raw.decode("cp1252")
        except UnicodeDecodeError:
            raise Rejected(f"line {n}: undecodable") from None
        used.add("cp1252")
    if n == 1 and text.startswith("\ufeff"):
        text = text[1:]
    if CONTROL.search(text):
        raise Rejected(f"line {n}: control character")
    return text


def build(data, source):
    if len(data) > MAX_INPUT:
        raise Rejected("input too large")
    if not data:
        raise Rejected("empty input")
    raws = (data[:-1] if data.endswith(b"\n") else data).split(b"\n")
    if len(raws) > MAX_LINES:
        raise Rejected("too many lines")
    start_re, stop_re = MARKERS[source]
    levels = {k: Item() for k in ("info", "warning", "error", "fine")}
    traces, unknown, signature, bacnet, starts, stops = (Item() for _ in range(6))
    counts = {"headers": 0, "continuations": 0, "blank": 0, "frames": 0, "causes": 0}
    used, block, last = set(), None, "none"  # block: [header line, trace counted] of the open header
    for n, raw in enumerate(raws, 1):
        text = decode(raw[:-1] if raw.endswith(b"\r") else raw, n, used)
        m = HEADER.fullmatch(text) or NRE_HEADER.fullmatch(text)
        if m:
            level, tag, msg = m.group(1), m.group(2), m.group(3) or ""
            counts["headers"] += 1
            levels[LEVELS[level]].add(n)
            block = [n, False]
            if SIGNATURE.search(msg):
                signature.add(n)
            if tag.lower().startswith("bacnet") and BACNET_TIMEOUT.search(msg):
                bacnet.add(n)
            if start_re.search(msg):
                starts.add(n)
                last = "startup"
            elif stop_re.search(msg):
                stops.add(n)
                last = "shutdown"
        elif HEADER_LIKE.match(text):
            raise Rejected(f"line {n}: malformed header")
        elif not text.strip():
            counts["blank"] += 1
        elif block and (FRAME.fullmatch(text) or CAUSE.fullmatch(text) or MORE.fullmatch(text)
                        or THROWABLE.fullmatch(text)):
            counts["continuations"] += 1
            counts["frames"] += bool(FRAME.fullmatch(text))
            counts["causes"] += bool(CAUSE.fullmatch(text))
            if not block[1]:
                traces.add(block[0])
                block[1] = True
        else:
            unknown.add(n)
    if not counts["headers"]:
        raise Rejected("no Niagara log header")
    return {
        "schema": SCHEMA, "source": source,
        "encoding": "mixed" if len(used) > 1 else (used.pop() if used else "utf-8"),
        "lines": {"total": len(raws), "headers": counts["headers"], "continuations": counts["continuations"],
                  "blank": counts["blank"]},
        "levels": {k: v.report() for k, v in levels.items()},
        "exceptions": {"traces": traces.report(), "frames": counts["frames"], "causes": counts["causes"]},
        "unknown": unknown.report(), "signature_warnings": signature.report(), "bacnet_timeouts": bacnet.report(),
        # Seeing a startup marker in a capture says nothing about the process now, nor that any module loaded.
        "lifecycle": {"startup": starts.report(), "shutdown": stops.report(), "last_marker": last,
                      "live": "not_determined", "module_load": "not_evidenced"},
    }


def parse_args(argv):
    if len(argv) == 2 and argv[0] == "--source" and argv[1] in SOURCES:
        return argv[1]
    if len(argv) == 1 and argv[0].startswith("--source=") and argv[0][9:] in SOURCES:
        return argv[0][9:]
    return None


def main(argv, stdin, out, err):
    if argv in (["-h"], ["--help"]):
        out.write(USAGE_TEXT)
        return 0
    source = parse_args(argv)
    if source is None:
        err.write(USAGE_TEXT)
        return 2
    try:
        report = build(stdin.read(MAX_INPUT + 1), source)
    except Rejected as e:
        err.write(f"console_summary: {e}\n")
        return 1
    out.write(json.dumps(report, indent=2, sort_keys=True) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:], sys.stdin.buffer, sys.stdout, sys.stderr))
