# Readable local names in Java views (NEXT)

Decompilers write `var12` when a class has no local names. This tool copies a directory of views and
renames **only** those locals. Real names, line numbers, comments and every other token stay as they were.
Use the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md) and JDK 17+. Keep the results private.

```sh
java -XX:-UsePerfData -Xss16m scripts/JavaNames.java views-dir new-dir > report.tsv
```

`new-dir` must not exist and must be outside `views-dir`. Exit 0 means every view has a row; 2 is a usage or read error.

- `report.tsv`: `path generated fromUse fromType status`. Status `renamed` or `unchanged` is copied;
  `syntax`, `encoding`, `unproved` and `too-deep` are reported and **not** written.
- `new-dir/names.tsv`: `path line old new origin`. Each renamed view also ends with a comment that counts its inferred names.

**A new name is a guess that helps reading, not a recovered name.** `type` names repeat the declared type.

Before writing, the result is parsed again: tokens must match except for the planned names, and each name must
point at the same declaration as before. This covers fields and locals in the file; a name that the member
already uses is never chosen. It does not check that the original view matches its class file.
