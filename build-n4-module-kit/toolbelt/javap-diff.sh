#!/usr/bin/env bash
# javap-diff.sh — compare one class (or only some of its members) between two Niagara installs, read-only, with a verdict nobody has to doubt.
#
# A probe that loops `javap` over two installs and diffs the text prints "identical" for a class missing in both jars (the error text is what is compared),
# for a failed javap, and for a method match that found nothing. An "identical" nobody can trust is worse than none: a lint or a table built on it
# inherits the lie. This helper prints a verdict only when both sides were really read, and stops with exit 3 and a named cause otherwise. [ev: issue #1329]
#
# Usage:  javap-diff.sh [--show] [--min-lines N] [--] ROOT414 ROOT415 MODULE-JAR-GLOB CLASS [METHOD-REGEX]
#   ROOT414 / ROOT415  install roots (the directory that holds modules/; a directory that directly holds the jars also works): nothing is hardcoded
#   MODULE-JAR-GLOB    jar name or glob inside modules/, quoted so the shell does not expand it (e.g. 'history-rt.jar'); several matches are exit 3
#   CLASS              fully qualified class name (nested classes: 'pkg.Outer$Inner', quoted)
#   METHOD-REGEX       optional awk ERE matched against each member signature line; only matching members are compared
#   --show             after the verdict print a unified diff of the changed members
#   --min-lines N      javap output shorter than N lines is an error (default 10)
# Stdout, first line: IDENTICAL | DIFFERENT | MISSING-414 | MISSING-415 | MISSING-BOTH, then detail lines.
# Exit:   0 IDENTICAL · 1 DIFFERENT · 2 MISSING-* (a class or jar absent on a side, named on stderr; stdout starts MISSING-*) or usage (an unknown option, a wrong argument count, a
#         non-numeric --min-lines; stdout empty) · 3 error and NO verdict (a root that is not a directory, an ambiguous glob, a javap failure that is not "class not found", output under --min-lines, a METHOD-REGEX that matches no member)
# Errors go to stderr and never print IDENTICAL. Needs javap and unzip on PATH and bash >= 4.4 (shopt -s inherit_errexit; exit 3 with a message otherwise).
# No scratch files (the comparison reads process substitutions), no network, no version control. VCS-free by design. Stays bash: a by-hand probe over javap and unzip plus one awk normaliser; a port would only redo the awk.
#
# What IDENTICAL proves, for the members compared (the whole class, or those whose signature matches METHOD-REGEX): the same members with the same
# signatures, modifiers, throws clauses and field constants; per method the same instruction sequence with the same operands, the same control-flow shape
# (every branch and switch target lands on the same instruction ordinal) and the same exception ranges and handlers. It does NOT prove byte-identical class
# files or the same constant-pool layout (indexes are ignored), anything outside the compared members, annotations, StackMapTable, LineNumberTable, InnerClasses,
# invokedynamic bootstrap arguments, or the same source. DIFFERENT is no behavioural change until the --show diff is read ([INFER] unless the instructions are cited).
#
# Normalisation (javap -p -c -constants): constant-pool indexes (#N) are removed; ldc_w folds to ldc and goto_w to goto; the bytecode offset of each instruction is
# replaced by its ordinal inside the method, and every branch target, switch key and target, and exception-table range is KEPT, written @ordinal; everything else
# (opcodes, operands, symbolic comments, field constants) stays literal; a javap line it does not recognise is kept verbatim, never dropped.
# Mutation: JD10 -- dropping the class-not-found check prints IDENTICAL for a class absent in both jars (tests/probe-helpers.bats)
# Mutation: JD11 -- dropping the empty-method-match check prints IDENTICAL for a regex that matches nothing (tests/probe-helpers.bats)
# bash >= 4.4 is required (shopt -s inherit_errexit); fail early with a clear message on older bash
if [ -z "${BASH_VERSINFO:-}" ] || [ "${BASH_VERSINFO[0]}" -lt 4 ] || { [ "${BASH_VERSINFO[0]}" -eq 4 ] && [ "${BASH_VERSINFO[1]}" -lt 4 ]; }; then
  echo "javap-diff.sh: bash >= 4.4 is required (this is ${BASH_VERSION:-unknown})" >&2; exit 3
fi
set -euo pipefail
shopt -s inherit_errexit

SHOW=0; MINL=10
while [ $# -gt 0 ]; do
  case $1 in
    --show) SHOW=1; shift ;;
    --min-lines) MINL=${2:?--min-lines needs a number}; shift 2 ;;
    --) shift; break ;;
    -*) echo "javap-diff.sh: unknown option $1" >&2; exit 2 ;;
    *) break ;;
  esac
done
if [ $# -lt 4 ] || [ $# -gt 5 ]; then
  echo "usage: javap-diff.sh [--show] [--min-lines N] [--] ROOT414 ROOT415 MODULE-JAR-GLOB CLASS [METHOD-REGEX]" >&2; exit 2
fi
R14=$1; R15=$2; GLOB=$3; CLS=$4; RE=${5-}
case $MINL in ''|*[!0-9]*) echo "javap-diff.sh: --min-lines must be a number" >&2; exit 2 ;; esac
command -v javap >/dev/null || { echo "javap-diff.sh: javap not on PATH" >&2; exit 3; }
for r in "$R14" "$R15"; do [ -d "$r" ] || { echo "javap-diff.sh: root is not a directory: $r" >&2; exit 3; }; done

# resolve the jar on one side: prints the path, or returns 2 when no jar matches, 3 when several match
resolve_jar() {
  local root=$1 dir f; local -a hits=()
  dir=$root/modules; [ -d "$dir" ] || dir=$root
  shopt -s nullglob
  for f in "$dir"/$GLOB; do [ -e "$f" ] && hits+=("$f"); done
  shopt -u nullglob
  [ ${#hits[@]} -eq 0 ] && return 2
  if [ ${#hits[@]} -gt 1 ]; then echo "javap-diff.sh: glob '$GLOB' matches ${#hits[@]} jars in $dir" >&2; return 3; fi
  printf '%s\n' "${hits[0]}"
}

# normalise raw javap -p -c -constants text from stdin into table lines: SIGNATURE<TAB>INSTRUCTION-COUNT<TAB>BODY (lines joined by \037)
norm() {
  JD_RE=$RE awk '
  function conv(off,   k) { if (off in ord) return "@" ord[off]; if (off+0 > maxoff) return "@end"; return "@?" off }
  function emit(   i, o, body, n, t, r, a, b, c, ty, p) {
    if (sig == "") return
    if (re != "" && sig != "CLASS" && sig !~ re) { reset(); return }
    if (re != "" && sig == "CLASS") { reset(); return }
    n = 0; maxoff = -1; delete ord
    for (i = 1; i <= nl; i++) if (kind[i] == "I") { ord[off[i]] = n++; if (off[i]+0 > maxoff) maxoff = off[i]+0 }
    body = ""
    for (i = 1; i <= nl; i++) {
      t = txt[i]
      if (kind[i] == "I") {
        split(t, p, /[ \t]+/); o = p[1]
        if (o == "ldc_w") { sub(/^ldc_w/, "ldc", t) } else if (o == "goto_w") { sub(/^goto_w/, "goto", t) }
        if (o ~ /^(if[a-z_]*|goto|goto_w|jsr|jsr_w)$/ && p[2] ~ /^[0-9]+$/) { t = o; sub(/_w$/, "", t); t = t " " conv(p[2]) }
      } else if (kind[i] == "C") {            # switch case line "key: target"
        split(t, p, /: */); t = p[1] ": " conv(p[2])
      } else if (kind[i] == "E") {            # exception row: from to target type
        split(t, p, /[ \t]+/); r = p[1]
        ty = t; sub(/^[0-9]+[ \t]+[0-9]+[ \t]+[0-9]+[ \t]+/, "", ty)
        t = "try [" conv(p[1]) ".." conv(p[2]) ") -> " conv(p[3]) " " ty
      }
      body = body (body == "" ? "" : "\037") t
    }
    printf "%s\t%d\t%s\n", sig, n, body
    reset()
  }
  function reset() { sig = ""; nl = 0; insw = 0 }
  function add(k, t, o) { nl++; kind[nl] = k; txt[nl] = t; off[nl] = o }
  function squeeze(s) { gsub(/[ \t]+/, " ", s); sub(/^ /, "", s); sub(/ $/, "", s); return s }
  BEGIN { re = ENVIRON["JD_RE"]; sig = ""; nl = 0; insw = 0 }   # via ENVIRON: awk -v would eat backslashes in the regex
  { sub(/\r$/, "") }
  /^Compiled from/ { next }
  /^[^ \t]/ {
    if ($0 == "}") { emit(); next }
    emit(); sig = "CLASS"; add("L", squeeze($0), ""); next
  }
  /^  [^ \t]/ { emit(); sig = squeeze($0); next }
  /^[ \t]*$/ { next }
  /^ +Code:$/ { next }
  /^ +Exception table:$/ { next }
  /^ +from +to +target +type$/ { next }
  {
    line = $0
    if (insw && line ~ /^ +\}$/) { insw = 0; next }
    if (insw && line ~ /^ +(-?[0-9]+|default): *[0-9]+ *$/) { add("C", squeeze(line), ""); next }
    if (line ~ /^ +[0-9]+: [a-z]/) {
      o = line; sub(/^ +/, "", o); offn = o; sub(/:.*/, "", offn); sub(/^[0-9]+: */, "", o)
      cmt = ""; ops = o
      i = index(o, "//")
      if (i > 0) { cmt = substr(o, i); ops = substr(o, 1, i - 1) }
      gsub(/#[0-9]+,?/, "", ops)
      if (cmt != "") { sub(/InvokeDynamic #[0-9]+:/, "InvokeDynamic #N:", cmt); sub(/Dynamic #[0-9]+:/, "Dynamic #N:", cmt) }
      t = squeeze(ops " " cmt)
      if (t ~ /^(tableswitch|lookupswitch)/) insw = 1
      add("I", t, offn); next
    }
    if (line ~ /^ +[0-9]+ +[0-9]+ +[0-9]+ +(Class|any)/) { add("E", squeeze(line), ""); next }
    add("X", squeeze(line), "")          # anything unrecognised is kept verbatim, never dropped
  }
  END { emit() }
  '
}

jar14=""; jar15=""; rc14=0; rc15=0
jar14=$(resolve_jar "$R14") || rc14=$?
jar15=$(resolve_jar "$R15") || rc15=$?
[ "$rc14" -eq 3 ] || [ "$rc15" -eq 3 ] && exit 3

fetch() { # side jar -> prints raw javap text; sets nothing; returns 0 ok, 2 class missing, 3 error
  local side=$1 jar=$2 out rc=0
  out=$(javap -p -c -constants -cp "$jar" "$CLS" 2>&1) || rc=$?
  if [ "$rc" -ne 0 ]; then
    case $out in
      "Error: class not found"*|*"class not found: $CLS"*)
        # Java 8 javap skips a classpath entry it cannot open and says "class not found":
        # only a jar that lists its entries can say the class is missing.
        if ! unzip -l "$jar" >/dev/null 2>&1; then
          echo "javap-diff.sh: javap could not read $side $jar (not a readable jar) for $CLS: $out" >&2; return 3
        fi
        return 2 ;;
    esac
    echo "javap-diff.sh: javap failed (exit $rc) on $side $jar for $CLS: $out" >&2; return 3
  fi
  case $out in "Error:"*) echo "javap-diff.sh: javap reported an error on $side: $out" >&2; return 3 ;; esac
  printf '%s\n' "$out"
}

miss14=0; miss15=0; raw14=""; raw15=""
if [ "$rc14" -eq 2 ]; then miss14=1; echo "javap-diff.sh: no jar '$GLOB' under $R14" >&2
else rc=0; raw14=$(fetch 4.14 "$jar14") || rc=$?
  if [ "$rc" -eq 2 ]; then miss14=1; echo "javap-diff.sh: class $CLS not in $jar14" >&2; elif [ "$rc" -ne 0 ]; then exit 3; fi; fi
if [ "$rc15" -eq 2 ]; then miss15=1; echo "javap-diff.sh: no jar '$GLOB' under $R15" >&2
else rc=0; raw15=$(fetch 4.15 "$jar15") || rc=$?
  if [ "$rc" -eq 2 ]; then miss15=1; echo "javap-diff.sh: class $CLS not in $jar15" >&2; elif [ "$rc" -ne 0 ]; then exit 3; fi; fi

if [ $miss14 -eq 1 ] && [ $miss15 -eq 1 ]; then echo "MISSING-BOTH  $CLS"; exit 2; fi
if [ $miss14 -eq 1 ]; then echo "MISSING-414  $CLS  (present in 4.15: ${jar15##*/})"; exit 2; fi
if [ $miss15 -eq 1 ]; then echo "MISSING-415  $CLS  (present in 4.14: ${jar14##*/})"; exit 2; fi

for side in 14 15; do
  v=raw$side; n=$(printf '%s\n' "${!v}" | wc -l)
  if [ "$n" -lt "$MINL" ]; then echo "javap-diff.sh: javap output for 4.$side has only $n lines (< $MINL); refusing to compare (use --min-lines for a genuinely tiny class)" >&2; exit 3; fi
done

t14=$(printf '%s\n' "$raw14" | norm); t15=$(printf '%s\n' "$raw15" | norm)
m14=$(printf '%s' "$t14" | grep -c . || true); m15=$(printf '%s' "$t15" | grep -c . || true)
if [ -n "$RE" ] && [ "$m14" -eq 0 ] && [ "$m15" -eq 0 ]; then
  echo "javap-diff.sh: method regex /$RE/ matches no member in either $CLS (4.14 or 4.15)" >&2; exit 3
fi

# compare member by member: awk reads both tables through process substitution (no scratch files).
# A side with no member must feed awk an EMPTY stream, not one blank line (printf '%s\n' "" is one blank line, which used to
# become a blank ONLY-414/ONLY-415 member and made differing=N one too high); tbl() prints nothing for an empty table, the awk
# script also skips blank lines, and it tells the two files apart by FILENAME, not by FNR==NR (an empty first file
# would make FNR==NR true while reading the second one).
tbl() { if [ -n "$1" ]; then printf '%s\n' "$1"; fi; }
report=$(awk -F'\t' '
  $0 == "" { next }
  FILENAME == ARGV[1] { a[$1] = $3; ia[$1] = $2; order[++na] = $1; next }
  { b[$1] = $3; ib[$1] = $2; if (!($1 in a)) onlyb[++nb] = $1 }
  END {
    for (i = 1; i <= na; i++) { k = order[i]
      if (!(k in b)) print "ONLY-414\t" k
      else if (a[k] != b[k]) print "CHANGED\t" k "\t4.14 instr=" ia[k] " 4.15 instr=" ib[k] }
    for (i = 1; i <= nb; i++) print "ONLY-415\t" onlyb[i]
  }' <(tbl "$t14") <(tbl "$t15"))
ninstr=$(printf '%s\n' "$t14" | awk -F'\t' '{s += $2} END {print s+0}')
scope="whole class"; [ -n "$RE" ] && scope="members matching /$RE/"
if [ -z "$report" ]; then
  echo "IDENTICAL  $CLS  ($scope: members=$m14 instructions=$ninstr)"; exit 0
fi
echo "DIFFERENT  $CLS  ($scope: 4.14 members=$m14, 4.15 members=$m15, differing=$(printf '%s\n' "$report" | wc -l))"
printf '%s\n' "$report" | sed 's/^/  /'
if [ "$SHOW" -eq 1 ]; then
  printf '%s\n' "$report" | awk -F'\t' '$1 == "CHANGED" {print $2}' | while IFS= read -r s; do
    echo "--- $s"
    diff -U2 <(printf '%s\n' "$t14" | awk -F'\t' -v s="$s" '$1 == s {print $3}' | tr '\037' '\n') \
             <(printf '%s\n' "$t15" | awk -F'\t' -v s="$s" '$1 == s {print $3}' | tr '\037' '\n') | tail -n +3 || true
  done
fi
exit 1
