### Changed — the quick-reference cards' drift is advisory, and `toolbelt/gen-quickref.sh` regenerates them (#1575)

- `toolbelt/gen-quickref.sh [--check]` is the launcher (the `go-tool.sh` pattern of `gen-lint-index.sh`).
- BUILD-LOOP.md §1 routes the launcher.
- A stale card no longer fails a test: `ci-local --changed` runs `gen-quickref.sh --check` as a WARN-only row.
- The tests that read the real guides and lints (`TestCommittedCardsAreCurrent`) run only with `QUICKREF_CHECK=1`.
- The other quickref tests run on a small generated kit, so a change to a lint or a guide cannot fail them.
