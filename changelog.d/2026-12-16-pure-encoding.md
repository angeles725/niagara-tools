### Fixed

- build-n4-module: `run-pure-test.sh` reads Java sources as UTF-8 for tests and optional adapter checks, so a JDK 8 host using the C locale no longer rejects non-ASCII source text. (#1568)
