#!/usr/bin/env bats
# scaffold-module --type driver: the proxy extension's write() carries the comment on the first write after a restart (issue #1249).
# A comment only: the generated code does not change. Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

@test "TC-DRV-FW1: the emitted write() says when the first write comes and that an output image is never seeded with zero" {
  # Named mutation: drop the comment from the fixture's write() -> the emitted driver loses the note and this fails.
  run "$SC" AcmeLink "$OUT" --type driver --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/AcmeLink/AcmeLink/AcmeLink-rt/src/com/example/AcmeLink/BAcmeLinkProxyExt.java"
  w="$(sed -n '/Engine thread: validate, post the send/,/public boolean write/p' "$P" | sed 's/^[[:space:]]*\*//' | tr '\n' ' ' | tr -s ' ')"
  [[ "$w" == *"5 s plus one tuning pass after steady state"* ]]
  [[ "$w" == *"Write On Start false"* ]]
  [[ "$w" == *"never zero"* ]]
}

@test "TC-DRV-FW2: the note is a comment: the emitted write() has the same statements as the fixture's" {
  run "$SC" AcmeLink "$OUT" --type driver --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/AcmeLink/AcmeLink/AcmeLink-rt/src/com/example/AcmeLink/BAcmeLinkProxyExt.java"
  code() { sed -e 's://.*$::' -e '/^[[:space:]]*\*/d' -e '/^[[:space:]]*\/\*/d' -e 's/[[:space:]]//g' | tr -d '\n' | tr '[:upper:]' '[:lower:]' | sed 's/minimaldriver/@/g;s/acmelink/@/g'; }
  F="$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src/com/angeles/MinimalDriver/BMinimalDriverProxyExt.java"
  a="$(sed -n '/public boolean write(Context cx)/,/^  }/p' "$P" | code)"
  b="$(sed -n '/public boolean write(Context cx)/,/^  }/p' "$F" | code)"
  [ -n "$a" ]
  [ "$a" = "$b" ]
}
