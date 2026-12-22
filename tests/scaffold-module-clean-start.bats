#!/usr/bin/env bats
# Issue #1823: every new module starts clean. No real gradle: a fake gradlew jars what each part holds.

load lib/scaffold-setup
load helpers/n4-fixtures

# make_jarring_gradlew <gradle-root> <ModuleName> — one signed jar per part: a fake class per src/**/*.java
make_jarring_gradlew() {
  cat > "$1/gradlew" <<EOF
#!/usr/bin/env bash
. "$BATS_TEST_DIRNAME/helpers/n4-fixtures.bash"
for part in "$1/$2"/$2-*; do
  jar="\$(mktemp -d "$BATS_TEST_TMPDIR/jar.XXXXXX")"
  add_manifest "\$jar"; add_signature "\$jar"; make_module_xml "\$jar" 4.14
  if [ -d "\$part/src" ]; then
    while IFS= read -r f; do f="\${f#"\$part/src/"}"; make_class_file "\$jar/\${f%.java}.class" 52; done \\
      < <(find "\$part/src" -name '*.java')
  fi
  mkdir -p "\$part/build/libs"
  make_jar "\$part/build/libs/\${part##*/}.jar" "\$jar"
done
EOF
  chmod +x "$1/gradlew"
}

@test "clean start: --type library builds and verifies on the first build.sh" {
  run "$SC" Zetalib "$OUT" --type library --vendor Acme
  [ "$status" -eq 0 ]
  make_jarring_gradlew "$OUT/Zetalib" Zetalib
  make_niagara_home "$BATS_TEST_TMPDIR/nh" 7.6.17
  mkdir -p "$BATS_TEST_TMPDIR/j8" "$BATS_TEST_TMPDIR/home"
  HOME="$BATS_TEST_TMPDIR/home" JAVA8="$BATS_TEST_TMPDIR/j8" BUILD_N4_KIT_CHECK=0 \
    run "$KIT/toolbelt/build.sh" --install-into-home --first-deploy "$OUT/Zetalib" Zetalib "$BATS_TEST_TMPDIR/nh"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}

@test "clean start: split-package-check --strict ends in 0 on a library and on a single-part module" {
  local t
  for t in library logic; do
    run "$SC" Zetaone "$OUT/$t" --type "$t" --vendor Acme
    [ "$status" -eq 0 ]
    run "$KIT/toolbelt/split-package-check.sh" --strict "$OUT/$t/Zetaone"
    [ "$status" -eq 0 ] || { echo "$t: $output"; false; }
  done
}

# Words no scaffold may keep: the kit's own module and vendor names, and template placeholders.
LEFTOVERS='[Mm]inimal|[Ss]keleton|ModuleA|modulea|angeles|Angeles|com\.example|com/example|<[Mm]odule>|<[Vv]endor>|my-module|MyModule'
ALLOWED='closed and minimal' # plain English in LoginActivation

@test "clean start: every scaffold type, under a new name and vendor, keeps no leftover" {
  local types t extra d
  types="logic dashboard driver library service rpc-endpoint servlet-data bajascript-data background-worker history-chart third-party wb"
  # every type the scaffold knows is in the list
  run "$SC" Zetaone "$OUT/x" --type nope --vendor Acme
  for t in $(sed -n 's/.*--type <\([^>]*\)>.*/\1/p' <<<"$output" | head -1 | tr '|' ' '); do
    [[ " $types " == *" $t "* ]] || { echo "type not covered: $t"; false; }
  done
  for t in $types; do
    extra=()
    case $t in
      logic) extra=(--with-offload --with-doc) ;;
      service) extra=(--with-sample export) ;;
      dashboard | driver) extra=(--with-doc) ;;
    esac
    d="$OUT/$t"
    run "$SC" Zetaone "$d" --type "$t" --vendor Acme "${extra[@]}"
    [ "$status" -eq 0 ] || { echo "$t: $output"; false; }
    run bash -c 'grep -rInE "$1" "$3" | grep -vF -e "$2"; find "$3" | grep -E "$1"' _ "$LEFTOVERS" "$ALLOWED" "$d"
    [ -z "$output" ] || { echo "$t:"; echo "$output"; false; }
  done
}

@test "clean start: the guide's node command for a dashboard runs the scaffold's offline specs" {
  local cmd
  run "$SC" Zetadash "$OUT" --type dashboard --vendor Acme
  [ "$status" -eq 0 ]
  cmd="$(grep -o 'node --test <Module>-ux/srcTest/rc/spec/[^`]*Spec\.js' "$KIT/types/dashboard.md" | head -1)"
  [ -n "$cmd" ] || { echo "types/dashboard.md has no spec command"; false; }
  grep -qF "$cmd" "$KIT/toolbelt/scaffold-module.sh"
  run bash -c "cd '$OUT/Zetadash/Zetadash' && ${cmd//<Module>/Zetadash}"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"pass 3"* ]] || { echo "$output"; false; }
}
