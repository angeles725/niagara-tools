### Added — `bql-lex` shape checks

- `bql-lex` now FAILs a `from` name with no module prefix (other than `openAlarms` and `ackPendingAlarms`) and a query
  that ends right after `select`, `from`, `where`, an operator, a comma or `order by`. Text that code may still add to is
  not judged as incomplete.
