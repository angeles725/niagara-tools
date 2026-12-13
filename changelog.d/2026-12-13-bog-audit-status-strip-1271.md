### Added — bog-audit CHECK25-26: a status-stripping converter link that feeds a command or a writable (#1271)

- `bog-audit.sh`: `CHECK25 status-strip-link` (WARN) lists a conversion link whose converter is
  `Status<Numeric|Boolean|Enum>To<plain>` (not `...ToStatus<X>`) into a writable's `in<N>` or into a component that
  feeds a writable; a plain status link and a strip link into a display slot are clean. `CHECK26
  propagate-flags-default` (WARN) lists a link from a point or proxy point into a kitControl math, logic or switch
  object that saves no `propagateFlags`. Both rows read: "status bits are dropped here: set propagateFlags or keep the
  status type end to end". The file is only read; the exit code is unchanged.
- The link record keeps the converter type of a `b:ConversionLink`. `types/logic.md` (BConverter and STRIP) names both
  checks; the converter's null test was read again (`BStatusNumericToBoolean.java:49`, 4.14.0.162).
- Not done: a link into a command action is not read (the file does not say which slots are actions).
- `tests/bog-audit.bats` BA19-BA20 and `go/internal/bogaudit/testdata/truth-status-strip.txt`.
