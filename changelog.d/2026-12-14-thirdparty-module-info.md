### Fixed — lint-third-party-jar does not read a Java 9 module descriptor as a class (#1581)

- `module-info.class` (class major 53, a Java 9 module descriptor) is skipped: a Java 8 VM never loads it as a class,
  so a stock module jar that ships one was reported as FAIL. Found by running the lint read-only on an installed jar.
- Test: a `module-info.class` of major 53 in a jar is clean (`thirdpartyjar_test.go`, `TestRows`).
