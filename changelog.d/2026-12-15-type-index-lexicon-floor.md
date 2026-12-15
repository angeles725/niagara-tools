### Added — lint-type-spec checks lexicon keys and dependency floors against the type index (#1557)

- `type-index.sh build` records each module's lexicon key names (the root `<module.xml name>.lexicon` of its jars;
  names only, never a value) beside the types and slots; the build line reports the count (4.15.6.20: 20943 keys in 199
  modules). An index file is read with its keys sorted, so a hand-written one works.
- `lint-type-spec` flags a lexicon key that neither the target registry nor the module's own `module.lexicon` has, read
  from `%lexicon(module:key)%`, `Lexicon.make("m").getText("k")` (also through a bound variable) and the exception
  forms: FAIL with the nearest keys, WARN through `Lexicon.get` and for a key of the module's own lexicon. An index built
  before lexicons were recorded gives one SKIP row with the `type-index.sh --niagara-home <install>` command.
- `lint-type-spec` reads a part's `*.gradle.kts`: a written dependency floor above the version the install has of that
  module is a FAIL, one below its major.minor a WARN; a registry type in a type context of a part whose script declares
  no dependency on its module is a WARN. `lint-vendor-floor` is the browser-API floor of vendored JavaScript and is
  not involved; the 3-part floor form stays L7 of `lint-structure`.
- Guide: `types/module-wiring.md` § 4.9. Refs #1271: the link-into-an-action check in `bog-audit` is still open.
