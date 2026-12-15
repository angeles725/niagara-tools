### Added — module-package-overlap: packages that two module jars of an install both carry (#1581)

- `toolbelt/module-package-overlap.sh [--counts] <modules-dir>` (Go `pkgoverlap`), read-only: one OVERLAP row per
  package held by two or more jars, with the jars, how many class names they share and each pair's module.xml
  relation (`b -> a (direct)`, `(via c)`, or `unrelated`); `--counts` prints the SUMMARY row alone.
- Why: the module class loader takes a class from the first dependency that holds it and never loads a later copy
  (corpus B1125), so a package in two unrelated jars is where an embedded library is silently shadowed.
- First read-only sweep, counts only: a stock 4.15.6.20 install, 742 jars, 41 overlapping packages, 37 with an
  unrelated pair, 37 with a same class name; a 4.14.0.162 supervisor install, 997 jars, 149, 130 and 118.
- BUILD-LOOP § 1 and the SKILL decision table link types/third-party-libraries.md.
