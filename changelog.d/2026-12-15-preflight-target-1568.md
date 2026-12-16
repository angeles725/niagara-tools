### Added — preflight warns about mismatched build targets (#1568)

- `preflight.sh` prints a `build-target` WARN when a `.build-targets` block's Niagara home or mirror source
  differs from its `niagara_target` in major.minor. It names the block and both versions without changing the
  exit code. `build.sh` still rejects a mismatch for the selected target before Gradle (exit 10).
