#!/usr/bin/env bats
# land.sh — a bounded `git push` that reads the remote after a timeout (#1496): the pre-push gate takes minutes, and a
# wrapper that kills the push mid-hook cannot tell whether the ref landed. A real local bare remote and a fake slow
# hook; nothing touches a network or GitHub.

setup() {
  LAND="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/scripts/land.sh"
  W="$BATS_TEST_TMPDIR"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid
  export GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
  git init -q --bare "$W/remote.git"
  git init -q -b feat "$W/work"
  git -C "$W/work" remote add origin "$W/remote.git"
  git -C "$W/work" commit -q --allow-empty -m one
  LOCAL="$(git -C "$W/work" rev-parse feat)"
  cd "$W/work" || return 1
}

# hook <body>: the work tree's pre-push hook
hook() {
  mkdir -p "$W/work/.git/hooks"
  printf '#!/bin/sh\n%s\n' "$1" > "$W/work/.git/hooks/pre-push"
  chmod +x "$W/work/.git/hooks/pre-push"
}

@test "LAND-ok: a push inside the timeout exits 0 and the remote has the branch" {
  run "$LAND" origin feat --timeout 30
  [ "$status" -eq 0 ]
  [ "$(git -C "$W/remote.git" rev-parse feat)" = "$LOCAL" ]
}

@test "LAND-timeout: a hook slower than the timeout is exit 124, and the remote and the local sha are read before any retry" {
  hook 'sleep 5'
  run "$LAND" origin feat --timeout 1
  [ "$status" -eq 124 ]
  [[ "$output" == *"push timed out after 1s"* ]]
  [[ "$output" == *"remote has: nothing"* ]]
  [[ "$output" == *"local $LOCAL"* ]]
  [[ "$output" == *"not pushed"* ]]
  run git -C "$W/remote.git" rev-parse --verify -q feat
  [ "$status" -ne 0 ]
}

@test "LAND-landed: a push that landed but ran past the timeout is exit 0 and says not to push again" {
  mkdir -p "$W/shim"
  real="$(command -v git)"
  cat > "$W/shim/git" <<SHIM
#!/bin/sh
"$real" "\$@"; rc=\$?
[ "\$1" = push ] && sleep 5
exit \$rc
SHIM
  chmod +x "$W/shim/git"
  PATH="$W/shim:$PATH" run "$LAND" origin feat --timeout 2
  [ "$status" -eq 0 ]
  [[ "$output" == *"push timed out after 2s"* ]]
  [[ "$output" == *"remote has: $LOCAL"* ]]
  [[ "$output" == *"landed: do not push again"* ]]
}

@test "LAND-refused: a hook that refuses is its own exit status, with no remote read" {
  hook 'echo gate said no >&2; exit 1'
  run "$LAND" origin feat --timeout 30
  [ "$status" -eq 1 ]
  [[ "$output" == *"gate said no"* ]]
  [[ "$output" != *"remote has"* ]]
}

@test "LAND-usage: a missing branch, an unknown branch and a bad timeout are refused before any push" {
  run "$LAND" origin
  [ "$status" -eq 2 ]
  run "$LAND" origin nosuchbranch
  [ "$status" -eq 3 ]
  run "$LAND" origin feat --timeout soon
  [ "$status" -eq 2 ]
}
