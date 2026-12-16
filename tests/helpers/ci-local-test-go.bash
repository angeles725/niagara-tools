# shellcheck shell=bash

# Each fixture has its own module path on disk. Reuse compiled packages across
# those paths, but rerun every gate test against this fixture's files.
ci_local_test_go() {
  local bin="$BATS_TEST_TMPDIR/go-bin"
  CL_REAL_GO=$(type -P go)
  [[ $CL_REAL_GO = /* ]] || CL_REAL_GO="$PWD/$CL_REAL_GO"
  export CL_REAL_GO CL_GO_DIR="$1/go"
  mkdir -p "$bin"
  tee "$bin/go" >/dev/null <<'GO'
#!/usr/bin/env bash
if [[ $PWD == "$CL_GO_DIR" && ${1:-} == test ]]; then
  shift
  exec "$CL_REAL_GO" test -trimpath -count=1 "$@"
fi
exec "$CL_REAL_GO" "$@"
GO
  chmod +x "$bin/go"
  export PATH="$bin:$PATH"
}
