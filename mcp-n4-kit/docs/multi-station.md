# Several stations from one mcp-n4: design (#1543, item 4)

Status: **design only, nothing here is implemented.** It records the options so the choice is made once, before
any code, and says what each one costs.

## The problem

A host that works on four stations runs four `mcp-n4` processes, one per station (a launcher per station, each with
its own `--credential-env`). Each process lists the same tools. Before #1543 that was four times 393 KB of
`tools/list` in every model request. The short listing, `n4_help` and `--tools` profiles (#1543, items 1 to 3) cut
the weight of one list; they do not remove the repetition. With the default `all` listing and four processes the
list is still four times the list of one.

## What the server is today

Facts from the code, because the options differ in what they have to change:

- One process already knows several stations: `--station NAME=URL` is repeatable and `n4_connect(station=NAME)`
  opens one of them. It **replaces** the session: there is one `session.Context.Session` at a time, so the
  process serves one station at a time.
- Credentials are per process, not per station: `n4_connect` reads `<PREFIX>_USER` and `<PREFIX>_PASSWORD` with
  the one `--credential-env PREFIX` (`readtools/connect.go`). Two stations with different accounts need two
  processes, or a reconnect with other environment values, which a running process cannot get.
- The authentication-failure latch (`session/latch.go`, 30 s minimum) and the secret scrub (`SetSecret`,
  `AddSecret`) belong to the one `Context`: a lock-out on one station would block calls to every station of the
  process. The latch is keyed to a credential fingerprint, which is what lets a connect with other credentials
  through.
- A write is bound to the session that planned it: a confirmation token issued in an earlier station session is
  refused ("Could not find Server Session" and a new `n4_connect` kills every pending token), and a journal batch
  records its `station_name`. The write budget (`--max-writes`) is per process, whatever the station.
- `lastConnect` (jsonrpc) is the arguments of the one `n4_connect` a lost session is reopened with.

So the single process is not the limit of "which stations"; the limits are one session, one credential pair and
one latch.

## Options

### A. A `station` argument on every tool, resolved against the configured stations

Each tool gets an optional `station`; the server keeps one session per station (a pool). Reads would not need
`n4_connect` first.

- Credentials: a per-station source is required: `--station NAME=URL` plus `--credential-env NAME=PREFIX`
  (a repeatable form; the bare `PREFIX` stays the default for every station without one).
- Schema cost: a property on 107 tools, an estimated 60 bytes each, so about 6 KB. It is
  paid by every tool even when one station is configured, unless the property is added only when two or more
  stations are configured.
- Cost in the server: the session pool, a latch and a scrub secret per station, per-station `lastConnect`, and a
  rule for every stateful tool. Writes are the hard part: a token and the journal batch would have to carry the
  station chosen per call. Every existing write test assumes one session.
- Risk: an agent that forgets `station` on a write acts on the wrong station. That is the failure the current
  design avoids by making the session explicit.

### B. `n4_use_station`, or `n4_connect` as the switch

The session stays single; the agent switches it. `n4_connect` already does this, so the new piece is only
per-station credentials: `--credential-env NAME=PREFIX`.

- Schema cost: none. The list is the list of one process.
- Credentials: per station, from the environment of the process, as in A.
- Latch and scrub: they follow the active session. A token issued in an earlier station session is refused, as
  after a reconnect today, so a token planned on one station cannot be used on the other.
- Cost: small. The change is in how `n4_connect` picks `PREFIX` for the NAME, plus tests for the latch across a
  switch (a lock-out of station X must not block the connect to station Y with other credentials; the
  fingerprint already allows it).
- Limit: one station at a time. A comparison of two stations (a diff, a fleet table) is sequential: connect,
  read, connect, read, with a snapshot tool between. That is how `n4_behavior_snapshot` and `n4_health_snapshot`
  work already, files on the machine and a diff of two of them.

### C. Keep one process per station and trim the list instead

Four processes, each started with `--tools <profile>` for what that station is used for.

- Schema cost: four times the profile. With `--tools core` (see README) it is a small fraction of today's list.
- No code beyond #1543. Credentials, latch and tokens stay per process, which is the isolation a lab with a
  production neighbour wants.
- The repetition remains, smaller.

## Recommendation

1. Do C now (it is shipped with #1543): launch each station with the profiles it needs. It removes most of the
   weight and keeps the isolation.
2. Implement **B** next, as its own issue: per-station credentials for `n4_connect`
   (`--credential-env NAME=PREFIX`, repeatable, the bare form kept as the default). One server then serves all four
   stations with one list, one session at a time, tokens that cannot cross a station, and no new schema.
3. Do not implement A unless a real need for two live sessions at once appears (a cross-station diff in one
   call). If it does, build it on B and for read tools only: a write keeps the explicit session, so a token and the
   journal never have to name a station chosen per call.

Open questions before B is coded:

- The name of the credential flag: an extension of `--credential-env` (`NAME=PREFIX`, a value without `=` is the
  default) keeps one flag, but changes a documented one; a new `--station-credential-env NAME=PREFIX` leaves it
  alone and adds a flag to the usage text.
- Whether a switch should close the session of the previous station explicitly (it does today) and say so in the
  `n4_connect` reply (`previous_station`).
- The secret scrub holds one secret per session; a switch must replace it, not add to it, or the scrub grows with
  every station used.
