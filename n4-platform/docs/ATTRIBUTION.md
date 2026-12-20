# Offline attribution and reconciliation of model calls

`n4-platform/attribution.py` assigns pre-sanitized model calls to explicit request boundaries, checks their lifecycle
and reconciles each request at settlement against an independent count. Calls are validated and totalled by the
unchanged [`metrics.py`](METRICS.md), which it loads from its own directory. It reads no other file, no environment
variable, session or network resource, and changes nothing in Pi. Request, model and provider ids are echoed in the
report, so supply only numeric metrics and synthetic ids. Never pipe raw sessions, message text or private data into it.
There is no installed collector. A separate [two-request experiment](#two-request-experiment) tested the offline reader with live counters.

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

## Two-request experiment

On 2026-12-19 two new synthetic tasks ran through ephemeral Pi 1.10.0 RPC clients without tools. The controller assigned opaque IDs before dispatch. It projected only final assistant `message_end` counters, not streaming updates or duplicate copies in `agent_end`. It waited for `agent_settled`, then compared against the delta in `get_session_stats` across the participating fresh clients. This checks accounting against a separate host counter, not against an invoice.

| Request | Role and reported tokens | Calls | Total | Elapsed (ns) | Pi cost estimate |
|---|---|---:|---:|---:|---:|
| r1 | main 1,009 | 1 | 1,009 | 1,054,925,773 | 0.005086 |
| r2 | main 1,022; retry 1,053; child 1,029 | 3 | 3,104 | 1,661,199,494 | 0.001360 |

Both `calls` and `totalTokens` matched. The second request used a deliberately incomplete output format and a corrective prompt, plus a separate client for an independent check. This was an application retry and a controller-assigned child, not a provider retry or automatic discovery of a Gentle subagent. Cache reads were 0 and 2,985 tokens respectively. Estimates matched the host totals within floating-point precision; provider-confirmed costs remain `null`. Do not extrapolate these figures to the platform pilot or the full session.

Replay the numerical evidence without invoking a model:

```bash
# From NEXT; these private lab files contain projected numbers and synthetic identifiers only.
for f in numeric group; do
  /usr/bin/python3 -I -B n4-platform/attribution.py < "n4-platform/.lab/live-KBwiE3/rpc/$f.jsonl"
done
```

**Coverage gap:** manual compaction was rejected; separate attempts with a different client directory and a larger prompt did not yield a valid result. A shutdown wait also timed out. These incomplete attempts are outside the table, not free operations. No live compaction usage or complete provider bill was obtained. Use a single source for nested work; a tool's aggregate `usage` must not be added to its child records. A compaction result can combine several calls: keep the call count unknown without independent evidence.

**Isolation incident:** `--no-session` makes history ephemeral, not settings. RPC setters for retry and compaction save global settings when the client inherits an agent directory. The experiment sent both setters with `false` and was stopped. The operator owns recovery; do not rerun the trial scripts or change settings. Only the numerical replay above is recommended.

## Limits

- Tests use only synthetic fixtures. This is not a live Pi collector and does not measure a station.
- Decimal costs retain their bounds through validation. Final JSON rendering follows the metrics reader's floating-point output; it is not a billing ledger.
- Producing sanitized events from Pi (boundaries, roles, the independent count) is the normalizer's job; see the
  mapping in METRICS.
