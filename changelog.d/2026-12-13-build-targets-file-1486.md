### Added — build.sh and ng-deploy.sh: --target also selects a block of .build-targets (#1486)

- `<module-root>/.build-targets`: one `[name]` block per Niagara install, with niagara_home, jdk, modules_dir and more.
- `build.sh --target <name>` builds against the block's home, JDK, niagara_target and plugin_version.
- `ng-deploy.sh --target <name>` sets NIAGARA_HOME, NIAGARA_USER_HOME, JAVA_HOME and STATION_MODULES_DIR from the block.
- An unknown target or a file that does not read is exit 10; a home of another major.minor than its block is exit 10/55.
- `build.sh --target` now accepts `--first-deploy` when the file exists; without the file nothing changes.
- build-verify.md § Build target and the BS-multi-target bats use the file; the expected signer stays in BUILD-STATE.md.
