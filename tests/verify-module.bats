#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/verify-module.sh (THE gate). Fixtures are generated in-test
# by tests/helpers/n4-fixtures.bash — zero committed binaries. Each case names the regression it guards.

load helpers/n4-fixtures

setup() {
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  VM="$KIT/toolbelt/verify-module.sh"
}
teardown() { rm -rf "$TMPDIR_T"; }

# good_dir <dir>: a complete, valid signed module tree (2 classes, 1 declared type, baja 4.14)
good_dir() {
  add_manifest "$1"; add_signature "$1"
  make_class_file "$1/com/x/A.class" 52; make_class_file "$1/com/x/B.class" 52
  make_module_xml "$1" 4.14 com.x.A
}

@test "V1: major 65 on a NON-first class fails bytecode (old build.sh only read the first class)" {
  good_dir "$TMPDIR_T/d"; make_class_file "$TMPDIR_T/d/com/x/B.class" 65
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  bytecode"* ]]
  [[ "$output" == *"com/x/B.class major=65"* ]]
}

@test "V2: missing NIAGARA4.SF fails signed (unsigned jar on a signing-enforcing station)" {
  good_dir "$TMPDIR_T/d"; rm "$TMPDIR_T/d/META-INF/NIAGARA4.SF"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  signed"* ]]
}

@test "V3: module.xml type without a .class fails types (station boot-loop 'Type not found')" {
  good_dir "$TMPDIR_T/d"; make_module_xml "$TMPDIR_T/d" 4.14 com.x.A com.x.Missing
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  types"* ]] && [[ "$output" == *"com.x.Missing"* ]]
}

@test "V4: --src type count != module-include.xml fails typecount (type annotated, never regenerated)" {
  good_dir "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A com.x.B     # 2 in source, 1 packaged
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  typecount"* ]] && [[ "$output" == *"declares 1 types"* ]]
}

@test "V5: baja 4.15 fails --target-version 4.14 and passes 4.15 (4.15-built jar rejected by a 4.14 station)" {
  good_dir "$TMPDIR_T/d"; make_module_xml "$TMPDIR_T/d" 4.15 com.x.A
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" --target-version 4.14 "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  baja"* ]]
  run "$VM" --target-version 4.15 "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
}

@test "V6: --stored fails a deflated jar and passes a STORED one (Workbench 'invalid entry compressed size')" {
  good_dir "$TMPDIR_T/d"; head -c 4000 /dev/zero | tr '\0' a > "$TMPDIR_T/d/rc.txt"   # compressible entry
  make_jar "$TMPDIR_T/defl.jar" "$TMPDIR_T/d"; make_stored_jar "$TMPDIR_T/st.jar" "$TMPDIR_T/d"
  run "$VM" --stored "$TMPDIR_T/defl.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  stored"* ]]
  run "$VM" --stored "$TMPDIR_T/st.jar"
  [ "$status" -eq 0 ] && [[ "$output" == *"PASS  stored"* ]]
}

@test "V7: --src raw-number MIN/MAX facet fails facets (BFacets.make(BFacets.MIN, 0d) does not compile)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  printf 'class A { Object f = BFacets.make(BFacets.MIN, -40); }\n' > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  facets"* ]] && [[ "$output" == *"PASS  typecount"* ]]
}

@test "V8: a good jar passes every default check, opt-in checks report SKIP, exit 0" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  bytecode"* ]]
  [[ "$output" == *"PASS  signed"* ]]
  [[ "$output" == *"PASS  types"* ]]
  [[ "$output" == *"SKIP  baja"* ]]
  [[ "$output" == *"SKIP  stored"* ]]
  [[ "$output" == *"SKIP  src-checks"* ]]
  [[ "$output" == *"ALL PASS"* ]]
}

@test "V9: no jar exits 2, a non-jar argument exits 2, an unreadable jar exits 3 (usage vs environment)" {
  run "$VM"; [ "$status" -eq 2 ]
  run "$VM" "$TMPDIR_T/notajar.txt"; [ "$status" -eq 2 ]
  run "$VM" "$TMPDIR_T/missing.jar"; [ "$status" -eq 3 ]
}

# --- B4 (Campaign 3 C3-PR1): editor-backup files shipped under rc/ ---
# rc/ backup files (*~, *.bak/.bak2, *.orig) are packaged by processResources — they ship,
# are servable, and bloat the jar (DashboardPan-ux shipped index.html.bak/.bak2). A default WARN
# (does NOT fail — the jar still boots); --strict promotes it to FAIL. Detail NAMES the offenders
# (house style, cf. V1 naming the bad class). RED-first: no rcbackup check exists yet.

@test "V10: an rc/ editor-backup file emits a WARN row naming it, but exit stays 0 (jar otherwise valid)" {
  good_dir "$TMPDIR_T/d"; mkdir -p "$TMPDIR_T/d/rc"
  : > "$TMPDIR_T/d/rc/index.html.bak"; : > "$TMPDIR_T/d/rc/index.html.bak2"
  : > "$TMPDIR_T/d/rc/notes~";         : > "$TMPDIR_T/d/rc/merge.orig"
  : > "$TMPDIR_T/d/rc/icon16.png"      # a real asset — must NOT be flagged
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]                                  # WARN does not fail the gate
  [[ "$output" == *"WARN  rcbackup"* ]]
  # globs covered: *.bak, *.bak2 (*.bak*), *~, *.orig — all named; the real asset is not
  [[ "$output" == *"index.html.bak"* ]]
  [[ "$output" == *"notes~"* ]]
  [[ "$output" == *"merge.orig"* ]]
  [[ "$output" != *"icon16.png"* ]]
}

@test "V11: a clean rc/ (only real assets) emits NO rcbackup WARN, exit 0" {
  good_dir "$TMPDIR_T/d"; mkdir -p "$TMPDIR_T/d/rc"
  : > "$TMPDIR_T/d/rc/index.html"; : > "$TMPDIR_T/d/rc/icon16.png"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN  rcbackup"* ]]
  [[ "$output" == *"ALL PASS"* ]]
}

@test "V12: --strict promotes the rc/ backup WARN to FAIL (exit 1)" {
  good_dir "$TMPDIR_T/d"; mkdir -p "$TMPDIR_T/d/rc"
  : > "$TMPDIR_T/d/rc/index.html.bak"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" --strict "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  rcbackup"* ]]
  [[ "$output" == *"index.html.bak"* ]]
}

# --- C3-PR4 (module-palette Delta 1, the gate half): empty module.palette + declared types ---
# The retro defect: a jar with declared @NiagaraType(s) but a TOTALLY EMPTY module.palette builds,
# passes the gate, deploys — and Workbench shows nothing to drag. check_palette (default-on, reads the
# packaged module.palette + module.xml): palette entries = palette_scan ENTRY rows (folders have no entry);
# declared types = `<type ` count (B8 convention). Empty (0) + types(>=1) → WARN / --strict FAIL.
# SCOPE: empty-palette-with-types (high-signal), NOT one-<p>-per-type (would noise on internal types).

@test "V13 (palette): an EMPTY module.palette with declared types → WARN, exit 0 (names the empty palette)" {
  good_dir "$TMPDIR_T/d"                                   # module.xml declares 1 type (com.x.A)
  printf '<p m="b=baja" t="b:Folder"></p>\n' > "$TMPDIR_T/d/module.palette"   # root only — 0 <p n= entries
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]                                      # WARN does not fail the gate
  [[ "$output" == *"WARN  palette"* ]]
}

@test "V14 (palette): --strict promotes the empty-palette WARN to FAIL (exit 1)" {
  good_dir "$TMPDIR_T/d"
  printf '<p m="b=baja" t="b:Folder"></p>\n' > "$TMPDIR_T/d/module.palette"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" --strict "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  palette"* ]]
}

@test "V15 (palette): a POPULATED palette (>=1 <p n=) + types → PASS, no palette WARN" {
  good_dir "$TMPDIR_T/d"
  # Use the idiomatic b:UnrestrictedFolder root so the palette-root check (Δ1/B746) does not fire here.
  printf '<p m="b=baja" t="b:UnrestrictedFolder">\n<p n="Demo" m="x=demo" t="x:Demo"/>\n</p>\n' > "$TMPDIR_T/d/module.palette"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN  palette"* ]]
  [[ "$output" == *"PASS  palette"* ]]
}

@test "V16 (palette): a jar with NO module.palette reports SKIP (nothing to check)" {
  good_dir "$TMPDIR_T/d"                                   # no module.palette added
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"SKIP  palette"* ]]
}

@test "V17 (palette): a TYPELESS module with an empty palette must NOT warn (guard: only bites with types)" {
  good_dir "$TMPDIR_T/d"; make_module_xml "$TMPDIR_T/d" 4.14   # rewrite module.xml with ZERO declared types
  # Use the idiomatic b:UnrestrictedFolder root so the palette-root check (Δ1/B746) does not fire here,
  # keeping the assertion clean: only the empty-palette type-guard is exercised.
  printf '<p m="b=baja" t="b:UnrestrictedFolder"></p>\n' > "$TMPDIR_T/d/module.palette"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN  palette"* ]]                     # 0 types → empty palette is legitimate (mutation: drop the type guard → warns here → red)
}

@test "V18 (palette-root): module.palette root t=\"b:Folder\" → WARN palette-root; populated entries → PASS palette" {
  # Δ1/B746 §746.1: b:Folder is gated (access-controlled); b:UnrestrictedFolder is the idiomatic ungated root.
  # Using b:Folder causes "access denied" palette expansion for engineers without the folder's category permission.
  good_dir "$TMPDIR_T/d"
  printf '<p m="b=baja" t="b:Folder">\n<p n="Demo" m="x=demo" t="x:Demo"/>\n</p>\n' > "$TMPDIR_T/d/module.palette"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]                                        # WARN never changes exit code
  [[ "$output" == *"WARN  palette-root"* ]]                  # b:Folder fires the root check
  [[ "$output" == *"b:Folder"* ]]
  [[ "$output" == *"b:UnrestrictedFolder"* ]]                # the remedy is named in the message
  [[ "$output" == *"PASS  palette"* ]]                       # entries check still passes (>= 1 <p n=)
}

# --- Palette format (register C11 afl Δ3, C82 slo Δ6). A palette is a BOG document: `t=` is a type spec
# `<symbol>:<Type>` whose symbol an `m="<symbol>=<module>"` declares (ValueDocDecoder.java:1071-1073 "Invalid
# typespec", :1091 "Undeclared module symbol"); Workbench saves `n=` after `t=`; a child `<p n v/>` (with
# t= for a dynamic slot) is a slot override, not a component. [ev: retro n4-course-authoring-files-and-libraries Δ3]
# [ev: retro n4-course-handson-slotomatic-authoring Δ6]
# Named mutations: PAL-n-last -- counting only `<p n=` misses Workbench-saved entries;
# PAL-override -- counting a `v=` slot override as a component; PAL-class / PAL-prefix -- dropping the
# type-spec FAILs; PAL-comment -- reading XML comments as elements.
_pal() { good_dir "$TMPDIR_T/d"; printf '%s\n' "$@" > "$TMPDIR_T/d/module.palette"; make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"; }

@test "PAL-n-last: a Workbench-saved entry (n= after t=) counts as a component entry" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<p m="t=training" t="t:FirstComponent" n="FirstComponent" />' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  palette"*"1 component entries"* ]]
}

@test "PAL-override: a slot override child (n v, t+v for a dynamic slot) is not a component entry" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<p n="And" m="c=control" t="c:And">' \
    '  <p n="inA" f="sx" t="b:Boolean" v="false"/>' '  <p n="enabled" v="true"/>' '</p>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  palette"*"1 component entries"* ]]
}

@test "PAL-class: a Java class name as t= FAILs palette-type (Invalid typespec)" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<p n="Demo" t="com.x.BDemo"/>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  palette-type"*"com.x.BDemo"*"Java class name"* ]]
}

@test "PAL-prefix: a t= symbol no m= declared FAILs palette-type (Undeclared module symbol)" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<p n="Demo" t="x:Demo"/>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  palette-type"*"x:Demo"* ]]
}

@test "PAL-comment: an element inside an XML comment is not read; a nested b:Folder WARNs palette-root" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<!-- old: <p n="Old" t="com.x.BOld"/> -->' \
    '<p n="Sub" t="b:Folder">' '<p n="Demo" m="x=demo" t="x:Demo"/>' '</p>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"palette-type"* ]]
  [[ "$output" == *"WARN  palette-root"* ]]
  [[ "$output" == *"PASS  palette"*"1 component entries"* ]]
}

@test "PAL-unterm: an unterminated <!-- FAILs palette-parse and reports no PASS palette" {
  _pal '<p m="b=baja" t="b:UnrestrictedFolder">' '<!-- draft, never closed' '<p n="Demo" m="x=demo" t="x:Demo"/>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  palette-parse"*"unterminated comment"* ]]
  [[ "$output" != *"PASS  palette "* ]]
}

@test "PAL-root-alias: a baja Folder under any alias WARNs palette-root naming the element, root or nested" {
  _pal '<p m="bj=baja" t="bj:UnrestrictedFolder">' '<p n="Sub" t="bj:Folder">' '<p n="Demo" m="x=demo" t="x:Demo"/>' '</p>' '</p>'
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  palette-root"*"bj:Folder"*"root or nested"* ]]
}

# ---------------------------------------------------------------------------
# CAMPAIGN 8 PR11 — two verify-module wb checks. Fixtures generated in-test (n4-fixtures), no binaries.
#   wb-scaffold  a -wb jar (profile from basename) with 0 .class AND 0 palette entries -> WARN, --strict FAIL
#                (closes the :245-257 dead angle; real shape DashboardPan-wb empty scaffold).
#   phantom-dep  verify --src: a built module.xml <dependency name=X> not declared api(":X")/nre(":X")
#                in the profile .gradle.kts -> WARN per undeclared entry (real shape chihuahua-wb schedule-rt).
# RED today: neither check exists -> the row token is absent -> each pin fails for the right reason.
# Named mutations (post-green): remove wb-scaffold detection -> WB-SCAFFOLD1's WARN vanishes (a 0-class
# jar reverts to a bytecode FAIL only); drop the gradle.kts diff -> WB-DEP1's phantom-dep WARN vanishes.

@test "WB-SCAFFOLD1: a -wb jar with 0 .class AND 0 palette entries WARNs wb-scaffold (--strict FAILs)" {
  d="$TMPDIR_T/wbd"; add_manifest "$d"; add_signature "$d"
  make_module_xml "$d" 4.14                                   # baja dep, 0 types, and (below) 0 classes
  printf '<?xml version="1.0"?>\n<bajaObjectGraph version="4.0"/>\n' > "$d/module.palette"  # 0 <p n= entries
  make_jar "$TMPDIR_T/Scaffold-wb.jar" "$d"
  run "$VM" "$TMPDIR_T/Scaffold-wb.jar"
  [[ "$output" == *"wb-scaffold"* ]]
  [[ "$output" == *"WARN"* ]]
  run "$VM" --strict "$TMPDIR_T/Scaffold-wb.jar"
  [[ "$output" == *"wb-scaffold"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "WB-SCAFFOLD-badtype: a -wb palette entry with an undeclared t= still counts as an entry (no wb-scaffold row)" {
  d="$TMPDIR_T/wbb"; add_manifest "$d"; add_signature "$d"
  make_module_xml "$d" 4.14
  printf '<p m="b=baja" t="b:UnrestrictedFolder">\n<p n="Demo" t="x:Demo"/>\n</p>\n' > "$d/module.palette"
  make_jar "$TMPDIR_T/Bad-wb.jar" "$d"
  run "$VM" "$TMPDIR_T/Bad-wb.jar"
  [ "$status" -eq 1 ]                                         # palette-type FAIL
  [[ "$output" == *"FAIL  palette-type"* ]]
  [[ "$output" != *"wb-scaffold"*"0 palette entries"* ]]
}

@test "WB-DEP1: a module.xml dependency absent from the profile gradle.kts api()/nre() WARNs phantom-dep" {
  d="$TMPDIR_T/dep"; add_manifest "$d"; add_signature "$d"; make_class_file "$d/com/x/A.class" 52
  cat > "$d/META-INF/module.xml" <<'XML'
<module name="Foo" vendor="Angeles">
<dependencies><dependency name="baja" vendor="Tridium" vendorVersion="4.14"/><dependency name="schedule-rt" vendor="Tridium" vendorVersion="4.14"/></dependencies>
<types><type name="A" class="com.x.A"/></types>
</module>
XML
  make_jar "$TMPDIR_T/Foo-wb.jar" "$d"
  mkdir -p "$TMPDIR_T/mod/Foo-wb"
  make_module_include "$TMPDIR_T/mod/Foo-wb" com.x.A
  cat > "$TMPDIR_T/mod/Foo-wb/Foo-wb.gradle.kts" <<'KTS'
niagaraModule { runtimeProfile.set(wb); moduleName.set("Foo") }
dependencies { nre(":nre"); api(":baja") }   // schedule-rt is NOT declared -> phantom
KTS
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-wb.jar"
  [[ "$output" == *"phantom-dep"* ]] && [[ "$output" == *"WARN"* ]] && [[ "$output" == *"schedule-rt"* ]]
}

# WB-DEP2: a module.xml dependency declared via api(project(":X")) must NOT WARN phantom-dep.
# Real shape: UmbrellaDashboard-ux uses api(project(":UmbrellaDashboard-rt")) to depend on the
# rt profile; this form was previously not recognised, producing a false WARN.
# Named mutation: remove the project(":X") extraction from phantom-dep -> WB-DEP2 produces WARN instead of PASS.
@test "WB-DEP2: api(project(':X')) in gradle.kts is accepted as declared — no phantom-dep WARN" {
  d="$TMPDIR_T/proj"; add_manifest "$d"; add_signature "$d"; make_class_file "$d/com/x/A.class" 52
  cat > "$d/META-INF/module.xml" <<'XML'
<module name="Foo" vendor="Angeles">
<dependencies>
  <dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>
  <dependency name="Foo-rt" vendor="Angeles" vendorVersion="1.0"/>
</dependencies>
<types><type name="A" class="com.x.A"/></types>
</module>
XML
  make_jar "$TMPDIR_T/Foo-ux.jar" "$d"
  mkdir -p "$TMPDIR_T/mod/Foo-ux"
  make_module_include "$TMPDIR_T/mod/Foo-ux" com.x.A
  cat > "$TMPDIR_T/mod/Foo-ux/Foo-ux.gradle.kts" <<'KTS'
dependencies {
  nre(":nre")
  api(":baja")
  api(project(":Foo-rt"))   // project dep — must be recognised as declaring Foo-rt
}
KTS
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-ux.jar"
  # Foo-rt is declared via project(":Foo-rt") -> no phantom-dep WARN
  [[ "$output" == *"PASS  phantom-dep"* ]]
  [[ "$output" != *"WARN"*"phantom-dep"* ]]
}

# ---------------------------------------------------------------------------
# MODULETEST1 — verify --src: an -rt module with production src/**.java but no
# moduleTest-include.xml declares zero BTestNg station-integration tests -> WARN
# (--strict FAIL). Real shape: our CompPan-rt/ColdRoomPan-rt (B1028/B958). Named
# mutation: drop check_moduletest_present -> MT1 loses its WARN row.
@test "MT1: -rt with src java but no moduleTest-include.xml WARNs moduletest (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"; : > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  moduletest"* ]] && [[ "$output" == *"no moduleTest-include.xml"* ]]
}

@test "MT2: -rt with src java AND moduleTest-include.xml passes moduletest" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"; : > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  printf '<moduleTest><types/></moduleTest>\n' > "$TMPDIR_T/mod/Foo-rt/moduleTest-include.xml"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  moduletest"* ]]
}

@test "MT3: --strict promotes the missing moduleTest-include.xml to FAIL (exit 1)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"; : > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  run "$VM" --strict --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  moduletest"* ]]
}

@test "MT5: a production module-include.xml registering a srcTest/ type FAILs moduletest (exit 1)" {
  # Mutation: MT5 -- dropping the testTypesInProd call in moduleTest passes this part (PASS moduletest)
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x" "$TMPDIR_T/mod/Foo-rt/srcTest/com/x/test"
  : > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  printf 'package com.x.test;\n@NiagaraType\npublic class BFooTest extends BTestNg {}\n' > "$TMPDIR_T/mod/Foo-rt/srcTest/com/x/test/BFooTest.java"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A com.x.test.BFooTest
  printf '<moduleTest><types/></moduleTest>\n' > "$TMPDIR_T/mod/Foo-rt/moduleTest-include.xml"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  moduletest  $TMPDIR_T/Foo-rt.jar  com.x.test.BFooTest: test type in the production module-include.xml (source $TMPDIR_T/mod/Foo-rt/srcTest/com/x/test/BFooTest.java)"* ]]
  [[ "$output" != *"PASS  moduletest"* ]]
}

@test "MT4: a -ux jar is skipped by moduletest (check is -rt-only)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-ux.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-ux/src/com/x"; : > "$TMPDIR_T/mod/Foo-ux/src/com/x/A.java"
  make_module_include "$TMPDIR_T/mod/Foo-ux" com.x.A
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-ux.jar"
  [[ "$output" == *"SKIP  moduletest"* ]]
}

# ---------------------------------------------------------------------------
# CROSSMOD — check_cross_module_type: a @NiagaraProperty type= whose package is
# neither javax.baja.*, com.tridium.*, com.tridiumx.*, com.honeywell.*, nor a dir
# under src/ compiles with compileOnly(files(...)) but fails at station load as
# Missing class <mod>:<Type>. WARN severity (exit 0). [ev: corpus B740 §740.2]
# Named mutation: drop check_cross_module_type -> CROSSMOD1's WARN row vanishes.
@test "CROSSMOD1: @NiagaraProperty type from a foreign package WARNs cross-module-type (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # Foreign type: com.other.mod.ForeignEnum — package com.other.mod has no dir under src/
  printf '@NiagaraProperty(name = "mode", type = "com.other.mod.ForeignEnum")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  cross-module-type"* ]] && [[ "$output" == *"com.other.mod.ForeignEnum"* ]]
}

@test "CROSSMOD2: baja and own-package types pass cross-module-type (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # javax.baja.* -> excluded; com.x.LocalMode -> own package (com/x dir present under src/)
  printf '@NiagaraProperty(name = "status", type = "javax.baja.status.BStatusNumeric")\n@NiagaraProperty(name = "local", type = "com.x.LocalMode")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  cross-module-type"* ]]
  [[ "$output" != *"WARN  cross-module-type"* ]]
}

@test "CROSSMOD3: no --src skips cross-module-type check" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"SKIP  src-checks"*"cross-module-type"* ]]
}

# ---------------------------------------------------------------------------
# TRANSOP — check_transient_operator (Δ9): a @NiagaraProperty slot combining both
# Flags.TRANSIENT and Flags.OPERATOR is a silent config-loss bug — TRANSIENT = not
# persisted; OPERATOR = operator-writable config; the setpoint reverts on every restart.
# WARN severity (exit 0); SKIP without --src or no src/.
# Named mutation: drop check_transient_operator -> TRANSOP1's WARN row vanishes.
# [ev: corpus B755 §755.5, B4 §4.1.2]

@test "TRANSOP1: TRANSIENT+OPERATOR on the same slot WARNs transient-operator (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # TRANSIENT + OPERATOR together: operator sets a setpoint, restart silently reverts it
  printf '@NiagaraProperty(name = "setpoint", flags = Flags.TRANSIENT | Flags.OPERATOR, value = "0.0")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  transient-operator"* ]]
}

@test "TRANSOP2: OPERATOR without TRANSIENT passes transient-operator (correct persisted setpoint)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # SUMMARY|OPERATOR only — no TRANSIENT — correct for a persisted operator-writable slot
  printf '@NiagaraProperty(name = "setpoint", flags = Flags.SUMMARY | Flags.OPERATOR, value = "0.0")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  transient-operator"* ]]
}

# ---------------------------------------------------------------------------
# CPT3 — check_compact3_imports (Δ11): rt/ux source that imports java.awt.*,
# javax.swing.*, or java.sql.* compiles under JDK 8 but throws NoClassDefFoundError
# on the station (NRE ships the Compact 3 JRE subset). wb/se are exempt.
# WARN severity (exit 0); SKIP for non-rt/ux or without --src.
# Named mutation: drop check_compact3_imports -> CPT3-1's WARN row vanishes.
# [ev: corpus B756 §756.2]

@test "CPT3-1: import java.awt.* in -rt source WARNs compact3-import (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # java.awt is absent from the NRE Compact 3 subset — compiles fine on JDK 8, crashes live
  printf 'import java.awt.Color;\nclass A {}\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  compact3-import"* ]]
}

@test "CPT3-2: no Compact3-unsafe imports in -rt source passes compact3-import (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # javax.baja.* is Compact3-safe; no forbidden import
  printf 'import javax.baja.sys.BObject;\nclass A {}\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  compact3-import"* ]]
}

# ---------------------------------------------------------------------------
# SUBLEAK — check_subscription_leak (Δ6): a class that extends TypeSubscriber but
# has no stopped() override never calls unsubscribeAll(); typeSubscriptionMap holds
# strong refs per type per event-id on the space = leak until station restart.
# WARN severity (exit 0); SKIP without --src or no src/.
# Named mutation: drop check_subscription_leak -> SUBLEAK1's WARN row vanishes.
# [ev: corpus B867 §867.2, B408 §408.4]

@test "SUBLEAK1: TypeSubscriber without stopped() WARNs subscription-leak (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # extends TypeSubscriber with no stopped() override — subscriptions never torn down
  printf 'class A extends TypeSubscriber { public void event(BComponentEvent e){} }\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  subscription-leak"* ]]
}

@test "SUBLEAK2: TypeSubscriber with stopped() passes subscription-leak (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # extends TypeSubscriber AND overrides stopped() with unsubscribeAll() — clean
  printf 'class A extends TypeSubscriber { public void event(BComponentEvent e){} public void stopped() { unsubscribeAll(); } }\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  subscription-leak"* ]]
}

# ---------------------------------------------------------------------------
# SLOTWALL — check_slot_wall (SLOT-WALL-LINT1): a single class with more than 15
# @NiagaraProperty declarations is a flat slot wall — property sheet and Link picker
# sprawl above that count; compose into child BComponents (logic.md L21).
# WARN severity (exit 0); SKIP without --src.
# Named mutation: drop check_slot_wall -> SLOTWALL1's WARN vanishes.
# [ev: corpus B737 §B.2-B.3]

@test "SLOTWALL1: >15 @NiagaraProperty in one class WARNs slot-wall (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # 16 @NiagaraProperty annotations on one class — exceeds the 15-slot threshold
  {
    printf 'class A {\n'
    for i in $(seq 1 16); do printf '  @NiagaraProperty(name = "slot%d", value = "0.0")\n' "$i"; done
    printf '}\n'
  } > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  slot-wall"* ]]
  [[ "$output" == *"16 properties in class A"* ]]
}

@test "SLOTWALL2: <=15 @NiagaraProperty in one class passes slot-wall (exit 0)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  # 15 @NiagaraProperty annotations — at the threshold, not over
  {
    printf 'class A {\n'
    for i in $(seq 1 15); do printf '  @NiagaraProperty(name = "slot%d", value = "0.0")\n' "$i"; done
    printf '}\n'
  } > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  slot-wall"* ]]
  [[ "$output" != *"WARN  slot-wall"* ]]
}

# ---------------------------------------------------------------------------
# STSAVE — station-save: the classes under <profile>/src that call Sys.getStation().save(), each at
# file:line. One config.bog per station: one operator change is ONE station save, so a second requester is
# reported before deploy (types/logic.md § Restart & persistence). 0 or 1 PASS, 2 or more one WARN; never a
# FAIL, with or without --strict, so an existing module keeps building. Cases: go/internal/verifymodule
# stationsave_test.go (comment, string, split across lines).
# Named mutation: match the raw lines instead of the javasrc tokens -> STSAVE2 counts the comment and WARNs.
# [ev: retro double-station-save Δ3]
stsave_src() {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  printf '<types/>\n' > "$TMPDIR_T/mod/Foo-rt/moduleTest-include.xml"   # moduletest PASSes, so --strict can exit 0
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  printf 'class Saver {\n  void tick() {\n    Sys.getStation().save();\n  }\n}\n' > "$TMPDIR_T/mod/Foo-rt/src/com/x/Saver.java"
}

@test "STSAVE1: two classes that request a station save WARN station-save and name both (exit 0, also --strict)" {
  stsave_src; src="$TMPDIR_T/mod/Foo-rt/src/com/x"
  printf 'class Other {\n  void t() { Sys.getStation().save(); }\n}\n' > "$src/Other.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  station-save  $TMPDIR_T/Foo-rt.jar  2 classes call Sys.getStation().save(): $src/Other.java:2, $src/Saver.java:3 "* ]]
  [[ "$output" == *"reported, never a FAIL"* ]]
  run "$VM" --strict --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  station-save"* ]]
}

@test "STSAVE2: one requester is a PASS row that names it; a call in a comment is not a second one" {
  stsave_src; src="$TMPDIR_T/mod/Foo-rt/src/com/x"
  printf 'class Doc {\n  // SAVE -> Sys.getStation().save();\n  String s = "Sys.getStation().save()";\n}\n' > "$src/Doc.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  printf '%s\n' "$output" | grep -qxF "$(vsrc_row PASS station-save "$TMPDIR_T/Foo-rt.jar" "1 class calls Sys.getStation().save(): $src/Saver.java:3")"
}

# ---- facets-req: BFacets.makeNumeric conveys a unit/precision without the UNITS/PRECISION token ----
# [ev: retro comppan-fase2-amps-alarms Δ1] — a real `overAmpsLimit` slot faceted with
# BFacets.makeNumeric(BUnit.getUnit("ampere"), ...) WARNed "missing UNITS" on every run.
# Named mutations VMN1/VMN3: see the verify-module.sh header (facets-req).
vmn_src() {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x"
  cat > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
}

@test "VMN1: a *Limit slot faceted with BFacets.makeNumeric(BUnit..., ...) does NOT WARN missing UNITS" {
  vmn_src <<'JAVA'
package com.x;
@NiagaraProperty(
  name = "overAmpsLimit",
  type = "double",
  defaultValue = "30d",
  flags = Flags.OPERATOR,
  facets = @Facet("BFacets.makeNumeric(BUnit.getUnit(\"ampere\"), 1, 0, 200)")
)
public class A extends BComponent {}
JAVA
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  facets-req"* ]]
  [[ "$output" != *"missing UNITS"* ]]
}

@test "VMN2: a count-like slot faceted with BFacets.makeNumeric(0) does NOT WARN missing PRECISION" {
  vmn_src <<'JAVA'
package com.x;
@NiagaraProperty(name = "stagesOn", type = "double", defaultValue = "0d", flags = Flags.READONLY, facets = @Facet("BFacets.makeNumeric(0)"))
public class A extends BComponent {}
JAVA
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  facets-req"* ]]
  [[ "$output" != *"missing PRECISION"* ]]
}

@test "VMN3: a *Setpoint slot with a precision-only BFacets.makeNumeric(1) still WARNs missing UNITS" {
  vmn_src <<'JAVA'
package com.x;
@NiagaraProperty(name = "suctionSetpoint", type = "double", defaultValue = "20d", flags = Flags.OPERATOR, facets = @Facet("BFacets.makeNumeric(1)"))
public class A extends BComponent {}
JAVA
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  facets-req"* ]] && [[ "$output" == *"suctionSetpoint missing UNITS"* ]]
}

# polish-2026-10-02 P2a (#199 WU6a): a named-constant PRECISION is not a unit. makeNumeric(<int>) is the
# only one-argument overload, so a lone identifier argument is a precision; a unit needs the
# (<unit>, <precision>, ...) form or an argument that names a unit.
@test "VMN4: a *Setpoint slot with a precision-only BFacets.makeNumeric(PRECISION) still WARNs missing UNITS" {
  vmn_src <<'JAVA'
package com.x;
@NiagaraProperty(name = "suctionSetpoint", type = "double", defaultValue = "20d", flags = Flags.OPERATOR, facets = @Facet("BFacets.makeNumeric(PRECISION)"))
public class A extends BComponent {}
JAVA
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  facets-req"* ]] && [[ "$output" == *"suctionSetpoint missing UNITS"* ]]
}

@test "VMN5: a *Limit slot with BFacets.makeNumeric(AMPS, PRECISION) (named unit constant) does NOT WARN" {
  vmn_src <<'JAVA'
package com.x;
@NiagaraProperty(name = "overAmpsLimit", type = "double", defaultValue = "30d", flags = Flags.OPERATOR, facets = @Facet("BFacets.makeNumeric(AMPS, PRECISION)"))
public class A extends BComponent {}
JAVA
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"missing UNITS"* ]]
}

# --- VSRC: the shared --src check opening (src_or_skip / src_dir_or_skip) and Java walk (java_files) ---
# Every --src check opens the same way: without --src it joins the one SKIP src-checks row, then (for the checks that walk
# <profile>/src) SKIP "no <profile>/src" when that dir is absent. VSRC1/VSRC2 pin those exact rows per
# check, so a refactor of the shared opening cannot drop or reword one. VSRC3 pins the D9b dot-dir prune
# of the shared walk for every walking check.
# NAMED MUTATION: drop a check from the noSrc list in src_or_skip (nosrc.go) -> VSRC1 fails.
# NAMED MUTATION: drop `-type d -name '.*' -prune -o` from java_files -> VSRC3 fails.

# vsrc_row <status> <check> <jar> <detail>: one report row in verify-module's exact format.
vsrc_row() { printf '%-4s  %-9s  %s  %s\n' "$1" "$2" "$3" "$4"; }

@test "VSRC1: without --src the twelve source checks are ONE SKIP src-checks row and the verdict says so (#1490)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  j="$TMPDIR_T/Foo-rt.jar"
  run "$VM" "$j"
  [ "$status" -eq 0 ]
  names="typecount, facets, facets-req, ord-literal, phantom-dep, moduletest, cross-module-type, transient-operator, compact3-import, subscription-leak, slot-wall, station-save"
  row=$(vsrc_row SKIP src-checks "$j" "--src not given: 12 checks not run ($names)")
  printf '%s\n' "$output" | grep -qxF "$row" || { echo "missing row: $row"; return 1; }
  [[ "$output" != *"no --src"* ]]
  [[ "$output" == *"-> ALL PASS (source checks not run)"* ]]
}

@test "VSRC1b: --require-src without --src is FAILED, exit 1 (#1490)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  run "$VM" --require-src "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"-> FAILED (--require-src: --src not given)"* ]]
}

@test "VSRC2: --src with no <profile>/src makes every walking check report SKIP 'no <pd>/src' (exact rows)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  j="$TMPDIR_T/Foo-rt.jar"; pd="$TMPDIR_T/mod/Foo-rt"
  run "$VM" --src "$TMPDIR_T/mod" "$j"
  [ "$status" -eq 0 ]
  for c in facets facets-req ord-literal cross-module-type transient-operator compact3-import \
           subscription-leak slot-wall station-save; do
    row=$(vsrc_row SKIP "$c" "$j" "no $pd/src")
    printf '%s\n' "$output" | grep -qxF "$row" || { echo "missing row: $row"; return 1; }
  done
  printf '%s\n' "$output" | grep -qxF "$(vsrc_row PASS typecount "$j" "jar declares 1 types == module-include.xml")"
  printf '%s\n' "$output" | grep -qxF "$(vsrc_row SKIP phantom-dep "$j" "no *.gradle.kts in $pd")"
  printf '%s\n' "$output" | grep -qxF "$(vsrc_row SKIP moduletest "$j" "no production .java under src/")"
}

@test "VSRC3: a dot-dir (.deploy-baseline) under src is pruned by every walking check (D9b)" {
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  src="$TMPDIR_T/mod/Foo-rt/src"; mkdir -p "$src/com/x" "$src/.deploy-baseline/com/x"
  printf 'package com.x;\npublic class A extends BComponent {}\n' > "$src/com/x/A.java"
  # The stale snapshot trips every walking check; none of it may be reported.
  {
    printf 'package com.x;\nimport java.awt.Color;\n'
    printf 'public class Stale extends TypeSubscriber {\n'
    printf '  Object f = BFacets.make(BFacets.MIN, -40);\n'
    printf '  String o = "station:|slot:/Drivers";\n'
    printf '  @NiagaraProperty(name = "roomSetpoint", type = "double", flags = Flags.OPERATOR)\n'
    printf '  @NiagaraProperty(name = "t", type = "double", flags = Flags.TRANSIENT | Flags.OPERATOR)\n'
    printf '  @NiagaraProperty(name = "f", type = "org.other.Foreign")\n'
    for i in $(seq 1 16); do printf '  @NiagaraProperty(name = "p%s", type = "boolean")\n' "$i"; done
    printf '  void s() { Sys.getStation().save(); }\n'
    printf '}\n'
  } > "$src/.deploy-baseline/com/x/Stale.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"deploy-baseline"* ]]
  for c in facets facets-req ord-literal cross-module-type transient-operator compact3-import \
           subscription-leak slot-wall station-save; do
    printf '%s\n' "$output" | grep -qE "^PASS  $c " || { echo "no PASS row for $c"; return 1; }
  done
}

# --- #260 (retro n4-course-signed-jars-gate-fix Δ1-Δ3): false FAILs on live-loaded jars ---
# The course jars were signed by the CodeSigning profile (META-INF/CODESIGN.SF + CODESIGN.RSA), loaded live
# under moduleVerificationMode=high, and still FAILed `signed`, `bytecode` and `types` here.

# signed_jar <jar> <alias> <key-ext>: good_dir with the NIAGARA4 pair swapped for <alias>.SF + <alias>.<key-ext>
signed_jar() {
  good_dir "$TMPDIR_T/d"; rm "$TMPDIR_T/d/META-INF/NIAGARA4.SF" "$TMPDIR_T/d/META-INF/NIAGARA4.RSA"
  add_signature "$TMPDIR_T/d" "$2" "$3"; make_jar "$1" "$TMPDIR_T/d"; rm -rf "$TMPDIR_T/d"
}

@test "VSIG1: an alias-named signature (CODESIGN.SF + .RSA, SERVER1 + .DSA, EC1 + .EC) PASSes signed and names the alias" {
  for pair in CODESIGN:RSA SERVER1:DSA EC1:EC; do
    signed_jar "$TMPDIR_T/j.jar" "${pair%%:*}" "${pair##*:}"
    run "$VM" "$TMPDIR_T/j.jar"
    [ "$status" -eq 0 ] || { echo "$pair: $output"; return 1; }
    printf '%s\n' "$output" | grep -E '^PASS  signed ' | grep -qF "${pair%%:*}" || { echo "$pair: $output"; return 1; }
    rm -f "$TMPDIR_T/j.jar"
  done
}

@test "VSIG2: a .SF without its signature block file (.RSA/.DSA/.EC) FAILs signed" {
  good_dir "$TMPDIR_T/d"; rm "$TMPDIR_T/d/META-INF/NIAGARA4.RSA"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  printf '%s\n' "$output" | grep -E '^FAIL  signed ' | grep -qF 'NIAGARA4.SF'
}

@test "VSIG3: a jar with no META-INF/*.SF at all FAILs signed with \"no META-INF/*.SF\"" {
  good_dir "$TMPDIR_T/d"; rm "$TMPDIR_T/d/META-INF/NIAGARA4.SF" "$TMPDIR_T/d/META-INF/NIAGARA4.RSA"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  printf '%s\n' "$output" | grep -E '^FAIL  signed ' | grep -qF 'no META-INF/*.SF'
}

@test "VMR1: a major-55 class under META-INF/versions/ is ignored by bytecode and counted in the detail" {
  good_dir "$TMPDIR_T/d"; make_class_file "$TMPDIR_T/d/META-INF/versions/11/com/y/Z.class" 55
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  printf '%s\n' "$output" | grep -E '^PASS  bytecode ' | grep -qF '2 classes, all major 52; 1 multi-release classes ignored'
}

@test "VMR3: a jar whose only classes sit under META-INF/versions/ FAILs bytecode and still counts the ignored ones" {
  good_dir "$TMPDIR_T/d"; find "$TMPDIR_T/d" -name '*.class' -delete
  make_class_file "$TMPDIR_T/d/META-INF/versions/11/com/y/Z.class" 55
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  printf '%s\n' "$output" | grep -E '^FAIL  bytecode ' | grep -qF 'no .class entries outside META-INF/versions/; 1 multi-release classes ignored'
}

@test "VMR2: a major-55 class OUTSIDE META-INF/versions/ still FAILs bytecode (the skip is path-scoped)" {
  good_dir "$TMPDIR_T/d"; make_class_file "$TMPDIR_T/d/META-INF/versions/11/com/y/Z.class" 55
  make_class_file "$TMPDIR_T/d/com/x/versions/C.class" 55
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  printf '%s\n' "$output" | grep -E '^FAIL  bytecode ' | grep -qF 'com/x/versions/C.class major=55'
}

@test "VM-walk-locked: a --src sub-directory find cannot enter is an env error (exit 3), never ALL PASS" {
  # Mutation: VM-walk-locked -- java_files as a bare find drops its status; every --src check passes on a partial tree.
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x" "$TMPDIR_T/mod/Foo-rt/src/locked"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  printf '@NiagaraProperty(name = "setpoint", flags = Flags.TRANSIENT | Flags.OPERATOR, value = "0.0")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/locked/A.java"
  chmod 000 "$TMPDIR_T/mod/Foo-rt/src/locked"
  if [ -r "$TMPDIR_T/mod/Foo-rt/src/locked" ]; then chmod 755 "$TMPDIR_T/mod/Foo-rt/src/locked"; skip "running as root"; fi
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  chmod 755 "$TMPDIR_T/mod/Foo-rt/src/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"verify-module: cannot list every file under $TMPDIR_T/mod/Foo-rt/src: "*"locked"* ]]
  [[ "$output" != *"ALL PASS"* ]]
}

@test "VM-worktrees: a *-worktrees sub-directory under --src is pruned, so a checkout copy never doubles a WARN" {
  # Mutation: VM-worktrees -- java_files without the *-worktrees prune prints the transient-operator WARN twice.
  good_dir "$TMPDIR_T/d"; make_jar "$TMPDIR_T/Foo-rt.jar" "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/mod/Foo-rt/src/com/x" "$TMPDIR_T/mod/Foo-rt/src/x-worktrees/feat"
  make_module_include "$TMPDIR_T/mod/Foo-rt" com.x.A
  printf '@NiagaraProperty(name = "setpoint", flags = Flags.TRANSIENT | Flags.OPERATOR, value = "0.0")\n' \
    > "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java"
  cp "$TMPDIR_T/mod/Foo-rt/src/com/x/A.java" "$TMPDIR_T/mod/Foo-rt/src/x-worktrees/feat/A.java"
  run "$VM" --src "$TMPDIR_T/mod" "$TMPDIR_T/Foo-rt.jar"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'WARN  transient-operator')" -eq 1 ]
}

# --- #1209 part 3: the auditor names in bytecode (a jar nobody here wrote is checked too) ---
# Tamper.class / Clean.class are javac --release 8 output kept in go/internal/jarversion/testdata (a class file
# cannot be generated in-test): Tamper calls Sys.setAuditor, sets Nre.auditor and calls Nre.setSecurityAuditor;
# Clean only calls Sys.getAuditor.

@test "VM-auditor: a class that refers to Sys.setAuditor, Nre.auditor and Nre.setSecurityAuditor is a WARN row naming it, exit stays 0" {
  good_dir "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/d/com/acme"
  cp "$BATS_TEST_DIRNAME/../go/internal/jarversion/testdata/Tamper.class" "$TMPDIR_T/d/com/acme/Tamper.class"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  auditor-tamper"*"1 class references the station auditor setters: com.acme.Tamper (Sys.setAuditor, Nre.auditor, Nre.setSecurityAuditor)"* ]]
}

@test "VM-auditor-strict: --strict makes the auditor-tamper row a FAIL (exit 1)" {
  good_dir "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/d/com/acme"
  cp "$BATS_TEST_DIRNAME/../go/internal/jarversion/testdata/Tamper.class" "$TMPDIR_T/d/com/acme/Tamper.class"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" --strict "$TMPDIR_T/j.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  auditor-tamper"*"com.acme.Tamper"* ]]
}

@test "VM-auditor-clean: a class that only calls Sys.getAuditor, and the header-only fake classes, give no auditor-tamper row" {
  good_dir "$TMPDIR_T/d"
  mkdir -p "$TMPDIR_T/d/com/acme"
  cp "$BATS_TEST_DIRNAME/../go/internal/jarversion/testdata/Clean.class" "$TMPDIR_T/d/com/acme/Clean.class"
  make_jar "$TMPDIR_T/j.jar" "$TMPDIR_T/d"
  run "$VM" "$TMPDIR_T/j.jar"
  [ "$status" -eq 0 ]
  [[ "$output" != *"auditor-tamper"* ]]
  [[ "$output" == *"ALL PASS"* ]]
}
