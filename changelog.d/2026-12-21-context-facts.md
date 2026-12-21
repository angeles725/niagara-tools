### Added — `n4kit --context-json --module <dir>` gives the module's type facts (#1771)

- A new `types` section lists each framework `module:Type` the module names (Java imports and slot annotations,
  `module:Type` strings, `<on type>`), most used first, with the kind, type and default of its slots from the type index.
  The index records no slot flags, and the section says so.
- The index version is the `niagara_target` of the module's `BUILD-STATE.md`. With no target or no index, the section is
  one `not verified` line, and the status and exit code are unchanged.
- The section holds at most 4096 bytes, outside `--budget`, and counts the types it left out. A type the index lacks is
  marked `not found in the index`.
- Without `--module` the JSON is unchanged. The usage line and the help now name the flag.
