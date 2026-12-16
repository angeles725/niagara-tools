### Added

- `kit-state.sh set-field` previews `api_inventory` using the quoted summary after
  `api_inventory:` from `api-inventory.sh --state-line`. It refuses to print or replace
  free-text notes and does not change how other commands validate them (#1568).
- `kit-state.sh set-field` still previews by default. Put `--apply` before the module root
  to save one version or API inventory summary in a hand-kept `BUILD-STATE.md`. Use `unknown`
  to clear a declaration. An existing lock or failed update returns exit 3 (#1568).
- `kit-state.sh set-field --apply` checks the writer lock even for a no-op. Exit 3 names a
  busy lock and distinguishes a saved value from a failed update if cleanup fails (#1568).
