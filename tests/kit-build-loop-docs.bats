#!/usr/bin/env bats
# Pins on the wording of the build-loop guides (build-verify.md, BUILD-LOOP.md): delivery rule (#1485),
# raw-gradle recipe (#1488), development-key sentence (#1489).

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
