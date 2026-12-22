### Fixed — the low-severity leftovers of the install attack (#1821)

- The NEXT Java fixture cache publishes a template with one rename: a run killed at that point no longer leaves a
  template that every later run refuses.
- `lab_retention.py --all` no longer spends minutes on a document with long runs of name characters (129 s to 13 s on
  an existing lab, same report).
- `lab_retention.py <run>`, with or without `--apply`, is blocked by the same marks and unsafe entries as `--all`
  (a `running` or `.lock` file, for example), because it deletes.
- The lint of the Bats suites reads a `<<\EOF` here-document as data: it reads Bash with the shared reader
  (`go/internal/shsrc`).
