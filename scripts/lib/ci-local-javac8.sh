#!/usr/bin/env bash
# shellcheck shell=bash
# lib/ci-local-javac8.sh — the JDK 8 javac contract of scripts/ci-local.sh (#1626). CI's javac is JDK 8: no `--release`, and a
# missing `-d` directory is an error. A local JDK 17+ hides both, so a run replays them: javac8_provision puts a real
# JDK 8 first on PATH when it finds one ($JAVA8_HOME, $JAVA8 (build.sh's name), then KIT_JAVA8_PATHS, default the
# common install globs below), else a private `javac` first on PATH that runs lib/ci-local-javac8-shim.sh over the javac
# found. It prints one `ci-local: javac: ...` row saying which ran, and exports KIT_JAVAC8_KIND (jdk8|shim|none) for
# the gates it starts, and KIT_JAVAC_HOST, the javac PATH gave before a real JDK 8 went first (stub-compile: its baseline
# holds javac 9+'s message text, and a JDK 8 parser words the same errors differently, so it keeps compiling with
# --release 8 on the host's javac, which is where the baseline was recorded). Sourced only, with ROOT and WORK set by the
# caller. Production build.sh is not changed: it reads whatever javac PATH gives it, as in CI.

# shellcheck disable=SC2016  # the globs keep their $HOME for javac8_find's eval
JAVA8_GLOBS='/usr/lib/jvm/java-8-* /usr/lib/jvm/java-1.8.0-* /usr/lib/jvm/temurin-8* /usr/lib/jvm/zulu8* /usr/lib/jvm/jdk8* /usr/local/lib/jvm/*8* /opt/java/jdk8* /opt/jdk8* $HOME/.sdkman/candidates/java/8* $HOME/.jdks/*-8.* $HOME/.jdks/*-1.8*'

# javac8_banner <javac> — the first 10 characters of its -version line ("javac 1.8." for a JDK 8), "" when it is no javac.
javac8_banner() {
  if [ -x "$1" ]; then "$1" -version 2>&1 | head -n 1 | cut -c1-10; fi
  return 0
}

# javac8_find — print the home of the first JDK 8 whose bin/javac says `javac 1.8.`; return 1 when there is none.
javac8_find() {
  local d
  for d in "${JAVA8_HOME:-}" "${JAVA8:-}"; do
    [ -z "$d" ] || [ "$(javac8_banner "$d/bin/javac")" != "javac 1.8." ] || { printf '%s\n' "$d"; return 0; }
  done
  # shellcheck disable=SC2086,SC2016  # the globs (and their $HOME) expand here on purpose
  for d in ${KIT_JAVA8_PATHS-$(eval echo "$JAVA8_GLOBS")}; do
    [ "$(javac8_banner "$d/bin/javac")" != "javac 1.8." ] || { printf '%s\n' "$d"; return 0; }
  done
  return 1
}

# javac8_provision — see the header. Never fails: no javac at all is a named SKIP (stub-compile says so itself).
javac8_provision() {
  local home real banner shim="$WORK/javac8"
  export KIT_JAVAC_HOST; KIT_JAVAC_HOST="$(command -v javac || true)"
  if home="$(javac8_find)"; then
    PATH="$home/bin:$PATH"; export KIT_JAVAC8_KIND=jdk8
    printf 'ci-local: javac: real JDK 8 at %s (%s)\n' "$home" "$("$home/bin/javac" -version 2>&1 | head -n 1)"
    return 0
  fi
  if ! real="$(command -v javac)"; then
    export KIT_JAVAC8_KIND=none
    printf 'ci-local: javac: SKIP: no javac on PATH and no JDK 8 (set JAVA8_HOME); nothing compiles Java in this run\n'
    return 0
  fi
  banner="$("$real" -version 2>&1 | head -n 1)"
  mkdir -p "$shim"
  printf '#!/usr/bin/env bash\nexec bash %q "$@"\n' "$ROOT/scripts/lib/ci-local-javac8-shim.sh" > "$shim/javac"
  chmod +x "$shim/javac"
  PATH="$shim:$PATH"
  export KIT_JAVAC8_KIND=shim KIT_JAVAC8_REAL="$real" KIT_JAVAC8_REAL_MAJOR="${banner#javac }"
  KIT_JAVAC8_REAL_MAJOR="${KIT_JAVAC8_REAL_MAJOR%%.*}"
  printf 'ci-local: javac: shim over %s (%s): no JDK 8 found (JAVA8_HOME); rejects --release and a missing -d directory\n' "$real" "$banner"
}
