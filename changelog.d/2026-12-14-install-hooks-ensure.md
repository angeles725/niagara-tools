### Added — install-hooks `--check` / `--ensure`; post-merge keeps hooks, drivers and skills current (#1535)

- `scripts/install-hooks.sh --check` is read-only: exit 0 when `core.hooksPath` and every merge driver the installer
  writes match, else exit 1 with one line per missing or different item, naming the fix.
- `--ensure` writes only what is missing when the hooks are already active, silent when nothing is to do. An unset or
  custom `core.hooksPath` is left alone: it never opts a clone in and never overrides a custom path.
- Both read the one table the installer writes, so a driver added there later is covered with no further change.
- `.githooks/post-merge` runs `--ensure` after a pull (one `WARN` line on failure, never blocks). Commit, rewrite and
  checkout hooks set `INSTALL_HOOKS_ENSURE=0`; the installer's own post-merge run does too: no recursion.
- Skills: after a pull, `.githooks/skill-drift-warn` reinstalls, per harness, a copy proven to be an unmodified earlier
  kit version (its sha256 equals the file at a commit of the last 200 of HEAD's history for it, the prompt file
  rendered as the installer renders it) and prints one line. `--force` is passed only after that proof, to that harness.
  A locally edited copy keeps the WARN naming the `--force` fix; `SKILL_DRIFT_REINSTALL=0` turns the reinstall off.
- `ci-local --changed` gets a soft gate: a `WARN` when `install-hooks.sh --check` fails; skipped when `CI` is set.
