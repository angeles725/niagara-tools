### Added — the dashboard scaffold ends a lost session once and stops polling (#1362)

- `scaffold-module --type dashboard`: `services/api.js` throws an error with `sessionEnded` set for a redirected or
  `text/html` answer. `store.js` runs `endSession()` on it: the poll timer stops, one message is published
  (`cfg.sessionEndedText`) and the page goes to `cfg.loginUrl` once. A later poll sends no request. A network failure
  or an HTTP error stays an ordinary error and keeps polling.
- `api.isSessionImportError(e)` matches a lazy chunk's `text/html` import error; its catch calls `store.endSession()`.
- New node spec `srcTest/rc/spec/<Module>SessionSpec.js` (mocked fetch) and `tests/scaffold-module-session.bats`; the
  module map lists the spec. `types/dashboard.md` names the pattern.
- Not done: no live check against a station whose session expired; the two-stations-one-cookie cause is still `[INFER]`.
