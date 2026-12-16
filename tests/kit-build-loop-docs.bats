#!/usr/bin/env bats
# Pins on the wording of the build-loop guides (build-verify.md, BUILD-LOOP.md, corpus-index.md): delivery rule (#1485),
# raw-gradle recipe (#1488), development-key sentence (#1489), plugin version from the install (#1487), gradle cache
# lock (#1494), empty loose git objects (#1495), push timeout (#1496), line cites into launchers (#1500) and the corpus
# index pointing at stable sources (#1505).
# shellcheck disable=SC2016,SC2013 # the single-quoted strings are literal markdown (backticks) and the loops read words on purpose

KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"

@test "#1485: no live guide calls build/libs a deliverable or names a per-sha JARs folder" {
  run grep -nE '\(deliverable\)|JARs-|copy `build/libs` → station' \
    "$KIT/build-verify.md" "$KIT/BUILD-LOOP.md" "$KIT/README.md" "$KIT"/types/*.md "$KIT"/skill/*.md
  [ "$status" -eq 1 ]
}

@test "#1485: the delivery rule is stated once in build-verify.md § Deploy (station) and once in BUILD-LOOP.md § 6" {
  rule='A jar is delivered only to `<installation>/modules` of its target version'
  [ "$(grep -cF "$rule" "$KIT/build-verify.md")" -eq 1 ]
  [ "$(grep -cF "$rule" "$KIT/BUILD-LOOP.md")" -eq 1 ]
  awk '/^## Deploy \(station\)/{f=1;next} /^## /{f=0} f' "$KIT/build-verify.md" | grep -qF "$rule"
  awk '/^## 6\. Deploy \(station\)/{f=1;next} /^## /{f=0} f' "$KIT/BUILD-LOOP.md" | grep -qF "$rule"
  grep -qF '`build/libs` is gradle'"'"'s scratch output' "$KIT/build-verify.md"
  grep -qF '`build/libs` is gradle'"'"'s scratch output' "$KIT/BUILD-LOOP.md"
}

flat() { tr '\n' ' ' | tr -s ' '; }

@test "#1571: BUILD-LOOP § 5 routes the local stub gate to its setup and verdicts" {
  verify="$(awk '/^## 5\./{f=1;next} /^## /{f=0} f' "$KIT/BUILD-LOOP.md" | flat)"
  [[ "$verify" == *'`stub-compile`'*'`build-verify.md` § Compile against stubs'* ]]
  stubs="$(awk '/^## Compile against stubs:/{f=1;next} /^## /{f=0} f' "$KIT/build-verify.md" | flat)"
  [[ "$stubs" == *'`ci-local --changed`'*'`unchecked skip:`'*'`NOT AVAILABLE`'*'`KIT_REQUIRE_STUBS=1`'* ]]
}

raw_gradle() { awk '/^## Raw gradle/{f=1;next} /^## /{f=0} f' "$KIT/build-verify.md" | flat; }

@test "#1488: the raw gradle block runs from <gradle-root>, names the install write and the ungated status" {
  run raw_gradle
  [ "$status" -eq 0 ]
  [[ "$output" == *'cd <gradle-root>'* ]]
  [[ "$output" != *'<module-root>'* ]]
  [[ "$output" == *'holds `gradlew`'* ]]
  [[ "$output" == *'worktree root'* ]]
  [[ "$output" == *'`:jar` installs into `<niagara_home>/modules`'* ]]
  [[ "$output" == *'A raw run is not gated'* ]]
  [[ "$output" == *'verify-module.sh --src <MOD dir> --expected-signer <alias> <jar>'* ]]
}

@test "#1488: <module-root> is defined once in build-verify.md and BUILD-LOOP.md names <gradle-root> beside the argument-order warning" {
  [ "$(grep -cF '`<module-root>` of `build.sh` is the `<gradle-root>`' "$KIT/build-verify.md")" -eq 1 ]
  grep -qF '`<gradle-root>`' "$KIT/BUILD-LOOP.md"
}

@test "#1489: the first signing bullet no longer says a supervisor ACCEPTS the development key, and says to read the mode" {
  first="$(awk '/^## Signing per deploy target/{f=1;next} g&&/^  /{b=b" "$0;next} g{print b;exit} f&&/^- /{b=$0;g=1}' "$KIT/build-verify.md" | tr -s ' ')"
  [[ "$first" != *'ACCEPTS'* ]]
  [[ "$first" == *'Read the mode'* ]]
  [[ "$first" == *'niagara.moduleVerificationMode'* ]]
  [[ "$first" == *'--expected-signer'* ]]
  [[ "$first" == *'Never import the development certificate into a production trust store'* ]]
  [[ "$first" == *'2026-09-01'* ]]
}

@test "#1489: BUILD-LOOP § 6 no longer says the signing is automatic without the mode" {
  run grep -nF -- '- Sign (auto), stop station' "$KIT/BUILD-LOOP.md"
  [ "$status" -eq 1 ]
  grep -qF 'niagara.moduleVerificationMode' <(awk '/^## 6\. Deploy \(station\)/{f=1;next} /^## 6\.a/{f=0} f' "$KIT/BUILD-LOOP.md")
}

PLUGIN_LS='ls <niagara_home>/etc/m2/repository/com/tridium/niagara-module/com.tridium.niagara-module.gradle.plugin'

@test "#1487: build-verify.md and the build.sh header carry no install -> plugin table, and say to ask the install" {
  run grep -nE '^\| *4\.(13\.2|14|15\.3) *\| *7\.' "$KIT/build-verify.md"
  [ "$status" -eq 1 ]
  run grep -nE '4\.13\.2 -> 7\.3\.40|4\.15\.3 -> 7\.6\.22' "$KIT/toolbelt/build.sh"
  [ "$status" -eq 1 ]
  run grep -nF 'table below' "$KIT/build-verify.md"
  [ "$status" -eq 1 ]
  grep -qF "$PLUGIN_LS" "$KIT/build-verify.md"
  grep -qF "$PLUGIN_LS" "$KIT/toolbelt/build.sh"
  grep -qF 'Each install ships one plugin; ask the install' "$KIT/build-verify.md"
}

@test "#1487: the documented command lists the plugin a fixture etc/m2 ships" {
  home="$(mktemp -d)"
  mkdir -p "$home/etc/m2/repository/com/tridium/niagara-module/com.tridium.niagara-module.gradle.plugin/7.6.22"
  run ls "$home"/etc/m2/repository/com/tridium/niagara-module/com.tridium.niagara-module.gradle.plugin
  rm -rf "$home"
  [ "$status" -eq 0 ]
  [ "$output" = "7.6.22" ]
}

@test "#1494: the gradle cache lock left by a killed build is documented with its recovery in the KB card, the index and build-verify.md" {
  card="$(awk '/^## Card 5: /{f=1;next} /^## Card /{f=0} f' "$BATS_TEST_DIRNAME/../docs/knowledge-base/wsl-build-gotchas.md")"
  [[ "$card" == *'Timeout waiting to lock'* ]]
  [[ "$card" == *'Could not read'* ]]
  [[ "$card" == *'GRADLE_USER_HOME'* ]]
  [[ "$card" == *'./gradlew --stop'* ]]
  [[ "$card" == *'never the cache'* ]]
  grep -qF 'gradle cache lock' "$BATS_TEST_DIRNAME/../docs/GOTCHAS.md"
  grep -qF 'knowledge-base/wsl-build-gotchas.md' <(grep -F 'gradle cache lock' "$BATS_TEST_DIRNAME/../docs/GOTCHAS.md")
  grep -qF 'A killed build can leave a gradle cache lock' "$KIT/build-verify.md"
}

EMPTY_FIND='find "$(git rev-parse --git-common-dir)/objects" -type f -size 0'

@test "#1495: BUILD-LOOP.md names empty loose git objects under Disk at round close, with detection and the way out" {
  note="$(awk '/\*\*Empty loose git objects:\*\*/{f=1} f&&/^  - \*\*Landing scripts/{exit} f' "$KIT/BUILD-LOOP.md" | flat)"
  [[ "$note" == *'object file'*'is empty'* ]]
  [[ "$note" == *'loose object'*'is corrupt'* ]]
  [[ "$note" == *"$EMPTY_FIND"* ]]
  [[ "$note" == *'git fsck'* ]]
  [[ "$note" == *'re-add'* ]]
  # it sits after the disk bullet and before the landing-script bullet
  l_disk="$(grep -n 'Disk at round close' "$KIT/BUILD-LOOP.md" | head -1 | cut -d: -f1)"
  l_note="$(grep -n 'Empty loose git objects' "$KIT/BUILD-LOOP.md" | head -1 | cut -d: -f1)"
  l_land="$(grep -n '\*\*Landing scripts:\*\*' "$KIT/BUILD-LOOP.md" | head -1 | cut -d: -f1)"
  [ "$l_disk" -lt "$l_note" ]
  [ "$l_note" -lt "$l_land" ]
}

@test "#1495: the documented find names the empty loose object of a fixture repository" {
  d="$(mktemp -d)"
  git -C "$d" init -q
  echo x > "$d/f" && git -C "$d" add f
  obj="$d/.git/objects/ab/cdef0123456789abcdef0123456789abcdef01"
  mkdir -p "$(dirname "$obj")" && : > "$obj"
  cd "$d"
  run bash -c "$EMPTY_FIND"
  cd /
  rm -rf "$d"
  [ "$status" -eq 0 ]
  [[ "$output" == *'/objects/ab/cdef0123456789abcdef0123456789abcdef01' ]]
}

push_snippet() { sed -E 's/^ +//' "$KIT/BUILD-LOOP.md" | awk '/^```bash$/{b=""; f=1; next} /^```$/{if(f&&b ~ /push_bounded\(\)/){printf "%s", b; exit} f=0; next} f{b=b $0 "\n"}'; }

@test "#1496: BUILD-LOOP.md states the pre-push runtime rule: at least 5 minutes, never piped, ls-remote after a timeout" {
  note="$(awk '/\*\*Push timeout:\*\*/{f=1} f&&/^  - \*\*Landing scripts/{exit} f' "$KIT/BUILD-LOOP.md" | flat)"
  [[ "$note" == *'about two minutes'* ]]
  [[ "$note" == *'at least 5 minutes'* ]]
  [[ "$note" == *'never pipe it'* ]]
  [[ "$note" == *'git ls-remote origin <branch>'* ]]
  [ -n "$(push_snippet)" ]
}

@test "#1496: the documented push snippet reads the remote after a timeout and returns 124 (fake slow hook)" {
  d="$(mktemp -d)"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
  git init -q --bare "$d/remote.git"
  git init -q -b main "$d/w"
  git -C "$d/w" commit -q --allow-empty -m one
  git -C "$d/w" remote add origin "$d/remote.git"
  git -C "$d/w" push -q origin main
  git -C "$d/w" commit -q --allow-empty -m two
  printf '#!/bin/sh\nsleep 20\n' > "$d/w/.git/hooks/pre-push"; chmod +x "$d/w/.git/hooks/pre-push"
  push_snippet > "$d/snippet.sh"
  cd "$d/w"
  run bash -c ". '$d/snippet.sh'; PUSH_TIMEOUT=1 push_bounded origin main"
  cd /
  remote_sha="$(git -C "$d/remote.git" rev-parse main)"
  local_sha="$(git -C "$d/w" rev-parse main)"
  rm -rf "$d"
  [ "$status" -eq 124 ]
  [[ "$output" == *'push timed out after 1s'* ]]
  [[ "$output" == *"$remote_sha"*'refs/heads/main'* ]]
  [ "$remote_sha" != "$local_sha" ]
  [[ "$output" == *'local '"$local_sha"* ]]
}

@test "#1500: no live guide cites a line of a launcher script (build.sh, verify-module.sh and every other go_tool_bin launcher)" {
  bad=""
  for card in "$KIT/build-verify.md" "$KIT/BUILD-LOOP.md"; do
    for cite in $(grep -oE '(toolbelt/)?[A-Za-z0-9_-]+\.sh(:[0-9]+|` line [0-9]+)' "$card" | sed -E 's/(:[0-9]+|` line [0-9]+)$/ &/' | tr -d ' ' | grep -E ':[0-9]+$|line' || true); do
      name="${cite%%:*}"; name="${name##*/}"
      f="$(find "$KIT/toolbelt" "$BATS_TEST_DIRNAME/../scripts" -maxdepth 1 -name "$name" | head -1)"
      [ -n "$f" ] && grep -q 'go_tool_bin' "$f" && bad="$bad $(basename "$card"):$cite"
    done
    # the prose form: "`toolbelt/build.sh` line 74"
    grep -nE '`toolbelt/(build|verify-module)\.sh` line [0-9]+' "$card" && bad="$bad $(basename "$card"):prose"
  done
  [ -z "$bad" ] || { echo "cites into a launcher:$bad" >&2; false; }
}

@test "#1500: the jar-args and station-lock claims point at the Go code that holds them" {
  grep -qF 'gradleArgs = []string{"-Pniagara_home="' "$BATS_TEST_DIRNAME/../go/internal/buildmodule/gradleconf.go"
  grep -qF 'logCleanLocked = regexp.MustCompile' "$BATS_TEST_DIRNAME/../go/internal/buildmodule/patterns.go"
  grep -qF '[ev: code go/internal/buildmodule/gradleconf.go]' "$KIT/build-verify.md"
  grep -qF '`logCleanLocked`' "$KIT/BUILD-LOOP.md"
}

@test "#1505: corpus-index.md points at no generated or untracked file, and every path its Where column names exists" {
  run grep -nE 'toolbelt/INDEX\.md|`BUILD-STATE\.md`|retros/INDEX\.md' "$KIT/corpus-index.md"
  [ "$status" -eq 1 ] || { echo "$output" >&2; false; }
  missing=""
  while IFS= read -r p; do
    [ -e "$KIT/$p" ] || missing="$missing $p"
  done < <(grep -E '^\| \*\*B[0-9]+\*\* \|' "$KIT/corpus-index.md" | awk -F' [|] ' '{print $NF}' | grep -oE '`[A-Za-z0-9_./-]+\.(md|sh)`' | tr -d '`' | sort -u)
  [ -z "$missing" ] || { echo "named but absent:$missing" >&2; false; }
}

@test "#1505: deleting a lint script a corpus-index row names fails kit-cite-resolve --strict" {
  command -v go >/dev/null || skip "go not installed"
  tmp="$(mktemp -d)"
  cp -R "$KIT" "$tmp/kit"
  mkdir -p "$tmp/tests" && cp "$BATS_TEST_DIRNAME/corpus-index.bats" "$tmp/tests/"   # the repo path the index itself cites
  [ -f "$tmp/kit/toolbelt/lint-demand-scope.sh" ]
  grep -qF '`toolbelt/lint-demand-scope.sh`' "$tmp/kit/corpus-index.md"
  mkdir -p "$tmp/roots/research" "$tmp/roots/modules" "$tmp/roots/clients" "$tmp/roots/memory"   # no research tree on CI
  roots=(--kit "$tmp/kit" --research "$tmp/roots/research" --modules "$tmp/roots/modules" --clients "$tmp/roots/clients" --memory "$tmp/roots/memory")
  run "$KIT/toolbelt/kit-cite-resolve.sh" --strict "${roots[@]}" "$tmp/kit/corpus-index.md"
  ! grep -E 'lint-demand-scope\.sh.*MISSING_FILE' <<<"$output" >/dev/null || { echo "baseline already misses the script: $output" >&2; rm -rf "$tmp"; false; }
  rm "$tmp/kit/toolbelt/lint-demand-scope.sh"
  run "$KIT/toolbelt/kit-cite-resolve.sh" --strict "${roots[@]}" "$tmp/kit/corpus-index.md"
  rm -rf "$tmp"
  [ "$status" -eq 1 ]
  grep -E 'lint-demand-scope\.sh.*MISSING_FILE' <<<"$output" >/dev/null
}

@test "#1490-#1498: the guides carry the qV sentences (--require-src, test-type refusal, SCRATCH_DIR, plat timeout, C:\\ paths)" {
  v="$(tr '\n' ' ' < "$KIT/build-verify.md" | tr -s ' ')"
  b="$(tr '\n' ' ' < "$KIT/BUILD-LOOP.md" | tr -s ' ')"
  [[ "$v" == *'Without `--src` verify-module skips its 12 source checks in one `src-checks` row and ends `ALL PASS (source checks not run)`'* ]]
  [[ "$v" == *'or `--require-src` to make the missing `--src` exit 1'* ]]
  for t in "$v" "$b"; do
    [[ "$t" == *'`compileModuleTestJava` appends test types to the production `module-include.xml`'* ]]
    [[ "$t" == *'(exit 10 before gradle, exit 1 on push)'* ]]
    [[ "$t" == *'moving the line does not stick'* ]]
  done
  [[ "$b" == *'takes `SCRATCH_DIR` (template `templates/run-tests-wsl.sh`), never a literal `/tmp`'* ]]
  [[ "$b" == *'`run-pure-test --scratch` and `build.sh --scratch` take the caller'"'"'s dir'* ]]
  [[ "$b" == *'kill plat after `--timeout` (default 60 s per call) and exit 4'* ]]
  [[ "$v" == *'may be `C:\…` or `C:/…`; the tools read them as `/mnt/c/…` and say so once'* ]]
}
