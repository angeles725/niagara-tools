### Added — lint-third-party-jar: a built module jar's embedded libraries are checked (#1581)

- `toolbelt/lint-third-party-jar.sh <jar | part-root | dir-of-jars>` (Go rule `thirdpartyjar`, a RootRule on `n4lint`).
- FAIL: an embedded class above Java 8 (major > 52); `META-INF/versions/` is not read.
- WARN: a third-party package root with no LICENSE, NOTICE or licensed `META-INF/maven` pom; a common library
  (`org/apache/commons`, `com/fasterxml/jackson`, `com/google/gson`, `org/slf4j`, `okhttp3`, `com/github/jknack`) left
  under its own name, which a second module's copy or the boot parent shadows (first dependency wins).
- `report-module` runs it per module on `build/libs`; a module with no built jar is a SKIP row; goldens re-recorded.
- types/third-party-libraries.md § Checking the built jar names the rows and cites the devguide `uberjar` page.
