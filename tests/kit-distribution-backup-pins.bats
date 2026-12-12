#!/usr/bin/env bats
# Kit doc pins for the backup `.dist` guide (types/distribution.md § 12). Each pin bans a statement the platform
# code contradicts, or requires the corrected one, so a later edit cannot bring the old picture back.
#   DB1  an online backup leaves histories and alarms out (BBackupService.java:129-158; corpus B1486 §1486.2)
#   DB2  the bog passwords travel under the file passphrase, the exportable keyring keys come with the file
#        (BBackupService.java:1044-1063, :1089-1103; corpus B1486 §1486.5)
#   DB3  a restore runs through the platform daemon, not inside the station (corpus B1486 §1486.4)
#   DB4  the BackupService never saves: Backup Station does, a provisioning backup does not (corpus B1486 §1486.3)
# [ev: issue #1304]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  DIST="$KIT/types/distribution.md"
}

sec12() { sed -n '/^## 12 · Station backup/,/^## 13 · /p' "$DIST"; }
restore_para() { sec12 | sed -n '/^\*\*Restore/,/^\*\*Read a backup/p' | tr '\n' ' '; }

@test "DB1: no kit card says a Backup .dist holds histories + alarms" {
  run grep -rnF 'histories + alarms' "$KIT/types" "$KIT/BUILD-LOOP.md"
  [ "$status" -eq 1 ]
}

@test "DB1: the Backup .dist row says no histories and no alarms when made online" {
  # shellcheck disable=SC2016  # the backticks are Markdown code spans, not command substitution
  row="$(sec12 | grep -F '| Backup `.dist`')"
  [[ "$row" == *"no histories and no alarms"* ]]
  [[ "$row" == *"online"* ]]
  [[ "$row" == *"exportable keys"* ]]
  [[ "$row" == *"no machine key"* ]]
}

@test "DB1: the row keeps the platform family and the dependency rule" {
  # shellcheck disable=SC2016  # the backticks are Markdown code spans, not command substitution
  row="$(sec12 | grep -F '| Backup `.dist`')"
  [[ "$row" == *"same platform family"* ]]
  [[ "$row" == *"restore checks module dependencies"* ]]
}

@test "DB2: no kit card says a backup without the keyring means re-entering every credential" {
  run grep -rnF 're-entering every' "$KIT/types" "$KIT/BUILD-LOOP.md"
  [ "$status" -eq 1 ]
}

@test "DB2: the restore paragraph names the file passphrase and the non-exportable keys, and marks the inferred part" {
  para="$(restore_para)"
  [[ "$para" == *"file passphrase"* ]]
  [[ "$para" == *"non-exportable"* ]]
  [[ "$para" == *"[INFER]"* ]]
}

@test "DB3: the restore paragraph names the three routes through the platform daemon" {
  para="$(restore_para)"
  [[ "$para" == *"Distribution File Installer"* ]]
  [[ "$para" == *"plat backupinstall"* ]]
  [[ "$para" == *"provisioning restore job"* ]]
  [[ "$para" == *"restoreFiles"* ]]
  [[ "$para" != *"runs on the target station's"* ]]
}

@test "DB4: the guide says to take the file with Backup Station and that a provisioning backup does not save" {
  s="$(sec12 | tr '\n' ' ')"
  [[ "$s" == *"Backup Station"* ]]
  [[ "$s" == *"provisioning backup does not save first"* ]]
}

@test "DB4: the BUILD-LOOP pre-deploy gate names the contents as the corrected list" {
  # shellcheck disable=SC2016  # the backticks are Markdown code spans, not command substitution
  run grep -A3 -F 'a Backup `.dist`: ' "$KIT/BUILD-LOOP.md"
  [ "$status" -eq 0 ]
  [[ "$output" == *"no histories and no alarms"* ]]
}

@test "DB5: the section cites corpus B1486 and the corpus index holds a B1486 row" {
  sec12 | tr '\n' ' ' | grep -qF '[ev: corpus B1486 '
  grep -qF '| **B1486** |' "$KIT/corpus-index.md"
}
