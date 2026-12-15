### Added — bql-lex: check BQL strings with Niagara's own BqlTokenizer on a bare JVM (#1556)

- `toolbelt/bql-lex.sh` (Go `go/cmd/bql-lex`, `go/internal/bqllex`) lexes every BQL string literal of `.java` and
  `.js`, the `bql:` ORDs of `.bog` and `.px` (zipped or XML) and the code of `.md` guides, or `--query <bql>`, with
  the install's `BqlTokenizer` (`bql-rt.jar`, `baja.jar`, `nre.jar`): one JVM start, the helper class compiled once
  into the cache dir.
- One `OK`/`FAIL <tokenizer error>: <query>` row per query with `file:line`, then a SUMMARY. Exit 0 all OK, 1 any FAIL,
  2 usage, 3 no install or jar (never a pass), 4 no `java`/`javac`. A query built at run time is counted as skipped.
- Lexing only: `types/queries.md` § 10 states the reach (no type-spec or slot check; that needs a station).
  BUILD-LOOP.md routes it and says why it is not a `report-module` member (it needs an install and a JDK).
- Sweep of the kit (`.`): 107 queries, 106 OK, 1 FAIL (a `top ?` placeholder in a lint fixture), 45 sketches skipped.
