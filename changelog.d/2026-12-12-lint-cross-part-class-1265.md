### Added — lint-cross-part-class

- New `toolbelt/lint-cross-part-class.sh [--strict] <module-root>` (WARN, advisory; issue #1265): WARNs a `Class.forName("<literal>")`
  or `.loadClass("<literal>")` in an `-rt` part whose literal is in a package that a `-ux` or `-wb` part of the same module declares
  and `-rt` does not. Each part is its own jar and class loader and rt must not depend on ux, so the call fails at run time or works
  only where both parts are loaded. A JDBC driver name, a computed name, a class of `-rt` itself and the ux part of another module
  are clean; a `// cross-part-ok: <reason>` comment directly above the call silences it. Rule package
  `go/internal/lint/rules/crosspartclass`; `types/structure.md` § A class of another part loaded by name;
  `tests/lint-cross-part-class.bats` CPC1-CPC4.
- `report-module` runs `lint-cross-part-class` (WARN rows relayed, no verdict row) once on the module root, before
  `lint-ndriver-static-collection`.
