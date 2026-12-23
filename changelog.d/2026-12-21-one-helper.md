### Fixed — `n4kit`: three lint rows that shared helpers now get right

- `lint-subscribe-loop` no longer warns on a `subscribe(` after the block of a loop whose body is an unbraced `if`, and
  no longer crashes (exit 2) on a file that ends inside a condition.
- `lint-log-flood` reports a log that follows the block of an unbraced guard; it was counted as guarded.
- `lint-ord-target-context` no longer takes a line inside a text block as its `// ord-context-ok:` waiver.
- The bracket, statement, annotation, parameter, waiver and version helpers that existed several times now have one
  home each; no other lint row changes.
