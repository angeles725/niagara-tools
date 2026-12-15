#!/usr/bin/env bash
# ci-local-javac8-shim.sh — a `javac` that keeps the two JDK 8 behaviours a newer javac hides from a local run: it has no
# `--release` flag, and it does not create a missing `-d` directory (BW6 failed CI twice on each, #1605, #1626).
# lib/ci-local-javac8.sh puts it first on PATH as `javac` when this machine has no real JDK 8, with KIT_JAVAC8_REAL set
# to the javac behind it. The checks, with JDK 8's own text and exit 2:
#   --release[=<n>]  ->  javac: invalid flag: --release
#   -d <missing dir> ->  javac: directory not found: <dir>
# `-version` answers `javac 1.8.0-kit-shim`, so the scripts that read the banner choose -source 8 -target 8 as in CI; the
# shim then compiles with `--release 8` behind them, so a Java 9+ API is an error as under JDK 8. Options inside an
# @argfile are not read. Everything else goes to the real javac as it is.
set -u

real="${KIT_JAVAC8_REAL:-}"
[ -x "$real" ] || { echo "javac8 shim: KIT_JAVAC8_REAL is not an executable javac" >&2; exit 127; }

reject() { printf 'javac: %s\nUsage: javac <options> <source files>\nuse -help for a list of possible options\n' "$1" >&2; exit 2; }

if [ "$*" = "-version" ]; then echo "javac 1.8.0-kit-shim" >&2; exit 0; fi

keep=() prev="" skip=0 major="${KIT_JAVAC8_REAL_MAJOR:-0}" i=0 args=("$@")
for a in "$@"; do
  i=$((i + 1))
  case "$a" in --release | --release=*) reject "invalid flag: $a" ;; esac
  [ "$prev" != -d ] || [ -d "$a" ] || reject "directory not found: $a"
  prev="$a"
  if [ "$skip" -eq 1 ]; then skip=0; continue; fi
  case "$a/${args[$i]:-}" in -source/8 | -source/1.8 | -target/8 | -target/1.8) [ "$major" -ge 9 ] && { skip=1; continue; } ;; esac
  keep+=("$a")
done
[ "$major" -lt 9 ] || [ "${#keep[@]}" -eq "$#" ] || keep=(--release 8 -Xlint:-options "${keep[@]}")
exec "$real" ${keep[@]+"${keep[@]}"}
