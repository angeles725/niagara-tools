### Added — lint-migration-readiness (#1574)

- New `toolbelt/lint-migration-readiness.sh [--strict] <module-root>` (WARN, advisory, never FAIL; issue #1574): the
  module code that breaks when the Niagara release that leaves Java 8 arrives. Seven categories, each row named by it:
  `security-manager` (`SecurityManager`, `AccessController.doPrivileged`, `Policy`, `java.security.acl`),
  `jvm-internals` (`sun.*` and unsupported `com.sun.*`), `reflection` (`setAccessible(true)`, `getDeclared*` in a file
  that names a baja or tridium class), `javaee-removed` (`javax.xml.bind`, `javax.activation`, ...), `thread-stop`
  (`Thread.stop`/`suspend`/`resume`), `finalizer` and `java8-flags` (`-source 8`/`-target 8`, `sourceCompatibility`,
  Maven and Ant forms, in a build file with no `--release`).
- A module with any row ends with one `ADVISORY migration-summary` row: the count per category and an effort, S up to
  5 rows, M up to 25, L more. A clean module prints nothing.
- `types/java-migration.md` (new, routed from `skill/SKILL.md`): what each category means and the fix, with the
  official-help citations; `types/security.md` § 11 points to the lint for `doPrivileged` sites.
- Rule package `rules/migrationreadiness`; `tests/lint-migration-readiness.bats` MR1-MR4.
- `report-module` runs it once per module (WARN and ADVISORY rows relayed, no verdict row).
- Sweep, counts only (read-only run): the kit's 4 fixtures and 2 runnable templates, 0 rows; the kit's `tests/fixtures`
  (64 roots), 1 row (`security-manager`, a `doPrivileged` in a lint fixture); the client module roots (18 scanned),
  1 row (`security-manager`, effort S), 0 in the other six categories and 17 modules clean. Every `setAccessible` seen
  in client trees is in test code, which the lint does not read.
