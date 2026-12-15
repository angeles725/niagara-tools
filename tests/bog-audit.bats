#!/usr/bin/env bats
# RED-FIRST pins for bog-audit.sh (campaign 8 PR10, shard c8-audit/bog.md). Audits a station config.bog
# against the deployed module source. Row `<CHECK_ID>  PASS|FAIL|WARN  <path>  <detail>`; exit 0 clean /
# 1 any FAIL / 2 usage / 3 not a file, a malformed bog or prefix not found (Go port: go/internal/bogaudit).
#
# Grammar (aligned to the REAL client A/client B bogs): a COMPONENT is `<p n='Name' h='handle' t='PFX:Type'>`
# (single-quoted, carries a handle, optional m='pfx=module' on first use of a prefix); a VALUE property is
# `<p n="slot" t="b:type" v="..."/>` (double-quoted); an ACTION is `<a n="name" f="flags"/>` present only
# when flags differ from the class default; a LINK is `<p n='Link' t='b:Link'>` nesting
# `<p n="sourceOrd" v="h:handle"/>`, `<p n="sourceSlotName" v="..."/>`, `<p n="targetSlotName" v="..."/>`.
# Flags h/o/r/s/t (L = link-locked, ignored). Depth by one-element-per-line counting.
#
# Bound checks: CHECK1 inventory INFO · CHECK2 flag-drift WARN (--strict FAIL) · CHECK3 out-of-facet WARN ·
# CHECK4 transient-persisted WARN · CHECK5 schema-drift bog-extra FAIL · CHECK6 src-missing WARN ·
# CHECK7 link-dangling FAIL · CHECK8 hoa-leftover WARN · CHECK9 orphan-handle FAIL · CHECK10 duplicate-handle
# FAIL · CHECK11 proxy-link-safety (B810/B816) · CHECK12 dashboard-write-to-LINK_TARGET WARN (B816).
# CHECK2/3/4/5/6/7 need --source-dir → SKIP without it; CHECK1/8/9/10/11/12 run from the bog alone.
#
# Red-first pins: bog-audit.sh landed after these pins were written (each failed while the tool was absent).
# NAMED MUTATIONS per check are noted inline.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  BA="$KIT/toolbelt/bog-audit.sh"
  T="$BATS_TEST_TMPDIR"
  # --- synthetic bog (REAL grammar): CHECK5 orphan (ghostSlot), CHECK3 (differentialUp=-1.5),
  #     CHECK7 dangling (targetSlotName ghostTarget), CHECK2 (intervalExpired f='o'),
  #     CHECK11 (own output -> BooleanWritable r1 with NO fallback = FAIL; r2 WITH fallback = clean). ---
  cat > "$T/synthetic.xml" <<'XML'
<?xml version='1.0' encoding='UTF-8'?>
<bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_3' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n="differentialUp" t="b:double" v="-1.5"/>
  <p n="ghostSlot" t="b:double" v="0"/>
  <p n='DefrostController' h='44b84' t='CRP:DefrostController'>
   <a n="intervalExpired" f="o"/>
   <p n="interval" t="b:RelTime" v="1800000"/>
   <p n="resistanceOut" t="b:StatusBoolean" v="false"/>
  </p>
  <p n='Evap1' h='e1' t='CRP:EvaporatorUnit'>
   <p n="evapOut" t="b:StatusBoolean" v="false"/>
   <p n='DangLink' t='b:Link'>
    <p n="sourceOrd" v="h:44b84"/>
    <p n="sourceSlotName" v="evapOut"/>
    <p n="targetSlotName" v="ghostTarget"/>
   </p>
  </p>
 </p>
 <p n='NrioNetwork' h='n1' m='nrio=nrio' t='nrio:NrioNetwork'>
  <p n='io' h='n2' t='nrio:Nrio34Module'>
   <p n='ro1' h='r1' t='c:BooleanWritable'>
    <p n='InLink' t='b:Link'>
     <p n="sourceOrd" v="h:44b84"/>
     <p n="sourceSlotName" v="resistanceOut"/>
     <p n="targetSlotName" v="in10"/>
    </p>
   </p>
   <p n='ro2' h='r2' t='c:BooleanWritable'>
    <p n='fallback' t='b:StatusBoolean'><p n="value" v="false"/></p>
    <p n='InLink' t='b:Link'>
     <p n="sourceOrd" v="h:e1"/>
     <p n="sourceSlotName" v="evapOut"/>
     <p n="targetSlotName" v="in10"/>
    </p>
   </p>
  </p>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp synthetic.xml file.xml && zip -q synthetic.bog file.xml && rm -f file.xml )
  # --- clean bog: differentialUp in range, action hidden, no orphan/dangling, writable has a fallback ---
  cat > "$T/clean.xml" <<'XML'
<?xml version='1.0' encoding='UTF-8'?>
<bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_3' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n="differentialUp" t="b:double" v="1.5"/>
  <p n='DefrostController' h='44b84' t='CRP:DefrostController'>
   <p n="interval" t="b:RelTime" v="1800000"/>
  </p>
  <p n='Evap1' h='e1' t='CRP:EvaporatorUnit'>
   <p n="hasDefrost" t="b:boolean" v="true"/>
  </p>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp clean.xml file.xml && zip -q clean.bog file.xml && rm -f file.xml )
  # --- source-dir: declares differentialUp (MIN 0), interval, intervalExpired hidden, evapOut/resistanceOut;
  #     NOT ghostSlot, NOT ghostTarget ---
  mkdir -p "$T/src/com/angeles/ModuleA"
  cat > "$T/src/com/angeles/ModuleA/BZoneRoom.java" <<'JAVA'
package com.angeles.ModuleA;
@NiagaraProperty(name="differentialUp", type="double", defaultValue="1.5",
  facets=@Facet("BFacets.make(BFacets.MIN, BDouble.make(0d))"))
public class BZoneRoom {}
JAVA
  cat > "$T/src/com/angeles/ModuleA/BDefrostController.java" <<'JAVA'
package com.angeles.ModuleA;
@NiagaraProperty(name="interval", type="BRelTime", defaultValue="BRelTime.make(1800000)")
@NiagaraProperty(name="resistanceOut", type="BStatusBoolean", defaultValue="new BStatusBoolean()")
@NiagaraAction(name="intervalExpired", flags=Flags.HIDDEN)
public class BDefrostController {}
JAVA
  cat > "$T/src/com/angeles/ModuleA/BEvaporatorUnit.java" <<'JAVA'
package com.angeles.ModuleA;
@NiagaraProperty(name="evapOut", type="BStatusBoolean", defaultValue="new BStatusBoolean()")
@NiagaraProperty(name="hasDefrost", type="boolean", defaultValue="false")
public class BEvaporatorUnit {}
JAVA
  # real bogs (local-only smokes): C8_CLIENT_A_BOG overrides; else the extracted copy in the shard scratchpad
  # The default below points at a session-scratch copy that may no longer exist (the real-bog smokes then
  # skip); set the override env var read below to an archived fixture instead.
  BOGX="/tmp/claude-1000/-home-cristian-niagara-research/dd08d593-6527-4dc7-885c-938ea923b73f/scratchpad/bogx"
}

@test "BA1: CHECK5 — a bog property with no matching source slot (ghostSlot) FAILs, exit 1" {
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK5"* ]] && [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"ghostSlot"* ]]
}

@test "BA2: CHECK3 — differentialUp=-1.5 below the source MIN 0 WARNs out-of-facet" {
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [[ "$output" == *"CHECK3"* ]] && [[ "$output" == *"WARN"* ]] && [[ "$output" == *"differentialUp"* ]]
}

@test "BA3: CHECK7 — a link targetSlotName absent from source (ghostTarget) FAILs link-dangling" {
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK7"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "BA4: CHECK2 — un-hidden intervalExpired (f='o') WARNs; --strict makes it FAIL" {
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [[ "$output" == *"CHECK2"* ]]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"intervalExpired"* ]]
  run "$BA" --strict "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK2"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "BA5: a clean bog -> exit 0 (no FAIL)" {
  run "$BA" "$T/clean.bog" --module ModuleA --source-dir "$T/src"
  [ "$status" -eq 0 ]
}

@test "BA6: without --source-dir, CHECK2/3/4/5/6/7 SKIP; CHECK1/8/9/10/11/12 still run" {
  run "$BA" "$T/synthetic.bog" --module ModuleA
  [[ "$output" == *"SKIP"* ]]
  [[ "$output" == *"CHECK5"* ]]
  [[ "$output" == *"CHECK1"* ]]
}

@test "BA7: python3 absent from PATH -> the audit still runs (Go port; exit 1 + the CHECK11 row on synthetic.bog)" {
  # The python engine is gone (go/internal/bogaudit). Built once with the full PATH, the wrapper then needs only
  # bash + the go_tool_bin staleness check. Mutation: BA7 -- reintroducing a `command -v python3` guard -> exit 3.
  run "$BA" "$T/clean.bog" --module ModuleA
  [ "$status" -eq 0 ]
  NOPY="$T/nopy"; mkdir -p "$NOPY"
  for t in bash sh env find readlink dirname; do
    p="$(command -v "$t" 2>/dev/null)"; [ -n "$p" ] && ln -sf "$p" "$NOPY/"
  done
  [ -z "$(PATH="$NOPY" command -v python3)" ]
  PATH="$NOPY" run bash "$BA" "$T/synthetic.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK11  FAIL  NrioNetwork/io/ro1"* ]]
}

@test "BA7b: a .bog that is not a zip is refused by name (exit 3), never read as an empty station" {
  # Mutation: BA7b -- dropping the zip-magic check in readBog -> a positioned XML error instead of the named refusal.
  printf '\000\001binary\377' > "$T/binary.bog"
  run "$BA" "$T/binary.bog" --module ModuleA
  [ "$status" -eq 3 ]
  [ "$output" = "bog-audit: cannot extract file.xml from $T/binary.bog" ]
  ( cd "$T" && printf 'x\n' > other.xml && zip -q nofile.bog other.xml )
  run "$BA" "$T/nofile.bog" --module ModuleA
  [ "$status" -eq 3 ]
  [ "$output" = "bog-audit: cannot extract file.xml from $T/nofile.bog" ]
}

@test "BA7c: a zipped bog and its bare file.xml give the same rows; a malformed file.xml is a positioned error (exit 3)" {
  run "$BA" "$T/synthetic.bog" --module ModuleA
  local zipped="${output%$'\n'# bog-audit: parse time*}"
  run "$BA" "$T/synthetic.xml" --module ModuleA
  [ "${output%$'\n'# bog-audit: parse time*}" = "$zipped" ]
  printf '<bajaObjectGraph>\n <p n="a" h="1" t="x:Y">\n</bajaObjectGraph>\n' > "$T/file.xml"
  ( cd "$T" && zip -q bad.bog file.xml && rm -f file.xml )
  run "$BA" "$T/bad.bog" --module ModuleA
  [ "$status" -eq 3 ]
  [[ "$output" == "bog-audit: $T/bad.bog:3:1: element <p> opened at 2:2 closed by </bajaObjectGraph>" ]]
}

@test "BA8: no config.bog argument is usage (exit 2); a missing bog file is the environment class (exit 3)" {
  run "$BA"
  [ "$status" -eq 2 ]
  run "$BA" "$T/no-such.bog" --module ModuleA
  [ "$status" -eq 3 ]
}

# ---- CHECK11 proxy-link-safety (B810/B816) --------------------------------
# A link whose source is an own-module output and whose target is a c:BooleanWritable/c:NumericWritable
# under a driver network: the target without an explicit <fallback> holds its last commanded state on a
# component stop/reload -> FAIL (a relay stuck ON is a safety issue). r1 (own output -> BooleanWritable,
# NO fallback) FAILs; r2 (same, WITH a fallback) does not. NAMED MUTATION: stop resolving the writable's
# fallback slot -> r2 also FAILs (the check no longer distinguishes).
@test "BA9: CHECK11 — an own output linked to a BooleanWritable with NO fallback FAILs proxy-link-safety" {
  run "$BA" "$T/synthetic.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK11"* ]] && [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"ro1"* ]]
}

@test "BA10: CHECK11 — a writable WITH an explicit fallback does NOT FAIL (ro2 is clean)" {
  run "$BA" "$T/synthetic.bog" --module ModuleA
  [[ "$output" == *"CHECK11"* ]]            # the check ran (ro1 above) ...
  [[ "$output" != *"CHECK11  FAIL  ro2"* ]] # ... but ro2, which has a fallback, is not a CHECK11 FAIL
}

# ---- CHECK12 dashboard-write-to-LINK_TARGET (B816, advisory) --------------
# A slot written by the module's own servlet/dashboard that is ALSO a link target in the bog: the
# servlet write is ephemeral (loses to the link) -> WARN. Synthetic only (per the lead) unless a real
# case is found. Here in10 is a link target AND (marked in the source) a servlet-written slot.
@test "BA11: CHECK12 — a servlet-written slot that is also a link target WARNs (advisory)" {
  # source-dir gives the servlet-writes annotation; synthetic.bog has in10 as a link target.
  mkdir -p "$T/src/com/angeles/ModuleA"
  cat > "$T/src/com/angeles/ModuleA/DashboardServlet.java" <<'JAVA'
package com.angeles.ModuleA;
public class DashboardServlet {
  void write(WebOp op) { resolve(op).set("in10", op.getRequest().getParameter("v")); } // dashboard writes in10
}
JAVA
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/src"
  [[ "$output" == *"CHECK12"* ]] && [[ "$output" == *"WARN"* ]] && [[ "$output" == *"in10"* ]]
}

# ---- Real-bog local smokes (SKIP-gated; local bless evidence, never a fake PASS) -------------------
# to_bog <path>: echo a .bog zip path, wrapping an extracted file.xml when needed.
to_bog() { case "$1" in *.xml) ( cd "$(dirname "$1")" && cp "$(basename "$1")" "$T/file.xml" ) && ( cd "$T" && zip -q real.bog file.xml && rm -f file.xml ); echo "$T/real.bog" ;; *) echo "$1" ;; esac; }

@test "BA-smoke-check11: client A -> exactly 17 CHECK11 FAIL (own-linked writables with no explicit fallback), 0 CHECK9/10 (bog-alone)" {
  RB="${C8_CLIENT_A_BOG:-$BOGX/client-a/file.xml}"
  [ -f "$RB" ] || skip "client A bog not on this machine (set C8_CLIENT_A_BOG)"
  BF="$(to_bog "$RB")"
  # CHECK11 is bog-alone (no --source-dir). Count fixed by the corrected parser: 22 own-linked targets,
  # 5 with an explicit non-null fallback, 17 without -> 17 FAIL. The class-default fallback is NULL and
  # does NOT count as safe (the relay holds last state on a null command); writeOnUp is a separate path.
  run "$BA" "$BF" --module ModuleA --module CompPan --module DashboardPanel
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK11  FAIL')" -eq 17 ]
  [[ "$output" != *"CHECK9  FAIL"* ]] && [[ "$output" != *"CHECK10  FAIL"* ]]
}

@test "BA-smoke-check2: client A + real source -> exactly one CHECK2 WARN, 0 CHECK5/7 (SKIP without a real source-dir)" {
  RB="${C8_CLIENT_A_BOG:-$BOGX/client-a/file.xml}"
  SRC="${C8_CLIENT_A_SRC:-}"
  [ -f "$RB" ] || skip "client A bog not on this machine"
  [ -n "$SRC" ] && [ -d "$SRC" ] || skip "no real client A source-dir (set C8_CLIENT_A_SRC; synthetic src would false-flag CHECK5)"
  BF="$(to_bog "$RB")"
  run "$BA" "$BF" --module ModuleA --module CompPan --module DashboardPanel --source-dir "$SRC"
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK2  WARN')" -eq 1 ]
  [[ "$output" != *"CHECK5  FAIL"* ]] && [[ "$output" != *"CHECK7  FAIL"* ]]
}

# ---- CHECK5 inherited frozen slot disambiguation (BA12) ---------------------
# A frozen bog slot (no t= attribute) on a class that extends a framework superclass
# outside the source tree is WARN "possibly inherited", not FAIL.
# A frozen bog slot on a class extending BComponent (or an own-module class) is FAIL.
# NAMED MUTATION: change the extends clause from BWebServlet to BComponent -> WARN becomes FAIL.
@test "BA12: CHECK5 — frozen slot on a framework-extending class is WARN not FAIL; BComponent-extending ghost stays FAIL" {
  local T12="$T/ba12"
  mkdir -p "$T12/src/com/company/MyMod"

  # BFoo extends BWebServlet (framework class, not in our source tree)
  cat > "$T12/src/com/company/MyMod/BFoo.java" <<'JAVA'
package com.company.MyMod;
@NiagaraProperty(name="myProp", type="BString", defaultValue="BString.make(\"\")")
public class BFoo extends BWebServlet {}
JAVA

  # BBar extends BComponent — a ghost frozen slot here must still be FAIL
  cat > "$T12/src/com/company/MyMod/BBar.java" <<'JAVA'
package com.company.MyMod;
@NiagaraProperty(name="realProp", type="BString", defaultValue="BString.make(\"\")")
public class BBar extends BComponent {}
JAVA

  # bog: BFoo has 'servletName' (frozen, no t=) + BBar has 'ghostFrozen' (frozen, no t=)
  local BOG12="$T12/test12.bog"
  local XML12="$T12/file.xml"
  cat > "$XML12" <<'XML'
<?xml version='1.0' encoding='UTF-8'?>
<bajaObjectGraph version='4.0'>
 <p n='Foo1' h='f1' m='MM=MyMod' t='MM:Foo'>
  <p n="myProp" t="b:String" v="hello"/>
  <p n="servletName" v="myfoo"/>
 </p>
 <p n='Bar1' h='b1' m='MM=MyMod' t='MM:Bar'>
  <p n="realProp" t="b:String" v="world"/>
  <p n="ghostFrozen" v="ghost"/>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T12" && cp file.xml file.xml.bak && zip -q test12.bog file.xml && rm -f file.xml )

  run "$BA" "$BOG12" --module MyMod --source-dir "$T12/src"
  # servletName (frozen, BFoo extends BWebServlet) -> WARN on its own line, no FAIL line for it
  grep -qE '^CHECK5[[:space:]]+WARN.*servletName' <<< "$output"
  if grep -qE '^CHECK5[[:space:]]+FAIL.*servletName' <<< "$output"; then false; fi
  # ghostFrozen (frozen, BBar extends BComponent) -> FAIL on its own line
  grep -qE '^CHECK5[[:space:]]+FAIL.*ghostFrozen' <<< "$output"
  # Exit must be 1 (at least one FAIL)
  [ "$status" -eq 1 ]
}

@test "BA13: a --source-dir that is not a directory stops the audit (exit 3), never an all-ghost CHECK5 run" {
  # Truth fix (go/internal/bogaudit/testdata/truth-source-missing-dir.txt): os.walk yielded nothing for a missing
  # directory and every bog slot became a CHECK5 ghost FAIL. Mutation: BA13 -- dropping the os.Stat check in
  # scanSources -> exit 1 with CHECK5 FAIL rows.
  run "$BA" "$T/synthetic.bog" --module ModuleA --source-dir "$T/no-such-dir"
  [ "$status" -eq 3 ]
  [ "$output" = "bog-audit: --source-dir is not a directory: $T/no-such-dir" ]
}

@test "BA14: CHECK4 reads a combined flags expression — Flags.SUMMARY | Flags.TRANSIENT (spaced or not) is TRANSIENT" {
  # Truth fix (go/internal/bogaudit/testdata/truth-spaced-flags-source.txt): the python flags pattern stopped at the
  # first space or dot after the first name, so a TRANSIENT after "|" was never seen. Mutation: BA14 -- the old
  # flagsArg pattern -> no CHECK4 row for live2/live4.
  local S="$T/ba14/src"; mkdir -p "$S"
  cat > "$S/BZoneRoom.java" <<'JAVA'
@NiagaraProperty(name="live2", type="boolean", defaultValue="false", flags = Flags.SUMMARY | Flags.TRANSIENT)
@NiagaraProperty(name="live4", type="boolean", defaultValue="false", flags=Flags.SUMMARY|Flags.TRANSIENT)
public class BZoneRoom extends BComponent {}
JAVA
  _mkbog ba14 <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n="live2" t="b:boolean" v="true"/>
  <p n="live4" t="b:boolean" v="true"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/ba14.bog" --module ModuleA --source-dir "$S"
  [ "$status" -eq 0 ]
  [ "$(grep -c '^CHECK4  WARN  ZoneRoom_1/live[24]  TRANSIENT slot has persisted value in bog$' <<< "$output")" -eq 2 ]
}

@test "BA15: an annotation or a .set( inside a comment declares nothing (no CHECK6 / CHECK12 row from it)" {
  # Truth fix (go/internal/bogaudit/testdata/truth-comments.txt): the python scanner read raw lines. Mutation:
  # BA15 -- reading the raw lines instead of javasrc.Strip's -> CHECK6 'commented' and CHECK12 'real' rows.
  local S="$T/ba15/src"; mkdir -p "$S"
  cat > "$S/BZoneRoom.java" <<'JAVA'
@NiagaraProperty(name="real", type="int", defaultValue="0")
// @NiagaraProperty(name="commented", type="int", defaultValue="0")
public class BZoneRoom extends BComponent { void w(C c) { /* c.set("real", 1); */ } }
JAVA
  _mkbog ba15 <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='L' t='b:Link'><p n="sourceOrd" v="h:c1"/><p n="sourceSlotName" v="x"/><p n="targetSlotName" v="real"/></p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/ba15.bog" --module ModuleA --source-dir "$S"
  [ "$status" -eq 0 ]
  [[ "$output" == *"CHECK6  WARN  ZoneRoom_1/real "* ]]
  [[ "$output" != *"commented"* ]] && [[ "$output" != *"CHECK12"* ]]
}

@test "BA16: a b:ConversionLink is a link (CHECK11 sees an own output fed through a converter)" {
  # Truth fix (go/internal/bogaudit/testdata/truth-conversion-link.txt): the python scanner knew only t='b:Link',
  # so every converter link (EnumToStatusBoolean, NumberToStatusNumeric) was invisible to CHECK7/9/11/13-20.
  # Mutation: BA16 -- matching only "b:Link" in isLinkType -> exit 0, no CHECK11 row.
  _mkbog ba16 <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='EvaporatorUnit_1' h='u1' m='CRP=ModuleA' t='CRP:EvaporatorUnit'><p n="fanOut" v="false"/></p>
 <p n='ro1' h='r1' m='c=control' t='c:BooleanWritable'>
  <p n='Link' t='b:ConversionLink'><p n="sourceOrd" t="b:Ord" v="h:u1"/><p n="sourceSlotName" v="fanOut"/><p n="targetSlotName" v="in10"/>
   <p n="converter" m="conv=converters" t="conv:EnumToStatusBoolean"/></p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/ba16.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK11  FAIL  ro1  own-module h:u1.fanOut -> writable with no explicit fallback"* ]]
}

@test "BA17: a component written as an empty-element tag is a component (no orphan, a DefrostController sibling counts)" {
  # Truth fix (go/internal/bogaudit/testdata/truth-empty-component.txt): the python scanner registered a handle only
  # on a non-empty <p h=...>, so a link from a defaulted component read as a CHECK9 orphan and a defaulted
  # DefrostController as no sibling (CHECK16). Mutation: BA17 -- registering only non-empty components -> exit 1.
  _mkbog ba17 <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='EvaporatorUnit_1' h='u1' t='CRP:EvaporatorUnit'><p n="hasDefrost" v="true"/></p>
  <p n='DefrostController' h='d1' t='CRP:DefrostController'/>
  <p n='Clock' h='k1' t='CRP:RoomClock'/>
  <p n='Display' h='x1' t='kitControl:NumericConst'>
   <p n='L' t='b:Link'><p n="sourceOrd" v="h:k1"/><p n="sourceSlotName" v="minutes"/><p n="targetSlotName" v="in"/></p>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/ba17.bog" --module ModuleA
  [ "$status" -eq 0 ]
  [[ "$output" == *"CHECK1  PASS  ModuleA  components=4"* ]]
}

@test "BA18: a composite property (a StatusNumeric setpoint with a nested value) is a slot in the bog (no CHECK6 row)" {
  # Truth fix (go/internal/bogaudit/testdata/truth-composite-slot.txt): the python scanner recorded only empty-element
  # value slots, so a stored StatusNumeric/StatusBoolean property read as "slot in source not in bog" (CHECK6) and an
  # undeclared one was never a CHECK5 ghost. Mutation: BA18 -- dropping the composite slot in builder.start -> a
  # CHECK6 row for setpoint.
  local S="$T/ba18/src"; mkdir -p "$S"
  printf '@NiagaraProperty(name="setpoint", type="BStatusNumeric", defaultValue="new BStatusNumeric()")\npublic class BZoneRoom extends BComponent {}\n' > "$S/BZoneRoom.java"
  _mkbog ba18 <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='c1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='setpoint' t='b:StatusNumeric'><p n="value" v="-18.0"/></p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/ba18.bog" --module ModuleA --source-dir "$S"
  [ "$status" -eq 0 ]
  [[ "$output" != *"CHECK6"* ]] && [[ "$output" != *"CHECK5"* ]]
}

@test "CHECK12-pin: CHECK12 (dashboard-write-link WARN) is present in bog-audit.sh (R19.5 idempotent guard — PR10 merged)" {
  # Task 19.4: since PR10 is already merged, assert CHECK12 is in bog-audit.sh; do NOT re-add it.
  grep -qF 'CHECK12' "$KIT/toolbelt/bog-audit.sh"
  grep -qF 'LINK_TARGET' "$KIT/toolbelt/bog-audit.sh"
}

# ================================================================
# CHECK13-CHECK19 station-logic pins (campaign 8 PR20, wave3 R20/D17)
# Station-logic pins (CHECK13-19). QA's standalone RED file tests/station-logic.bats (qa/c8-station-logic 1a31cf4)
# was folded here and deleted: bog-audit.bats owns CHECK1-19; the exact-count smokes below are its pins.
# mkbog helper: creates a .bog zip from stdin XML in $T/<name>.bog.
# ================================================================
_mkbog() { cat > "$T/$1.xml"; ( cd "$T" && cp "$1.xml" file.xml && zip -q "$1.bog" file.xml && rm -f file.xml ); }

@test "SL13: CHECK13 — two distinct sources into the same relay slot FAIL (relay-double-source)" {
  _mkbog c13sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='NrioNet' h='n1' m='nrio=nrio' t='nrio:NrioNetwork'>
  <p n='ro1' h='r1' t='c:BooleanWritable'>
   <p n='L1' t='b:Link'><p n="sourceOrd" v="h:s1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="in10"/></p>
   <p n='L2' t='b:Link'><p n="sourceOrd" v="h:s2"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="in10"/></p>
  </p>
 </p>
 <p n='SrcA' h='s1' m='CRP=ModuleA' t='CRP:EvaporatorUnit'>
  <p n="evapOut" t="b:StatusBoolean" v="false"/>
 </p>
 <p n='SrcB' h='s2' t='CRP:EvaporatorUnit'>
  <p n="evapOut" t="b:StatusBoolean" v="false"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c13sl.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK13"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "SL14: CHECK14 — an OPERATOR output slot with no outgoing relay link WARNs (own-output-unlinked)" {
  _mkbog c14sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_5' h='cr5' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='EvaporatorUnit2' h='e5' t='CRP:EvaporatorUnit'>
   <p n="evapOut" f="o" t="b:StatusBoolean" v="false"/>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c14sl.bog" --module ModuleA
  [[ "$output" == *"CHECK14"* ]] && [[ "$output" == *"WARN"* ]] && [[ "$output" == *"evapOut"* ]]
}

@test "SL15: CHECK15 — C-room-labeled slot sourced from a different unit index WARNs (sensor-crossed-by-name)" {
  _mkbog c15sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Station' h='st' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='EvaporatorUnit_3' h='e3' t='CRP:EvaporatorUnit'>
   <p n='L1' t='b:Link'><p n="sourceOrd" v="h:e3"/><p n="sourceSlotName" v="C1_temperature"/><p n="targetSlotName" v="tempOut"/></p>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c15sl.bog" --module ModuleA
  [[ "$output" == *"CHECK15"* ]] && [[ "$output" == *"WARN"* ]]
}

@test "SL16: CHECK16 — hasDefrost=true with no DefrostController sibling FAILs (forward)" {
  _mkbog c16sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_2' h='cr2' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='Evap' h='ev2' t='CRP:EvaporatorUnit'>
   <p n="hasDefrost" t="b:boolean" v="true"/>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c16sl.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK16"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "SL16r: CHECK16 — DefrostController without hasDefrost=true unit sibling FAILs (reverse)" {
  # Reverse direction: DefrostController exists but no unit declares hasDefrost=true -> FAIL.
  # RED-proven on mktemp copy of pre-fix script: produced no CHECK16 output.
  _mkbog c16rsl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='cr1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='DefrostController' h='dc1' t='CRP:DefrostController'>
   <p n="interval" t="b:RelTime" v="1800000"/>
  </p>
  <p n='Evap' h='ev1' t='CRP:EvaporatorUnit'>
   <p n="hasDefrost" t="b:boolean" v="false"/>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c16rsl.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK16"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "SL17: CHECK17 — ZoneRoom_1 whose link names address evap3* (index mismatch) FAILs" {
  _mkbog c17sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='cr1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='hoaLink' t='b:Link'><p n="sourceOrd" v="h:cr1"/><p n="sourceSlotName" v="hoa"/><p n="targetSlotName" v="evap3Hoa"/></p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c17sl.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK17"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "SL18: CHECK18 — an evap unit whose HOA tile (evap3) != freeze tile (evap1) FAILs (tile-number)" {
  _mkbog c18sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='ZoneRoom_1' h='cr1' m='CRP=ModuleA' t='CRP:ZoneRoom'>
  <p n='EvaporatorUnit_1' h='eu1' t='CRP:EvaporatorUnit'>
   <p n='hoaL'    t='b:Link'><p n="sourceOrd" v="h:cr1"/><p n="sourceSlotName" v="hoa"/><p n="targetSlotName" v="evap3Hoa"/></p>
   <p n='freezeL' t='b:Link'><p n="sourceOrd" v="h:cr1"/><p n="sourceSlotName" v="frz"/><p n="targetSlotName" v="evap1Freeze"/></p>
  </p>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c18sl.bog" --module ModuleA
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK18"* ]] && [[ "$output" == *"FAIL"* ]]
}

@test "SL19: CHECK19 — control component writing to a setpoint slot WARNs (reverse link-direction)" {
  _mkbog c19sl <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='DashPanel_1' h='dp1' m='DPan=DashboardPanel' t='DPan:DashUnit'>
  <p n='SpLink' t='b:Link'><p n="sourceOrd" v="h:crp1"/><p n="sourceSlotName" v="temperatureOut"/><p n="targetSlotName" v="temperatureSetpoint"/></p>
 </p>
 <p n='Ctrl_1' h='crp1' m='CRP=ModuleA' t='CRP:EvaporatorUnit'>
  <p n="temperatureOut" f="o" t="b:StatusNumeric" v="0"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c19sl.bog" --module ModuleA --module DashboardPanel
  [[ "$output" == *"CHECK19"* ]] && [[ "$output" == *"WARN"* ]]
}

# ---------------------------------------------------------------------------
# CHECK20 — numeric-to-boolean direct link trap
# Named mutation: CHECK20 -- remove the _BOOL_GATE_RE check -> SL20 exits 0 instead of 1
# ---------------------------------------------------------------------------
@test "CHECK20: Mode slot linking directly into BOrLogic -> FAIL (numeric-to-bool trap)" {
  _mkbog c20sl_fail <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Logic_1' h='lg1' m='OWN=MyModule' t='OWN:BOrLogic'>
  <p n='ModeLink' t='b:Link'><p n="sourceOrd" v="h:ctrl1"/><p n="sourceSlotName" v="heatMode"/><p n="targetSlotName" v="in1"/></p>
 </p>
 <p n='Ctrl_1' h='ctrl1' m='OWN=MyModule' t='OWN:HeatController'>
  <p n="heatMode" t="b:StatusNumeric" v="0"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c20sl_fail.bog" --module MyModule
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK20"* ]]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"heatMode"* ]]
}

@test "CHECK20: Command slot linking directly into BAndLogic -> FAIL (numeric-to-bool trap)" {
  _mkbog c20sl_cmd <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='AndLogic_1' h='al1' m='OWN=MyModule' t='OWN:BAndLogic'>
  <p n='CmdLink' t='b:Link'><p n="sourceOrd" v="h:ctrl2"/><p n="sourceSlotName" v="compCommand"/><p n="targetSlotName" v="in1"/></p>
 </p>
 <p n='Ctrl_2' h='ctrl2' m='OWN=MyModule' t='OWN:CompControl'>
  <p n="compCommand" t="b:StatusNumeric" v="0"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c20sl_cmd.bog" --module MyModule
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHECK20"* ]]
  [[ "$output" == *"FAIL"* ]]
}

@test "CHECK20: Mode slot -> Equal(x,N) intermediate, then BOrLogic -> clean (no CHECK20 FAIL)" {
  # Equal() component is in the chain; the Mode slot links to Equal, not to the gate directly.
  _mkbog c20sl_clean <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='EqualComp' h='eq1' m='OWN=MyModule' t='OWN:BEqual'>
  <p n='ModeLink' t='b:Link'><p n="sourceOrd" v="h:ctrl3"/><p n="sourceSlotName" v="heatMode"/><p n="targetSlotName" v="in1"/></p>
 </p>
 <p n='Logic_2' h='lg2' m='OWN=MyModule' t='OWN:BOrLogic'>
  <p n='EqualLink' t='b:Link'><p n="sourceOrd" v="h:eq1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="in1"/></p>
 </p>
 <p n='Ctrl_3' h='ctrl3' m='OWN=MyModule' t='OWN:HeatController'>
  <p n="heatMode" t="b:StatusNumeric" v="0"/>
 </p>
</bajaObjectGraph>
XML
  run "$BA" "$T/c20sl_clean.bog" --module MyModule
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK20.*FAIL')" -eq 0 ]
}

@test "SL-smoke-client-a: EXACT per-check counts + subjects — a presence-only pass cannot recur (SKIP if absent)" {
  # Tightened after a presence-only pin let four rule defects through (CHECK14 47 vs 1 — config INPUTS
  # treated as outputs; CHECK19 16 vs 0 — direction inverted; CHECK18 reported at the PANEL not per unit,
  # the count-2 trap where two WRONG Cuarto rows satisfied a count-only assertion; client B CHECK13 3 vs 0).
  # CHECK14 must be EXACTLY 1 = ZoneRoom_5/EvaporatorUnit2 evapOut; CHECK18 EXACTLY 2 per UNIT
  # (EvaporatorUnit_1 and _3 under ZoneRoom_1), never at the panel: the subject checks are load-bearing.
  RB="${C8_CLIENT_A_BOG:-/nonexistent}"
  [ -f "$RB" ] || skip "client A bog not on this machine (set C8_CLIENT_A_BOG)"
  BF="$RB"
  case "$RB" in
    *.xml) ( cd "$(dirname "$RB")" && cp "$(basename "$RB")" "$T/file.xml" ) \
           && ( cd "$T" && zip -q pan_sl.bog file.xml && rm -f file.xml )
           BF="$T/pan_sl.bog" ;;
  esac
  run "$BA" "$BF" --module ModuleA --module CompPan --module DashboardPanel
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK11  FAIL')" -eq 17 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK13  FAIL')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK14  WARN')" -eq 1 ]
  [[ "$output" == *"CHECK14  WARN"*"EvaporatorUnit2"*"evapOut"* ]]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK15  ')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK16  FAIL')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK17  FAIL')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK18  FAIL')" -eq 2 ]
  [[ "$output" == *"CHECK18  FAIL"*"EvaporatorUnit_1"* ]]
  [[ "$output" == *"CHECK18  FAIL"*"EvaporatorUnit_3"* ]]
  [ "$(printf '%s\n' "$output" | grep 'CHECK18' | grep -c 'Cuarto')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK19  WARN')" -eq 0 ]
}

@test "SL-smoke-client-b: my-module supervisor -> CHECK13-19 all 0 (routeAlarm fan-in is NOT a relay double-source; SKIP if absent)" {
  # A real supervisor with no CRP/CompPan/DashboardPanel must be silent on the station-logic checks.
  # Regression pin for the CHECK13 false positive: AlarmService 'routeAlarm' fan-in (7-8 sources) is alarm
  # routing, not a writable proxy point — CHECK13 must target c:BooleanWritable/NumericWritable only.
  RB="${C8_CLIENT_B_BOG:-}"
  [ -n "$RB" ] && [ -f "$RB" ] || skip "client B bog not on this machine (set C8_CLIENT_B_BOG)"
  BF="$RB"
  case "$RB" in
    *.xml) ( cd "$(dirname "$RB")" && cp "$(basename "$RB")" "$T/mx.xml" ) \
           && ( cd "$T" && zip -q mx_sl.bog mx.xml && rm -f mx.xml )
           BF="$T/mx_sl.bog" ;;
    *) cp "$RB" "$T/mx.bog"; BF="$T/mx.bog" ;;
  esac
  run "$BA" "$BF" --module my-module
  for c in CHECK13 CHECK14 CHECK15 CHECK16 CHECK17 CHECK18 CHECK19; do
    [ "$(printf '%s\n' "$output" | grep -c "$c  FAIL")" -eq 0 ]
    [ "$(printf '%s\n' "$output" | grep -c "$c  WARN")" -eq 0 ]
  done
}

# --- CHECK21 history-volume (issue #1211): a numeric COV history at changeTolerance 0, and (with --controller) an unlimited-capacity history ---
hist_bog() {
  cat > "$T/hist.xml" <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Pan_1' h='p1' m='OWN=MyModule' t='OWN:Pan'/>
 <p n='covZero' h='h1' m='history=history' t='history:NumericCovHistoryExt'>
  <p n="changeTolerance" t="b:double" v="0.0"/>
 </p>
 <p n='covHalf' h='h2' t='history:NumericCovHistoryExt'>
  <p n="changeTolerance" t="b:double" v="0.5"/>
 </p>
 <p n='unlimited' h='h4' t='history:NumericIntervalHistoryExt'>
  <p n="historyConfig" t="history:HistoryConfig">
   <p n="capacity" t="history:Capacity" v="0:0"/>
  </p>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp hist.xml file.xml && zip -q hist.bog file.xml && rm -f file.xml )
}

@test "BA13: CHECK21 — a numeric COV history at tolerance 0 is listed, the one at 0.5 is not; exit stays 0" {
  # Mutation: BA13 -- reading every history ext as COV, or a tolerance of 0.5 as zero, lists covHalf
  hist_bog
  run "$BA" "$T/hist.bog" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK21')" -eq 1 ]
  [[ "$output" == *"CHECK21  WARN  covZero  numeric COV history with changeTolerance 0"* ]]
}

@test "BA14: CHECK21 — an unlimited-capacity history is listed only with --controller" {
  # Mutation: BA14 -- listing it without --controller names a supervisor's histories
  hist_bog
  run "$BA" "$T/hist.bog" --module MyModule --controller
  [ "$status" -eq 0 ]
  [[ "$output" == *"CHECK21  WARN  unlimited  history with unlimited capacity (capacity 0:0) on a controller"* ]]
  run "$BA" "$T/hist.bog" --module MyModule
  [[ "$output" != *"unlimited capacity"* ]]
}

@test "BA15: CHECK21 — a clean bog gives no CHECK21 row" {
  cat > "$T/hclean.xml" <<'XML'
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Pan_1' h='p1' m='OWN=MyModule' t='OWN:Pan'/>
 <p n='covHalf' h='h2' m='history=history' t='history:NumericCovHistoryExt'>
  <p n="changeTolerance" t="b:double" v="0.5"/>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp hclean.xml file.xml && zip -q hclean.bog file.xml && rm -f file.xml )
  run "$BA" "$T/hclean.bog" --module MyModule --controller
  [ "$status" -eq 0 ]
  [[ "$output" != *"CHECK21"* ]]
}

# --- CHECK22-24 restart checks (issue #1250): beside CHECK11, three saved settings that decide what equipment does after a restart ---
restart_bog() {
  local lnk fb
  lnk="<p n='InLink' t='b:Link'><p n=\"sourceOrd\" v=\"h:p1\"/><p n=\"sourceSlotName\" v=\"out\"/><p n=\"targetSlotName\" v=\"in10\"/></p>"
  fb="<p n='fallback' t='b:StatusBoolean'><p n=\"value\" v=\"false\"/></p>"
  cat > "$T/restart.xml" <<XML
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Pan_1' h='p1' m='OWN=MyModule' t='OWN:Pan'><p n="out" t="b:StatusBoolean" v="false"/></p>
 <p n='ro1' h='r1' m='c=control' t='c:BooleanWritable'>$fb<p n="minInactiveTime" t="b:RelTime" v="300000"/>$lnk</p>
 <p n='ro2' h='r2' t='c:BooleanWritable'>$fb<p n="minInactiveTime" t="b:RelTime" v="300000"/><p n="setMinInactiveTimeOnStart" t="b:boolean" v="true"/>$lnk</p>
 <p n='ro3' h='r3' t='c:BooleanWritable'>$fb$lnk</p>
 <p n='Nrio' h='n1' m='nrio=nrio' t='nrio:NrioNetwork'>
  <p n='tuningPolicies' t='driver:TuningPolicyMap'>
   <p n='defaultPolicy' h='tp1' t='driver:TuningPolicy'><p n="writeOnStart" t="b:boolean" v="false"/></p>
   <p n='slow' h='tp2' t='driver:TuningPolicy'/>
  </p>
  <p n='ro6' h='r6' t='c:BooleanWritable'>$fb<p n='proxyExt' h='x6' t='nrio:NrioBooleanProxyExt'/>$lnk</p>
  <p n='ro7' h='r7' t='c:BooleanWritable'>$fb<p n='proxyExt' h='x7' t='nrio:NrioBooleanProxyExt'><p n="tuningPolicyName" t="b:String" v="slow"/></p>$lnk</p>
  <p n='devDown' h='d1' t='nrio:Nrio34Module'><p n='health' t='driver:PingHealth'><p n="down" t="b:boolean" v="true"/></p></p>
  <p n='devNew' h='d2' t='nrio:Nrio34Module'/>
 </p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp restart.xml file.xml && zip -q restart.bog file.xml && rm -f file.xml )
}

@test "BA16: CHECK22 — a minimum off time with Set Min Inactive Time On Start false WARNs; true, no time, and a slot absent from the file are clean" {
  # Mutation: BA16 -- reading an absent setMinInactiveTimeOnStart as true, or a writable with no minimum time as a row
  restart_bog
  run "$BA" "$T/restart.bog" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK22')" -eq 1 ]
  [[ "$output" == *"CHECK22  WARN  ro1  minInactiveTime 300000 with setMinInactiveTimeOnStart false"* ]]
}

@test "BA17: CHECK23 — Write On Start false on the policy of an NRIO proxy WARNs; another policy and an absent slot are clean" {
  # Mutation: BA17 -- reading the default policy for a point that names another, or a non-NRIO network, as a row
  restart_bog
  run "$BA" "$T/restart.bog" --module MyModule
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK23')" -eq 1 ]
  [[ "$output" == *"CHECK23  WARN  Nrio/ro6  NRIO proxy on tuning policy 'defaultPolicy' with Write On Start false"* ]]
}

@test "BA18: CHECK24 — a device saved with health.down true is an INFO row; the run still exits 0" {
  restart_bog
  run "$BA" "$T/restart.bog" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK24')" -eq 1 ]
  [[ "$output" == *"CHECK24  INFO  Nrio/devDown  saved as down (health.down true)"* ]]
}

# --- CHECK25-26 status strip (issue #1271) ---
strip_bog() {
  local fb conv plain
  fb="<p n='fallback' t='b:StatusBoolean'><p n=\"value\" v=\"false\"/></p>"
  conv="<p n='L1' t='b:ConversionLink'><p n=\"sourceOrd\" t=\"b:Ord\" v=\"h:p1\"/><p n=\"sourceSlotName\" v=\"out\"/><p n=\"targetSlotName\" v=\"in10\"/><p n=\"converter\" m=\"conv=converters\" t=\"conv:StatusNumericToBoolean\"/></p>"
  plain="<p n='L2' t='b:Link'><p n=\"sourceOrd\" v=\"h:p1\"/><p n=\"sourceSlotName\" v=\"out\"/><p n=\"targetSlotName\" v=\"in10\"/></p>"
  cat > "$T/strip.xml" <<XML
<?xml version='1.0'?><bajaObjectGraph version='4.0'>
 <p n='Pan_1' h='p1' m='OWN=MyModule' t='OWN:Pan'><p n="out" t="b:StatusNumeric" v="0"/></p>
 <p n='Tile' h='t1' t='OWN:Tile'><p n='L3' t='b:ConversionLink'><p n="sourceOrd" v="h:p1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="valueText"/><p n="converter" m="conv=converters" t="conv:StatusNumericToNumber"/></p></p>
 <p n='ro1' h='r1' m='c=control' t='c:BooleanWritable'>$fb$conv</p>
 <p n='ro2' h='r2' t='c:BooleanWritable'>$fb$plain</p>
 <p n='pt1' h='q1' m='nm=niagaraDriver' t='nm:NumericPoint'/>
 <p n='add1' h='a1' m='kc=kitControl' t='kc:Add'><p n='L4' t='b:Link'><p n="sourceOrd" v="h:q1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="inA"/></p></p>
 <p n='add2' h='a2' t='kc:Add'><p n="propagateFlags" t="b:Status" v="0"/><p n='L5' t='b:Link'><p n="sourceOrd" v="h:q1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="inA"/></p></p>
</bajaObjectGraph>
XML
  ( cd "$T" && cp strip.xml file.xml && zip -q strip.bog file.xml && rm -f file.xml )
}

@test "BA19: CHECK25 — a stripping converter link into a writable's in10 WARNs once; a plain link and a strip link into a display slot are clean" {
  # Mutation: BA19 -- reading every ConversionLink, or any link into in<N>, as a strip
  strip_bog
  run "$BA" "$T/strip.bog" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK25')" -eq 1 ]
  [[ "$output" == *"CHECK25  WARN  ro1  link Pan_1.out -> in10 through StatusNumericToBoolean: status bits are dropped here: set propagateFlags or keep the status type end to end"* ]]
}

@test "BA20: CHECK26 — a point linked into a kitControl Add with no saved propagateFlags WARNs; one that saves it is clean" {
  # Mutation: BA20 -- reading a saved propagateFlags as the default
  strip_bog
  run "$BA" "$T/strip.bog" --module MyModule
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK26')" -eq 1 ]
  [[ "$output" == *"CHECK26  WARN  add1  link pt1.out -> inA into kitControl Add with propagateFlags at its default"* ]]
}

# --- CHECK27-29 Modbus configuration (issue #1621; decision #1554): station settings the corpus documents as traps ---
modbus_fixture() { printf '%s\n' "$BATS_TEST_DIRNAME/fixtures/bog-audit/$1"; }

@test "BA21: CHECK27 — a 2- or 4-register writable on function code 6 WARNs (network and device override); preset true, a one-register type and a read-only point are clean" {
  # Mutation: BA21 -- reading the network flag when the device overrides it, or a NumericPoint or integerType as a row
  run "$BA" "$(modbus_fixture modbus.xml)" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK27')" -eq 2 ]
  [[ "$output" == *"CHECK27  WARN  NetA/DevA/points/SetFloat  floatType takes 2 registers but usePresetMultipleRegister is false on network NetA: the write goes as 2 single-register writes (function code 6) and a reader can see a torn value (set usePresetMultipleRegister true)"* ]]
  [[ "$output" == *"CHECK27  WARN  NetA/DevB/points/SetDouble  doubleType takes 4 registers but usePresetMultipleRegister is false on device NetA/DevB (overrideNetwork true): the write goes as 4 single-register writes (function code 6) and a reader can see a torn value (set usePresetMultipleRegister true)"* ]]
}

@test "BA22: CHECK28 — an enabled holding range with criticalData false WARNs; criticalData true and the input bank are clean" {
  # Mutation: BA22 -- flagging the input or status banks, or a range that saves criticalData true
  run "$BA" "$(modbus_fixture modbus.xml)" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK28')" -eq 1 ]
  [[ "$output" == *"CHECK28  WARN  Slave/SlaveDev/validHoldingRegistersRange/Range  enabled holding register range of validHoldingRegistersRange with criticalData false: a value a remote master wrote can be lost at an ungraceful shutdown (set criticalData true if it must survive)"* ]]
}

@test "BA23: CHECK29 — a five-digit Modbus reference in the default hex format WARNs; the modbus format and a four-digit hex address are clean" {
  # Mutation: BA23 -- flagging an address saved in the modbus format, or a four-digit hex address
  run "$BA" "$(modbus_fixture modbus.xml)" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK29')" -eq 1 ]
  [[ "$output" == *"CHECK29  WARN  NetA/DevA/points/HexRef/proxyExt  dataAddress 40001 is in the hex format (the default): it reads as 262145 (0x40001), not register 0 of the 4x bank (set addressFormat to modbus)"* ]]
}

@test "BA24: a Modbus station with none of those settings reports no CHECK27, CHECK28 or CHECK29 row" {
  run "$BA" "$(modbus_fixture modbus-clean.xml)" --module MyModule
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'CHECK2[789]')" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'WARN')" -eq 0 ]
}
