### Added — lint-web-static-state: a static field of a web class that every request shares (#1561)

- New `toolbelt/lint-web-static-state.sh [--strict] <src-root>` (WARN): in a class that extends `BWebServlet`,
  `BServletView` or `HttpServlet` (directly or through a class of the same root), a static field that is not final and
  a static final `SimpleDateFormat`, `java.util` collection or `StringBuilder`. A servlet is one object that every request
  thread calls, so such a field races, and one user's data can reach another's answer. Unmodifiable, concurrent and
  immutable-factory initializers, loggers, `Type`, constants, `Atomic*` and `ThreadLocal` are clean;
  `// web-static-ok: <reason>` above the field waives one. A `-wb` part, `srcTest/` and a part's `test/` and `build/`
  are not read.
- Rule package `go/internal/lint/rules/webstaticstate`; `tests/lint-web-static-state.bats` WSS1-WSS4. `report-module`
  runs it on every artifact's `src/` (112 members, goldens re-recorded). Guide: `types/servlet-write.md` § Concurrency.
- Sweep over the kit's templates, fixtures and labs, read-only: 0 rows (none of them holds a web class).
