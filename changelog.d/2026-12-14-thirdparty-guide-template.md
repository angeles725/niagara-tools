### Added — third-party libraries: decision table, scaffold --type third-party, template library-module (#1581)

- types/third-party-libraries.md: § Decide (embed with `uberjar` vs a shared library module consumed with `api()` and a
  minimum `vendorVersion`; one consumer embeds, two or more share, a licence that forbids redistribution is neither),
  § Signing, § Licence (LICENSE and NOTICE into META-INF), § Offline builds (a Maven mirror, `--offline`), § JavaScript
  libraries (`rc/vendor` or a shared `-ux` library module and `nmodule/<lib>/rc/...`), § Template and scaffold; Path A
  states that the Niagara plugin's `uberjar` does not relocate (javap of `UberjarCopySpec`), so relocation is the
  unverified Shadow route and `lint-third-party-jar` WARNs `unrelocated:`.
- `scaffold-module.sh --type third-party`: the library fixture with `templates/library-module` over it, a wrapper `-rt`
  with an `uberjar` line, licence files copied into META-INF, a pure test, and a consumer `-rt` with
  `api(project(":<Module>-rt"))`; `--with-doc` is exit 2. `--type library` is unchanged.
- SKILL decision table and BUILD-LOOP § 1 route to the guide and the scaffold type.
