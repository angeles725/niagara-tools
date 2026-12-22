### Changed — `n4lint` scans each Java file once and is about a third faster

- The tokens, stripped lines and comments of a file are computed once and shared by every rule; each rule gets a copy,
  so nothing a rule writes into them reaches another one (#1793).
- Three patterns that backtracked over every line now run only on lines that can match.
- Rows, exit codes and stderr do not change. Peak memory is higher on large trees, because the tokens are kept while a
  tree rule keeps the file.
