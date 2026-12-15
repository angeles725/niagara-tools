### Added — type-index: a version-keyed index of an install's types and slots (#1557)

- New `toolbelt/type-index.sh --niagara-home <dir> [--bajadoc <dir>] [--source <dir>] [--out <dir>]` builds
  `~/.cache/niagara-tools/typeindex/<version>.json` (outside the repository; Tridium data is never committed) from the
  `META-INF/module.xml` of every module jar (`module:Type` to class, vendor, version, dependencies), the bajadoc
  `<property>`, `<action>` and `<topic>` declarations of `docDeveloper-doc.jar` (or `--bajadoc <dir>`), and with `--source`
  the `@NiagaraProperty` and `@NiagaraAction` defaults of docSource. Facts only: names, classes, slot kinds, value classes.
- 4.15.6.20: 8826 types in 552 modules, 5678 classes, 7025 properties, 980 actions, 162 topics (3628 defaults with docSource).
- `type-index.sh check` and `type-index.sh slots [--kind action] <module:Type>` read it back; with no index the answer is
  exit 4 and `type index not available, run type-index`, never a pass. `slots --kind action` is the list of action slots
  that bog-audit needs for the link-into-an-action part of #1271 (not wired here).
- Package `go/internal/typeindex`, command `go/cmd/type-index`; the tests build a tiny index from fabricated XML and Java
  (no install needed), `tests/type-index.bats` runs the launcher. `BUILD-LOOP.md` names the tool.
