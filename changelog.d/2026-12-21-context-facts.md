### Added — `n4kit --context-json --module <dir>` gives the module's type facts (#1771)

- A new `types` section lists each framework `module:Type` the module names (Java imports and slot annotations,
  `module:Type` strings, `<on type>`), most used first, with the kind, type, default and flags of its slots from the
  type index. Slots that differ only in a trailing number and are otherwise equal share one line (`in2..in7`).
- The type index now records slot flags, read from the bajadoc and, where it is silent, from the source annotations.
  A slot whose flags no source states is `unknown`, never none. Rebuild an existing index with
  `toolbelt/type-index.sh build`; until then it loads as before and the section says flags are unknown.
- The Niagara version is the first the module states: `niagara_target` in `BUILD-STATE.md`, `.build-targets`,
  `niagara_home` in `gradle.properties`, the pinned Gradle plugin; else the only installed index. The first line says
  which version was used and why. An index of another release is never used.
- With no index for that version, the section is one `not verified` line, and the status and exit code are unchanged.
- The section holds at most 4096 bytes, outside `--budget`, and counts the types it left out. A type the index lacks is
  marked `not found in the index`.
- Without `--module` the JSON is unchanged. The usage line and the help now name the flag.
