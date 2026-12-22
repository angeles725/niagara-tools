# mcp-n4-kit

An MCP server plus a Claude Code skill that let an AI agent read and write
Niagara N4 stations over the BOX JSON protocol (route R-A). No station module
is needed: the client speaks to `POST <station>/box/` with HTTP Basic auth.

Already have saved inventory exports? [Compare station changes offline](station-change-report.md)
with `n4-report` to see the current tree, changes and optional links without a station session.

## Status

T1: the stdlib-only BOX client library (then `mcp_n4/box.py`; since S17 the Go server's
`go/internal/mcpn4/box`) and its tests against an in-memory fake station. T2: the stdio MCP server with read-only station tools.
T3: guarded write tools (`--allow-writes`). T4: destructive tools, rollback and save. T5: METHODOLOGY and the skill launcher.
v0.2.0 (retro 2026-10-02): bulk reads with `n4_bql_query` / `n4_inventory`, adaptive load
polling with `elapsed_ms`, display strings for complex slots, an actionable 401.
v0.3.0 (issue #179): `n4_navigate` `types` filter, load-counter recovery after a timed-out load,
retro files keep their mode.
v0.4.x: rollback fidelity (`partial` verdict, frozen-child and link-input reports).
v0.5.0: automatic version-tier write gate. v0.5.1-v0.5.4 (audit 2026-10-03): tokens bound to the
station session, plain-ORD write scope, authentication-failure latch (`--auth-cooldown`), nested
`n4_set_slot`, compare-before-restore rollback, write-branch tests.
v0.6.0: `n4_bql_query` `output_file`, duplicate and localized CSV headers.
v0.7.0: `n4_list_batches`, `snapshot_truncated`, `--load-wait` / `--http-timeout`.
v0.7.1: the write budget is per server process; docs drift fixed.
v0.7.2 (retro 2026-10-03): mutation checks without stale bytecode (a Python helper, retired
with the Python tests; the Go rule is in METHODOLOGY section 8), an untested-branch audit,
explicit per-PR review of medium units.
v0.7.3: the mutation helper exits 3 when its command cannot be launched (helper retired in T9).
v0.8.1: a failed write keeps its batch id, a partial batch reports what was sent and its inverse, BOX replies capped at 32 MB.
v0.9.0: station file reads and Px views: `n4_read_file`, `n4_list_px_views`, `n4_px_summary`.
v0.9.1: read truth fixes: `n4_find_dangling_outputs` resolves slot-path link sources and reports
an output an unresolved source may feed as `unknown`, not dangling; a BQL body cut at the byte
cap keeps whole CSV records only; an HTML, empty or ragged BQL answer is an error, not rows.
v0.9.2: BOX transport truth: an answer that is not HTTP, or a body cut before its
Content-Length, is a `transport failure`, never an internal error or a complete result; a
`pollchgs` or load reply of the wrong shape, or nested deeper than 1000 levels, is a
`malformed BOX reply`.
v0.9.3: a non-UTF-8 credential is refused with a fixed message that no longer reveals a
character position (R8-D19); the Go server serves `n4_navigate`, `n4_read_slots`,
`n4_list_links` and `n4_find_dangling_outputs` (slice S5), after S4's `n4_connect` and
`n4_describe_session`.
v0.9.4 (issue #448): one unreadable `journal.jsonl` line (not UTF-8, or a batch id that cannot
key a batch) no longer fails `n4_list_batches` and every rollback: the readable batches are
listed, each bad line is an `unreadable journal line N: <error class>` row and the reply says
the list is incomplete; `n4_rollback` refuses (`journal line unreadable`) only the batches such
a line may belong to; a batch id with a trailing newline is malformed. Both servers.
v0.9.5 (issue #466): one unreadable `audit.jsonl` line (not UTF-8) no longer fails
`n4_session_retro_draft`: the audit log is split and decoded line by line like the journal, the
bad line is left out, and the draft's session summary says it is incomplete and names each one
(`unreadable audit line N: UnicodeDecodeError`; no byte of the line is echoed). Both servers.
Go port status, at v0.9.5 (docs/go-port-plan.md sections 3 and 20): the Go server
(`go/cmd/mcp-n4`, built to `go/bin/mcp-n4`) serves every read and write tool with the same
flags, `--allow-writes` included (S0-S14), and the #304 in-doubt matrix is proven on both
servers (S15). Since S16 it is the default, and since S17 the only server: the Python server
(`python3 -m mcp_n4.server`) and its `MCP_N4_IMPL=python` switch are removed
(docs/go-port-plan.md section 23).

## Methodology and skill

- [METHODOLOGY.md](METHODOLOGY.md): route ladder, safety layers mapped to code and tests,
  live rules, the mandatory session checklist and version tiers. Read it before writing.
- [docs/go-port-plan.md](docs/go-port-plan.md): the history of porting the server to Go
  (package layout, parity strategy, slices S0-S17, go/no-go criteria).
- [skill/SKILL.md](skill/SKILL.md): the Claude Code skill launcher. Install it with
  (from the repository root; add `--dry-run` to preview, `--force` to overwrite a diverged copy):

```
scripts/install-skill.sh --skill mcp-n4
```

## Layout

- `METHODOLOGY.md`, `skill/SKILL.md`: see above.
- The server is the Go module's `go/cmd/mcp-n4` (built to `go/bin/mcp-n4`) over
  `go/internal/mcpn4/...`: `box` (BOX client), `jsonrpc` and `cli` (stdio protocol and flags),
  `readtools` and `writeops` (the tools), `safety`, `journal`, `tiers`, `bql`, `files`, `px`,
  `retro` (the session retro draft and its embedded template).
- `go/cmd/mcp-n4/retro-draft`: prints the session retro draft, and with `--write` writes the
  session retro file and its `pending` row in `retros/INDEX.md`.
- `retros/`: session retros and `INDEX.md`.
- `go/internal/mcpn4/blackbox`: the Go black-box harness (the real server over stdio against
  the `boxstation` fake) and the protocol, connect, read-tool, tier and end-to-end stdio tests.
- `go/cmd/mcp-n4/live-smoke`: the live smoke runner (see Live smoke test).
- `go/cmd/n4call`: the bench client (see Bench client).
- `go/internal/mcpn4/readtools/readtoolstest/boxstation`: the fake BOX station on `127.0.0.1`
  (plain HTTP, tests only).
- `tests/fixtures/`: recorded station answers (BQL CSVs, a Px view), a journal the Python server
  wrote, and the frozen answers of the removed Python server (`oracles/`) that Go tests read.
  The kit has no Python code left.

Security defaults: `http://` is refused unless `allow_http=True` (tests only),
the password is never in `repr`, and HTTP 401/403 raises `AuthError` with no
retry (5 failures in 30 s lock the account). A 401 names what to check: the
user's Authentication Scheme Name must be `HTTPBasicScheme`, then the password.
The server also latches on any `AuthError` (login, `/obix/about/`, `/ord` GET, `/file/` GET,
BOX call; a 403 on `/obix/about/`, `/file/` or a spy page is a denied permission, not a failed
login, and does not latch):
every station call is refused for `--auth-cooldown` seconds (default and minimum 30), with
the reason and the seconds left; `n4_describe_session` shows `auth_paused`. Only an
`n4_connect` with other credentials may try during the cooldown; a good login clears it.
A 401 also pauses the client inside the call that met it (#1780): once it is seen, the requests not yet sent,
parallel reads included, are refused without being sent (only those already in flight reach the station), and
`n4_histories_audit` fails instead of turning each refused read into a note. A 403 does not pause.

Per-call secrets (`n4_create_user`'s password): the server hides every secret it has sent in every spelling a station
could echo it in (as is, JSON-, HTML- and URL-escaped, base64) from replies, audit lines, errors and the journal. A
password joins that list only when its batch is executed (a dry run never sends it, so it is not added), and the list
is kept in memory for the life of the process: it grows with the executed passwords and is never cleared. Residual
risk: scrubbing replaces a substring, so a station that echoes a guessed value back makes the replacement (`***`)
appear exactly when the guess is right, which confirms the guess to a caller who can read the reply; the dry-run
refusals never echo a password, but a tool argument that is a guess (a role id, say) can be shown this way. A
station on `--insecure-tls` gets no credentials from `n4_connect` unless the operator started the server with
`--allow-insecure-tls-credentials NAME` for it, and no password from `n4_create_user` unless the operator also started
the server with `--allow-insecure-tls-passwords`.

## Running the server

Build the Go server once (from the repository root: `cd go && go build -o bin/ ./cmd/mcp-n4`),
then:

```
MCP_N4_USER=<user> MCP_N4_PASSWORD=<secret> \
  go/bin/mcp-n4 --station MyStation=https://10.0.0.5
```

A request line is at most 4 MiB (4194304 bytes, the newline not counted; #1820). A longer one is not parsed or
run: the reply is JSON-RPC -32600 with `id` null, and the session goes on.

Every `tools/call` is checked against the tool's `inputSchema` before anything reaches a station,
read and write tools alike. A missing required argument, a wrong type, a number out of its
`minimum`/`maximum`, a value outside its `enum` (`argument full_policy must be one of roll, stop;
got 'drop'`; for a list of enum values the item is named, `sections[1]`) and an argument the tool
does not declare (`unknown argument 'capacity_recs' for n4_add_history; did you mean
'capacity'?`) are refused with JSON-RPC -32602: an argument is never silently dropped. The objects
a tool keeps open stay free-form: `alarm_values` (tag -> ordinal), `expect_histories`,
`expect_alarms`, `wire_sheet`, `weekly` and the items of the `n4_set_schedule` and `n4_set_tags`
lists, which their tools check themselves; so do the untyped `value`, `arg`, `default_output` and
`capacity` (a number or `"unlimited"`). `capacity_records` is the same argument as a number of records,
refused together with `capacity`.

A successful reply carries its data as JSON text in `content` and, when that text is at most 64 KiB
(`jsonrpc.LargeReplyBytes`), as `structuredContent` too. A longer one (a large file, spy page or
query) is sent once, in `content` only: every protocol version the server speaks has and requires
`content`, and `structuredContent` is optional for a tool without an `outputSchema` (no tool here
declares one). A client that reads `structuredContent` must fall back to the JSON of
`content[0].text`, as `live-smoke` does; one that reads only `structuredContent` gets no data from a
reply over 64 KiB.

Tool calls run one at a time, and the server keeps reading while one runs. A `ping` is answered at
once, so it can overtake the call's reply; every other request waits its turn.
`notifications/cancelled` with the id of the running call stops its station requests and its waits
between samples, and the call gets no reply; naming a queued call drops it unrun. A cancelled write
is treated like an interrupted one (Ctrl-C): no further op is sent, none is sent twice, and the
journal says what is known, so read `n4_list_batches` before you redo it: the row of a batch stopped
halfway holds its inverses (see that tool). A cancellation that comes
after the reply (a write already answered `state: running`) is ignored. A cancelled `n4_connect`
leaves no session, and a cancelled save may still check the local `config.bog` for up to 30 s
before the next call starts.

### Install to a stable path and register a station per harness

A harness should never run `go/bin/mcp-n4` from a worktree: removing or rebuilding it changes or
breaks every server registered from it. Install the binary once, then register each station:

```
go/bin/mcp-n4 install                       # copies itself to ~/.local/bin/mcp-n4 (--prefix DIR)
~/.local/bin/mcp-n4 register --station lab --harness claude -- \
  --station LAB=https://10.0.0.5 --credential-env LAB_N4 --load-wait 10
~/.local/bin/mcp-n4 register --station lab --harness pi            # reuses the launcher
~/.local/bin/mcp-n4 register --station lab --harness gentle-shell
```

- `install` writes a temporary file next to the target, fsyncs it, makes it 0755 and renames it
  over `<prefix>/mcp-n4`: a running server keeps the old file, a failure leaves it in place. A
  symlink there (into a checkout, say) is replaced by a regular file, and install says so; temporary
  files of an interrupted install older than an hour are removed.
- `register` writes `~/.config/mcp-n4/<station>-run.sh`, which sources the env file
  (`--env`, default `~/.config/mcp-n4/<station>.env`, holding `<PREFIX>_USER` / `<PREFIX>_PASSWORD`,
  chmod 600) and execs `--bin` (default `~/.local/bin/mcp-n4`) with the server flags given after
  `--`. The flags are checked like a server start; a flag carrying a value of the env file is
  refused, so the launcher holds no credential. Without flags after `--` an existing launcher is
  kept only when its `exec` line runs the installed binary (`--bin`); a launcher that runs another
  binary (a worktree's, as hand-written launchers did) is refused, naming both, unless `--force`:
  pass the server flags after `--` to rewrite it. An explicit `--bin` or `--env` is never ignored
  there: it must match what the launcher execs or sources, or register refuses (even with
  `--force`, which cannot re-render a launcher without its flags).
- The MCP entry is `mcp-n4-<station>`: `claude` adds it to the Claude Code project `--project`
  (default the current directory) in `~/.claude.json`, the local scope `claude mcp add` uses (the
  project must have been opened in Claude Code once); `pi` and `gentle-shell` add it to
  `~/.pi/agent/mcp.json` and `~/.gentle-shell/agent/mcp.json` with `"exposure": "direct"`. These
  files are hand-edited, so only the bytes of the entry added or replaced change (with the comma
  and line break joining it to its neighbours); every other server keeps its bytes exactly.
- The launcher execs the installed binary. A `--bin` inside a git checkout (a `.git` file or
  directory at or above it, after symlinks) is refused unless `--force`: removing or rebuilding a
  worktree would break every server registered from it.
- Re-running with the same arguments changes no byte. A launcher or entry that differs is refused,
  naming the first differing line or the differing fields; `--force` replaces it.
- A config file that is a symlink (kept in a dotfiles repository) stays a link: the file it
  resolves to is replaced. A file that is not exactly one JSON object (trailing data, a second
  document) or has a duplicate key on the entry's path is refused with nothing written; a CRLF
  file gets CRLF in the inserted entry. An entry equal in value in another key order (as
  `claude mcp add` writes it) is unchanged.
- Restart the harness (or reload its MCP servers) to pick up a new entry.
- Limits: the credential check refuses a flag holding an env value of 4 bytes or more (a
  shorter one only as a whole flag); a HOME that is itself a git checkout makes the default
  `--bin` look like a checkout (use `--force`); Claude Code rewrites `~/.claude.json` while it
  runs, so register with Claude Code closed or the entry may be overwritten.
- Never probe a registration with `claude mcp list`: it health-checks every configured server and hangs for
  more than 120 s when another one times out. Read the entry that `register` printed, or restart the
  harness and call `n4_describe_session`. `[ev: issue #985]`

The server speaks newline-delimited JSON-RPC 2.0 on stdin/stdout. Credentials are
read from the environment only (`<prefix>_USER` / `<prefix>_PASSWORD`) and never
appear in output.

Connection policy belongs to the operator, not to the model. The model can only
call `n4_connect station=<NAME>` with a NAME you configured at start; it cannot
choose a URL, a credential prefix or TLS verification. Without any `--station`,
`n4_connect` refuses.

Flags:

- `--version`: prints `mcp-n4 <version> (git <sha>)` and exits 0: the `server_version` and
  `server.build` that `n4_describe_session` reports (`<sha>` ends in `+modified` for a dirty tree,
  `unknown` for a binary built without VCS information).

- `--station NAME=URL` (repeatable): the only stations `n4_connect` may open. `URL`
  must be `https://`. Set NAME to the station's real `stationName`: `n4_connect`
  checks it by default (override per call with `expected_station`). To pin the version too, pass
  `expected_version` to `n4_connect` (the full version or a dotted prefix: `4.14` matches
  `4.14.0.162`, `4.1` does not); a mismatch or an undetected version closes the session. When
  two stations share a tunnel port, a per-station launcher (for example `site-run.sh`) should
  connect with both, e.g. `n4_connect(station="JACE_SITE", expected_station="JACE_SITE",
  expected_version="4.14.0.162")`, so the agent never assumes which station answered.
- `--credential-env PREFIX`: env var prefix for `<PREFIX>_USER` / `<PREFIX>_PASSWORD`
  (default `MCP_N4`).
- `--insecure-tls NAME` (repeatable): skip certificate verification for that
  configured station (self-signed certificates). Without it TLS is always verified.
- `--allow-insecure-tls-credentials NAME` (repeatable): let `n4_connect` send the credentials
  (`<PREFIX>_USER` / `<PREFIX>_PASSWORD`) to configured station `NAME`, which is also on `--insecure-tls`. The
  certificate of such a station is not verified, so credentials sent to it could reach whoever answers. Without this
  flag `n4_connect` refuses that station before any request, with an error that names the flag. Stations with
  verified TLS are not affected, and NAME must be a configured station (a start error otherwise).

- `--allow-writes`: registers the write tools; the default is read-only.
- `--write-scope ORD_PREFIX` (repeatable): ORD prefixes writes may touch; each must be a plain
  slot ORD (`station:|slot:/Path`, nothing chained after it) or the server refuses to start.
- `--state-dir DIR`: journal and audit directory (default `~/.local/state/mcp-n4`). An existing directory that
  is group- or world-writable is refused (exit 2 in write mode, a tool error for the file-writing reads) with a
  `chmod 700 DIR` hint: run it yourself, the server never changes a directory it did not create. A `mkdir`
  under a 002 umask (mode 775) always hits it, so make the directory with `mkdir -m 700` or let the server do it.
- `--token-ttl SECONDS`: confirmation token lifetime (default 300; must be >= 1).
- `--auth-cooldown SECONDS`: after an authentication failure, refuse station calls this long
  (default and minimum 30, the lock-out window).
- `--max-writes N`: executed writes allowed per server process (default 200; must be >= 1);
  a reconnect does not reset it. The budget caps forward changes, never recovery:
  `n4_save_station` and `n4_rollback` neither need nor spend a write (a rollback stays bounded:
  each batch can be rolled back once), so a job that spent the budget can still save and undo;
  every write reply (dry run and execution) carries `write_budget`
  `{executed, max, remaining, save_counts: false, rollback_counts: false}`. Plan a bulk job
  against `remaining`; restart the server for a new budget. A batch is one write, except
  `n4_replicate_points` (one per add).
- `--station-home NAME=PATH` (repeatable): directory holding the `config.bog` of configured
  station NAME; lets `n4_save_station` prove persistence (see Destructive tools).
- `--niagara-home NAME=PATH` (repeatable): Niagara installation directory of configured station
  NAME (the one holding `security/licenses`), when it is reachable from the machine that runs the
  server; lets `n4_license_info` add when each licence was generated and its version. Only the
  attributes of the root element of each `*.license` file are read.
  It also lets `n4_station_runtime` compare the jars of `PATH/modules` with the modules the
  station loaded; only `META-INF/module.xml` of a jar is read.
- `--allow-tier-b NAME` (repeatable): let writes run on that configured station although
  its version is tier B (4.15, 4.3). Only after a PoC matched that build.
  A 4.15 laboratory station is tier B too: its launcher needs `--allow-tier-b NAME`, or
  every execution is refused with "version tier refuses writes" (dry runs still work).
- `--allow-tier-c NAME` (repeatable): the same for tier C (any other or undetected
  version). Only after `reg.loadContract`, `loadRoot` and a harmless scratch write
  succeeded on that build (METHODOLOGY section 5).
- `--load-wait SECONDS`: total wait for one component load (default 3, range 1-60); raise
  it for a slow or remote station.
- `--http-timeout SECONDS`: HTTP timeout of one station request (default 20, range 5-300).
- `--progress-file PATH`: append JSON progress lines of long reads (`n4_inventory`, `n4_histories_audit`) to PATH.
  `n4_histories_audit` writes a line at the end of each stage (`extensions`, `points`, `counts` and, with
  `flat=true`, `flat`) and a `counts n/N` or `flat n/N` line every 10 histories; `rows` is the station requests
  made so far and `elapsed_ms` the time since the audit began. Its reply does not change.
- `--password-env-prefix PREFIX` (repeatable): an environment variable of the server process whose name starts with
  PREFIX may be named by `n4_create_user`'s `password_env` (never `<credential prefix>_USER` or `_PASSWORD`, and
  never one that holds the session's own password). Without a prefix and without `--secret-dir` the tool refuses.
- `--secret-dir DIR`: the directory whose files `n4_create_user`'s `password_file` may name (a file name, never a
  path). It must exist, belong to the server's user and not be group- or world-writable (the `--state-dir` trust
  rule); each file must be a regular file of that user, mode 0600 or tighter, not a symlink, with no other hard link,
  at most 4096 bytes. The directory (not a symbolic link, owned by the user, not group- or world-writable) and the
  file are checked again at every read, and the file is opened without following a link and read only when what was
  opened is a regular file.
- `--allow-insecure-tls-passwords`: lets `n4_create_user` send a password to a station configured with
  `--insecure-tls` (whose certificate is not verified). Without it the tool refuses such a station, in the dry run
  too, because the password would travel to whoever answers.
- `--allow-http-for-tests`: permits `http://` base URLs; for the fake station only. `n4_create_user` refuses an
  `http://` station even with it.
- `--tools PROFILE[,PROFILE...]` (repeatable): list and serve only the tools of those profiles, plus `n4_connect` and
  `n4_help`, which are always listed (see "Tool profiles" below). The default is `all`. An unknown profile is a start
  error (exit 2) that names the known ones.

### Short tool list and `n4_help`

An agent harness sends `tools/list` with every model request, so its size is a running cost. Before this
change the 106 tools weighed about 393 KB (about 98k tokens), 68 % of it descriptions. `tools/list` now sends
**one short description per tool (at most 200 characters)** and **short property descriptions** (the first
sentence, at most 90 characters) in each `inputSchema`. The names, types, enums, defaults and `required`
lists of the schemas are unchanged, so a client validates and fills arguments exactly as before.

The full text is not lost: `n4_help {tool}` returns the tool's complete description and complete input schema,
unchanged, with `listed` (false for a write tool on a server started without `--allow-writes`),
`needs_session` and `annotations`. An unknown name is a tool error that lists the close names
(`unknown tool: station_health; close names: n4_station_health`). `n4_help` is a read tool, always listed; it
needs no session and makes no station request. Call it before the first use of a tool whose arguments or
refusals you do not know.

For a contributor: `go/internal/mcpn4/registry/registry.json` keeps the full text in `description` and the
full `inputSchema` (the source of truth) and holds an authored `short_description` per tool, which the server
refuses to start without and which may not pass 200 characters. The listed property descriptions are derived
from the full ones. A change to either is also a change to the golden `go/internal/mcpn4/testdata/tools/<tool>.json`
(the bytes `tools/list` sends for a read tool); after a deliberate edit regenerate the goldens with
`cd go && go test ./internal/mcpn4/registry -run TestListingMatchesTheToolsListGoldens -update` and review the diff.

### Tool profiles: `--tools`

`--tools core,alarms` lists (and serves) only the tools of those profiles. `n4_connect` and `n4_help` are listed
whatever the selection. The default, `all` (also what `--tools all` means, alone or among others), is every tool,
as before. A tool outside the selection is not served: calling it is refused with the profile it belongs to and
the `--tools` the server was started with. Each tool belongs to exactly one profile
(`profile` in `registry.json`).

| Profile | Tools | What it holds |
|---|---|---|
| `core` | 21 | connect, help, describe_session; navigate, read_slots, list_links, find_dangling_outputs; bql_query, inventory, inventory_snapshot and diff; read_file, spy_page, Px views and audit, list_templates; poll, subscribe_point; list_batches, session_retro_draft |
| `health` | 19 | station_health, station_runtime, license_info, commissioning_report, log_summary, job_leftovers, heap_sample, clock_check; restart and recovery facts (restart_forensics, restart_readiness, restart_state_audit, dr_load_report, power_loss_readiness, restore_facts, backup_preview); behavior and health snapshots and diffs |
| `alarms` | 5 | read_alarms, list_alarm_classes, event_report, alarm_health, alarm_text_check |
| `history` | 8 | read_history, export_history, histories_audit, history_import_audit, totalizer_audit, explain_change, refrigeration_faults, hvac_faults |
| `security` | 7 | read_audit, export_audit, audit_trail_health, no_audit_slots, unaudited_sources, users_audit, security_policy |
| `schedules` | 4 | list_schedule_kinds, read_schedule, schedule_audit, override_audit |
| `drivers` | 4 | global_discover, mstp_report, poll_diagnostics, point_tuning_state |
| `tags` | 8 | read_tags, neql_query, semantic_export, list_tag_dictionaries, tag_coverage, tag_service_audit, relation_explain, neql_cost_probe |
| `write` | 31 | every write tool |

The `write` profile selects the write tools; they are listed and served only when the server also has
`--allow-writes` (and, as always, a write scope). `--allow-writes --tools core` lists no write tool, and
`--tools write` without `--allow-writes` lists none either. `n4_help` with no argument returns the same table
(`profiles`: name, description, `enabled`, `count`, `tools`) and `selected`, so an agent can find the profile of a
tool it needs and the operator can add it to `--tools`.

Size of the `tools/list` reply (bytes, measured by `go/internal/mcpn4/registry/size_test.go`, which fails above the
budget it keeps per selection, so the list cannot silently grow back). The full text before #1543 was 268,785 bytes
read-only and 391,744 with every tool:

| Selection | Bytes | Selection | Bytes |
|---|---|---|---|
| `all` (default, read-only) | 77,150 | `history` | 22,026 |
| `all` with `--allow-writes` | 123,805 | `security` | 7,096 |
| `core` | 14,804 | `schedules` | 3,497 |
| `health` | 18,472 | `drivers` | 4,920 |
| `alarms` | 7,149 | `tags` | 7,642 |
| `write` (with `--allow-writes`) | 47,863 | | |

Each profile's figure includes `n4_connect` and `n4_help`. A new tool or a longer description that passes a budget
fails the test: shorten its `short_description` first, and raise the budget only with the new size and the reason
in the commit message.

Example, one launcher per use of a station: `mcp-n4 --station LAB=https://10.0.0.5 --tools core,health,alarms`.

### Upgrading to v0.5.0

Before v0.5.0 the version-tier gate was manual, so a server started with `--allow-writes`
against a tier B (4.15, 4.3) or tier C station could execute writes. From v0.5.0 the same
command line refuses every execution on that station (dry runs still work) until it is
opted in. When upgrading:

1. List the tier B and tier C stations that this deployment already writes to
   (`n4_connect` reports `tier` and `tier_writes`).
2. Add `--allow-tier-b NAME` only for a tier B build where a PoC already matched; add
   `--allow-tier-c NAME` only for a tier C build where `reg.loadContract`, `loadRoot` and a
   harmless scratch write already succeeded (METHODOLOGY section 5).
3. Otherwise run the PoC or probe first, then restart with the opt-in.

The PoC is `go/bin/live-smoke --apply` (see Live smoke test) with the opt-in passed to that run only: a
scratch folder, its points created and linked, values `set` and read back, the folder removed, rolled back
and removed again. Keep its `--report` file as the PoC record: `ok: true` and the `connect` step's detail
naming the `version` and `tier` it ran on. Point the opt-in's change note at that file, and run it again
for every new build of the station. [ev: issue #985]

Never add an opt-in just to clear a refusal: the opt-in records that the PoC or probe ran.

### Getting the kit and registering it per project

The kit must exist on disk: a checkout on another branch may not contain `mcp-n4-kit/`. When
it is missing, add a worktree of `origin/main` instead of switching the shared checkout:

```
git -C /path/to/niagara-tools fetch origin
git -C /path/to/niagara-tools worktree add /path/to/niagara-tools-main origin/main
export MCP_N4_KIT=/path/to/niagara-tools-main/mcp-n4-kit
```

Register the server once per project, in that project's `.mcp.json` (Claude Code reads it from
the project root). Use an absolute path to the Go binary, and keep the credentials in the
environment that launches the client: never commit them in `.mcp.json`.

Example MCP client entry (Claude Code `.mcp.json`):

```json
{
  "mcpServers": {
    "n4": {
      "command": "/path/to/niagara-tools/go/bin/mcp-n4",
      "args": ["--station", "MyStation=https://10.0.0.5", "--insecure-tls", "MyStation",
               "--allow-insecure-tls-credentials", "MyStation"],
      "env": {"MCP_N4_USER": "<user>", "MCP_N4_PASSWORD": "<secret>"}
    }
  }
}
```

Read tools (all `readOnlyHint`): `n4_connect`, `n4_describe_session`, `n4_navigate`,
`n4_read_slots`, `n4_list_links`, `n4_find_dangling_outputs`, `n4_bql_query`,
`n4_inventory`, `n4_list_batches`, `n4_session_retro_draft`, `n4_read_file`,
`n4_list_px_views`, `n4_px_summary`, `n4_px_binding_audit`, `n4_spy_page`, `n4_station_health`,
`n4_read_history`, `n4_export_history`, `n4_read_audit`, `n4_users_audit`, `n4_security_policy`, `n4_histories_audit`, `n4_license_info`, `n4_read_alarms`, `n4_list_alarm_classes`, `n4_event_report`,
`n4_alarm_health`,
`n4_alarm_text_check`,
`n4_commissioning_report`, `n4_list_schedule_kinds`, `n4_read_schedule`, `n4_schedule_audit`, `n4_override_audit`, `n4_no_audit_slots`, `n4_export_audit`,
`n4_station_runtime`, `n4_read_tags`,
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_job_leftovers`, `n4_heap_sample`, `n4_neql_cost_probe`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`, `n4_restart_forensics`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`, `n4_restart_forensics`, `n4_dr_load_report`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`, `n4_restart_forensics`, `n4_dr_load_report`, `n4_power_loss_readiness`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`, `n4_restart_forensics`, `n4_dr_load_report`, `n4_power_loss_readiness`, `n4_restore_facts`.
`n4_neql_query`, `n4_list_tag_dictionaries`, `n4_tag_coverage`, `n4_list_templates`, `n4_poll`, `n4_subscribe_point`, `n4_audit_trail_health`, `n4_log_summary`, `n4_relation_explain`, `n4_tag_service_audit`, `n4_restart_forensics`, `n4_dr_load_report`, `n4_power_loss_readiness`, `n4_restore_facts`, `n4_backup_preview`, `n4_unaudited_sources`, `n4_explain_change`, `n4_restart_state_audit`, `n4_totalizer_audit`, `n4_history_import_audit`, `n4_restart_readiness`, `n4_health_snapshot`, `n4_health_diff`, `n4_global_discover`, `n4_mstp_report`, `n4_clock_check`.
`n4_list_batches` lists the journaled write batches newest first (`batch_id`, `tool`,
`station_name`, `ts`, `state`, `verdict`, `rollback_of`, `rolled_back_by`): the way to find a
`batch_id` for `n4_rollback`. It reads the journal only and needs no session. The row of an `in-doubt` batch
that stopped after some of its ops also holds `sent` (how many the station accepted), `inverse` (theirs) and
`inverse_plan` (the planned inverse of the whole batch, the op in doubt and the ops never sent included: apply an
entry of it only where a read-back shows its op was applied) (#1787).
The intent record is flushed to disk (fsync) before the write request is sent. A line torn by a write that was
cut short (#1781) is listed as unreadable and blocks only the rollback of a batch whose id its text mentions; the
next record starts on its own line, so it is not lost with the torn one. Every journal line ends with the CRC-32 of
its text (`crc`, #1820): a line that no longer matches was changed after it was written, is listed as unreadable
(`ChecksumError`) and refuses every rollback, because it may have recorded one; compare what it records with the
station before you repair or remove it. A line written by an earlier version has no `crc` and is read as before. A torn line does not block that batch
when it proves to be the intent of its rollback that was never sent (#1787): its text says `intent`, it holds no
zero bytes and nothing else in the file shows its batch. Otherwise the refusal says what to read on the station
before the line is removed by hand.

For an inventory, use `n4_inventory` (networks, devices and points under `/Drivers`, with the
network's built-in `localDevice` flagged `local` and counted apart) or `n4_bql_query` first.
A network is a row of the networks query (a `driver:DeviceNetwork` of any type), wherever it sits
below `base`: with a base above the driver container it is named by its path below the base
(`Plant/Drivers/BacnetNetwork`), a device or point under no network has `network: null`, and a
plain folder is never listed as a network.
Both send `GET /ord/<url-encoded station:|slot:<base>|bql:select ...|view:file:ITableToCsv>`.
The query must be one `select`, `|` is refused (the refusal names the fix: a subtree goes in `base`,
e.g. `base: station:|slot:/Drivers/Net`, never in the query; retro 2026-11-10 row 7), and rows are
capped (default 5000).
A body over 32 MB is cut at its last complete record (a newline inside a quoted cell does not
end one), so a truncated result (`truncated: true`) never carries a torn last row.
An answer that is not a CSV table is an error, never zero rows: an HTML page (by Content-Type
or by its first bytes: a login or error page), an empty body (ITableToCsv writes a header row
even for zero rows; a header-only body is 0 rows), or a record whose cell count differs from
the header's (a ragged row is not padded or trimmed).
CSV headers are the station's display names, which a localized station translates: the
queried `name` column is decoded by its position in the select list, `n4_inventory` reads its
columns by position, and a repeated header is kept as `Type#2`, `Type#3`. With
`output_file: "<name>.csv|.json"`, `n4_bql_query` writes the rows to `<state-dir>/bql/<name>`
(directory 0700, file 0600, never overwritten) and replies without `rows`.
A `where` literal is decoded by BQL (`$20` is a space) while slot names are stored escaped: to
match `Numeric$20Writable40005` write `name = 'Numeric$2420Writable40005'` (`$24` is a literal `$`).
An empty result whose quoted literal holds a `$xx` escape carries a `hint` naming that form; the tool
description says the same.
Besides a station subtree, `base` may be `alarm:` (the alarm database) or
`history:/<station>/<history name>` (one history; the id as `n4_read_history` checks it), each
also accepted after `station:|`. The query there is `select <columns> [where ...] [order by ...]`:
no type is needed and a `from` clause is refused (live, `history:` silently ignores it and
answers the whole history, `alarm:` answers HTTP 404), e.g.
`select timestamp, source, sourceState, ackState where source like '*slot:/Lab/P/*' order by timestamp desc`
or `select timestamp, value, status where timestamp.millis >= 1794808800000 order by timestamp desc`.
It sends `GET /ord/<url-encoded alarm:|bql:<query>|view:file:ITableToCsv>` (or
`history:<id>|bql:...`), the same CSV view and reply shape as a station base, and stays
read-only: a non-select, `|`, a control character or an over-long query is refused before any
request, and so is any other scheme (`file:`, `ip:`, a history id that is not two slot names);
a base under `station:` that is not a slot path keeps its slot-path refusal. Niagara decodes
`$xx` / `$uxxxx` escapes inside a BQL body (`BqlQuery.make`), after the ORD is split on a literal
`|`: the `from` rule of a table base, the no-`from` rule of `n4_neql_query`'s `bql` select and the
length bound also read the decoded text (`bql.DecodeForBql`, one pass of `EscUtil.unescape`; a
malformed escape is refused; live, `select uuid$20from$20control:NumericPoint` on `alarm:` passed
the no-`from` rule before), while a decoded `|` or control character is data (`like '*$7c*'`).
`n4_inventory` still reads station subtrees only.
History records: `n4_read_history(history_id | ext_ord, limit=20, period | start/end, summary=false,
summary_max_rows=100000)` returns
the last `limit` records (at most 1000) of one history, newest first (`order: newest_first`), so
a rollout proves records arrive, not only that the extension runs. Give exactly one of
`history_id` (`/<station>/<history name>`, two slot-name segments as `BHistoryId` parses them;
anything else, `|`, `?`, `;` and spaces included, is refused before any request; the id is matched
escaped, so a `$xx` escape in it is a name character and is never decoded) or `ext_ord`
(a `station:|slot:/...` history extension ORD, resolved with one
`select slotPath, historyConfig.id from history:HistoryExt` at the component holding it). It
sends `GET /ord/<url-encoded history:<id>[?<range>]|bql:select timestamp, value, status order by
timestamp desc|view:file:ITableToCsv>`, then the same ORD with `select count(*)` for
`total_records` (`null` with `total_records_note` when that count fails; a filtered read with no rows
whose count failed also carries `warning`: the status filter may name no field of that history; `n4_read_audit` has no such warning, see the audit trail below). The range is
`period=<id>` (`today`, `last24Hours`, `yesterday`, `weekToDate`, `lastWeek`, `last7Days`,
`monthToDate`, `lastMonth`, `yearToDate`, `lastYear`: the ids `BDynamicTimeRange` accepts) or
`start=<t>;end=<t>` (BAbsTime text such as `2026-11-15T00:00:00.000-06:00`, or a span back from now,
`30m`, `24h`, `7d`, sent as UTC BAbsTime and echoed in `range`; `start` later than `end` is refused), not both. A `history_id` with no `/` is
a history name of the connected station (`NumericWritable` is `/<station>/NumericWritable`; a refusal
names the text given). Rows are
`{timestamp, value, status}` read by position, as the station renders them (localized display
text); `truncated: true` means the range holds more records than were returned. A history the
station cannot read is an error naming the id and how to list ids
(`n4_bql_query` `select historyConfig.id from history:HistoryExt`); an AuthError stays one.
`summary: true` (retro 2026-11-16 M2, "a cuanto llego" in one call) adds one read of every record of
the range, `select timestamp.encodeToString, value.encodeToString, status order by timestamp desc`
(ISO-8601 times with the station's offset, `21.0` instead of the localized `21,0`), and returns
`summary {count, complete, records_scanned, numeric, min {value, timestamp}, max {value, timestamp},
first and last {value, timestamp, status}, status_counts}` over the whole range, whatever `limit`
cut the rows; a tie keeps the earliest record (when the value was first reached). A non-numeric
history has `numeric: false`, `min`/`max` null and a `note`. A record whose status has the `null`
flag (no value: a new COV history writes `0.0 {null}` records at start) and a `nan` or `inf` record
(a faulted source) are counted (`count`, `status_counts`) but left out of `min`, `max`, `first` and
`last` (retro 2026-11-16 M16); then `excluded_from_extremes {null, nan_inf}` counts them, a `note`
says so, and `first_record` / `last_record` are the raw ends when they differ. Other flags (fault,
down, stale, alarm) keep their value and stay in. A range larger than `summary_max_rows`
is summarized from its newest records with `complete: false` and a `note`, and `range_min` /
`range_max` come from `select min(value), max(value) where status.null = false` over the whole
range (localized text, no time: 4.15 has no `group by` and no aggregate that returns the record).
The `where` leaves out null-status records as the summary does (retro M16b; checked live on
4.15.6.20); a `nan` or `inf` record still counts in the station's aggregate. A failed summary read is
`summary: null` with `summary_note`; the rows are still returned.
`cov_hint: true` (station-audits S3) suggests a COV `changeTolerance` from the same read (with `summary: true` too, still one read) and writes nothing: `cov_hint {suggested_tolerance, rule, records_considered, complete, deltas {count, median, p90, p99, nonzero_median, noise_floor, zero_share}, candidates [{tolerance, deltas_within, reduction}], reduction_estimate}`. The rule (also in `rule`): the smallest value of the 1-2-5 series (..., 0.1, 0.2, 0.5, 1, 2, 5, ...) at or above the nearest-rank median of the non-zero |delta| between successive records for which a simulated COV keeps at most half the records; the simulation keeps a record when |value - last kept value| > tolerance, as `BNumericCovHistoryExt.isChange` compares (4.15 source; status changes are not simulated). Records with a `null` status or a nan/inf value are left out; `noise_floor` is the smallest non-zero |delta|. A non-numeric history, fewer than 2 numeric records or a failed read is `cov_hint: null` with `cov_hint_note`.
There is no `output_file`: an export of whole histories is `n4_export_history`.
History export: `n4_export_history(history_ids, period | start/end, max_rows=100000)` (station-audits S2) writes 1 to 20 histories (ids checked like `history_id`, before any request) to ONE CSV file for client reports: one `select timestamp.encodeToString, value.encodeToString, status order by timestamp desc` per history, the newest `max_rows` records of each written oldest first as `history_id,timestamp,value,status` (ISO-8601 times with the station's offset, `21.0` not `21,0`; CSV quoting, CRLF; a cell starting with `=`, `+`, `-`, `@`, a tab or a carriage return is prefixed with `'` unless it is a plain number such as `-3.5`, in every CSV the server writes). The server names the file `<state-dir>/exports/<station>-<UTC time>.csv` (directory 0700, file 0600, never overwritten; the caller never passes a path) and replies `{path, rows_total, per_history [{history_id, rows, truncated}], bytes}`; a history that cannot be read stops the export and removes the file. It reads the station only (`readOnlyHint`, like `n4_bql_query`'s `output_file` and `n4_semantic_export`).
Alarms: `n4_read_alarms(limit=50, source, source_glob, alarm_class, source_state, ack_state, since,
until, open_only=true, state_counts=false)` returns alarm records newest first (`order: newest_first`), by default the open
ones: it sends `GET /ord/<url-encoded alarm:|bql:select timestamp, uuid, source, sourceState,
ackState, alarmClass, priority, alarmData.msgText where <clause> order by timestamp
desc|view:file:ITableToCsv>`, then `select count(*) where <clause>` for `total` (`null` with
`total_note` when that count fails). The default clause is
`(ackState != 'acked' or sourceState != 'normal')`; a `source_state` (`normal`, `offnormal`,
`fault`, `alert`) or `ack_state` (`acked`, `unacked`, `ackPending`) filter replaces it, and
`open_only: false` drops it. `source` (`station:|slot:/Drivers/Net`, each segment a slot name)
becomes `(source like 'slot:/Drivers/Net' or source like 'slot:/Drivers/Net/*' or source like
'local:*slot:/Drivers/Net' or source like 'local:*slot:/Drivers/Net/*')`: that component and
everything below it, in both forms a station stores a source (`slot:/...` and
`local:|station:|slot:/...`), never a sibling such as `/Drivers/NetX`; the clause holds no `|`,
which would end the bql part of the ORD (HTTP 400), `alarm_class` (a slot name) `alarmClass = '<name>'`, and `since` / `until` (BAbsTime text)
`timestamp.millis >= <epoch ms>` / `<=` (a span back from now, `30m`, `24h`, `7d`, is resolved first).
`source_glob` (ORD characters and `*` only: no quote, space, `$` or `|`; `*` also matches an escaped
character) becomes `source like '<glob>'`, e.g. `*slot:/Drivers/Net/D*`. Every value is checked
before any request against its grammar and then as BQL reads it: Niagara decodes `$xx` / `$uxxxx`
inside a BQL body (`BqlQuery.make`; live, `alarm_class=x$27$20or$20alarmClass$20like$20$27$2a`
matched 27 of 27 records), so `source` and `alarm_class` are decoded once like `EscUtil.unescape`
(`bql.DecodeForBql`; `$2427` is the literal text `$27`, as the station reads it) and refused when
they decode to a quote, space, `*`, `|` or control character (to match an escaped slot name
write `$24` for its literal `$`: `My$2420Device` matches the stored `My$20Device`); no quote, wildcard or BQL of the
caller reaches the station; `where` echoes the clause sent. Rows are
`{timestamp, uuid, source, source_state, ack_state, alarm_class, priority, msg_text}` read by
position, as the station renders them (`msg_text` may be a raw `%lexicon(...)%` pattern; once the
source is back to normal the record holds the toNormal text), plus `timestamp_iso`, `normal_time` and
`ack_time` (`encodeToString`: ISO-8601 with the station's offset, `null` for the unset time).
`msg_text_resolved` (every row) is `msg_text` with each `%alarmData.<key>%` replaced by that key of the
record's alarmData, as the station renders it in its locale (`60,0`, `Heating`): when any row has such a
token one more `select uuid, alarmData.<k1>, alarmData.<k2>, ... where <clause> order by timestamp desc`
reads the keys of every returned row at once (distinct keys, each `[A-Za-z0-9_]+`, at most 20; the
`alarmData` column itself is never parsed, its values hold commas) and each row takes its own record's
values by uuid. `%lexicon(...)%` patterns and `%%` stay as written, and a row with no token has
`msg_text_resolved` equal to `msg_text`. A key the record does not hold (the station answers `NULL`) stays
as written and is listed in that row's `msg_text_unresolved`. When the second read fails the rows are kept,
`msg_text_resolved` is `null` on the rows with tokens and `msg_text_resolved_note` says why, never a
failed call [ev: retro lab-415-alarms-and-kit-module Δ6].
`state_counts: true` (default false: one more read) adds `state_counts`: it reads `select sourceState.encodeToString, ackState.encodeToString where <clause>`
and counts every matching record per state: `{source_state: {normal, offnormal, fault, alert},
ack_state: {acked, unacked, ackPending}, records_counted, complete}` (`null` with
`state_counts_note` when that read fails).
Alarm events: `n4_event_report(source | source_glob, history_id, since, until, margin_minutes=15, max_events=10)` answers "how high did it get during that alarm" in one call: it reads `select timestamp.encodeToString, uuid, source, ... normalTime.encodeToString, ackTime.encodeToString, user` (filters checked as `n4_read_alarms` checks them; every record, open or not), one event per record (the alarm database keeps one record per uuid, updated in place on return to normal and on ack), then for each event the `n4_read_history` summary (count, min, max with its time, first, last) over `[alarm_time - margin, normal_time + margin]` (up to now while still active). The history is `history_id`, or the history extension on the alarm extension's parent or on the source itself (`select slotPath, historyConfig.id from history:HistoryExt`, once per source); none found or a failed read is a null `summary` with `summary_note` on that event, never a failed report.
Audit trail: `n4_read_audit(history="audit", target | target_glob, slot, user, operation, period | start/end, limit=100)` answers "who changed overAmpsDelay from 5 s to 3 s" in one call. It reads `select timestamp.encodeToString, operation, target, slotName, oldValue, value, userName ... order by timestamp desc` over `history:/<station>/AuditHistory` (the history `AuditHistoryService` writes), and returns rows `{timestamp, operation, target, slot, old_value, value, user}`, newest first, with `truncated` and `total_records` (the same filters under `select count(*)`; `null` with `total_records_note` when that count fails). When the records query comes back empty the filter is valid and nothing matched: `total_records` is `0` (no count is asked, since a count over an empty result can fail on a station), and `window` `{asked, oldest_record, summary}` bounds the answer (`asked` is the period or `start=...;end=...`, or the whole history; `oldest_record` comes from one extra read `select timestamp.encodeToString order by timestamp asc` over the whole history; `summary` reads "no record matches this filter in <asked>; the audit history reaches back to <oldest_record>"). `warning` appears only when that answer cannot be trusted: the window asked starts before the oldest record (a `start` bound or `period=last24Hours`; the calendar periods begin in the station's zone and are not compared), the oldest record could not be read, or the audit history holds no record at all. A failed records query still fails the call. `target` is stored as the component's slot path without the `slot:` scheme (`/Folder/Point`): the `target` argument takes a component ORD and matches it and everything below it, while `target_glob` is a like pattern over that stored path. `operation` is one of `Changed`, `Added`, `Removed`, `Renamed`, `Reordered`, `Flags Changed`, `Facets Changed` or `Invoked`; logins, logouts, failed logins, time-outs and recategorizations go to SecurityHistory, not here: ask for them with `history="security"` (below), and an `operation` that only SecurityHistory holds is refused here with that hint. Every filter is checked on its decoded form (`DecodeForBql`) before any request. By default the audit history keeps 500 records and rolls.
Security history (#1197, extends `n4_read_audit`; a new tool would have duplicated its filters, window and count): `n4_read_audit(history="security", user, operation, period | start/end, limit=100)` reads `select timestamp.encodeToString, operation, userName, message ... order by timestamp desc` over `history:/<station>/SecurityHistory`, where `BAuditHistoryService` sends `Login`, `Logout`, `Login Failure`, `Logout (Timeout)` and `Recategorized` (only there) and a `Changed` or `Invoked` on a slot whose facets carry `security=true` (those also reach AuditHistory: `BAuditHistoryService.java:108-189`, 4.14.0.162). Rows are `{timestamp, operation, user, message}`, newest first, with `truncated`, `row_count`, `total_records` (`null` with `total_records_note` when the count fails) and, for an empty answer, `total_records` 0 with the same `window` and `warning` as the audit read (the oldest record is read once). `operation` is one of `Login`, `Logout`, `Login Failure`, `Logout (Timeout)`, `Recategorized`, `Changed` or `Invoked`. `target`, `target_glob` and `slot` name columns of the AuditHistory and are refused before any request, as is every filter value that does not pass its check on the decoded form. The reply adds the counts of the window (the `user` and period filters apply; the `operation` filter does not, so "failures this week" stays whole when you list only logins): `failures_by_user` `[{user, failures}]` (the `Login Failure` records, most first, read up to 5000: `failures_note` says when the newest 5000 were all it read), `failures_total` and `timeouts` (the count of `Logout (Timeout)`, 0 when no record matches: the station answers an empty count with a header and no row, #1536); each is `null` with a note when its read fails. A station with no readable SecurityHistory (no `SecurityAuditHistorySource`, or it is disabled) answers `rows` `[]`, `total_records` `null` and a `note` naming it, not an error; an AuthError still fails the call. Read-only, BQL only: no plan, no token, nothing journaled as a station write. The column names are those of `BSecurityAuditRecord` in the 4.14.0.162 code and were not read on a live station (unverified).
Audit export: `n4_export_audit(period | start/end, max_rows=100000)` (#1197) copies both audit histories off the station: both roll (500 records by default) and their records carry no signature or hash (`BAuditRecord.java:41-45`, `BSecurityAuditRecord.java:28-29`), so the copy is the only durable evidence; `n4_export_history` cannot take it (it writes the trend schema `history_id,timestamp,value,status`). It is a new tool because its columns differ per history. Each history is one fixed read (the same select as the read above, no filter), the newest `max_rows` records of the range, written oldest first to its own file under `<state-dir>/exports/`, named by the server (`<station>-audit-<UTC time>.csv` with the 7 columns `timestamp,operation,target,slot,old_value,value,user`, and `<station>-security-<UTC time>.csv` with the 4 columns `timestamp,operation,user,message`; directory 0700, file 0600, never overwritten, CSV quoting and CRLF as `n4_export_history`; cells are the station's text, except that a cell starting with `=`, `+`, `-`, `@`, a tab or a carriage return is prefixed with `'` unless it is a plain number). The range is checked before any request. Reply: `files` `[{history_id, path, columns, rows, first_timestamp, last_timestamp, sha256, bytes, truncated, note}]`, `rows_total`, `range`, `hash_note`. `sha256` is the digest of the file read back from disk, so `sha256sum <path>` later gives the same value. **The hash proves the copy has not changed since the export, not that the station's records were intact before it.** When the read was cut (`truncated` true: `max_rows` or the response size cap) `note` says the file holds the newest records and names the oldest record it holds (`first_timestamp`). A history the station refuses (a station without SecurityHistory) is a `files` entry with `path` and `sha256` null and a `note`, and the other file is still written; with neither readable the call fails and no file is left, and a write failure removes the files already written. Reads the station only; the one write is the local files. Not signed and not sent anywhere; raising the capacity of the histories is a write it does not make; the secured histories of the electronicSignature add-on are not read. Column names unverified on a live station, as above.
The record keeps the argument of an override as sent (#1219): a request of duration 0 reads `permanent` even when the station cut it to the point's `maxOverrideDuration`, and the automatic release at expiry writes no record. So an `Invoked` row on the slot `active`, `inactive` or `override` whose value holds `permanent` or a duration also carries `override` `{requested, max_override_duration, applied_duration, source, basis}`: `requested` is `permanent` or the milliseconds read from the value text (`30 seconds`, `1 hour 5 minutes`, or a bare millisecond count; a text this tool does not read gives `override: null` with `override_note`; a numeric `override` row holds the number in the station's locale, ` : `, then the duration (live on 4.15.6.20: `12,0 : 30 seconds`), so the duration is the text after the last ` : ` and `requested_value` carries the number as that text, `12,0`; `12,0 : permanent` follows from the code and was not seen live); `max_override_duration` is read now from the point's own `maxOverrideDuration` facet, else the station's `sysInfo` facet (`source` names which; `none` when neither is set); `applied_duration` is the request cut to the limit (a request of 0 or above it takes the limit; `permanent` with no limit). `basis` says `as configured now`: the facet at the time of the record is not stored. A target that no longer exists gives `override: null` with `override_note`, a limit that cannot be read gives `applied_duration: null` and `source: not read`; other rows are unchanged. The extra reads are one load per distinct target of the page returned (and one of the station root when a point has no facet of its own), only for those rows. Every reply carries one fixed `note`: changes made by links, schedules, timers, programs, driver reads, an override that expires, and ping write no audit record.
Audit trail health: `n4_audit_trail_health(gap_threshold="24h")` (#1192) reads the station's own record of who changed
what and who logged in: is it on, how much does it keep, and does it show a gap or a clear. AuditHistory and
SecurityHistory belong to a service, not to a history extension, so `n4_histories_audit` does not see them. Read-only, BQL
only (no plan, no token, nothing journaled): `select slotPath, enabled, historyConfig.capacity.encodeToString,
historyConfig.fullPolicy.encodeToString, lastRecord.timestamp.encodeToString from history:AuditHistoryService` and the same
from `history:SecurityAuditHistorySource` below `station:|slot:/Services`, then for `/<station>/AuditHistory` and
`/<station>/SecurityHistory` a `select count(*)` and the newest records (at most 5000; `timestamp`, `operation`,
`userName` and, for the AuditHistory, `slotName` and `target`; one more read for the oldest record when that read was
cut, with a note). The reply has `sources` (per source: `present`, `enabled`, `capacity` `{restrict_by, max}`,
`full_policy`, `last_record_timestamp` and `history` `{id, records, oldest, newest, records_read, full, window, note}`),
`findings` and four lists, each capped at 100 with `counts` holding the totals. Any value the station does not give, and
any read that fails, is `null` with a note; the other items are still returned.
Station log summary: `n4_log_summary(window="24h", top=10, messages_of, messages_top=5, max_records=20000)` (#1195)
counts the station log in one call, so a flood or a new source of errors shows without reading the log by hand. Read-only,
BQL only (no plan, no token, nothing journaled): `select slotPath, enabled, minimumSeverity.encodeToString from
history:LogHistoryService` below `station:|slot:/Services`, then over `history:/<station>/LogHistory` `select severity,
logName, timestamp.encodeToString` for the window (a span: 30m, 24h, 7d; newest records first, at most `max_records`).
The reply has `service` (`present`, `enabled`, `minimum_severity`), `severity_counts` (`severe`, `warning`, `info`,
`config`, `fine`, `finer`, `finest`, zeros included, and `other` for a severity text it does not know, listed in
`other_severity_values`), `loggers` (the `top` busiest by record count, ties by name: `count`, `severities` and the first
and last time stamp of that logger in the window), `total_records`, `records_read` and `truncated`. When the read was cut
at `max_records` (or the byte cap) the counts cover the newest records only and one more `select count(*)` gives
`total_records` (`null` with `total_records_note` when that read fails). Records below the service's `minimumSeverity`
(default `info`) are not kept, so a count never includes them and an empty window is "no kept record", never "nothing
happened"; the `note` says so with the value read from the station. A station with no LogHistoryService gives
`service.present` false, `null` counts and a note, and the history is not read. No message text is returned by default
(a message may hold addresses or names): `messages_of` names ONE logger (letters, digits and `. _ : -`) and adds its
`messages_top` most frequent messages with their counts, each cut at 200 characters. The reply raises no warning from
the counts: no source gives a flood threshold, so reading a count as a flood is the caller's judgment. Not read on a
station yet (live check pending, 4.14.0.162): the `LogHistory` id, the column names `severity`, `logName` and
`message`, the type name `history:LogHistoryService`, the `minimumSeverity.encodeToString` text and how a station
writes the severity cell (the code stores the `java.util.logging` number 1000, 900, 800...; the reply also reads a level
name or a number with grouping). Out of scope: `spy:/stdout`, log files, changing a log level.
- `findings`: `service_absent` (no `AuditHistoryService`: the histories are then not read), `source_absent` (no
  `SecurityAuditHistorySource` below a present service), `source_disabled` (`enabled` is false), `default_capacity`
  (capacity `1:500` and policy `roll`, the type default of both histories: `BAuditHistoryService.java:41-43`,
  `BSecurityAuditHistorySource.java:37-39`, `BHistoryConfig.java:386`, `:415`), `window` (the history holds its full
  capacity and rolls: newest minus oldest is the time the trail really covers) and `full_policy_stop` (full, policy
  stop: it records nothing more).
- Lists: `gaps` (consecutive records more than `gap_threshold` apart), `out_of_order` (a record whose `operation` holds
  the note a clock set back leaves, `(Out of order, actual: <time>)`, matched on the English text), `clear_records`
  (AuditHistory records `Invoked` with slot `Clear` or `Clear before <time>`, with `target` the history cleared and
  `user` null when empty) and `empty_user` (records with an empty user name).
What a finding does and does not prove. `source_disabled` says the property is false now; it does not say when or by
whom: setting `enabled` to false on the AuditHistoryService removes the auditor before the audit call runs, so it leaves
no record in AuditHistory (`BAbstractAuditHistorySource.java:58`, `:239-248`, `BAuditHistoryService.java:79-81`), and
disabling the security source leaves a `Changed` record in AuditHistory and none in SecurityHistory (both read from the
code, live check B1471-G1 not run). A `gap` is a signal to look at, not proof: a quiet station also produces gaps; an
auditor that was shut off shows as one (blocks 112 and 75). `out_of_order` records got the last time stamp
(`BAbstractAuditHistorySource.java:251-262`). A `Clear` record shows that a history was cleared, and an empty user means the
clear ran with no user in its context (`LocalDbConnection.java:359-417`; live check B1471-G2 not run). An empty `user` is a
record written with no user in its context, not an unknown person. The tool never says "compliant" or "not compliant" and says
nothing about 21 CFR Part 11 or any other rule; the secured histories of the electronicSignature add-on are not read
(gap B1471-G4), and enabling a source or raising a capacity is a write it does not make. Not run on a station: the
`history:AuditHistoryService` / `history:SecurityAuditHistorySource` BQL type names, the `enabled` and `fullPolicy` cell text, and the
wording of the out-of-order note on a station set to another language.
User accounts: `n4_users_audit(unused_days=90, max_users=500, permissions_on=None)` (station-audits S14) lists every `baja:User` under `Services/UserService` with `full_name`, `enabled`, `locked_out`, `expiration`, `roles`, `role_resolves` and `unresolved_roles` (against `Services/RoleService`), `admin_role` (a role that is `baja:AdminRole` or grants `super`), `auth_scheme`, `prototype` and `last_login`, the newest `Login` record of `history:/<station>/SecurityHistory` (4.x writes logins there, not to the AuditHistory). `flags` are `disabled`, `expired`, `locked`, `no_recorded_login`, `unused` (an enabled user with no login within `unused_days`, claimed only when the login records read reach back past the cut-off), `admin`, `unknown_role`, `password_never_expires` and `auto_logoff_off`; `unused`, `logins_since` (the oldest login record read), `counts`, `masked_slots` and `notes` close the reply. It is fail closed: only the slots named above are read for their value, `email` and `cellPhoneNumber` show only `<set>` or `""` under `contact`, and every other slot (the authenticator and its password hash, `permissions`, vendor or dynamic slots) is only named in `masked_slots`. Two more reads per user (#1193) add the only authenticator slots returned: `password_aging` holds `expiration` (the password's own expiration, from `authenticator/passwordConfig/expiration`; `null` is the type default, never), `never_expires` and `force_reset_at_next_login` (`authenticator/passwordConfig/forceResetAtNextLogin`), and `sessions` holds `auto_logoff_enabled`, `use_default_auto_logoff_period`, `auto_logoff_period_ms` (the user's own period, in force only when `use_default_auto_logoff_period` is false; compare `n4_security_policy`'s default) and `allow_concurrent_sessions` (`autoLogoffSettings` and `allowConcurrentSessions` of the user). `password_never_expires` flags a user whose own expiration is `null`: the global expiration interval expires nobody then. `auto_logoff_off` flags `auto_logoff_enabled` false. The passwordConfig is asked for by the ORD of its `expiration` slot and only `expiration` and `forceResetAtNextLogin` are taken from the answer; the station answers a slot's ORD with its component, so the rest of that component (and of the user, for `sessions`) may cross the wire to the server but is dropped before the reply, and the reply names no other slot, hash or history entry. A slot the station omitted is read as its type default (expiration `null`, force reset false, auto logoff on, 15 minutes, concurrent sessions allowed). A passwordConfig that cannot be read (another authenticator type, a station that answers with another component) leaves `password_aging` null and its flag unset, with a note; the same for `sessions`. These are settings read from the station, not a compliance verdict. The slot paths come from the Niagara 4.14.0.162 classes (block 1471) and are not yet confirmed on a live station. A named slot typed `baja:Password` or holding a non-scalar value is masked too. `full_name`, `prototype` and `auth_scheme` are returned exactly as the station holds them, so text an integrator typed there (even a secret) comes back verbatim. A verdict the evidence cannot support is null: without the RoleService `role_resolves` and `admin_role` are null, without the SecurityHistory `last_login` is null with a note, and `no_recorded_login` means no `Login` record since `logins_since`: the SecurityHistory rolls, so it never proves a user never logged in, and an empty history sets neither it nor `unused`.

Effective permissions on a component (#1273): `n4_users_audit(permissions_on="station:|slot:/Drivers/Plant/AHU")` adds to each user `permissions_on_target` (the letters of the bits the user's roles give on that component: `r` `w` `i` operator read, write, invoke and `R` `W` `I` the same for admin, in that order, `""` for none), `permissions_on_user_object` (the same on the user's own account) and `differs`, which answers "can this operator write that equipment?" and catches a module that gates on the rights on the user's own account. The reply adds `permissions_on {ord, applied_category_mask, mask_from, user_objects {category_mask, mask_from}, basis, not_applied}`. It is read-only (no plan, no token, nothing journaled; the ORD is checked before any read) and a reading of the algorithm of `BUser.getPermissionsFor`, not a login and not a test write: the applied category mask of the component (its own `categoryMask`, else its parent's, up to the root; `mask_from` names the component that set it) is looked up in the permissions map of each enabled role of the user, and the letters of the categories in the mask add up; an admin role or a map of `super` gives every bit on both. The reads are the ones the audit makes (roles, their permissions maps, the users' slots) plus one load per component from the target up to the root (and the UserService, for the user objects). `not_applied` names what the reading leaves out: app-provided permission maps, a forced credential reset, operator read from a descendant, the write bits removed on a super user's account for a user who is not one, and whether the account is enabled, locked out or expired (the bits are those of its roles). Where the station sends no category mask up to the root, a mask or a role's permissions map that does not read, or a target it will not load, the bits and `differs` are `null` with a note, never a guess. **Live check on 4.15.6.20 (lab, 2026-12-13):** `categoryMask` is not a slot: the load node of a component carries its own mask in the field `c` ("2" on the UserService, the SecurityService and the RoleService, "1" on the station root, no field on a component with none; the same text a BQL `categoryMask` column prints, and the spy page prints `appliedCategoryMask` too), so the slot the reader first asked for was never there and every mask read as none. The numbering of the categories against the permissions map and the text of a mask of several categories (assumed a comma list, as `3,5`) are not confirmed: the lab station has only the super user roles. Not done: the two-user proof (two test users whose computed bits are set against a refused and an accepted write made as each).

Security policy: `n4_security_policy()` (#1193, read-only: no plan, no token, nothing journaled) returns, in `user_service`, the UserService `lockOutEnabled`, `lockOutPeriod`, `maxBadLoginsBeforeLockOut`, `lockOutWindow` and `defaultAutoLogoffPeriod`, and in `authentication_schemes` each scheme under `Services/AuthenticationService/authenticationSchemes` with its `globalPasswordConfiguration` (`passwordStrength.minimumLength`, `maximumLength`, `minimumLowerCase`, `minimumUpperCase`, `minimumDigits`, `minimumSpecial`, `expirationInterval`, `warningPeriod`, `passwordHistoryLength`, `minPasswordChangeInterval`). Each setting is `{value, default, is_default}` (`unit: "ms"` for a duration: value and default are milliseconds); the default is the Niagara 4.14.0.162 type default (lock-out on, 10 s, 5 attempts, 30 s window; default auto logoff 15 min; strength 10 to 64 characters with 1 lower, 1 upper, 1 digit and 0 special; expiration interval 365 days with a 30 day warning; history 2; minimum change interval 1 day). A slot the station omitted is at its default; a value that is not a plain scalar of the expected kind is `null` with a note. A scheme without a `globalPasswordConfiguration` (for example `X509Scheme`) is listed with `password_configuration: null` and a `note`, not an error; an unreadable service is `null` (`user_service`) or empty (`authentication_schemes`) with a note. The expiration interval alone expires nobody: a user whose own expiration is `null` never expires (`n4_users_audit` flags it). The doc text "Password History Length (5 or 10 characters)" is wrong for 4.14: the slot is a count with default 2. These are settings read from the station, not a compliance verdict; the slot paths come from the Niagara classes and are not yet confirmed on a live station.
Alarm health: `n4_alarm_health(window="24h", chatter_threshold=10, unacked_days=3, top=10)` answers
"how healthy are my alarms" with two fixed reads of `alarm:` and no write:
`select source, normalTime.encodeToString where timestamp.millis >= <now - window>` and
`select source, sourceState.encodeToString, ackState.encodeToString, alarmClass, timestamp.encodeToString`
over the open records (`(ackState != 'acked' or sourceState != 'normal')`), each capped at 100000
records. The server groups them: `chattering` `[{source, transitions, records}]` (a source stored as `slot:/a` or `local:|station:|slot:/a` is
reported once as `station:|slot:/a`; a record in the
window is one transition out of normal, plus one back when its normal time is set; sources at or
over `chatter_threshold`), `offnormal` `[{source, source_state, alarm_class, since, records}]` (sources
with an open record not back to normal, once per source, `since` the earliest, oldest first), `unacked_older` `[{source, alarm_class, ack_state, alarm_time,
age_days}]` (not acknowledged, alarm time more than `unacked_days` days old) and `top_sources`
`[{source, count}]`. Each list keeps `top` entries (1-50); `counts` holds the full numbers and
`truncated_note` names each cut list or capped read. `window` is a span (`30m`, `24h`, `7d`).
The alarm database head-room (#1191) adds one slot load, `Services/AlarmService/alarmDbConfig` (its `capacity` slot),
and one `select count(*)` over `alarm:`: `db` is `{records, capacity, fraction, capacity_source}`, and `warning` is set
from 90 % full. The file database keeps 500 records by default and at most 250 000 (`BFileAlarmDbConfig.java:39-46`,
4.14.0.162; the default and the limit are code-certified, not read from a station), and when it is full the oldest
records are trimmed without notice (block 1189 §1189.2). A load leaves a slot out at its declared default: when the
`capacity` slot is missing from a `FileAlarmDbConfig` the capacity is 500 and `capacity_source` says it is the declared
default; the type name and this omission are not yet checked on a station. A capacity that cannot be read (no such
component, a slot that is not a whole number, a configuration that is not the file database and omits the slot) or a
count that fails leaves `db` null with `db_note`, never a guess; the other items are still returned.
`remote=true` (#1217, default false; without it nothing more is sent) adds `remote`, the alarms that still wait to be
sent to each remote station. A station that loses the link to a Supervisor queues no alarm on disk: on reconnect it
replays from its own alarm database every record of the classes routed to it whose `lastUpdate` is later than the
`lastSendTime` mark of its `NiagaraStation` (no limit; `ND/BNiagaraAlarmDeviceExt.java:352-368`, `:411`, `:478-484`;
the mark is persisted, `:107`, and set to the largest `lastUpdate` of a batch after the receiver confirmed it,
`ND/BAlarmChannel.java:200-230`, `:249-277`), and the file alarm database evicts the record with the oldest alarm time
on every append over its capacity, reading no ack, open or delivery state (`AD/AlarmStore.java:680-690`; capacity 500 by
default, `BFileAlarmDbConfig.java:39-46`), so an alarm can be evicted before the link returns. `remote` is `{stations,
recipients_truncated, note}`; each station that an `alarm:StationRecipient` names (the recipients, the classes linked to
them and the station's mark are read as `n4_list_alarm_classes(audit=true)` reads them: the station join of #1212) has
`{station, recipients, classes, last_send, pending_replay}`:

- `pending_replay` is `{count, oldest_alarm_time, records_before_trim}`: `count` is `select count(*) where
  (alarmClass = '<class>' or ...) and lastUpdate.millis > <mark>`; when some wait, `oldest_alarm_time` is read by one
  row ordered by `timestamp` and `records_before_trim` is how many more appends the database can take before the oldest
  pending record is the oldest of all, `(capacity - records) + the records older than it` (one more count; the capacity
  and records are the `db` head-room above). Count 0 has no oldest time and no `records_before_trim`.
- `pending_replay` is the string `never_sent` for a null mark (the station was never sent an alarm: not 0, not counted),
  the string `not_checked` with `pending_replay_note` where the station join is missing (the recipient names no
  station or none exists, the NiagaraStation list was not read, no class is routed to the station, the mark is no
  time), and `null` with `pending_replay_note` when the count failed. `records_before_trim` alone is `not_checked`
  with `records_before_trim_note` when the capacity or the count it needs is missing; the count stays.
- `remote.note` is fixed: records below the mark that were never sent (a disabled window, a restart, a failed batch
  after a newer one succeeded) cannot be found by any query. `remote` is `null` with `remote_note` when the recipient
  scan could not be read.
- Requests, all read-only: the recipient scan of `n4_list_alarm_classes(audit=true)`, then per station with a mark the
  count, and when some wait the oldest (one row) and one count of the older records.
- Not run on a station: that the alarm database answers the `lastUpdate.millis` predicate over BQL (the lab proof of
  the issue; if it does not, the field stops at the mark and its age) and the time of a count over the alarm
  database; the trim itself was never exercised (gaps B1476-G1, B1476-G2). Out of scope: forcing a replay or moving
  the mark (writes) and the Email, SMS and printer recipients.

Histories audit: `n4_histories_audit(base, exclude_services=true, stale_factor=3, stale_min=10m, cov_max_age=24h, capacity_warn=0.9, max_histories=500, min_interval, future_margin=5m)` answers "what is wrong with the histories" in one read-only call. It reads `select slotPath, type, enabled, historyConfig.id, historyConfig.capacity.encodeToString, historyConfig.fullPolicy.encodeToString, historyConfig.interval.encodeToString, lastRecord.timestamp.encodeToString, historyName.encodeToString, changeTolerance.encodeToString, status, faultCause from history:HistoryExt` and `select slotPath from control:ControlPoint` below `base`, then one `select count(*)` per distinct record-capped history id that has recorded (`count_reads`, at most `max_histories`). It returns `no_history` (control points with no history extension right below them; points under `slot:/Services` are left out unless `exclude_services` is false, `services_excluded` counts them), `disabled` (`enabled` false), `stale` (last record older than the larger of `stale_factor` x the collection interval and `stale_min`, or than `cov_max_age` for a COV history, or never recorded; `stale_min` exists because the history service writes in batches, so a 5 s history's newest record shows up about 20 s late), `near_capacity` (records at least `capacity_warn` of a `1:<records>` capacity; `severity` warning for full policy `stop`, where recording stops when full, info for `roll`, where the oldest records are overwritten) and `colliding_ids` (one history id recorded by several extensions), each capped at 100 items with `counts` holding the totals. A read cut at its cap sets `truncated` and leaves `no_history` unchecked (`counts.no_history` null with `no_history_note`). Capacity `0:0` (unlimited) and `2:<bytes>` histories are not measured (and are left out of the `storage` estimate). The count reads (and the flat reads of `flat=true`) run four at a time (not measured live: the 140 s of
the retro was one by one); every list keeps the order of the extensions read, and `requests` and `elapsed_ms` report
the cost.
`storage` (#1191) is the flash head-room, from the same extension read (one more column, `changeTolerance.encodeToString`)
and one slot load of the `SystemService` for its `model` (that load is not counted in `requests`, and `storage.notes` says so). `estimated_bytes` is
what the enabled numeric histories capped by record count (`1:<records>`) would take on the flash, computed from each
capacity by the vendor's formula `1664 + ceil(capacity / 340) x 4096` bytes per history (block 1463 §1463.3, documented
there, not checked on a station); capacities 500, 340, 341 and 8 640 give 9 856, 5 760, 9 856 and 108 160 bytes. It is
a computed figure, never a measurement: the real size of the history files and the free flash have no read-only source
(block 1463 gaps G1 and G2), the formula is for numeric records only, and the figure is the capacity as configured, not
what the histories hold now. A history id recorded by several extensions counts once; disabled extensions are left out
(`counts.disabled_left_out`). `histories` lists them `{history_id, ext, capacity, estimated_bytes}`, largest first, at
most 100 (`estimated_histories` is the total). `not_estimated` counts the numeric histories left out because their
capacity is `0:0` (unlimited), a byte capacity (`2:<bytes>`), zero or unreadable; `not_numeric` counts the boolean, enum
and string histories, for which the formula does not apply. `cov_zero_tolerance` lists the numeric COV histories whose
`changeTolerance` is 0 (the default, so every change is a record: `BNumericCovHistoryExt.java:99`):
`{history_id, ext, change_tolerance}`; a station that sends no such column gives `null` with `cov_zero_tolerance_note`. A station
that refuses the select with the column (any failure but an authentication error) is asked the original 9-column select once
more (the retry counts in `requests`); `cov_zero_tolerance` is then `null` with a note that the station refused the column, and every
other field of the audit is what the 9-column select gives. If the retry fails too, the audit fails as it did before the column.
An extension whose cell is not a number is counted in `counts.tolerance_not_answered`. `fast_interval` lists the
interval histories faster than `min_interval` (`30s`, `5m`, `1h`, `1d`; `{history_id, ext, interval}`); it is empty
unless `min_interval` is passed, there is no default finding. `host_model` is the `SystemService` `model` (null with
`host_note` when it is not read); on a JACE-9000 (the model holds `jace` and `9000`) `vendor_limit` sets the estimate
against 10 000 histories of 8 640 records each (1 081 600 000 bytes, about 1.0 GiB of its eMMC): that is the vendor's
recommended limit, not a licence or a hardware limit. Not verified live: whether a BQL select of `changeTolerance` over
all `history:HistoryExt` types answers for the types without that slot (the fallback above covers a refusal), the `model` text of a JACE-9000, and the type
name of the alarm database configuration.
Clock findings (#1285, argument `future_margin=5m`): a `stale` history says nothing of why. The extension read has two more
columns, `status` and `faultCause`, so the same call names two causes (no new request when the columns answer; the
station's own time comes from one slot load of the `SystemService` `systemTime`, shared with the `model` read above and not
counted in `requests`). After a clock step back, or a boot with a wrong date, a history extension drops every record until the
clock passes the last stored stamp, sits in fault and recovers by itself (`BHistoryExt.append`: a record is refused when its
stamp is not past the last stamp plus the tolerance, 0 for a COV extension and half the interval for an interval extension;
no exception, no log line; block 1482 §1482.3.3). `blocked_by_clock` lists each enabled extension whose `faultCause` starts
with "Cannot append out-of-order or duplicate record": `{history_id, ext, status, time, blocked_until, blocked_until_basis}`,
`time` the stamp after "Next append can occur after" (`null` with `time_text` when the text does not read as a time, never a
guess) and `blocked_until` computed from it (plus half the interval for an interval extension, the text understates that wait;
the stamp itself for COV; `null` when the interval is unreadable). `future_last_record` lists the histories whose last record
is more than `future_margin` (our margin: no platform source gives one) after the station's time: `{history_id, ext,
last_record, ahead_s}`; one record stamped in the future blocks its history until real time reaches it, and removing that one
record without clearing the history was not traced (gap B1482-G7: no write here). A stale history in `blocked_by_clock` is not a
poll or wiring fault and recovers by itself; one in `future_last_record` will not before then (`clock_note` says so when a list
is not empty). A healthy history, or one stale for another reason, is in neither list. A list is `null` with a `not_checked`
note (`blocked_by_clock_note`, `future_last_record_note`) when the station sent no such columns, refused them (the 9-column
select is then rerun, counted in `requests`) or, for the future list, when its time cannot be read; `counts` has no entry for it
then and every other field is unchanged. Not verified live: a real fault text (needs a clock step on a copy station, gap
B1482-G1) and the textual form of the stamp in it (the fixtures use the ISO form of `lastRecord`); the columns answer on 4.14.0.162
for an interval extension (`{ok}`, empty cause), the other types were not read.
`flat=true` adds `flat`, the histories that held one value for `flat_days`. `flat_scope=sensors` keeps interval
histories and COV histories of a temperature, humidity, pressure, flow, ppm or lux point, so settings and enums
that hold one value are not listed; `flat_down=true` moves a flat history whose point is down, stale or in fault
to `flat_down` (a device that is down, not a placeholder). Both read the control points' `status.bits` and `facets`
once; if that read fails, `flat` keeps every history and a note says so.
`pending_rename` lists the history extensions whose stored id differs from the name their `historyName` pattern gives
now (#1294). After a point is renamed its extension keeps the old history id (and keeps recording under it) until
something makes the extension resolve the pattern again: its next start (a reboot, a power cut), an enable, an edit of
`historyName`, the Update History Id action, or the first append after the history handle was lost. Then the history is
renamed in place with its records, and whatever keys on the old id (a Supervisor import, a JACE export, a chart, a
report) breaks without any change made that day. The audit reads the pattern in the same select as the rest (a wider
select, no extra request), computes patterns made of literals, `%parent.name%`, `%parent.parent.name%` and `%name%`
from the extension's slot path (literals get the slot-name escape, names from the path are already escaped) and
compares the result with the name part of the stored id. Each item is `{ext, stored_id, resolved_id, trigger, deferred}`
with `trigger` "next start of the extension"; a disabled extension is listed with `deferred: true`, since it resolves
only when enabled. A pattern with any other token, an unclosed `%` or a token that reaches above the station goes to
`unresolvable` (`{ext, stored_id, pattern}`), never to `pending_rename`; an empty pattern counts in `not_answered`
as `history_name`. A stored id with a `_cfg<n>` suffix is no special case: on 4.15.6.20 an interval change leaves the old
data under that name and the extension keeps its id, so the suffix does not hide a rename. `pending_rename_note` (present with a non-empty list) says the stored id changes at the next
start, an enable, an edit of `historyName` or Update History Id, not at the rename. Read-only; the lists keep the
100-item cap and `counts` holds the totals. `%name%` is taken as the extension's own name (inferred from the order of
`pattern.format(this)`, not yet run on a station), and how the station prints a stored id with an escaped slot name is
not yet proven (gap B1485-G1).
`orphaned` lists the histories stored on the station that no history extension holds (#1295): deleting a point or its
extension leaves the history, its file and its records for good; it keeps its disk space and its place in the licence's
history limit (above the limit the station drops the extra histories from its index at boot), and a new enabled
extension that resolves to the same id adopts it silently and appends after its last record when the record type and
interval match. The audit makes one extra read, the `localHistory` spy page (the page `n4_station_health` `platform`
reads for `history_db`; a spy read, not an ORD request, counted in `requests`). The history names come from the page's
links, one per stored history; the record counts from its table, which has a row only for the histories opened since
the station booted (without a row the audit makes one `select count(*)`). An id is `/<station>/<name>`; the ids every
extension holds (enabled or not) are subtracted. The page does not say a history's record type, and the History space
gives no way to read it, so the audit reads each candidate's newest record, `select timestamp.encodeToString,
value.encodeToString, status`, four at a time (at most 300 candidates; the rest are named in `notes` and set
`truncated`). Only the trend records (`BTrendRecord`: Numeric, Boolean, Enum and String trends) have a `status`, written
`{ok}`; the log, audit and security audit records and the batch job and vendor event records of services have none
(`BAuditRecord` has a `value` but no `status`). A candidate whose newest record has a status stays in `orphaned`;
one with no status (NULL), or one the station says has no `status` column, goes to `service_histories`
(`{id, records}`, with `service_histories_note`: written by a service or module, not adopted by an extension), such as
LogHistory, AuditHistory, SecurityHistory, the batch job histories and a vendor's event history. A history whose type
cannot be told (no record yet, a status that is not `{...}`, a failed read) stays in `orphaned` with `read_note`.
The "no status means service" rule is read from the record classes, not yet proven on a station for the batch job and
vendor records.
Each `orphaned` item is `{id, records, last_record, source_path}`: `source_path` is always null, since the page does not
carry the recorded source (the per-history page was not read); `read_note` appears when a read failed or the type could
not be told, with the field null when it failed; `config_split_of` names the held id when the orphan is that id plus
`_cfg<n>`: on 4.15.6.20 an edit of the collection interval leaves the old data under that name and the extension keeps
the original id. The page names histories without the station segment, so imported histories (a Supervisor's copies of
a JACE's) cannot be told apart from local ones: there is no `imported_histories` split. `orphaned_note` says an orphan
counts against the history limit and that its adoption by a new extension is silent. Both lists are capped at 100 with
`counts` holding the totals; a cut page sets `truncated`. When the check cannot be made (`base` is not the whole
station, the extension read was cut, the station's name is unknown, the page is forbidden or unreadable, or it lists
no history while extensions hold ids) `orphaned` and `service_histories` are null and `not_checked.orphaned` says why:
never an empty list. The finding is "orphaned", not "unused": the history may still be wanted; `n4_remove_history`
still refuses it (no extension records into it).
`n4_list_alarm_classes()` runs `select slotPath, name, priority, ackRequired, totalAlarmCount,
openAlarmCount, inAlarmCount, unackedAlarmCount from alarm:AlarmClass` and
`select slotPath, type from alarm:AlarmRecipient` at the station root; `priority` is decoded to
`{toOffnormal, toFault, toNormal, toAlert}` (0-255) and `ack_required` to the same keys with
booleans (a value in another form is returned as its text). A class routes alarms to a recipient
(console, email, station and other `alarm:AlarmRecipient` types) through a link stored on the
recipient, from the class's `alarm` topic to the recipient's `routeAlarm` action: each recipient
is loaded two levels deep (at most 50, `recipients_truncated` beyond), a link source given by
handle is resolved against one load of the folder holding the classes, and each class lists
`recipients: [{path, type, link_name}]`; `recipients` lists each recipient with its `classes`,
`unresolved_links` the `routeAlarm` links whose source is not a listed class.
`n4_list_alarm_classes(audit=true)` answers "where do my alarms go" from the same reads (no extra
request, except one BQL select over `niagaraDriver:NiagaraStation` when a Station recipient exists and one over
`email:OutgoingAccount` when an email recipient exists): `unrouted_classes` `[{path, name}]` are the classes no recipient is linked to
(`unrouted_note` when an unresolved link or an unread recipient may route one of them),
`audit_counts` counts classes, unrouted classes, recipients read and recipients with problems,
and each recipient gains `settings`, `at_default`, `masked_slots` and `problems`. `settings` fails
closed: a value is returned only for an allowlisted slot of a known type (every recipient type:
`transitions`, `daysOfWeek`, `timeRange`, `routeAcks`; `email:EmailRecipient` also `to`, `cc`, `bcc`,
`emailAccount`, `language`; `alarm:StationRecipient` also `remoteStation` (the type has no
`lastFailureCause`, `status`, `persistent` or `retryInterval` slot); `alarm:ConsoleRecipient` also `status`, `defaultTimeRange`).
Every other slot, and every slot of any other recipient type (a custom webhook or Telegram
recipient included), reads `"<set>"` or `""` and is named in `masked_slots`. An email recipient's
`to`, `cc`, `bcc`, `emailAccount` and a station recipient's `remoteStation` read as `""` when the
station omits them at their empty default, named in `at_default`. `problems` reads the raw values
and never quotes one off the allowlist: an email recipient with no address in `to`, `cc` or `bcc`,
or one that is not an email address; a station recipient with no `remoteStation`; `transitions` or
`daysOfWeek` empty; an empty `url`, `chatId` or `webhook` slot; a last delivery failure
(`lastFailureCause`, only on a type that has the slot, its text quoted only where allowlisted).
A Station recipient's delivery state is not on the recipient but on the `alarms` extension of the
NiagaraStation its `remoteStation` names, so each one with a `remoteStation` also gains
`delivery: {station_exists, station, enabled, status, last_send, last_send_failure,
last_send_failure_cause, worker_state}` from one `select slotPath, name, enabled, status,
alarms.workerState, alarms.lastSendTime.encodeToString, alarms.lastSendFailureTime.encodeToString,
alarms.lastSendFailureCause from niagaraDriver:NiagaraStation` (times as ISO text, `null` when never;
the cause cut to 200 characters), and the problems `station_not_found` (no station of that name),
`station_disabled`, `station_fault` and `send_failing` (the failure time is later than the send
time, or a failure exists and no send succeeded; the cause is quoted). When the station list was
not read, is cut at the row limit without the name, or holds the name twice, `delivery` is `null`
with `delivery_note` and the problem `delivery_unread`: the recipient is not counted as clean. A
Station recipient with an empty `remoteStation` has `delivery: null` with a note.
An email recipient's account (#1214) is not on the recipient either: the audit used to return the account's name and
check the addresses, but every place an alarm email is dropped is in the outgoing account (`BOutgoingAccount.java:179`,
`:189-195`, `:451-453`, `:472-477`, `:490`, `:500`; `BEmailRecipient.java:142-144`). Each email recipient with an
`emailAccount` gains `account: {exists, enabled, status, persistent, queue_size, max_queue_size, number_sent,
max_sendable_per_day, number_discarded, last_discard, last_discard_cause, pollrate, last_poll_failure_cause}`, joined by
account name from one `select slotPath, name, enabled, status, persistent, queueSize, maxQueueSize, numberSent,
maxSendablePerDay, numberDiscarded, lastDiscard.encodeToString, lastDiscardCause, pollrate, lastPollFailureCause from
email:OutgoingAccount` (read-only, sent only when an email recipient exists; a value the station did not give is `null`).
It fails closed like `settings`: the select names its columns, and `hostname`, `account`, `password`, the authenticator
and every other slot are never read. The two cause texts, `last_discard_cause` and `last_poll_failure_cause`, are quoted
(cut to 200 characters) only because they are allowlisted here. The problems are `account_not_found` (the recipient
names an account that does not exist: `exists` is `false`), `account_disabled`, `not_persistent` (the queue is in memory,
so a station restart loses it; the guide says Persistent "prevents lost email in the event the station stops"),
`discarding` (`number_discarded` above 0, the last time and cause quoted), `near_daily_cap` (`number_sent` at 90 % or
more of `max_sendable_per_day`, where the account drops new email and clears its queue) and `queue_near_full` (the same
rule on the queue). An email that was dropped at any of these points is not rebuilt: nothing replays it from the alarm
database on the email path (inferred, not run). A recipient with an empty `emailAccount` has `account: null` with
`account_note` and no problem; a select that failed or was cut leaves `account: null` with `account_note` and the
problem `account_unread`, so the recipient is not counted as clean. Not run on a station with an EmailService: the
column names and the type spec `email:OutgoingAccount` are those of the decompiled class (gap of block 1476 §1476.6).
Out of scope: sending a test email, clearing a queue, changing the account, incoming accounts and the Station recipient
path (#1212).
Live check (not yet run on a station, #1212): on Niagara 4.14.0.162 run the select above against a
station with a Station recipient and confirm the four `alarms.*` column names answer (a 400 means a
name is wrong: the audit then reports `delivery_unread`), the `status` and `enabled` text of a
disabled and of a faulted NiagaraStation, and that a refused send moves `lastSendFailureTime`.
Creating an alarm class has no dedicated tool; the recipe is three ordinary writes, each with its
dry run and token: `n4_create_component(parent_ord: "station:|slot:/Services/AlarmService",
name: "Critical", type: "alarm:AlarmClass")`; `n4_set_slot(ord: "station:|slot:/Services/AlarmService/Critical",
slot: "priority", value: "toOffnormal=10;toFault=20;toNormal=200;toAlert=30;", value_type: "baja:Simple")`
(the `BAlarmPriorities` encoding, every transition followed by `;`) and
`n4_set_slot(..., slot: "ackRequired", value: "7", value_type: "baja:Simple")` (the
`BAlarmTransitionBits` encoding is hexadecimal bits: 1 toOffnormal, 2 toFault, 4 toNormal,
8 toAlert; `7` is all but toAlert, `f` all four); then route it with
`n4_create_link(source_ord: "station:|slot:/Services/AlarmService/Critical", source_slot: "alarm",
target_ord: "station:|slot:/Services/AlarmService/ConsoleRecipient", target_slot: "routeAlarm")`,
once per recipient. Check the result with `n4_list_alarm_classes`.
`n4_alarm_text_check(base="station:|slot:/", max_rows=5000)` is kit rule LC9 made mechanical, the live twin
of `bog-nav <bog> alarm-text` (same rule names and rows): one `select slotPath, toOffnormalText, toFaultText,
toNormalText from alarm:AlarmSourceExt` below `base` (subtypes included); each finding is `{level: WARN, rule, path,
slot, token, text}`: `parent-path` for a `%...%` token rooted at no `BAlarmRecord` field (`%parent...%`, `%out.value%`;
the texts resolve against the alarm record), `empty-tonormal` for a `toOffnormalText` with an empty `toNormalText`
(the return to normal blanks `msgText`), `bad-format` for a text BFormat cannot parse (a `%` that never closes:
it shows as `ERROR <text>`; write `%%` for a literal percent); `%alarmData.<key>%`, record fields, `%lexicon(...)%`
and `%%` pass.
Px views and other station files (METHODOLOGY section 9): `n4_list_px_views(root)` runs
`select slotPath, displayName, pxFile, media from baja:PxView` and returns `display_name`,
`px_file` (e.g. `file:^px/General.px`) and `media` per view; `slot_path` / `owner_path` are
null when the station answers `NULL` (a PxView is a property value, not a component).
`n4_read_file(file_ord, max_bytes=2097152, output_file=None)` sends
`GET /file/<path>` for `file:^px/General.px`, `station:|file:^px/General.px` or
`px/General.px`. It refuses `..`, `|`, `:`, absolute paths, directories, names ending in
`.` or a space (Windows aliases of another name) and `.bog` / `.bog.gz` before any request; returns text for text types and size, `sha256` and `content_type` for
the rest; `status` is `ok`, `forbidden` (403) or `not_found` (404). With
`output_file: "<name>.<ext>"` the complete bytes go to `<state-dir>/files/<name>` (0600,
never overwritten; a truncated read is not saved). `n4_px_summary(file_ord, max_bytes,
max_items=200)` fetches a `.px` and returns its media, imported modules, canvases and
`viewSize`, layers, widget and binding counts, bound ORDs grouped by component, images,
included Px, charts and label texts, without the XML.
`n4_px_binding_audit(root, file_ord, base, max_views=50, max_bindings=500)` (station-audits
S15) reports the Px bindings whose ORD does not resolve: every view below `root` (the
`n4_list_px_views` query; relative ORDs such as `slot:a`, `slot:../a` and `../a` are read
against the component the view is on), or one `file_ord` with an optional `base`. A binding is
the `ord` of an element whose tag ends in `Binding`. Each distinct target is loaded once: it
`resolves` when it loads, and is `missing` (listed under `broken`) only when its deepest ancestor
that loads holds no slot by that name, neither loaded nor declared by its type contract.
Everything else is `unknown` with a `why` and never counted as broken: another scheme
(`history:`, `file:`), a chained ORD, a relative ORD with no base, a handle that does not load,
or a failed load whose parent still holds the name. `views` gives each file's `status`
(`ok`, `not_found`, `forbidden`, `truncated`, `unparsable`, `no_file`); `counts` and
`truncated` bound the reply.
Station health in one call: `n4_station_health(base="station:|slot:/", max_not_ok=50)` composes
the reads above into one reply, each section answered on its own. `system` is the station's
SystemService (`/Services/PlatformServices/SystemService`) by its slot names: `currentCpuUsage`
and `overallCpuUsage` in percent, `numCpus`, `totalPhysicalMemory` and `freePhysicalMemory` as the
station reports them (both are kilobytes: the platform classes store `bytes / 1024`,
`BSystemPlatformServiceWin32.java:67-68`, 4.14.0.162; the station itself names no unit), plus the derived
`memory_used_percent`, `niagaraVersion`, `hostId`, `model`, `stationName`, `systemTime`, `osName`,
`javaVmVersion`. `points`, `networks` and `devices` each run one query that selects `status.bits`
(the status as a number, which no locale translates) and report `total`, `ok`, `by_flag` (a count
per flag: `disabled`, `fault`, `down`, `alarm`, `stale`, `overridden`, `null`, `unackedAlarm`; a
row with two flags counts under both), `null_only`, `not_ok_count` and `not_ok`. Every row is one
of three: `ok` (no flag), `null_only` (the flag `null` alone: a point with no value, such as an
unlinked input, which is not a fault and is not listed) or not ok (at least one flag other than
`null`), so `ok + null_only + not_ok_count = total`. `not_ok` lists the not-ok entries up
to `max_not_ok` ( `truncated` says the list was cut, `rows_truncated` that the query hit
`max_rows`, so the counts are lower bounds). Networks and devices also carry `disabled` (rows
whose `enabled` is false) and name, type and `enabled` per entry. A status the station did not
answer as a number counts under `unknown` and as not ok, never as ok. `points` also carries
`proxy`, the points whose proxy extension is not `control:NullProxyExt` (the same query selects
`proxyExt.type`; `proxy_unknown` appears when the station left that cell empty): a licence counts
proxy points, not every control point. `totals` are the `n4_inventory` totals of the same rows,
with `rows_truncated` when a query feeding them was cut. `drivers=true` (it groups the rows of those
three sections; the one request it adds per network type present is the `timeouts` select below) adds `drivers`, driver health per network: each entry is
`network` (its slot path), `name`, `type`, `status` (its flags), `enabled`, `devices` (its field
devices, the local device left out: `total`, `down`, `fault`, `disabled` (the flag or `enabled`
false), `unknown`), `points` (its proxy points only, a control point with `control:NullProxyExt`
counting nowhere: `total`, `stale`, `fault`, `down`, `disabled`, `unknown`), and `devices_bad`
(`{device, status}`, plus `enabled: false` when so) and `points_bad` (`{point, status}`), the ones
in any category, up to `max_bad` each (default 20; `*_bad_truncated` says a list was cut). A status
with several bits counts once in each of its categories. `drivers.totals` sums the networks and
adds `unassigned_points` (proxy points under no network), `proxy_unknown` and `rows_truncated`;
`drivers` is `null` with a `drivers_note` when one of the three sections failed.
`device_detail=true` (needs `drivers=true`, refused otherwise) adds what a technician needs to fix a
down device, from two more requests at most (one BQL query over every device, one over every
network, sent only when a network lists a bad device): each `devices_bad` entry gains
`fault_cause`, `last_fail_cause`, `last_ok`, `last_fail` (`faultCause` and `health.lastFailCause`,
`health.lastOkTime`, `health.lastFailTime`; a ping failure fills `last_fail_cause` and leaves
`fault_cause` empty), `address` (`deviceAddress` for Modbus devices, `address` as network:mac for
BACnet devices, `null` for any other type) and `stale_points` (its stale proxy points); each network
gains `port` (`serialPortConfig.portName`; `null` on a network with no serial port) and `pattern`:
`{kind: "bus", down, total, hint}` when 2 or more devices and all but at most one are down (on a
serial network: check bus wiring, termination, polarity and the port; on any other, such as
BACnet/IP: check the shared network path, the station's interface, switches or routers, and the
devices' power), `{kind: "single", ...}` when exactly one of 2 or more devices is bad and it is down (check
that device's address and power), else `null`. Each network also gains `intermittent`
(`[{device, fault_points, total_points}]`, `[]` when none; #1226): the devices that are neither down, in fault
nor disabled and have at least one proxy point in fault. A device that answers some requests and times out on
others is never marked down, because a good answer resets its failure counter (the device goes down at the third
unanswered request in a row with the default of 2, `MA/BModbusAsyncNetwork.java:328-349`,
`MT/BModbusTcpDevice.java:257-269`), yet each timeout stalls the poll thread of its whole network; on the station
it shows as a few points in fault under a device that reads ok. The list joins the device and point rows the
section already read, so it sends no request. A network with a `bus` or `single` pattern keeps it and still fills
`intermittent`; a network with neither gets `pattern: {kind: "intermittent", devices, total, hint}`. It is a lead
from status only (`intermittent_note` says so): the cause of a point's fault is not read, so the hint says "points
in fault", not "timeouts". Not run on a station with a flapping device (gap B1480-G1). A value the station did not
give is `null`, never a guess; `drivers.device_detail_note` names a detail query that failed.
A down `niagaraDriver:NiagaraStation` in `devices_bad` also gains `client_connection` and `cause_class` (#1224).
A station-to-station link with a certificate problem fails silently: the device says down and the cause is only
on the station's client connection (`BFoxClientConnection`: `useFoxs`, `port`, `lastFailureTime`,
`lastFailureCause`, `retryPeriod`, `nextAttemptTime`; `FX/sys/BFoxClientConnection.java:114-119`, a connect failure
sets the cause and pings fail, `:760-780`, `:524-526`). `client_connection` is `{use_foxs, port, last_failure_time,
last_failure_cause, retry_period, next_attempt_time}` as the station wrote them (`null` for any it did not give),
read by one more query, `select slotPath, useFoxs, port, lastFailureTime, lastFailureCause, retryPeriod,
nextAttemptTime from fox:FoxClientConnection`, joined to the station by the parent path and sent only when a bad
NiagaraStation is listed (at most one request, whatever the number of networks). `cause_class` is `certificate`
(the text names a certificate, a host name, an exemption or TLS; a key change reads "Certificate private key for
exemption for host ... has changed", `CoreClientTrustManager.java:318-337`, `:346-361`), `authentication`
("Authentication Failed"), `unreachable` (refused, timeout, no route) or `other`; `null` with no cause text. The
words live in one table (`causeClasses` in `go/internal/mcpn4/readtools/health_station_connection.go`) taken from the
4.14.0.162 code, not exhaustive: the raw text is always returned in `last_failure_cause`, and an unknown text is
`other`, never a guess. A failed query or a station with no row leaves both `null` and `device_detail_note` says
which. Not run on a station: the query and its column names (the type `fox:FoxClientConnection` and the slot names
are those of the decompiled class), and the literal texts of an expired, untrusted, mismatched or changed
certificate were never captured (gap B1479-G1); add them to the test fixtures when someone does. Out of scope:
approving a host or changing credentials, and the Allowed Hosts rows (no read-only route, gap B1479-G5).
Each network entry of `drivers=true` also has `timeouts` (#1216). When a device stops answering, the poll thread
of its network waits for the response timeout on each of the `retryCount + 1` tries, and all three poll buckets of
that network wait with it: with the defaults one unanswered Modbus request costs 2 s on serial and 4 s on TCP, and a
BACnet request 12 s, which a normal bucket of 5 s cannot keep its rate through. The slots that decide it are read by
at most one select per network type present (a Modbus serial or Modbus TCP network from its own type, `select slotPath,
retryCount, responseTimeout, maxFailsUntilDeviceDown, interMessageDelay from <type>`; a BACnet network from its local
device, `select slotPath, apduTimeout, numberOfApduRetries from bacnet:LocalBacnetDevice`):
`timeouts` is `{read, computed, basis, warnings}`.

- `read` is the slots as the station gave them: `retry_count`, `response_timeout` and `response_timeout_ms`,
  `max_fails_until_device_down`, `inter_message_delay` and `inter_message_delay_ms` for a Modbus network;
  `apdu_timeout` and `apdu_timeout_ms`, `number_of_apdu_retries` for a BACnet network. A slot the type lacks (an empty
  cell) or text that is not a duration is `null`, never a guess.
- `computed` is `one_unanswered_request_s` = (retries + 1) x timeout and `until_device_down_s` = that x (max fails
  + 1), where the type has the counter (`null` for BACnet); each is `null` when a slot it needs is not a figure.
  `basis` says they are computed from configuration, not measured. Code behind the defaults (niagara-research
  corpus, 4.14.0.162): retry count 1; response timeout 500 ms in the base class, 1000 ms on Modbus serial, 2000 ms on
  Modbus TCP (`BBasicNetwork.java:69-70`, `BModbusAsyncNetwork.java:186-188`, `BModbusTcpNetwork.java:55-57`), each of
  the tries waiting a full timeout (`Comm.java:157-162`, `:208`); the device goes down at the third unanswered request
  in a row with the default of 2 (`BModbusAsyncNetwork.java:328-349`, `BModbusTcpDevice.java:257-269`); a BACnet
  request waits `apduTimeout` x (`numberOfApduRetries` + 1) of the local device (`BLocalBacnetDevice.java:1192`,
  `:1221`). The 2 s, 4 s, 6 s and 12 s are derived from these, not run (gap B1480-G1). A device that answers one
  request in three is never marked down and adds its cost to every cycle (see `intermittent` above).
- `warnings` has one text when `one_unanswered_request_s` is above the fast or the normal poll rate of the network: the
  smallest rates of its own poll schedulers when `poll=true` read them, else the defaults, 1 s and 5 s, and the text
  says which.
- `timeouts` is `null` with `timeouts_note` for a network of another type (LON, OPC and the other drivers whose timeout
  slots were not read, gap B1480-G4), for a select that failed, and for a network with no row in its select.
- Not run on a station: the slot names and the type specs of the selects (the lab proof of the issue reads them once
  and confirms or corrects them). Out of scope: changing a timeout or a retry count, poll statistics and tuning.

`poll=true` (needs `drivers=true`, refused otherwise; two more BQL requests, sent only when it is on)
adds `poll` to each network entry: a list with one entry per poll scheduler below the network, read by
`select slotPath, busyTime, averagePoll, totalPolls, fastCycleTime, normalCycleTime, slowCycleTime, fastRate,
normalRate, slowRate, statisticsStart, fastCount, normalCount, slowCount from driver:PollScheduler` and the same select `from bacnet:BacnetPoll`
(a BACnet network has its own scheduler, which is not a `driver:PollScheduler`). An entry is `scheduler` (its
slot path), `source`, `measured`, `busy_percent` and `busy` (the station's text, `80% (8000ms/10000ms)`),
`average_poll`, `total_polls`, `cycles` (`fast`, `normal`, `slow`, each `cycle_ms` and `rate_ms` with the
station's own `cycle` and `rate` text, and `current_count`, the points in that bucket now) and `statistics_start`. The statistics are strings that read `-` until
the scheduler has polled: such a figure is `null`, and `measured` is `false` when no busy or cycle figure could
be read, never a guess. `warnings` quotes the Drivers guide ("How busy is too busy?") when `busy_percent` is 75
or more (the guide's 75 % is a steady-state target for a network polling only its permanently subscribed
points, not a hard limit: "a busy time near 100% does not necessarily indicate a problem") and for each cycle
time longer than its rate ("the objects in the poll list are being polled as quickly as the driver can"), but only for
a bucket that holds points: an empty bucket reads about 1000 ms whatever its rate (read on 4.15.6.20, where a
scheduler that has not polled answers `average = 1009ms` in all three), so a bucket whose `current_count` is 0 or not
read gives no warning.
`poll` is `null` with `poll_note` when its select failed or the network has no scheduler row; the rest of the
reply is unchanged. `tuning=true` (needs `drivers=true`; one more BQL request) adds `tuning` to each network
entry from `select slotPath, staleTime, minWriteTime, maxWriteTime, writeOnStart, writeOnUp, writeOnEnabled from
driver:TuningPolicy`, plus the proxy's `tuningPolicyName` as a sixth column of the points query (so the count of
proxy points per policy costs no request): `policies` (`policy`, `name`, `stale_time`, `min_write_time`,
`max_write_time` as the station writes them, `write_on_start`, `write_on_up`, `write_on_enabled`, `points`),
`points_unmatched` (proxy points naming no listed policy) and `findings`: `only the default policy` (one policy,
and it is the defaults: stale and minimum write time 0, write on start, up and enabled all true), `stale time 0`
and `write on start on every policy` (every policy). A value the station did not give is `null` and no finding
rests on it; `tuning` is `null` with `tuning_note` when its select failed or the network lists no policy.
Source of the figures: Drivers guide "How busy is too busy?" and "About tuning policies"; slots from
`BPollScheduler`, `BBacnetPoll` and `BTuningPolicy` (niagara-research block 1474).

`engine=true` (read-only: no plan, no token, nothing journaled; two GETs of spy pages, sent only when it is on) adds
`engine`, from `spy:/sysManagers/engineManager` and its child page `hogs` (#1194). It needs a station user allowed to
read spy pages (a super user): without it the station answers 403 and `engine` is `null` with `engine_note` (the
second page is then not requested). `scan` {`at_steady_state`, `suspended`, `scan_count`, `average_ms` (`averageTime/scan`),
`last10_average_ms` (`averageTimeLast10Scan`), `peak` {`ms`, `at`} (row `engine.scan.peak[0]`, the largest time in a
scan) and `peak_interscan` {`ms`, `at`} (row `engine.scan.peakInterscan[0]`, the largest gap between the end of one
scan and the start of the next)}; `queues` {`actions`, `short_timers`, `medium_timers`, `long_timers`}, each
{`size`, `peak`}; `current` {`component`, `action`} (rows `currentComponent` and `currentAction`: what the engine is
running when read, `null` for the word the page prints when idle). The station records peaks only at steady state and keeps them until a start or a reset. A row the page
does not give, a text that is not a number, a NaN average (no scan yet) or a peak of -1 ms (none recorded) is `null`
with a `*_note` (`peak_note`, `average_ms_note`...). `hogs` is the first `top` rows (default 10, 1 to 100; `top` without
`engine=true` is refused before any request) of the "Engine Hogs" table, in the station's order (most total time
first): {`rank`, `component`, `type`, `total_time_ms`, `total_count`, `average_us`}, with `listed` (the rows the page
holds, at most 100), `truncated` and a `note` saying the figures are cumulative since the last reset or the
station start, not a rate, and that the engine has no per-call limit; `hogs` is `null` with `hogs_note` when its page
was not read or holds no such table. The links `resetHogs` and `resetPeakScanTime` of those pages clear counters and are
never requested. No warning is raised from any of these numbers: no source gives a threshold for scan time, interscan
time or queue size (they would come from a baseline of the same station). Without `engine` the reply and the requests
are those of before.

Live-check notes of `engine` (every page layout needs one):

| Page | Live check |
|---|---|
| `sysManagers/engineManager` (the summary page: props `suspended`, `averageTime/scan`, `engine.scan.peak[i]`, `currentComponent`, `currentAction`, the "Queue" rows under the "Short/Medium/Long Timers" titles, the link "Async ActionQueue") | read on 4.15.6.20 (lab, 2026-12-13): every row and title the reader looks for is there, in 4.14 layout; 4.14.0.162 was not read again (#1194) |
| `sysManagers/engineManager/hogs` (table "Engine Hogs") | read on 4.15.6.20 with `n4_spy_page allow_costly=true`: columns Rank, Component, Type, Total Time, Total Count, Avg time; ranks start at 0 |

Live-check notes of the `poll` and `tuning` selects (every BQL predicate literal needs one):

| Predicate | Live check |
|---|---|
| `select slotPath, busyTime, averagePoll, totalPolls, fastCycleTime, normalCycleTime, slowCycleTime, fastRate, normalRate, slowRate, statisticsStart, fastCount, normalCount, slowCount from driver:PollScheduler` | read on 4.15.6.20 (lab, 2026-12-13): the columns answer; `busyTime` reads ` -` and every cycle time `average = 1009ms` before a first poll, each count `current=0 average=0`; 4.14.0.162 pending (#1188) |
| the same select `from bacnet:BacnetPoll` | read on 4.15.6.20: one row, `bacnetComm/network/ipPort/pollService` (a `bacnet:BacnetMultiPoll`); every statistic reads ` -` and the rates `1 second`, `5 seconds`, `30 seconds` (a BACnet network with no polled point) |
| `select slotPath, staleTime, minWriteTime, maxWriteTime, writeOnStart, writeOnUp, writeOnEnabled from driver:TuningPolicy` | read on 4.15.6.20: the columns answer (`0 ms`, `true`/`false`); 5 networks, one `defaultPolicy` each |
| `proxyExt.tuningPolicyName` column of the control point select | read on 4.15.6.20: a proxy point answers its policy name, any other point `NULL`; 30 proxy points, none unmatched |
`platform=true` adds `platform`, platform capacity and what is about to expire, from five more
spy page reads (a station user allowed to read spy pages) and one BOX load: `heap` (`used_kb` and `committed_kb`
from `spy:/sysInfo`, `max_kb` the sum of the defined maxima of the heap pools on
`spy:/util/JMX Info`, `fraction` = used over max), `cpu` and `memory` (the system section again;
the first reading of the CPU usage slots after a station start can be -1, so the system
section loads the service once more when they are missing, and `cpu` is `null` with `cpu_note`
when they stay unmeasured; the cause is not stated: the 4.14 code polls the service every second
whether or not anything subscribes (`BPlatform.java:56`, `:262-272`; `BSystemPlatformServiceWin32.java:79-85`),
and the live check on a station just started is still open), `history_db` (`histories` and `records` summed from `spy:/localHistory`; `bytes`
is always `null`: no read-only page gives the size of the history files; the `storage.estimated_bytes` of
`n4_histories_audit` is computed from the capacities, not read), `licence` (the license
section's nearest expiry; `never_expires: true` when nothing is dated), `certificates` (the
station's own key store certificates first, `store: "station"`, read from the
`CertificateExpiryPoint` of each `Services/SecurityService/certificates` entry: its value is
`days_left`, `expires` is the station's date plus it, `status` is the point's; then the user and
system trust store certificates of `spy:/securityInfo/Cryptography Info`, `{alias, store,
issued_by, expires, days_left}`; each store nearest expiry first, up to 50; the station entries also carry `alarm`,
`used_in`, below), `modules` (`count` of
the loaded parts; the list too with `include_modules: true`) and `warnings` (heap at 90% or more; heap at 75% or more as an
advisory; free system memory under 7 MB on a controller; CPU at 75% or more averaged over several readings; the
`lowDiskSpace`-style fault flags that are true; a filesystem under 10% free; a watchdog policy `logOnly`; auto-save off;
the licence and each station or user certificate expired or within `expiry_warn_days`, default 30;
the system trust store, the JDK's roots, as one informational summary line). An item that cannot be read is
`null` with a `*_note` saying why. Without `platform` the reply is unchanged.
Will a certificate expiry alarm, and does a service serve the certificate it was asked to (#1215). A station
certificate's expiry point is created with no alarm extension (`BCertificateInfo.java:63`), so by default nothing on the
station raises anything when the certificate expires: the lab station's `default` certificate had expired 73 days
earlier, no alarm was raised and the station still served HTTPS, so the only notice was the browser's. The palette
offers `ExpiryAlarmExt` (off-normal under 30 days, fault under 0, `module.palette:12-36`); adding it is a manual
Workbench step with the 30 days fixed (guide "Setting up alarming for certificate expiration"), a write this tool does
not make. With `platform=true` each `store: "station"` entry of `certificates` gains:

- `alarm` `{present, alarm_class, low_limit_days}`: `present` is `true` when the expiry point has a child whose type ends
  in `AlarmExt`; the extension is then loaded once for its `alarmClass` and the `lowLimit` of its `offnormalAlgorithm`
  (`30` for the palette's extension). A stock point has `{present: false, alarm_class: null, low_limit_days: null}` and
  `warnings` gains `certificate <alias> (station store): nothing on this station will alarm when this certificate
  expires`, added beside the expiry warning of an expired or expiring certificate, never merged into it. A slot the
  station does not return is `null` and `alarm_note` says which.
- `used_in`: the `usedIn` slot of the certificate as the station writes it (the services that use it; the lab station
  listed the WebService and the FoxService), unparsed; `null` with `used_in_note` when the station does not return it.

`served` is a list `[{service, requested, returned, status}]` from the `serverCertificateHealth` slot of the FoxService and
the WebService (one slot load each; the WebService only if it carries the slot): a service whose alias is missing or
broken falls back to the `default` certificate and stores what it asked for and what it got there
(`BFoxService.java:252`, `:965-974`). `warnings` gains `<service> asked for certificate "<requested>" and serves
"<returned>" instead` when the two differ. A slot the station does not return is `null` with `served_note`; `served` is
`null` with `served_note` when neither service answered. All reads are slot loads under `Services/SecurityService/
certificates` and of the two services, sent only with `platform=true`.
Not run on a station: the slot names below the alarm extension (`alarmClass`, `offnormalAlgorithm/lowLimit`) and below
`serverCertificateHealth` (`requested`, `returned`, `status`) are the design's, not read from a station, the type
name of the extension is matched by its `AlarmExt` ending, and the Fox listener and a validating client were not tried
(the lab proof of the issue runs this on a station with an expired `default` certificate and no alarm extension and
records the reply). Out of scope: adding the extension (a write), renewing or replacing a certificate, and peer

certificates and Allowed Hosts rows (no read-only route, gap B1479-G5).
Spyder heap guard (#1317): `platform=true` adds `spyder_heap_guard` `{free_to_maintain_pct, free_pct_now, would_refuse_estimate, note, source}`.
Loading a Spyder program, learning its logic and the engineering-mode command each stop with "Cannot perform action. Heap
space has reached the configured Limit." (`HeapLimitReached`) when the guard fails, and nothing logs the refusal. The guard
is `freeHeapToMaintain` (an integer, default 30, facets 0 to 100) on `Services/SpyderConfiguration`, a service the first
Spyder action creates with its defaults when it is missing (`BSpyderConfigurationService.java:50`, `:98-108`, 4.14.0.162).
The station forces a collection, then refuses unless `(long)(freeMemory / totalMemory * 100)` is above `(long)limit`
(`:116-125`; the arithmetic is an inference), so a free share of 30.0 to 30.99 % is refused at the default. It measures the
committed heap, not the maximum: a refusal means live data above about 70 % of what the JVM has committed. The tool reads
the slot (one slot load) and sets it against the free share of the committed heap the `heap` item already read from
`sysInfo`: `free_pct_now` is `(committed - used) / committed` in percent (two decimals; the estimate truncates the exact
share), `would_refuse_estimate` is true when that truncated share is not above the limit, and `warnings` then says a load,
a learn or the engineering-mode command would be refused. The note reads "estimate: the station checks after a forced
collection, this read does not": the tool never invokes the check (`isHeapWithinConfiguredLimit`), so it never forces a
collection and never pauses the engine. `spyder_heap_guard` is `null` with `spyder_heap_guard_note` when the service was not
returned (the first Spyder action creates it); a limit outside 0 to 100 is returned as read with a warning; a slot the load
left out, or a heap that was not read, leaves `free_to_maintain_pct` or `free_pct_now` and the estimate `null` with
`limit_note` or `heap_note`. Without `platform` the reply is unchanged. Not verified on 4.15: the 4.15.6.20 install and its
help carry no Spyder module, so the guard is read from 4.14.0.162 only; not run on a station. Out of scope: changing the
limit or unloading a program.
Not checked (#849): a stray `npsdkUpdates/CLEAN_REQUEST` flag file on a JACE-9000 / Atlas controller makes its next platform
reboot a factory reset: the native reboot then writes `FACTORY_REBOOT_REQUEST` instead of rebooting and a monitor asks the
platform for `mode: factory-reset`. Station data is lost; licences, certificates and network configuration are kept. An
interrupted clean-dist install can leave the flag behind. No tool here detects it, on purpose: the flag lives in the
platform layer, not under the station home that `n4_read_file` serves, and no spy page or BQL shows it, so a probe would
stay silent on an affected controller and read as a safety check. Before rebooting a JACE-9000 / Atlas after a clean-dist
install that did not finish, look for the flag on the controller itself. A real check needs the platform daemon, or one
live read on a JACE-9000 showing where the file is and that it is readable, and how the tool tells that model. [ev: issue #849]
Threads and pools (#1190, no request of their own): the `spy:/util/JMX Info` page that gives the heap maximum also holds
`threads` {`current`, `peak`, `total_started`} (its "JMX Thread Info" table: `current thread count`, `peak thread count`,
`total started thread count`, `UtilSpy.JmxInfo`) and `pools`, a list of {`name`, `used`, `committed`, `max`} in KB (`pools_unit`)
for each non-heap pool (Metaspace, code heaps; the `current` row of its table; `max` is `null` where the JVM leaves it
undefined and the page prints 0). Each is `null` with a note when the page was not read or lacks the section. No warning
is raised for a thread count or a pool size: no source states a threshold (a steady rise of `threads.current` suggests a
thread leak, which is an inference). The JMX page is read once for heap, threads and pools together.
The three advisory warnings quote the vendor's guidance for an embedded platform (Niagara IT guide, System Performance
Optimization: CPU under 75% average, heap under 75% of what is available, free system memory above 7 MB) and the value
measured. The heap advisory is raised at 75% or more of the maximum (the 90% warning stays, and both appear above 90%).
The free-memory warning is raised only on a host known to be a controller (see `host_class`): a Supervisor has plenty of RAM
and the figure is not meant for it. The CPU usage slot is a one-second reading and a single spike to 100% is normal, so the
CPU warning needs an average: `cpu_sampling` {`samples`, `requested`, `interval_s`, `average`, `threshold`, `source`}
takes the system section's reading, then `cpu_samples` - 1 more loads of the SystemService `cpu_interval_s` apart
(defaults 3 readings 2 s apart, so about 4 s; `cpu_samples` 0 to 10, `cpu_interval_s` 1 to 10, at most 30 s from the first
reading to the last, refused otherwise before any read). A reading of -1 (not measured) is left out; with fewer than two
readings, or `cpu_samples: 1`, there is no average and no warning. `cpu_samples: 0` turns the sampling off (`cpu_sampling:
null`, one SystemService load as before). Without `platform` these two arguments are not looked at.
The SystemService items (#1189) come from the one slot load the system section already makes (that load goes one level
deeper with `platform=true`, for the slots of each filesystem entry; no request is added, and the declared defaults come
from the type registry, which `n4_navigate` and the write tools already use). A frozen property at its default is left out of a
load, so a slot not in the load is its declared default; a slot neither loaded nor declared is a slot this service does not
have. `service_type` is the type of the service (the platform class that answered); `host_class` is `controller` when the
service has any fault flag slot, `supervisor` when its contract was read and has none, else `null` with `host_class_note`:
it is told from the slots, never from the name of the type. `faults`: on a controller {`applicable: true`, `flags`, `absent`}:
each flag {`name`, `value`, `measured`, `threshold`, `note`}: `lowHeap` (`freeHeap`, `maxHeap`; `minFreeHeap`), `lowMemory`
(`freePhysicalMemory`; `minFreePhysicalMemory`), `lowDiskSpace` (`minFreeDiskPercentage`), `lowRamDiskSpace` (no threshold slot
cited), `tooManyOpenFiles` (`openFileDescriptors`; `maxOpenFileDescriptors`, `minFreeFileDescriptors`), `lowAvailableFiles`
(`minAvailableFiles`), `lowMetaSpace` (`minFreeMetaSpacePercentage`); one warning per flag that is true, quoting its threshold
and measured values. A flag the service does not have (a JACE-9000 class has no RAM-disk slot) is in `absent`, never false.
On a Supervisor (Windows or Linux) `faults` is {`applicable: false`, `note: "not applicable: this host has no threshold
slots"`}, not an error. The thresholds' defaults are the platform classes' (`minFreeHeap` 8 MB on QNX and 16 on the
JACE-8000 and the Npsdk class, `minFreeDiskPercentage` 10, `minFreePhysicalMemory` 1024 KB; 4.14.0.162 sources); the value
shown is the station's. Without the type registry only the flags the load carries are listed, with `faults_note` saying so.
`filesystems`: {`name`, `total_kb`, `free_kb`, `used_percent`, `free_percent`, `note`} per entry of `filesystemAttributes`
(an entry is a child of type `platform:FilesystemAttributes` or one with a `totalSpace` or `freeSpace` slot; other children of the vector, such as `displayNames`, are skipped; a slot the station did not give is `null` with a note; the service refreshes it at most every 15 s), with a warning under 10%
free: 10% is the controller default of `minFreeDiskPercentage`, and the warning says so when the host is a Supervisor, which
has no threshold of its own. `watchdog` {`policy`, `timeout_ms`} (`engineWatchdogPolicy`, `engineWatchdogTimeout`: a warning
when the policy is `logOnly`) and `auto_save` {`enabled`, `frequency_ms`, `backup_count`} (`isStationAutoSaveEnabled`,
`stationAutoSaveFrequency`, `stationSaveBackupCount`: a warning when auto-save is off) hold their defaults when the load
left them out, and no warning for a default. History database size in bytes stays `null` (no read-only source). Live checks
not yet run: the fault flags and threshold slot names are from the 4.14.0.162 sources, not read from a station; the
encoding of a `filesystemAttributes` entry in a load, and of a RelTime as milliseconds, are assumed from the other slots.
`capacity` is the Global Capacity table
of the spy metrics page (`spy:/metrics`): `resources` (`type`, `used`, `limit`, `unlimited: true`
where the station shows no limit, and `live`) and `recount` (when the capacity recount last ran
or failed). The two counts of a resource are different things. `used` is the licence's own tally:
quote it against `limit` for licensing; it only grows (removing a component does not decrement
it) until a capacity recount or a station restart. The recount thread pauses 5 minutes between
passes (`INTERVAL = 300000` and `Thread.sleep(300000L)`, `Metrics.java:419`, `:462`, 4.14.0.162), so a
recount comes about every 5 minutes plus the time of the count; the vendor guide says approximately
10 minutes (`CheckingCapacityLicensingStatus`). `live` is what the station really holds now: networks, devices and proxy points of the
whole station (`null` for links, histories and schedules, which this tool does not count, when
`base` is a subtree, or when the count is not whole). `may_be_inflated: true` with an
`inflation_note` says the tally can be above reality: a `used` greater than its `live`, or a
recount that has never run. `capacity` is `null` with a `capacity_note` when the page is
unreachable (the user may not read spy pages) or holds no such table: it is never a guessed
count. It is never silently partial either: the page is read with a row cap above what its byte
cap can hold, `capacity_truncated: true` and the note say when the page was cut before it was
read whole (resources may be missing; a page cut before the table is "unknown", not "no table"),
and rows of the table that do not match its header are counted in the note. `license` is the
licence manager page in short (`n4_license_info` has the whole of it): `licenses` (`name`,
`expires`, `valid`, with `state` when not valid, and `days_left` counted from the station's own
date, the day of `system.systemTime`; up to 100, `licenses_count` when the page has more),
`nearest_expiry` (the earliest dated expiry among licences, certificates and features),
`expired` (what is already past) and a `warning` when the nearest expiry is 60 days away or
fewer or already past, when a licence is not reported valid, or when an expiry could not be read
as a date; `note` says what the reading could not do (an unknown station date, which leaves
`days_left` and `expired` `null`; a cut page, a missing section, unread lines). A licence page
that was not read is `{"error": "..."}` saying which case it is (the user may not read spy pages,
the station has no such page, the answer is not HTML or not a licence page), never an empty
licence; a refused login on it fails the call like on any section. A section that fails is `{"error": "..."}` and the others still answer; only an
authentication failure fails the call.
Spy pages (the station's diagnostics tree, the pages of the Workbench Spy view):
`n4_spy_page(path="", component=None, max_rows=500, max_bytes=2097152, allow_costly=False)` sends one `GET /ord?spy:/<path>` with
the session's credentials and returns the page as data: `title`, `tables` (each with its `title`,
`header` and `rows` of cells), `links` (the child pages, each `path` ready to pass back, with its `kind`: `costly` or `page`, see "Costly pages" below; a link that changes the station is never returned, see below), `actions`
(the POST forms the page offers, by clean spy path without the query or fragment of the form's
action: named, never invoked; the content of a form field, `textarea`, `select`, `button` or an
`input` value, is never returned, wherever it sits) and `text` (what sits outside the tables). An empty `path` is the index. `component` (exclusive with `path`) is the absolute slot path of one
component, such as `/Drivers/NetworkA/Device 1`: the tool builds the route to that component's own spy page, `nav/localhost/station`
plus the slot names, each slot-escaped (a space is `$20`: `nav/localhost/station/Drivers/NetworkA/Device$201`), and reads it
through the same code as a path (same caps, same path rule, same refusals); `path` in the reply is the route as built, ready to
pass back, and `component` echoes the argument. The pages are the station's own layout, read as found (a network's poll service
and tuning policies, a point's `proxyExt`, a Modbus network's message counters). A `component` that does not start with `/`, holds an
empty segment or a CSRF token marker is refused before any request. When the page is `not_found` the tool reads the component's
ancestors one name at a time, upwards (read-only, at most the depth of the component), until a page loads, and names
`missing_segment` (the first name below it; `listed_by_parent` says whether that page links to it), `found_component` and
`walk_reads`; with no page loading, even the station's, both are `null` and `note` says so. Not reachable this way: a
handle, a remote, virtual or `history:` component. It only reads:
a path is plain names separated by `/`, and a scheme or `:` (except one `module:Type` segment directly
under `sysManagers/registryManager/types/`, the registry's type pages, e.g.
`sysManagers/registryManager/types/control:NumericWritable`; the `sysManagers/registryManager/types`
page links to each of them), `|`, `..`, a query string (`?`, `&`,
`=`, `#`), `%`, `;`, a backslash, any Unicode control character and invalid UTF-8 are refused before any request,
and so is a state change, by rule: a name holding the CSRF token marker `$3ftoken$3d` (any letter case, in any segment,
also under `nav/`; on a 4.14 station every action is a link whose name is the action plus the session's token) and the
pages of the census of state-changing pages, each as a parent and child (compared without case): `util/gc` and
`util/forceThreadDump`, `sysManagers/engineManager/{resetHogs,resetPeakScanTime}`, `logSetup/<LEVEL>[-<log>]` (a level
word `OFF SEVERE WARNING INFO CONFIG FINE FINER FINEST ALL DEFAULT`), `sysManagers/networkInterfaceManager/refresh`,
`sysManagers/schemaManager/clear`, any child of `sysManagers/{diagnosticManager,scheduleManager,orionSessionManager,orionCursorManager}`
and of `niagaraNetwork/reachableStations`, `webFileCache/<cache>/clearCache`, `unauthenticatedCache/clearCache` and
`webDevSetup/{save,enableAll,disableAll,enable-*,disable-*}`. The rule is anchored on the parent: `sysManagers/engineManager`,
`sysManagers/engineManager/hogs` and a component named `Reset` under `nav/` are pages and are read. The refusal names the
rule (`tokened_link` or `action_page`) and says to give a path that is a page, not an action. A link refused by either
rule is not in `links`: it is counted in `links_skipped` and named in `links_refused` (a list of `path`, the clean name
without the token value, and `rule`), so the reply never carries a live token and shows that the page offers state changes. `status` is `ok`, `forbidden` (403: the
user may not read spy pages, which need a super user), `not_found` (404, or the station's "Spy Not
Found" page), `not_html`, `parse_timeout` (the page was fetched but not parsed within
`timeout_s`) or `not_fetched` (a costly page asked for without `allow_costly`: nothing was sent); a 401 is an authentication error like on any other read. `truncated`
is true when a cap cut the reply and `truncated_by` names the caps: `max_bytes`, `max_rows` (rows
across all tables), `tables` (200), `row_cells` (100 per row), `links` (500), `actions` (100),
`name` (a link name or title over 200 characters), `cell`, `text`. The caps bound the reply as a
whole, whatever the page holds. `max_rows` and `max_bytes` cut the reply on the client: they do not bound the work the
station does to write the page (see "Costly pages"). Spy pages are diagnostics, not an API: their layout differs between
Niagara versions, so read the tables as found. Two layouts of actions are known: on 4.14.0.162 every action is a link
whose name carries a token (refused, named in `links_refused`, and `actions` stays empty, which does not mean the page
offers nothing); on 4.15.6.20, by bytecode, the same actions are POST forms, named in `actions`. The reply's `note` says
which one the session's station version has (`version not known` when `n4_connect` did not detect one); it comes from the
session and adds no request.
Which page answers which question, with its path, the fields to read and what was read on a station: "Spy pages by
question" below.
The licence in one call: `n4_license_info(feature=None, max_features=50)` reads the station's
licence manager (the spy page `sysManagers/licenseManager`, one GET, read-only) and answers
`host_id`; `certificates` (`name`, `expires`, `valid`); `licenses` (`name`, `expires`, `valid`,
`days_left`) with `license_kind`, the qualifier the page gives them (for example `perpetual`);
`brand`, `owner` and `project` (the `tridium:brand` and `tridium:about` features);
`nearest_expiry`, the earliest dated expiry among licences, certificates and features (`kind`,
`name`, `expires`, `days_left`, and `same_date`: how many share that date); `expired`, what is
already past (up to 50, `expired_count` when there are more); and `features` (`count`, `matched`,
and `list` with each feature's `name`, `expires` and `attributes` by key, capped by `max_features`
with a `truncated` marker). `feature` lists one feature by its exact `vendor:name`
(`tridium:bacnet`), or every feature whose name holds the text. `valid` is true only when the page
writes the state `valid`; any other state is `valid: false` with `state`, the text as written.
`expires` is `never`, a date (`YYYY-MM-DD`) or, when the page writes anything else, that text as
written with `days_left: null`: such entries are counted in `note` and are in neither
`nearest_expiry` nor `expired`. Every `days_left` counts calendar days from the station's own date
(`station_date`, the day of the SystemService `systemTime`, which must be a whole timestamp), never
from the machine that runs the server: 0 on the expiry day, negative once past, `null` for `never`
or when the station date could not be read (`station_date_note` says why, and `expired` is `null`:
unknown, not none). `maintenance` is what the licence states of the software maintenance agreement
(SMA): `sma_attributes`, one entry per feature that has `sma.*` attributes (`feature`, and its
`attributes` by key), up to 50 with `sma_feature_count`; `sma_exempt_features`, the names of the
features whose `sma.exempt` is true, each once, up to 50 with `sma_exempt_count` (the exemption is
per feature: that one feature needs no active agreement, and it says nothing of the licence as a
whole); `sma_truncated` when a list was cut; `feature` (a feature named after maintenance, when
the licence has one); and `expires`, the end date of the agreement, which is `null` unless a local
licence file states it: the page carries no such date (the vendor documentation shows it as the
`maintenanceExpiration` attribute of a licence file). The page does not carry when a licence was
generated nor its version either. Those three facts are only available where the installation's
files are reachable: with `--niagara-home NAME=PATH` for the connected station, each licence adds
`generated` and `version`, and `maintenance` adds `expires`, `days_left` and `license` (the file
that states the earliest `maintenanceExpiration`), read from the root element of the file of that
licence's name under `security/licenses` and nothing else of it (never its features or its
signature). Only a regular file of exactly the licence's name is opened, and a local file that
matches no licence of the page is neither read nor named. Without the option the fields are
omitted and `generated_note` says why; with it, `generated_note` says per licence why its facts
are missing: no file of that name, a link or another non-regular file, a name that differs in
letter case, a file over 1 MiB or not readable as a licence, one issued for another host than the
page's `host_id`, or past the 100 files read in one call.
`status` is `ok`, `not_recognized` (the page answered but is no licence manager page) or a spy
status (`forbidden`, `not_found`, `not_html`, `parse_timeout`): only `ok` carries the licence
fields, so an unreachable page is never an empty licence. A line of the page is read whole or not
at all: `note` counts the lines that matched no known pattern (two entries on one line, a name
with a bracket or a brace, a section heading out of its place) and names a page that was cut, a
missing section, an expiry that is not a date and a list that was cut (the layout was measured on
Niagara 4.15 and is not a contract). The reply is bounded whatever the page holds: every string
taken from the page is stripped of control characters and cut with the marker `...[cut]` (200
characters for a name, an expiry, a state or the host id; 64 for an attribute key and 100 for its
value), a feature keeps 30 attributes (`attributes_truncated`), 100 certificates and 100 licences
are read (`certificates_count`, `licenses_count` when the page has more), every list also stops at
a byte budget, and the whole reply stays under 2 MiB for any page up to the 2 MiB read cap.
Licence usage and planning: the reply also carries `usage` (two BQL selects, read-only), one
entry per global capacity rule of the `tridium:globalCapacity` feature: `{rule, used, limit,
headroom, excluded_modules, note?}` for `devices` and `points`. `used` counts as the station's own
capacity recount does (`com.tridium.sys.metrics.Metrics`): every `driver:Device` (devices) or
`driver:ProxyExt` (proxy points) station-wide, less those whose type's module the licence lists in
`excludedDevices` / `excludedPoints`. `limit` is `device.limit` / `point.limit`, `null` when the
licence states `none`, states no limit, or has no global capacity feature, and `null` with a
`note` when it cannot be read; `headroom` is `limit - used` (negative when already over). A count
that cannot be read, or was cut, is `used: null` with a `note`, never a guess. Unlike the
`n4_station_health` capacity tally, which only grows until a recount, this is what the station
holds now. `plan: {add_devices?, add_points?}` adds `plan_result: {fits, over: [{rule, by}],
note?}`: `fits` is false when a named rule would exceed its limit, `null` when a named rule's
count or limit is unknown and none is surely over, true otherwise; an unlimited rule never fails a
plan. Per-driver sub-group capacity features are not read.
`n4_navigate` and `n4_read_slots` cost one round trip per component; they report `elapsed_ms`.
`n4_navigate` takes an optional `types` list (e.g. `["bacnet:BacnetDevice"]`) that keeps only
children of those types or of their subtypes (`history:HistoryExt` keeps every history extension)
plus the path to them, each kept entry marked `matched`. The ancestry is read from the station's
type registry, one call for the types of the listing; when it cannot be read the filter keeps exact
types only and the reply says so in `types_note`. A common `baja` type is described without its
supertype, so `baja:Component` does not keep a `baja:Folder`.
`n4_read_slots` adds `value_display` (the station's display string) and returns that string as
`value` for complexes it cannot decode (e.g. a Modbus `dataAddress`: `Decimal:302`). A slot that
is itself a `baja:Status` (a proxy extension's `status`, for example) reads `status_flags`, the names of the
flags set (`fault`, `down`, `alarm`, `unackedAlarm`, ...), and `status_ok` false when any is set.
A `baja:Facets` slot (a point's `facets`) also adds `facets_parsed`, its parts as key to value without the type
prefix (`precision`, `units`, `maxOverrideDuration`), so override limits can be audited per point.
A BOX load leaves out a declared (frozen) property still at its default, so a fresh component
would read no slots: `n4_read_slots` lists those after the loaded slots, and `n4_navigate` under
each component or struct slot whose children it lists (with `handle` null), from the type contract
the station's registry gives (`loadTypes`, read once per session for every listed type and its
supertypes; a type the station answers as unknown, or leaves out of a reply that answered other
types, is not asked for again; one left out of a reply that answered nothing, or after a failed
call, is). `n4_create_component` reads the registry again once before it refuses a type the session had
cached as unknown (the station may have restarted with the module since), and its refusal says whether the
registry was fresh. The sub-entries of a declared struct default are marked `default` too and may show
`type: null` (the contract gives their value, not their type).
`n4_read_slots` takes an optional `slots` list (1 to 100 names, for example `["alarmInhibit"]`):
it then returns only those slots, in station order and each as complete as without the list
(loaded ones and declared defaults alike), and `slots_not_found` names the ones the component
neither holds nor declares (present only when there is one). Without `slots` every slot is read
and the reply is unchanged (retro 2026-11-15 alarms and kit module, row 7).
Each is marked `default: true` with the contract's default value; when the contract gives no
default value (a component default such as `proxyExt` is not sent) `value` is null and a `note`
says so, never an invented value. `defaults_note` says when a contract could not be read (the
registry failed, or the station does not know or did not describe a type) and names a declared
default the reader could not decode, which is left out; the read itself never fails on one. The
`n4_rollback` read-back counts an omitted frozen property as its declared default; when the
contract cannot be read the read-back reports `readback_error` instead of a `mismatch`. One station session
is active per process, and it logs in once: the client keeps the station's `JSESSIONID` cookie and its
keep-alive connections (idle ones close after 15 s), so a burst of calls writes one `Login` row to
SecurityHistory, not one per request (#1536; a station that forgets the session, or a 401, makes the next
request log in again); `n4_connect` replaces it (the old session is always closed
first, so a failed reconnect leaves no session). When the station drops the BOX session
(every call then answers `Could not find Server Session`, common behind a tunnel), the server
reconnects once with the arguments of the last `n4_connect` that succeeded (its identity,
credential and lock-out checks run again) and retries a read or a dry run once, also when a tool that folds its other load errors into a section
(`not_checked`, a note) meets the loss inside one: that error is never folded, so the retry applies
(#1536); an execution
(`dry_run=false`) is not retried, because its token belonged to the lost session: the reply says
so, ops sent before the loss may have applied, so check `n4_list_batches`, read the targets
back and redo the dry run. That reply, also when the reconnect fails, ends with what the write itself reported
(#1783): the batch id, the ops sent and their inverse. `n4_describe_session` lists the
configured station names and, with or without a session, a `server` block: `build` (the git
revision the binary was built from, `+modified` for a dirty tree, `unknown` without a VCS
stamp), `built_at` (the commit time, else the binary's mtime at start), `started_at` and
`binary` (the executable's path). When the binary on disk is not the one serving, the reply
of `n4_describe_session` and of a successful `n4_connect` carries the same one-line top-level
`warning` naming both builds: new or changed tools reach a client only after its MCP server is
restarted. The git revision stamped in the binary on disk decides when both builds carry one
(a different revision warns, the same revision never does); otherwise the binary's mtime
later than the server start does. A missing or unreadable binary never warns or fails. `n4_list_links` and
`n4_find_dangling_outputs` scan components up to `depth` levels below `ord`
(the ord itself is level 0). Links are seen when their target is at most one level
below `depth`; an out slot used only by a deeper target, or from outside the
subtree, is reported as dangling. A link source given by handle (`h:`) or by absolute
slot path (`station:|slot:/Folder/A`) is resolved; while any link reading `out` has a
source in another form (listed in `unresolved_links`), every out slot not proven used
is reported under `unknown`, never as dangling. An alarm or history extension reads its
point's `out` without a link, so a component with an `alarm:...AlarmExt` or
`history:...HistoryExt` child is listed in `consumed_by_extension` (with the extension type)
instead of `dangling`; the commissioning report's `dangling_outputs` check skips it too
(backlog OD007).
A writable point (`control:...Writable`) whose proxy extension is a real one (not the default
`control:NullProxyExt` every control point holds), so its `out` is written to a device, and a `schedule:CalendarSchedule`, which other schedules read by ORD, are listed in
`terminal_by_design` with their `reason` instead of `dangling` (the field is present only when
there is one; the commissioning report skips them too; retro 2026-11-15 row 14).

A slot that two or more of the listed links write (a fan-in slot) marks each of its links in
`n4_list_links` with three keys: `incoming` (how many), `fan_in_flag` and a `note`; a slot with
one link has none of them, and a target with two links on two different slots is not marked.
`fan_in_flag` is read the way `n4_set_flags` reads flags: the slot's own flags when the load lists
them, else the flags the type declares (one registry call for the whole listing, none when no slot
is shared or every shared slot lists its flags). `true`: the slot holds the value of the last
source that changed, and after a station restart the pre-stop value is not restored; on one lab
bench (4.14.0.162, one restart, `[CERT-live]`) the slot read the source last in tree order, not the
one that wrote last before the stop. The mechanism (each point's output recomputed in tree order at
boot) is `[INFER]` and one bench: do not use it to predict which source wins. `false`: the
station refuses a second link on such a slot through a checked link, so these links were made in
code. `null`: the flag could not be read, and the note says why.

`n4_list_links` option `validate` (#1274, default `false`): a link made in code is not validated (`add(name,
BLink)` on a running component runs only a permission check, skipped for a null Context), so a station can
hold links the Workbench would have refused: a type mismatch, a second link into a property slot, a veto of
the target's own `doCheckLink`. With `validate: true` the tool sends the BOX `checkLinks` of every listed link
in one frame (check only, the create flag off: nothing is written) and adds to each link `valid` (`true`,
`false`, or `null` when it could not be checked), `reason` (the station's text when invalid, the cause when not
checked) and `source_ord_kind`: `handle` (`h:<handle>`, survives a rename), `slot_path` (`slot:/...`, does not)
or `other`. `validation` counts `checked`, `valid`, `invalid` and `not_checked`. A link whose source is not a
handle or a slot path of a component in the listing, or whose slots or target handle are not known, is
`valid: null` with the reason, never guessed. When the station answers "already linked" for the only link
into a slot, the answer may be the station counting the link itself: it is shown as `valid: null` with a
`validation_note` and not called invalid (two or more links into a slot, each refused, are `false`). No fix
and no removal: that is `n4_remove_component` / `n4_create_link`. Not seen on a live station yet: the
check-only form of `checkLinks` and its reply texts (the lab station was down); the fixture holds the reply
shape the link-creating call already reads.

### Registering the server per harness

The server entry is the same `mcpServers` object in every harness; only the file and the tool names
differ. Install the skill into the harness first (`scripts/install-skill.sh --skill mcp-n4 --harness
<claude|pi|gentle-shell|all>`, which also writes the prompt file that gives pi and gentle-shell a bare
`/mcp-n4`), then check it with `scripts/check-skill-drift.sh --skill mcp-n4 --all`.

- **Claude Code:** the project's `.mcp.json` (the example in "Getting the kit and registering it per project"). The tools are named
  `mcp__<server>__<tool>`, the server name as written (`mcp__mcp-n4-<station>__n4_navigate`).
- **pi and pi-based harnesses (gentle-shell):** `<agent-dir>/mcp.json` (`~/.pi/agent`, or
  `$PI_CODING_AGENT_DIR`; `~/.gentle-shell/agent` for gentle-shell), the same `mcpServers` format. A
  hyphen in the server name becomes an underscore in the tool name: a server `mcp-n4-<station>`
  exposes `mcp__mcp_n4_<station>__n4_navigate`. In a harness whose code mode is disabled, give each
  entry `"exposure": "direct"` so its tools are offered to the model as tools:

```json
{
  "mcpServers": {
    "mcp-n4-mystation": {
      "command": "/path/to/niagara-tools/go/bin/mcp-n4",
      "args": ["--station", "MyStation=https://10.0.0.5", "--insecure-tls", "MyStation",
               "--allow-insecure-tls-credentials", "MyStation"],
      "exposure": "direct"
    }
  }
}
```

Measured in gentle-shell 5.0.0 (pi 1.6) with three stations registered this way and code mode not
enabled: every `n4_*` tool is offered directly as `mcp__mcp_n4_<station>__n4_*`, and
`n4_describe_session` and a dry run (`n4_create_component`, which returns a `confirmation_token`) both
answered with no extra harness step; a write still goes through the server's own dry run and token.
How the harness's permission modes prompt on an `n4_*` write was not measured: that session ran with a
standing permission that suppresses the prompts. After reinstalling the binary, restart the server
(reload it in the harness or restart the harness): `n4_describe_session` warns when the binary on disk
is a different build from the one serving.

### Spy pages by question

Which page answers which question, for `n4_spy_page` (block 1484 section 1484.1, code read for Niagara 4.14.0.162). A
page is named by the path below the spy root; `P` stands for `nav/localhost/station`, the route to the station's
component tree, so a component's own page is `P` plus its slot path (a space in a component name is written `$20`:
`P/Drivers/Net/Point$201`; a name under a plain spy directory such as `util/JMX Info` keeps its space). Walk down from
`P` by the `links` of each page, which carry the next name, or pass `component="/Drivers/Net/Point 1"` and the tool builds
the route (`n4_spy_page`, #1278). Whether a station reads the percent-escaped `$` (`%24`) before the slot unescape was not
checked live with a name that holds a space: until it is, treat the `$20` spelling as provisional.

Version line: the field lists are read from the 4.14.0.162 platform code (`[CERT]`). The column "Seen live" says what
was fetched from a station, on which version and when. On 4.14.0.162 (a lab station, 2026-11-30, read-only) these
were fetched: `sysManagers/engineManager/hogs`, a proxy extension page, `tuningPolicies`, `monitor`, a network page
and `sysManagers/stationManager`. The pages the tool reads itself were fetched on 4.15.6.20 (a lab station,
2026-11-17), except where the cell says otherwise. 4.15.6.20 was compared by bytecode only (see the notes).

| # | Question | Path | Fields to read | Seen live |
|---|---|---|---|---|
| 1 | How long has the station been up, is it at steady state, how much heap is in use? | `sysInfo` | `upTime`, `bootTime`, `atSteadyState`, `componentCount`, `usedMemory`, `freeMemory`, `nre.hostid` | 4.15.6.20 lab, 2026-11-17 (`n4_station_health` `platform`) |
| 2 | How many threads, and what are the heap, metaspace and code-cache pools? | `util/JMX Info` | "JMX Thread Info": `peak thread count`, `current thread count`, `total started thread count`; per pool table `init/used/committed/max` (KB) | 4.15.6.20 lab, 2026-11-17 (`n4_station_health` `platform`) |
| 3 | Am I near a licence capacity limit? | `metrics` | tables "Global Capacity" and "Driver Capacity: <x>": rows Networks, Devices, Points, Links, Histories, Schedules, columns Type/Limit/Used; "Recount": `recountLastRun`, `recountLastFail`, `recountLastFailReason` | read by `n4_station_health` `capacity` on a 4.15 lab station; build and date not recorded here |
| 4 | Is the engine slow? | `sysManagers/engineManager` | `scanCount`, `averageTime/scan`, `averageTimeLast10Scan`, `engine.scan.peak[i]`, `engine.scan.peakInterscan[i]`, `currentComponent`, `currentAction`, `suspended`, queue sizes | not read on a station |
| 5 | Which component eats the engine thread? | `sysManagers/engineManager/hogs` | table "Engine Hogs": `Rank`, `Component`, `Type`, `Total Time`, `Total Count`, `Avg time` (top 100) | 4.14.0.162 lab, 2026-11-30 |
| 6 | What is queued for the engine? | `sysManagers/engineManager/asyncQueue`, `sysManagers/engineManager/shortTimers`, `.../mediumTimers`, `.../longTimers` | tables "Async Action Queue" (Component, Action; 1000 rows max) and "Timer Clock.Ticket Queue" (Mode, Next Update, Period, Component, Action, ActionArg) | not read on a station |
| 7 | Which module versions run? | `sysManagers/moduleManager` | table Module, Vendor, Version, Description, Release Date; `sysManagers/moduleManager/<module>` is the module object's page | read by `n4_station_runtime` on a 4.15 lab station; build and date not recorded here |
| 8 | What does the licence say, when does it expire? | `sysManagers/licenseManager` | preformatted text: `HostId`, Certificates, Licenses, Features with their `k=v` lines, Brand (`brandId`, `accept.station.in/out`) | 4.15.6.20 lab, 2026-11-17 (`n4_license_info`) |
| 9 | Which services are registered, what is leased? | `sysManagers/serviceManager`; `sysManagers/leaseManager` | "Registered Services" (type, path); "Lease Manager" (Component, Type, Time Left) | not read on a station |
| 10 | Is a save running, when was the last good save, which backups exist? | `sysManagers/stationManager`; `sysManagers/stationManager/backups` | `inSave`, `lastSaveDuration`, `lastSuccessfulSaveTime`, `lastSaveSpan`, `lastSaveFile`, `autoSaveEnabled`, `autoSaveFreq`, `saveBackupCount`; backups table Age, Name, Timestamp, Size | `stationManager`: 4.14.0.162 lab, 2026-11-30. `backups`: not read on a station |
| 11 | How big is the history store, how busy is its disk write path? | `localHistory`; `localHistory/<history name>` | table Name, Records, Total Appends, Header Writes, Page Writes; per type: `total records appended`, `records per write`; `dbDir`, `closing` | `localHistory`: 4.15.6.20 lab, 2026-11-17 (`n4_station_health` `platform`). `localHistory/<history name>`: not read on a station |
| 12 | What did the station print to the console and log? | `stdout`; `console/console.txt` (and `console/console_backup_...txt`) | the text of the buffer / the file | not read on a station |
| 13 | Which log categories are on, at what level? | `logSetup` (read the table only) | table "Log Configuration": log name and level cells | not read on a station |
| 14 | Which Fox sessions exist (Workbench, N4 stations), what are the Fox limits? | `fox`; `fox/session-<id>`; `fox/session-<id>/connection`; `fox/log` | "Fox": `requestTimeout`, `keepAliveInterval`, `maxServerSessions`, `maxQueueSize`, `invalidFrameCount`...; "Client Sessions", "Server Sessions [cached count=n]" | not read on a station |
| 15 | Which web (HTTP) sessions are open? | No spy page lists them (gap B1484-G4). The nearest: `stationJetty` and `P/Services/BoxService` | `threadPool` (Jetty dump); "Session Limit": `Limit`, `Active Count` | not read on a station |
| 16 | Is the station's link to another station healthy, who is connected from Workbench? | `niagaraNetwork/stations`; `niagaraNetwork/stations/<station>`; `niagaraNetwork/stations/<station>/client`; `niagaraNetwork/stations/<station>/server`; `niagaraNetwork/workbenchConnections` | per station: `health`, `health.lastOkTime`, `health.lastFailCause`, `username`, `connect`, `disconnect`, `failure`, `nextAttempt`, `interests`, `lastLogin` | not read on a station |
| 17 | How busy is the NiagaraNetwork worker, what is waiting? | `niagaraNetwork/threadPoolWorker` (and `.../registeredObjects`, `.../worker`, `.../work`) | `WorkWaitingInQueue`, `MaxWorkWaitingInQueue`, `RegisteredObjects`, `ScansCompleted`, `Last/Min/Max/AvgScanTicks` | not read on a station |
| 18 | Is a platform (JACE) resource short: flash, fds, processes? | `platform diagnostics/<command name>`, e.g. `platform diagnostics/flash disk free`, `platform diagnostics/fd usage` | the command's output text; it starts an OS process per fetch | not read on a station |
| 19 | What certificates and policies does the host trust? | `securityInfo/Cryptography Info`; `securityInfo/Policy Information` | alias, issuer, expiry per certificate | `Cryptography Info`: 4.15.6.20 lab, 2026-11-17 (`n4_station_health` `platform`). `Policy Information`: not read on a station |
| 20 | What does one component hold: slots, links, subscribers, handle, parent? | `P/<slot path>` | the base page: "Properties", "Actions", "Topics", "Knobs", "RelationKnobs", "Subscribers", "SpaceNode", "Tags Implied", "Tags Direct", "Relations Implied", "Debug" (block 1484 section 1484.4) | 4.14.0.162 lab, 2026-11-30: Properties, Actions, SpaceNode, Tags Implied, Relations Implied and Debug were printed; the other blocks not seen |
| 21 | Why is this proxy point stale, in fault or not writing? | `P/<point slot path>/proxyExt` | `fatalFault`, `stale`, `readFault`, `writeFault`, `lastWorking`, `convErrP2D`, `convErrD2P`, `tuning.subscribed`, `tuning.readTicks`, `tuning.writeTicks`, `tuning.writePending`, `tuning.state`, `tuning.processId`; BACnet adds `asnType`, `dataSize`, `lastReadError`, `ticket`, `prioritizedPV`, `lastWriteLevel`, `subState`, `pollService`, `ples[i]` | 4.14.0.162 lab, 2026-11-30, a Modbus point; the BACnet fields were not read on a station |
| 22 | How long is the driver's poll scan, how many proxy points does it hold? | `P/<slot path of the network>/tuningPolicies` | `scanFrequency`, `scanCount`, `lastScanDuration`, `proxyPointCount`; table Id, Path, Type (1000 rows max) | 4.14.0.162 lab, 2026-11-30 |
| 23 | How many BACnet poll lists does each device have, is the poll thread alive? | `P/<BACnet network>/bacnetComm/network/<port slot>/pollService` | `isAlive`, `dibs size`, `statsCount`, `splitCount`, `fast`/`norm`/`slow` + `.nextTicks`, `.index`, `.pollCount`, `fast[i]`...; multi-poll adds `dibsPolls`, `stats`, `sleep`, `nextBucket`, `pollThreads` | not read on a station |
| 24 | MS/TP: which trunk, is the link started? | `P/<BACnet network>/bacnetComm/network/<MS/TP port slot>/link` | `trunks[i]`, `handle`, `commStarted`, `port` | not read on a station |
| 25 | Modbus or serial driver: are messages failing? | `P/<network slot path>`; `P/<network slot path>/<device>` | network: `Comm`, `Total Sent Messages`, `Sent Messages per Second`, `Total Received Messages`, `Total Failed Messages (timeouts)`; Modbus adds `Total CRC Errors`, `Total LRC Errors`, `Total Transaction ID Errors`, `Total Partial Rx Msgs`; device: `Total Timeouts`, `Total CRC Errors` | network page: 4.14.0.162 lab, 2026-11-30, with the network disabled (the message counters were absent). Device page: not read on a station |
| 26 | Which devices are failing their ping right now? | `P/<network slot path>/monitor` | table "Pingables currently failing": Pingable, Consecutive Ping Fails, Current Status | 4.14.0.162 lab, 2026-11-30: the base page only, no failing-pingables table (the network was disabled) |
| 27 | Is a worker (alarm, driver) backed up? | `P/<component with a worker>`, e.g. `P/Services/AlarmService`, `P/Drivers/<net>/worker` | `isAlive`, `upTime`, `processing`, `numProcessed`, `average`, `utilization`, `queue.size`, `queue.maxSize`; alarm: `workInAlarmQueue` | not read on a station |
| 28 | What is the data-recovery service doing? | `sysManagers/dataRecoveryManager` | "Data recovery Performance Metrics", "Last 10 flushes", block sizes, "Data recovery Sources"; `n4_dr_load_report` ranks the events | not read on a station |
| 29 | What is the job service running? | `P/Services/JobService` | tables "Jobs" (Name, State, Progress, Start, Heartbeat, End) and "Thread Pool" | not read on a station |

Notes:

- Read the tables as found, never by row position: the layout differs between Niagara versions and the tool returns
  each page's own `tables`, `links` and `text`.
- Three differences found on 4.14.0.162 (a lab station, 2026-11-30) against the code reading: the station prints
  `tuning.wrieDesiredTicks` (the platform's own spelling of that label); a network page has an extra "License
  Limits" table (Feature, Used, Limit); and `lastSaveDuration` of `stationManager` holds an age text ("41 minutes,
  23,750 seconds ago"), not a duration. With the network disabled, the message-counter tables of the network page
  were empty.
- Costly pages, from the code read and not measured: a spy page is written on a web-server request thread, and
  `max_rows` and `max_bytes` cut the reply on the client, so they do not bound the station's work. `engineManager/hogs`
  sorts every component, `platform diagnostics/<command>` starts an operating-system process per fetch
  (`flash disk usage` runs `du -k /`), `console/<file>` reads the whole file, `localHistory/<history name>`
  may open the history file, `asyncQueue` takes the engine queue's monitor, and `P/<folder with many children>`
  prints one row per slot with no paging (not tagged: its size is `[INFER]`). `[CERT]` block 1484 section
  1484.7; the cost itself is `[INFER]`. The tool tags the first five by `kind: costly` on each link of `links` and
  answers a call on one of them without `allow_costly=true` with `status: not_fetched`, `kind`, a `reason` and no
  request to the station (`n4_station_health` and `n4_station_runtime` name their pages and are not gated):

  | Page | Why it costs | Code (4.14.0.162) |
  |---|---|---|
  | `sysManagers/engineManager/hogs` | builds an array of every component, reads two counters of each, sorts all, prints 100 | `EngineManager.java:580-625` |
  | `platform diagnostics/<command>` | starts an OS process on the request thread and reads it to the end; `flash disk usage` runs `du -k /` | `QnxCmdPage.java:28-50` |
  | `localHistory/<history name>` | opens the history table; may wait in 1 s steps for a table another thread is opening | `BLocalHistoryDatabase.java:497-525` |
  | `console/<file>` | reads the whole file into memory; backup files can be large | `ConsoleSpyDir.java:48-63` |
  | `niagaraNetwork/stations/<s>/pointsClient`, `.../pointsServer` | iterates every proxy point, or every subscription | `SpyPointsClient.java:37-78`, `SpyPointsServer.java:35-65` |

  The table is data in `go/internal/mcpn4/spy/costly.go`. No threshold of "too many components" is known, so none is
  proposed; `max_rows` and `max_bytes` stay client caps.
- Two groups of state-changing pages sit beside a page that may be read: `logSetup` (the page is read, its
  `logSetup/<LEVEL>` links change a level) and `sysManagers/engineManager` (the page and `hogs` are read, `resetHogs`
  and `resetPeakScanTime` clear counters). The tool refuses those paths and any name holding the CSRF token marker,
  and does not return such links in `links` (see the first spy-page paragraph above); on 4.14.0.162 the page lists
  an action as a link whose name carries a live token, not as a form.
- Code read for 4.14.0.162. 4.15.6.20 was compared by bytecode only (`[CERT]`, block 1484 section 1484.8). For the
  classes compared, the route names and the printed field names carry over (the one row that went is `portIds
  (static)` of the BACnet port page, which is not in the table); not every page class of the table was compared.
  One child name changed: `platform diagnostics/netstat -A` is `netstat -A (DNS)` there, with a new
  `netstat -An (No DNS)`, so a path with the old name is not found on 4.15.6.20. By bytecode, the state-changing
  links of 4.14 became POST buttons on 4.15.6.20: the tool names them under `actions` and never sends one; what a
  plain GET of an old token name returns there was not decoded. Apart from the pages marked 4.15.6.20 in the table,
  nothing here was fetched from a 4.15 station.

### What the station runs: uptime, loaded modules, jars on disk

`n4_station_runtime(max_rows=500, timeout_s=60)` answers "what is this station running, and does it
need a restart?" in one read. `uptime` comes from the spy page `sysInfo`: `boot_time`,
`current_time` and `up_time` as the station writes them, and `uptime_s` from its `bootTicks` and
`currentTicks`. `loaded_modules` comes from the spy page `sysManagers/moduleManager`, which lists
only the module parts the station has loaded (`name`, `vendor`, `version`; `count`, `truncated`).
The session lists no module jars, so `jars_on_disk` is `unavailable` unless the server was started
with `--niagara-home NAME=PATH` for the station: then the tool lists the `.jar` files of
`PATH/modules` (a link is never opened: `skipped`) and reads `META-INF/module.xml` only from the
jars that may hold a loaded part and from those changed after the boot. `mismatches` names each
difference with its `reason`: `version_differs`, `modified_after_boot`, `loaded_not_on_disk` or
`not_loaded_modified_after_boot`. The boot is this machine's clock minus `uptime_s`, compared with
the jar times on this machine's filesystem. `restart_needed` is `true` with any mismatch, `false`
only when the uptime, the whole loaded list and every jar are known and none differs, and `null`
otherwise; `restart_note` says which. Use it after a deploy: a station holds its module jars open
while it runs, so a jar it loaded changes only after a restart. Measured on Niagara 4.15: 311
loaded parts of 740 jars, under 1 s with the installation on a local disk and 13 to 20 s through
a mounted Windows drive.
`check_floors=true` (default false; read-only) answers "will this custom module load here?": for each loaded module that is
not a Tridium module it reads the module's own page under the module manager (the link of its row; a module with several
loaded parts is read once; one GET per module, at most 100) and compares the floor of each dependency its manifest declares
with the installed version (the highest loaded part named like the dependency: `control-rt`, or any part of a module named
`control`). `dependency_floors` has `modules` (each with `dependencies`: `name`, `vendor`, `floor`, `installed`, `verdict`)
and the findings `blocked` (the floor is above the installed version: a module built against 4.15 that needs `web-rt 4.15.6`
on a 4.14.0.162 station), `loose` (the floor is lower than the installed version by a major or minor), `unpinned` (no floor
declared) and `unchecked` (a page the station refused, a link or Dependencies table not found, or beyond the cap: said with the
reason, never counted as met, and `note` counts them). A dependency with no loaded part is `not_loaded`; an exact floor, or one
equal on major and minor, is `ok`. The floors are the manifest's, not proof the station accepts the module: they say where to
look. Without `check_floors` the reply is unchanged and no module page is read. The layout of the module page (a table titled
"Dependencies" with a Module or Name, a Vendor and a Version column) was not recorded on a station; a page without it is
`unchecked` with the path to read by hand (live check pending, #1275).






### Was the clock stepped: `n4_clock_check`

A clock step is the one time event that breaks histories, alarms and daily triggers, and the station
cannot say who made it: the only trace is a WARNING in the station log and the symptoms later (#1284).
`n4_clock_check(window="30d", max_events=50, timeout_s)` answers in one read-only call (one spy `sysInfo`
read, one load of the platform services folder, two bounded history reads; no plan, no token, nothing
written):

- `step`: `step_since_boot_s` = (`current_time` - `boot_time`) - `uptime_s`, the two times as the
  `sysInfo` page prints them (localized text) and the uptime from its ticks. `stepped` is true when its
  absolute value is at least 1 s plus the resolution of the two printed times (`tolerance_s`; 60 s each
  when the text has no seconds). It is the net step: a step forward and a step back cancel. A page that
  cannot be read, times in another form, or two times with different zone names (a daylight-saving
  change moves the printed time, not the clock) are `status: not_checked` with `reason` and `stepped:
  null`, never `stepped: false`.
- `clock_floor`: true when `current_time` is before 2015-01-01; the note says a licence file is read only
  at start and tested once, so a boot with such a date needs a restart once the date is right.
- `time_zone` and `system_time` of the SystemService platform service.
- `ntp`: `null`, never an error, when the station has no NTP platform service; else `{present, name, type,
  enabled, sync_at_boot, servers}` as the station holds them (the two NTP help pages disagree on the
  default of Enabled, so the doc's value is never used).
- `events`: the Log History lines `System clock modified: <n>ms` of the logger `sys.engine` (`source:
  log`, `ms` parsed) and the audit records `Time Synch` and `UTC Time Synch` (`source: audit`), newest
  first. `events_status` is `ok`, `partial` (one read failed: `events_note`) or `not_checked`
  (`events: null`).
- `note`: the station cannot say who changed its clock; a step under 1 s is not announced; DST and zone
  changes are not steps; an absent line is not proof that no step happened.

Read on 4.15.6.20 (lab, 2026-12-13): the `sysInfo` time prints `13 dic 2026 23:11 CST` (a Spanish month name, no seconds, so
`tolerance_s` is 121) and the net step since boot read -2.5 s (`stepped` false); the SystemService has the `timeZone` slot
(`America/Mexico_City;-21600000;0;null;null`, the encoded zone as the station writes it) and the `systemTime` slot. Not yet confirmed
on a live station: the NTP service slots (`enabled`, `syncAtBoot`, `timeServers`: the lab has no NTP platform service, so `ntp` is
null) and the audit record layout (no Time Synch record exists). The step arithmetic is proven on fixtures only: no lab clock was
stepped.

### What the next backup would contain

`n4_backup_preview(top=50, expect_files?, timeout_s=60)` (#1300) answers "will the file I care about be in the next backup?"; read-only
(no backup, no save, no action invoked; no plan, no token, nothing journaled). An online backup leaves out files by name and by folder:
the default `excludeFiles` is `*.hdb;*.adb;*.lock;*backup*;console.*;config.bog.b*;config_backup*` and `excludeDirectories` is
`file:^^history`, `file:^^alarm` and `file:^^webFileCache` (plus `dataRecovery` when a DataRecoveryService exists); offline backups keep
histories and alarms (`offlineExcludeFiles`, `offlineExcludeDirectories`; `BBackupService.java:129-158`, `:241-262`, 4.14.0.162, the slot
defaults identical on 4.15.6.20 by bytecode). Each station is filtered by the exclude lists found inside its own `config.bog` for an offline
backup, and for an online backup the running station only (`:717`, `:931-943`). A name test is a whole-name glob where `*` matches any run of
characters; its case sensitivity was not read. The kit's rule "never name a module file `*backup*`" (`build-types/logic.md`) is the same fact
seen from the module side.

It makes one load of `Services` (the four exclude slots of the BackupService, found by its type) and one read of the service's spy page
(`spy:/nav/localhost/station/Services/<name>`, the `component` route of `n4_spy_page`), whose entry "List Station Backup Files [N]" gives the
ORD of every file after the exclude lists (`BBackupService.java:1351-1362`). The page is read as a page, never by following a link that
acts (#1276): if the entry is a link the listing is `not_checked` with that reason and the exclude lists are still returned. Reply: `exclude`
`{files, directories, offline_files, offline_directories}`, each `{slot, value, patterns or list}` as the station returned it, `value` null
with a `note` when it did not; `listing` `{status, count (the N the page states), names (the first top), truncated, truncated_note,
complete}`; `expect` and `findings` for each name or station-relative path in `expect_files` (at most 100): `in_backup`, or `not_in_backup`
with a `flag` and the `why`: `in_excluded_directory`, `history_or_alarm_database_name` (a `.hdb` or `.adb` outside the history folders),
`backup_in_name` (the name contains `backup` and an `excludeFiles` pattern matches), `excluded_by_pattern`,
`excluded_by_pattern_if_case_is_ignored`, `not_in_list` (no rule read explains it: the file may not exist or sit outside the station directory)
or `listing_cut` (`not_decided`: the page text held only part of the names). Only a file you name is explained: no station read lists a
folder, so "a station folder above a size" and a stray `*.hdb` nobody names are not checked.

It is a preview of the BackupService's lists, not of what a given backup caller (provisioning, BACnet, the browser) does, and module jars,
the OS and the machine key are never in the file (`note`); the restore-side facts of the host are `n4_restore_facts`. Live check not done yet
on 4.14.0.162: the BackupService page read once by the route of #1278, recording whether the entry is a row or a link, its count and the time
it took (cost on a station with many files, #1277); until then the page is unread and the layout is the code's (`<pre>`, one ORD per line).

### Before a restore: the station-side facts

`n4_restore_facts(timeout_s=60)` (#1301) returns, in one object, the station-side facts a restore of a backup file is checked
against; read-only (no plan, no token, nothing journaled). A backup `.dist` records the exact OS, architecture, runtime (NRE and VM),
brand and every module with its version, and the installer refuses a target that does not meet each one ("Different target platform",
"Unmet dependencies"; `BBackupService.java:816-888`, `:759-814`, 4.14.0.162). The facts already exist in three tools' replies; this
tool gathers them in the form a comparison needs and makes no read of its own. Its three sources, and the request count, which is the
sum of those tools' own reads and no more: the SystemService load that `n4_station_health` makes (one slot load), the module manager page
that `n4_station_runtime` reads (`sysManagers/moduleManager`, one spy page) and the licence manager page that `n4_license_info` reads
(`sysManagers/licenseManager`, one spy page): three requests, with no sysInfo page, station clock, file or BQL read.

Reply: `host` `{host_id, model, os_name, os_version, architecture, niagara_version, nre_version, java_vm_version}`, each `null` with a
`<name>_note` when the station does not return it: the SystemService has no OS version, architecture or NRE slot, so those three are
always null with the reason (the platform daemon holds them and the station session does not reach it); `java_vm_version` is the
SystemService's `javaVmVersion` text as written. `modules` `{status, count, list [{name, vendor, version}]}`, every loaded part sorted by
name, then vendor and version (a null `list` with the typed status when the page was not read). `licence` `{status, host_id, license_kind,
brand, nearest_expiry {kind, name, expires}}` as `n4_license_info` reads them (the days left need the station's date, which
`n4_license_info` gives). The object carries no timing, so two calls on an unchanged station are identical. A group the station cannot
answer says so and the other groups are still returned.

The comparison with a manifest is done by the reader of the file: this tool reads no `.dist`, does not compare, lists nothing a backup
would contain and does not decide whether a restore is allowed. The target's platform may differ in what the station cannot see (the
platform's own OS and parts). Live check not done yet on 4.14.0.162: the reply is to be compared field by field with the platform's own
view of the same host, and the names the manifest writes for the NRE and VM versions and the architecture recorded (whether the station's
`javaVmVersion` is in the form the manifest writes is not known); #1275 (the dependency floors of a loaded module) and #1182 (a restore
document for a station-pull archive) are the related comparisons.

### Power loss readiness: the DataRecoveryService of a controller

`n4_power_loss_readiness(storage_cap?)` (#1307) says what a hard power cut would cost a controller, from the settings alone;
read-only (no plan, no token, nothing journaled). On a JACE-8000 or JACE-9000 the DataRecoveryService is the only thing between a
configuration, history or alarm change and the next station save, and it is a platform service of its own: `n4_station_health`
`platform=true` (#1189) reads the SystemService's fault flags, filesystems, watchdog and auto-save, never this service. The service
lives under Services > PlatformServices; its settings page is the DataRecoverySvc guide. It makes one slot load of
`Services/PlatformServices` at depth 2: the service is the child whose type ends in `DataRecoveryService`, and the `SystemService`
beside it tells a controller from a Supervisor (the same slot test as `host_class` of `n4_station_health`).

Reply: `status` `ok`, `no_service` or `not_applicable`; `slots` the eight slots of `BDataRecoveryService.java:210-232` (4.14.0.162):
`enabled`, `dataRecoveryStatus`, `lastStationSave`, `lastStationSaveSuccessful`, `persistentStorageSize`, `tooManySaves`,
`stationSaveLimit`, `alertOnReplay`. A slot the load leaves out at its declared default takes the contract's default; one the station
does not return is `null` with its note in `slot_notes`, never a guess. The five `warnings` `{id, text, source}`, with the source line
of each rule:

| `id` | when | source |
|---|---|---|
| `status_not_ready` | `dataRecoveryStatus` is not `Ready` (a disabled service is named) | `:210-232` |
| `alert_on_replay_off` | `alertOnReplay` is false: a replay after a power cut passes unseen; the alert "Data Recovery Replay" is raised only if the slot was set before the cut | `:661-670` |
| `too_many_saves` | `tooManySaves` is true: the saves came faster than `stationSaveLimit` (default 3 saves in 15 minutes) and the service set a station fault | `:228`, `:231`, `:2370-2387` |
| `storage_near_limit` | `persistentStorageSize` is above 75 % of `storage_cap`: the service forces a station save near 75 % of its store | `:796` |
| `no_service_on_controller` | `status` `no_service` on a controller: the service needs the licence feature and a host with `/dev/chunkfs` (QNX) or a mount path (NPSDK) | `:633-659` |

A load carries no cap for `persistentStorageSize` (a slot's facets are not in it), so `storage_percent` is `null` with a note unless the
caller gives `storage_cap`, the store size in the slot's own unit; no storage warning is made without it. A Supervisor (a PC host) has no
recovery store: the host test is valid only on QNX with `/dev/chunkfs` or NPSDK with a mount path, so a service there would fault, and the
tool answers `not_applicable` with that reason, never an error. A station whose host class the SystemService does not tell makes no
`no_service_on_controller` warning.

What the settings do not prove: the loss window depends on what is flagged Non-Critical (such a slot is not recorded) and on files outside
the three recorded spaces (configuration, history and alarm), which the service never sees; the reply says so in `loss_window_note`, with a
pointer to this paragraph. The detail view is the spy page `sysManagers/dataRecoveryManager` (`n4_spy_page`, or `n4_dr_load_report` for the
ranked sources); that page takes the block monitor while it renders, so it is read once and never polled, and this tool does not read it.
The four-property launcher setup a JACE-9000 needs before the service reaches `Ready` is not checked. Live check not done yet: the slot
names on a controller (none was available), the form the station writes `dataRecoveryStatus` in (its display text is taken), and the
`alertOnReplay` default.

### What feeds the DataRecoveryService most

`n4_dr_load_report(timeout_s=60)` (#1308) ranks the sources of the recovery store's load and lists the slots that are candidates for the
Non-Critical flag; read-only (no plan, no token, nothing journaled). Every recorded change is a synchronous append to a small
non-volatile store, so a module or a link that rewrites a persisted slot at timer rate fills it and forces early station saves. The
component recorder keeps a list of its recent events, limit 200 (`sys.dataRecovery.spy.limit`,
`BDataRecoveryComponentRecorder.java:97-102`, `:555`, 4.14.0.162; the recorder and alarm classes are identical on 4.15.6.20), and the spy
page `sysManagers/dataRecoveryManager` shows it, with the alarm database's "Alarm Events Recently Recorded"
(`BFileAlarmDatabase.java:339-402`). A slot flagged TRANSIENT or Non-Critical, and a changed event on a LINK_TARGET slot, are not
recorded (`BDataRecoveryComponentRecorder.java:123-166`). Non-Critical exists from 4.10 and is cleared by default; the help's example of an
unsuitable station saved every 6 minutes.

The page is fetched once per call. It holds the block monitor while it renders, so the tool refuses a repeat inside 60 s before any
request (it is never polled). The reply states that the list is the last 200 events, not a rate (`window_note`). `ranked` is
`[{source, slot_path, events, bytes}]`, most events first, then most bytes (`bytes` null when the page has no size column);
`alarm_events` the rows of the alarm table as found. `non_critical_candidates` `[{slot_path, events, bytes, why}]` are the slots written
at least 5 times in the window whose name does not suggest a setpoint (`setpoint`, `sp`, `target`, `limit`, `fallback`, `default`,
`override`, `min`, `max`, `enable`), that carry no operator flag and that no link writes into (the source of a link may be an operator
write path); each reads the slot's component once (the 20 best-ranked only). A slot that cannot be judged is in `excluded`
`[{slot_path, events, reason}]`, never listed as a candidate. A station with no such page answers `not_applicable` (a Supervisor has no
DataRecoveryService), a page with no events table `not_recognized` with its table titles, never an empty load. The tool sets no flag:
that is a write the existing flag tools make, and a flagged slot is not recovered after a power cut, so "rebuildable" is the caller's check.
Live check not done yet: the layout of the page's rows on a controller. The events are taken as the rows of the table with a path column
(a Slot Path or Path header), with optional Source and Bytes columns; a different layout is `not_recognized`. The history side beyond what
the page lists is not read.

### After an unexpected reboot: was the stop clean, what was lost

`n4_restart_forensics(top=10, timeout_s=60)` (#1309) is read-only (no plan, no token, nothing journaled; it restores nothing and
runs no save). Niagara 4.14.0.162 has no clean-stop marker (a search of the niagarad and nre decompiles for one gives no hit), so the
answer is built from clues no other tool combines. Reads: the `sysInfo` page (`uptime`; the boot is the station's `systemTime` minus
that uptime), the `sysManagers/stationManager` page (`lastSuccessfulSaveTime`, `StationManager.java:77-100`), the AuditHistory (the
last record at or before the boot: the last thing the previous run audited), on 4.15 the `Startup` and `Shutdown` events of
SecurityHistory (newest 20), and, for the `top` busiest regular histories (enabled, shortest interval), the last record at or before
the boot (the extension's own last-record time when that is already before the boot, else one history read each).

The version split. 4.15.6.20: `Station.startStation` and `Station.shutdown` each write a security audit event, `Startup` ("Station
startup has completed.") and `Shutdown` ("Station shutdown has been requested."); the strings are absent from 4.14.0.162. A `Startup`
with no `Shutdown` before it is an unclean stop (`verdict` `unclean_stop_recorded`, `probable_unclean_stop` true, `evidence` names the
two events), a `Shutdown` before it a clean one (`clean_stop_recorded`, false); when the events cannot decide (the newest event is
not a Startup, or none precedes it) the clues below decide. 4.14.0.162, and any version this tool has not seen the events on: a
`gap` is a history whose last record before the boot is older than its interval plus 30 s (the uncertainty of a boot told from a
clock and an uptime): `probable_unclean_stop` (true, `evidence` names the history). No gap with at least one history checked is
`no_evidence_of_unclean_stop` (false), the strongest statement there: it never says `clean`, because a clean stop and a power cut
between two records look alike (`limit_note`). Nothing checkable is `not_determined` (null).

Reply: `uptime`, `boot`, `last_save`, `last_audit_before_boot`, `loss_window` (`from`, `to`, `seconds`: the audited span after the
last save and before the stop, so the audited changes inside it were not saved; null with a note when a time is unknown or no
audited change follows the save; history and alarm records are not counted), `audit_events`, `histories` (`considered`, `checked`,
`gaps`), `verdict`, `probable_unclean_stop`, `evidence`, `non_critical_note`. A source the station cannot answer is a section with
`status` `not_checked` (or the typed spy status) and its reason, never an omitted field. Without the recovery service the open
4096-byte page of each history written in the last 5 minutes is lost, about 340 numeric records; a history flagged Non-Critical, and the
log history, were not recorded by the recovery service, so they can be empty after a cut even when nothing else shows a gap
(`non_critical_note`). The alarm database's last record is not read in this version. Read on 4.15.6.20 (lab,
2026-12-13): the `stationManager` page has the row `lastSuccessfulSaveTime`, which prints localized text with the zone name and no
seconds (`13 dic 2026 23:11 CST`), not an ISO time, so `last_save.time` was always null and `loss_window` never computed: the time is
now read in the offset of the station's own clock (to the minute); and SecurityHistory holds the operations `Startup` and `Shutdown`
(verdict `clean_stop_recorded` on a Startup that follows a Shutdown). SecurityHistory keeps 500 records and each login
is one, so on a station that is being read the `Startup` of the last boot can roll out within the hour: the events section then says the history may
have rolled and the history gaps decide. Not checked on a station: the history-before-boot read on a real
history after an unclean stop. The clock check is `n4_histories_audit` (#1285).

### Runbooks: MCP prompts and resources

Besides its tools, the server offers three recurring procedures as MCP prompts (`prompts/list`,
`prompts/get`) and as Markdown resources (`resources/list`, `resources/read`, URI
`runbook://<name>`), in read-only and write mode alike; `initialize` advertises the `prompts` and
`resources` capabilities. A client shows them as slash commands or attachable documents; the
prompt fills the `{{argument}}` placeholders, the resource is the text as written.

| Name | Arguments | What it walks through |
|---|---|---|
| `post-deploy-check` | `station` (required), `scope`, `module` | after a module deploy and restart: `n4_station_runtime` (`restart_needed`, module version), health deltas, new alarms, the commissioning summary; read-only |
| `alarm-triage` | `station` (required), `source`, `since` | open alarms grouped by source and class, classes without a recipient, each event sized with `n4_event_report`, acknowledgements proposed, never performed without approval |
| `commissioning` | `station`, `scope` (both required) | the commissioning report recipe below, every fix through dry run and token, save with persistence evidence |

The runbooks are files under `go/internal/mcpn4/runbooks/files/` (front matter `title`,
`description`, `arg name[!]: description [= default]`, then the body). A test refuses a runbook that
names a tool the registry does not hold, a placeholder that is not a declared argument, or an
argument never used. An unknown prompt or a missing required argument is a JSON-RPC invalid-params
error; an unknown resource URI answers `-32002`.

### Behaviour diff around a deploy

`n4_behavior_snapshot(name, scope="station:|slot:/", max_points=5000, timeout_s=60)` reads every
control point below `scope` once (`select slotPath, out.value, status.bits from
control:ControlPoint`) and writes it to `<state-dir>/snapshots/<name>.json` (0600, never
overwritten: a taken name is refused). Take it before a module deploy.

After the deploy and restart, `n4_behavior_diff(before, after=None, tolerance=0, limit=50)`
compares that snapshot with a second one (`after`, no station read) or, without `after`, with a
live read of the same scope (needs `n4_connect`). It lists `status_changed` (the status flags by
name, before and after), `value_changed` (the out value text differs), `missing` and `new` points,
each as `{count, items, more}` sorted by path, and `summary` with `unchanged`. Values are compared
as the station writes them; with `tolerance`, two values that both read as numbers (a locale
decimal comma such as `21,5` and a trailing unit such as `21.5 °C` allowed; `1,234.5` is text)
count as equal within it. When either side was truncated by `max_points`, `missing` and `new` are
`{not_checked: why}`, never a zero. `notes` say when the two sides come from different stations or
scopes. Recipe:

1. `n4_behavior_snapshot(name="before_<module>_<date>", scope=<the part the module drives>)`.
2. Deploy, restart, `n4_station_runtime` (`restart_needed: false`).
3. Wait for the drivers to poll (a point read right after the restart may still be `stale`), then
   `n4_behavior_diff(before="before_<module>_<date>", tolerance=<the noise of the process>)`.
4. Explain or fix every item; an intended change is still listed, so say which ones were expected.

### Inventory diff

`n4_inventory_snapshot(base="station:|slot:/", depth=6, max_components=20000, slots=None)` loads
`base` once over BOX and writes every component down to `depth` levels below it (slot path, type,
handle and recorded slots) to `<state-dir>/exports/inventory-<station>-<UTC time>.json` (0600, a
name the server makes, never overwritten; a second snapshot of the station in the same millisecond
gets `-2` before `.json`). The reply gives `name`, `path`, `components`, `bytes`,
`truncated` (stopped at `max_components`) and `notes`. By default the recorded slots are the
configured properties: the simple and Status values directly on a component (a Status as
`value {status}`), without runtime state, so two snapshots of an unchanged station diff to empty.
The type contract decides, not the slot type: a writable's `fallback` (flags 0) is recorded. Left
out: a slot flagged `t` transient on the instance or in its contract (a point's `out` 267 = `rtso`,
the inputs other than `in1` and `in8`, a history extension's `status` and `lastRecord`), a Status `out` its contract does not
declare without `r` and `t` (a constant block's configured `out` stays), and an input a link drives
(its `targetSlotName`; `in1` and `in8` are readonly, not transient). A component below a transient
slot (such as the `lastRecord` record) is left out with everything below it. Readonly alone is
configuration. When the contracts cannot be read, `notes` says so and only instance flags, Status
outs and linked inputs count. `slots=["facets", "out"]` records those
slots instead, a Status slot as `value {status}`.

`n4_inventory_diff(a, b, limit=200)` compares two snapshots by slot path and reads only the two
files (no station request, no session). `a` and `b` are snapshot names as the snapshot reply gives
them (`.json` optional); a name with `..` or a path separator, or one that is not under
`<state-dir>/exports/`, is refused. The reply lists `added` and `removed` components
`[{path, type}]`, `changed` slot values `[{path, slot, before, after}]` (`null`: not sent, at its
default or absent), `type_changed` and `handle_changed` (informational: a re-created component),
each cut to `limit` (`truncated`), `counts` of every list before the cut plus `unchanged`, and
`notes` when the sides differ in station, subtree, recorded slots or contracts, or one was
truncated. Recipe: snapshot before a change, snapshot after it, diff; explain every item.

### Health snapshot and diff

No source gives a threshold for engine scan time, interscan time, queue peaks or thread counts, so
the only way to judge them is against the same station at an earlier time: before and after a
module install, or week over week (#1196).

`n4_health_snapshot(name, platform=true, engine=true, timeout_s=60)` reads what `n4_station_health`
reads (the SystemService slots as `system`, the Global Capacity table as `capacity`, with `platform`
the heap, CPU, memory, threads, pools and history database, with `engine` the scan, interscan and
queue figures; no CPU sampling, no driver queries) plus the station's uptime from spy `sysInfo`,
and keeps only the numbers, each under a dotted key such as `engine.scan.average_ms`,
`platform.threads.peak` or `capacity.Points.used`. The file is `<state-dir>/snapshots/<name>.json`
(0600, never overwritten: a taken name is refused), in the directory of the behaviour snapshots and
under the same name rule. It records the station name, `taken_at` (this machine's clock),
`station_time` and `uptime_s`. A value the station did not give is absent, never 0, and a section
that could not be read is listed in `not_read`. Left out on purpose: lists without a name or type to
key them by, the engine hogs (a top list whose members change), the platform `cpu` and `memory`
items (they repeat `system`) and the days left to an expiry. Read-only toward the station: no plan,
no token, nothing journaled as a write.

`n4_health_diff(before, after)` compares two such files and returns only the numbers that changed,
each as `{key, before, after, difference, cumulative}`. `cumulative` is true for a counter that only
grows until the station restarts (the scan count, the thread and hog totals, capacity `used`).
`station_restarted` is true when the uptime went down between the two snapshots (cumulative values
then start again and `restart_note` says so), false when it did not, and null with a note when either
uptime was not read. A number read in one snapshot only is in `not_read` with the side that has it
(`read_in`), never a change to zero. There is no verdict: it reports numbers, not "regression". It
reads two local files and does not contact the station. `n4_behavior_diff` refuses a health snapshot
and the reverse, by the format each file names.

Recipe: `n4_health_snapshot(name="before_<module>_<date>")`, install and restart, wait for the station
to settle, `n4_health_snapshot(name="after_<module>_<date>")`, then
`n4_health_diff(before=..., after=...)`. Read `station_restarted` first: after a restart every
cumulative number is smaller or small again, and only the others compare.

Read on 4.15.6.20 (lab, 2026-12-13): a snapshot took 51 values in four sections (`system` 6, `capacity` 6, `platform` 26 with the
filesystems, `engine` 13), none `not_read`, the `uptime_s` came from the `sysInfo` ticks, and two snapshots a second apart diffed to the
11 values that moved (heap, threads, one action queue, the CPU reading). A restart between two snapshots was not made, so the restart
detection is proven on fixtures only, and 4.14.0.162 was not read. Not in the snapshot yet: the poll statistics.
### Poll counters per driver network

`n4_poll_diagnostics(network=None, window_s=0, limit=50, timeout_s=60)` (#1280) reads, per driver network, the numbers
only the spy pages hold (rows 22, 25 and 26 above). It is read-only: no plan, no token, nothing journaled. One query
(`select slotPath, type from driver:DeviceNetwork`) lists the networks, then at most three spy GETs per network, only for the
networks asked (`network`, an ORD or slot path; omit it for all). Each network has:

- `scan`: `scan_frequency`, `scan_count`, `last_scan_duration` and `proxy_point_count` as the `tuningPolicies` page prints them
  (the two durations stay text, since the unit is part of the print). No warning here: the cycle time against the rate is the
  `poll` section of `n4_station_health` (#1188).
- `counters` (a basic or Modbus network, from the network page): each message counter by the name the page prints
  (`Total Sent Messages`, `Total Failed Messages (timeouts)`, the rates, and for Modbus the CRC, LRC, transaction-id and
  partial-receive counters), a number or `null`. They are cumulative since the last restart. `devices` has one entry per
  row of the "Device Transaction Info" table with `no_response`, `crc` and `lrc` taken from the headers that say so and
  every cell by its header under `cells`.
- `failing_pingables` from the `monitor` page: `{pingable, consecutive_ping_fails, status}`. The page prints that table
  only while some pingable fails, so a page without it gives an empty list and a note.
- `not_checked`: an item whose page the station refused, with the reason (a 403 says spy pages need a super user); the
  other items are unchanged. `NaN` and `Infinity` are `null`; a disabled network prints no counters, so they are `null` with a
  note, never 0.

With `window_s` above 0 (at most 45) the network pages are read twice, `window_s` seconds apart, and `counters_delta` and
`devices_delta` are the difference. **Not in this version:** the BACnet poll service page (poll lists per bucket, `splitCount`,
the repack interval, the entries per list) and the BACnet device pages (`pollTimeouts`, `isPolling`): they sit under a port
slot of `bacnetComm/network` (`ipPort` on 4.15.6.20: the page is `bacnetComm/network/ipPort/pollService`, a `bacnet:BacnetMultiPoll`),
so a BACnet network gets `scan` and `failing_pingables` and `not_checked.bacnet_poll_lists` says so. **Live check on 4.15.6.20
(lab, 2026-12-13):** the nine counters of the Modbus TCP network page (`Total Sent Messages` to `Total Partial Rx Msgs`), the six
headers of its Device Transaction Info table (`Address`, `Mode`, `Request`, `NoResponse`, `CRC/LRC`, `TransactionId`) and the monitor
page's table "Pingables currently failing" (`Pingable`, `Consecutive Ping Fails`, `Current Status`) read as the code names them, with a
device down; the monitor lists a pingable only after a ping failed (`pingFrequency`, 5 minutes by default), so a device saved down was
missing for the first minutes after the start and listed after. The BACnet poll service page prints `BacnetPoll` (`isAlive`, `ticks`,
`dibs size`, `statsCount`, `splitCount`, `lastRepackTime`, `repackInterval`) and `BacnetMultiPoll` (`dibsPolls`, `stats`, `sleep`,
`nextBucket`) tables, the statistics as ` -` before a first poll: no BACnet point was polling, so the per-bucket lists were not seen.
Not in this version: reading that page and the device pages.

### One proxy point's tuning state

`n4_point_tuning_state(point, timeout_s=60)` (#1281) answers "is this output going to the field, and when did it last
go?" from the spy page of the point's proxy extension (row 21 above): one GET of `P/<point slot path>/proxyExt`, built
from `point` (an ORD or slot path such as `station:|slot:/Drivers/ModbusNet/Device$201/Temp`, `$20` for a space). It is
read-only: no plan, no token, nothing journaled. The reply has `status` (`ok`, or `not_checked` with a `reason`: the
point has no `proxyExt` page, so it has no proxy extension or the path names no point; a 403, which says spy pages need
a super user; a page with no ProxyExt table), `point`, `page` (the route read) and `observed_at` (this server's clock
when the page was read: the page prints no time, and the station's clock was not read, so it is not the station's time).
Beside them, as the page prints them: `fatal_fault`, `stale`, `read_fault` and `write_fault` (text; `null` when the page
prints null), `last_working_age_s`, `read_age_s`, `write_age_s` and `write_desired_age_s` (seconds, parsed from the
printed `null`, `<n>ms` or `<n>sec`, so `120ms` is 0.12; any other text is `null` with a note), `subscribed`,
`write_pending`, `state` (the words as printed, such as `{down disabled desiredSub}`), `process_id`, and for a BACnet
proxy `bacnet` with `last_write_level`, `last_read_error`, `sub_state` and `prioritized_pv` as printed (`null` for a
page that prints none of them).

The numbers are ages at the moment of the read, not the times of events, and they do not replace the point's `status`
and `faultCause` slots, which stay the first read. Rows are read by name, never by position, and an unknown row is
ignored, since the printed names differ between versions; the row the platform spells `tuning.wrieDesiredTicks` is
never required (the correct spelling is read too). It gives no verdict ("will write on start"): that is
`n4_restart_readiness`, which reads the policy slots.

**Live check on 4.15.6.20 (lab, 2026-12-13):** a BACnet proxy page (a boolean output of a device that is down) and a Modbus one were
read with `n4_spy_page`. The tuning rows are in the table "ProxyExt" with the names the reader uses (including the spelling
`tuning.wrieDesiredTicks`); `lastWorking` prints `true {ok} @ def` on the BACnet page, not null, `<n>ms` or `<n>sec`, so
`last_working_age_s` is null with a note. The rows only a BACnet proxy prints are in a second table, "BacnetProxyExt" (`asnType`,
`dataSize`, `lastReadError`, `ticket`, `prioritizedPV`, `lastWriteLevel`, `subState`, `pollService`), which the reader did not
read, so `bacnet` was always null: it reads that table now, and the level and the sub-state print as plain numbers (`0`) and the
prioritized value as `true`. Not known: the meaning of each word of `state` beyond `{down}` and `{down disabled desiredSub}`, the
form of the level after a write, and the base of the ages after a station restart.

### One table of the whole station: `n4_global_discover`

"Which devices do we have" has no single answer on a Niagara station: there is no discover-all class,
and the Driver Manager has no Discover over all networks. What every driver shares is the station
database, so `n4_global_discover` (mode `inventory`, the default; `base` `station:|slot:/Drivers`,
`max_rows`, `max_not_ok` 20, `timeout_s`) puts it in one reply (#1200). It is read-only and
**generates no field traffic**: no discovery job, no ping, no plan, no token, nothing journaled.
`mode=discover` is refused there with a pointer: it puts traffic on the field network, so it is the
write tool `n4_global_discover_run` (see Writing safely).

- `networks`: path, name, type, `status`, `enabled`, `devices` and `points` totals and `discovery`
  `{class, reason}`: `available` (BACnet, NiagaraNetwork), `excluded_changes_the_network` (LonWorks,
  NRIO) or `none` (Modbus, SNMP, oBIX and any other type).
- `devices`: network, path, name, type, status flags, enabled, `fault_cause`, `last_ok`, `last_fail`,
  `last_fail_cause`, `point_count` and `address`, an object keyed by what the driver has: BACnet
  `address` and `instance`; Modbus `deviceAddress` (Modbus TCP also `ipAddress`, `port`); Niagara
  station `address`, `hostModel`, `version`; LON `neuronId`, `programId`, `nodeState`,
  `subnetNodeId`; SNMP `ipAddress`, `port`; NRIO `address`, `uid`, `deviceType`, `installedVersion`;
  oBIX `lobby`. An address that could not be read, or of a type with no known path (KNX, M-Bus, OPC
  UA and others), is `null` with `address_note`; it is never guessed, and a failed address query
  leaves every other field intact. The built-in local device is flagged `local_device` and left out
  of the totals, as `n4_inventory` does.
- `points`: per device, `total`, `by_flag` and the not-ok points up to `max_not_ok` (`not_ok_count`,
  `not_ok_truncated`).
- `coverage`: one line per network type saying what the inventory cannot show. A registered device
  that is off is shown with its health; an unregistered device is not shown, and a network with no
  discovery is "not discoverable, inventory only", never "no new devices".
- A query cut at `max_rows` sets `truncated` and `totals_note`: the totals are then lower bounds.

The rows come from the three queries of `n4_station_health` and its device detail query, plus one
select per address field and device type, so a column the station cannot resolve fails alone.

Read on 4.15.6.20 (lab, 2026-12-13): inventory of six networks (NiagaraNetwork, oBIX, a file network, a custom driver, BACnet and Modbus
TCP), five devices and 37 device points. The BACnet address columns answer (`address` `1:<ip>:<port>` and `config.deviceObject.objectId`
`device:<n>`), and so do the Modbus TCP `deviceAddress`, `ipAddress` and `port`; a device of a driver with no address path has `address`
null and `address_note`. A select over a type for a column the type lacks answers NULL on every row, not an error (the query tool
warns), so a wrong column name shows as null, never as a failure. Not seen: the LON `deviceData.*` columns and the NiagaraNetwork station
`address`, `hostModel` and `version` (no such device on the station); 4.14.0.162 was not read.

### MS/TP trunks: `n4_mstp_report`

MS/TP trunk set-up is read by hand, and the station validates none of it: nothing compares the
station's own address with its Max Master, and the value is forwarded to a coprocessor or a native
daemon. `n4_mstp_report(network?, base?, max_rows, timeout_s)` joins the slots (#1282). Read-only:
slot loads of the components below `<BACnet network>/bacnetComm/network` and one device query per
network; no plan, no token, no slot written.

For each BACnet network (`network` names one; otherwise every one below `base`) and each MS/TP port:
`port`, `port_name`, `trunk` (`mstpTrunk`), `baud` and `baud_bps`, `mstp_address`, `max_master`,
`max_info_frames`, `network_number`, the port's `status` flags and `fault_cause`, the hidden
`usage_timeout` and `tx_throttle` read by name, and `devices` (path, name, MAC; the built-in local
device is left out). A slot the station does not answer is `null` with a line in the port's `notes`;
a slot at its type default is filled from the type contract, as `n4_read_slots` does. A network with
no MS/TP port has `ports: []`, not an error.

A device is placed on a port when the network number of its BACnet address equals the port's
`networkNumber` and its MAC is one octet. That rule is inferred, not confirmed on a station. A
one-octet MAC no port takes is listed under `unassigned` with no finding; `devices_not_mstp` counts
the other addresses (BACnet/IP and the like).

`findings`:

- `station_mac_above_max_master` (error): the station's address is above its own Max Master. Nothing
  in the station's code stops it, and the vendor definition of Max Master (the highest allowable
  address for controllers) makes it contradictory.
- `device_mac_above_station_max_master` (information only, never an error): whether it matters
  depends on the node that polls that MAC, which the station cannot read. A vendor-quoted safe rule is
  to set Max Master to the highest MAC with room for the highest-MAC master.
- `duplicate_mac`: two or more devices of one port share a MAC (the same MAC on two ports is none).
- `mstp_ports_over_6`: more ports than the code cap (licence `port.limit`).

The reply says `note`: this reads configuration, not the wire. A port that loads can still carry a
wrong value, and the values the coprocessor is running are not read here.

Read on a 4.15.6.20 station (lab, 2026-12-13), which has only an IP port: `bacnetComm/network` holds `ipPort` (a
`bacnet:NetworkPort` whose `link` is a `BacnetIpLinkLayer`, with `networkNumber`, `status` and `faultCause` on the port, so those
three slot names are confirmed), `routerTable` and plain slots (`routingEnabled`, `minimumRouterUpdateTime`...). A child with no `link`
is not a port: the reader used to fail on it and answered "internal error" on any such station (fixed, #1282). A BACnet/IP device
address prints `1:<ip>:<port>` (network number, then the IP and port), not hex octets, and counts in `devices_not_mstp`.

Not yet confirmed on a live station (it has no MS/TP port, and a link layer cannot be made apart from its port): the slot names and
defaults of `BBacnetMstpLinkLayer` (`portName`, `mstpTrunk`, `baudRate`, `mstpAddress`, `maxMaster`, `maxInfoFrames`, hidden
`usageTimeout` and `txThrottle`), whether a load carries the hidden slots, how an MS/TP device address prints (`network:MAC` as
hex octets is assumed, as in `n4_discover_devices`), and the device-to-trunk rule.

#### Counters: `counters=true`, `window_s`

A bad trunk is never a status in the station: nothing turns a damaged frame, a lost token or a silent
neighbour into a fault or an alarm. The coprocessor counts about 70 things, and the station shows them
only through a `Tokens` child of the port (#1283). With `counters=true` (default false; the reply is
unchanged without it) each port gets `tokens`, read from that child by slot reads only: the tool never
sets `parseAllMetrics` and never invokes `getStatistics` or `resetCounters`.

- `received_tokens` (a rate, refreshed every Update Interval, default 30 s) and `generated_tokens` are
  the two real slots. Every other counter is a hidden slot, named by its key in lower case without
  spaces, that exists only after `parseAllMetrics` is true. With it false the reply carries the two
  slots and the text "enable Parse All Metrics to see the rest (a write)", and the classification is
  `not_measured`, never an "ok". With it true, `counters` lists the ones the station answered, by
  name; a counter it did not answer is absent, never 0.
- `window_s` above 0 reads the counters twice that many seconds apart: `rates` gives the change and
  the change per second of each counter that moved. Each reading is one update interval old
  (`lag_note`).
- `classification` is a lead, labelled `inferred from the Tokens help page` (Niagara's own page of the
  component, not code, and no threshold is sourced), with the counters it used in
  `classification_counters` (first and second reading of each; `null` when the second reading lacks the counter):
  `no_traffic_heard` (`solemaster` 1 with `rxbytestotal` flat over the window,
  or `validframes` 0 without one: nothing is heard on the wire, which does not mean the trunk is
  healthy), `noisy` (CRC, framing or overflow counters rising), `slow_device` (a `t_usage_85_plus` or
  `t_usage_35_85ms` bucket growing), `ring_unstable` (`pollstation` or `nextstation` changing together
  with `retrytokencnt`), `host_queue` (`apptxq_overflow`, `txmsgbufferfull` or `ioerrorgetavail`
  rising), `nothing_rising` (every group read over a window and none rose: not a verdict of health) or
  `not_measured` (no window, parseAllMetrics false, or a group with no counter read; the note names
  it). `also` lists any other class that matched.
- With `parseAllMetrics` on, `slot_differs_from_coprocessor` compares the slots `maxMaster`,
  `maxInfoFrames` and `mstpAddress` with the dump values `maxmaster`, `maxinfoframes` and `macaddress`:
  a difference is listed with a finding of the same name (a refused Max Master is logged once and never
  retried, so the slot can differ from the running value), equal values report nothing, an absent dump
  value is `not_measured`.
- A port with no `Tokens` child gets `tokens_advice` (add one for a baseline) and nothing else.

Not yet confirmed on a live station: no value of these counters has been read on a station (the lab has
no coprocessor); the slot names are from the 4.14.0.162 sources, and the fixtures are built from them.

### Refrigeration fault rules over history

`n4_refrigeration_faults(rules, period | start/end, max_rows=5000, limit=50)` runs the rules named
in `rules` over history data and reports findings only (read-only). Each history is read once per
call with the locale-free query (`timestamp.encodeToString, value.encodeToString`); every threshold
is a required argument, since the sources disagree (a short cycle is a run under about 2 minutes
for some and under 10 for others).

| Rule | Histories | Thresholds | Finding |
|---|---|---|---|
| `short_cycling` | `run_history` (boolean) | `min_run_s`, `max_starts_per_hour` | a finished run shorter than `min_run_s`; a clock hour with more starts |
| `defrost_termination` | `defrost_history` (boolean), `coil_history` | `terminate_temp`, `max_minutes`, `slack_minutes` | a cycle whose coil never reached `terminate_temp` and lasted at least `max_minutes - slack_minutes` (ended by time); `cycles` counts temperature / time / early / open |
| `setpoint_not_reached` | `temp_history`, optional `exclude_history` (boolean, e.g. defrost) | `setpoint`, `band`, `min_minutes` | a period above `setpoint + band` for at least `min_minutes` (a sample holds until the next) |
| `over_amps` | `amps_history` | `limit` | a clock hour with samples above `limit`, their count and the peak |
| `door_drift` | `door_history` (boolean), `temp_history` | `max_rise`, `after_minutes` | an opening after which the room rose more than `max_rise` until close + `after_minutes` |

Each rule is `{count, items, more}`, `summary` has one line per rule (`ok`, `N finding(s)`,
`not checked: why`), and `histories` lists each read with `records`, `null_records` (records with a null status carry no
value and are left out) and `truncated` (more records existed; the oldest were cut). A history that could not be read makes its rule `not_checked`,
never clean. An event still open at `end` is cut there.

### HVAC fault rules over history

`n4_hvac_faults(rules, period | start/end, max_rows=5000, limit=50)` is the HVAC sibling of
`n4_refrigeration_faults`, with the same shape: read-only (no plan, no token, nothing journaled), each history
read once per call, every threshold a required argument with no default (the sources disagree), findings only. The
caller names the histories; the tool finds none by tag or by name. The reply has one `{count, items, more}` per
rule, `summary` (`ok`, `N finding(s)`, `not checked: why`), `histories` (each read with `records`, `null_records`
and `truncated`) and `requests`. A history that could not be read makes its rule `not_checked`, never clean; a
period still open at `end` is cut there. A sample holds until the next one. An optional gate history (fan,
occupied) is on when its value is above 0; a gate with no value yet suppresses the finding.

| Rule | Histories | Thresholds | Finding | Sources |
|---|---|---|---|---|
| `simultaneous_heat_cool` | `heating_history`, `cooling_history` (valve command or position, percent); optional `fan_history`, `occupied_history` (boolean gates) | `min_open_pct`, `min_minutes` | each period in which both signals were above `min_open_pct` for at least `min_minutes`, with start, end and the mean of each signal | the vendor's Analytics algorithm `Simultaneous_Heat_Cool` (above 0 %, 15 minutes, occupied, fan on) is one source for the thresholds; the caller chooses |
| `economizer_not_used` | `damper_history` (outdoor-air damper command or position, percent), `oat_history`; optional `cooling_history` (numeric or boolean), `occupied_history` (boolean) | `oat_below`, `damper_at_most_pct`, `min_minutes`; optional `max_gap_minutes` | each period with outdoor air below `oat_below` and the damper at or under `damper_at_most_pct` for at least `min_minutes` (and, when given, cooling above 0 and occupied on), with the mean of each signal | the vendor's Analytics algorithm `EconomizerNotRunning-TempBased` (outdoor air below the economizer setpoint, economizer off, occupied, more than 30 minutes); the caller chooses and states the unit |
| `mixed_air_out_of_range` | `mat_history`, `rat_history`, `oat_history`; optional `fan_history` (boolean) | `tolerance`, `min_minutes`; optional `max_gap_minutes` | each period in which mixed air was below the lower, or above the higher, of return and outdoor air by more than `tolerance` for at least `min_minutes`, with the means and `max_excess` (the largest distance beyond the range, before the tolerance) | open-fdd rule FC2 (tolerance 1.15 °F, start-up delay 600 s, confirm 300 s) is one source; the caller chooses |
| `hunting` | `output_history` (a loop output, or a valve or damper command) | `window_minutes`, `min_span`, `min_reversals`, `deadband` | each consecutive window (from the first record) in which the output moved over at least `min_span` and reversed direction at least `min_reversals` times, counting only changes larger than `deadband`, with `span`, `reversals` and `samples` | open-fdd rule PID-HUNT-1 (a one-hour window, a span of 20 %, 4 reversals, a 1 % deadband) is one source; the caller chooses |
| `setpoint_never_resets` | `setpoint_history`, `load_history` (what the setpoint should follow: outdoor temperature, a valve position, a zone demand) | `max_setpoint_span`, `min_load_span` | one finding or none for the period read: the setpoint stayed within `max_setpoint_span` while the load moved over at least `min_load_span`, with the range of each | inferred; a lead, since a fixed setpoint can be the design |
| `command_feedback_mismatch` | `command_history`, `feedback_history` (both numeric, or both boolean) | `min_minutes`; `max_difference` for a numeric pair | each period in which the feedback differed from the command by more than `max_difference` (a boolean pair: disagreed with it) for at least `min_minutes`, with the means and `compared_as` | the vendor's `Cooling_Valve_Open_100_Percent` and `Prolonged_100_Percent_VAV_Damper` in the Analytics library are the neighbours; open-fdd rule CMD-1 gives no equation |
| `output_at_limit` | `output_history` | `min_minutes`, and one of `at_least` or `at_most` | each period at or beyond the limit for at least `min_minutes` | inferred |
| `leak_when_closed` | `command_history` (the valve), `upstream_history`, `downstream_history` (the temperatures before and after the coil); optional `fan_history` (boolean) | `closed_at_most`, `max_delta`, `min_minutes`, `settle_minutes` | each period with the valve at or under `closed_at_most`, past `settle_minutes` after closing, in which the temperature across the coil still differed by more than `max_delta`, with `peak_delta` | inferred; a lead: a wrong sensor or a second coil between the two sensors gives the same finding |

Two histories are aligned by holding the last value of each. `max_gap_minutes` (optional, on the economizer rules,
applied to every history of the rule) stops a sample holding after that long, so a period breaks at a gap instead
of bridging it; leave it unset for histories that record only on change, which can be flat for hours. Not-enough-data
cases are not clean: a history with no value yet at a time gives no finding there.

`insufficient_data` (rules `hunting` and `setpoint_never_resets`) lists what could not be judged, with the reason, and
the summary line then reads `no findings; N insufficient_data (not a clean result)`. A `hunting` window is
insufficient when it runs past the end of the period read (`data_share` says how much of it was inside) or has
fewer than `min_reversals + 2` samples; windows are consecutive from the first record, so a swing across a window
boundary is split between two windows, and an output that records only on change and sat still reads as
insufficient, not clean. `setpoint_never_resets` is insufficient when a history has no records in the window.
Neither rule judges whether a reset sequence is right or gives tuning advice.

A numeric `command_feedback_mismatch` pair without `max_difference`, two histories of different kinds, and
`output_at_limit` with neither or both of `at_least` and `at_most` are refused as a tool error (the first two after the
histories were read, since the kind comes from the records). `leak_when_closed` takes the first record as the start
of a closed period when the valve was already closed then, so `settle_minutes` also skips the first minutes of the
period read. Finding the command and feedback pairs automatically, and any actuator stroke test (it would write),
are out of scope, and so are outputs without a fallback (the offline `bognav relays` check covers them).

What the rules cannot see: they read signals, not the plant. A sensor or a valve command that reads wrong
gives the same finding as the fault (a mixed-air sensor that reads wrong looks like a stuck damper); read the finding as a lead. Zone-level reheat against central cooling
across several units is out of scope, and so is any energy or cost figure, enthalpy changeover (it needs humidity histories) and any rule that needs a weather service.

The rules are pure analysis over the history read of `n4_refrigeration_faults`; they are tested on fixture
histories, and none has been compared with a known fault on a station.

### Finishing a job: the commissioning report

`n4_commissioning_report(scope="station:|slot:/", sections=None, limit=20, expect_histories=None,
expect_alarms=None, spyder_spec=None, spyder_hardware=false, link_depth=2,
max_components=5000)` answers "what is still wrong or unfinished
below this part of the station?" in one call. It is read-only and composed of reads the server
already makes: one BQL query per table, one link scan, slot loads and the licence page. The reply
starts with `summary`, one line per section (`ok`, `N finding(s)`, `not checked: <why>`,
`skipped: <why>`), then `requests` (the station reads made), then each section with its `state`
(`ok`, `findings`, `partial`, `not_checked`, `skipped`), its `findings` count and its `checks`.

A check that ran is `{count, items, more}`: `items` are the first `limit` offenders as
`{path, name, fact}` and `more` is how many the limit left out. A check that did not run is
`{not_checked: "<why>"}` (the read failed or the station cannot answer it) or `{skipped: "<why>"}`
(the caller did not ask for it). Every fact is a value the station answered; a failed read is never
a zero: a section none of whose checks ran has no `findings` count, and `partial` means the checks
that ran are clean while others did not run.

| Section | Checks | Read |
|---|---|---|
| `points` | `devices_down_or_disabled` (listed first; their points are counted in their flags, `under_listed_devices`, not listed), `networks_not_ok`, `in_fault`, `down`, `stale`, `disabled`, `overridden`, `in_alarm`, `null_output`, `status_unreadable`; `by_network` counts devices and points per driver network | the network and device selects of `n4_station_health`, and `select slotPath, name, displayName, type, status.bits from control:ControlPoint` |
| `histories` | `points_without_history` (with `expect_histories`: the points it keeps, listed, findings; without it: a count with the note `pass expect_histories to list them`, no list, not a finding), `disabled`, `in_fault`, `never_recorded` | `select slotPath, name, type, enabled, status.bits, historyConfig.id, lastRecord.timestamp from history:HistoryExt` |
| `alarms` | `points_without_alarm` (only with `expect_alarms`), `unknown_alarm_class`, `classes_without_recipient`, `open_alarms`, `unacked_alarms` (`alarms` is the sum over the classes listed) | `select slotPath, name, type, alarmClass from alarm:AlarmSourceExt`; `select slotPath, name, openAlarmCount, unackedAlarmCount from alarm:AlarmClass` and one link scan, both over `Services/AlarmService`; a recipient is a link from the class's `alarm` topic into a `routeAlarm` action, the rule `n4_list_alarm_classes` uses |
| `links` | `unresolved_source` (a source ORD that is neither a handle nor an absolute slot path, or a slot path that does not exist; `source_outside_scan` counts the sources not judged), `inputs_with_several_links` (a priority input `in1`..`in16` that more than one link targets), `dangling_outputs` (the check of `n4_find_dangling_outputs`) | one link scan of the scope, `link_depth` levels deep |
| `naming` | `duplicate_display_names` among sibling points, `escaped_names` (`$20` and the like in the slot name), `palette_default_names` (a point of the control palette with or without the number the station appends, `NumericWritable`, `NumericWritable1`, `BooleanPoint1`; or a point called by the name of its own type plus that number, a `kitControl:Tstat` called `Tstat1`: a palette drop names the first instance after its type, so a lone `Tstat` is not flagged, and neither is a bare `Ramp` beside a `Ramp1` sibling, though it is likely the first drop of the two; the fact says which) | the points table |
| `station` | `services_in_fault`, `licence_expiry` (the warning of the health tool's `license` section), `unsaved_changes`, `last_backup` and `last_user_save` | one slot load of `Services`, the SystemService slots, the licence page and two audit reads (#1233); only when the scope is the whole station |
| `audit_trail` (only when named in `sections`; the whole station only) | `audit_service_absent_or_disabled` (no `history:AuditHistoryService` below `Services`, or `enabled` false), `security_source_disabled` (the `SecurityAuditHistorySource` absent or `enabled` false; not judged while the service is absent), `trail_at_default_capacity` (a source at the type default, 500 records and roll; when its history is full, the `window` it covers, newest record minus oldest, in the fact and in `windows`), `users_password_never_expires`, `users_auto_logoff_off` (`users` counts the users read, `not_read` those whose slots could not be read), `policy_not_default` (information, not a finding: lock-out switched off, a password strength minimum below its type default) | the reads of `n4_audit_trail_health`, `n4_users_audit` and `n4_security_policy`, run once each; the section adds no query |
| `spyder` (only when named in `sections` or with `spyder_spec` or `spyder_hardware`) | the download state of each Honeywell BACnet Spyder: `disabled` (`Enabled=false`: a Spyder left disabled after a download is neither polled nor pinged), `device_status` (`deviceStatus` other than 1), `compile_status` (`compileStatusFlag` other than 0), `error_status` (`sErrorStatus` not empty); `spyders` counts the Spyders read; `io_mismatch` (only with `spyder_spec`) lists each IOComp field that differs from the spec, the spec points with no IOComp and the Spyders not found; `model_mismatch` (only with `spyder_hardware`) lists each Spyder whose configured `controllerModel` differs from the hardware id its `analogValue:0` point reads, and `with_hardware_point` and `hardware_unreadable` count the Spyders it could and could not judge | `select slotPath, name, enabled, deviceStatus, compileStatusFlag, sErrorStatus from honeywellBacnetSpyder:BacnetSpyder`; with `spyder_spec`, `select slotPath, SensorType, InputLow, InputHigh, OutputLow, OutputHigh, Terminal1 from honeywellSpyderTool:IOComponent`; with `spyder_hardware`, `select slotPath, name, controllerModel from honeywellBacnetSpyder:BacnetSpyder` and `select slotPath, proxyExt.objectId, out.value from control:NumericPoint` |

`unsaved_changes` is always `not_checked`, with the reason: the station exposes it to neither a slot
read nor a query, and the report does not guess. `last_backup` and `last_user_save` come from the audit
history, through two reads of the code of `n4_read_audit` (#1233). `last_backup` is the newest `Invoked`
record whose target is the path of the `backup:BackupService` found below `Services`: a backup or a
restore through the BackupService writes it, with the lexicon text of the operation in the slot field,
so the match is by target and never by that text. `last_user_save` is the newest `Invoked` record on the
station root with the slot `save`. Each check answers `last` `{timestamp, user, operation_text}`, or
`last: none_in_window` with `oldest_audit_record` (never "no backup": the audit history keeps 500
records by default and rolls), and always carries the note that only backups and saves made by a
logged-in user on a running station are recorded: auto-save, a backup taken with the station stopped and
a copy pulled through the platform are not, and a record shows that the operation was invoked, not that a
file exists. They are information, not findings, unless the optional `backup_max_age_days` (whole days,
no default) is given: then a last backup older than that, or none in the window, is a finding of
`last_backup` (`last_user_save` is never one). An unreadable audit history, or a station with no
`backup:BackupService` below `Services`, makes the check `not_checked` with the reason. Observed live
on Prueba_4_15 (4.15.6.20): `last_user_save` found a save record, and `last_backup` answered
`none_in_window` and, with `backup_max_age_days` 30, was a finding. No backup record has been seen yet, so
the match by target and the stored slot text of a real backup are still unproven: on 4.14.0.162, take one
backup through the BackupService, read the audit row and compare its target and slot text with this rule. `expect_histories` and
`expect_alarms` say which points should carry the extension: `{"kinds": ["numeric", "writable"],
"name_pattern": "*Temp*"}` (kinds are matched against the point's type name, the glob against its
name or display name; `{}` is every point). Without `expect_histories` the points with no history
extension are only counted (on most stations that is nearly every point); without `expect_alarms` the absence of an alarm
extension is not a finding and the check is skipped.

`audit_trail` (#1198) is the hand-over view of the audit trail and the accounts, from the code of
`n4_audit_trail_health`, `n4_users_audit` and `n4_security_policy` (it adds no query, and the three reads are
not journaled on their own: the report records its own read). It is read-only and runs only when named in
`sections` (it costs the reads of three tools, so it is not in the default set) and only when `scope` is
the whole station: with a smaller scope every check is `skipped` with the reason the `station` section gives.
The station requests it makes are not counted in `requests`. A check that counts findings is `{count, items,
more}` like any other; a read that failed makes its checks `not_checked` with the reason, never clean (the
three reads fail apart: a station that answers the users and not the audit sources still gives the user
checks), and a source, user or slot the station gave no usable value for is named in `not_read` and not
judged. `trail_at_default_capacity` says the trail keeps 500 records and rolls, and, when the history holds
its whole capacity, the span the records cover (`window`): that is how far back an audit can look, not a
verdict. `policy_not_default` lists as information, not as a finding, the values that differ from the type
default: `lockOutEnabled` false, and `minimumLength`, `minimumLowerCase`, `minimumUpperCase` or
`minimumDigits` of an authentication scheme below the type default; it is `note`d and not counted in
`findings`. The section reports configuration and judges no rule or norm. The type, history and slot names it
depends on (`history:AuditHistoryService`, `history:SecurityAuditHistorySource`, `AuditHistory`,
`SecurityHistory`, `authenticator/passwordConfig/expiration`, `autoLogoffSettings`, `lockOutEnabled`, the
`passwordStrength` minimums and `globalPasswordConfiguration`) come from the 4.14.0.162 classes and no
live station has read them: the section lists them in `unverified` and says so in `unverified_note`, and a
station that names one differently shows as absent or at the type default, so the first run on a live
station should be read with the three tools beside it.

`spyder_spec` is the IO each Spyder should have, by the names Workbench shows:
`{"2005": {"RA_T": {"sensor_type": 0, "terminal": 1}, "COMP1_A": {"sensor_type": 8, "input_low": 0,
"input_high": 10, "output_low": 0, "output_high": 30, "terminal": 3}}}` (fields `sensor_type`,
`input_low`, `input_high`, `output_low`, `output_high`, `terminal`, compared with the IOComp's
`SensorType`, `InputLow`, `InputHigh`, `OutputLow`, `OutputHigh` and `Terminal1`; numbers compare as
numbers, `0` is `0.0`, texts ignoring case). Given alone, it adds `spyder` to the default sections;
without it only the download state is checked and the IOComp table is not read. A good Spyder after a
Full Download reads `deviceStatus=1`, `compileStatusFlag=0`, `sErrorStatus` empty and `enabled` true
(`ModifiedFlag` and `nvModifiedFlag` stay set after a good download and are not checked). On a
station without the Honeywell Spyder modules the query answers an error and the checks are
`not_checked`. The BacnetSpyder query was read live on a client B field job; the IOComp type is
`honeywellSpyderTool:IOComponent` (BIOComponent, from the module's declared types) and has not yet
been read by BQL on a live station: if a station refuses it, `io_mismatch` is `not_checked` with the
station's error, never clean. LON Spyders are not read.

`spyder_hardware` (boolean, default false) adds `model_mismatch` to the `spyder` section: the configured
`controllerModel` against the hardware id of the point that proxies `analogValue:0`, which only the controller
publishes (it reads it from the device). A Spyder with no such point is counted, never judged
(`with_hardware_point`), and a point whose value is no whole number is counted in `hardware_unreadable`. A refused
query is `not_checked`. Without the argument the check is absent and its two queries are not sent; given alone it
adds `spyder` to the default sections. Both queries are not yet run on a live station.

Cost is bounded and independent of the station's size: 11 station reads for the whole station (7
GETs and 4 slot loads), 8 for a subtree (the `station` section is skipped), fewer with `sections`.
Each query reads at most `max_components` rows. A truncated table sets `truncated` and
`truncated_note` ("truncated at N components: counts are lower bounds and absences are not
asserted; narrow the scope"), and a check that would assert an absence from it is `not_checked`. A
link scan holding more than `max_components` components is not judged. The link scan loads
`link_depth + 3` levels of slots: on a large station point `scope` at the folder that holds the
logic rather than raising `link_depth`.

Recipe for closing a job:

1. `n4_commissioning_report(scope=<the job's folder or network>, expect_histories={...},
   expect_alarms={...})`; read `summary` first.
2. For each section with findings, fix or justify every item (`n4_read_slots` on its `path` shows
   the detail); raise `limit` or narrow `scope` while `more` is above zero.
3. A `not checked` line is work left for a person, not a pass: read its reason, then check it
   another way (Workbench, `n4_bql_query`, `n4_spy_page`).
4. Run it once more over the whole station for the `station` section, and with `sections=["audit_trail"]` for the audit trail, the users' password aging and auto logoff and the policy (a hand-over with the audit service off, the default 500-record trail or accounts that never expire shows there), then `n4_save_station`.

`commissioning-verify` (`go/cmd/commissioning-verify`) is a different tool with a similar name: the
offline punch-list of a module's sources and a `config.bog` file, run before deployment with an
exit code for a gate. This report reads the running station after deployment. Neither replaces the
other.

### Tags

A direct tag is a dynamic slot with the metadata flag (`m`) whose name is the tag id with its colon
escaped: `hs:point` is the slot `hs$3apoint`. A tag group is not a tag slot: it is a relation slot
(`baja:Relation`, named `r`, `r1`, ...) with `relationId` `n:tagGroup` and `sourceOrd` the group's
definition in a dictionary; the station then implies the group's tags. Implied tags (the
dictionaries' rules, tag groups) are never slots: only the station's session handler computes them.

`n4_read_tags(ord | ords, implied=true, relations="direct", effective=false)` reads up to 50 components, one load
each: `direct` tags (`id`, `namespace`, `name`, `type`, `value`, `slot`, `flags`), `tag_groups`
(`group_ord`, `slot`), the direct `relations` (`id`, `endpoint_ord`, `inbound`, `slot`), and
`implied` (`id`, `type`, `value`; one `impliedTags` session call per component, the call
BajaScript makes). `relations="all"` adds the implied relations (`n:parent`, `n:child`, ...; one
more call each), `"none"` leaves relations out, and `implied=false` makes no session call.
`implied: null` with `implied_unavailable` means the implied tags were not read, never that there
are none.
Precedence (#1312): when a component has a direct tag and a rule also implies the same id, the single-id lookup the queries
use returns the direct one first (`SmartTagSet.java:108-111`, 4.14.0.162; the enumerate path of
`BComponentSpaceSessionHandler.java:699-713` does not drop the hidden one, so `direct` and `implied` both still list it;
the same classes are identical on 4.15.6.20). So a NEQL, a BQL `hasTag` and the Haystack export see the direct tag, and a
reader of the two sets cannot tell which wins. `effective=true` adds, per component, `effective`: each tag id once as
`{id, type, effective: {value, source}}` with `source` `direct` or `implied`, and `shadowed_implied` (the implied value) on a
direct tag that hides an implied one, for example a direct `hs:unit` over the unit the point's `units` facet implies. It is
built from the two sets with no further request; the other fields of the reply are unchanged, and with `implied=false` (or a
client that cannot call the session handler) it holds the direct tags only and `effective_note` says so. Tag groups are not in
it. Read on 4.15.6.20 (lab, 2026-12-13, a writable made under a folder and rolled back): a direct Marker `n:point` over the implied
`n:point` reads `{value: "M", source: "direct"}` with `shadowed_implied` present and `null` (an implied Marker has no value, so the key
being there is what says the direct tag hides one; a tag nothing hides has no key); the other implied ids stay `source: "implied"`.

`n4_list_tag_dictionaries(dictionary?, max_items=200)` lists the dictionaries under
`/Services/TagDictionaryService` (one BQL query: namespace, enabled, frozen, version, status) and
what each defines: tag definitions (`id`, `info`, value `type`, `default`, `validity`; `type` null
for a smart tag), tag groups (`id`, `group_ord`, the `tags` they imply) and relation ids.

Tag coverage: `n4_tag_coverage(base, dictionary?, max_points=2000, exclude_services=true)`
(station-audits S9) answers "how far does the Haystack tagging reach" in one read-only call. It reads
`select slotPath from control:ControlPoint` and `neql:hs:equip` below `base`, the dictionaries under
`/Services/TagDictionaryService`, then each component as `n4_read_tags` does (points with implied tags
and relations). `points_without_tags` lists the control points missing `hs:point` (direct or implied)
or an outbound `hs:equipRef` relation (`{point, missing}`; the ORDs go straight into
`n4_set_tags(ords)`); `equips_without_points` the `hs:equip` components no point names in an
`hs:equipRef` (by handle `h:5` or slot), null with a note when a read was cut; `unknown_tags` the
direct tags no installed dictionary defines (`{tag, count, example, why}`), where a namespace with no
dictionary installed (every `hs:` tag on a station without a Haystack dictionary) is ONE `ns:*` entry,
never a line per tag. `dictionary` checks one dictionary's namespace only. Lists keep 100 items;
`counts` holds the totals.
`dictionary_flavor` (#1314) says which dictionary the station has, so "covered" is not read for more than it is:
`hs_smart` (the `hs` dictionary, with implied `hs:` tags read on a point: it computes tags), `hs_plain` (`hs`, none read on
any point), `hs` (implied tags not read, or no point to read them from), `h4` or `none`; `dictionary_flavors` lists each
checked dictionary (`name`, `namespace`, `type`, `flavor`, `basis`). On a station with the `hs` dictionary every bound point has
an `equipRef` because its device is implied equip, so `counts.equip_ref` splits the points by where it comes from: `direct`
(a relation stored on the point; it wins over an implied one, `SmartTagSet.java:108-111`), `implied_from_tagged_equip` (to an
equip a direct `hs:equip` tags), `implied_from_device` (to an equip nothing tags: nothing was tagged for it, and `equip_ref_note`
says so), `implied_unclassified` (to a component outside the equips read) and `none`. `missing_equip_ref` still counts only the
points with no `equipRef` at all. The flavor is told from what the station returned (the type of the dictionary and the
implied tags), not from a documented list of dictionary types; the `h4` classes were not compared on a station. Bulk tagging (S10) is `n4_set_tags` itself: up to 50 ords, `add` and
`remove` together, one dry run and one token.


Why a relation is missing: `n4_relation_explain(point, relation="equipRef"|"siteRef")` (#1313) answers, for one point, why it
has no implied `hs:equipRef` or `hs:siteRef`, or where the one it has comes from. `n4_tag_coverage` lists the points that miss
the relation; this gives the reason, read-only (no plan, no token, nothing journaled). It makes the reads `n4_read_tags
relations=all` makes for the point (one load, `impliedTags`, `impliedRelations`), one load of the `TagDictionaryService`
(status, `faultCause`, the installed dictionaries) and one load plus one `impliedTags` call per ancestor, nearest first, at
most 16 (a `siteRef` explanation also reads each ancestor's `impliedRelations`). Reply: `status` `present` (`source` `direct`,
`implied_from_device`, `implied_from_tagged_equip` or `implied_unclassified`, `endpoint_ord`, and `endpoint` when the equip is an
ancestor), `absent` (`cause`, `stopped_at` the path of the component the search stopped at, `explanation`, and `checked`, the
tests run in order each with its result) or `not_checked` (the client cannot call the session handler). The causes, in the
order tested:

| `cause` | meaning |
|---|---|
| `service_off_or_fault` | the TagDictionaryService is disabled, in fault (`faultCause` is quoted) or cannot be loaded: nothing is implied |
| `dictionary_has_no_smart_relation` | no `hs` dictionary, so no device is implied equip (an `h4` dictionary has no equip rule, `HS4toN4.json`); for `siteRef` an `h4` dictionary alone does not stop the search, because an `h4` equip or space gives its children a `siteRef` |
| `direct_relation_by_id` | the point holds a direct inbound relation of the id; a direct relation by id ends the implied search (`stopped_at` is its slot) |
| `null_proxy_ext` | `equipRef` only: the point's `proxyExt` is `control:NullProxyExt`, so it is bound to no device. A `proxyExt` the load leaves out is read as the declared default of a control point (`BControlPoint`: `new BNullProxyExt()`) |
| `no_ancestor_with_equip_tag` | no ancestor up to the station root has `hs:equip` (direct or implied); for `siteRef`, `hs:space` counts too |
| `equip_without_site_ref` | `siteRef` only: the nearest equip or space ancestor holds no `siteRef`, direct or implied (`stopped_at` is that ancestor) |
| `undetermined` | never a guess: an ancestor is an equip and the station still implies nothing, or the walk was cut at 16 levels; `explanation` says which |

The tool does not add the missing tag or relation. Live check not done yet: that a 4.14.0.162 station answers
`impliedRelations` for an ancestor as the fake does, and that `hs` implies the relations as the code reading says
(`tags.csv:77`, `BEquipRelation.java:25-37`, `BHaystack4SiteRelation.java:25-68`); the order of the tests is the tool's, not the station's.


Tag service audit: `n4_tag_service_audit(timeout_s=60)` (#1311) reads the `TagDictionaryService` for what makes an implied tag
answer wrongly, read-only (no plan, no token, nothing journaled). Implied tags are computed on every call and stored nowhere
except by two caches. The rule index (`tagRuleIndexEnabled`, on by default) is keyed by tag id and stores which rules can imply
an id, never a result. The implied-tag index (`indexedTags`, a `;` separated list of ids, empty by default) is keyed by component
and stores which definition matched, a hit or a "not present"; a stored answer is returned without evaluating a rule. Only the
actions `invalidateAllTagIndexes` and `invalidateSingleTagIndex`, removing an id from `indexedTags` and a service stop clear it:
a change of the tree, an ancestor, a relation, a direct tag or a rule does not, and the entry of a deleted component stays
(`BTagDictionaryService.java:126-127`, `:479-485`, `:702-752`, `:329-338`, `EntityTagIndex.java:124-178`, 4.14.0.162; the classes are
identical on 4.15.6.20 by `javap`). So an id in `indexedTags` that a rule implies through `HasAncestor`, `HasRelation` or a
direct-tag filter (`BooleanFilter`) goes stale until someone invokes an action, and NEQL and BQL queries answer wrongly with no sign.
The tool never invokes either action (a write) and does not time a query.

Reply: `service` (`ord`, `type`, `status` as the flags, `[]` for ok, `fault_cause`); `tag_rule_index_enabled` and `indexed_tags`
(null with a `_note` when the station does not return the slot and the type contract gives no default: never a guess);
`tag_indexing_disabled` `{present, message}` (the `TagIndexingDisabled` string slot that the property
`niagara.tagdictionary.disableTagIndexing=true` adds; with it the implied-tag index is off, so `indexedTags` has no effect and a
note says so); `index_info` (`status` `ok` and `counts` of the "Tag rule index info" block of the service's spy page, or `not_checked`
with the reason); `dictionaries` `{count, licence_limit, over_limit}` (the `dictionary.limit` attribute of the `tridium:tags`
licence feature; null with `licence_limit_note` when the licence page does not say; a dictionary above the limit is in fault);
`findings` `{id, rule, condition, finding, note}` with `finding` "implied through ancestor or tag condition" and `note` "an index
entry for this id is not cleared when the tree changes"; `not_checked` `{id, rule?, reason}` for an indexed id whose rule has a
condition type the tool does not classify (only `Always`, `Never` and `IsType` count as type-derived, `And` and `Or` are searched), or
that no rule read implies: never listed as clean; `rules_read`; `index_notes` (what each index stores) and `notes`. An id implied only
by type-derived conditions, as `n:point;hs:point` are, gives none of them. Reads: one slot load of the service, one load (depth 5) of
the `tagRules` of each dictionary (one without rules is noted), the service's spy page and the licence manager page. Live check not
done yet on 4.14.0.162: the slot names (`tagRuleIndexEnabled`, `indexedTags`, `TagIndexingDisabled`), the layout of the rule list
(`<dictionary>/tagRules/<rule>/condition` and `tagList`, from the `BTagRule` API) and of the spy block, which this tool assumes.


Unaudited sources: `n4_unaudited_sources(base="station:|slot:/", limit=50)` (#1218) lists the configured things that change the
station with no audit record, read-only (no plan, no token, nothing journaled). A record is written only when a change reaches the
slot map with a non-null Context holding a user (`niagara-help/devguide-clean/security/security.txt:215`), so a link into a property
or an action, a schedule output and the removal of expired special events, a Program, a schedule import and a user sync leave none
(code-read, Niagara 4.14.0.162, `BLink.java:709-772`, `BControlSchedule.java:340-345`, `BProgram.java:75-77`,
`BScheduleImportExt.java:86-88`, `BNiagaraUserDeviceExt.java:418-485`). On a site that uses the audit trail as evidence, "no record"
for these does not mean "no change".

Reply: `groups`, each `{status, count, items, more}` (the first `limit` items with the ORD of each and one `fact`; `count` is the
full count). `user_sync_in` (user extensions with `syncInEnabled` true), `schedule_imports` (`driver:ScheduleImportExt`),
`schedules_cleanup` (`schedule:ControlSchedule` with `cleanupExpiredEvents` true and a special event, one load each up to 200),
`links_into_actions` (one link scan of `base`, `link_depth` 3 levels; the target slot is an action when its type declares it so
in the type registry, a link whose slot no type declares is counted in `unjudged` and never listed), `programs` (`program:Program`),
`bacnet_exports` (the three BACnet writable descriptor types, labelled "audited as the user `BACnet`", one name for every BACnet
client; `partial` with `not_checked_types` when one type is refused). `null_context_inbound` (jsonToolkit inbound, Modbus slave and
MQTT subscriber points) is `not_checked` with "type not confirmed" until their type names are confirmed on a station. A type that
answers no rows is count 0; a read the station refuses is `not_checked` with its reason and `count` null, never 0. The `note`
says the list is places where the station changes without a record, not faults: it makes no statement about any norm, and it
does not make those changes audited. Live check on 4.15.6.20 (lab, 2026-12-13, objects made under a folder and
rolled back): every BQL type name exists; a type the station does not have answers HTTP 404, which this tool reports as `not_checked`,
never as 0. The user extension's slot is `syncInEnabled` (also `syncOutEnabled`); there is no `syncIn`, which a select answers NULL on
every row, so the group could never list anything before. `cleanupExpiredEvents` is a slot of the schedules (default true), the events of
a schedule are the children of `schedule/specialEvents`, and the links into actions of the station (`escalateAlarms`,
`updateProperties`, `handleUserEvent`) are told by the type registry. Not seen: a `ScheduleImportExt`, a Program that ran, a BACnet writable
export; 4.14.0.162 was not read.


Explain a change: `n4_explain_change(point, at, window="1h")` (#1221) names the likely mechanism behind a value change of one point
at one time, read-only (no plan, no token, nothing journaled). It is a lead, not a proof. A record is written only when a change
reaches the slot map with a user (`security.txt:215`), so a link, a schedule, an override that ran out and a driver read leave none:
an empty audit read is not the end of the search, and on a station an override that expired left only the record of its start
(live, 4.14.0.162, 2026-11-30). The tool joins the reads that were made one by one and has no query of its own: one
`n4_read_audit` read of the point (from 7 days before the window to its end, 200 rows), the link scan of the point, the schedule
handles and the writables below its parent as `n4_override_audit` reads them (the active level is the `@ <level>` of the `out` text).

Reply: `verdict` and `support`, the items that back it (a verdict is never given without one). In this order: `override-expiry` (an
audit row of an override whose applied duration, #1219 and as configured now, ends inside the window), `user` (an audit row for the
point inside the window, which is `at` minus `window` to `at` plus `window`), `schedule` (a link into the input that holds the active
level, `in<level>`, whose source is a schedule), `link` (that link from anything else), `driver` (a proxy point, a `proxyExt` that is
not a `NullProxyExt`, with no audit row and no link into it), else `unknown`. A point with an audit row and a link is `user`, and the
link is listed in `links_in` as context. A failed audit read gives `audit_rows` `{status: not_checked, reason}` and `unknown`, never
`link` by elimination. Also `audit_rows` (inside the window), `links_in` (each link with `slot`, `source`, `source_ord`, `schedule`,
`holds_active_level` and `read_now`), `schedule` (the schedule feeding `in16` now), `override` (`level`, `out`, `expires`,
`expiration_at`, read now), `rules`, `caveat` and `notes`. The caveat says the present configuration is read now, not at the time
`at`: a link added since then is listed with that caveat and one removed since is missing. A point that is not a writable below its
parent has no active level, so no link is judged. The BACnet export descriptor of a point is not looked up, and the time of the
change is the caller's (no point history is read). Live check on 4.15.6.20 (lab, 2026-12-13, a writable made under a folder and rolled back): the audit `target`
form of a point is `/Folder/Pt`; a changed slot is a `Changed` row with its old and new value; the `Invoked` row of an override reads
`7,0 : 2 minutes` (the duration is read from that text) and the old value `- {null} (Out = 5,0 {ok} @ def)`; a proxy point (Modbus and BACnet)
has a `proxyExt` slot and gets the verdict `driver`. 4.14.0.162 was not read.


Restart state audit: `n4_restart_state_audit(base="station:|slot:/", limit=50)` (#1222) lists the stock kitControl and control objects
that act differently after a station restart, read-only (no plan, no token, nothing journaled). None of it shows on a running
station. From the Tridium source of Niagara 4.14.0.162, block 1478 §1478.1, not run on a station: a latch's `out` and `clock` are
transient and its edge memory is two private fields (`BBooleanLatch.java:70`, `BLatch.java:91`, `:191-192`); a counter's `out` is
saved but its edge memory restarts at false and `started()` is empty (`BCounter.java:90`, `:294-297`, `:346`, `:409-412`); a one-shot's
output is transient and its edge memory a field (`BOneShot.java:169`, `:266-285`, `:354`); a lead-lag's outputs and feedback inputs are
transient (`BLeadLagRuntime.java:388`, `:618`, `:912-916`) and a sequence zeroes its outputs at start (`BSequence.java:732-746`); a
`BooleanWritable` applies `minInactiveTime` at start only when `setMinInactiveTimeOnStart` is true, which defaults to false
(`BBooleanWritable.java:837`, `:1016-1036`; `control-BooleanWritable.txt:25`). That an edge object fires again with its input true, and that a
latch outputs its default after a restart, are inferred, not run (gap B1478-G1).

Reply: `summary` ("N object(s) to review before a restart": nothing is called a fault), `classes` (`latch`, `counter`, `one_shot`,
`lead_lag`, `sequence`, `boolean_writable`, each `{status, count, types, restart}` with `restart` the restart class, and `unjudged`
for a value the tool cannot read), `findings` `{count, items, more}` with each item `{check, path, type, fact}` and the fact one
sentence on what the restart does with the block section: (a) a one-shot, a counter or a latch clock whose input is true now and whose
`out` links to an action, a writable input or another counter; (b) a latch whose `out` feeds an alarm extension or a command; (c) a
BooleanWritable with `minInactiveTime` above 0 and `setMinInactiveTimeOnStart` false; (d) a lead-lag with an output (`outA` to `outJ` on 4.15.6.20; `out<N>`
where a layout has numbers) in use and no link into its feedback input (the one `feedback` slot; `feedback<N>` for `out<N>`). One BQL per type (the latch has two, `kitControl:BooleanLatch` and `kitControl:Latch`, merged by path) and
one link scan of `base`, 3 levels deep; a link whose source the scan did not load is counted in `link_scan.unresolved_source` and
not followed. A type that answers no rows is count 0; a read the station refuses is `not_checked` with its reason and a count of
null, named in `not_checked` (the other classes are still answered); a failed link scan leaves checks a, b and d unmade. Not in
scope: restarting anything, seeding a state, objects made by a module, totalizers (`n4_totalizer_audit`) and field outputs. Live
check on 4.15.6.20 (lab, 2026-12-13, objects made under a folder and rolled back): the types exist (`kitControl:Sequence` is the
abstract parent of `SequenceBinary`, which a BQL on it returns; `kitControl:Latch` and the others have no instance here) and `countUp`,
`countDown`, `clock`, `minInactiveTime` and `setMinInactiveTimeOnStart` answer. `in` is a word of BQL: `select slotPath, in from
kitControl:OneShot` is answered HTTP 400, so the select sends it quoted (`"in"`) and the one-shot class is read. A lead-lag has the
outputs `outA` to `outJ` and one `feedback` input, not `out<N>` and `feedback<N>`. Not done: 4.14.0.162, and an edge object whose
input is true.


Totalizer audit: `n4_totalizer_audit(base="station:|slot:/", limit=100)` (#1223) lists every totalizer with its totals and reset time
and says whether a history that logs one of its totals has a Min or Max rollover specified, read-only (no plan, no token, nothing
journaled; nothing is reset or written). From the Tridium source of Niagara 4.14.0.162, block 1478 §1478.4: a numeric totalizer's
`total` is saved and integrates its input on a 10 s timer, stale is not among its invalid flags, and changing its interval resets the
total (`BNumericTotalizerExt.java:177`, `:205`, `:362`, `:410-412`, `:425-430`); the discrete totals are saved and the run-time slot is
written at most every `eaTimeUpdateInterval` (`BDiscreteTotalizerExt.java:278`, `:332`, `:807-812`); the delta of a history uses the
rollover formula only when a maximum is specified and the value fell (`DeltaCursor.java:105-114`). That a reset, or a fall back to an
older saved total, then reads as a large positive delta is inferred, not run (gap B1478-G4), and so is the loss of the time since the last
save on a power cut unless the DataRecoveryService keeps it (gap B1478-G2).

Reply: `totalizers` `{numeric, discrete}`, each `{status, count, type, items, more}`; a numeric item holds `ord`, `total`, `last_reset`
(null with the slot present is a total never reset), `interval`, `invalid_flags` and `notes`, a discrete one `ea_time_update_interval`,
`state_count_reset`, `active_time_reset` (a discrete totalizer has two reset times) and `totals`. A slot the station does not answer is null with a note, never a guess. `histories` lists the history
extensions of the points a totalizer is linked into (one link scan of `base`, 3 levels deep, one load per fed point), each with
`rollover` (true when its `valueFacets` hold a `min` or a `max` key). `findings` `{count, items, more}`, each `{finding, severity, ord, fact}`:
`rollover_set_on_totalizer_history` (a reset or a restore will read as a spike: check it, a field meter that really wraps may need the
rollover), `stale_is_integrated` (a numeric totalizer whose invalid flags do not include stale) and `never_reset` (information only).
Two BQL (one per type) and the loads of the first `limit` totalizers of each type; a type that answers no rows is count 0, a read the
station refuses is `not_checked` with its reason and a count of null, named in `not_checked`. The loss window of an unsaved total is not read
here. Live check on 4.15.6.20 (lab, 2026-12-13, totalizers made under a folder and rolled back): the BQL type names exist, and the
slots are `total`, `timeOfTotalReset`, `totalizationInterval` and `invalidValueFlags` (numeric; `{disabled,fault,down}` by
default, so `stale_is_integrated` fires for a totalizer nobody changed) and `changeOfStateCount`, `elapsedActiveTime`,
`eaTimeUpdateInterval`, `timeOfStateCountReset` and `timeOfActiveTimeReset` (discrete). The research block's guesses
`timeOfLastReset`, `lastReset`, `interval` and `invalidFlags` do not exist. The station sends only the slots that were set, so
a slot at its default is read from the type contract. Not seen: a history extension that keeps its rollover in `valueFacets`
with `min` and `max` keys, and a total that was reset; 4.14.0.162 was not read.


History import audit: `n4_history_import_audit(base="station:|slot:/", max_age?, limit=100)` (#1225) lists the NiagaraNetwork history
imports with the age of their last success, read-only (no plan, no token, nothing journaled; `execute` on an import is a write this
tool does not make). A trigger that fires while the remote station is down is dropped, not retried (`BAbstractDescriptor.java:229-233`);
the 15-minute retry covers only descriptors already in fault (`BDescriptorDeviceExt.java:28`, `:49-58`). So the descriptor shows no
fault, the next run is the next trigger, often a day later, and the Supervisor copy of a history can be a day old while everything
reads healthy (inferred, block 1479 self-verify row 38; the import path is unchanged on 4.15.6.20 by bytecode). When an import does
run it resumes at the last local timestamp plus 1 ms, so data is delayed, not lost (`BNiagaraHistoryImport.java:104-113`).

Reply: `imports` `{status, count, items, more}`, each item `{ord, enabled, status, state, trigger, last_attempt, last_success,
last_failure, fault_cause, age_of_last_success, station, station_down, flags}` (`trigger` is the `executionTime` as the station prints
it; the age is read against the station's own clock, never this machine's, and is null when either is not known). `flags`:
`never_succeeded` (no success held), `failed_last` (`lastFailure` later than `lastSuccess`), `station_down` (the owning NiagaraStation
is down now; null with a note when the stations could not be read) and `overdue`, which is judged only when `max_age` is passed (for
example `26h` for a daily import), only for an enabled import, and has no default: the tool does not parse every trigger form. The
imports with a flag come first, so the cap keeps them; `flag_counts`, `now` and `notes` follow. One BQL for the imports
(`niagaraDriver:NiagaraHistoryImport`) and one for the `NiagaraStation` rows; a failed import query is `not_checked` with its reason and
a count of null, never an empty list. Other drivers' history imports, history export and schedule import are not covered. Live check
not done yet: not run on a station with history imports on 4.14.0.162, so the type name and the columns (`enabled`, `status`, `state`,
`lastAttempt`, `lastSuccess`, `lastFailure`, `faultCause`, `executionTime`, taken from `BAbstractDescriptor`) and the printed form of
`executionTime` are unconfirmed.


Restart readiness: `n4_restart_readiness(scope="station:|slot:/", limit=50)` (#1227) says what each writable proxy point would send to
the field after a station restart, read-only (no plan, no token, nothing journaled). It depends on settings that sit in different
places, and nobody reads them off a station without opening each point. Code-read on Niagara 4.14.0.162 (block 1481 §1481.1 to
§1481.4, §1481.8; nothing run on a station or a device): Write On Start, On Up and On Enabled default true in the base policy
(`BTuningPolicy.java:177`, `:206`, `:235`) and each schedules a write 5 s later, with nothing written before steady state
(`Tuning.java:201-217`, `:725`, `:583-586`); the device's health is saved and decides whether the start write or the up write applies
(`BDevice.java:202`, `:380`; `BPingHealth.java:96`); a null output sends nothing on Modbus (`BBasicProxyExt.java:98-103`), releases slot 16
on a prioritized BACnet object, and on NRIO the write is skipped at run time and the output image starts at 0 and is forced out at steady
state plus 30 s (`BNrio16WriteProxyExt.java:216-221`, `BNrio16Module.java:906-907`, `:915`, `BNrioNetwork.java:1497-1511`); NRIO outputs
go OFF and 0 V 8 s after the controller is lost unless Enable Comm Loss Defaults is set (`NdioBoardIOproperties.txt:20`). The start write
leaving 5 to 25 s after steady state and an unwritten NRIO output going out as OFF or 0 V are inferred, not run (gaps B1481-G1, G2, G4).

Reply: `points` `{status, count, items, more}`, each item `{ord, driver, network, device, policy, write_on_start, write_on_up,
write_on_enabled, max_write_time, device_down, fallback_null, in1, in8, override_expiration, verdict, text, note}` over the writable
proxy points. `verdict` is one of `start-write`, `up-write-after-ping` (the device was saved down), `no-write-until-change` (the
applicable write flag is false, and every NiagaraNetwork point), `nothing-null` (the applicable write happens and the saved `in1`, `in8` and
the Fallback are null: Modbus sends nothing, BACnet releases slot 16) and `nrio-zero-image`; every `text` ends "from configuration
and code reading, not measured". A point of another driver (LON, OPC, nCloud) has no verdict and the note "driver not covered"; a
point whose policy, device or networks were not read has no verdict and says why. A null output is a null Fallback with null `in1` and
`in8`: a link or a schedule can still give an input a value after the start, so `nothing-null` and `nrio-zero-image` are leads. `totals`
(`points`, `by_verdict`, `by_network`) and `safe_state`, each `{count, items, more}`: `null_fallback`, `nrio_comm_loss_defaults_off` and
`nrio_write_on_start_false`. One BQL per table: the networks, the devices (`health.down`), the tuning policies (the select
`n4_station_health` `tuning=true` reads, shared as it is), the proxy points, and the NRIO modules only when an NRIO network or point exists
(otherwise that list is count 0 with a note); a table the station refuses is named in `not_checked` with its reason in `notes`, never a
verdict. Not in scope: changing a policy or a Fallback, and the BooleanWritable minimum off time at start (`n4_restart_state_audit`
check c). Live check on 4.15.6.20 (lab, 2026-12-13): the queries and the slot names `proxyExt.tuningPolicyName`, `fallback`, `in1`, `in8`,
`overrideExpiration` and `health.down` answer; a null `StatusNumeric` or `StatusBoolean` prints ` - {null}` and a set Fallback `On {ok}`;
the abstract `control:ControlPoint` select answers the writable-only columns `NULL` for a point that is not writable (30 proxy points,
3 of them writable). Not seen: `enableCommLossDefaults` and the type `nrio:NrioModule` (the lab has no NRIO module, and the station
answers a select of it HTTP 404); 4.14.0.162 was not read.

Recipe, find components by tag: `n4_neql_query(neql, base_ord="station:|slot:/", bql?, max_rows=200)`
is one GET of `<base_ord>|neql:<neql>|view:file:ITableToCsv`. It matches the components below
`base_ord` (never `base_ord` itself), implied tags included, and returns their station ORDs:

```text
n4_neql_query(neql='tst:label = "hello"', base_ord="station:|slot:/ImplTAG")
  -> ords ["station:|slot:/ImplTAG/Pt1"]
n4_neql_query(neql="n:point", base_ord="station:|slot:/ImplTAG", bql="select slotPath, out.value")
  -> columns ["Slot Path", "Value"], rows [{"Slot Path": "slot:/ImplTAG/Pt1", "Value": "0,00"}]
```

`bql` is a select of columns only (no `from`): the station runs it on the matches. `|` is refused;
a query the station cannot parse comes back as HTTP 400, reported with the query.

What a NEQL select costs (#1315): `n4_neql_cost_probe(neql, base_ord, repeat=3)` times one select on a bounded subtree. A
select is a linear scan of components (`BNeqlComponentQueryHandler.java:38-50`) and each tag test builds new tag-set
objects and re-reads the service status (`GetTagExpression.java:63-71`); a miss runs the direct-tag-group search, which
walks every property and every inbound relation (`ComponentRelations.java:121-168`), while a repeat miss with the
implied-tag index on is one hash lookup (`EntityTagIndex.java:89`). The cost therefore depends on the dictionaries, the
index settings and the relations that point at a component, and nobody has a figure for the station in front of them;
an `or` of 14 ids or an `h4` subtype rule with up to 30 subtypes multiplies the misses (an inference). The tool runs one
`select count(*) from baja:Component` below `base_ord`, then the same select as `n4_neql_query` (the query is checked the
same way: `|` is refused, so it cannot chain a select or a write) `repeat` times, and reads the plain-valued slots of
`Services/TagDictionaryService`. Reply: `components`, `elapsed_ms` (each run), `mean_ms`, `ms_per_1000` (the mean per 1000
components of the subtree), `matches` (rows of the last answer, `matches_capped` when cut at 2000 rows or the byte cap)
and `index_settings` (`null` with `index_settings_note` when unread). **Caps:** a subtree above 10000 components is
refused with the number found (`<base> holds N components, above the cap of 10000`) and nothing is run, and `repeat` is 1
to 5; a cap refuses, it never cuts silently. **Every reply says the timing is taken on the tool's side and includes the
BOX round trip** (`timing_note`), so it is an upper bound of the query's own cost, and `load_note` warns that each run
scans the whole subtree on the station's own threads: **a run on a controller can load the engine**, so start with a small
subtree and `repeat=1`. To choose `Indexed Tags` with a figure, run the same query before and after the change and compare
the two `ms_per_1000`. Read-only: no plan, no token, nothing journaled. Not run on a station: the names of the index
setting slots (the tool lists what the service returns, it does not name them) and the figures; the live check (the same
query before and after a change to `Indexed Tags` on the lab station, with its two figures) is pending, the lab station
being down. Out of scope: changing the index settings.

`n4_set_tags(ords, add=[{id, value?, type?}], remove=[id], allow_ad_hoc=false)` writes direct tags
on 1 to 50 components (at most 200 ops) under the usual dry run, token, write scope and rollback:

- A tag an installed dictionary defines takes the definition's value type (another `type` is
  refused) and, without `value`, its default; a Marker takes no value.
- An undefined tag needs `allow_ad_hoc: true` and a namespace no dictionary installs: `n:foo` is
  refused even then (Tagging guide, Adding ad hoc tags).
- A new tag is an `a` op with flag `m` (inverse `v`); a tag holding another value of the same type
  is set (inverse: the old value); a type change is refused (remove, then add); an equal value is
  skipped with a note. A removed tag's inverse re-adds it with its type, value and flags.
- The read-back reloads each target; a value the station normalized is listed under `coerced`.
- Refused at plan, before any write: a tag, group or relation named twice in one list, or both
  added and removed; a group or relation already on the target; a value type other than
  `baja:Marker`, `Boolean`, `Double`, `Float`, `Integer`, `Long`, `String`, `DynamicEnum`
  (`ordinal` or `ordinal@range`), `Format` and `RelTime`, or a value that type does not take.
  The dictionaries on the lab (Niagara, Haystack 4) define tags only of Marker, String,
  DynamicEnum, Double and Integer, so no defined tag is refused by this list.
- A removed relation's inverse re-adds the fields it stored (its endpoint ORD as written).
- In the destructive class: a client such as `n4call` executes it only with `--execute`,
  `--allow-destructive` and the line's own `"execute": true`.
- `add_groups` / `remove_groups: [id]` apply or remove a tag group a dictionary defines: an `r?`
  relation (`n:tagGroup` to `slot:/Services/TagDictionaryService/<dict>/tagGroupDefinitions/<g>`,
  flag `r`); the read-back lists the implied tags and any group tag missing from them.
- `add_relations` / `remove_relations: [{id, endpoint_ord}]` add or remove an outbound relation
  (`sourceOrd` the endpoint's `h:` ORD). The inverse of an added relation removes the slot the
  station named (`r`, `r1`, ...).

Live smoke (lab station, a disposable folder and test dictionaries): `n4_list_tag_dictionaries`;
`n4_set_tags` add a defined tag, a group and a relation; `n4_read_tags` shows them and the implied
group tags; `n4_neql_query` finds the component by a group tag; `n4_rollback` the batch and read
again (nothing left); an undefined tag in an installed namespace is refused.

## Writing safely

Write tools exist only with `--allow-writes` (otherwise `tools/list` omits them
and calling one returns JSON-RPC -32601): `n4_create_component`, `n4_add_history`, `n4_add_alarm`,
`n4_copy_component`, `n4_apply`, `n4_replicate_points`, `n4_deploy_template`, `n4_set_slot`, `n4_set_flags`, `n4_rename_component`, `n4_reorder_slots`, `n4_discover_devices`, `n4_discover_points`, `n4_global_discover_run`, `n4_make_station_template`, `n4_register_bacnet_spyder`, `n4_create_link`, `n4_alarm_note`, `n4_alarm_ext_enable`, `n4_create_role`, `n4_create_user`, plus the destructive class
(`destructiveHint: true`) `n4_remove_component`, `n4_set_tags` (it removes tags and relations), `n4_rollback`,
`n4_save_station`, `n4_ack_alarm`, `n4_alarm_force_clear`, `n4_spyder_program` (it downloads a program into a controller and restarts it), `n4_set_schedule` (it replaces each day given and the
whole events list, one set each; an event it is not told to add or remove is kept; `n4_rollback` restores it) and
`n4_invoke_action` (`active`, `inactive`, `auto`, `override` and the `emergency*` actions have no inverse). Example:

```
go/bin/mcp-n4 --allow-writes --write-scope 'station:|slot:/Sandbox'
```

`n4_add_history` also sets the history capacity (`capacity`, in records or `"unlimited"`) in the same one-token batch,
so a dashboard's 7 d / 30 d views are covered; the extension default of 500 records is about 41 h at 5 min. A token
belongs to the station session it was issued in: after a lost session or a new `n4_connect` its execution is refused
and the refusal says to call the same tool with the same arguments and `dry_run=true` to get a new plan and token.
The server never re-plans or sends anything by itself.

Every write call goes through these layers:

1. **Identity.** Refused unless the session's real `stationName` matched
   `expected_station` (default: the configured station NAME).
2. **Version tier.** `n4_connect` detects the version (oBIX `productVersion`) and its
   tier (METHODOLOGY section 5). On tier B or C an execution is refused unless the
   operator opted the station in with `--allow-tier-b` / `--allow-tier-c`; a dry run
   still works and carries `tier_gate` saying the execution would be refused. An
   undetected version is tier C. Tier A (4.13, 4.14) is unaffected.
3. **Budget.** At most `--max-writes` executed writes per server process (a reconnect does
   not reset it). The save and every rollback are outside the budget; the refusal says so.
4. **Scope.** Every target ORD must sit under a `--write-scope` prefix, matched on
   slot boundaries (`/A` does not cover `/AB`). With no prefix, every write is refused.
   Only plain slot ORDs pass: a `|` after `station:|slot:` (`|h:…`, `|slot:../…`) is
   refused, because a chained ORD resolves past the path the prefix was matched on.
   Two tools scope differently. `n4_create_component` may create the scope root itself
   under its parent (scope `…/Sandbox`, `parent_ord` its parent, `name` `Sandbox`), so a
   scope can name a folder that does not exist yet; it is refused when that root already
   exists, since the station would rename the new one outside the scope. The same scope
   can roll that create back (`n4_rollback` checks the created path, as the create did;
   only for an `n4_create_component` batch, never a copy, replicate or deploy named like the root)
   while nothing was written inside the root later; it cannot remove the root with
   `n4_remove_component`, which checks `parent_ord`, so a scope never deletes itself and
   its contents in one call: remove it later under a wider scope or by hand.
   `n4_create_link` is scoped on `target_ord` only: the link is stored on the target and
   the source is only read, so the source may sit outside the scope but must still be a
   plain slot ORD. A refusal names the end (`target_ord:` or `source_ord:`). A rollback
   that re-creates a removed component's links still checks both ends of each link.
   `n4_create_role` is the one tool that needs its scope named exactly: it runs only when a
   `--write-scope` entry is `station:|slot:/Services/RoleService` itself. A broader entry such as
   `station:|slot:/` or `station:|slot:/Services` does not qualify (creating a role changes who may do
   what), and the refusal says so. `n4_create_user` needs the same for
   `station:|slot:/Services/UserService` (creating an account changes who may log in).
   A launcher that passes only `--write-scope 'station:|slot:/'` therefore adds the two entries beside it
   (`--write-scope` repeats). The 4.15 hierarchy service adds a `hierarchy_RoleHierarchies` child to every
   new role; `n4_rollback` of an `n4_create_role` batch removes it with the role.
5. **Dry run.** `dry_run` defaults to true: the reply is the exact BOX ops and their
   inverse, a `plan_hash` and a `confirmation_token`; nothing is sent to the station.
   The token is bound to the whole plan, its notes and warnings included: a create
   whose name is taken carries a first note that the station will assign another name,
   so a name taken after the dry run, or a re-used create token, is refused at execute
   as a plan mismatch rather than renamed silently.
   Before a token is issued the dry run refuses what it can check by reading:
   `n4_create_component` an unknown `type` or `proxy_ext` (one the station's type
   registry does not describe, named in the error instead of the station's generic
   "Unable to process request") and a device (a `driver:Device` subtype, as the type
   registry describes it) whose module the licence does not exclude when the counted
   devices already reach the `globalCapacity` `device.limit` (a device over the limit
   is added but sits in fault at start; when the licence or the count cannot be read
   the create is not refused and the plan says so in a note); `n4_copy_component` and
   `n4_replicate_points` the same for the copies' devices and proxy points (`driver:ProxyExt`
   subtypes) against `device.limit` and `point.limit`: a refusal names the plan, the count
   and the limit, and an unreadable licence leaves the plan as it was; `n4_create_link` a source or target slot that
   neither the component nor its type contract has (checked only when the station
   describes the type), and a link identical to one the target already has (same
   source handle, source slot and target slot); `n4_create_role` a name that is not a plain
   slot name, the name `admin` in any case, a name the role service already holds, a permissions
   text that does not fit the grammar and `super` from a session user who is not a superuser, and
   `n4_create_user` an `http://` station, a name or role or scheme or password source that does not pass, and a
   password that fails the scheme's strength rule (see the tool's entry). Whether the parent accepts a child
   type cannot be checked offline; the station's refusal of it is journaled as
   `refused` (layer 7).
6. **Token.** To execute, repeat the same call with `dry_run=false` and the token.
   It is single use, expires after `--token-ttl`, and is an HMAC under a per-process
   random key bound to the tool, the arguments, the plan and the expiry. If the
   station changed since the dry run the plan hash differs and the token is refused.
   The plan names the station (`station: {name, base_url, session_id}`, a fresh id per
   `n4_connect`), so a token never executes after a reconnect or on another station.
7. **Write-ahead journal.** Before any op is sent, an `intent` record
   `{batch_id, ts, tool, ops, inverse_plan, station_name, phase, targets}` (a rollback adds
   `rollback_of` and, when present, `relinks` and `components`; a removal of flagged slots adds `slot_flags`) is appended to
   `<state-dir>/journal.jsonl`; if that fails nothing is sent (the token stays
   spent) and the batch is recorded as `not-sent`; when the journal cannot take that record either, the reply
   says that it may show `in-doubt` (#1787). After the reply a `result` record `{batch_id, phase, accepted, inverse,
   verdict}` follows, holding the real inverse (for example the server-assigned
   name) and, for the entries that remove or rename by name, the `identities` of what that name holds. An intent without a result, or a result flagged `in_doubt` (the station
   reply was ambiguous or malformed), is an `in-doubt` batch: the station may or
   may not have applied it, so inspect it before retrying. Any failure after the
   intent is written is reported with its `batch_id` (reply and audit line, outcome
   `error`). When op k of a multi-op batch fails, the error names the ops already
   sent, their replies and their inverse, and an in-doubt `result` record
   (`sent`, `failed_op`, partial `accepted` and `inverse`) is journaled. That inverse
   holds the sent ops only, never an op that was not sent. Op k itself is in doubt:
   the error lists its inverse apart (apply it only if a read-back shows that op was
   applied), or says that none is listed (an inverse built from the station's reply,
   which never came; an action such as compile); a rollback
   that stops after re-creating components lists the components that now exist.
   One exception: when the station answers the first op with its own error reply
   (`Illegal parent`, `Slot ... already exists`, `Could not find Source Slot`,
   `Duplicate link already exists`) and a read-back of the targets shows nothing
   applied (no new child under the parent for `n4_create_component`, no new link on
   the target for `n4_create_link`), the batch is `refused`: a `result` record
   `{verdict: "refused", refused: true, station_error, inverse: []}` is journaled,
   the reply says the station refused it and nothing changed, and the audit outcome
   is `refused`. A transport failure, a timeout, a read-back that fails or shows a
   change, and every other tool stay `in-doubt`. The station's text is decoded from
   HTML entities (`&quot;`, `&lt;`, `&amp;`) in every error a tool reports.
   A read the client sends (the `loadSlots` request of a dry run's or a read's load, and the GET of a
   BQL or ORD read) that times out is asked again once after 0.5 s: a read changes nothing on the
   station. A write (`syncTo`, `invokeAction`, `save`) is never sent twice by the client, and a
   failure that is not a timeout (an HTTP status, a refused connection, a login) is final
   (retro 2026-11-10 row 6).
   Journal states, as `n4_list_batches` shows them: `completed`, `in-doubt`,
   `refused`, `not-sent`.
8. **Audit.** Every write call, dry, executed or refused, appends a line to
   `<state-dir>/audit.jsonl`; arguments whose key contains `pass`, `secret`, `token`
   or `credential` are replaced by `***`, and so are `value`, `arg`, `settings` and `configs` of a call refused
   before its plan was made (see *Slots that hold a secret*).
   *Who the audit names.* Every write goes in as the one station user the server logs in
   with (over `HTTPBasicScheme`), so the station's AuditHistory (`n4_read_audit`, field
   `user`) names that account for every write made through mcp-n4, not the person at the
   keyboard. For a write session that must be traceable to a person, give each operator a
   station user and connect with it (`n4_connect`). The server's own records name no
   person either: an `n4_list_batches` row holds `batch_id`, `tool`, `station_name`, `ts`,
   `result_ts`, `state`, `verdict`, `rollback_of` and `rolled_back_by`, plus
   `sent`, `inverse` and `inverse_plan` for a batch stopped halfway (`journal/batches.go`); the journal intent adds `ops`, `inverse_plan`, `targets` and the
   rollback keys (`plan/engine.go:153-155`); an `audit.jsonl` line holds `ts`, `tool`,
   `batch_id`, `dry_run`, `outcome`, `reason` and `args_redacted` (`plan/record.go:15-16`).
   None of them carries the operator, the station user or a client name (read from the
   code of this repository; no station was read).
9. **Read-back.** After executing, the node is reloaded and the reply carries
   `{requested, accepted, observed, verdict}`: `verified`, `partial` (a rollback that
   did not bring back every piece of configuration, listed in the reply), `mismatch`
   (reported, not raised), `failed` (including any read-back error, reported as `readback_error`
   next to the `batch_id`), or `unverified` for a state-changing action
   (`active`, `inactive`, `auto`, `override`, `emergency*`) whose point's `out` or `activeLevel`
   cannot be read, and for an
   ambiguous `checkLinks` reply (`in_doubt: true`; the new link is searched by its
   source and target slots).

**A write is live, not saved (#1337).** Every BOX write changes the running component only; none of them
calls a station save. The station writes `config.bog` at the next save (`n4_save_station`, or a user's
save), or when its auto-save finds that more than its period has passed since its last save attempt: the
loop wakes every 60 s, auto-save is on by default and the period is one hour by default (minimum one
minute), both slots of the SystemService (`BSystemPlatformService`, 4.14.0.162). A change can therefore
stay in memory for more than an hour, and a kill or a restore from a backup in that window loses it.
The executed reply of these tools therefore carries the fields below: `n4_create_component`, `n4_create_role`, `n4_create_user`, `n4_add_history`, `n4_add_alarm`, `n4_copy_component`, `n4_apply`, `n4_replicate_points`, `n4_deploy_template`, `n4_set_slot`, `n4_set_flags`, `n4_invoke_action`, `n4_create_link`, `n4_rename_component`, `n4_reorder_slots`, `n4_register_bacnet_spyder`, `n4_spyder_program`, `n4_remove_component`, `n4_rollback`, `n4_set_schedule`, `n4_alarm_ext_enable`, `n4_remove_history`, `n4_set_tags`.
The other write tools do not: `n4_save_station` reports its own `persisted`, `n4_make_station_template` writes a
file, and `n4_ack_alarm`, `n4_alarm_note`, `n4_alarm_force_clear`, `n4_discover_devices`, `n4_discover_points` and
`n4_global_discover_run` change no component slot.

- `persisted: false`: the tool wrote nothing to disk.
- `persist_note`: "live now; on disk after the next station save or the auto-save in N minutes", with
  the period as the auto-save compares it; or "...; the auto-save period could not be read (why)" when it
  could not be read, or "...: auto-save is off (isStationAutoSaveEnabled is false)".
- `auto_save_minutes`: N, or `null` when the period is not known or auto-save is off.

The period is read once per executed call, with one load of `/Services/PlatformServices/SystemService`
after the write; a slot the load leaves out is at its declared default, which the station's type registry
gives (one more read the first time in a session). No station request is made for it by a dry run (its
reply has none of the three fields), and nothing is kept across calls: the reply does not tell whether a
later save covered the write. A failure to read the period never fails the write. Run `n4_save_station`
before you hand the station over or power-cycle it.

The state directory is created with mode 0700 and the files with 0600, but only
when the server creates them. An existing `--state-dir` that is owned by another
user or is group/world-writable makes write mode refuse to start (exit 2); the
server never chmods a directory it did not create.

**Slots that hold a secret.** A slot holds a secret when its type says so. A known type that is not a string decides
alone. For a string, or a slot whose type is not known, the name decides too: some Tridium drivers keep a password in
a plain string (`devicePassword`, the SNMP communities). Niagara escapes are undone (`$20`, `$3a`), the name is split
into words at capitals, digits and separators, and it says secret when it has:

- `password`, `passwd`, `passphrase`, `passcode`, `pwd`, `apikey`, `privatekey`, `privkey` or `contrasena` anywhere,
  words joined (`SmtpPassWord`, `api key`), or `community` followed by `string`, `read` or `write`;
- `secret` or `community` at its end (`SNMPcommunity`), or `secret`, `psk` or `clave` as a word;
- `token` or `pass` as the last word (not `byPass`, `lowPass`, `highPass`, `bandPass`, `allPass`, `firstPass`);
  `tokens` in a known string only, because it is also a counter. `credential` counts in a type only.

A flag, a rule or a setting about a secret is not one: a last word `set`, a first word like `require`, `use` or `max`,
a word `per`, or a name that goes on after the secret with `length`, `age`, `timeout`, `strength`, `config` and the like
(the lists are in `go/internal/mcpn4/box/secret_name.go`). The `value` of a status string is judged by the string's
name. **The type is a guarantee; the name is a guess**: a password kept in a plain string with another name, in a
facets value (`password=s:...`) or in a point whose own name is `devicePassword` is shown. The value of a secret slot is replaced by `***` as soon as it is loaded, and the load marks it: a text that is
just `***` on another slot is an ordinary value. The display string of a struct that holds a secret is replaced too.

- No write tool writes such a slot or a masked value: each plan is checked before its confirmation token, its journal
  intent and its first request (`go/internal/mcpn4/plan/guard.go`). Set the value in Workbench. `n4_create_user` keeps
  its own password path.
- A `templateConfig` slot that the station copies to a secret slot is a secret too: `n4_set_slot` and `n4_apply`
  refuse it, `n4_copy_component`, `n4_replicate_points` and `n4_deploy_template` leave it out. Every `ConfigBinding` of
  the slot counts, and a target that is itself a bound config slot is followed on. **A binding whose end cannot be
  judged counts as secret**: the target is not found (for example outside what was loaded, or a slot ORD left behind by
  a rename), or the type of its slot (of the last field, for a struct) is neither loaded nor declared. A binding to
  `#Name` or `#DisplayName` makes no secret.
- `n4_rename_component` refuses to give a string known as a secret by its name a name that does not say so.
- `n4_copy_component`, `n4_replicate_points`, `n4_apply` and `n4_deploy_template` leave a secret slot out. The plan
  names it, and the executed reply lists `secrets_not_written` with the verdict `partial`. A deploy refuses a secret
  value that the caller gives.
- `n4_remove_component` and `n4_set_tags` (removing a tag) remove the secret but do not record it. The executed reply
  lists `secrets_not_restored`; the removal itself is complete. A rollback does not bring it back: it lists
  `secrets_not_restored` and its verdict is `partial`. A batch that only removed secrets has nothing to roll back.
  What was deeper than the recorded depth is not named one by one; its rollback is `partial` too. A `templateConfig`
  slot bound to a secret, removed alone or with its component, is left out the same way (#1820).
- `n4_bql_query`, `n4_poll` and `n4_neql_query` refuse a query that names a secret slot, in the select list, `where` or
  `order by`. A single-quoted string, a double-quoted one after a comparison or `like`, the queried type and the ORD before
  the query are not read (a `base` that is itself a secret slot is not refused). For `select *` a column is
  masked when its header names a secret, and by nothing else: **a localized station's header can escape it**.
- A station's HTTP refusal text is passed on. If it repeats a value that the rule above does not know as a secret, the
  reply shows it.
- Not covered: `n4_read_file`, the history and audit exports, `n4_spy_page`, `n4_read_audit` and `n4_explain_change`
  return what the station answers.

**State files written by an earlier version may hold such values** (`n4_set_slot` and `n4_remove_component` recorded
them). Nothing rewrites those files; `n4_list_batches` masks the values it shows and `n4_rollback` refuses such a
batch. To find the candidate lines without printing them (only file name and line number are shown):

```bash
grep -niE 'pass|pwd|secret|psk|clave|contrase|credential|api.{0,3}key|private.{0,3}key|community|[^_]token' <state-dir>/journal.jsonl <state-dir>/audit.jsonl | cut -d: -f1,2
```

A slot whose name says none of these words is found by its type in `journal.jsonl`; its `audit.jsonl` lines name the
same `ord` and `slot`. If a line holds a value:

1. Change that password on the station. This is what closes the exposure.
2. Stop the server, copy the file to a place only you can read (mode 0600), and remove the line from the original
   with an editor. A batch whose journal lines you remove can no longer be rolled back.

Tool rules:

- `n4_set_slot` writes Status slots whole (value plus status) and refuses a path
  ending in `/value` or `/status`. `status` is the hex bits the station writes (default `0`) or
  flag names separated by commas (`disabled`, `fault`, `down`, `alarm`, `stale`, `overridden`,
  `null`, `unackedAlarm`; `ok` for none; braces allowed), so `status: "fault"` forces a fault on a
  test point and a status read with `status_flags` can be written back by name (retro 2026-11-15
  alarms row 5). A `bacnet:BacnetOctetString` (a Spyder's MS/TP
  `address/macAddress`) is read back by its octets: the station stores `0C` as `0c` and
  `C0A80101BAC0` as `c0 a8 01 01 ba c0`, and both are `verified`. A nested slot (`grp/sp`) is loaded one level deeper
  so its previous value is the real one. A frozen property whose value equals its
  declared default (whatever its type declares, e.g. a 10 s `RelTime`, not only 0, `false`
  or an empty string) is omitted by
  the station's load; the tool then reads the slot's declared type and default from the
  station's type registry (BOX `reg`/`loadTypes`, walking supertypes), so such a slot
  (e.g. a history extension's `enabled=false`) can be set. A dynamic slot, an action or
  a name no type declares is still refused. Value types: `baja:Double`, `baja:Boolean`,
  `baja:String`, `baja:StatusNumeric`, `baja:StatusBoolean`, `baja:Format` (pattern
  string, e.g. a history ext `historyName`), `baja:RelTime` (whole milliseconds,
  e.g. `300000` for a 5-minute history `interval`), `baja:Integer` (a whole number in
  the Java int range, e.g. a Modbus `deviceAddress`) and `baja:Simple`: any other simple,
  given as its encoded string and sent under the slot's own type (an enum tag such as
  `signedInteger` for `dataType`, a Facets string) or under `simple_type` when the
  value replaces the type (`driver:LinearConversion` with `0.1;0.0` for a proxy
  `conversion`; the rollback restores the old type, and the read-back checks the type).
  A struct is refused as a Simple: set its children, e.g. a Modbus address through
  `proxyExt/dataAddress/addressFormat` (`modbus`) and `proxyExt/dataAddress/address`
  (`40005`: send it as `baja:Simple`, which also takes a whole number, because an MCP
  client may turn the string "40005" into a number). Enum tags come from the type's
  range, e.g. Modbus `DataTypeEnum` is `integerType`, `signedInteger`, `floatType`.
  `baja:Double` and `baja:StatusNumeric` take a finite number only: NaN and the two infinities are
  refused at the dry run, before any token, with `value must be a finite number for baja:Double`
  (or `baja:StatusNumeric`). JSON has no literal for them, so a caller can only send a string
  (also refused) or a number past the float range, and the read-back compares numbers. NaN is
  the station's own "no value" for a numeric output, so a bench that needs a NaN or infinite
  source cannot be built through this tool; whether the station accepts such a value in a BOX
  set was not observed (no live check yet, #1346).
- A slot that links write (a linked input, a fallback fed by a link) gets the value again at
  the link's next update. `n4_set_slot`'s dry run lists those links as `incoming_links`
  (`source_ord`, `source_slot`, `target_slot`, `enabled`) with a note; the write is still planned,
  and a link added after the dry run makes the token refuse. To keep the value, remove the link
  (`n4_list_links`) or write its source (backlog OD001).
- `n4_set_slot(writes: [{ord, slot, value, value_type, status?, simple_type?}, ...])` is the
  batch form (overamps retro row M6, backlog OD040): 1 to 50 entries, each planned exactly as the
  single form, under one dry run and one `confirmation_token`. `writes` cannot be combined with
  `ord`, `slot`, `value`, `value_type`, `status` or `simple_type`; the same (component, slot)
  twice is refused; every entry's `ord` must be under the write scope (one outside refuses the
  call); a refused entry refuses the batch and its message names it (`writes[2]: ...`). The batch
  spends one write of `--max-writes`, as `n4_set_tags` and `n4_add_history` do. The plan's notes name their entry, and `incoming_links` lists every
  entry's incoming links with the entry's `target_ord`. The read-back lists `{ord, slot,
  requested, observed, verdict}` per entry; the batch is `verified` only when every entry is,
  else `mismatch`. `n4_rollback` of the batch restores every entry. The single form's reply is
  unchanged, except that a missing `ord`, `slot`, `value` or `value_type` is now refused as a
  tool error with the same text (`missing required argument: ord`) instead of a -32602 error,
  because the schema no longer lists them as required.
- `n4_set_slot` of a `baja:Facets` slot (`value_type` `baja:Simple`) reads the slot back by parsed key and
  value, not by text (#1360): numbers compare by value across `i:`, `d:`, `f:` and `l:` (`min=i:18` read as
  `min=d:18.0` is `verified`), the key order does not count, and a unit compares by name and, when both
  sides carry them, by scale and offset (a unit the station stored without its scale is the same unit).
  A key whose value differs, is missing or was added is a `mismatch` and `observed` is `{value, coerced:
  {key: {sent, read}}}` (`null` for the side without the key); a facets text the tool cannot parse is
  compared as text.
- `n4_set_slot` on a template instance's `templateConfig`: the station copies a changed exposed slot to
  the target of the `ConfigBinding` whose `sourceSlot` names it (`BTemplateConfig.changed`, template-rt).
  The dry run finds that binding, places its `targetOrd` handle inside the instance (the templateConfig's
  parent, up to 6 levels down) and names the target in `propagates_to` and a note; the target must be
  under the write scope too, and the read-back reads the value there as well (`mismatch` when it did not
  arrive). A binding to `#Name` or `#DisplayName` would rename the target, so it is refused: rename with
  `n4_rename_component`. A target handle not found in the instance is refused. [ev: issue #990]
  The slot may be named from the config (`ord=<instance>/templateConfig`, `slot=<name>`) or from the instance
  (`ord=<instance>`, `slot=templateConfig/<name>`).
  A `targetOrd` that is a slot ORD inside the instance (what `n4_apply` leaves on its copies) is followed
  the same way; one outside the instance is refused. [ev: issue #934]
- `n4_create_link(links: [{source_ord, source_slot, target_ord, target_slot}, ...])` is the
  batch form (field retro delta U11): 1 to 50 links, each planned exactly as the single form,
  under one dry run and one `confirmation_token`. `links` cannot be combined with the single-form
  arguments; the same link twice is refused, keyed on the station's handles so another spelling of
  the same ORD (a trailing slash, a slot path that loads its component) counts as the same link; an
  entry identical to a link its target already has is refused, as the single form refuses it;
  every entry's `target_ord` must be under the write scope (one outside refuses the call); a
  refused entry refuses the batch and its message names it (`links[1]: ...`). The batch spends one
  write of `--max-writes` per link, and a plan larger than `write_budget.remaining` is refused
  before its token. The read-back lists `{source_ord, source_slot, target_ord, target_slot,
  requested, observed, verdict}` per entry; the batch takes the entries' verdict when they all
  agree, else `partial` (some links verified, others missing, changed or refused by the station).
  `n4_rollback` of the batch removes every link it created. The single form's reply is unchanged,
  except that a missing argument is now refused as a tool error with the same text (`missing
  required argument: source_ord`) instead of a -32602 error.
- A link the station refuses with "Target property is already linked" (a second link into a slot that
  has one) keeps the station's text in `accepted` and the verdict `failed`, as before, and adds to
  `observed` (to each entry's `observed` in the batch form) the target slot's flags read as
  `n4_set_flags` reads them: `{target_flags, fan_in, hint}`. A slot without the Fan In flag (`f`) gets
  the hint to set it with `n4_set_flags` (with it the slot holds the value of the last source that
  changed, and removing one link resets it); a slot that has `f` already gets the hint that the refusal
  has another cause, with the station's text unchanged. On a writable's `inN` the hint gives the flags
  and suggests nothing, because whether `f` lifts the refusal there was not tried. The flag is never set
  for the caller, the dry run is unchanged, and an accepted link or any other refusal has no hint; if the
  flags cannot be read the reply is as before. [live: one kitControl `Add` input, `inA` from `sL` to `sfL`
  made the second link accepted; a writable's `inN` was not tried; issue #1345]
- A link between slots of different types is stored by the station as a conversion link; the tool does not say
  which kind it made (its read-back compares the source and target slots only). What a lab station delivered for a
  fraction, an out-of-range number, a negative ordinal and a source in fault or down, and that a writable then
  skips that level, is in "Links between unlike types" below (one bench, 4.14.0.162; issue #1347).
- Moving or resizing wire-sheet blocks has no dedicated tool: it is `n4_set_slot` on the block's
  `wsAnnotation` with `value_type` `baja:Simple`, `simple_type` `baja:WsAnnotation` and the value
  `"x,y,w"` (the same text `n4_create_component` `wire_sheet` writes), and the batch form `writes`
  (1 to 50 entries) moves many blocks under one dry run and one token. The rows a block shows are
  its SUMMARY-flagged slots and its height follows from them. The read-back proves the stored
  annotation only; what the sheet draws is for a person to confirm (METHODOLOGY section 3; retro
  `2026-11-15-lab-415-bench-session-2.md` rows 17 and 18).
- `n4_set_flags(ord, slot, flags | add/remove)` sets the flags of one slot of a component (a
  property, an action or a topic; a name, not a path) with the station's set-flags
  sync op. `flags` is the complete new set as letters, each once, in any order; `""`
  clears every flag. Instead of `flags`, `add` and/or `remove` name the letters to change
  in the current set and keep the others (for example `add: "s"` makes the slot a summary
  slot without dropping its `r`); a call gives one form, never both, and no letter in both. Letters: `r` readonly, `t` transient, `h` hidden, `s` summary,
  `a` async, `n` no-run, `d` default-on-clone, `c` confirm-required, `o` operator,
  `x` execute-on-change, `f` fan-in, `A` no-audit, `p` composite, `R`
  remove-on-clone, `m` metadata, `N` non-critical, `L` link-target, `1` to `4`
  user-defined. Adding `A` (through `flags` or `add`) is refused at the dry run, before any
  token, unless the call passes `allow_no_audit=true`: a slot with that flag leaves the
  station's audit trail, so writes to it and invocations of it are not recorded in
  AuditHistory, whoever the user is, and the refusal says so. With the argument the plan
  carries a note with the same text. Removing `A` is never gated, and a set that already
  holds `A` and keeps it needs no argument; an `n4_rollback` that puts back an `A` the
  slot had is allowed and its plan carries the same note (#1187); `n4_no_audit_slots` lists the slots that already have
  `A`. The plan notes show the
  current and the requested flags with their names. The current flags are the ones the station sends on the slot; a frozen slot
  at its declared flags carries none, so they are read from its type contract
  (registry channel). The inverse restores exactly those flags. Refused: an unknown
  or repeated letter, a slot the component does not have, a set equal to the current
  one, and a slot whose current flags cannot be read (no flags on the slot and no
  readable type contract), because no faithful inverse exists. When the slot carries no flags and
  its type chain ends at a module type the station answered with no contract (`{}`), the plan
  adds a note: the slot is taken as a dynamic slot with no flags, but it may be a frozen slot of
  an undescribed type, and then the inverse `""` would not restore it (a `baja` type answered
  with `{}` is the normal end of a chain and adds no note; retro 2026-11-14 row 10). The read-back loads
  the slot again: `verified` only when the flags it holds are the requested set,
  else `mismatch` with `requested` and `observed`. Proven live on 4.15.6.20 for a
  dynamic slot, a frozen property and a frozen action (set, save, `config.bog`,
  rollback); on another build, try it on a scratch slot first.
  The station applies it only for a user with admin write on the component.
- `n4_invoke_action` allows only `set`, `active`, `inactive`, `auto`, `override`,
  `emergencyOverride`, `emergencyActive`, `emergencyInactive`, `emergencyAuto`, `ping` and
  `writeDeviceInstance` (plus the Spyder actions below). `set`
  restores the previous `fallback` as its inverse; the others have none and the plan
  says so. The state actions drive a priority level of a `control:*Writable`: `active`,
  `inactive` (on a `control:BooleanWritable`) and `override` (on a `control:NumericWritable`)
  hold level 8; the `emergency*` ones hold level 1, outrank level 8 and start no timer, so
  they hold until `emergencyAuto`; `auto` relinquishes level 8 and `emergencyAuto` level 1.
  `active`, `inactive` and `override` take `duration_ms` (default 0: the point applies its
  `maxOverrideDuration`, or no expiry when that is 0; a longer duration is cut to
  `maxOverrideDuration` when that is set). The dry run states the duration the station will apply
  (#1186): a note with the requested duration, the limit (the point's own `maxOverrideDuration`
  facet and, only when the point has none, the station's `sysInfo` facet, as
  `WritableSupport.getMaxOverrideDuration` does) and the effective duration: the request when it is
  above 0 and within the limit, the limit when the request is 0 or above it, no expiry when both
  are 0. A limit the tool cannot read (the facet or the station root does not load) is said so in
  the note, the effective duration is then unknown, and the call is not refused. The note is part
  of the plan the token is bound to. `override` and `emergencyOverride` take
  `arg` = the number to hold (`arg_type` `baja:Double` or none); `override` sends a
  `control:NumericOverride` {duration, value}, `emergencyOverride` a `baja:Double`;
  `emergencyActive`, `emergencyInactive`, `emergencyAuto` and `auto` take no argument.
  An action on a type it does not belong to (`override` on a BooleanWritable,
  `emergencyActive` on a NumericWritable, any of them on a type the registry does not name a
  writable) is refused at the dry run; `override` and `emergencyOverride` on a
  `control:EnumWritable` or `control:StringWritable` are refused too (their `BEnumOverride` /
  `BStringOverride` argument has no proven BOX encoding), while `emergencyAuto` takes all four.
  The read-back of a state action loads the point and reads `out` and the `activeLevel` of
  its status: `observed` is `{value, level}` (`level` 1 to 16, `def` for the fallback), and
  the verdict is `verified` when they are what the action sets (`active`/`inactive`/`override`:
  that value at level 8; `emergency*`: that value at level 1; `auto`: no longer level 8;
  `emergencyAuto`: no longer level 1; `requested` shows `value` and `level` or `level_not`),
  `mismatch` when not, `unverified` when `out` or its `activeLevel` cannot be read. The station
  applies an override on its engine thread after the action returns (seen live on 4.15.6.20: one
  run in three read the point before it applied, #1461), so a reading that does not yet show the
  state is read again every 250 ms for up to 2 s before the verdict is `mismatch`. For
  `active`, `inactive` and `override` it also reads `overrideExpiration` (#1186): `verified`
  needs it to agree with the effective duration of the dry run (the host clock plus that duration,
  within 5 s; null when there is no expiry), else `mismatch`; an unreadable expiration is
  `unverified`; with an unknown limit the expiration is reported but not checked. `auto` is
  `verified` only when `overrideExpiration` is null too. The reply carries `effective_duration`
  (ms; 0 = no expiry; null when the limit was unknown), `expires` (the station's
  `overrideExpiration`, null when none) and `audit_note`: the station's audit record keeps the
  duration as sent (`permanent` for 0) and the automatic release at expiry writes no audit record.
  The expiration is compared with the host clock, so a station clock more than a few seconds off
  reads as `mismatch`. The dry run also says whether the station will write an audit record for
  the call (#1220), as a note starting `station audit:`, and the executed reply repeats it as
  `station_audit_expected` (`yes`, `no` or `unknown`). The tool reads the flags of the action slot
  from the type registry: no `a` (async) and no `A` (no-audit) is `yes` (the station records the call
  as `Invoked` under the user the server logs in with); `A` is `no` (the slot is flagged no-audit);
  `a` is looked up in a small table of known async actions, and an async action that is not in it, or a
  slot whose flags cannot be read, is `unknown`, never a guess. The table: `ping` is `no` (it posts
  with no Context: `BDevice.java:301-307`, `BDeviceNetwork.java:413-415`, live on 4.14.0.162: no
  `Invoked ping` in the audit); `upload` and `download` are expected `yes`
  (`BLoadable.java:165-170`, `:175-186`), and `execute` of a descriptor or a schedule too
  (`BAbstractDescriptor.java:535-553`, `BControlSchedule.java:460-463`), read from the code and not run
  (gap B1477-G1; this tool's allow-list reaches only `ping` of them). The note is part of the plan
  the token is bound to and never refuses the call. Observed live on Prueba_4_15 (4.15.6.20): the dry
  run's note read `station audit: the station records this call as Invoked ...` and
  `station_audit_expected` was `yes` on `override` and on `auto`, and both calls wrote an `Invoked` row;
  the `ping` case is still to be run on 4.14.0.162. It reads
  again up to 3 times, 250 ms apart, before it reports a mismatch (the station recomputes `out`
  on its engine thread). `[ev: retro lab-415-bench-session-2 Δ9]` Encodings from control-rt
  4.15 (`BNumericWritable`, `BBooleanWritable`, `BNumericOverride`, `WritableSupport`); not yet
  proven live: `override`, `emergency*` (`active`, `inactive` and `auto` were, 2026-12-11, 4.15.6.20). `ping` on a driver network, device or point device ext asks the driver to
  check the device and changes no setting. Its read-back reads each device's `status` and
  `health` (`lastOkTime`, `lastFailTime`, `lastFailCause`) before and after (a network: its
  devices, one BQL) and puts both in `observed.devices[]` with `changed` (the changed devices
  first; `devices_total`, `devices_changed`). The verdict is `verified` when one device's
  status or health moved, `mismatch` when none did, with `observed.note` naming why (the
  network is disabled, the device is disabled or down, or the check may still be running: read
  the health again), and `unverified` only when the health could not be read (`observed.hint`).
  `writeDeviceInstance` is accepted only on a
  `honeywellBacnetSpyder:BacnetSpyder`: it writes the component's
  `config/deviceObject/objectId` into the controller at the component's `address`
  (MS/TP network and MAC), so it renumbers a Spyder that still has a duplicate factory
  instance (e.g. three units at `device:9999`). `n4_register_bacnet_spyder` does the whole sequence in one plan. By hand, register a new Spyder by creating the
  component already at its final instance and address (never at the duplicate instance:
  every I-Am of that instance would rebind it), then invoke `writeDeviceInstance`, one unit
  at a time. Its read-back asks the controller its instance (`getOnlineDeviceInstanceNumber`)
  and reports `configured_instance` and `online_instance`: equal is `verified`, different is
  `mismatch`, and a failed question stays `unverified` with a hint. A Spyder whose `status` holds the fault flag is
  refused at the dry run, naming its `faultCause` (no token): the write would end in the BOX error `raise() failed.
  Cannot find vmUuid` (component in fault, e.g. licence capacity; the controller was not written).
  `modelChange` is accepted
  only on a Spyder, with `arg` = the model display name (`PUB6438S`, `PUB1012S`, ...): it is
  the Workbench Controller Summary "Device Model" save (the station sets the configured model
  and `compiledFwModel`, drops unsupported Sylk devices, reassigns the program's terminals and
  marks it modified; nothing reaches the controller until a download). Its inverse changes
  back; the read-back checks the model and `compiledFwModel` (the model's latest model id).
  Run `n4_discover_points` first: its `hardware` block names the model the controller really
  is. `spyderDownload` is accepted only on a Spyder, with `arg` = `full` or `quick`: the
  station validates and compiles the program, checks the controller's model (a mismatch is
  refused before any write), writes the program and restarts the controller, which stops
  controlling until the job ends (about 2 min per unit on MS/TP; download one unit at a time
  on a shared bus). No inverse. The read-back waits up to 600 s for the job and returns
  `job`, `job_state` and the job's `log` lines: `success` is `verified`, `failed` or
  `canceled` is `mismatch`, still running is `unverified`; a successful log without
  "Compiling the logic" adds a `hint`: the controller got the program compiled earlier.
  A failed or canceled job (`spyderDownload` or `compile`) also returns `device_state` (the Spyder's
  `deviceStatus`, `compileStatusFlag` and `sErrorStatus`), `has_errors` (the compile job's `hasErrors`) and a
  `cause` saying where the compiler's message is: a download keeps none (it logs only "Download failed due to
  compilation error"), so run `compile`; `has_errors` true means the validation lines are in the job log;
  `has_errors` false with an `IllegalArgumentException` in the log means the cause is only in the station log
  (logger `honeywellSpyderTool`). A job whose log shows none of this gets no `cause`.
  `compile` (Spyder only, no `arg`) rebuilds the compiled program (a CompilationJob; nothing
  reaches the controller) with the same read-back.
  `validate` (Spyder only, no `arg`) runs the station's validation of the program (a ValidationJob with
  `generateWarnings` true and `updateLogger` false, the struct's own defaults; the job loads the `ControlProgram`
  itself); nothing reaches the controller and nothing is compiled. The read-back waits for the job like a
  download, returns its `log` (and `cause`, `has_errors` when it failed) and `spyder_state`, the Spyder's
  `validateStatus`, `compileStatusFlag` and `deviceStatus` as the station gives them (the station's code treats a
  `validateStatus` of 1 or 2 as validation still required; the other values are not decoded). `batchDownload`
  stays refused: it is a void action (no job to read back) and, unlike `spyderDownload`, runs neither the
  download-in-progress guard nor `checkSpyderDownload` before it submits the same download job. The first
  download of a new Spyder fails until it is Enabled and pinged (retro 2026-11-04): the read-back's `device_state`
  shows it. Argument shapes from the decompiled station modules; `validate` is not yet run on a live station. [ev: issue #886]
  `loadControlProgram` (Spyder only, no `arg`) loads the Spyder's `ControlProgram` (a LoadJob), which
  the station unloads on its own; a path below it fails with only the path until it is loaded
  again. No inverse; the station can refuse with `HeapLimitReached` (heap past its configured
  limit); an already loaded program returns no job. The read-back waits for the job when there is
  one and reports `logic_loaded` and `control_program`: `verified` when loaded, `mismatch` when
  the job failed or ended without the program, `unverified` when it is still running.
  A Spyder's program is a `ControlProgram` the station loads on demand (run `loadControlProgram`)
  and unloads later. Renaming an input point does not rename its
  BACnet object: set the object's `objectName` (`.../BacnetNIFolder/<slot>`), leave the
  `BacnetNIFolder` slot name as it is (renaming that slot made the compiler fail live), then
  `compile` and `spyderDownload`: an `objectName` edit does not mark the program modified, so
  a download alone sends the old object name.
  `emergency*`, `save` and `restart` are refused; saving has its own tool,
  `n4_save_station`.
- `n4_rename_component(items: [{parent_ord, name, new_name}])` renames up to 50 dynamic
  slots in one batch (the station's RenameOp). The plan refuses a missing source, a taken
  or repeated target, a source renamed twice and an unchanged name; the inverse renames
  back in reverse order and the read-back checks every new name is present and every old
  one gone. Links and history extensions stay with the component. A history id built from
  `%parent.name%` (or a `%parent.parent...name%` form that reaches the renamed component) takes the new name only
  when the extension next resolves its id, and a rename is not one of the triggers. The triggers are: the
  extension starting while enabled (station boot, an add, a paste, a move), `enabled` going from false to true,
  an edit of `historyName`, the action `updateHistoryId`, and the first append after the open history handle was
  lost. The next start of the extension may be a reboot weeks later; until then the stored id and the open history
  keep working. When the id is resolved the history is renamed in place with its records (no local split, and
  that rename writes no audit record); what breaks is each consumer of the old id (imports, exports, charts).
  `%name%` is the extension's own name, so it does not follow a point rename (`[INFER]` until a lab step).
  `[CERT]` history-rt `BHistoryExt.java:264-275`, `:307-309`, `:320-325`, `:685-692`, `:721-723` (triggers) and
  `:567-570`, `:659-669` (rename in place; no audit: `LocalDbConnection.java:308-341`), 4.14.0.162 code read,
  identical on 4.15.6.20 by bytecode (block 1485 sections 1485.2 and 1485.3); only the `updateHistoryId` run
  described below was observed live.
  The plan lists those extensions below a renamed component with their old and new history id (one BQL read;
  a note says when it failed). `freeze_history_names: true` also sets the `historyName` of each
  enabled one to the name part of the id it has stored in `historyConfig.id` (not the pattern
  formatted now: the two differ while an earlier rename is still pending, and editing
  `historyName` on an enabled extension renames its history at once), in the same batch, before
  the renames. It keeps the history ids, so the imports, exports and charts that name them keep working.
  A disabled extension is skipped and listed as `deferred_until_enabled` with its stored id: its pattern
  resolves when someone enables it.
  Every frozen extension is reported with `pattern_lost: true` and its old pattern (the dry
  run's `history_freeze`, the read-back's `requested`): the freeze replaces the pattern with a
  literal, so a later copy of that extension carries the literal and collides with it: give that copy its own
  name (history-ext manager's rename writes a literal the same way, `[CERT]` `BHistoryExtManager.java:345`, block
  1485 section 1485.7 row 3). The
  read-back checks the frozen text and that `historyConfig.id` of every frozen extension did not
  change (a moved id is `mismatch`, with both ids); the inverse restores the patterns.
  The plan also reads the history import and export descriptors of the station it is connected
  to (one BQL read per kind; a failed read is a note, not an error) and lists, as notes and as
  `history_descriptors`, the ones whose `historyId` names an id the rename changes, with the
  descriptor path and the old and new id (or says none does). This is read-only and adds no
  token; it never edits a descriptor. An export descriptor whose id no longer exists faults
  (`HistoryNotFoundException`); an import keeps its old records and gets none new. A
  Supervisor-side import that names the old id is on the Supervisor: it still has to be
  re-pointed by hand, and the Supervisor keeps its old history.
  `update_history_ids: true` (default false) runs the extension action `updateHistoryId` after
  the renames on each enabled extension whose id changes, so the history is renamed in place the
  day of the rename and not at the next restart (a disabled one is listed as not run, in the
  notes and in `history_update`). The read-back checks, per extension, that `historyConfig.id`
  equals the id its pattern resolves to (a difference is `mismatch`, naming the extension and its
  `faultCause`) and that the record count did not fall below the one read before the batch
  (records logged since still count). The inverse is the rename back plus the same action, but
  `n4_rollback` replays only the renames: after a rollback run `updateHistoryId` again from
  Workbench, or the history keeps the new id until the extension restarts.
  Observed live on 4.15.6.20: the action renamed the history in place (stored id and History
  space both moved). An empty history answers `select count(*)` as its column and no row; that
  counts as 0 records.
- `n4_reorder_slots(parent_ord, order)` changes the order of one component's dynamic slots (the
  station's ReorderOp: the parent's handle and the slot names joined with `;`). Slot order is
  behaviour: point extensions run `onExecute` in slot order on every point cycle. `order` is the
  complete new order of the dynamic children; the plan refuses, before a token, a list that is not
  a permutation of the current dynamic children (a missing, unknown or repeated name, a frozen slot
  the parent's type declares) and one equal to the current order. The inverse is the previous
  order, the read-back checks the order the station holds, and `n4_rollback` restores the old one.
  Only dynamic properties move (#1184): the BOX load lists properties, and the station's ReorderOp
  looks every name up as a property (`ReorderOp.commit` calls `getProperty`), so a dynamic action or
  topic cannot be named and is not in `order`; the plan notes it. The station then holds the frozen
  slots first and the dynamic ones in the order given, and refuses a count that is not the number of
  dynamic properties (`ArrayIndexOutOfBoundsException: actual count N != param count M`) and a frozen
  name (`FrozenSlotException`, `ComponentSlotMap.reorder`, 4.14 decompiled). The test station models
  both from the type contract it serves. Whether a parent that also holds dynamic actions or topics
  accepts the order of its properties has not been measured on a station.
- `n4_discover_devices(network_ord, networks?, low_instance?, high_instance?, wait_seconds?)`
  runs the BACnet device discovery Workbench's Device Manager runs, through the network's
  hidden `submitDeviceManagerJob` action (admin invoke). Without `networks` it is the
  Workbench "Send Global": one Who-Is to the global broadcast address, every network. The
  station waits `wait_seconds` (default 20; Workbench offers 10, which missed MS/TP Spyders) for I-Am replies, reads each device (about 8
  ReadProperty requests) and keeps the rows as children of a transient
  `BacnetDiscoverDevicesJob<N>` under `Services/JobService`; the read-back waits for that job
  (`wait_seconds` + 30 s) and lists each device (with `mac` as the station stores it, lowercase
  hex octets, plus `mac_display` as Workbench's "MAC Addr" column shows it: an MS/TP station
  number in decimal, `0f` is `15`, a BACnet/IP address as `a.b.c.d:0xPORT` (port in hex, `192.168.1.10:0xBAC0`, as `BBacnetAddress.bytesToString` prints it); and `objects`, the
  objectList length of Workbench's "Objects" column, null when unread) as `registered` (same instance and address
  as a device under the network), `new`, or `address_differs` (a registered instance
  answering from another address: that I-Am also rewrites the device's address, B1165), and
  the registered devices that did not answer under `not_answering` (only those whose instance is
  inside `low_instance..high_instance`: a device outside the range was not asked). No device is added; it is
  a write because it puts traffic on the field network. No inverse.
- `n4_global_discover_run(networks, base?, wait_seconds?, low_instance?, high_instance?, ping_wait_seconds?)`
  is mode discover of `n4_global_discover` (#1201): the devices that are on the wire and not in the
  station, network by network. It is a write tool (field traffic) on the same protocol as
  `n4_discover_devices`: `dry_run` defaults to true and returns the plan, a confirmation token and
  `networks_plan`, which lists **every** network under `base` (default `station:|slot:/Drivers`) with
  the action that would run, its traffic and its `status` (`will_run`, `not_selected`, `skipped`,
  `excluded`, `inventory_only`) and the reason; nothing is sent. Execution runs only the networks
  named in `networks` (their ORDs, in that order; no "all", no wildcard; the token is bound to that
  list), one after the other: each discovery job ends before the next network starts, and a job that
  does not end stops the batch. No device is added; no inverse.
  - BACnet: the `n4_discover_devices` job (one Who-Is to the global broadcast, about 8 ReadProperty
    per answering device); each device is `registered`, `new`, `address_differs` or `not_answering`
    as there. The traffic note says a registered device that answers from another address has its
    stored address rewritten (B1165): on a bus with duplicate instances a discovery can move it.
  - NiagaraNetwork: the network's `submitStationDiscoveryJob` (up to 4 UDP `rollcall` frames to
    `224.0.1.84` / `FF02::137`, port 1911, within 5 s). The `BLearnStation` rows (`stationName`,
    `scheme`, `hostAddress`) are matched to the `NiagaraStation` children by station name plus host
    address, the fox and foxs rows of one station merged into one entry: `registered`, `new`,
    `address_differs`, and a registered station that did not announce is `not_answering`. A station
    answers only while its FoxService `enableAnnouncement` is true.
  - Modbus, SNMP, oBIX: no discovery exists, so the network is pinged (one driver ping per device)
    and each registered device is `registered` or `not_answering` by its status after
    `ping_wait_seconds` (default 5); new devices cannot be found.
  - Any other type is inventory only, reported as "not discoverable, inventory only", never as "no
    new devices". LonWorks and NRIO are refused at the dry run with the reason (their discovery
    switches routers to temporary bridge and sets node flags, or assigns logical addresses and resets
    modules): running them would need an acknowledgement per network (`acknowledge_network_changes`),
    which this version does not implement, and no action is invoked on them under any argument.
  - A network that is disabled or in fault is skipped with that reason; when nothing runs the reply
    has `nothing_to_run` and no token.
  Read on 4.15.6.20 (lab, 2026-12-13): the dry run over the three networks that have an action lists all six networks with
  their traffic and a token, and the spy pages of the network components show the actions it would invoke:
  `submitStationDiscoveryJob()` (no argument) on the NiagaraNetwork, `submitDeviceManagerJob(baja:Value)` on the BACnet network and
  `ping()` on the Modbus TCP network. Nothing was executed (it puts traffic on the field networks). Not yet confirmed on a live
  station: that `submitStationDiscoveryJob` can be invoked over BOX with an admin user and its rows read (B1472-G3), the
  `BLearnStation` and `NiagaraStation.address` slot names, the settle wait after a Modbus ping, and the load of a Send Global on a
  busy MS/TP trunk.
- `n4_discover_points(device_ord, wait_seconds?)` runs the BACnet point discovery Workbench's
  Point Manager runs on one device (give the device or its `points` extension, a vendor
  subclass such as the Spyder's included), through the hidden `submitPointDiscoveryJob`.
  The station reads the device's `objectList`, then each object's name, primary value and
  description; the read-back waits for the job (`wait_seconds`, default 120, plus 30 s) and
  lists one row per object (`object_name`, `object_id`, `value`, `description`), with
  `in_database` naming the point that already proxies that object under the extension
  (folders included) or null. A proxied row also carries `name_differs`: true when that point
  is named unlike `object_name`. The BACnet objectName lives only on the device, so this is
  where a commissioning check compares the two; `names_differ` counts those rows (#820).
  Rows the station could not read (`object_name` `--`, common
  before the device's I-Am was heard) are flagged `unread` and counted, with a hint to run
  `n4_discover_devices` first. The station's placeholder for a missing description
  (`Property:Unknown Property:...`) is returned as an empty string. On a Honeywell Spyder the
  `hardware` block names its model from `analogValue:0` `AV_HardwareID` (hw_id 33 `PUB6438S`,
  54 `PUB1012S`, ... with the I/O it supports): the model the station's download compares,
  so a program for another model is caught before a download; `hardware` is null on other
  devices. Live 2026-11-18: a PUB6438S Spyder lists 87 objects. No point is added. No inverse.
- `n4_make_station_template(use_minor_version?, service_ord?, wait_seconds?, accept_runaway_risk?)` makes a station template
  (`.ntpl`) of the connected station through the `template:TemplateService`'s hidden `makeStationTemplate`
  action (`BTemplateService.doMakeStationTemplate`: a boolean `useMinorVersionOnDeployment`, default true,
  `use_minor_version`; `service_ord` defaults to `station:|slot:/Services/TemplateService`). The station
  submits a `BMakeStationTemplateJob` under `Services/JobService`; the read-back waits for it
  (`wait_seconds`, default 120, plus 30 s) and returns `job_state`, the job's `log` and `file_ord`, the
  `file:^temp/...` file the job saved (its `templateFileOrd`), which `n4_read_file` fetches. Only a super
  user may run it: any other user gets null, no job and an `unverified` read-back. A failed job, or one
  that ends without a file, is a `mismatch`. A station without the template module is refused at the
  dry run, naming the ORD. It writes a new file in the station's `^temp`, which stays there until the
  station clears it: the plan says so and there is no inverse. The write scope must cover the service ORD.
  The dry run is refused unless `accept_runaway_risk=true`: on 4.14.0.162 the job zips `^temp` into its
  own output, so the `.ntpl` grows without end and fills the disk, and a job cancel does not stop it
  (#1057). A running job reports `temp_output` (its size from two reads, the growth, or "at least N
  bytes"). Recovery: `n4_save_station`, stop the station process, delete the partial `^temp/*.ntpl`,
  restart the station.
- `n4_register_bacnet_spyder(network_ord, name, network_number, mac, instance, discover?, wait_seconds?, expected_model?)`
  registers a Honeywell BACnet Spyder in one planned batch: create the device, set its MS/TP
  address (`address/addressType` 3, `networkNumber`, `macAddress`) and `config/deviceObject/objectId`,
  write the instance into the controller (`writeDeviceInstance`) and, with `discover` (default true),
  run `n4_discover_points`. The dry run is one plan and one confirmation token: the add is
  `plan.ops` (the escaped name, so `2016` is stored as `$32016`, with the type check and licence
  device limit of `n4_create_component`), the steps that need the new device's handle are
  `plan.follow_up`, and both are hashed into the token. The write scope is checked on the new
  device, the journal records the add (`intent`) and the steps (`component-intent`) before they are
  sent, and `n4_rollback` of the batch removes the device. `writeDeviceInstance` has no inverse (a
  field write; the plan says so): to undo it, set `objectId` back and invoke it again. Refused
  before any token: a network that is not a `bacnet:BacnetNetwork`, is disabled or is in fault; a
  licence whose `device.limit` the new device would exceed; a name already under the network (the
  refusal gives the escaped BQL form, `name = '$2432016'`: `$24` is a literal `$`); an `instance` another
  BACnet device holds (one BQL over every device; when it cannot be read, or is cut or past the row cap, the dry run is refused with the reason, because a duplicate instance makes the station rebind addresses); instance
  `9999`, the factory instance every new Spyder ships with. The run stops at the first step the
  station refuses, and refuses `writeDeviceInstance` on a device that is in fault (as
  `n4_invoke_action` does), or whose status it could not read (the field write is then not sent), with
  `observed.failed_step` and an `unverified` verdict (never a `mismatch`, the device is half configured); the device and
  its inverse stay. A step that failed with no station answer (a timeout, a dropped connection) may have been
  applied: `failed_step` says so (for `writeDeviceInstance`, that the controller may already hold the new instance)
  and the batch is `in_doubt`. The read-back loads the device (address and `objectId` as requested), asks the
  controller its instance (`configured_instance`, `online_instance`) and summarizes the discovery
  under `observed.discover` (`job`, `found`, `unread`, `hardware`; the rows stay with
  `n4_discover_points`). `expected_model` (`PUB6438S`, `PUB1012S`, ...) compares the discovered
  hardware: another model is a `mismatch` whose hint names the `modelChange` to run before any program
  work. It does not ping: `n4_invoke_action ping` on the device reads the health after.
- `n4_spyder_program(ord, object_names?, download?)` is the recipe proven live on three PUB1012S as one plan and one
  token: set the `objectName` of each named BACnet object of the Spyder's loaded program, compile it and, with
  `download` (`full` or `quick`), download it. `object_names` is a list of `{slot, name}` (up to 50): `slot` is the
  object's slot under the program's `BacnetNIFolder`, `name` its new `objectName`. The tool never renames a
  `BacnetNIFolder` slot (live, that made the compiler fail with its message lost): an item with any key but `slot` and
  `name` is refused. The dry run reads the program as the station holds it and refuses before any token: a Spyder
  whose `ControlProgram` is not loaded (run `n4_invoke_action loadControlProgram` first, the station unloads it on its
  own), a `BacnetNIFolder` it cannot find in exactly one of `ControlProgram/BacnetNIFolder` and
  `ControlProgram/SpyderApplicationLogic/BacnetNIFolder`, an unknown slot, an `objectName` that is not a `baja:String`,
  an unchanged name, a slot listed twice, an empty name, two objects that would end with the same `objectName`, and a
  call with neither `object_names` nor `download` (compile alone is `n4_invoke_action compile`). `plan.ops` are the sets
  and the compile; `plan.follow_up` is the `spyderDownload`, sent only after the compile job ended in `success`, so a
  failed compile (or one with no job, or one that does not end within 600 s) sends no download and `observed.download`
  says `sent: false` with the reason. The inverse restores the previous names in the station only (`n4_rollback` does
  it): compile and download have no inverse, and a download writes the program into the controller and restarts it,
  which stops controlling until the job ends (about 2 min on MS/TP; one unit at a time on a shared bus), so it puts
  traffic on the field network. The read-back returns `object_names` (`slot`, `requested`, `observed`, `previous`)
  and the compile and download jobs exactly as `n4_invoke_action` does (`job`, `job_state`, `log`, `device_state` and
  `cause` on a failure); the verdict is the weakest of them. The retro's server-side copy of another unit's program
  and the delete of the points a smaller model cannot hold (the BOX `transfer` channel) are not part of this tool:
  run `modelChange` with `n4_invoke_action`. Not yet run on a live station: the folder's place under the
  `ControlProgram` and the job timing are read from the fake. [ev: issue #817]
- `n4_create_role(name, permissions, enabled=true)` adds a `baja:Role` under `Services/RoleService`
  with its `permissions` (a `BPermissionsMap` text) and `enabled`, so a lab can make a role with a narrow
  map before an account holds it. `permissions` is `index=letters` entries joined by `;`, for example
  `1=r;4=rw;5=r`: each index a whole number from 1 (the station's category) named once, the letters from
  `r w i R W I` (operator read, write, invoke; admin read, write, invoke); or `""` (a role that grants
  nothing); or `super` (every permission). The dry run shows the text as it will be sent (entries ordered
  by index, letters in the order `r w i R W I`) and a note when that differs from what was passed. The
  categories the indexes name are not checked: only the station knows them. One add op, one write of
  `--max-writes`; no password or other secret is involved.
  Refused before any token, each with a fixed text: a `--write-scope` with no entry exactly
  `station:|slot:/Services/RoleService`; a name that is not a plain slot name; the name `admin` in any
  case (the station refuses it); a name the role service already holds (the station would rename the new
  role); a permissions text that does not fit the grammar (an entry without `=`, an index below 1 or not a
  whole number, a letter outside `r w i R W I`, an index named twice, an empty entry); and `super` unless
  the session user holds a role that grants super (a `baja:AdminRole`, or an enabled role whose map is
  `super`; read from the user and role services, and refused when they cannot be read). The read-back
  reloads the role and compares its type, `enabled` and `permissions` as strings with what was asked:
  `verified` or `mismatch`. The inverse removes the role under the name the station answered.
  `n4_rollback` of the batch removes the role and refuses when a user still lists it in its `roles`
  (the refusal names the users: take the role off them first), when a later batch wrote under the role
  (as for `n4_create_component`; roll those back first, or pass `chain: true`), when the role is the only
  one that grants super, and when the user service cannot be read. Changing an existing role's map is
  `n4_set_slot` on its `permissions` slot (`baja:Simple`, `simple_type` `baja:PermissionsMap`). [ev: issue #1351]
- `n4_create_user(name, roles, password_env | password_file, full_name="", enabled=true,
  authentication_scheme="DigestScheme", login_check=false)` adds a `baja:User` under `Services/UserService` with
  roles and a password the caller never passes, so a lab can have an account with a known password for a
  concurrent-session or a two-editor test. The password comes from ONE of two operator-approved sources: an
  environment variable of the server process (`password_env`, whose name must start with a
  `--password-env-prefix`) or a file in the operator's `--secret-dir` (`password_file`, a name, not a path; exactly
  one trailing `\r\n` or `\n` is removed from a file, an environment value is used as it is). There is no argument
  that holds a password. The batch is three ops, one write of
  `--max-writes`: (1) add the user DISABLED with a flat body (`fullName`, `enabled` false, `roles` as a
  comma-separated list of SlotPath-escaped role ids, `authenticationSchemeName`), (2) set
  `authenticator/password` to a `baja:Password` holding the cleartext (the station stores its own hash), (3) set
  `enabled` to true, unless `enabled=false` was asked (then the user stays disabled and no op 3 is sent). The
  password is in the plan only as a placeholder naming its source (`<password from env NAME>`); the real value
  goes into the request after the token is accepted and the journal intent is written, and the plan hash holds
  an HMAC of it under the per-process key of the tokens, so a changed source between the dry run and the
  execution makes the token refuse. `n4_set_slot` writes no secret slot.
  Refused before any token, each with a fixed text that never holds the password (a password refusal names the
  rule and the number it requires, never a length, a hash, a prefix or an echo): no password source configured;
  a station URL that is not `https://`, also under `--allow-http-for-tests`; a name that is not a plain slot name
  or that the user service already holds (the station would rename it); a role that does not exist or is
  disabled; a role the session user does not hold, unless the session user is a superuser (the station
  refuses it as "cannot set role"; a role that grants super is a grant like any other); an
  `authentication_scheme` that is not a slot under `Services/AuthenticationService/authenticationSchemes` or is
  not a password scheme (the list of schemes is in the text); a password that fails the scheme's own strength
  rule (`globalPasswordConfiguration/passwordStrength`: minimum and maximum length, lower case, upper case,
  digits, special characters, counted in UTF-16 units as the station counts, a letter that is not upper case
  being lower case, as `BPasswordStrength.isPasswordValid` does; an unreadable rule is a refusal, and the dry run
  shows the rule applied, `password: {source, checked: true}` and `require_https_for_passwords`, the value of
  `Services/WebService`'s slot of that name when the station exposes it (`"true"` or `"false"`) and `"unknown"`
  when it does not, never guessed); an environment variable
  outside the prefixes, a session credential variable or one that holds the session's own password, a file that
  is group-readable, a symlink, a directory, a path or a file with another hard link, both sources or neither, an
  empty value, one that is not UTF-8, holds a NUL or another control character, is only whitespace or has
  whitespace at either end (the text never quotes the value); a station on `--insecure-tls` when the server was
  not started with `--allow-insecure-tls-passwords`; and a `--write-scope` with no entry exactly `station:|slot:/Services/UserService`.
  A failure after the add leaves the user DISABLED, and the in-doubt reply says so and how to remove it
  (`n4_rollback` refuses an in-doubt batch: use `n4_remove_component`). If the station answers op 1 with another
  name than the one asked (the name was taken between the dry run and the execution and the station renames), the
  batch stops before the password op, in-doubt, and the reply names the user that was added and how to remove it
  before retrying. If the station refuses the password with "Tried to decode a security-sensitive value in an
  insecure environment" (typical behind a TLS-terminating proxy, or with `requireHttpsForPasswords`), the reply
  says the station refused the password over this connection and that the user was left disabled without one. The password, its base64 form and the
  HMAC are in no plan, journal record, audit line, reply, error or `n4_session_retro_draft`; station text that
  echoes it (plain, JSON-escaped, HTML-escaped, URL-escaped or base64) is hidden.
  The read-back reloads the user (never its `authenticator`) and compares `type`, `fullName`, `enabled`, `roles`
  and `authenticationSchemeName`: `verified` or `mismatch`; `observed.password` is `"not read back"` and
  `observed.admin_role` says whether a role of the user grants super. With `login_check=true` (an HTTP Basic
  password scheme only), after a `verified` read-back the tool makes ONE login of the new user (a BOX session
  request, closed again) with a client of its own, never retried on a 401 or 403, and reports
  `observed.login_check` `ok`, `failed` or `not_run`; a failed check never pauses the session. `n4_rollback`
  removes the user and refuses when the user no longer reads as the batch made it, when a later batch wrote under
  it, when it is the only user that holds a role that grants super, and when the user or role service cannot be
  read; a removed user's login records stay in the security history. Not covered: `expiration` and the other
  user slots (set them with `n4_set_slot`), and the password of an existing user. [ev: issue #1350]
- `n4_create_component` follows a station rename on collision (the inverse and the
  read-back use the assigned name). A display name the station can only store escaped (a
  leading digit, a space) is created under its SlotPath escape and the plan says so:
  `2012` is stored as `$32012`, like the devices Workbench adds. With `proxy_ext` (a type spec such as
  `modbusCore:ModbusClientNumericProxyExt`) the point is created with that driver
  extension in the same add, so a read-only field register is a `control:NumericPoint`
  that never writes; the read-back checks the extension type. A Modbus proxy created this
  way starts at its type's default address (`addressFormat` `hex`, `address` `0`);
  set it on the proxy's ORD with a slot path, because the station leaves out a
  `dataAddress` still at its default: `n4_set_slot(ord=<point>/proxyExt,
  slot="dataAddress/addressFormat", value="modbus", value_type="baja:Simple",
  simple_type="modbusCore:AddressFormatEnum")`, then `slot="dataAddress/address"`
  (`baja:String`).
- `n4_add_history(points, history_name, interval_ms)` adds one interval history
  extension per point (1 to 50), created already configured (`historyName`,
  `interval`, `enabled`, default true) in one batch under one confirmation token.
  The extension type follows the point type, read from the station's type registry
  (a numeric, boolean, enum or string control point gets `NumericInterval`,
  `BooleanInterval`, `EnumInterval` or `StringInterval`), and so does the default
  `ext_name`; an `ext_type` that does not fit the point is refused at the dry run,
  naming the one that does. It refuses a point that already has a child named
  `ext_name` and, when the pattern only uses `%name%` / `%parent...name%` tokens, a
  history id (`/<station>/<history name>`) that would repeat across the batch or
  that an extension on the station already holds (one BQL read of every
  `history:HistoryExt`, so the stored ids of the extensions the tool can read): such an extension would sit in
  fault "Duplicate history id". The station's own test is narrower: it faults only when the id exists and its
  recorded source resolves to another component. An orphaned id (a history whose extension or point was removed;
  the records stay on the station) is therefore not refused by the tool, which cannot see it, and the plan has no
  note for it: an enabled new extension that resolves the id adopts the history and appends after its last record,
  and one with another record type or interval makes the station rename the old data `<name>_cfg0` and start a
  new history. `[CERT]` history-rt `BHistoryExt.java:595-633`, `HistoryDatabaseConnection.java:194-222`, 4.14.0.162
  code read, identical on 4.15.6.20 by bytecode; not run on a station (block 1485 sections 1485.5 and 1485.7 row 8).
  The inverse removes every extension; the read-back compares each one,
  including its history id and an empty fault cause.
  `mode=cov` adds a change-of-value extension instead (`NumericCov`,
  `BooleanCov`, ...): it records each change of the point value, has no interval
  and refuses `interval_ms`. `capacity` sets the history capacity in records (the
  oldest roll off when full; 20160 is 7 days at 30 s) or `"unlimited"`, by a set
  op on `<ext_name>/historyConfig/capacity` (`history:Capacity`, encoded `1:<records>`
  or `0:0`) right after each add in the same batch: `historyConfig` is a component,
  which a station refuses inside an add body. Without it the extension default
  stays (500 records, Roll). The plan notes how long the capacity lasts at the
  requested interval (a change-of-value history lasts as long as its changes take),
  and the read-back checks the capacity when one was asked. `full_policy` (`roll`,
  the default, drops the oldest record when the capacity is reached; `stop` stops
  recording) is a second set op on `<ext_name>/historyConfig/fullPolicy`
  (`history:FullPolicy`). `change_tolerance` (a number of at least 0, in the point's
  units) sets `changeTolerance` of a `NumericCov` extension in its add body: a change
  smaller than it records nothing. It is refused for mode interval, for an `ext_type`
  other than `history:NumericCovHistoryExt` and for a point that is not numeric,
  naming the point. One call covers every point that shares these settings (three
  COV histories with a 0.5 A tolerance and 50000 records: one dry run, one token).
  A station failure at op k stops the batch: the ops before it stand and the batch is
  journaled in-doubt; the error names the inverse of the sent ops, which you apply by
  hand (`n4_rollback` refuses in-doubt batches), and marks op k as in doubt.
- `n4_add_alarm(points)` adds one alarm extension per point (1 to 50), configured,
  in one batch under one confirmation token. See "Alarm extension recipe" below.
- `n4_copy_component(parent_ord, name, new_names)` adds the configuration of one
  child again under each new name (1 to 30) in one batch under one confirmation
  token: type, plain slots and child components up to 6 levels deep (a Modbus
  device down to its point addresses). Runtime slots are left out by their flags, read
  from the station's type definitions through the registry channel: a frozen slot
  declared readonly, transient or default-on-clone (`r`, `t`, `d`) or made transient,
  and a dynamic slot flagged transient or remove-on-clone (`t`, `R`). Flags an
  integrator set otherwise travel with the copy. A Status `out` travels only when the
  parent's type declares it without `r` or `t`: a constant block's configured value
  (`kitControl:NumericConst` and its Boolean, Enum and String siblings) is copied, a
  computed output (a writable's `out`, declared `rtso`) is not. The plan notes list each slot left
  out with its flags and call out a readonly slot holding a non-default value.
  Links are not copied either; the plan counts the links left behind, and a deeper
  source is refused, as is a station whose type definitions cannot be read. A Modbus
  device allows one writable point per register address: a copy of a writable Modbus
  point keeps its source's address, and the station resets it to `Hex:-1` (log
  "Duplicate Writable point for register address", `BModbusClientProxyExt`), even when
  the address is set again afterwards. `copies` gives each such copy its own address
  inside the same add: `copies=[{"name": "M10", "data_address": "40010"}]`, with an
  optional `address_format` (`hex`, `decimal`, `modbus`; default the source's). The plan
  notes every copy that would share a register with its source or an earlier copy, and
  the read-back of such a copy names that cause next to its differences. A read-only
  point (`control:NumericPoint`) is not subject to the rule. Change what else differs
  per copy afterwards (e.g. `deviceAddress` with `n4_set_slot`). The
  inverse removes every copy under its assigned name; the read-back loads each copy
  and compares its whole configured subtree with the plan, listing the paths that differ.
  The plan also notes every writable point (the source or one inside it) whose `fallback`
  is not null: the fallback is the output when no priority input is set, so each copy
  commands its device with it on first communication. A note, never a refusal.
  A history extension inside the copy (a `*HistoryExt` type) arrives disabled with no id:
  `enabled` and `historyConfig/id` are default-on-clone, which a copy skips, so nothing
  collides at the copy. The plan says so per extension. When it is enabled, a copy whose
  `historyName` resolves to an id another extension already holds is faulted
  `Duplicate history id` and records nothing; the plan flags it as `will_collide: /<station>/<name>`
  and names the extension that holds it. A literal `historyName` (no `%`) is flagged on its
  own: it resolves the same id on every copy. The id is resolved from the ORD alone, as
  `n4_add_history` does (other tokens are noted as not checked). The check costs one extra
  BQL read of every `history:HistoryExt` (the `n4_add_history` read), made only when the copy holds a
  history extension; a read that fails is a note, not a refusal. The plan cannot see an orphaned
  history of that id (enabling would adopt it). Read-only: no token change, nothing journaled.
  A station whose `enabled` slot is not default-on-clone gets a note that the copy carries its
  `enabled` value instead. Not shown yet: whether the station's add keeps the extension disabled
  (lab check, gap B1485-G3).
- `n4_apply(parent_ord, golden, rows)` applies a golden deployed template instance to a
  table of 1 to 30 rows `{name, configs: {<config slot>: <value>}}` (the bulk-sheet
  columns): each row copies `golden` (a child of `parent_ord` whose child `templateConfig`
  is a `template:TemplateConfig`) under its name and sets the row's configs on the copy's
  `templateConfig`, in one batch under one confirmation token. A deployed instance's
  `ConfigBinding` names its target by handle (`targetOrd` `h:758` in a shipped
  `template.bog`) and a plain copy keeps that value, so a config set on the copy would
  change the golden. The plan rewrites every binding's `targetOrd` in each row's add body
  to the slot ORD of the matching component inside that copy
  (`station:|slot:<parent>/<row>/<path>`), so no binding of a copy points at the golden. The
  copy is `n4_copy_component`'s (configured body, runtime slots left out by flags, 6 levels,
  licence check; links are not copied). The configs follow as one `set` op per row and
  config, typed from the golden's config slot (`baja:Double`, `Boolean`, `String`,
  `Integer`, `Format`, `RelTime`, or any other simple as its encoded string; a Status or
  struct slot is refused): the station propagates a `templateConfig` slot to its binding's
  target only outside the decoding of an add, so the add alone would leave the targets at
  their golden values. Refused: a missing golden, one with no `templateConfig` of that
  type, a row name taken or repeated, 0 or more than 30 rows, a config naming no config
  slot (a slot some binding names as `sourceSlot`), a value that does not fit the slot
  type, a configured slot bound to `#Name`/`#DisplayName` (use `n4_rename_component`) and a
  binding whose `targetOrd` is not a handle found inside the golden. The inverse removes
  every copy. The read-back reports per row `{name, configs: {slot: {requested, observed,
  target_observed}}, verdict}` (the copy exists, every binding holds its planned slot ORD,
  the config slot and its target hold the value) and `golden_unchanged`, whether the
  golden's own bound targets still hold what they held at the plan; any failure is a
  `mismatch`. A later rename of a copy's components breaks its bindings.
- `n4_replicate_points(source_parent_ord, points, targets)` copies M points of one parent
  (a device's points folder) onto N target parents (other devices' points folders): N x M
  adds in one batch under one confirmation token (at most 200), each the body
  `n4_copy_component` would add (address and `dataType` kept). Per target,
  `copies=[{"point": "Setpoint", "new_name": "SP", "data_address": "40010",
  "address_format": "modbus"}]` overrides one point's name and/or address in the same add.
  Each add spends one `--max-writes` write: a replication of N adds needs N
  `write_budget.remaining` or it is refused before any token; its `n4_rollback` is outside the
  budget, so it runs even when the replication spent the last write.
  Two targets that differ only by a trailing `/` are one target (refused). A failure at add k
  leaves the batch in doubt; its `n4_rollback` then removes only the copies the station accepted
  (by the name its reply assigned) that the read-back finds with the type the batch added, and
  keeps the others with a per-copy verdict in the plan notes and in `observed.copies`: `found`
  (removed; it reads back `removed` or `still_present`), `gone` (no longer there), `changed`
  (another type now holds the name), `later_work` (a later journaled batch wrote under it:
  roll that one back first), `unverified` (add k: it may or may not have been applied, so
  a component under its name is never removed blindly) and `not_sent` (after add k). A rollback
  that keeps a copy is `partial`; one with no copy found as added is refused. A child that
  already exists under a target with a copy's name is refused. The plan notes writable Modbus
  copies that would share a register on one device (the station resets the later one to
  `Hex:-1`): with a writable Modbus point already on the target (each target is read once, four
  levels deep), with another copy, or with a source point on its own device; and writable points
  with a non-null fallback, as `n4_copy_component` does. The read-back compares every copy with the plan; the
  inverse removes every copy. History extensions in a copied point are noted as in
  `n4_copy_component` (arrive disabled with no id; `will_collide` when the id a copy would
  resolve in its target folder is held by another extension, one read for the whole plan).
  A client B field job replicated 112 points with 630 calls
  in 39 minutes and ran out of budget; this is one dry run and one execution.
- `n4_deploy_template(template_file, parent_ord, name?, settings?)` deploys a component
  template (`.ntpl`, a file on the machine the server runs on) under `parent_ord` in one
  add op, client-side as Workbench does (the station's TemplateService has no deploy
  action). The template component (the first child of `template.bog`'s root folder) is
  added with the template's settings filled: `settings` maps each exposed setting of the
  manifest to a value (`num`, `bool` or `str`; a `num` is checked against the manifest's
  `min`/`max`). A setting writes the slot its manifest `slotPath` names, or the target of
  the template configuration's ConfigBinding for it; a setting not given keeps the
  template's value; a required setting the template leaves empty must be given; an
  unknown setting, the configuration's own metadata (`uID`, `version`...), a station or
  application template and a type the station's registry does not describe (its module
  is missing) are refused before a token. The dry run also compares the manifest's
  `<dependencies>` with the station's loaded modules (spy `sysManagers/moduleManager`)
  and refuses the deploy naming each module the station does not have (a bare module
  name is met by any of its parts); a lower installed version is a plan note, and a
  module page the station refuses leaves the dependencies unchecked, said in a note. The dry run notes the template (title,
  version, vendor, id), the manifest dependencies, each setting with its value, source
  and slot (warning when a Status slot it writes stays null), and everything not
  carried: the template configuration (its bindings name template handles, which would
  point at unrelated station components, so the deployed component is not linked to its
  template), links inside the template (create them with `n4_create_link`), ORD values
  naming a template handle, passwords, slot facets (`x`) and categories (`c`). A
  template of more than 5,000 properties is refused. The read-back loads the deployed
  component and checks every planned node (type, value, flags; a slot the station omits
  must equal its declared default); the inverse removes it under its assigned name.

Destructive tools use the same pipeline:

- `n4_remove_component(parent_ord, name, compact?)` removes a child and its subtree.
  `compact: true` makes the dry run reply `plan.inverse_summary` (`components`, `links_inside`,
  `unlinked_inputs`, `outgoing_links`, `inverse_ops`) in place of the snapshot in `plan.inverse`
  (about 4k tokens per component); `plan_hash` and the journaled inverse are the same, so the token and
  `n4_rollback` do not change. Repeat `compact` on the executing call, like any argument. The plan
  snapshots the subtree to depth 3 (type, plain slots, `wsAnnotation`, and the links
  whose target is inside it) as data; it is the recorded inverse. A Status `out` is
  kept by the same rule as a copy (a constant block's configured value, read from the
  station's type definitions; left out when they cannot be read), and the rollback's
  read-back compares each `out` the snapshot carries. Re-creation is
  limited to that snapshot and is not a full restore: deeper levels, runtime state
  and links coming from outside the subtree are not recreated (the plan says so).
  The plan loads one level deeper to see what the cut drops: anything there is listed in
  `snapshot_truncated: {depth, paths}` (first 20 paths, with the exact count in the note),
  also in the execution reply.
  The dry run also scans for links from the subtree into components outside it (a
  link is stored on its target, so the subtree load cannot see them): by default it
  scans the `--write-scope` prefix that holds `parent_ord` to depth 6, and
  `link_scan_ord` (equal to or under that prefix; any other root refuses) narrows it; a
  root holding more than 100000 nodes to depth 6 refuses as too large to scan and asks for a
  narrower `link_scan_ord` (the scan is never skipped). A link whose target is inside the
  removed component is internal at any depth. Links stored outside the
  scanned root are not detected, and the note names the root (a link outside a narrowed
  root is broken by the remove and not restored by its rollback; a link whose source sits
  more than 3 levels below the removed component, past its snapshot, is not matched either).
  When the scan finds any,
  the dry run refuses and lists each one (`target (target_slot <- source_slot)`);
  repeat it with `acknowledge_links: true` to remove anyway, and the plan lists them in
  `outgoing_links_broken`: each entry carries `target_slot_flags_fan_in` (whether the target
  slot has the Fan In flag) and `other_links_into_slot` (name, source ORD and source slot of
  each other link stored on that target for the same slot whose source is not in the removed
  subtree, `[]` when there is none; a source outside the loaded scan root stays the `h:<handle>`
  ORD the link stores). The plan notes say, in one fixed sentence: "the target slot returns to
  its declared default when its link is removed; a link that stays does not write it again
  until its own source changes". When `other_links_into_slot` is not empty that sentence
  comes as a `WARN:` line naming the surviving sources (the refusal text lists them too).
  Removing a link component itself (its parent is the target) gets the same sentence or
  WARN, read from a two-level load of the target. Notes only: the refusal rule, the token and
  the inverse are unchanged, and `compact: true` adds `outgoing_links_fan_in` and
  `outgoing_links_with_other_links` (counts) to `plan.inverse_summary` without changing
  `plan_hash`. The sentence is from the station code (`BLink.deactivate`, a frozen target
  property goes to its default; the other links of the slot are not consulted); the live
  check on a lab station (remove a source component, not the link, that feeds one of two
  links into a Fan In slot, then read the target) has NOT been run yet, so for a removed
  source subtree the sentence is inferred, not observed. The inverse records each one as an `outgoing_link` (target
  ORD and handle, target slot, source path inside the component, source slot), and
  `n4_rollback` re-creates it after the component (both ends in today's write scope,
  else the rollback refuses; a target that is gone or was replaced is not linked). Its
  read-back looks for each such link on its target, from the restored source with the
  recorded slots, and reports `outgoing_links: {restored, missing}`; any missing one
  makes the verdict `mismatch`.
- `n4_rollback(batch_id, chain?)` plans the inverse recorded in the journal as a new batch
  (`rollback_of` points to the original). It is outside `--max-writes`, like the save: it runs
  with the budget spent and spends no write, nested components and links included
  (`write_budget.rollback_counts: false`). It refuses an unknown batch, one already
  rolled back, a rollback itself, an `in-doubt` batch (it shows the journaled
  intent so a human decides; an in-doubt `n4_replicate_points` batch whose failed add is journaled
  is the exception: see that tool), a `refused` batch (the station applied nothing, so
  there is nothing to roll back), a `not-sent` batch and a batch from another station. A refused
  rollback does not count as an earlier rollback. Two servers that share a `--state-dir`
  never both roll back one batch: the executing call (`dry_run: false`) first claims it, and
  while another process holds that claim the call is refused (`a rollback of batch <id> is
  already running (claimed by pid <n>, since <time>)`) with nothing sent. The claim is a
  kernel lock (`flock`) on `<state-dir>/rollback-<batch_id>.lock`, held until the write has ended
  and is journaled, also past the reply budget. The kernel drops it when its process ends, so a
  server that crashed or was killed never blocks a later rollback; the `.lock`
  files stay, and you do not need to delete them. The current
  `--write-scope` is enforced on every ORD the batch touched, and each recorded
  handle must still belong to its ORD. Before a remove or rename it checks that the name still holds what the
  batch made (a component by its handle; a slot without a handle by its type, and for a link or relation also by its
  source and its slots or id) and otherwise refuses the whole rollback, names the path and changes nothing. No value is
  compared or journaled for this: a tag, property or component edited since the batch is still removed or renamed back.
  A component that was removed and then restored by a rollback has a new handle, so undoing its creation (or a link
  from it) is refused: if it is the one you mean, use `n4_remove_component` (`n4_set_tags` for a tag) or
  `n4_rename_component`. When the identity cannot be read at the write, the write's reply says so in `warnings` and
  its rollback acts by name; a write that stopped halfway (in doubt) gives no such warning. A batch journaled without identities is rolled back by
  name and the dry run and reply list `identity_not_recorded`. The station can give a removed component's handle
  out again after a restart, which this check cannot tell apart. A removal records the flags of the slots it takes
  (`slot_flags`, those of links and their slots included, so a change to one of them after the dry run refuses the
  token), but its rollback sets none: after the re-add, each recorded flag the component does not hold is
  listed in `flags_not_restored` (`path`, `flags`) and the verdict is `partial`. Set those again by hand in
  Workbench. A default flag comes back with the re-add and is not listed. Before restoring a slot or fallback it reads
  the slot and refuses when it no longer holds what the batch wrote (a later change is
  never overwritten; restore it by hand with `n4_set_slot`). The flags an
  `n4_set_flags` batch set are checked the same way and restored by a set-flags op,
  verified by reading the slot back. The rollback of an `n4_create_component` batch
  removes the component with everything under it, so it refuses when that would
  destroy later work: a later batch (not itself rolled back) whose targets are the
  component or under it, or a link or child component on it that its create did not
  make (a Workbench edit no journal records; a frozen slot its type declares does not
  count). The refusal names the component, each later batch (`batch_id (tool)`,
  newest first) and each extra child or link: roll the later batches back first,
  newest first, and remove by hand what no batch made; to drop it all instead,
  `n4_remove_component` it (its snapshot keeps an inverse), or pass `chain: true` (below).
  The live check reads the
  component's direct children only: a hand edit deeper down is not seen.
  `chain: true` removes a created component that later batches wrote under in one step, under one token:
  the dry run's plan note names those batches newest first (`batch_id (tool)`) and the remove takes them with
  the component. They are not rolled back one by one and stay in the journal as they were; a later
  `n4_rollback` of one of them is refused because its component is gone. It still refuses a later batch
  that also wrote outside the created component (name it and roll it back first) and a child or link no
  batch made; a link on the component counts as made only when a later `n4_create_link` batch made that link
  (by its name), so a link added by hand beside it is still refused. Repeat `chain` on the executing call; on a
  batch that is not a create, or on a create of several components, it changes nothing and a note says so.
  Once a `chain: true` rollback is verified, the batches it removed (those journaled between the create and the
  rollback that wrote only under the created component, on the same station) no longer count as later work: a
  later plain `n4_rollback` of an ancestor create does not refuse on them.
  Inverses: remove a created
  component or link, restore a slot, its flags or a fallback, re-create a removed component from its
  snapshot (links only when both ends exist; the reply reports
  `relinks: {restored, skipped}`; the outgoing links a remove recorded are re-created
  too, see `n4_remove_component`). A frozen child (e.g. a writable's `proxyExt`, an
  alarm extension's `offnormalAlgorithm`) is never re-added. When the station's type
  contracts (registry channel) declare it, the dry run puts `frozen_config` on its
  component spec (so the token covers it): after its parent's add, a set op swaps the
  captured type in (as `n4_add_alarm` does) and set ops write the captured configuration
  slots the fresh child does not already hold, e.g. `highLimit`/`lowLimit`; readonly,
  transient and `status` slots are never written; transient and `status` slots are not
  compared (`ignored`), while a readonly slot that differs stays listed. The
  read-back compares it with the snapshot and lists any difference in
  `frozen_config_not_restored`, with the station's reason in `refused` for a value it
  refused; without contracts nothing is written. What the remove's snapshot did not
  capture (below depth 3, `snapshot_truncated`: e.g. an out-of-range algorithm's
  `limitEnable/highLimitEnable`) cannot come back: such a child stays listed and the
  operator re-enters it. A link-driven input whose link is not
  re-created (an end is missing, or its source was outside the removed subtree) is
  listed in `link_inputs_not_restored` with the value captured when the confirmed
  remove ran (the dry run previews it as `link_input_values`, outside the
  confirmation hash, because a link keeps changing it). Either
  list makes the verdict `partial`, never `verified`. A frozen child the read-back
  could not load is listed with `readback_error` (no `missing`) and makes the verdict
  `unverified`: a read error proves neither loss nor restore.
- `n4_save_station` invokes `save` on the root. The BOX reply to `save` is `null`
  and proves nothing, so with `--station-home NAME=PATH` (directory holding
  `config.bog`, repeatable) the tool compares mtime and sha256 before and after,
  polling up to 30 s, and returns `persisted: true|false|unknown` plus the
  `evidence`. A `config.bog` that is unreadable right after the save is read once
  more after 1 s; `evidence.retry` records it. That case belongs to a PC host: the
  station writes `config.bog.working`, syncs it, and renames it over `config.bog`;
  with a backup count above 0 (the PC default is 3 copies) it first moves the old
  file to its backup, so `config.bog` can be absent for a moment and the 1 s retry
  covers it. With a backup count of 0 (the JACE-8000 and JACE-9000 default) no copy
  is kept and the old file is not moved: the rename replaces it, and a cut mid-save
  leaves either the old file or the new one. Without a station home the station's
  own save job is the proof (the file servlet never serves `.bog` files): the tool
  lists the `baja:StationSaveJob` children of `Services/JobService` before the save
  and polls them after it; a new job that ends `success` gives `persisted: true`,
  `failed` or `canceled` gives `false`, and no new job, a job still running at the
  timeout or an unreadable JobService gives `unknown` with a `hint` that says why
  (`evidence.route` is `station save job`, `evidence.job` the job). The items of the
  new job are read as well (its log: a title and a state each), because a job can end
  `success` while one step, an encoding or the rename, failed: a failed item is
  only an item of the log. Any item in state `Failed` gives `persisted: false`,
  verdict `mismatch`, and `evidence.failed_steps` lists them as `[{title, state}]`
  (also on a job that ended `failed`, and also with a station home, where the job is
  looked for next to the `config.bog` check). A job whose log cannot be read gives
  `persisted: unknown` with the reason in `evidence.hint`; a clean log changes
  nothing. With a station home, a JobService that cannot be read or shows no new job
  leaves the file proof as it was. A station that is
  already saving skips the new save, and a restart clears the jobs. It needs at least
  one `--write-scope` like every write.
  `backup: true` is the backup before a destructive batch, in the same call: after the
  save the station directory (`--station-home`) is zipped to
  `<state-dir>/backups/<station>-<UTC time>.zip` (0600, never over an existing file)
  without what the BackupService leaves out of its backups by default (files
  `*.hdb`, `*.adb`, `*.lock`, `*backup*`, `console.*`, `config.bog.b*`,
  `config_backup*`; the `history`, `alarm` and `webFileCache` directories of the
  station home; a site may have changed its station's lists; a station home given as a
  symbolic link is resolved, links inside it are listed, not followed; a directory
  without `config.bog` is refused). The reply's `backup` gives
  `path`, `files`, `bytes`, `sha256`, `excluded_files`, `excluded_dirs` and the rules,
  or `{error}` when the zip failed: the save stands and the verdict is `mismatch`
  (the backup asked for does not exist). Without a station home the dry
  run refuses it. The zip is a copy of the files on disk, not the `.dist` Workbench's
  Backup Station streams through Fox or the platform; it serves stations whose
  directory this machine can read (a local or mounted station), not a remote JACE.
  The refusal names the scripted route for a station the platform daemon manages:
  `build-n4-module-kit/toolbelt/station-pull.sh --station <name> --dest <empty dir>`
  copies the station through the platform with every file CRC-checked and zips it;
  Workbench's Backup Station stays the fallback for a station the daemon does not manage.
- `n4_ack_alarm(uuids, notes)` acknowledges 1 to 100 alarm records by uuid (as
  `n4_read_alarms` returns them) with one call on the station's alarm channel:
  `ackAlarms` with body `{ids: [<uuid>...], notes?}` (box-rt `BAlarmChannel.ackAlarms`;
  the station sets the acking user, ackTime and ackState `ackPending`, updates the alarm
  database and routes the ack). The plan's op is `{channel: "alarm", key: "ackAlarms",
  body}`, journaled like any op; the engine sends only the channel ops of its allow-list
  (`alarm` `ackAlarms`, `addNoteToAlarms` and `forceClear`, `history` `deleteHistories`) and refuses any other before sending. The dry run reads the records with
  `alarm:|bql:select uuid, ackState, user, source where (uuid = '<u>' or ...)` and the same with
  `ackState = 'unacked' and` (the state compared by its tag, never by localized text), and
  refuses, naming them, a uuid with no record, a record whose source is outside the write
  scope (the source, stored as `local:|station:|slot:/...` or `slot:/...`, is checked as
  `station:|slot:/...` by the same `--write-scope` check every write uses; a source in any
  other form, holding several ORDs (`; ` or newline separated), whitespace, a `..` segment or a
  chained view, is refused as not a slot path, never assumed in scope) and a record already acknowledged or ack
  pending; a malformed or repeated uuid is refused before any read. The read-back repeats
  both reads: `verified` when no record is still unacked and each has a user; `mismatch`
  when one stayed unacked or the station's reply, the list of alarm classes the user may not
  acknowledge (operatorWrite on the class), is not empty
  (`observed.permission_failed_classes`, the raw text the station reports, which is the class's display name,
  e.g. `Default Alarm Class`; `observed.permission_failed_class_slots` lists `{class, as_reported}` per entry with the
  slot name `alarm_class` takes, e.g. `defaultAlarmClass`, or `null` when no single class matches, read from the
  station only when a class was refused). An acknowledgement cannot be undone: the plan has
  no inverse and `n4_rollback` cannot reverse it. It needs at least one `--write-scope`.
  Permissions, live on 4.14.0.162 with an operator-only user (#986 D18): operatorWrite on the
  record's alarm class is enough to acknowledge (no admin write on the class, no write on the
  AlarmService); a class the user may only read is refused and named in
  `permission_failed_classes`. The record reads need operatorRead on the alarm database
  (`alarm:`), which sits in the default category (`User`, index 1): a `CategoryService`
  `ordMap` line `alarm:=<n>` did not move it, and without that read every read answers HTTP 404
  (the web layer's answer when no view passes the user's permissions), so the dry run stops.
- `n4_ack_alarm(select, notes)` chooses the records by a selection instead of uuids (give
  exactly one of `uuids` or `select`): `select: {source?, alarm_class?, before?, max?}`, at
  least one of the first three. `source` is a component ORD (`station:|slot:/a`, `slot:/a` or
  `local:|station:|slot:/a`) matching the record source and everything below it in both
  stored spellings; `alarm_class` a class name; `before` a BAbsTime or a span back from now
  (`24h`) selecting records at or before it; `max` 1 to 100 (default 100). The dry run reads
  only unacknowledged records with the records query and where clause `n4_read_alarms` uses
  (`bql.AlarmWhere`, every value checked on its BQL-decoded form, so no quote, wildcard or `|`
  of the caller reaches the station), newest first, and returns them in
  `plan.selection.records` as `{uuid, source, alarm_class, timestamp}` with `matched` (one
  `select count(*)`) and `truncated` (more matched than `max`). Every resolved record then
  goes through the uuid checks above (scope, already acknowledged). The resolved uuids are
  the op's `ids` and the selection report joins the hashed plan, so the token authorizes that
  exact list; the execution re-plans from the list its dry run resolved (held per session and
  exact arguments) and never runs the selection again: an alarm raised after the dry run is
  left alone, and an execution without its dry run is refused. A selection that matches
  nothing answers `{dry_run: true, selection, note}` with no token.

- `n4_alarm_note(uuids, notes)` adds one note to each of 1 to 100 alarm records by uuid (as
  `n4_read_alarms` returns them) with one call on the alarm channel: `addNoteToAlarms` with body
  `{ids: [<uuid>...], notes, a: false}`, the body the stock client's `AlarmSpace.addNoteToAlarms` sends
  (bajaScript `AlarmSpace.js:301-306`, `comm.js:1202-1205`). Station side (box-rt `BAlarmChannel`
  `addNoteToAlarms`, decompiled 4.14.0.162, lines 649-681): for each record it puts `## <time> - <user> ##`, a
  newline, the note and a blank line before the `notes` key of the record's alarmData (newest first; the live
  station shows `notes=## <date> - API ##<text>`), then routes the record to its recipients and its source again
  (`routeAlarm`, `doRouteToSource`), so a console or email recipient may see the record once more. An empty note is
  silently skipped by the station, so `notes` must be a non-empty string of at most 1000 characters. The dry run
  reads `select uuid, source, alarmData.notes` for the records and refuses, naming them, a uuid with no record and a
  record whose source is outside the write scope or not a slot path (the `n4_ack_alarm` rules); a malformed,
  repeated, empty or more-than-100 uuid list is refused before any read. It needs operatorWrite on each record's
  alarm class; a class the user may not write is named in `observed.permission_failed_classes` (the station skips
  it; its display name, with `observed.permission_failed_class_slots` giving the slot name per entry, `null` when none
  matches) and makes the verdict `mismatch`. The read-back re-reads `alarmData.notes`: `verified` when every record holds the
  note once more than before the call (the CSV read drops newlines, so a multi-line note is compared without them),
  `mismatch` when one does not. A note cannot be removed: the plan has no inverse and `n4_rollback` cannot reverse
  it. It needs at least one `--write-scope`. To send a new alarm class to a recipient (console, email) use the link
  recipe in the alarm-class paragraph above ("Creating an alarm class has no dedicated tool": `n4_create_link` from
  the class's `alarm` topic to the recipient's `routeAlarm`, once per console or email recipient). The argument encoding is read from source and not yet proven live: run the sequence in the
  changelog before relying on it. [ev: retro lab-415-alarms-and-kit-module Δ8]
- `n4_alarm_force_clear(uuids)` force-clears 1 to 100 alarm records by uuid with one call on the alarm channel:
  `forceClear` with body `{ids: [<uuid>...]}` (`comm.js:1216-1219`). Station side (`BAlarmChannel.forceClear`, lines
  683-715): the call needs adminWrite, not operatorWrite, on each record's alarm class (`process`, lines 927-930);
  each record is set to sourceState `normal` and ackState `acked`, gets the alarmData key `forceCleared` = the
  connected user, an ackTime and a normalTime when it had none and a new lastUpdate, is routed (the alarm
  database updates the same record: it is kept, now closed) and sent to its source, and the station audits it
  (`doAuditForceClear`). The source component is not touched: a condition that still holds raises a new alarm. The
  dry run reads `select uuid, source, sourceState.encodeToString, ackState.encodeToString, alarmData.forceCleared`
  (the tags, never localized text) and refuses, naming them, a uuid with no record, a source outside the write scope
  or not a slot path, and a record already normal and acked (nothing to clear). The read-back re-reads the records:
  `verified` when each is normal and acked and the station named no refused class
  (`observed.permission_failed_classes`, display names, and `observed.permission_failed_class_slots`, the slot name per
  entry or `null`; `observed.records[].force_cleared_by` shows the marker); `mismatch` when
  one is not, or is gone (the station keeps the record). A force clear cannot be undone: no inverse, and the tool is in
  the destructive class (`destructiveHint`; `n4call` needs `--allow-destructive`). The encoding is source-derived
  and not yet proven live. [ev: retro lab-415-alarms-and-kit-module Δ8]
- `n4_alarm_ext_enable(ords, enabled)` enables or disables the toOffnormal transition of 1 to 50 alarm extensions
  in one call of the AlarmService action `enableToOffnormal` (`enabled: true`) or `disableToOffnormal` (`false`),
  both hidden actions taking a `BVector` of `BOrd`s and returning a job's ORD (alarm-rt `BAlarmService.java:118-129`,
  `252-258`; box `invokeAction` reaches them like any action). The argument is a `baja:Vector` whose properties
  `o0`, `o1`, ... are `baja:Ord` values `station:|slot:/path`, as the Workbench Alarm Extension Manager builds it
  (alarm-wb `BAlarmExtManager.java:218-258`); the op is `{ssc: invokeAction, arg: {h: <AlarmService handle>,
  a: <action>, b: <vector>}}`. The station runs a background `BAlarmExtStatusJob` (`BAlarmService.java:666-672`,
  `BAlarmExtStatusJob.java:63-81`): for each ORD it resolves the extension and sets `alarmEnable` to its bits with
  bit 1 (toOffnormal, `BAlarmTransitionBits.java:72`) set or cleared; an ORD that fails is logged in the job and the
  others go on. Disabling also returns an extension in offnormal to normal (`BAlarmSourceExt.java:761`). Every ORD is
  under the write scope (the AlarmService itself is not written, only the extensions named); the dry run loads each
  one, refuses an ORD that cannot be loaded or whose type the registry says is no `alarm:AlarmSourceExt`, leaves out
  of the call the extensions that already have the wanted state (named in a note; when none changes the dry run says so
  and issues no token) and reads each `alarmEnable` (hex mask, a slot left out is at its default `f`). The read-back
  polls each `alarmEnable` until every toOffnormal bit is as wanted or the poll timeout (the save's, 30 s) passes:
  `verified` or `mismatch` with `observed.not_as_requested`. The inverse is the opposite call on the extensions
  that changed; `n4_rollback` replays only sync ops, so undo it by calling the tool with the opposite `enabled` on the
  same ords. The encoding is source-derived and not yet proven live. [ev: retro lab-415-alarms-and-kit-module Δ8]

- `n4_remove_history(history_id, acknowledge_data_loss, allow_enabled_extension?)` deletes one
  history and every record in it through the station's history channel (`deleteHistories`,
  body `["history:<id>"]`, box-rt `BHistoryChannel`; no component action deletes a history). It
  has no inverse and `n4_rollback` cannot bring the records back. Planning needs
  `acknowledge_data_loss: true` and the full `/<station>/<name>` id. The dry run lists the record
  count and the extensions recording into the history, found with `select slotPath, enabled,
  historyConfig.id from history:HistoryExt`, and refuses a history no extension records into (its
  write scope cannot be proven), an extension outside the write scope, and an enabled extension
  unless `allow_enabled_extension: true` (it would start a new, empty history at its next
  record): disable the extension first. The read-back is `verified` only on the station's HTTP
  404 for the history, `mismatch` when it still reads and `unverified` on any other answer.
  `clearAllRecords` and `clearOldRecords` of the same channel stay refused. [ev: issue #992]

### Links between unlike types

`n4_create_link` sends one `checkLinks` call (`writeops/link.go:45`) and the station decides which kind of link it
stores. Observed on one bench of a lab station, Niagara 4.14.0.162, 2026-11-30 (block 1468 section 1468.2 and its
note of pass 32; `[CERT-live]`): the `out` of a numeric writable linked to `in10` of a boolean writable and to
`in10` of an enumerated writable, with the value and status set through the source's `fallback` and `in10` read by
BQL right after the write. The two links were stored as `baja:ConversionLink` (the BQL type); a numeric-to-numeric
link to a kitControl Add object was stored as a plain `Link`. Both targets are status slots (`StatusBoolean`,
`StatusEnum`); what follows is not said of any other target type or of any other version.

| Source value and status | Boolean target `in10` | Enumerated target `in10` | Evidence |
|---|---|---|---|
| 11 `{ok}` | `true {ok}` | `11 {ok}` | `[CERT-live]` 4.14.0.162, one bench |
| 3.99 `{ok}` | `true` | `3` (truncated, not rounded) | `[CERT-live]` 4.14.0.162, one bench |
| 0 `{ok}` | `false` | `0` | `[CERT-live]` 4.14.0.162, one bench |
| -1 `{ok}` | `true` | `-1` (accepted, no range check) | `[CERT-live]` 4.14.0.162, one bench |
| 2147484000 `{ok}` | `true` | `2147483647` (the int maximum) | `[CERT-live]` 4.14.0.162, one bench |
| 5 `{null}` | `- {null}` | `- {null}` | `[CERT-live]` 4.14.0.162, one bench |
| 7 `{fault}` | `true {fault}` | `7 {fault}` | `[CERT-live]` 4.14.0.162, one bench |
| 9 `{down}` | `true {down}` | `9 {down}` | `[CERT-live]` 4.14.0.162, one bench |

What the rows show, for these two status targets:

- A fraction is truncated, not rounded: 3.99 gave 3. Only a positive fraction was tried; truncation toward zero for a
  negative one is the `(int)` cast of the converter (`BStatusNumericToStatusEnum.java:35-36`, `[CERT]` code) and was
  not observed.
- A number above the int range saturates at the int maximum on the enumerated target (2147484000 gave 2147483647).
  The lower bound was not tried beyond -1, which was accepted unchanged.
- The boolean target read 0 as false and 3.99, -1 and 11 as true.
- The status travels with the converted value: `{null}`, `{fault}` and `{down}` each arrived on both targets, with
  the value for fault and down.
- A writable skips every input level whose status is not valid, not only a null one: with `in10` at `{null}`,
  `{fault}` or `{down}` the outputs fell to the fallback (`- {null}` at the default level). `out` follows `in10` one
  cycle later (3.99 written: `in10` 3 at once, `out` still 11). The code is `if (in.getStatus().isValid())`
  (control-rt `WritableSupport.java:150`, `[CERT]`).

Not observed, so open checks and not facts:

- NaN: `n4_set_slot` refuses a non-finite value for a `baja:StatusNumeric`, so no converter received one. `[INFER]`
  from a cast probe: 0 on an enumerated target and `true` on a boolean one.
- A plain (simple) Integer, Long, Float, Double, Boolean or String target. `[INFER]` from the code: such a converter
  tests only `getStatus().isNull()`, so a `{fault}` or `{down}` source would deliver its value without its status
  (`BStatusNumericToNumber.java:37`, `BStatusNumericToBoolean.java:49`, `BStatusNumericToString.java:51`, converters
  module, block 1468 section 1468.2). No run on a station.
- Float overflow to infinity, and the lower bound of the ordinal beyond -1.
- A station other than 4.14.0.162.

From the tool's own code, not run on a station: the dry run's refusal of an identical link and the recovery after
an ambiguous reply list the target's children of type `baja:Link` only (`writeops/link.go:51-60`), so a conversion
link already on the target is not among them. A check for converters that strip status is proposed in #1271 (open;
it rests on code); this section does not depend on it.

### Semantic export: Haystack JSON

`n4_semantic_export(neql="hs:site or hs:space or hs:equip or hs:point", base_ord, implied=true,
max_entities=100, save_as, namespace="hs", exclude_device_equip=false)` exports the Project Haystack (`hs:`) tags of the components a NEQL
query matches as a Haystack grid in the Haystack 4 JSON encoding (Hayson), read-only. One NEQL GET
finds the components; each is then read as `n4_read_tags` reads it (one load, plus one
`impliedTags` call unless `implied` is false).

- `id` is a ref made from the slot path with its `$` escapes decoded (`/Plant/Supply$20Temp` →
  `Plant.Supply_Temp`; characters a Haystack ref does not allow become `_`; a clash gets `~2`,
  `~3`). `dis` is `hs:dis` when set, else the decoded slot name.
- Every `hs:` tag becomes a column with the namespace stripped: markers, numbers, booleans and
  strings. Outbound `hs:` relations (`hs:equipRef`, `hs:siteRef`) become refs, pointing at the
  exported row's `id` when the other end is exported too (a station names it by slot path or
  as `h:<handle>`).
- Tags of other namespaces are left out. `namespace` (`hs`, or `h4` for a station whose dictionary is Haystack 4) picks the
  namespace exported and the default `neql` (`h4:site or h4:space or h4:equip or h4:point`); the reply names it when it is
  not `hs`. A value that cannot be converted (for example a `baja:TimeZone`) is listed in `skipped` with why, never dropped
  silently: a number that is not finite (a numeric point with no `min` or `max` facet implies an infinite bound, `BMinValTag`,
  `BMaxValTag`; it is never written into the grid), a null unit (`BUnit.NULL`, a point with no `units` facet) and a default ORD
  are named as such. `truncated` says the match list was cut at `max_entities`.
- A direct tag wins over an implied one with the same id (the lookup order of `SmartTagSet.java:108-111`), so a direct
  `hs:dis` or `hs:unit` is the one exported. `exclude_device_equip=true` leaves out the entities whose `equip` marker is only
  implied (a device that nobody tagged as equip) and the relations that name one of them; `omitted` counts both. Relations
  are the direct ones only, so an implied `equipRef` is not exported either way.
- With `save_as` the grid is written to `<state-dir>/exports/<save_as>.json` (mode 600, never
  over an existing file) and the reply carries `path` and `bytes`.
- Brick output is not produced.

### Alarm extension recipe

Every palette alarm extension is one type, `alarm:AlarmSourceExt`; what makes it an
"OutOfRangeAlarmExt" is its two preset algorithm children (alarm-rt `module.palette`,
folder `Extensions`). `n4_add_alarm` picks the kind from the point type unless `kind`
is given, and a kind that does not fit is refused at the dry run, naming the kinds
that fit:

| kind | `offnormalAlgorithm` | `faultAlgorithm` | point | default name |
|------|----------------------|------------------|-------|--------------|
| `out_of_range` (numeric default) | `alarm:OutOfRangeAlgorithm` | `alarm:OutOfRangeFaultAlgorithm` | numeric | `OutOfRangeAlarmExt` |
| `numeric_change_of_state` | `alarm:NumericChangeOfStateAlgorithm` | (default) | numeric | `NumericChangeOfStateAlarmExt` |
| `boolean_change_of_state` (boolean default) | `alarm:BooleanChangeOfStateAlgorithm` | (default) | boolean | `BooleanChangeOfStateAlarmExt` |
| `boolean_command_failure` | `alarm:BooleanCommandFailureAlgorithm` | (default) | boolean | `BooleanCommandFailureAlarmExt` |
| `enum_change_of_state` (enum default) | `alarm:EnumChangeOfStateAlgorithm` | `alarm:EnumFaultAlgorithm` | enum | `EnumChangeOfStateAlarmExt` |
| `enum_command_failure` | `alarm:EnumCommandFailureAlgorithm` | `alarm:EnumFaultAlgorithm` | enum | `EnumCommandFailureAlarmExt` |
| `string_change_of_value` (string default) | `alarm:StringChangeOfStateAlgorithm` | `alarm:StringChangeOfStateFaultAlgorithm` | string | `StringChangeOfValueAlarmExt` |
| `status` | `alarm:StatusAlgorithm` | `alarm:StatusFaultAlgorithm` | any control point | `StatusAlarmExt` |

The point check is each algorithm's `isGrandparentLegal` (`BOutOfRangeAlgorithm` needs
a `BNumericPoint`, `BBooleanChangeOfStateAlgorithm` a `BBooleanPoint`, ...;
`BAlarmSourceExt.isParentLegal` needs a control point). A station refuses an add body
that nests a component, so the batch is: the add with the plain slots, then set ops
that swap `offnormalAlgorithm` and `faultAlgorithm` by type (empty value, the route
bench retro 2026-11-15 row 10 proved live with `n4_set_slot` `baja:Simple`), then set
ops for the rest by path, e.g. `OutOfRangeAlarmExt/offnormalAlgorithm/highLimit`.

Slots and their encodings (`BAlarmSourceExt`, `BOutOfRangeAlgorithm`):

| argument | slot | type, encoding |
|----------|------|----------------|
| `alarm_class` (default `defaultAlarmClass`) | `alarmClass` | `baja:String`, the slot name of an `alarm:AlarmClass` under the AlarmService; checked by one BQL read (`select slotPath from alarm:AlarmClass`), a missing one is refused listing the classes |
| `source_name` | `sourceName` | `baja:Format`; station default `%parent.displayName%` |
| `to_offnormal_text`, `to_fault_text`, `to_normal_text` | `toOffnormalText`, `toFaultText`, `toNormalText` | `baja:Format`, default empty |
| `time_delay_ms`, `time_delay_to_normal_ms` | `timeDelay`, `timeDelayToNormal` | `baja:RelTime`, milliseconds |
| `hyperlink_ord` | `hyperlinkOrd` | `baja:Ord` |
| `alarm_enable` (list of `offnormal`, `fault`, `normal`, `alert`) | `alarmEnable` | `alarm:AlarmTransitionBits`, the hex bit mask (`encodeToString` is `Integer.toHexString`): offnormal 1, fault 2, normal 4, alert 8; `["offnormal","normal"]` is `5`, all is `f` (the station default); Workbench shows it as `{toOffnormal toNormal}` |
| `inhibit` | `alarmInhibit` | `baja:StatusBoolean`, status ok |
| `high_limit`, `low_limit`, `deadband` | `offnormalAlgorithm/highLimit`, `lowLimit`, `deadband` | `baja:Double`; deadband 0 or more |
| (any limit given) | `offnormalAlgorithm/limitEnable/highLimitEnable`, `lowLimitEnable` | `baja:Boolean` inside the `alarm:LimitEnable` struct; both are false by default, so a limit given is also enabled; without a limit the extension raises nothing |
| `fault_high_limit`, `fault_low_limit`, `fault_deadband` (out_of_range) | `faultAlgorithm/highLimit`, `lowLimit`, `deadband`, and `faultAlgorithm/limitEnable/highLimitEnable`, `lowLimitEnable` | `baja:Double` and `baja:Boolean` on `alarm:OutOfRangeFaultAlgorithm` (`BOutOfRangeFaultAlgorithm`: the same limit slots as the offnormal algorithm); a fault limit given is also enabled; beyond it the point goes to fault and the alarm carries `toFaultText` |
| `high_limit_text`, `low_limit_text` | `offnormalAlgorithm/highLimitText`, `lowLimitText` | `baja:Format`; they override `toOffnormalText` for that limit |
| `alarm_value` (boolean change of state) | `offnormalAlgorithm/alarmValue` | `baja:Boolean`, default true |
| `alarm_values` (numeric or enum change of state), e.g. `{"alarm": 1}` | `offnormalAlgorithm/alarmValues` | `baja:EnumRange`, `{tag=ordinal,...}` (`BEnumRange.encodeToString`) |

Text syntax: the state texts and the limit texts are `baja:Format` patterns stored raw
in the alarm record (`alarmData.msgText`) and resolved against the record, not the
extension, so `%parent.displayName%` does not resolve there (it does in
`source_name`). Use `%alarmData.<key>%`: `sourceName`, `presentValue`, `highLimit`,
`lowLimit`, `deadband`, `alarmValue`, `fromState`, `toState`; `%lexicon(module:key)%`
for a translated text; `%%` for a literal percent. Examples:

```
"high_limit_text": "%alarmData.sourceName% high: %alarmData.presentValue% > %alarmData.highLimit%"
"low_limit_text":  "%alarmData.sourceName% low: %alarmData.presentValue% < %alarmData.lowLimit%"
"to_normal_text":  "%alarmData.sourceName% back to normal"
"source_name":     "AHU1 %parent.displayName%"
```

To force a fault for a test (proven live on a lab station): an `out_of_range`
extension with `fault_high_limit` (for example 100) and `to_fault_text`, then write
the point above it (150): the alarm record shows source state Fault with
`toFaultText` as its message and the point reads `{fault,alarm,unackedAlarm}`; back
below the limit (20) it returns to Normal.

A point that already has an extension of the same kind (a child whose
`offnormalAlgorithm` is of that type) is refused unless `allow_second=true`. The
inverse removes each extension under the name the station assigned. The read-back
reads every slot the batch set and both algorithm types; a slot the station stored
differently is listed under `coerced` as `{slot: {sent, read}}` and the verdict is
`mismatch`. Not covered here: recipients and routing (the AlarmService's
`alarm:StationRecipient` and friends), creating alarm classes, reading alarm records
and acknowledging them (other tools); the status kind's `alarmValues` / `faultValues`
status masks and the string kind's `expression` stay at their defaults (set them with
`n4_set_slot`).

## Schedules

### Kinds of schedules

`n4_list_schedule_kinds` (no station, no session) answers this section as data: every kind with
its station type, value type, default output, parts, purpose, behaviour and usual link, and every
special-event kind with its fields. A 4.15 station has six schedule kinds an integrator creates:

| Kind | Type | Value | What it is for |
|---|---|---|---|
| boolean | `schedule:BooleanSchedule` | true / false | on/off by time: occupancy, lighting, a fan enable |
| numeric | `schedule:NumericSchedule` | a number | a setpoint that changes by time |
| enum | `schedule:EnumSchedule` | an ordinal of its `range` facet | named modes (occupied / standby); set the range before adding events |
| string | `schedule:StringSchedule` | a string | a text by time |
| calendar | `schedule:CalendarSchedule` | (dates only) | a list of days (holidays) that weekly schedules reference |
| trigger | `schedule:TriggerSchedule` | (times only) | fires its `trigger` topic at times of day on chosen days; link it to an action |

The first four are weekly schedules. Their `out` follows, highest first: a non-null `in`; the
default output when today is outside the effective period; the active special event highest in
the list; the active weekly time range; the default output (false for boolean, a null value for
the others). A range runs from its start (inclusive) to its end (exclusive), and an end of 00:00
is the end of the day. A special event controls only the hours it defines: to override a whole
day, give it an all-day range. The station recalculates `out`, `nextTime` and `nextValue` after
every change; no action is needed.

Special events (and calendar dates) come in five kinds: `date` (one day, or every day matching
the fields given: year, month, day, weekday), `date_range` (start to end inclusive),
`week_and_day` (a weekday in a week of a month, e.g. the 4th Thursday of November), `custom`
(lists of years, months, days, weeks and weekdays) and `reference` (the days of a calendar: edit
the calendar and every referencing event follows). A calendar holds the first four. With
`cleanupExpiredEvents` (default true) the station deletes `date` and `date_range` events once
their last day has passed; the other kinds never expire. Schedules can also be exported from one
station and imported read-only into another (`niagaraDriver:NiagaraScheduleExport` /
`NiagaraScheduleImportExt`, and the `bacnet:` equivalents); mcp-n4 has no tool for that.

How a station stores them (schedule-rt 4.15, confirmed live on a 4.15.6.20 lab station on
2026-11-15 over BOX): a weekly schedule's ranges are `schedule:TimeSchedule` children of
`schedule/week/<weekday>/day`, each with `start`, `finish` and a dynamic `effectiveValue` of the
schedule's Status type (flags `o1`); special events are `schedule:DailySchedule` children of
`schedule/specialEvents` whose slot order is their priority, with the day rule in `days` and the
ranges in `day`. Live checks: a range added without `effectiveValue` is ignored by the station
(out did not change); the week-of-month set takes 16 values on 4.15.6.20 (`Any Week`=0, `Week 1`..`Week 5`=1-5,
`Last 7 Days`=6, `Calendar Week 1`..`6`=7-12, `7 Days Before Last 7/14/21`=13-15, from the
station's type registry), see "Week-of-month values by version" below; a date special event for the current day switched `out` to its value and
`outSource` to `Special Event: <name>` at once, and removing it switched it back.

### Week-of-month values by version

The week-of-month rule of a `week_and_day` or `custom` special event or calendar date holds one more
set of values on a 4.15 station than on a 4.14 one (block 1490, #1335):

| Station | `BWeekOfMonthSchedule.getMax()` | Values | Names |
|---|---|---|---|
| 4.14.0.162 | 12 | 13 (0 to 12) | `*` (any week) = 0, `week1` to `week5` = 1-5, `last7days` = 6, `calendarWeek1` to `calendarWeek6` = 7-12 |
| 4.15.6.20 | 15 | 16 (0 to 15) | those, plus `before_last7`, `before_last14`, `before_last21` = 13, 14, 15 ("7 Days Before Last 7 / 14 / 21": the 7-day block that ends 7, 14 or 21 days before the end of the month) |

- `n4_list_schedule_kinds` marks the three values with `since: "4.15"` and a one-line description
  (`value_details` of the `week` field of `week_and_day` and the `weeks` field of `custom`); no other
  value or rule is marked.
- `n4_set_schedule` (`add_special_event`, `add_date`) refuses a `week_and_day` or `custom` rule that uses
  a value above the station's own maximum, before anything is sent, with one message naming the value
  and the maximum (`week-of-month value 13 (before_last7) is above this station's maximum 12 ...`). The
  maximum is the station's (`week_of_month_max` of `n4_read_schedule`, from its type registry); no
  version number is compared. When the registry gives no range the value is not refused and the notes
  say it was not checked.
- A write that uses 13 to 15 on a station that accepts them says in `plan.notes` and in the reply's
  `notes`: *not exportable to a station older than 4.15.5*. On 4.15.6.20 a schedule that holds one of
  the values and is exported to a remote older than 4.15.5 throws "The remote station is not
  compatible with Special Event types in the schedule at <path>. Niagara 4.15.5 or greater is
  required." (`ScheduleUtil.checkRemoteMustSupportSevenDaysBeforeEventValues`, called from
  `BScheduleChannel` and `BNiagaraScheduleExport`). Not verified live: the fault text on an export
  descriptor, and what a 4.14.0.162 station does if a value 13 to 15 reaches it (gap B1490-G10), which
  is why the tool refuses it first. No help page of either version names the new values.
- Out of scope: detecting whether a schedule is exported, the version of the subordinate, and
  translating a 4.15 rule into an equivalent 4.14 one.

### Reading a schedule

`n4_read_schedule(ord)` decodes one schedule of any kind in one load. Weekly kinds return `out`,
`next_time`, `next_value`, `default_output`, `in` (each value `{value, status}`: a boolean, a
number, an enum ordinal or a string, `null` when the status is null), `out_source`, `effective`
(`always` or the date range rule), `weekly` (monday to sunday, each a list of `{start, end,
value}` sorted by start, `HH:MM`, end `24:00` for a range that runs to midnight) and
`special_events` in priority order (`name`, `kind`, `rule`, `priority` 1 = highest, `ranges`).
A calendar returns its `dates`; a trigger its `times`, `dates`, `enabled`, `last_trigger` and
`next_trigger`. Rules use the field names of `n4_list_schedule_kinds` (`"*"` matches any). A range
the station holds without a value is listed with `value: null, ignored: true`. The station leaves
out every slot that holds its type's default (a 00:00 start, a false `alwaysEffective`); the tool
fills those from the station's type registry and refuses, naming the slot, rather than guess one
the registry does not describe.

Four more facts decide whether an edit of a schedule is safe (block 1490, #1333). They come from
the same single load (the type registry is read once per session) and none is guessed: a value
the tool cannot read is `null` with a line under `notes`.

| Key | What it says | Where it comes from |
|---|---|---|
| `last_modified` | the schedule's `lastModified` slot as the station encodes it (not new) | `BControlSchedule` `lastModified`, set by `modified()` (`BControlSchedule.java:322-326`) |
| `imported` | `{value, ext_type}`: `value` is true when the schedule has a child named `ext`, and `ext_type` is that child's type (an import extension: another station owns the schedule) | the stock editor's own test, `source.get("ext") != null` (`BScheduleSnapshotHandler.java:157-166`) |
| `cleanup_expired_events` | the `cleanupExpiredEvents` slot; when true the station deletes a one-time event whose end has passed right after a write, with no audit record | `BControlSchedule.java:88`, and `execute` ending with `cleanup` (`:205-212`); `null` with a note for a trigger schedule, which has no such slot |
| `week_of_month_max` | the highest week-of-month value the station's rule accepts: `getMax()` is 12 on 4.14.0.162 (13 values) and 15 on 4.15.6.20 (16 values, the three added are `7 Days Before Last 7 / 14 / 21`) | the facets (`x`) of the `set` slot of `schedule:WeekOfMonthSchedule` in the station's type registry; `null` with a note when the registry does not give a range |
| `editor_readonly` | `{value, reasons: {parent_slot_readonly, no_operator_write, has_ext_child}}`: what the stock editor would answer | the three reasons of `BScheduleSnapshotHandler.java:157-166`; only `has_ext_child` is in the load, so the other two are `null` and `value` is `true` when the schedule is imported and `null` otherwise (never `false`: two reasons were not read) |

The recorded 4.15.6.20 registry (the fixture of the tests) does not carry a range for the week-of-month
set, so against it `week_of_month_max` is `null` with its note: whether a real station's registry gives the
range in the slot's `x` facets has to be checked on a lab station (the live check of #1333).

### Auditing every schedule

`n4_schedule_audit(base, horizon="7d", max_schedules=500)` (station-audits S12) reads every
boolean, numeric, enum and string schedule and every calendar below `base` in one read-only call:
one BQL read `select slotPath, knobCount from schedule:ControlSchedule` (trigger schedules are not
listed), the station's date from `SystemService`, then each schedule decoded as `n4_read_schedule`
does. Each entry is `{schedule, type, kind, out_value, next_time, next_value, special_events:
{count, upcoming}, linked_targets, notes}`. `upcoming` holds the special events (a calendar: its
dates) whose first day falls within `horizon` days of the station's date, as `{name, kind, date,
rule, ranges}`; a reference event is followed to its calendar (`calendars: [{ord, resolves}]`) and
placed on that calendar's first matching date. A rule the audit does not evaluate (calendar weeks,
the weeks before the last, a date range with other wildcards) is left out with a note, never
guessed. `linked_targets` is the schedule's knob count (`BComponent.getKnobCount`: the links that
read it, held on the source, so no subtree scan can miss a far target); `unlinked` lists the
non-calendar schedules with none, and a calendar reports `referenced_by` instead. A station that
refuses `knobCount` leaves `linked_targets` and `unlinked` null with a note. `no_next_event` lists
the schedules whose `next_time` is the null time; a `next_time` that cannot be read is null with a
note and is not listed there. `counts` holds the totals; `truncated` marks a list cut at
`max_schedules`.

### Auditing the overrides

`n4_no_audit_slots(base="station:|slot:/", depth=6, max_components=20000)` (#1187) lists the slots that
carry the no-audit flag `A`, read-only (no plan, no token, nothing journaled). A slot with that flag leaves the
station's audit trail: neither a write to it nor an invocation of it is recorded in AuditHistory, whoever the user
is; `n4_set_flags` refuses to add it without `allow_no_audit=true`, and this read finds the ones already there. It
does not judge them. It is one BOX load of `base` (each component down to `depth` levels below it, at most
`max_components`, `truncated` when it stopped there), not BQL: no slot-flags column of a BQL select is known.
The flags are read as `n4_set_flags` reads them: the ones the station sends on a slot (`flags_source`
`instance`), else the flags its type contract declares (`contract`, from the type registry). A declared property
the load omits at its default, and the declared actions and topics, are listed from the contract alone: an
action's or topic's instance flags are not in the load, so a change made on one is not seen. Reply: `slots`
`[{component (slot ORD), slot, kind (property, action, topic), flags, flags_source}]`, `counts`
`{components_scanned, slots_scanned, flagged, unknown_flags}`, `truncated`, `how_read` and `notes`. When the type
contracts cannot be read, a slot the station sends no flags for is counted in `unknown_flags`, never guessed,
and `notes` says so. Live check not done yet: that a real station sends `f` on a slot as the fake does, and
that its registry lists the actions flagged `A`.

`n4_override_audit(base, levels=[1, 8], max_writables=5000)` (retro R8 delta N7) lists the writables
that hold an override below `base` in one read-only call, so "no permanent overrides" needs no hand
BQL. It reads `select slotPath, out, overrideExpiration from <type>` for `control:NumericWritable`,
`control:BooleanWritable`, `control:EnumWritable` and `control:StringWritable`. The active level is
only inside the `out` text (`75.0 {ok} @ 8`; a station's `where overrideExpiration != null` found no
row in the lab), so every writable is read and the number after the last `@` is parsed: `@ 16` and
`@ def` are no override, `@ 8` is a manual override (`kind: manual`), `@ 1` an emergency override
(`emergency`); the other levels are inputs a link or a program writes and are listed only when `levels`
names them (`kind: input`). Each entry of `overrides` (permanent first, then by level and path) is
`{writable, type, level, kind, out, expires, permanent, in16}`: `expires` is `overrideExpiration` as the
station shows it (`null` when it has none), `permanent` is true then. `in16` is `{linked, source_ord,
source_slot, schedule}` from the writable's own `in16` link; `schedule` is the ORD of the
`schedule:ControlSchedule` the source is (found by `select slotPath, handle from
schedule:ControlSchedule`), null when the source is something else or the handles could not be read
(a note says so; `source_ord` still names the source). `counts` holds `writables`, `overridden`,
`permanent`, `timed`, `unreadable` and `by_level` (every level the out texts show); `counts.permanent`
0 is the proof that no override is left without an expiry. A type the station refuses goes under
`unreadable` and the others are still read; `truncated` marks a read cut at `max_writables`.

Each entry also carries `expiry_state` (#1286), the expiry read against the station's own clock (the
SystemService `systemTime`, never this machine's) and the point's `maxOverrideDuration` facet, both from the
writable's own load (plus one read of `systemTime` when some override has an expiry; no plan, no token):

- `past`: the expiry is behind the station's now by more than `past_margin` (argument, default `5m`, a span
  such as `30m`, `5h`, `1d`): the timer should have fired.
- `beyond_max`: the expiry is further ahead than `maxOverrideDuration` when the point sets one above 0, else
  than 366 days.
- `ok`: a timed override inside those limits (a `past` reading within the margin is `ok`).
- `none`: a permanent override; `permanent` stays `true`.

The two figures that are ours only are the 5-minute margin and the 366-day limit: no platform source gives
either, and each timed entry's `expiry_limit_ms` and `expiry_limit_source` say which limit was used. The state
is `null`, with `expiry_note`, when the station's clock or the override's `overrideExpiration` could not be
read; `counts.expiry_states` counts `past`, `beyond_max`, `ok`, `none` and `unread`. What the states can mean:
a timed override arms a timer of its duration and stores the expiry as wall time, and at a station start the
timer is re-armed from that stored time (`WritableSupport.java:75-94`, `:225-243`), so after a boot with a
wrong date an override can show an expiry that has passed (the date moved ahead) or one decades away (a 1970
boot makes about 56 years) and not release by itself. That is inferred from the code and not run (gap
B1482-G4): a clock step moves the shown time too, so a `past` reading within the size of the step is not yet
a stuck override. Proven on fixtures only; the ordinary timed override (60 s, released at expiry) was observed
live on 4.14.0.162.

The BACnet device's own level beside the station's (#1228). After a restart the station does not remember
which BACnet priority it wrote (`lastWriteLevel` is a Java field that restarts at 0 and the clear step needs
a remembered level above 0: `BBacnetProxyExt.java:1935`, `:961`, `:966`; `PointCmd.java:215-216`), so a level
it no longer drives, for example an operator override at level 8 that expired while the station was down,
stays in the device: the station shows the point released and the device still obeys the old command. The
select now reads the point's `facets` as a fourth column; a writable whose facets carry `priorityArray`
(the device's active level as `bac=N`, from the platform code) gets `device_level` (N, 1 to 16) and
`level_mismatch`: `true` when the device holds a higher priority (a lower number) than the station commands
now, that is its active level in `out` or, at `@ def`, none; `false` when not; `null` when either level is
unknown. A timed override on such a point carries `device_note`: if this expires while the station is down,
the device keeps it. `device_level_mismatches` lists every writable with a mismatch, overridden or not (a
point at `@ 16` is no override, yet the device may still obey an old one): `{writable, type, out,
station_level, device_level, overridden}`; `counts.bacnet_device_levels` counts the facets read and
`counts.device_level_mismatch` the mismatches. A writable without the facet (not BACnet, or a proxy that
does not print it) is unchanged. To clear an orphaned level by hand: command that level again from the
station and then release it (a write to the point with `n4_invoke_action`, never done by this audit). Not
seen live: how the facet prints on a real station (the parser takes `bac=N` and nothing else; any other text
is `device_level: null` with a `device_note`, never a guess), that the BQL `facets` column answers on a
BACnet station, and the restart behaviour itself (gap B1481-G3, needs a BACnet device). A station that
refuses the `facets` column is asked again without it and a note says no device level was read. The
commissioning report has no `bacnet_priority_mismatch` check yet.

The audit trail alone cannot show when an override ended. An override that ends by its timer
leaves no AuditHistory record: at expiry the engine invokes `auto` with a null Context
(`NClockTicket.java:98`) and `invoke` audits only when a user is present
(`ComponentSlotMap.java:1322-1326`, `:1365-1367`; 4.14.0.162). Observed on LAB_STATION,
4.14.0.162, 2026-11-30: after a 60 s override the audit held `Invoked active` with value
`permanent` and no record for the expiry. The record of the override also keeps the argument
as sent (`permanent` for duration 0), even when the station clamped it to the point's
`maxOverrideDuration`; `n4_invoke_action` states the effective duration in its dry run and
read-back, and `n4_override_audit` reads the expiry the writable holds now.

### Is the e-signature add-on in use

Jars on disk prove neither a licence nor use: a station can hold the `electronicSignature`
modules and not run the add-on. Three read-only calls settle it:

1. `n4_license_info(feature="eSignature")`: the licence feature is `tridium:eSignature`, checked
   when the add-on starts (`BSecuredDashboardConfiguration.java:684`). A feature absent or
   expired means the add-on does not run; `status` other than `ok` means the licence was not read.
2. `n4_bql_query` counting the secured point types, one `select slotPath from
   electronicSignature:<Type>` per type (`SecuredBooleanPoint`, `SecuredNumericPoint`,
   `SecuredEnumPoint`, `SecuredStringPoint` and the four `...Writable`): the rows are the points
   under signature. A type the station does not have gives an error or no rows, which reads
   as none.
3. `n4_read_slots` of the `electronicSignature:SecuredDashboardConfiguration` component (found
   with `select slotPath from electronicSignature:SecuredDashboardConfiguration`): `isLicensed`,
   `usedPointCount`, `maxPointCount`, and `capacity` and `fullPolicy` of its two secured
   histories (`securedHistoryConfig`, `securedAlarmHistoryConfig`: `SecuredPointsHistory`
   and `SecuredAlarmsHistory`). A history config left as created holds the `BHistoryConfig`
   default, 500 records and `roll` (`BSecuredDashboardConfiguration.java:293`, `:295`): at that
   size the oldest signed records are overwritten, so say so when the trail is evidence.

Not run on a station with the add-on (gaps B1471-G4 and B1471-G7 of the research corpus): the
BQL type names and slots above are read from the module's code, so treat a refusal as "name to
check", not as "add-on absent". It makes no claim about Part 11 compliance.

### Listing deployed template instances

`n4_list_templates(base, max_instances=200)` (retro R13 ΔM1) lists the deployed template instances below
`base` in one read-only call: one BQL read `select slotPath from template:TemplateConfig` (an instance is
a component holding a `templateConfig`; its root is the parent of that slot path), one read of the
TemplateService's rows `select locationOrd, templateName, vendor, version, inputs, outputs, relations,
defaultPasswords, ntplSignature, localSignature from template:TemplateInfo` (only when an instance
exists), then one load of each `templateConfig`. Each entry is `{root, config_ord, template_name, vendor,
version, inputs, outputs, relations, default_passwords, has_default_passwords, signature: {template, local,
modified}, drift, configs, notes?}`. `inputs`, `outputs` and `relations` are the counts the station keeps in
TemplateInfo (what the template declares, counted when the instance is registered); the *unbound* counts
that Workbench's template manager shows are computed there, are not station slots, and are not reported.
`drift` (also `signature.modified`) is true when the deployed copy's signature differs from the template's,
false when equal, and null, with an instance note, when the template's signature is empty (one character or
less) or the deployed copy's was never computed. The station refreshes `localSignature` only when its
`updateSignatures` action runs (when the TemplateService is subscribed, and in the upgrade job), so a stale
value can hide an edit: the reply says so once in `notes`, and the tool never invokes that write action.
`configs` has one entry per `ConfigBinding`: `{name, value, type, bound_to: {ord,
slot}, tip?, note?}`; a config whose slot the station left out of its answer has `value` null and a note,
and an instance without a TemplateInfo row has the info fields null with a note: nothing is guessed. A
station that refuses the instance query is an error (not "zero instances"); a station with none answers
`instances: []`. Components deployed by `n4_deploy_template` are not listed: that tool copies the
component tree and does not link the deployed component to its template, so no `templateConfig` is made.
`counts` holds the totals; `truncated` marks a list cut at `max_instances`.


`n4_poll(query, base, samples=6, interval_s=5, max_rows=200, timeout_s=10)` (#891, retro R5 ΔD7) runs one
BQL select `samples` times, `interval_s` apart, in one call, so a live test needs no scratch stdio driver and
summarizer. The whole poll spans at most 40 s from the first sample to the last (samples 1 to 40, interval at
least 1 s), so the reply comes back inside an MCP client's 60 s request limit; poll again for a longer series.
Before the first sample it reads the SystemService `systemTime` once: `clock` gives `station_time`,
`local_time`, `offset_s` (station minus this machine) and `uncertainty_s` (half the round trip), or a `note`.
Each sample is `{t, local_time, row_count, elapsed_ms, rows}` or `{t, local_time, error}`: a failed sample is
kept and the poll goes on, except a lost session (`ended: session_lost`, reconnect with `n4_connect`) and an
authentication failure (`ended: auth_failed`: another read would be one more failed login toward the lockout).
`series` follows each cell, the row named by its first column: `{row, column, first, last, changes, min?, max?}`.
### Writing a weekly schedule and its default output

`n4_subscribe_point(ord, seconds=10)` (#875) subscribes one control point over BOX so its driver
polls it, as an open Workbench view would. A point a driver has never read, or that nothing
subscribes, stays `{stale}` with its last cached value, and a read alone (`n4_read_slots`, BQL)
never subscribes it, so a freshly created point could not be checked against the field without
writing to it. The tool loads the point (`before`), sends the component-space `sub` (box-rt
`BComponentSpaceSessionHandler.subscribe`), re-reads the point every 2 s for at most `seconds`
(1 to 40), then always sends `unsub`, also after a failed read: a BOX subscription carries no
lease, so one left behind would keep the point polled until the session ends. `ended` is
`stale_cleared` (a read showed no stale flag: the driver's read reached `BProxyExt.readOk`),
`not_stale` (the point was never stale; `after` holds the value the subscription refreshed),
`not_polled` (the point is down, disabled or in fault: the driver does not poll it, so the
subscription cannot clear stale; ping the device ext with `n4_invoke_action`), `read_failed`
or `timeout` (still stale, with a note on the device and the poll rate). A session lost or a login rejected at a
re-read is not `read_failed`: the call fails like any other read, and a lost session reconnects once and repeats
the call (#1782). `before` and `after`
are `{value, status_flags, proxy_ext, proxy_status_flags}` (the proxy fields are left out on a component with no
proxy ext); `unsubscribed` is true, or false with `unsubscribe_error`. It writes no slot; the only effect is the driver's normal poll
traffic for that point while it is subscribed.

`n4_job_leftovers(children_limit=1000, max_jobs=200)` (#1318) lists what the station's JobService still holds, which no
health read shows. A finished job stays in the heap as a child of `Services/JobService` until a later job is submitted:
the sweep runs only on a new submit, and removes the finished jobs of a type only when more than 3 of that type exist and
the oldest finished at least 10 minutes ago (baja `ServiceManager.java:37-38`, `:383-423`, `BJobService.java:92-94`, read
from 4.14.0.162; the same constants in 4.15.6.20). A quiet station therefore keeps its leftovers. A discovery job also
holds one component per device or point it found, with no bound on the result (`BBacnetDiscoverDevicesJob.java:149`), so a
few large discovery results kept for 10 minutes are heap on a controller. Read-only: one load of the JobService two levels
deep (the children of every job are part of that reply) and one load of the SystemService for the station's time; no plan,
no token, nothing journaled; it never deletes or cancels a job. Reply: `jobs` `{count, count_by_type, finished,
finished_older_than_10min, finished_by_type {type: {finished, older_than_10min}}, largest}`; `largest` lists the jobs that
have component children, most first (at most 5: `{name, type, state, children, discovery}`; `discovery` is true when the
type name holds "discover"); `warnings` has one entry per discovery job with more than `children_limit` children;
`finished_older_than_10min` is `null` with `age_note` when the station time cannot be read, and `truncated` with
`truncated_note` is set when more than `max_jobs` jobs were found (the counts then cover the first `max_jobs`). The reply
carries `sweep_note` with the rule above. Not run on a station: the run on the lab station (the type names of the jobs and
the `jobState` and `endTime` text) is pending.

`n4_heap_sample(samples=12, interval_s=10, budget_s=45, timeout_s=10)` (#1316) gives the low point of the heap from
read-only samples. The number that says whether a station is short of memory is the heap in use right after a collection,
and the only way to ask for one is the spy page `util/gc`, which forces a full collection that pauses every thread; on a
single-core controller that stops the engine, so `n4_spy_page` refuses it. Other things force collections too (the Spyder
heap check on every call, the IRM check, the system-monitor heap monitor every 15 minutes by default, the controller
low-heap test, the Spyder load job), and the pause is not measured in our blocks. This tool never requests `util/gc`: it
reads the `sysInfo` page (`totalMemory` and `freeMemory`, as the `heap` item of `n4_station_health` does) `samples` times
(12 to 120) `interval_s` seconds apart (5 to 60) on a fixed schedule from the first read, and returns `samples` (readings
taken), `min_used_kb`, `max_used_kb`, `committed_kb_last`, `failed` (reads with no memory pair, left out of the figures),
`partial`, `ended`, `run_s` (the total run time of the call) and `budget_s`. **`min_used_kb` is an upper bound of the true
low point**, not the low point: the heap in use after a collection is at or below any reading taken between collections,
so the reading only bounds it from above. No verdict, no threshold and no leak call is made: a series that rises steadily is
returned as it is (a threshold is out of scope, see the vendor's 75 % guidance under #1190). The ranges allow a series of
hours, so the call holds to `budget_s` (default 45 s, inside an MCP client's 60 s request limit; raise it, and the client's
own timeout, for a longer series, up to 3600 s) and returns the samples taken so far with `partial` true and `ended: budget`
instead of passing it; 12 samples 10 s apart need 110 s, so a default call is partial: ask for `budget_s` of 120 or more,
or sample again. A first read the station refuses (HTTP 403 for a user who is not a super user) ends the call with
`samples` 0, null figures and `ended: unreadable`. Read-only: no plan, no token, nothing journaled. The spy page read
is the one `n4_station_health` `platform` reads on 4.15.6.20; the series was not run on a station.

`n4_set_schedule(ord, weekly, default_output)` (a write tool: `--allow-writes`, a write scope, dry run then
`confirmation_token`) replaces the days given and only those: `{"monday": [{"start": "08:00",
"end": "18:00", "value": true}]}` leaves tuesday to sunday as they are, and `{"sunday": []}`
clears sunday. Times are `HH:MM`, `24:00` only as an end (midnight); a range covers its start up
to, not including, its end. Values follow the kind: `true`/`false`, a number, an enum ordinal of
the schedule's `range` facet, or a string. Every fault is named in one refusal before anything is
sent (an unknown day, a malformed time, an end not after its start, overlapping ranges, a missing
or mistyped value, a calendar or trigger, which have no weekly schedule).

`default_output` is the value `out` takes when no range or special event is active: a value of
the kind (a calendar's is a boolean) or `null` for a null status. A trigger has none.

Each day is one BOX set that replaces its DaySchedule whole, the default output one set of its
Status, and each inverse is a set of what was loaded (a default output the station left out is
restored from its declared default), so `n4_rollback` restores the previous schedule exactly.
The read-back reloads the schedule and compares each part written with what `n4_read_schedule` shows; the station
recalculates `out`, `next_time` and `next_value` by itself.

### Special events

`add_special_event` and `remove_special_event` change the special events of a boolean, numeric,
enum or string schedule in the same batch:

```json
{"ord": "station:|slot:/Schedules/Lobby",
 "remove_special_event": ["Christmas Break"],
 "add_special_event": [{"name": "Plant Shutdown", "kind": "date_range",
   "rule": {"start": {"year": 2027, "month": "dec", "day": 24}, "end": {"year": 2027, "month": "dec", "day": 31}},
   "ranges": [{"start": "00:00", "end": "24:00", "value": false}]}]}
```

`kind` and the `rule` fields are those `n4_list_schedule_kinds` lists and `n4_read_schedule`
returns (`"*"` or a missing field matches any; `custom` fields are lists). The events keep their
order, which is their priority (first wins), and new events go last; to change one, remove and add
it in one call. A `date` or `date_range` that ends before today (the date of the machine running
the server) can never occur again: it is refused, naming `allow_expired: true`, which adds it
anyway. A `reference` must name an existing calendar (`schedule:CalendarSchedule`; it is only
read, so it may sit outside the write scope), and a name given twice to remove is refused. The
whole list is one set, so `n4_rollback` restores the events exactly as they were; the read-back
compares each event's name, rule and ranges, and the rollback compares the list it wrote (names,
order, rules and ranges) before overwriting it and after restoring it.

### Calendar dates and trigger times

`add_date` ([{name, kind, rule}], kind `date`, `date_range`, `week_and_day` or `custom`) and
`remove_date` ([names]) change the dates of a calendar, or of a trigger's own `dates` calendar,
under the same expiry rule as special events. A date is a component of the calendar itself, so
each removal is one remove and each addition one add of the bare date type followed by one set
per part (`<name>/yearSchedule`, `/monthSchedule`, ...); the inverse re-adds a removed date the
same way from its loaded parts (live on 4.15.6.20: removing two dates and rolling back read the
calendar back identical). A date cannot be removed and added under the same name in one call:
replace it in two calls, so each rolls back on its own. The rollback compares each date part by
its rule, so a date the station restores with another month reads as a mismatch. `times` (["06:00", "18:30"]) replaces a
trigger's firing times with one set.

### Settling after a write: `out_after`, `settled`, `removed_by_cleanup`

A schedule write is followed by an asynchronous recalculation: `modified()` sets `lastModified` and then
calls `execute`, an ASYNC action (queued on the schedule thread, not run inline) that recomputes `out`,
`nextTime` and `nextValue` and, when `cleanupExpiredEvents` is true, runs `cleanup`
(`BControlSchedule.java:205-212`, `:322-326`; the class is identical on 4.15.6.20). The read-back compares
only the ranges the tool wrote, so it never said what the schedule now outputs, and a read taken a moment
too early shows the old `out` (block 1490 section 1490.3.4, #1336):

- After the sets and the read-back an executed `n4_set_schedule` polls `last_modified`, `out`,
  `out_source`, `next_time` and `next_value` for at most `settle_seconds` (default 10, 0 to 30) and
  reports `out_after` (those five values, in `n4_read_schedule`'s shape) and `settled`. The first
  reading is the read-back's own; each poll is one read of the schedule (load depth 2), taken 250 ms
  after the last (at most four polls a second, never one past `settle_seconds`; `0` polls none).
  `settled` is `true` when `lastModified` is later than the plan found (`last_modified_before` in the
  reply) and two consecutive readings agree; otherwise `false` with the last reading. A schedule that is
  merely slow is `settled: false`, never a failure, and the verdict class is the read-back's, as before.
- `out_after` is a reading of the station, not a proof of the rule's result: it is what the schedule
  output when last read, and a rule that decides otherwise at another time is not evaluated.
- A trigger schedule has no `out`: `out_after` and `settled` are `null`.
- The dry run never polls. The reply also carries `last_modified_before`.
- With `allow_expired: true` an expired date or date range event is deleted by the station's own
  `cleanup` right after the write (no audit record) when `cleanup_expired_events` is true; the plan notes
  and the reply's `notes` say it is expected to go, and a read-back that finds only those events missing
  is `verdict: "removed_by_cleanup"` with the names in `removed_by_cleanup`, not `mismatch`. Any other
  difference stays a `mismatch`, and with cleanup off a missing event is a `mismatch`.
- Not run live: that a BOX set moves `lastModified` (the same live check as `expect_last_modified`). If
  it does not, `settled` stays `false` for a write that changed nothing the station reports, after
  `settle_seconds`.
- Out of scope: computing what the schedule should output, and changing `cleanupExpiredEvents` (use the
  slot tools).

### Refusing a write on a schedule that changed since it was read

`n4_set_schedule` replaces a whole day (or the whole special events list) with one BOX set, so a person
who saved the same schedule in the HTML5 editor or Workbench between the caller's `n4_read_schedule` and
the write would be overwritten, and the read-back (which compares only what the tool wrote) would still
say `verified`. The station offers no version token (`getSnapshot` returns a copy that includes
`lastModified`, `save` ignores the incoming one, `ScheduleUtil.java:226`; no editor script mentions it),
so the only guard is a compare of the schedule's `lastModified` (block 1490 sections 1490.3 and 1490.6,
#1332):

- `expect_last_modified` (optional) is the string `n4_read_schedule` returned as `last_modified`. In the
  same call, after validation and before the first set, the tool compares it with the schedule's
  `lastModified` as the plan has just loaded it (so the dry run and the execution each read it). A
  different value sends nothing and refuses with `stale_schedule`, naming the expected and the current
  value; no token is consumed and no journal entry exists (the refusal is the plan's, as every other).
  The dry run reports the same comparison as `expect_last_modified: {expected, current, match, note}`.
- It **narrows the window and does not close it**: the station has no lock and no compare-and-set, so
  the check and the write are two steps. A change made by a path that does not move `lastModified` is not
  seen either.
- A trigger schedule is not a control schedule and has no such slot (class tree, `P/q01` a6): given the
  argument it is refused with that reason. The recorded 4.15.6.20 trigger in the test fixture does hold a
  `lastModified` slot, which the read still returns as `last_modified`; the refusal follows the issue's
  rule (a trigger has none) rather than the fixture.
- An executed write returns `last_modified` as the read-back saw it (also without the argument), so a
  caller can chain a second write with `expect_last_modified` set to it.
- `BControlSchedule`, `BScheduleSnapshotHandler` and `BScheduleRpc` are identical on 4.15.6.20 by
  `javap -c -p` after normalisation. `modified()` sets `lastModified` to the clock time and then runs
  `execute` (`BControlSchedule.java:322-326`); the editor's save sets it again
  (`BScheduleSnapshotHandler.java:55-69`).
- **Live check still to run on a lab station** (the [INFER] of the issue, not yet run): a BOX set of a
  day, and of the events list, reaches `modified()` through the child-change hook
  (`BAbstractSchedule.java:56-66`, `:232-258`) and so moves `lastModified`. If it does not, the argument
  is withdrawn, not weakened. Result and date go here when it is run.
- Out of scope: closing the window, naming who made the other change, the editor's own save call.

### Imported schedules

A schedule imported from another station (`NiagaraScheduleImportExt`, as a child named `ext`) is owned by
that station: the stock editor opens it read-only in every tab, and the master pushes its own copy again
at its next change (block 1490 section 1490.6.3 and block 1469 section 1469.4, #1334). The write tools
do not leave that to chance:

- `n4_set_schedule` (every part of it: `weekly`, `default_output`, `add_special_event`,
  `remove_special_event`, `add_date`, `remove_date`, `times`) refuses a schedule that has an `ext` child
  at the dry run, before any token and before anything is sent, with "this schedule is imported; its
  master overwrites a local edit at its next change or pull".
- `allow_imported: true` writes anyway and repeats the sentence in the plan's `notes` and in the reply's
  `notes`. A plain schedule is unaffected, with or without the argument.
- The test is the stock editor's own, the one `n4_read_schedule` shows as `imported`: the editor's
  read-only answer includes `source.get("ext") != null` (`BScheduleSnapshotHandler.java:157-166`, the same
  on 4.15.6.20). The lock is advice to the widget, not a guard: the save RPC never reads it
  (`BScheduleRpc.java:124-146`), and a BOX component write is not stopped by it either, so the refusal is
  the tool's own.
- Not observed: what a scripted write on an imported schedule does on a live station (gap B1490-G3). The
  export pushes when the master's `lastModified` differs from the one it stored, so a local edit lasts
  until the master changes or the subordinate pulls (block 1469: no merge, no conflict report, no alarm).
- Out of scope: creating or editing the export and import descriptors, and writing to the master.

### Showing that the station recorded a schedule write (`verify_audit`)

The read-back proves the structure, not that the station recorded who changed it. The editor's merge writes its own
records and a BOX set goes through the slot map, so the shapes differ (block 1490 sections 1490.3.3, 1490.7.1 and
1490.7.3, proposal S6, #1338):

- `verify_audit: true` adds one read-only request after the write, the read-back and the settle poll: the same
  AuditHistory read as `n4_read_audit`, with `target` the schedule (it matches the schedule and everything below it),
  `user` the account of the session and `start` the moment the plan was made. `audit_limit` (default 100, 1 to 1000)
  bounds the rows. The reply carries `audit_found` `{history_id, target, user, since, rows, row_count, truncated,
  limits}`; the rows have `n4_read_audit`'s columns (`timestamp`, `operation`, `target`, `slot`, `old_value`,
  `value`, `user`), newest first. Without the argument the reply is unchanged. The dry run reads nothing; its plan
  says the audit will be read.
- A read that cannot be made (no audit history, a refused read, no account name recorded for the session) gives
  `audit_found: null` and a note in `notes`; the write stays as verified as the read-back made it and never fails
  because of the audit.
- `limits` is part of every `audit_found`, including an empty `rows: []`: no rows proves nothing (the history keeps
  500 records by default and rolls, and a write path whose Context has no user name writes none); rows from another
  path are not claimed; rows found show who wrote, not that nobody else's change was lost (a lost update is an
  ordinary `Changed` row); and the slot names are paths under the schedule.
- Observed on a lab station (4.14.0.162, 2026-11-30, the editor's save call, not a BOX set): one `Changed` row per
  changed leaf (`monday/finish`, `tuesday/start`), named by its path under the schedule rather than one row per day;
  rows of one save can share a millisecond, so their order means nothing. `[CERT]` `ScheduleUtil.java:208`.
- Not run on a station: which rows one BOX set of a whole day leaves (one for the day slot or one per child), compared
  with a browser save of the same change (gap B1490-G5). The BOX path through the slot map stays `[INFER]`; until a
  lab run records it, `verify_audit` returns what the station holds and claims nothing about its shape.
- Out of scope: the security history (logins) and deciding whether the records satisfy a compliance rule.

### Writing a schedule: per-day sets, not the editor's save

The stock HTML5 editor does not write a schedule slot by slot. It loads an unmounted copy over a BOX RPC, edits it in
the browser and sends the whole copy back to one station-side call, `ScheduleRpc.save`, which merges it into the live
schedule. `n4_set_schedule` does not call it: it writes each day given, the default output and the events list as
separate component sets (the tool's code has no call to the `schedule:ScheduleRpc` type). The two differ as follows
(block 1490 section 1490.7.1; `[CERT]` = code read on 4.14.0.162, `[CERT-doc]` = this README, `[INFER]` = derived;
nothing in this section was run on a station):

| | Editor: `ScheduleRpc.save` | `n4_set_schedule` |
|---|---|---|
| Unit of one write | The whole copy, merged by name into the live tree: differing values set, every live child the copy lacks removed, new ones added, then reordered. `[CERT]` schedule-rt `ScheduleUtil.java:176-345` | One BOX set per day given (that day's whole `DaySchedule`), one for the default output, one for the events list; a date is a remove or a bare add, then one set per part. `[CERT-doc]` the sections above |
| Permission test | Operator write on the schedule, once in the RPC and once more on the same component in the merge; nothing per slot, and the merge's writes carry no Context. `[CERT]` schedule-ux `BScheduleRpc.java:124-146`, `:242-251`, `ScheduleUtil.java:176-345` | Per slot, by the slot map, when the Context carries the user: an operator slot needs operator write on its component, any other slot admin write; the day slots are not operator slots. `[CERT]` schedule-rt `BWeekSchedule.java:43-49`, baja `BUser.java:902-911`. That a day write is refused to an operator-only user is `[INFER]`: no run |
| Audit record | The merge writes its own `Changed`, `Added`, `Removed`, `Renamed` or `Reordered` record per slot, and only with a user name. `[CERT]` `ScheduleUtil.java:208` | The slot map's `Changed` per set. `[CERT]` as block 1490 section 1490.7.1 cites block 1477 section 1477.2 (not re-read here). The two shapes were not compared on a station (gap B1490-G5); `verify_audit` reads the rows (see above) |
| Race window | Everything changed since the copy was loaded: there is no version token, so a second save removes what the first added. `[CERT]` block 1490 section 1490.6 | One day, or the events list. `[CERT-doc]` `expect_last_modified` narrows it and does not close it (see "Refusing a write on a schedule that changed since it was read") |
| Server-side validation | None beyond decoding: no date-range or overlap check (`ScheduleValidator` runs only in a separate RPC; the overlap check is in the browser), and an exception in the merge is caught, then `copyFrom` runs and the caller sees success. `[CERT]` `ScheduleUtil.java:200-203` | None on the station. The tool refuses before sending an unknown day, a malformed time, an end not after its start, overlapping ranges in a day, a missing or mistyped value, a part the kind lacks and an expired date (`allow_expired`). `[CERT]` `registry.json`, `go/internal/mcpn4/schedule/request.go`. Its code does not compare the start and end of a date range |
| `lastModified` and `execute` | Per changed child through `modified()`, then once more at the end of `save`. `[CERT]` schedule-rt `BAbstractSchedule.java:56-66`, `BControlSchedule.java:205-212`, `:322-326` | Per set, through the same `modified()` hook. `[CERT]` same lines. That a BOX set moves `lastModified` was not observed live (see the section named above) |
| Rollback | Not offered: keep your own copy. `[CERT]` | The inverse sets restore the previous schedule exactly (`n4_rollback`). `[CERT-doc]` "Writing a weekly schedule and its default output" |

The decision is to keep the per-day sets, for three reasons: they are the narrowest write (a racing writer costs one
day or the events list, not everything changed since the read), each has an exact inverse, and mcp-n4 validates
before it sends because the station validates nothing on a save. The cost is that a day write needs more than the
editor's permission (the permissions rule below, `[INFER]`). If a replace-everything operation is ever wanted, it
is an explicit `replace_all: true` that requires `expect_last_modified` (proposed as draft 1 of block 1490; not an
issue yet). `n4_set_schedule` has no such argument today, and calling `ScheduleRpc.save` from the tool is not done.

The rules of block 1490 section 1490.7.2 that apply to the tool:

1. Read the stored shape, not the picture: `n4_read_schedule` first. Ranges are `schedule:TimeSchedule` children of
   `schedule/week/<weekday>/day`; events are `schedule:DailySchedule` children of `schedule/specialEvents`, whose
   slot order is their priority. `[CERT-doc]` "Kinds of schedules" (live on 4.15.6.20, 2026-11-15)
2. Always send `effectiveValue`: the station ignores a range without one. `[CERT-doc]` the same section. The tool
   refuses a range with no value and encodes every range with its `effectiveValue` (`schedule/encode.go:56`).
3. Check before the write: pass `expect_last_modified` from the read just before. `[CERT-doc]` the section named in
   the table
4. Prefer the narrowest write: `weekly` replaces only the days given. The events list is one whole set, so a change
   made to another event after the plan loaded it is overwritten. `[CERT]` for the single set
   (`writeops/schedule_events.go`), `[INFER]` for the overwrite (no run)
5. An imported schedule (a child named `ext`) opens read-only in the editor and `save` does not check it; the tool
   refuses it unless `allow_imported`. `[CERT]` `BScheduleSnapshotHandler.java:157-166`; see "Imported schedules"
6. Keep expired one-time events out: with `cleanupExpiredEvents` true (the default) the `execute` after a write
   deletes a date or date-range event that has ended, with no audit record. `[CERT]` `BControlSchedule.java:88`,
   `:205-212`; the tool refuses such an event unless `allow_expired`
7. The week-of-month values 13 to 15 exist on 4.15 only: the tool refuses one above the station's own range maximum
   and notes that a schedule using them cannot be exported to a station older than 4.15.5. `[CERT]` bytecode
   comparison of 4.14.0.162 and 4.15.6.20, block 1490 section 1490.8; see "Week-of-month values by version"
8. Permissions of the account: `save` needs operator write on the schedule and nothing else; a per-slot write of a
   weekly range needs admin write, because the day slots are not operator slots. `[CERT]` for the flags and the
   rule above, `[INFER]` for the refusal (no run)
9. Make it durable: neither `save` nor the tool's sets write the station to disk; call `n4_save_station` after the
   batch. Auto-save is on by default, wakes every 60 s and saves when more than `stationAutoSaveFrequency` (one
   hour by default) has passed since the last attempt, so an edit can sit in memory for over an hour. `[CERT]`
   baja `StationManager.java:28-41`, platform `BSystemPlatformService.java:385-390`; the consequence is `[INFER]`
   (no station was restarted)

On 4.15.6.20 the classes of the save path are identical to 4.14.0.162 after normalisation (`[CERT]` bytecode, block
1490 section 1490.8). The slot map's behaviour for the tool's column was not compared on 4.15.6.20.

### Recipe: a schedule that drives a point

1. `n4_create_component` the schedule (`schedule:BooleanSchedule`, or the numeric, enum or string
   kind that matches the point) next to the point.
2. `n4_set_schedule` its `weekly` ranges, `default_output` and any `add_special_event`.
3. `n4_create_link` the schedule's `out` to the writable point's `in16`. By convention a weekly
   schedule drives priority level 16, though any level is allowed (Niagara help,
   AboutLinkingWeeklySchedules: "By convention, when linking to a target writable point (with
   16-level priority array), you select In16 among its different priority array inputs. However,
   you are free to select any available input level."). A calendar is not linked: special events
   reference it.

Live on 4.15.6.20: a BooleanSchedule with `default_output` false and a special event for today
(00:00-24:00 true), linked to a BooleanWritable's `in16`, put the point's `out` at true @ 16
("Special Event: Today"); removing the event put both back at false (Default Output).

## Live smoke test

`go/bin/live-smoke` (built from `go/cmd/mcp-n4/live-smoke`; formerly `tools/live_smoke.py`)
drives the real server over stdio (not the library) through the
public tool interface: every write is dry run, token, execute, verdict. It runs the
kitControl thermostat of B1199 inside a scratch folder `McpSmoke`, saves, removes the
folder, rolls the removal back (a required step: a rollback that does not verify fails the
run), removes it again, saves and checks the folder is gone. Without
`--apply` it only prints the scenario and contacts nothing. It launches the Go server
(`--go-bin PATH`, else `MCP_N4_GO_BIN`, else the `mcp-n4` next to `live-smoke`, that is
`go/bin/mcp-n4`; missing is exit 2). On a station that is not tier A (METHODOLOGY section 5) pass the
operator's `--allow-tier-b NAME` or `--allow-tier-c NAME`: the runner hands it to the server and
never adds one itself. A step that does not verify prints its reason under its line. `--report`
needs an existing directory (exit 2 before anything runs).

```
(cd go && go build -o bin/ ./cmd/mcp-n4 ./cmd/mcp-n4/live-smoke)
MCP_N4_USER=<user> MCP_N4_PASSWORD=<secret> \
  go/bin/live-smoke --apply \
    --station <NAME>=https://<host> --station-home <NAME>=<station home dir> \
    --report smoke-report.json
```

Credentials are read only from the environment variables the server reads
(`<PREFIX>_USER` / `<PREFIX>_PASSWORD`, `--credential-env PREFIX`, default `MCP_N4`) and
their values are scrubbed from everything printed or written. The write scope is the
scratch folder plus the station root (needed to create and remove the folder). The
runner refuses to run if `McpSmoke` already exists. After a failed required step it skips
the rest and removes the folder it created. Exit 0 only when every required step is
`verified`; the JSON report lists each step, its verdict and `batch_id`.

## Bench client

`go/bin/n4call` (built from `go/cmd/n4call`) calls tools on a server it starts over
stdio, for a live probe on a station that is not registered in the agent's MCP configuration. Never write a
stdio or socket driver for a live check: `n4call` keeps one server process (one connect session) for the whole
file, so a dry-run token is still valid at its execute, and the scripted scenario is `go/bin/live-smoke` (see
Live smoke test).

```
go/bin/n4call --calls calls.jsonl -- go/bin/mcp-n4 --station <NAME>=https://<host> ...
```

Each line of the file is `{"tool": NAME, "args": {...}}`; with `"write": true` the call is sent
with `dry_run=true` and, only when `--execute` is given, executed with the `confirmation_token`
that dry run returned. Without `--execute` every write is a dry run only (`--dry-run-only` says
so explicitly and excludes `--execute`), so a flag lost on the way to n4call never executes a
write. A destructive write (`n4_remove_component`, `n4_rollback`, `n4_save_station`,
`n4_ack_alarm`, `n4_alarm_force_clear`, `n4_set_tags`, `n4_set_schedule`, `n4_invoke_action`: the server's `destructiveHint`) executes only when the run has
`--execute` and `--allow-destructive` AND its own line carries `"execute": true`
(`{"tool": "n4_remove_component", "write": true, "execute": true, "args": {...}}`); a run with
`--execute` that misses either is refused with exit 2 before the server starts, naming the line.
`"execute"` on a line without `"write": true` is a usage error. A run with writes says on stderr
whether they execute. Output is one JSON line per request (`tool`, `phase`, `error`, `result`);
credential values are masked; the run stops with exit 1 at the first tool error. A dry-run-only
run exits 0 like an executed one: a caller that meant to execute checks for `"phase":"execute"`
lines in the output (or for the stderr line `n4call: dry run only`), never the exit code alone. The server
command line after `--` is the operator's: scopes, tier opt-ins and station homes are whatever it
names, n4call adds nothing.

The server side needs no client discipline: a confirmation token is issued only by a dry run,
keyed by a random per-process key, bound to the tool, the arguments, the plan hash (which names
the connect session) and an expiry, and spent once; a token from another process, another connect
session or no dry run at all is refused (`blackbox.TestATokenFromAnEarlierServerProcessIsRefusedAfterARestart`,
`blackbox.TestAWellFormedTokenNoDryRunIssuedIsRefused`). What a client must not do is chain the dry
run into the execution by default: that is what the n4call rules above prevent.

A laboratory station has no field device to prove device, proxy-point, polling and write work
against: `go/bin/lab-sim` (`go/cmd/lab-sim`) simulates one on loopback (Modbus TCP, a scenario
file, a request log and a control port); see `go/internal/labsim/README.md`.

## Session retros

Every session ends with a retro that proposes kit deltas (never applies them). The read-only
tool `n4_session_retro_draft` (both modes) drafts it from the server's audit and journal;
`go/bin/retro-draft --write --station NAME --state-dir DIR [--since TS] [--dry-run]` (build it with
`cd go && go build -o bin/ ./cmd/mcp-n4/retro-draft`) writes
`retros/YYYY-MM-DD-<station>-session.md` and a `pending` row in `retros/INDEX.md`, both atomically.
It refuses to overwrite without `--force`; `--out-dir` names another retros directory and
`--date` another day (default today, UTC). Nothing is staged as a GitHub issue automatically.
The draft is the server's own drafting code (`go/internal/mcpn4/retro`).

## Run the tests

```
(cd go && go test -count=1 ./internal/mcpn4/... ./cmd/mcp-n4/...)
```

The whole suite is Go. `go/internal/mcpn4/blackbox` drives the real server as a separate process
over stdio against the `boxstation` fake (the test binary re-executes itself as the server, so
no prebuilt `go/bin` is needed). CI runs it in the `go` job (`go test -count=1 ./...`).

The race detector needs its own time limit for that package: `go test` stops a package after 10
minutes by default, and `blackbox` under `-race` takes about 33 minutes (issue #1784). Run it with

```
(cd go && go test -race -count=1 -timeout 60m ./internal/mcpn4/blackbox)
```

The other packages finish inside the default limit.

Test isolation rules:

- Restore anything a test replaces (a package variable, an environment variable, a station
  hook) with `t.Cleanup` or `t.Setenv`, never by hand at the end of the test: a failing test
  would leave the replacement in place for the next one.
- Before merging a test-heavy change, also run the suite in a shuffled order with a few seeds,
  for example `go test -count=1 -shuffle=1 ./internal/mcpn4/...` with 1, 7 and 42.
- Mutation checks follow METHODOLOGY section 8 (`go test -count=1` on both runs,
  `git diff --exit-code` on the mutated file before reading GREEN).

Untested-branch audit (retro 2026-10-03 D2). Before each minor release (`0.X.0`), list the
server lines no test runs with `cd go && go test -coverprofile=cover.out ./internal/mcpn4/... &&
go tool cover -func=cover.out` (the black-box suite drives a separate binary, so it is not in
the profile). Review the uncovered `return err` and refusal branches first, in `writeops` and
`safety`: each one either gets a test or a one-line reason it stays untested in the release
PR. The percentage is a pointer, not a gate. Delete `cover.out` afterwards.

## Versioning

- The kit version is the server version in `go/internal/mcpn4/registry/registry.json`
  (`server.version`), which `initialize` and `n4_describe_session` report.
- There is no kit-local changelog. Entries go in the root `CHANGELOG.md` under a heading of
  the form ``### <kind> — `mcp-n4-kit` vX.Y.Z: <summary>`` (kind: Added, Changed, Fixed, ...).
- When another release is in flight (another writer owns the root `CHANGELOG.md` or
  `VERSION`), put the entry text in the PR body for the release owner to fold.
- Each work unit merges as its own PR; a medium-risk unit is reviewed at its PR, not left
  to the slice budget (METHODOLOGY section 8).

## Evidence (niagara-research)

- B1177: BOX recipe.
- B1192: decode and Status.
- B1179: auth and lock-out.
- B1197: MCP synthesis.
- B1199: live PoC on station `LLM`.

Note: `mcp-n4-kit/` is not covered by the repo pre-push retro gate yet; its Go port under `go/`
is, like every `go/**` change (`.githooks/pre-push`, build-relevant paths).
