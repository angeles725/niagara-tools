#!/usr/bin/env python3
"""Tests for console_summary.py, through its public CLI only (stdin in, stdout/stderr/exit out).

Run: /usr/bin/python3 -I -B n4-platform/test_console_summary.py [--compare /path/to/triage-console]
In comparison mode every case also runs the Go CLI. Synthetic stdin only. Contract: docs/CONSOLE-SUMMARY.md.
"""
import json
import os
import subprocess
import sys
import unittest

TOOL = os.path.join(os.path.dirname(os.path.abspath(__file__)), "console_summary.py")
COMPARE = None
USAGE = ("usage: console_summary.py --source station|workbench < console.txt"
         "   (see n4-platform/docs/CONSOLE-SUMMARY.md)\n")
SECRETS = ("acmeSecret", "SECRET", "10.1.2.3", "192.168.1.5", "/home/secret", "Secret.java", "IllegalState")
TS = "[10:00:00 01-Oct-26 CST]"


def run(stdin, *args):
    data = stdin if isinstance(stdin, bytes) else stdin.encode()
    p = subprocess.run([sys.executable, "-I", "-B", TOOL, *args], input=data, capture_output=True, timeout=60)
    if COMPARE:
        go = subprocess.run([COMPARE, "--summary", *args], input=data, capture_output=True, timeout=60)
        # Only the command spelling in help/usage changes. Compare bytes, including trailing newlines.
        usage = USAGE.replace("console_summary.py", "triage-console --summary").encode()
        expected = (p.returncode, usage if p.stdout == USAGE.encode() else p.stdout,
                    usage if p.stderr == USAGE.encode() else p.stderr)
        if (go.returncode, go.stdout, go.stderr) != expected:
            raise AssertionError(f"Go exit {go.returncode} vs Python {p.returncode}; "
                                 f"stdout equal: {go.stdout == expected[1]}, stderr equal: {go.stderr == expected[2]}")
    return p.returncode, p.stdout.decode(), p.stderr.decode()


def item(*lines):
    return {"count": len(lines), "lines": list(lines), "truncated": False}


def summary(stdin, source="station"):
    code, out, err = run(stdin, "--source", source)
    if (code, err) != (0, ""):
        raise AssertionError(f"exit {code}: {err}")
    return json.loads(out)


STATION = "\n".join([
    f"INFO {TS}[sys] Station Started",
    f"WARNING {TS}[crypto.registry] Could not validate certificate path for entry com/acme/Secret.class in module "
    "acmeSecret-rt",
    f"SEVERE {TS}[plant] boom SECRET at 10.1.2.3",
    "java.lang.IllegalStateException: SECRET",
    "\tat com.acme.Secret.run(Secret.java:1)",
    "Caused by: java.io.IOException: /home/secret/path",
    "\tat com.acme.Other.x(Other.java:2)",
    "\t... 3 more",
    f"WARNING {TS}[bacnet.transport] Timed out waiting for 192.168.1.5",
    "random acmeSecret line",
    "",
    f"FINE {TS}[x] detail",
    f"INFO {TS}[sys] Stopping station",
]) + "\n"


def lifecycle(start=(), stop=(), last="none"):
    return {"startup": item(*start), "shutdown": item(*stop), "last_marker": last,
            "live": "not_determined", "module_load": "not_evidenced"}


class Summary(unittest.TestCase):
    def test_station_console_counts_by_fixed_label_and_line(self):
        self.assertEqual(summary(STATION), {
            "schema": "n4-console-summary/1", "source": "station", "encoding": "utf-8",
            "lines": {"total": 13, "headers": 6, "continuations": 5, "blank": 1},
            "levels": {"info": item(1, 13), "warning": item(2, 9), "error": item(3), "fine": item(12)},
            "exceptions": {"traces": item(3), "frames": 2, "causes": 1},
            "unknown": item(10), "signature_warnings": item(2), "bacnet_timeouts": item(9),
            "lifecycle": lifecycle([1], [13], "shutdown")})

    def test_never_leaks_message_text_names_paths_or_addresses(self):
        for args in (["--source", "station"], ["--source", "workbench"]):
            for stdin in (STATION, STATION + "WARNING [x] SECRET\n", "acmeSecret 10.1.2.3\n"):
                _, out, err = run(stdin, *args)
                for s in SECRETS:
                    self.assertNotIn(s, out + err)

    def test_startup_seen_is_not_liveness_or_module_load(self):
        rep = summary(f"INFO {TS}[sys] Station Started\nINFO {TS}[sys] Station Started\n")
        self.assertEqual(rep["lifecycle"], lifecycle([1, 2], [], "startup"))
        rep = summary(f"INFO {TS}[sys] Station stopped\nINFO {TS}[sys] Station Started\n")
        self.assertEqual(rep["lifecycle"], lifecycle([2], [1], "startup"))
        self.assertEqual(summary(f"INFO {TS}[sys] ready\n")["lifecycle"], lifecycle())

    def test_workbench_source_uses_its_own_markers(self):
        text = f"INFO {TS}[sys] Station Started\nINFO {TS}[wb] Workbench started\nINFO {TS}[wb] Workbench exiting\n"
        rep = summary(text, "workbench")
        self.assertEqual((rep["source"], rep["lifecycle"]), ("workbench", lifecycle([2], [3], "shutdown")))
        self.assertEqual(summary(text)["lifecycle"], lifecycle([1], [], "startup"))

    def test_spanish_levels_in_utf8_cp1252_and_mixed(self):
        text = (f"INFORMACIÓN {TS}[sys] Station Started\nADVERTENCIA {TS}[bacnet.transport] Transaction Timed out! "
                f"pinging\nGRAVE {TS}[sys] falló\nINFORMACION {TS}[sys] sin acento no es nivel\n")
        levels = {"info": item(1), "warning": item(2), "error": item(3), "fine": item()}
        for enc, data in (("utf-8", text.encode()), ("cp1252", text.encode("cp1252")),
                          ("mixed", text.encode("cp1252").split(b"\n", 1)[0] + b"\n" + text.split("\n", 1)[1].encode())):
            with self.subTest(enc):
                rep = summary(data)
                self.assertEqual((rep["encoding"], rep["levels"], rep["unknown"], rep["bacnet_timeouts"]),
                                 (enc, levels, item(4), item(2)))

    def test_short_and_generic_level_tokens_crlf_and_bom(self):
        text = f"\ufeffWARN {TS}[a] w\r\nERROR {TS}[a] e\r\nFATAL {TS}[a] f\r\nINFO {TS}[a]\r\n"
        rep = summary(text)
        self.assertEqual(rep["levels"], {"info": item(4), "warning": item(1), "error": item(2, 3), "fine": item()})
        self.assertEqual(rep["lines"], {"total": 4, "headers": 4, "continuations": 0, "blank": 0})

    def test_native_nre_header_without_timestamp_then_spanish_headers(self):
        text = (f"INFO [nre] synthetic startup\nINFORMACIÓN {TS}[sys] Station Started\n"
                f"ADVERTENCIA {TS}[crypto.registry] Could not validate certificate path\nGRAVE [nre]\n")
        for data in (text.encode(), text.encode("cp1252")):
            rep = summary(data)
            self.assertEqual((rep["lines"]["headers"], rep["levels"]["info"], rep["levels"]["error"], rep["unknown"],
                              rep["signature_warnings"], rep["lifecycle"]["startup"]),
                             (4, item(1, 2), item(4), item(), item(3), item(2)))

    def test_frame_needs_a_method_before_the_first_parenthesis(self):
        report = summary(f"ERROR {TS}[sys] failure\n at ((unknown)\n at " + "(" * 16000
                         + "\n at app.Reader.run(Reader.java:7)\n Suppressed: synthetic\n ... 2 common frames omitted")
        self.assertEqual(report["unknown"], item(2, 3))
        self.assertEqual(report["exceptions"], {"traces": item(1), "frames": 1, "causes": 1})
        self.assertEqual(report["lines"], {"total": 6, "headers": 1, "blank": 0, "continuations": 3})

    def test_alternative_signatures_and_timeout_scope(self):
        messages = ["unsigned", "not signed"] + ["signature " + x for x in
                    ("invalid", "missing", "failed", "not valid", "not verified", "not trusted")]
        lines = [f"WARNING {TS}[loader] {msg}" for msg in messages]
        lines += [f"GRAVE {TS}[bacnet.client] timeout", f"INFO {TS}[bacnet] idle",
                  f"INFO {TS}[web] timeout", "unsigned"]
        lines += [f"{level} {TS}[sys] normal" for level in
                  ("MUY DETALLADO", "MÁS DETALLADO", "CONFIG", "CONFIGURAR", "DETALLADO", "FINER", "FINEST")]
        report = summary("\n".join(lines))
        self.assertEqual(report["signature_warnings"], item(*range(1, 9)))
        self.assertEqual(report["bacnet_timeouts"], item(9))
        self.assertEqual(report["unknown"], item(12))
        self.assertEqual(report["levels"]["fine"], item(*range(13, 20)))

    def test_continuation_before_any_header_is_unknown(self):
        rep = summary(f"\tat a.B.c(B.java:1)\nINFO {TS}[sys] x\n\tat a.B.c(B.java:1)\n")
        self.assertEqual((rep["unknown"], rep["exceptions"]), (item(1), {"traces": item(2), "frames": 1, "causes": 0}))

    def test_unicode_word_boundaries_and_whitespace(self):
        text = ("INFO [t][BACnet] étimeout unsigned² station startedñ\n"
                "INFO [nre] ſİgnature not verıfied; station started.\n"
                "\u2003at a.ñ(Secret.java:2)\u00a0\n... ٣ more\n\u0085\n"
                "at a-b()\n at a-b()\njava.lang.Error\njava.lang.MyError\n")
        rep = summary(text)
        self.assertEqual(rep["unknown"], item(6, 8))
        self.assertEqual(rep["exceptions"], {"traces": item(2), "frames": 2, "causes": 0})
        self.assertEqual(rep["signature_warnings"], item(2))
        self.assertEqual(rep["bacnet_timeouts"], item())
        self.assertEqual(rep["lifecycle"], lifecycle([2], [], "startup"))

    def test_startup_wins_same_header_and_unknown_does_not_close_trace(self):
        rep = summary("INFO [nre] Workbench closing, Workbench ready\nSECRET\n\n"
                      "Caused by: first\nSuppressed: second\nINFO [nre] shutting down\r", "workbench")
        self.assertEqual(rep["lifecycle"], lifecycle([1], [6], "shutdown"))
        self.assertEqual(rep["exceptions"], {"traces": item(1), "frames": 0, "causes": 2})
        self.assertEqual(rep["unknown"], item(2))

    def test_line_number_lists_are_capped_but_counts_are_not(self):
        rep = summary(f"WARNING {TS}[a] w\n" * 250)
        self.assertEqual(rep["levels"]["warning"], {"count": 250, "lines": list(range(1, 201)), "truncated": True})


class Rejects(unittest.TestCase):
    """Fail closed: exit 1, empty stdout, one fixed stderr line that never echoes the input."""
    CASES = {
        "empty": (b"", "empty input"),
        "only blank lines": ("\n \n", "no Niagara log header"),
        "no header": ("acmeSecret said hello\n\tat a.B(B.java:1)\n", "no Niagara log header"),
        "lowercase level is not a header": (f"info {TS}[sys] x\n", "no Niagara log header"),
        "malformed header": (f"INFO {TS}[sys] ok\nWARNING [10:00:00] no tag SECRET\n", "line 2: malformed header"),
        "single bracket other than nre": (f"INFO [nre] ok\nINFO [sys] SECRET\n", "line 2: malformed header"),
        "nre glued to text": (f"INFO [nre] ok\nINFO [nre]SECRET\n", "line 2: malformed header"),
        "lowercase nre": (f"INFO [nre] ok\nINFO [NRE] SECRET\n", "line 2: malformed header"),
        "NUL byte": (f"INFO {TS}[sys] ok\nab\x00SECRET\n", "line 2: control character"),
        "escape code": (f"INFO {TS}[sys] \x1b[31mSECRET\n", "line 1: control character"),
        "undecodable": (f"INFO {TS}[sys] ok\n".encode() + b"\x81SECRET\n", "line 2: undecodable"),
        "line too long": (f"INFO {TS}[sys] " + "x" * 16384 + "\n", "line 1: line too long"),
        "too many lines": (f"INFO {TS}[s] m\n" * 200001, "too many lines"),
        "input too large": (b"x" * (8 * 1024 * 1024 + 1), "input too large"),
        "line count before decode": (b"\x81\n" + b"\n" * 200000, "too many lines"),
        "timestamp overflow": ("INFO [" + "ñ" * 65 + "][sys] SECRET", "line 1: malformed header"),
        "logger overflow": ("INFO [t][" + "ñ" * 129 + "]", "line 1: malformed header"),
        "logger space": ("INFO [t][a\u00a0b] SECRET", "line 1: malformed header"),
        "DEL": (b"INFO [nre] SECRET\x7f", "line 1: control character"),
    }

    def test_rejections(self):
        for name, (stdin, reason) in self.CASES.items():
            with self.subTest(name):
                self.assertEqual(run(stdin, "--source", "station"), (1, "", f"console_summary: {reason}\n"))


class Limits(unittest.TestCase):
    def test_boundaries_are_accepted(self):
        line = f"INFO {TS}[s] "
        rep = summary(line + "x" * (16384 - len(line)) + "\r\n")
        self.assertEqual(rep["lines"]["headers"], 1)
        self.assertEqual(summary(f"INFO {TS}[s] m\n" * 200000)["lines"]["total"], 200000)
        eight_mib = (b"INFO [nre] ".ljust(16383) + b"\n") * 512
        self.assertEqual(summary(eight_mib)["lines"]["headers"], 512)
        wide = "INFO [" + "ñ" * 64 + "][" + "ñ" * 128 + "] SECRET"
        self.assertEqual(summary(wide)["lines"]["headers"], 1)


class Cli(unittest.TestCase):
    def test_help_and_usage_errors(self):
        self.assertEqual(run("", "--help"), (0, USAGE, ""))
        self.assertEqual(run("", "-h"), (0, USAGE, ""))
        for args in ([], ["--source=invalid"], ["--source"], ["--source", "SECRET"], ["--source", "station", "x"],
                     ["--source", "station", "--source", "station"], ["--file", "console.txt"],
                     ["--source", "station", "--site"], ["--source", "station", "--", "SECRET"],
                     ["--source", "station", "--tag", "SECRET"], ["--SECRET"]):
            with self.subTest(args):
                self.assertEqual(run(STATION, *args), (2, "", USAGE))
        self.assertEqual(json.loads(run(STATION, "--source=workbench")[1])["source"], "workbench")


if __name__ == "__main__":
    if sys.argv[1:2] == ["--compare"]:
        if len(sys.argv) < 3 or not sys.argv[2]:
            sys.exit("--compare requires a path to the triage-console binary")
        COMPARE = sys.argv[2]
        del sys.argv[1:3]
    unittest.main()
