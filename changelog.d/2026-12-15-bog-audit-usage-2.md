### Changed — bog-audit: a usage error exits 2

- `bog-audit` exits 2 on a usage error (no bog, no `--module`, an unknown option), as `EXIT-CODES.md` says; an
  unreadable or malformed bog and a module with no component keep 3. Contract change for a caller that read 3 as
  usage.
- `commissioning-verify` folds bog-audit in process and skipped only on 3; it now turns 2 or 3 into its one
  `station-checks` SKIP row (#1551).
