# Reclaim reproducible source copies, not evidence

Use this Linux command for **one finished, inactive run**. It is not a fix for [ignored files causing ambiguous citations (#1753)](https://github.com/angeles725/niagara-tools/issues/1753). Never clear a lab just to pass a push gate. Leave the resolver and hooks intact.

From the NEXT root in the [private test environment](../README.md), pass a single directory **name**, not a path. Substitute an actual old run for the example:

```bash
/usr/bin/python3 -I -B n4-platform/lab_retention.py dispatch-abcdefgh
```

The default is a **preview**: `preview: N files, B bytes` counts eligible copies, not guaranteed disk savings. Do not proceed if anyone is using the lab or needs the original exported tree. After independent authorization only, adding `--apply` recomputes eligibility, unlinks only matching files and prints `removed: N files, B bytes`. The development trial runs `--apply` exclusively in temporary synthetic repositories. No automatic cleanup, Git hook or CI task invokes it.

## What qualifies

- One ignored `dispatch-`, `workloads-` or `java-fixture-timing-` run with the runner's eight-character suffix, no indexed entries and a `PASS` record at least seven days old. Both recorded commits must be ancestors of HEAD and both fresh `git archive` SHA-256 values must match `record.json`. Missing history or a different export blocks the plan.
- Only regular, single-link `.go` and `.java` files at least seven days old in `baseline/src` and `candidate/src`, at matching archive paths below `go/cmd`, `go/internal` or the timing export's `build-n4-module-kit/toolbelt/java`, excluding `testdata`. File contents must be byte-identical. Links or nested Git roots along a candidate path block traversal.
- Keep the record, raw streams, logs, review evidence, modified or unrecognized sources, directories, binaries, caches, station kits and backups. The command is deliberately **not** a recursive directory remover. Rebuild missing sources from the recorded commits using the runner's export paths in a separate location.

Exit 0 includes an empty plan; 2 means invalid arguments. Exit 3 means blocked: check the run name, age, record, local Git history, ignored status and file types. Both sides are planned before deletion. Files are rechecked before each unlink; a late I/O error can leave a partial cleanup. Inspect with a new preview, never retry blindly. Use a trusted local filesystem with no concurrent writers or mount changes. This is not a sandbox against another process changing the tree.

## Disposable regression checks

Run `/usr/bin/python3 -I -B n4-platform/test_lab_retention.py` with `TMPDIR` set to a private lab directory. Each test builds a fresh Git repository there and runs its own copy of the public CLI. The fixture never points the removal command at the original checkout.
