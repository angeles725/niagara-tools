### Fixed — `schema-risk` compares each type with itself (issue #1814)

- A slot removed or retyped in one type was hidden by a slot of the same name in another type, and a type that was gone
  gave no row: both read SAFE. Rows now name their own type, and a type that is gone is `remove_type`, LOSSY.
- A type's slots are now its own and those it inherits inside the module, nested classes apart. A retype through a
  renamed or moved base is OUTAGE again, a type that stops extending its base is LOSSY, and a trailing slash on a
  folder no longer changes the result.
- Slots declared only as a `newProperty`/`newAction`/`newTopic` field, and qualified or same-line annotations, are
  read; `srcTest` is not. A class declared twice is exit 4.
- A name or type that is not one string literal is OUTAGE; another superclass from outside the module is the new
  row `change_superclass`, LOSSY; a field slot is read whatever initializes it; action and topic are two kinds;
  classes of a module with no types compare inherited slots; a removed override of an outside slot, and `String`
  written as `BString` or `baja:String`, are no change.

### Fixed — input that could not be read no longer reads as clean (issue #1812)

- `schema-risk`: a type that `module-include.xml` declares needs a readable source with its class on each side that
  declares it (a removed type: the before side), and no `.java` may be damaged; else exit 4 and no verdict.
- `n4lint`: a `.java` with a NUL byte, or one that ends inside a comment or a text block, is `cannot scan <path>`,
  exit 3, and no per-file or tree rule reads it. Unbalanced braces are not judged, and rules that read their own
  files are unchanged.
- `lint-vendored`, `lint-vendor-floor`: a directory below `rc/` that cannot be searched for a third-party library is
  an environment fault.
- `lint-jasmine-ux`: an unreadable root, `src` or `srcTest` is exit 3, naming the path.
- `gen-lint-index`: an unlistable `toolbelt/` is exit 3, not "the lint headers are valid".
- `rc-scan`: a scanned file with a NUL byte is exit 3.
- `triage-console`: an empty console says that it is empty; a binary one (a NUL byte and no console record) is exit 3.
