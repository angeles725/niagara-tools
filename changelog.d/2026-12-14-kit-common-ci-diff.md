### Changed — the dashboard scaffold-diff CI step also checks the emitted kitCommon module exactly (#1572)

- `.github/workflows/ci.yml` step "scaffold-diff (dashboard ...)": the diff against the MinimalDash fixture leaves the
  new `kitCommon` directory out, and a second `diff -r` compares it with `templates/kit-common/kitCommon` after the
  scaffold's own substitution (`com.example` to the vendor's package, `Example` to the vendor).
- `tests/template-drift.bats` declares that `$stderr` comes from `run --separate-stderr` (shellcheck SC2154).
