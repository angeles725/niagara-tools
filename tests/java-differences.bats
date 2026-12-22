#!/usr/bin/env bats
# shellcheck disable=SC2154  # stderr from run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  cd "$BATS_TEST_TMPDIR" || return 1
  local java=java
  if [[ -n ${JAVA_HOME_17_X64:-} ]]; then java="$JAVA_HOME_17_X64/bin/java"; fi
  cli=(env -i HOME="$PWD" PATH="$PATH" LC_ALL=C.UTF-8 "$java" -XX:-UsePerfData
       -Djava.io.tmpdir="$PWD" -Duser.home="$PWD" "$BATS_TEST_DIRNAME/../scripts/JavaDifferences.java")
  printf 'key\towner\tkind\tsignature\tparameters\tsummary\treferenceLine\tcandidateLine\tstatus\n' > report.tsv
  expected=$'key\towner\tkind\tsignature\tstatus\tline\thint\totherLine'
}

row() {
  local ref='' view='' status=$5
  case $status in
    reference-only) ref=$4 ;;
    candidate-only) view=$4 ;;
    matched) ref=$4; view=$4 ;;
  esac
  printf '%s\t%s\t%s\t%s\t\t\t%s\t%s\t%s\n' "$1" p.A "$2" "$3" "$ref" "$view" "$status" >> report.tsv
  if [[ $status != matched ]]; then
    expected+=$'\n'"$1"$'\tp.A\t'"$2"$'\t'"$3"$'\t'"$5"$'\t'"$4"$'\t'"$6"$'\t'"${7:-}"
  fi
}

check_report() {
  local before
  before=$(cksum report.tsv)
  run --separate-stderr "${cli[@]}" report.tsv
  [ "$before" = "$(cksum report.tsv)" ]
  [ "$status" = 0 ]
  [ -z "$stderr" ]
  [ "$output" = "$expected" ]
}

@test 'unique qualification suggestions retain both original rows and line numbers' {
  row a type 'public class A extends p.Parent' 1 reference-only qualification 2
  row a method 'public instance void f(java.util.Map)' 4 reference-only qualification 5
  row a type 'public class A extends Parent' 2 candidate-only qualification 1
  row a method 'public instance void f(Map)' 5 candidate-only qualification 4
  row a field 'public static int N' 6 matched
  check_report
}

@test 'do not pair competing overloads, conflicting packages, changed returns or different views' {
  row x method 'public instance int f(q.X)' 2 reference-only review
  row x method 'public instance int f(r.X)' 3 reference-only review
  row x method 'public instance int f(X)' 4 candidate-only review
  row x field 'public instance q.X field' 5 reference-only review
  row x field 'public instance r.X field' 6 candidate-only review
  row x method 'public instance long g(java.util.Map)' 7 reference-only review
  row x method 'public instance int g(Map)' 8 candidate-only review
  row y method 'public instance long g(Map)' 9 candidate-only review
  check_report
}

@test 'one-sided constructors and incomplete comparisons stay visible without invented matches' {
  row a constructor 'public instance A()' 1 reference-only no-arg-constructor
  row b constructor 'public instance A()' 3 candidate-only no-arg-constructor
  row c constructor 'public instance A(int)' 2 reference-only review
  row d '' '' '' syntax unavailable
  row e '' '' '' ambiguous unavailable
  row f '' '' '' owner-mismatch unavailable
  check_report
}

@test 'reject malformed rows without printing an earlier partial report' {
  row a constructor 'public instance A()' 1 reference-only no-arg-constructor
  printf 'invalid\n' >> report.tsv
  local before
  before=$(cksum report.tsv)
  run --separate-stderr "${cli[@]}" report.tsv
  [ "$before" = "$(cksum report.tsv)" ]
  [ "$status" = 2 ]
  [ -z "$output" ]
  [ "$stderr" = 'JavaDifferences: invalid JavaReference row 3' ]
}
