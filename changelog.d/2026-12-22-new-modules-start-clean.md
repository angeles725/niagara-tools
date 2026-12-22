### Fixed — every new module starts clean (issue #1823)

- `scaffold-module.sh --type library` ships one pure class (`model/Limit`) with its test, so the first `build.sh`
  builds and verifies, and `split-package-check.sh --strict` ends in 0.
- Display names, gradle descriptions and other visible text take the new module's name; no scaffold type keeps
  "Minimal ...", "skeleton" or a literal `<Module>`.
- The template READMEs say, in numbered steps, how to add the template to an existing module; `bounded-queue` ships
  `FullPolicyTest`, which a strict module's map requires.
- The dashboard login's `lint-private-api-import` WARNs are explained beside the imports and in its README.
- The skill lists every scaffold type and gives `add-concern` its `--root`; the dashboard guide names the command that
  runs the scaffold's specs; `run-pure-test.sh` looks for jars under `GRADLE_USER_HOME` when it is set, then `~/.gradle`.
- `lint-third-party-jar` no longer takes the own package of a library, which declares no type, for third-party code.
