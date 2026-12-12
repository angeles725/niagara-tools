#!/usr/bin/env bats
# lint-trust-all-tls.bats — module code that turns TLS checking off or carries its own key store FAILs (issue #1237):
# a class implementing X509TrustManager (or extending X509ExtendedTrustManager), a HostnameVerifier that returns
# true, an ExemptionApprover or a setExemptionApprover( call, and a KeyStore loaded from a file or resource. A
# `// lint-ok: <reason>` on the line above turns a row into a WARN that prints the reason. The rule's golden cases
# live in go/internal/lint/rules/trustalltls; the fixtures are tests/fixtures/lint-trust-all-tls.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-trust-all-tls.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-trust-all-tls"
  TAIL='; a module takes TLS from the platform (CertManagerFactory.getInstance().getClientSocketFactory(...)) and carries no trust or key store of its own: remove it, or put "// lint-ok: <reason>" on the line above (types/security.md § 10.1)'
  TM='a module-owned trust manager decides which certificates the module accepts in place of the station'"'"'s trust store'
}

_fail() { # <file> <line> <what>
  printf 'FAIL  lint-trust-all-tls  %s:%s  %s%s' "$FX/$1" "$2" "$3" "$TAIL"
}

@test "TAT-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-trust-all-tls.sh [--strict] <src-root>" ]
}

@test "TAT-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TAT1: each pattern FAILs at its line, exit 1: trust manager, extended, anonymous, verifier, approver, key store" {
  # Mutation: TAT1 -- dropping the anonymous-class alternative leaves `new X509TrustManager() {` clean
  run "$L" "$FX/forms"
  [ "$status" -eq 1 ]
  [ "$output" = "$(_fail forms/AllHosts.java 3 'AllHosts implements HostnameVerifier and its verify() always returns true: every host name is accepted')
$(_fail forms/Anon.java 3 "anonymous X509TrustManager: $TM")
$(_fail forms/Approver.java 3 'Approver implements ExemptionApprover: it decides which unapproved hosts the station accepts, and the platform installs an always-approving one only in bootstrap mode')
$(_fail forms/Approver.java 6 "setExemptionApprover() replaces the station's allowed-hosts decision")
$(_fail forms/Extended.java 2 "Extended extends X509ExtendedTrustManager: $TM")
$(_fail forms/Store.java 6 'KeyStore.getInstance() with a store loaded from a file or resource: the module carries its own key store')
$(_fail forms/TrustAll.java 3 "TrustAll implements X509TrustManager: $TM")
$(_fail forms/Verifier.java 4 'setDefaultHostnameVerifier() with a verifier that always returns true: every host name is accepted')
$(_fail forms/Verifier.java 5 'setHostnameVerifier() with a verifier that always returns true: every host name is accepted')
$(_fail forms/Verifier.java 7 'setHostnameVerifier() with a verifier that always returns true: every host name is accepted')" ]
}

@test "TAT2: a module that takes its socket from the platform passes; a comment or a string is not code; a verifier that checks the host is clean" {
  # Mutation: TAT2 -- matching the raw line (no comment/literal blanking) FAILs the commented and quoted forms
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TAT3: a waiver with a reason on the line above is a WARN that prints the reason; a bare marker or a distant one still FAILs" {
  # Mutation: TAT3 -- accepting a marker with no reason (or one that is not on the line above) waives the row
  run "$L" "$FX/waived"
  [ "$status" -eq 1 ]
  [ "$output" = "WARN  lint-trust-all-tls  $FX/waived/A.java:4  waived (lab-only loopback test server, never shipped): Lab implements X509TrustManager: $TM (types/security.md § 10.1)
$(_fail waived/A.java 7 "Bare implements X509TrustManager: $TM")
$(_fail waived/A.java 9 "Far implements X509TrustManager: $TM")" ]
  mkdir -p "$BATS_TEST_TMPDIR/w"
  head -5 "$FX/waived/A.java" > "$BATS_TEST_TMPDIR/w/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/w"
  [ "$status" -eq 1 ]
}

@test "TAT4: test source (srcTest/, a part's test/ and build/) and a -wb part are not read" {
  # Mutation: TAT4 -- dropping the srcTest/test/build prune or the -wb skip reads the trust managers in test and -wb source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$FX/wbpart"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TAT-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-trust-all-tls  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
