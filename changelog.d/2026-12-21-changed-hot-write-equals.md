### Fixed — `lint-changed-hot-write` counts `p.equals(a)` like `p == a`

- A busy `changed()` whose branches compare the property with `equals`, or with the property on the right side, gave no
  row. The row now says "branches on 'p'". (#1800)
