### Added — verify-live: a read-only live check after a deploy, with a receipt in BUILD-STATE (#1573)

- `toolbelt/verify-live.sh` (`go/internal/verifylive`) asks a station through mcp-n4 whether it runs the module:
  connect, each loaded part at the deployed version, every `module.xml` type resolved, the components of a spec file
  with their slots and type, no severe log record of the module's categories (an unreadable log is a SKIP).
- It never writes to the station: no `--allow-writes`, no `--execute`, read tools only; tests count the writes.
- It writes `live_verify: <ts> <station> ok|fail <summary>` into the module's own BUILD-STATE.md envelope, in place.
- Exit 0 ok, 1 a check failed, 2 usage, 3 no station, credentials or tool, 4 connect failed; in BUILD-LOOP § 6.a,
  `n4kit verify` and `EXIT-CODES.md`. Credentials come from the environment only; `--insecure-tls` needs its opt-in.
- The fake station of `live-write-check` gained a read side (modules, types, components, log) for the tests.
- `ng-deploy.sh --verify-live NAME=URL` (or `VERIFY_LIVE` in the env file) runs it last, after the closing lines,
  with the module, the jars of the mode and the module's own record; `VERIFY_LIVE_SPEC` and `VERIFY_LIVE_ARGS` add a
  spec file and arguments. A check that does not pass is exit 56 after the deploy went through. Without the flag a
  deploy is unchanged.
