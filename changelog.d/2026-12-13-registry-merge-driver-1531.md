### Added — registry.json merges by tool name: a git merge driver, and surface_test derives its tool list (#1531)

- `scripts/registry-merge.sh` (`go/internal/registrymerge`): two branches that each append a tool merge with no edit.
- Per tool: theirs when theirs changed it, ours otherwise; theirs' new tools go after ours' own additions.
- It refuses, leaving the conflict, on a changed `server` or `cli`, a removed tool or non-JSON.
- `.gitattributes` names the driver; `scripts/install-hooks.sh` sets it (CONTRIBUTING.md § 6.1).
- `blackbox/surface_test.go` takes `readTools` from the registry instead of a hand list.
