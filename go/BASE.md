# The base: who owns what, and where new code goes

Read this page before you add or change a check. It is the short version; [README.md](README.md) has every package.

## One home per concept

| You need to | Use | Never |
|---|---|---|
| Read Java: comments, literals, tokens, methods, brackets, annotations | `internal/javasrc` | a new regexp for a comment, a string or a `)` |
| Read JavaScript, XML and `.bog`, Kotlin build scripts, HTML text | `internal/jssrc`, `xmlsrc`, `ktssrc`, `htmltext` | a second reader |
| Know a type, its slots, kinds and defaults | `internal/typeindex`, through `internal/lint/rules/indexed` in a rule | a list of slots typed by hand |
| Parse arguments, walk folders, print rows, choose the exit code | `internal/lint` (`Spec`, `Finding`) | an own command line or walk |
| Arguments of a call, statements, waivers above a line, calls into a private method, a `-wb` path | `internal/lint/rules/linescan` | a copy in the rule |
| Handlers, engine callbacks, hot writes | `rules/postpermission`, `rules/callbacks`, `rules/hotwrite` | a second list of names |
| Compare `X.Y.Z` versions | `internal/vendorversion` | a second comparison |
| Run git | `internal/gitcmd` | `exec.Command("git")` |

## What may import what

`cmd` → command packages and rules → helper packages (`linescan`, `callbacks`, `hotwrite`, `indexed`) → `lint` → readers.

- A reader imports no rule and no command.
- A rule imports no other rule. The five exceptions and their reasons are in
  `internal/filesize/relations_test.go`, which fails on a new one.
- The kit does not import `internal/mcpn4`.

## Add a check

Touch these files and no others:

1. `internal/lint/rules/<name>/<name>.go`: `Spec()` and the rule; its doc comment says what it reads and its limits.
   Start from `rules/noforcedgc`, a small one. A file cut short is an error: see how `rules/driverscaffold` uses `f.End()`.
2. `internal/lint/rules/<name>/<name>_test.go` and `testdata/`: one case that gives the row, one that is clean. The format of a case
   is the doc comment of `internal/lint/rules/golden/golden.go`.
3. `internal/lint/rules/advisory.go`: the import and the `Spec()` that register it (`rules.go` is at its 200-line limit).
4. `../build-n4-module-kit/toolbelt/lint-<name>.sh`: the wrapper; copy the shape of `lint-lifecycle-guard.sh`. Its header
   is the contract that the user reads; each `# Mutation:` line names a defect that its bats file catches.
5. `../tests/lint-<name>.bats`: the wrapper from outside: a row, a clean run, `--strict`, an empty root.
6. `internal/reportmodule/members.go`, or `notInReport` in its `completeness_test.go` with the reason.
   A new member adds rows to the cases in `internal/reportmodule/testdata/`.
7. The card in `../build-n4-module-kit/types/` that teaches the correct form, with one line naming the check.
8. `../changelog.d/<date>-<topic>.md`.
9. Run `gen-lint-index.sh` and `gen-quickref.sh` in `../build-n4-module-kit/toolbelt/`: they write `INDEX.md` (not tracked)
   and `quickref/`.

First run the rule on real modules. When it finds nothing there, do not keep it.

[README.md § Adding a lint rule](README.md#adding-a-lint-rule) explains each field of `Spec`.

## Rules for the code

- A helper, an option or a layer needs two real uses today.
- Code that cannot be read (no permission, cut short, not closed) is an error or a row. It is never a clean result.
- A row is a defect. When correct code gives one, correct the check or delete it.
- Before a second copy, join the first one. Where two copies differ, one of them is usually wrong.
- `gofmt`, `go vet`, `staticcheck` and `go test ./...` pass with no open row. An exception is a comment with its reason
  beside the line.
