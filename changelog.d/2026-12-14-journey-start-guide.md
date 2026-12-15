### Added — the start guide moves into the kit, with PREREQS.md and a "Start here" section (#1563)

- `build-n4-module-kit/docs/how-to-create-an-n4-module.md`: the end-to-end guide, scrubbed of client names and local
  paths, its block citations rewritten as `[ev: corpus Bnnn]` (kit-cite-resolve --strict: 74 resolved).
- `build-n4-module-kit/PREREQS.md`: Java 8, Go, ext4 under WSL, node with acorn and eslint, bats, and the exit code
  each tool gives when one is missing; linked from the README, whose "Start here" lists the reading order.
- `corpus-index.md` no longer says the guide lives in the research repository.
