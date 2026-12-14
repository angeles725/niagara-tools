### Added — .build-targets: expected_signer per block and the install's modules path at the end of a run (#1486)

- A `[name]` block takes `expected_signer = <alias>`, replacing BUILD-STATE.md's record for that target.
- A configured alias that differs from the block's signer is exit 10, naming the block.
- A passing `build.sh --target <name>` of a block with `modules_dir` ends with `==> install into: <modules_dir>`.
- A deploy that went through ends with `target <name>: the install's modules path is <dir>` for the same blocks.
- A module with no `.build-targets` file, or a block with neither key, prints and builds as before.
