### Fixed — pure tests and `--compile-only` compile with `--release 8` where javac has it (#1566 C4)

- `run-pure-test.sh` (tests and adapters) and `build.sh --compile-only` ask `javac -version`: a javac 9 or later gets
  `--release 8`, so a Java 9+ API is a compile error on a JDK 21 and not only in CI.
- JDK 8's javac has no `--release` and keeps `-source 8 -target 8`; a banner that cannot be read does the same.
- The bats job asserts that `javac -version` reports 1.8 after it sets up Java 8 (`tests/ci-pins.bats` PIN-javac).
