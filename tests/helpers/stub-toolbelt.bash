#!/usr/bin/env bash
# stub-toolbelt.bash — shared bats helper: a toolbelt copy with one member replaced by a stub.
# Used by the report, commissioning and Go wrapper symlink suites.

# stub_toolbelt <dir> <member> <stub-body> — symlink every build-n4-module-kit/toolbelt entry into
# <dir>, then replace <member> (e.g. lint-link-target-flags.sh) with a bash script whose body is
# <stub-body>. An orchestrator invoked as <dir>/<script> resolves TOOLBELT to <dir> (the directory of
# the invoked path), so it runs the stub with no env override in the production script.
stub_toolbelt() {
  local dir="$1" member="$2" body="$3" f
  if [[ -d "$dir" ]]; then
    # Keep the first-collision behavior for callers that pre-populate the copy.
    for f in "$KIT/toolbelt"/*; do ln -s "$f" "$dir/"; done
  else
    mkdir -p "$dir"
    ln -s "$KIT/toolbelt"/* "$dir/"
  fi
  rm "$dir/$member"
  printf '#!/usr/bin/env bash\n%s\n' "$body" > "$dir/$member"
  chmod +x "$dir/$member"
}
