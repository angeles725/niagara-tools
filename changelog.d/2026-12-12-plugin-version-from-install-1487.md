### Changed

- `build-verify.md` § Build target & plugin version and the `--plugin-version` header of `toolbelt/build.sh` no longer carry the hand-kept install → gradle-plugin table (it had no row for 4.15.6.x). They say each install ships one plugin and give the command that asks the install: `ls <niagara_home>/etc/m2/repository/com/tridium/niagara-module/com.tridium.niagara-module.gradle.plugin` (issue #1487). A passing `preflight.sh` / `check-target-version.sh` row (`plugin <version> shipped by <install>`) is Go code and remains.
