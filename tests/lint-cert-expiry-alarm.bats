#!/usr/bin/env bats
# lint-cert-expiry-alarm.bats — a station file whose nss:CertificateInfo has an expiry point with no alarm source
# extension WARNs (issue #1244), and so does a Services container with no nss:SecurityService: a station creates one
# expiry point per certificate and puts no alarm on it (nss BCertificateInfo.java:63; the palette's ExpiryAlarmExt is a
# manual step, StationSecurity/SettingUpAlarmingForCertificateExpi guide). The rule's golden cases live in
# go/internal/lint/rules/certexpiryalarm; the fixtures are tests/fixtures/lint-cert-expiry-alarm.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-cert-expiry-alarm.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-cert-expiry-alarm"
  U="usage: lint-cert-expiry-alarm.sh [--strict] <station-dir>..."
  STEP="in Workbench drag the nss palette's CertificateAlarms/ExpiryAlarmExt onto the certificate's Expiry slot (types/security.md § 10.1)"
}

_row() { # <bog> <line> <alias> <slot path>
  printf 'WARN  lint-cert-expiry-alarm  %s:%s  certificate %s (%s): its expiry point has no alarm extension, so nothing warns before it expires; %s' "$1" "$2" "$3" "$4" "$STEP"
}

@test "CE-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "$U" ]
}

@test "CE1: a stock bog WARNs once per certificate, named by its alias (or its slot name), at its expiry point (at the certificate when it has none); --strict exits 1" {
  # Mutation: CE1 -- reading only the first CertificateInfo, or skipping a certificate with no expiry element, drops a row
  run "$L" "$FX/stock"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row "$FX/stock/config.bog" 9 default /Services/SecurityService/certificates/default)
$(_row "$FX/stock/config.bog" 14 web /Services/SecurityService/certificates/web)
$(_row "$FX/stock/config.bog" 18 bare /Services/SecurityService/certificates/bare)" ]
  run "$L" --strict "$FX/stock"
  [ "$status" -eq 1 ]
}

@test "CE2: an expiry point that carries the alarm extension is clean; the module is resolved through the bog's declarations, not a fixed prefix" {
  # Mutation: CE2 -- matching the prefix `a:` or the name alone, not the alarm module, clears the decoy (a vendor AlarmSourceExt)
  run "$L" "$FX/extended"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row "$FX/extended/config.bog" 16 decoy /Services/SecurityService/certificates/decoy)" ]
}

@test "CE3: a Services container with no nss:SecurityService gives the one row, at Services" {
  # Mutation: CE3 -- dropping the no-SecurityService row leaves a station with no certificates at all unreported
  run "$L" "$FX/noservice"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-cert-expiry-alarm  $FX/noservice/config.bog:4  no nss:SecurityService under Services: the certificate expiry points cannot exist, so nothing warns before a certificate expires; add it from the nss palette, then drag the CertificateAlarms/ExpiryAlarmExt onto each certificate's Expiry slot (types/security.md § 10.1)" ]
}

@test "CE4: a bog with no Services container is not a station file: no row" {
  run "$L" --strict "$FX/nostation"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CE5: a zipped config.bog is read through its file.xml; the rows are those of the plain file" {
  # Mutation: CE5 -- reading the zip as text instead of through file.xml fails the bog as malformed (exit 3)
  Z="$BATS_TEST_TMPDIR/station"
  mkdir -p "$Z/x"
  cp "$FX/stock/config.bog" "$Z/x/file.xml"
  ( cd "$Z/x" && zip -q "$Z/config.bog" file.xml )
  rm -r "$Z/x"
  run "$L" "$Z"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row "$Z/config.bog" 9 default /Services/SecurityService/certificates/default)
$(_row "$Z/config.bog" 14 web /Services/SecurityService/certificates/web)
$(_row "$Z/config.bog" 18 bare /Services/SecurityService/certificates/bare)" ]
}

@test "CE6: a malformed bog is exit 3 with its position, never a clean pass" {
  mkdir -p "$BATS_TEST_TMPDIR/m"
  printf '<bajaObjectGraph><p></bajaObjectGraph>\n' > "$BATS_TEST_TMPDIR/m/config.bog"
  run "$L" "$BATS_TEST_TMPDIR/m"
  [ "$status" -eq 3 ]
  [ "$output" = "lint-cert-expiry-alarm: $BATS_TEST_TMPDIR/m/config.bog:1:21: element <p> opened at 1:18 closed by </bajaObjectGraph>" ]
}

@test "CE-K20: a station directory with no *.bog is an ERROR row and exit 3, never a clean pass" {
  run "$L" "$FX/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-cert-expiry-alarm  $FX/empty  no *.bog under the root (wrong path: pass a station directory)" ]
}
