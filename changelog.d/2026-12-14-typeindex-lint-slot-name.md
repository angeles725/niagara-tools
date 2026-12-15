### Added — lint-slot-name: a slot name the type does not have, a slot held as another kind, a mirrored default (#1557)

- New `toolbelt/lint-slot-name.sh [--strict] --version <v> [--index-dir <dir>] <root>` reads the index of `type-index.sh`
  and checks the slot names of `*.java`, `*.js`, `*.bog` and `*.palette` where it knows the receiver: a Java variable
  declared with an indexed class (imports resolve it), `this`, or no receiver in a class that extends one (its own
  `@NiagaraProperty`, `@NiagaraAction` and `@NiagaraTopic` names count); a BajaScript variable assigned from
  `baja.$("module:Type")`; the bare `<p n>` (no `t=`, no `h=`) and the `<a n>` of a bog or palette. A name on no class of the
  chain is a WARN (a dynamic slot is not in the index; `BComponent`, `BComplex` and `BFolder` are not judged, nor a name the
  file adds with `add("name", ...)`); a name that is a slot of another kind is a FAIL (`getAction("enabled")` of a property).
- A property with `// tridium-default: module:Type.slot` on the line above says it mirrors a Tridium default: a
  `defaultValue` that differs from the docSource literal in the index is a WARN, and an index built without `--source` gives
  an ADVISORY row. `// slot-name-ok: <reason>` waives a Java or script row. With no index: exit 4, never 0.
- This answers "which slots are actions" for #1271: `type-index.sh slots --kind action <module:Type>`. bog-audit does not
  read it yet (`go/internal/bogaudit` is outside this change).
- `report-module` runs it with `--target-version` (SKIP row without an index); members 110 to 111, goldens re-recorded.
  `types/module-wiring.md` § 4.8; rule package `rules/slotname`; `tests/lint-slot-name.bats` SN1-SN4.
- Sweep (4.15.6.20): kit fixtures, templates and test fixtures give 0 rows; Tridium's own docSource (2670 files) gives 67
  WARN and 0 FAIL, all a variable declared with a base class and a slot of a subclass, or a probe of a dynamic slot.
- `go/internal/typeindex`: `Annotations`, `Index.Extends`; the rows of `lint-type-spec` share `rules/indexed` with this lint.
- Not done: the lexicon key check and the dependency floor check of #1557; a link into an action in bog-audit (#1271).
