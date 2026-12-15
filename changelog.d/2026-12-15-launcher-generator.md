### Added — `toolbelt/gen-launchers.sh` generates the body of 145 identical toolbelt launchers from `toolbelt/launchers.tsv` (#1551)

- `toolbelt/launchers.tsv` lists each generated launcher (`name`, `binary`, `args`, `lead`); `gen-launchers.sh` rewrites only the body, from `set -u` to the end of the file, and keeps the hand-written `#` header byte for byte (the lint index and the docs read it).
- `gen-launchers.sh --check` exits 1 and names each listed launcher whose body differs from the table; usage errors exit 2, environment errors exit 3.
- `ci-local --changed` runs the check as a hard gate when a toolbelt script or the table changes, and `go test ./internal/launchergen` runs it over the real toolbelt, so CI fails a hand edit of a generated body.
- The first table holds only the launchers whose body is the same stanza apart from the tool name; running the generator over the tree changes no byte. The launchers with a `-h` block, `--data`, an environment variable or their own logic, and `scaffold-module.sh`, stay hand-written.
