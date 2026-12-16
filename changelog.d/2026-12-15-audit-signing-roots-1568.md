### Changed — signing-root audit in Go

- `scripts/audit-signing-roots.sh` builds and runs `go/internal/signingaudit` on demand (#1568 rO2).
  The audit runs the full `lint-structure` in process for each module, keeping the first L15 finding
  per root and the existing report format. No client files are changed.
- As before, a missing kit lint or a lint that cannot run exits 3. A missing Go toolchain when
  the audit needs rebuilding also exits 3.
