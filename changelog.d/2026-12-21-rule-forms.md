### Fixed — code forms the lint rules did not see (issue #1808)

- `lint-delays` judges each branch of a ternary, and no longer takes `Math.max(..)` or a floored helper as a floor when
  more arithmetic follows it: a subtraction is a FAIL; an addition or a product with a name, or a division, is a WARN.
  Adding or multiplying a positive literal keeps the floor.
- `lint-write-path` reads a `b:ConversionLink` in `--bog` as a link.
- The dynamic slot rule reads `else add(name, v)` and `return add(name, v)` as calls, not declarations, unless the class
  declares its own `add` of that arity.
- The action handler rule sees `new Thread(() -> this.doStart())` and `Outer.this.doStart()`.
- The history context rule no longer counts `update(` on a name the file declares only as something other than a
  connection, so a digest beside a connection is no edit.
