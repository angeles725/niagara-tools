### Changed — scaffold type list and report-module member count derived from their tables

- `scaffold-module`: the `--type <a|b|...>` part of the usage and the "must be a, b ... or z" unknown-type message are built from the `moduleTypes` table at run time, so adding a type is one table row; the printed text is unchanged for the current types (issue #1613).
- Go tests take the expected type list from the same table and pin the exact text once (`TestTypeListText`); the bats usage checks (BW8, TC-DOC-D) and TC-DOC3 read the list from the scaffold's own usage, and TC-DOC3 also checks that the BUILD-LOOP and `scaffold-module.sh` header lists match it (issue #1613).
- `go/internal/reportmodule/members_test.go`: the member count is counted from the member tables, not pinned as 117, with the first/last anchors and a floor of 100 kept (issue #1613).
