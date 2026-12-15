### Changed — usage errors exit 2 in the remaining tools

Contract change for any caller that checked exit 3 to detect a usage error: the documented convention
(`build-n4-module-kit/EXIT-CODES.md`, `scripts/lib/cli.sh`) is usage = 2, missing prerequisite or environment = 3.
The stderr text of every error is unchanged; only the usage exit moves, and exit 3 keeps meaning an environment
fault (#1551, second part; the first part is `changelog.d/2026-12-15-usage-exit-2.md`).

- `gen-retro-index.sh`, `gen-build-state.sh`, `gen-lint-index.sh`, `kit-state.sh`, `gen-quickref.sh`: an unknown option,
  a second root, no root or (kit-state) no or an unknown view exits 2 (was 3). Contract change for a caller that
  checked 3; a kit with no `retros/`, `toolbelt/` or `BUILD-LOOP.md` and an unreadable header or input stay 3. `n4kit`
  documents the `state` row at 2 and 3.
- `lint-guard-pins.sh`: not exactly one root, or a misplaced `--strict`, exits 2 (was 3). Contract change for a
  caller that checked 3; a root with no `toolbelt/` or `tests/` stays 3.
- `lint-vendor-floor.sh`: no root, an unknown option or a second root exits 2 (was 3). Contract change for a caller
  that checked 3; a root that is not a directory and a `vendor/` that cannot be listed stay 3.
- `kit-cite-resolve.sh`: no card, an unknown option or a `--format` that is neither `tsv` nor `json` exits 2 (was 3).
  Contract change for a caller that checked 3; a missing root or card and a TOOL_ERROR row stay 3, and the pre-push
  gate still skips only that exit 3.
- `module-package-overlap.sh`, `lint-bundled-jar-class-version.sh`, `check-facets-card.sh`: a wrong argument count or
  an unknown option exits 2 (was 3). Contract change for a caller that checked 3; a root that is not a directory, no
  jar and an unreadable file stay 3.
- `commissioning-verify.sh`, `obix-link-audit.sh`, `sweep-fold-audit.sh`: an unknown option, a missing value or
  root, an inconsistent option set (`--bog` without `--module`, `--xml` with `--obix`, a `--table` that is not 1 or
  2) or a malformed `--deltas-since` exits 2 (was 3). Contract change for a caller that checked 3; a missing map,
  xml, INDEX or kit root, no credentials and a failed GET stay 3.
- `host-budget.sh`: an unknown flag, a stray argument or a value out of range (`--pids-pct`, `--disk-pct`,
  `--disk-min-free`, `--gocache-gb`, `--mount`) exits 2 (was 3). Contract change for a caller that checked 3; an
  unreadable cgroup root or `--git` directory stays 3. `ci-local` treats every non-0, non-1 exit alike.
- `sweep-build-state.sh`: a wrong argument count, a missing `--today`, a `--today` or `--max-age` that is not valid
  exits 2 (was 3). Contract change for a caller that checked 3; a missing state, retros or INDEX file stays 3.
- `new-retro.sh`: a bad command line, a slug, `--date` or `--deltas` that is refused exits 2 (was 3). Contract change
  for a caller that checked 3; no `retros/`, no `BUILD-STATE.src.md`, no section to flip and an existing retro stay 3.
- `orient-guard.sh`: a wrong argument count or an option-like argument exits 2 (was 3). Contract change for a caller
  that checked 3; no `HOME` and a root suffix with a `..` segment stay 3.
- `station-snapshot.sh`: fewer than two arguments exits 2 (was 3). Contract change for a caller that checked 3; a
  station that is not a directory, no `sha256sum` and an out-dir that cannot be made stay 3.
- `retro-issues.sh`: a bad command line, or an `--alias` that is refused or given twice, exits 2 (was 3). Contract
  change for a caller that checked 3; an unreadable retro, no denylist for `--apply` and a failed `gh` listing stay 3.
- `kit-ticket.sh`: a bad command line exits 2 (was 3). Contract change for a caller that checked 3; a tickets
  directory or file that cannot be written and a `gh` failure stay 3 (exit 4 is unchanged).
