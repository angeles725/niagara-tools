### Fixed — one Bash reader for the two errexit lints (#1792)

- `lint-shell-subst-errexit` no longer loses its place after `$'it\'s'`, after a `case` arm inside `$( )`, after
  `${1%)}` inside `$( )` or in backticks, and it reads backtick substitutions, so scripts can get new SE1 rows. Text
  in a `<<\EOF` or `<< \EOF` heredoc is no longer read as code, so a row that came only from such a body is gone.
- `lint-bats-errexit` no longer loses its place at a comment or a `case` arm inside `$( )`, at `${a#'}'}` or at a
  heredoc opened as `cat<<EOF`, and no longer panics on some files that are not bats.
- Both rules now exit 3 and name the line when a quote, a substitution or a heredoc is left open.
