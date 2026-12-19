# Offline attribution and reconciliation of model calls

`n4-platform/attribution.py` assigns pre-sanitized model calls to explicit request boundaries, checks their lifecycle
and reconciles each request at settlement against an independent count. Calls are validated and totalled by the
unchanged [`metrics.py`](METRICS.md), which it loads from its own directory. It reads no other file, no environment
variable, session or network resource, and changes nothing in Pi. Request, model and provider ids are echoed in the
report, so supply only numeric metrics and synthetic ids. Never pipe raw sessions, message text or private data into it.
There is no live Pi collector.

```bash
# From the NEXT root in the isolated lab environment (-B: no bytecode is written next to metrics.py):
/usr/bin/python3 -I -B n4-platform/attribution.py < events.jsonl
/usr/bin/python3 -I -B n4-platform/test_attribution.py   # the CLI tests
```

Exit codes: `0` report · `1` rejected input, with empty stdout · `2` usage (any argument other than `-h` or `--help`).

## Input contract

The framing is the one in METRICS: UTF-8, at most 1 MiB, one JSON object per line, lines of up to 4096 bytes, no
blank lines, duplicate keys and `NaN` rejected. Each object has exactly the fields of its event:

| `event` | Fields | Rules |
|---|---|---|
| `request_start` | `request`, `t_ns` | Opens a request. `request` matches `[A-Za-z0-9._:-]{1,64}` and is started once. |
| `model_call` | METRICS' `model_call` fields, plus `model` and `provider` | Every METRICS rule applies, including a unique `id` across the whole batch. `model` and `provider` are synthetic ids with the same pattern. The call is attributed to `request` and `role` (`main`, `retry`, `child`, `compaction`) as given: no text is read or inferred. |
| `request_settled` | `request`, `calls`, `totalTokens`, `t_ns` | Closes a request once. `calls` and `totalTokens` come from a source independent of the calls (for example a host counter), or are `null` when that source has none. |
| `batch` | as in METRICS | Passed to metrics.py unchanged. |

`t_ns` is a monotonic nanosecond reading, or `null`. Requests may interleave: calls of several open requests can
alternate in any order.

Rejected, with `attribution: line N: <reason>` on stderr: `call before request start`, `call after request
settlement`, `settlement before request start`, `double settlement`, `duplicate request start`, `request ends before
it starts` (settled `t_ns` lower than the start's), `duplicate id`, and every METRICS reason. A mirrored call, the same
work imported again under another request or role, is a `duplicate id` as long as its id is derived from its source
(child session and message index). Ids from two different sources for the same work cannot be detected here. The
reason is fixed text: fields, values and ids of rejected input are never echoed.

## Report

```json
{"schema": "n4-attribution/1",
 "metrics": "<the metrics.py report of the same calls and batch, n4-metrics/1>",
 "by_model": {"<provider>": {"<model>": "<METRICS aggregate>"}},
 "requests": {"<request>": {"status": "match | mismatch | unknown | unsettled", "elapsed_ns": 0,
   "calls": {"expected": 0, "observed": 0, "status": "match | mismatch | unknown"},
   "totalTokens": {"expected": 0, "observed": 0, "status": "match | mismatch | unknown"}}}}
```

- `observed` is what the calls of the request add up to when it settles; later calls are rejected. `observed`
  `totalTokens` is `null` when any of its calls has `usage: null`.
- A field is `unknown` when `expected` or `observed` is `null`. Missing data is never counted as zero; a request with
  no calls really observed `0`.
- A request is `mismatch` if either field mismatches, else `unknown` if either is unknown, else `match`. A request
  still open at the end of the input is `unsettled`, with `expected` `null`.
- `elapsed_ns` is settled `t_ns` minus start `t_ns`, or `null` when either is missing. Per-call durations are not
  summed: concurrent calls would overcount.
- Keys are sorted and the output is byte-for-byte deterministic for the same input.

## Limits

- Tests use only synthetic fixtures. This is not a live Pi collector and does not measure a station.
- Decimal costs retain their bounds through validation. Final JSON rendering follows the metrics reader's floating-point output; it is not a billing ledger.
- Producing sanitized events from Pi (boundaries, roles, the independent count) is the normalizer's job; see the
  mapping in METRICS.
