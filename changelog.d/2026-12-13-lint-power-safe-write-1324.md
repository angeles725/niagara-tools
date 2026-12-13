### Added — lint-power-safe-write (#1324)

- New `toolbelt/lint-power-safe-write.sh [--strict] <src-root>` (WARN, advisory; issue #1324): WARNs a module write of a
  station file with no temp file, no sync or no atomic move in the class. A write is `new FileOutputStream(`,
  `new FileWriter(`, `Files.write*(`, `Files.newOutputStream(` or a `BIFile`'s `getOutputStream()`; a station file is
  one the class anchors (`file:^`, `^^`, `getStationHome`, `BIFile`, `BFileSpace`). The row names the missing steps.
- Clean: a temp file synced and moved over the target, `powerSafeSave`, a servlet response stream, a path with no
  station anchor, a `persistence:` line in the nearest `MODULE-MAP.md`, `// power-safe-ok: <reason>` above the write.
- `lint.DeclaresPersistence` (moved from `lint-dashboard-write-save`, behaviour unchanged) and `lint.PersistenceAbove`
  read the `persistence:` line. Rule package `rules/powersafewrite`; `types/logic.md` names the lint;
  `tests/lint-power-safe-write.bats` PSW1-PSW4.
- `report-module` runs `lint-power-safe-write` (WARN rows relayed, no verdict row) on every artifact's `src/`.
