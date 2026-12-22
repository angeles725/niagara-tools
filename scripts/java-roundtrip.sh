#!/usr/bin/env bash
set -eu
umask 077
shopt -s globstar nullglob
die() { echo "$1" >&2; exit 2; }
usage='Usage: bash scripts/java-roundtrip.sh (fixed Control fixture only)'
if [[ $# == 1 && $1 == --help ]]; then
  echo "$usage"
  echo 'Set JDK8_HOME, TOOL_JAVA, CFR_JAR, VF_JAR, PROCYON_CP and JADX_CP (docs/JAVA-ROUNDTRIP.md).'
  exit 0
fi
[[ $# == 0 ]] || die "$usage"
engine=Benchmark
prepare() { "$@" 2>/dev/null || die "$engine FAIL setup: $*"; }
root=$(prepare cd -P "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
fixture=$root/tests/fixtures/java-roundtrip
lab=$root/n4-platform/.lab/tmp
for path in "$lab" "$fixture"/{Control,Check}.java; do
  [[ $(realpath -e "$path") == "$path" ]] || die "Missing or linked path: $path"
done
prepare cd "$lab"
bin=${JDK8_HOME:-}/bin

# No inherited JVM options, user configuration or classpath. Scope each home to its run.
jvm() {
  local prefix='' exe=$1
  shift
  if [[ $exe == "$bin/javac" || $exe == "$bin/javap" ]]; then prefix=-J; fi
  env -i PATH=/usr/bin:/bin LC_ALL=C HOME="$PWD" TMPDIR="$PWD" XDG_CONFIG_HOME="$PWD" \
    XDG_CACHE_HOME="$PWD" XDG_DATA_HOME="$PWD" XDG_STATE_HOME="$PWD" timeout --kill-after=5s 60s "$exe" \
    "${prefix}-XX:-UsePerfData" "${prefix}-Djava.io.tmpdir=$PWD" "${prefix}-Duser.home=$PWD" "$@"
}
for cmd in javac java javap; do
  if [[ ${JDK8_HOME:-} != /* || ! -x $bin/$cmd ]] || ! version=$(jvm "$bin/$cmd" -version 2>&1) ||
      [[ ! $version =~ ^(javac\ |(java|openjdk)\ version\ \")?1\.8\.0 ]]; then
    die 'Require JDK8_HOME with Java 8 javac, java and javap'
  fi
done
if [[ ${TOOL_JAVA:-} != /* ]] || ! version=$(jvm "$TOOL_JAVA" -version 2>&1) ||
    [[ ! $version =~ version\ \"(1[7-9]|[2-9][0-9]) ]]; then
  die 'Require TOOL_JAVA pointing to Java 17+'
fi
work=$(prepare mktemp -d "$lab/roundtrip.XXXXXXXX")
echo "Evidence: $work" >&2
original=$work/Original
input=$original/classes/sample/Control.class

compare_evidence() {
  local status=0
  cmp "$1" "$original/$1" || status=$?
  if ((status > 1)); then die "$engine FAIL setup: compare $1" 2>&4; fi
  return "$status"
}

measure() {
  local source=$fixture/Control.java args sources
  if [[ $engine != Original ]]; then
    stage=dependency
    case $engine in
      CFR) [[ ${CFR_JAR:-} == /* && -f $CFR_JAR ]] || return 1
           args=(-jar "$CFR_JAR" "$input" --outputdir src) ;;
      VF) [[ ${VF_JAR:-} == /* && -f $VF_JAR ]] || return 1
          args=(-jar "$VF_JAR" "$input" src) ;;
      Procyon) [[ ${PROCYON_CP:-} == /* ]] || return 1
               args=(-cp "$PROCYON_CP" com.strobel.decompiler.DecompilerDriver -o src "$input") ;;
      JADX) [[ ${JADX_CP:-} == /* ]] || return 1
            args=(-cp "$JADX_CP" jadx.cli.JadxCLI --no-res -d src "$input") ;;
    esac
    stage=decompile
    jvm "$TOOL_JAVA" "${args[@]}" || return 1
    sources=(src/**/Control.java)
    [[ ${#sources[@]} == 1 && -f ${sources[0]} && $(realpath "${sources[0]}") == "$PWD/${sources[0]}" ]] || return 1
    source=${sources[0]}
  fi
  stage=compile
  jvm "$bin/javac" -proc:none -encoding UTF-8 -cp classes -d classes "$source" "$fixture/Check.java" || return 1
  stage=api
  jvm "$bin/javap" -public -classpath classes sample.Control >&5 || return 1
  [[ -s api ]] || return 1
  compare_evidence api || return 1
  stage=outputs
  jvm "$bin/java" -cp classes Check >&6 || return 1
  local lines
  lines=$(wc -l < outputs) || die "$engine FAIL setup: read outputs" 2>&4
  [[ $lines == 1024 ]] && compare_evidence outputs
}

matched=0
for engine in Original CFR VF Procyon JADX; do
  prepare mkdir "$work/$engine"
  prepare cd "$work/$engine"
  prepare mkdir classes src
  { exec 3> log; } 2>/dev/null || die "$engine FAIL setup: log"
  { exec 5> api; } 2>/dev/null || die "$engine FAIL setup: api"
  { exec 6> outputs; } 2>/dev/null || die "$engine FAIL setup: outputs"
  if measure 4>&2 >&3 2>&1; then
    echo "$engine PASS 1024"
    if [[ $engine != Original ]]; then ((matched+=1)); fi
  else
    echo "$engine FAIL $stage"
    if [[ $engine == Original ]]; then exit 2; fi
  fi
done
echo "Matched $matched/4"
[[ $matched == 4 ]]
