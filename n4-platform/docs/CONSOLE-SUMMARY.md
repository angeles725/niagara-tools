# Sanitized console summary

Use **`triage-console --summary`** to share counts and line numbers instead of raw Niagara console messages.
The Go command reads stdin only, ignores triage defaults and writes one JSON report. It never echoes messages,
logger names, component or module names, paths, IP addresses, exception classes or stack frames.

```bash
triage-console --summary --source station < console.txt
triage-console --summary --source=workbench < wb-console.txt
triage-console --summary --help
```

**Put `--summary` first.** Without it the original file-based triage command can print raw messages. The wrapper
`build-n4-module-kit/toolbelt/triage-console.sh` forwards the same arguments and builds the binary on demand.
Summary mode accepts exactly one `--source`, either `station` or `workbench`. File operands, `--site` and other
triage options are not accepted. `-h` or `--help` alone after `--summary` prints usage and exits `0`.

Exit codes: `0` report · `1` rejected input, with empty stdout and one fixed stderr line
`console_summary: [line N: ]<reason>` · `2` usage.

## Verify parity offline

`n4-platform/console_summary.py` remains an independent implementation, not a Go runtime dependency. From the
NEXT root, in an isolated lab environment with a private `TMPDIR`, `HOME` and Go caches:

```bash
(cd go && go build -o "$TMPDIR/triage-console" ./cmd/triage-console)
/usr/bin/python3 -I -B n4-platform/test_console_summary.py --compare "$TMPDIR/triage-console"
```

The tests feed synthetic bytes to both public CLIs and compare exit status, stdout and stderr byte for byte,
including JSON formatting and rejected inputs. Only the program name in help/usage differs. Omit `--compare`
to test Python alone, or run `console_summary.py --source station < console.txt` for a reference report.

Match the runtimes' Unicode versions for comparisons involving newly assigned characters. Python 3.12
(Unicode 15) and Go 1.27 (Unicode 17) can disagree on word boundaries, digits and stack frames. For example,
U+1E5D0 directly after `station started` prevents a match only in the newer tables. Python 3.15 and Go 1.27
agreed on that input. Invalid file descriptors are outside input parity: Go returns 1 with the fixed reason
`cannot read input` or `cannot write report` instead of exposing a runtime diagnostic.

## Input and limits

- Bytes, at most 8 MiB and 200,000 lines. A line has at most 16,384 bytes after removing its `\n` and one
  trailing `\r` if present. CRLF and a leading UTF-8 BOM are accepted.
- Each line is decoded as UTF-8 and, if that fails, as CP1252. So a Spanish console in either encoding works, as does
  a capture that mixes both. `encoding` reports `utf-8`, `cp1252` or `mixed`. A pure-ASCII capture reports `utf-8`.
- The tool fails closed and rejects the whole capture, never a partial report, on: `empty input`, `input too large`,
  `too many lines`, `line N: line too long`, `line N: undecodable` (neither UTF-8 nor CP1252),
  `line N: control character` (DEL or any C0 control except tab, including NUL and ANSI escapes),
  `line N: malformed header` (a level token and ` [` that do not form a full header), and
  `no Niagara log header` (insufficient input: not one header line, for example blank or free text only).

## What it recognizes

A **header** is the java.util.logging SimpleFormatter line the console prints:
`LEVEL [timestamp][logger] message`. It starts at column 0. The timestamp has 1–64 characters without brackets and the
logger 1–128 characters without brackets or blanks. The Niagara Runtime Environment launcher also writes its own lines
without a timestamp, so exactly `LEVEL [nre]` or `LEVEL [nre] message` (lowercase `nre`, one blank before the message) is
a header as well. Any other single-bracket form, such as `INFO [sys] x`, `INFO [NRE] x` or `INFO [nre]x`, is still a
`malformed header`. Level tokens are exact and case-sensitive:

| Report level | Tokens |
|---|---|
| `info` | `INFO`, `INFORMACIÓN` |
| `warning` | `WARNING`, `WARN`, `ADVERTENCIA` |
| `error` | `SEVERE`, `GRAVE`, `ERROR`, `FATAL` |
| `fine` | `CONFIG`, `FINE`, `FINER`, `FINEST`, `CONFIGURAR`, `DETALLADO`, `MUY DETALLADO`, `MÁS DETALLADO` |

`INFORMACION` without the accent, or a lowercase token, is not a level.

Other lines are classified as follows:

- An **exception continuation** comes after a header. It is a stack frame (`at x.Y.z(...)`), `Caused by:`,
  `Suppressed:`, `... N more` or `... N common frames omitted`, or a dotted throwable line such as
  `java.io.IOException: ...`. `exceptions.traces` lists the header lines that are followed by at least one
  continuation. `frames` and `causes` count the frame and cause lines.
- A **blank** line holds only whitespace.
- **Unknown** covers everything else, including a continuation-like line before the first header and the extra lines of
  a multi-line message. It is listed by line number only.

Known faults are matched on header lines only:

- `signature_warnings` matches a message containing `Could not validate certificate path`, as in
  `[crypto.registry] Could not validate certificate path ...` or from the module class loader. It also matches `unsigned`,
  `not signed`, or `signature` followed by `invalid`, `missing`, `failed` or `not valid|verified|trusted`. Any level
  counts.
- `bacnet_timeouts` matches a logger starting with `bacnet` and a message containing `timed out` or `timeout`, as in
  `[bacnet.transport] Timed out ...` and `Transaction Timed out! pinging`.

## Lifecycle: startup seen is not live

The markers are matched on header messages, case-insensitively, and depend on `--source`:

| Source | Startup | Shutdown |
|---|---|---|
| `station` | `station started` | `station stopped`, `stopping station`, `station shutdown`, `shutting down` |
| `workbench` | `workbench started`, `workbench ready` | `workbench exiting`, `workbench closing`, `workbench stopped`, `shutting down` |

`last_marker` is the last marker in the capture (`startup`, `shutdown` or `none`). It describes the capture, not the
process. `live` is always `not_determined`, because an offline capture cannot show that a station or Workbench is
running now. `module_load` is always `not_evidenced`, because a startup marker does not prove that any module loaded.
Use authorized runtime interfaces for those claims.

## Report

```json
{"schema": "n4-console-summary/1", "source": "station", "encoding": "utf-8",
 "lines": {"total": 13, "headers": 6, "continuations": 5, "blank": 1},
 "levels": {"info": ITEM, "warning": ITEM, "error": ITEM, "fine": ITEM},
 "exceptions": {"traces": ITEM, "frames": 2, "causes": 1},
 "unknown": ITEM, "signature_warnings": ITEM, "bacnet_timeouts": ITEM,
 "lifecycle": {"startup": ITEM, "shutdown": ITEM, "last_marker": "shutdown",
               "live": "not_determined", "module_load": "not_evidenced"}}
```

`ITEM` is `{"count": n, "lines": [1-based line numbers], "truncated": bool}`. `lines` keeps the first 200 numbers.
`count` is never capped, and `truncated` is true when lines were dropped.

## Limits

- The tests use only synthetic lines. The tool has not been run against a real station or Workbench capture, so the
  marker wording and fault patterns are fixed heuristics. A real message phrased differently is not counted, and an
  unrelated message containing `shutting down` or `timeout` under a `bacnet*` logger is counted.
- Line numbers are not secret, but they let someone holding the raw capture locate a line. Share the report, not the
  capture.
- The tool does not attribute faults to a module and does not compare captures. Use `triage-console` where the
  messages may be shown.
