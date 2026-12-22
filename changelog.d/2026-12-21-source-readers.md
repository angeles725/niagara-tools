### Fixed — source readers: a parenthesis in a literal, and `/` in JavaScript

- A `(` or `)` inside a string, a character literal or a comment no longer changes where a Java annotation ends. The
  lint rules, `slot-coverage`, `schema-risk`, `bog-audit`, `wiring-map` and `verify-module` share one reader (#1788).
  An annotation inside a block comment is no slot for any of them; `schema-risk` and the CS4 check of
  `lint-config-sanity` used to count one.
- The JavaScript lexer reads a keyword after `.` or `?.` as a property name, and tells a division from a regular
  expression after `)` and `}` by what they closed, so `lint-subscribe-js` no longer loses the code that follows
  (#1790).
