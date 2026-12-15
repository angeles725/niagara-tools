### Fixed — history-chart store passes the eslint function-length rule

- `chart-store.js` `create()` was 85 lines (limit 60), a WARN that failed TC-HC2 in CI. Its functions now take a shared context object and `create()` only wires them; TC-HC7 mutations follow the new text.
