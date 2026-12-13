### Added — lint-spa-poll-no-recovery: a fetch helper that reads a lost session as a parse error (#1362)

- New WARN row of `lint-spa-poll-no-recovery`, in any file of the root (not only a poll file): the file calls `fetch(`
  and `.json(` and tests neither `response.redirected`, a `getResponseHeader` nor a string naming a Content-Type
  header or `text/html`. A lost session answers the login HTML page, so every poller fails on a JSON parse error and
  keeps retrying; the row names the first `fetch(` call. Exit 0, 1 under `--strict`.
- The check is per file: a helper that tests the response in another file is judged there, and a content-type test
  anywhere in the file counts. Comments are not read, strings are.
- Existing goldens whose fixtures call `fetch(` and `.json(` (8 of `rules/spapoll/testdata`) gain the new row; their
  other rows and exit codes are unchanged. `tests/lint-spa-poll-no-recovery.bats` SPR20; `types/dashboard.md` names it.
- The kit's dashboard fixture (`fixtures/MinimalDash`, the template of `scaffold-module --type dashboard`) now throws
  `session-ended` in its shared `getJson` for a redirected or `text/html` response, so a new dashboard is born clean.
