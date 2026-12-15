### Changed — go/internal/testutil: one set of test fixture helpers instead of a copy per package (#1567 F5)

- `testutil.Must`, `Mkdir`, `WriteFile`, `WriteIn`, `WriteTree`, `ReadFile`, `ReadBytes`; cisteps, hostbudget,
  buildstatefields and lint/rules/structure tests use them, and their private `write`/`writeFile`/`mustRead`/`mustMkdir` are gone.
- `trimSpace` of buildstatefields and delays is `strings.TrimSpace`: identical on ASCII (checked over every 3-byte ASCII
  string) and different only on 19 non-ASCII space code points, none of which occurs in the files those packages read.
