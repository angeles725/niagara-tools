# Labs — the runtime-behaviour experiments (issue #1577)

Six behaviours behind kit guidance are only inferred from code. They are recorded as lab gaps
`LAB-2026-12-14-1` to `LAB-2026-12-14-6` in the research corpus (`RESEARCH-STATE-n4-runtime-behaviour.md`). This
directory holds what it takes to observe them on a **lab station**:

| What | Where |
|---|---|
| The test module: four components that do nothing until a slot is written | `labs/RuntimeLab/` |
| The runner, which drives them through the mcp-n4 write tools | `go/cmd/runtime-lab`, `go/internal/runtimelab` |

Nothing here is run by CI against a station. The live run is an operator step that needs explicit authorization; the
runner's own tests use a fake station.

## What each experiment shows

| Gap | Question | Who runs it | What the report holds |
|---|---|---|---|
| `LAB-2026-12-14-1` | Two users write one slot 50 ms apart: which value survives, and what does the audit show? (Inferred: last write wins, no compare-and-set.) | runner (needs a second account) | both writes with their account and time, the measured gap, the final value, the audit rows |
| `LAB-2026-12-14-2` | Which thread runs `changed()`, and does a `changed()` that sleeps stall the writer or other requests? | runner for the BOX leg; operator for the Fox and browser legs | `slow_write_ms` against `quick_write_ms`, the thread names the components report, a parallel reader's timeline, and a `jcmd Thread.print` taken mid-sleep when `--jcmd` and `--jvm-pid` are given |
| `LAB-2026-12-14-3` | Two ASYNC posts queued behind a busy engine thread: does the action see the first value (the engine's `ActionQueue`) or the last (`Invocation.coalesce`)? | runner | `received` (the action's own log), whether the engine was busy at both posts, and the reading `first-wins`, `last-wins`, `both-ran` or `inconclusive` |
| `LAB-2026-12-14-4` | What does each subscribed browser cost the station (heap, CPU) with 1,000 points? | operator checklist | none from the runner: the numbers are written by hand |
| `LAB-2026-12-14-5` | A slot write while an ASYNC action holds the component's own monitor: does the write block until the hold ends, or hang? | runner | `probe_write_ms`, `timed_out`, the state while and after the write, and the reading |
| `LAB-2026-12-14-6` | Does the web profile show the help page of a type whose module has a `-doc` part? | operator checklist | none from the runner |

The runner cannot run 4 (it needs N browsers) or 6 (it needs a `-doc` module). It prints and writes `checklist.md`
for them instead.

## The test module

`labs/RuntimeLab/` is a minimal N4 module (rt profile), built like the fixtures in `fixtures/`. Every behaviour is
driven by writing a slot, so the runner needs no tool beyond `n4_create_component`, `n4_set_slot`, `n4_read_slots`,
`n4_read_audit` and `n4_rollback`.

| Type | Slots | What it does |
|---|---|---|
| `LabThreadProbe` | `trigger`, `threads`, action `record` | writing `trigger` records `changed=<thread>` and arms a 500 ms timer that records `timer=<thread>`; the `record` action records `action=<thread>` on the thread of its caller; `trigger` = `reset` clears the log |
| `LabSlowChanged` | `trigger`, `sleepMs` (default **0**), `threads` | writing `trigger` records the thread, then sleeps `sleepMs` inside `changed()` |
| `LabCoalesce` | `request`, `received`, ASYNC action `setpoint` | writing `request` (0 or more) posts `setpoint` through the default `post()`; the action appends each value it receives to `received`; a negative `request` clears the log |
| `LabMonitorHold` | `trigger`, `holdMs` (default **0**), `probe`, `state` | writing `trigger` posts an ASYNC `hold` action that holds the component's own monitor for `holdMs` on the engine thread |

Safe when idle: a delay of 0 never sleeps, no component starts a thread or opens a file, a delay is cut to 60 s, and
the module requests no permission. `LabCoalesce` deliberately keeps the default `post()` (the engine queue is what is
measured), so `lint-async-arg-queue.sh` and `lint-async-audit.sh` warn on it: that is expected.

The Baja-free parts (`ThreadLog`, `ValueLog`, `Delay`) are unit-tested:
`toolbelt/run-pure-test.sh --all build-n4-module-kit/labs/RuntimeLab/RuntimeLab/RuntimeLab-rt`. The Baja adapters are
compiled against an install by `go/internal/runtimelab` (`labmodule_test.go`: Slot-o-Matic, then `javac --release 8`).

## Install the module on a lab station

1. Use a station whose name says it is a lab (`lab`, `test` or `prueba` in the name); never a production station.
2. Build against a mirror of the install (`BUILD-LOOP.md` § Building against a running station):
   `toolbelt/build.sh build-n4-module-kit/labs/RuntimeLab RuntimeLab <mirror niagara_home>`.
3. Deploy the `-rt` jar with `scripts/ng-deploy.sh --mode C` from `build-n4-module-kit/labs/RuntimeLab`, using the
   module root's env file as `CLAUDE.md` § 3 describes (`EXPECTED_RT_TYPES` is the four types above). Java in an rt
   part needs a station restart (`toolbelt/lab-station.sh restart <station>` for a local lab station).
4. In Workbench add a `baja:Folder` named `RuntimeLab` at the station root. The runner creates the four components in
   it and removes them at the end; the folder is the write scope.
5. Give the account the runner uses write rights on that folder (admin invoke is not needed). For experiment 1 add a
   second account with the same rights.

## Run

Build the three binaries once: `cd go && go build -o bin/ ./cmd/runtime-lab ./cmd/n4call ./cmd/mcp-n4`.

```bash
# 1. the plan (the default: contacts nothing, writes nothing)
go/bin/runtime-lab
go/bin/runtime-lab --only 3 --only 5 --hold-ms 6000

# 2. a real run: a lab station, its URL, and the explicit confirmation
export MCP_N4_USER=<lab account> MCP_N4_PASSWORD=<its password>
export LABB_USER=<second lab account> LABB_PASSWORD=<its password>      # experiment 1 only
go/bin/runtime-lab --run --station LabStation --url https://<lab-host>:<port> --i-understand-this-writes \
  --credential-env-b LABB --out ~/runtime-lab-report
```

A real run refuses (exit 4, nothing touched) without `--i-understand-this-writes`, and on a station whose name has no
`lab`, `test` or `prueba` unless `--allow-station` is given. Options you may need:

- `--insecure-tls` for a self-signed certificate; `--allow-tier-b` for a 4.15 station (the server refuses writes to
  tier B otherwise).
- `--lab-parent ORD` for another folder (it is also the write scope).
- `--sleep-ms` (experiment 2, default 5000), `--hold-ms` (experiments 3 and 5, default 4000: it must outlast the writes
  made during it, else the report says `inconclusive`), `--gap-ms` (experiment 1).
- `--call-timeout SECONDS` (default 30): a call that does not answer in time is a hang.
- For the thread dump of experiment 2, run the runner on the host of the station JVM and add
  `--jcmd <path to jcmd> --jvm-pid <pid>`. Elsewhere take `jcmd <pid> Thread.print` by hand inside the window the report
  gives as `slow_write_window_ms`.

The run: guards, the lab folder's children, create the four components (one batch each), the experiments in gap order,
roll the batches back newest first (`chain`, because the experiments wrote under them), read the folder again. It ends
with exit 1 when the setup, an experiment or a rollback failed, or when the folder differs from the start.

The report directory holds `exp-N.json` per experiment (the raw lines of every session with their times),
`summary.json` (each experiment mapped to its `LAB-2026-12-14-N` gap, with its status and reading) and `checklist.md`.
Statuses: `observed`, `inconclusive` (a precondition did not hold; the note says which), `skipped` (experiment 1
without `--credential-env-b`), `failed`, `checklist`. The `reading` is a plain rule over the raw observations; the raw
values stay in the file.

## Steps only an operator can do

- **LAB-2026-12-14-2, the Fox leg and the browser leg.** After the run, set `LabSlowChanged.trigger` once from
  Workbench and once from a browser's property sheet, with `sleepMs` at 5000, and take `jcmd <pid> Thread.print` during
  each. Record whether the browser request stalls, and compare the thread names in `threads`. Invoke
  `LabThreadProbe.record` from Workbench and from the browser, and read `threads`. The runner removes the components at
  its end, so drag the four types from the `RuntimeLab` palette into the `RuntimeLab` folder first.
- **LAB-2026-12-14-4** and **LAB-2026-12-14-6**: follow `checklist.md`.

## File the result into the research corpus as `[CERT-live]`

1. Keep the whole report directory with the run's date, the station's Niagara version (`n4_connect` reports it) and the
   host. It is the evidence; the corpus entry names it and quotes the raw lines it relies on.
2. Write a corpus entry that says: `[CERT-live]`, the date, the version, the experiment's gap id, the exact runner
   command, the observation (the raw values, not only the reading) and what it does and does not show (one station,
   one version, one load).
3. In `RESEARCH-STATE-n4-runtime-behaviour.md` replace the `needs / tried / unblock` row of the gap with the entry's id
   and the reading.
4. Where an inference is confirmed or refuted, change the kit guide that states it and cite the entry: `types/actions.md`
   § 2 (which thread, the two coalescing winners, the monitor) and `lint-intrinsic-lock.sh` for experiment 5. A refuted
   inference is corrected in the same change, not footnoted.
5. A gap whose run was `inconclusive` or `skipped` stays open: say why, and what to change in the next run.
