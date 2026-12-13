### Added — verify-module auditor-tamper: the auditor setters in bytecode (#1209)

- New default check `auditor-tamper`: a class whose constant pool names an audit-removing setter is reported.
- The names are `Sys.setAuditor`, `Nre.auditor` and `Nre.setSecurityAuditor`, as in `lint-auditor-tamper`.
- WARN naming each class and its names, FAIL under `--strict`; a clean jar and a non-class entry print no row.
- Reflection is not seen. Part 3 of #1209; parts 1 and 2 shipped in PR #1516.
