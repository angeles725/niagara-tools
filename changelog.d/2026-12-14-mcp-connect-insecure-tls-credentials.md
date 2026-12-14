### Changed — mcp-n4: connect refuses credentials on a station without certificate verification unless allowed

- `n4_connect` no longer sends the Basic credentials to a station on `--insecure-tls` (its certificate is not
  verified) unless the operator started the server with `--allow-insecure-tls-credentials NAME` for that station.
  Without it the call fails before any request: `n4_connect refuses to send credentials to station NAME: it is on
  --insecure-tls ... start the server with --allow-insecure-tls-credentials NAME to allow it`.
- The flag is repeatable and per station, like `--allow-tier-b`; a name that is not a configured station is a start
  error. Stations with verified TLS behave as before. `n4_create_user` keeps its own `--allow-insecure-tls-passwords`.
- Documented in `mcp-n4-kit/README.md` next to `--insecure-tls`, in the `--help` text, the `n4_connect` description
  and the skill. `live-smoke` passes the flag through when given (it never adds it).
- Action for operators: a server started with `--insecure-tls NAME` must add `--allow-insecure-tls-credentials NAME`.
