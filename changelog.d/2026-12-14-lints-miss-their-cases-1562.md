### Fixed — lints that missed the pattern they name (#1562)

- `lint-no-md5-credential-digest`: the credential words are matched as words, not substrings (`pin` no longer fires on
  mapping, shipping, pinned or spinner; `userPin`, `PIN_CODE`, `BPassword`, `credentials` still do), and the MD5 call
  is matched on tokens: `getInstance( "MD5" )` split over lines and any `DigestUtils.md5*` call now count.
- `lint-trust-all-tls`: a verifier passed by name (a constant or local assigned an always-true lambda or anonymous
  class, a method returning one, `new X()` of a class whose `verify()` only returns true) is a row; the statement
  boundary test at the `setExemptionApprover(` call is an exact token match.
- `lint-no-system-out`: `System.out/err` `format`, `write` and `append` are rows, and so is a `PrintStream` variable
  assigned `System.out/err` or a `PrintStream`/`PrintWriter` built on them (reported at that line).
- `lint-post-permission` header: the `BComponent.post` citation is `BComponent.java:1259-1262` (4.15.6.20).
- `templates/service-job` `ModuleAExport.line()`: a field that starts with `= + - @`, a tab or a CR gets a leading `'`
  (CSV formula injection); a plain number such as `-5` is unchanged. `TC-SVC4` and a pure JUnit test pin it.
