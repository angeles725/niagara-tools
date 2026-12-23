# Readable local names in Java views (NEXT)

Decompilers write `var12` when a class has no local names. This tool copies a directory of views and
renames **only** those locals. Real names, line numbers, comments and every other token stay as they were.
Use the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md) and JDK 17+. Keep the results private.

```sh
javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$TMPDIR" -proc:none -d "$TMPDIR/classes" scripts/JavaName*.java
java -XX:-UsePerfData -Xss16m -cp "$TMPDIR/classes" JavaNames views-dir new-dir > report.tsv
```

`new-dir` must not exist and must be outside `views-dir`. Exit 0 means every view has a row; 2 is a usage or read error.

- `report.tsv`: `path generated fromUse fromType status`. `generated` counts every generated local, also those that keep
  their name, so an `unchanged` view can still contain `varN`. Status `renamed` or `unchanged` is copied;
  `syntax`, `encoding`, `unproved` and `too-deep` are reported and **not** written.
- `new-dir/names.tsv`: `path line old new origin`. Each renamed view also ends with a comment that counts its inferred names.

**A new name is a guess that helps reading, not a recovered name.** `type` names repeat the declared type.
`use` names come from the first of these that applies, and are read only from the same file:

1. Where the value starts: `getUnitName()` gives `unitName`, `get("speed")` gives `speedValue`, `obj.limit` gives `limit`,
   and an element of `names` gives `name`.
2. The only parameter of `setLimit` gives `limit`; the one of `equals` gives `other`.
3. Where it goes: a field, the argument of `setLimit(value)` or `setLimit(value, context)`, an array `index`, a `count` that is
   incremented on its own, a returned `result`. A local that is assigned again, or cast on the way, and goes to two different places takes
   neither name. A local that a `for` both tests and steps is an `index`. `result` gives way to a type that says more (`errorType`, `bytes`).

Prefixes (`f_name`) and constants (`MAX_VALUE`) are spelled as locals: `name`, `maxValue`.

One- and two-letter member names are ignored, because obfuscated classes use them, and so is `object`, which says less than any type.

Before writing, the result is parsed again: tokens must match except for the planned names, and each name must
point at the same declaration as before. This covers fields and locals in the file; a name that the member
already uses is never chosen. A local used inside an anonymous class, or a local class with a supertype, keeps its
`varN` name: that class may inherit a field with the new name from a file this tool does not read. A local whose name is also a plain `case` label
keeps it too: the label may be an enum constant. It does not check that the original view matches its class file.
