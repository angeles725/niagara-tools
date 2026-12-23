#!/usr/bin/env bats
bats_require_minimum_version 1.5.0
# RED-FIRST bats for sweep-fold-audit.sh (Campaign 6 T5a.1/T5a.2).
#
# Frozen contract: sweep-fold-audit.sh [--strict] <INDEX.md> <kit-root>
#   exit 0   clean or WARN-only
#   exit 1   uncited rows found AND --strict
#   exit 3   usage/env error
#
# Corpus: every *.md under kit-root excluding */retros/* and INDEX.md.
# A folded row is cited when a token T from the corpus satisfies:
#   ${#T} >= 6 AND case "-$stem-" in *"-$T-"*)
# where stem = filename minus leading YYYY-MM-DD- minus .md.
#
# Named mutations (run post-green, revert each — a listed test changes outcome):
#   F3: drop */retros/* exclusion -> self-ref-only corpus-found -> WARN disappears -> F3 fails
#   F4: exact-stem match instead of hyphen-segment -> 5rooms != dashboardpan-5rooms -> WARN added -> F4 fails
#   F6: plain substring instead of segment-aligned -> ender-doors substring of detail-render-doors -> WARN disappears -> F6 fails
#
# Fixture layout (tests/fixtures/fold-audit/):
#   INDEX.md          — 5 folded + 1 pending row
#   core.md           — corpus: cites rt-hardening, 5rooms, ender-doors
#   retros/self-cite.md — self-citation of self-ref-only (excluded from corpus)

load helpers/prebuild

setup_file() {
  # the launcher is built once here with the real HOME; a test below runs it under another HOME
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" sweep-fold-audit
}

setup() {
  # no research retros of the real home may reach a test: HOME is a fresh empty directory, the launcher binary is built
  HOME="$BATS_TEST_TMPDIR"
  export HOME
  FIXDIR="$(cd "$BATS_TEST_DIRNAME" && pwd)/fixtures/fold-audit"
  SCRIPT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt/sweep-fold-audit.sh"
  INDEX="$FIXDIR/INDEX.md"
  KITROOT="$FIXDIR"
}

@test "F1: folded uncited retro emits WARN and exits 0" {
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: WARN"* ]]
  [[ "$output" == *"2026-01-01-orphan-report.md"* ]]
}

@test "F2: --strict exits 1 when uncited retros exist" {
  run "$SCRIPT" --strict "$INDEX" "$KITROOT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"fold-audit: WARN"* ]]
}

@test "F3: citation only in retros/ still produces WARN (corpus excludes retros/)" {
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"2026-01-03-self-ref-only.md"* ]]
}

@test "F4: abbreviated token 5rooms credits stem dashboardpan-5rooms (no spurious WARN)" {
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" != *"2026-01-04-dashboardpan-5rooms"* ]]
}

@test "F5: pending rows are ignored (no WARN for pending-orphan)" {
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"5 folded, 2 cited, 3 uncited"* ]]
  [[ "$output" != *"2026-01-05-pending-orphan"* ]]
}

@test "F6: token ender-doors does NOT credit stem detail-render-doors (segment-aligned, not substring)" {
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"2026-01-06-detail-render-doors.md"* ]]
}

# --deltas-since <YYYY-MM-DD>: Δ-granular reconcile check (the RECONCILED check of the
# 2026-10-02 fold campaign, committed). Every folded row dated on/after the cutoff must have
# each of its Δ1..Δn cited as `[ev: retro <stem> Δk]` — or explicitly deferred as
# `[deferred: retro <stem> Δk]` — in the corpus (exact stem, exact Δ number).
_delta_fixture() {
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  {
    printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n'
    printf '| 2026-09-01-old-style.md | kit | 2026-09-01 | folded | 2 |\n'
    printf '| 2026-10-01-full.md | kit | 2026-10-01 | folded | 2 |\n'
    printf '| 2026-10-01-gap.md | kit | 2026-10-01 | folded | 3 |\n'
    printf '| 2026-10-01-deferred.md | kit | 2026-10-01 | folded | 2 |\n'
    printf '| 2026-10-02-campaign-close.md | kit | 2026-10-02 | folded | 1 |\n'
    printf '| 2026-10-02-one.md | kit | 2026-10-02 | folded | 1 |\n'
    printf '| 2026-10-02-later.md | kit | 2026-10-02 | pending | 4 |\n'
  } > "$D/retros/INDEX.md"
  {
    printf 'Doc [ev: retro old-style] cites by stem only (before the cutoff).\n'
    printf 'Rules [ev: retro full Δ1] and [ev: retro full Δ2].\n'
    printf 'Rule [ev: retro gap Δ1] and [ev: retro gap Δ3].\n'
    printf 'Rule [ev: retro deferred Δ1]; out of repo [deferred: retro deferred Δ2].\n'
    printf 'Rule [ev: retro retro-campaign-close Δ1] names another stem.\n'
    printf 'Rule [ev: retro one Δ10] is not Δ1.\n'
  } > "$D/core.md"
}

@test "F7: --deltas-since flags each uncited Δ of a folded row on/after the cutoff; --strict exits 1" {
  _delta_fixture
  run "$SCRIPT" --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: WARN 2026-10-01-gap.md Δ2 not cited"* ]]
  [ "$(printf '%s\n' "$output" | grep -c 'Δ[0-9]* not cited')" -eq 3 ]
  run "$SCRIPT" --strict --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
}

@test "F8: a [deferred: retro <stem> Δk] marker accounts for Δk; rows before the cutoff and pending rows are not Δ-checked" {
  _delta_fixture
  run "$SCRIPT" --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [[ "$output" != *"2026-10-01-deferred.md Δ"* ]]
  [[ "$output" != *"2026-10-01-full.md Δ"* ]]
  [[ "$output" != *"2026-09-01-old-style.md Δ"* ]]
  [[ "$output" != *"2026-10-02-later.md Δ"* ]]
  [[ "$output" == *"deltas: 9 checked, 3 not cited"* ]]
}

@test "F9: the Δ citation needs the exact stem and the exact Δ number (no segment or prefix credit)" {
  # Mutation: F9 -- matching "<stem> Δk" as a substring credits retro-campaign-close Δ1 to
  # campaign-close and Δ10 to Δ1, so both WARN rows disappear.
  _delta_fixture
  run "$SCRIPT" --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [[ "$output" == *"fold-audit: WARN 2026-10-02-campaign-close.md Δ1 not cited"* ]]
  [[ "$output" == *"fold-audit: WARN 2026-10-02-one.md Δ1 not cited"* ]]
}

@test "F10: --deltas-since rejects a malformed date (usage, exit 2); a missing INDEX is exit 3" {
  _delta_fixture
  run "$SCRIPT" --deltas-since 2026-9-1 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 2 ]
  run "$SCRIPT" "$D/no-such-INDEX.md" "$D"
  [ "$status" -eq 3 ]
}

@test "F16: a citation that lives only in a stale local BUILD-STATE.md (beside its source) is NOT credited" {
  # BUILD-STATE.md is generated from BUILD-STATE.src.md + ledger.d/ and not committed (R10-D1): a local copy
  # can be stale, so a citation it still carries after its fragment lost it would pass here and fail in CI
  # on a clean clone. Mutation: F16 -- scanning the generated BUILD-STATE.md credits the retro.
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros" "$D/ledger.d"
  printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n| 2026-10-22-stale-only.md | kit | 2026-10-22 | folded | 0 |\n' > "$D/retros/INDEX.md"
  printf '# source, no citation\n' > "$D/BUILD-STATE.src.md"
  printf 'old log line [ev: retro stale-only]\n' > "$D/BUILD-STATE.md"
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
  [[ "$output" == *"1 folded, 0 cited, 1 uncited"* ]]
}

@test "F11: a citation that lives only in a ledger.d/ fragment credits the retro (stem and Δ)" {
  # BUILD-STATE.md's kit block is generated from build-n4-module-kit/ledger.d/*.md, so a fragment is
  # corpus like any other kit *.md. Mutation: F11 -- excluding */ledger.d/* from the corpus WARNs here.
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros" "$D/ledger.d"
  printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n| 2026-10-22-ledger-only.md | kit | 2026-10-22 | folded | 1 |\n' > "$D/retros/INDEX.md"
  printf '<!-- ledger: kit -->\n<!-- date: 2026-10-22 -->\nlog: 2026-10-22 · folded [ev: retro ledger-only Δ1]\n' > "$D/ledger.d/2026-10-22-x.md"
  run "$SCRIPT" --strict --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 folded, 1 cited, 0 uncited"* ]]
  [[ "$output" == *"deltas: 1 checked, 0 not cited"* ]]
}

@test "F12: an INDEX whose last row has no final newline still audits that row" {
  # Mutation: F12 -- dropping the unterminated last line (bash `while read`) passes this row unaudited.
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  printf '| 2026-10-22-no-newline.md | kit | 2026-10-22 | folded | 1 |' > "$D/retros/INDEX.md"
  : > "$D/core.md"
  run "$SCRIPT" --strict --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
  [[ "$output" == *"fold-audit: WARN 2026-10-22-no-newline.md Δ1 not cited"* ]]
  [[ "$output" == *"1 folded, 0 cited, 1 uncited"* ]]
}

@test "F13: a leading-zero deltas cell is decimal (010 checks Δ1..Δ10, 09 checks Δ1..Δ9)" {
  # Mutation: F13 -- bash arithmetic read 010 as octal 8 and aborted on 09, leaving Δ unchecked.
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  printf '| 2026-10-22-ten-deltas.md | kit | 2026-10-22 | folded | 010 |\n| 2026-10-22-nine-deltas.md | kit | 2026-10-22 | folded | 09 |\n' > "$D/retros/INDEX.md"
  : > "$D/core.md"
  run "$SCRIPT" --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"2026-10-22-ten-deltas.md Δ10 not cited"* ]]
  [[ "$output" == *"2026-10-22-nine-deltas.md Δ9 not cited"* ]]
  [[ "$output" == *"deltas: 19 checked, 19 not cited"* ]]
}

@test "F14: an unreadable INDEX exits 3, never a clean 0-row audit" {
  [ "$(id -u)" -ne 0 ] || skip "root reads a mode-000 file"
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  printf '| 2026-10-22-a.md | kit | 2026-10-22 | folded | 1 |\n' > "$D/retros/INDEX.md"
  chmod 000 "$D/retros/INDEX.md"
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  chmod 644 "$D/retros/INDEX.md"
  [ "$status" -eq 3 ]
  [[ "$output" == *"fold-audit: cannot read INDEX:"* ]]
}

@test "F15: an unreadable deltas cell has its own counter, not a 'not cited' Δ, and still fails --strict" {
  # Mutation: R2-unreadable -- counting the unreadable cell as "not cited" makes the deltas line read 1 not cited.
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  printf '| 2026-10-22-word-cell.md | kit | 2026-10-22 | folded | x |\n' > "$D/retros/INDEX.md"
  printf 'Rule [ev: retro word-cell].\n' > "$D/core.md"
  run "$SCRIPT" --strict --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
  [[ "$output" == *"fold-audit: WARN 2026-10-22-word-cell.md deltas cell unreadable (x)"* ]]
  [[ "$output" == *"deltas: 0 checked, 0 not cited"* ]]
  [[ "$output" == *"fold-audit: deltas: 1 unreadable cells"* ]]
}

# Retro aliases (#419): a citation token must be the exact stem (CONTRIBUTING.md:261). A token that is
# not a stem but is a hyphen-segment-aligned part of one (the rule that credits it today) is an alias
# row naming the stem, or the candidate stems when ambiguous. Advisory WARN by default; under
# --exact-stems it is a FAIL row, only an exact stem credits a fold, and --strict exits 1.
_alias_fixture() {
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros"
  {
    printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n'
    printf '| 2026-10-01-comppan-fase1-staging.md | kit | 2026-10-01 | folded | 1 |\n'
    printf '| 2026-10-01-schema-risk-gate.md | kit | 2026-10-01 | folded | 0 |\n'
    printf '| 2026-10-01-schema-risk-ledger.md | kit | 2026-10-01 | pending | 0 |\n'
    printf '| 2026-10-22-go-sweep-fold-audit.md | kit | 2026-10-22 | folded | 0 |\n'
    printf '| 2026-10-01-alias-only-row.md | kit | 2026-10-01 | folded | 1 |\n'
  } > "$D/retros/INDEX.md"
  {
    printf 'Rule [ev: retro comppan-fase1-staging Δ1] cites the exact stem.\n'
    printf 'Short [ev: retro comppan-fase1] is a unique alias.\n'
    printf 'Gate [ev: retro schema-risk-gate]; [ev: retro schema-risk] has two candidates.\n'
    printf 'Tool [ev: retro fold-audit] and [ev: retro go-sweep-fold-audit].\n'
    printf 'Only [ev: retro alias-only] and [deferred: retro alias-only Δ1] cite the last row.\n'
  } > "$D/core.md"
}

@test "F16: a unique alias is a row naming the alias and the exact stem (advisory WARN by default)" {
  _alias_fixture
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: WARN $D/core.md:2 retro alias \"comppan-fase1\" — use the exact stem \"comppan-fase1-staging\" (CONTRIBUTING.md:261)"* ]]
  [[ "$output" == *"aliases: 4 tokens are not an exact stem (1 ambiguous)"* ]]
}

@test "F17: an ambiguous alias lists every candidate stem" {
  _alias_fixture
  run "$SCRIPT" --exact-stems "$D/retros/INDEX.md" "$D"
  [[ "$output" == *"fold-audit: FAIL $D/core.md:3 retro alias \"schema-risk\" is ambiguous — use one exact stem of \"schema-risk-gate\" \"schema-risk-ledger\" (CONTRIBUTING.md:261)"* ]]
}

@test "F18: an exact stem is never an alias row and still credits under --exact-stems" {
  _alias_fixture
  run "$SCRIPT" --exact-stems --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"4 folded, 3 cited, 1 uncited"* ]]
  [[ "$output" != *"\"comppan-fase1-staging\" —"* ]]
  [[ "$output" != *"retro alias \"go-sweep-fold-audit\""* ]]
  [[ "$output" != *"2026-10-01-comppan-fase1-staging.md"* ]]
  [[ "$output" != *"2026-10-22-go-sweep-fold-audit.md"* ]]
}

@test "F19: under --exact-stems an alias-only citation credits neither the fold nor its Δ; --strict exits 1" {
  # Mutation: F19 -- keeping segment credit under --exact-stems leaves alias-only-row cited.
  _alias_fixture
  run "$SCRIPT" --strict --exact-stems --deltas-since 2026-09-24 "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
  [[ "$output" == *"fold-audit: WARN 2026-10-01-alias-only-row.md folded with no [ev: retro …] citation"* ]]
  [[ "$output" == *"fold-audit: WARN 2026-10-01-alias-only-row.md Δ1 not cited"* ]]
  [[ "$output" == *"4 folded, 3 cited, 1 uncited"* ]]
}

@test "F20: by default an alias still credits (the ambiguous-credit NOTE stays) and alias rows never fail --strict" {
  # Mutation: F20 -- counting the advisory alias WARN rows toward --strict turns the default run exit 1.
  _alias_fixture
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: NOTE ambiguous citation token credits 2026-10-22-go-sweep-fold-audit.md: fold-audit go-sweep-fold-audit"* ]]
  [[ "$output" == *"4 folded, 4 cited, 0 uncited"* ]]
}

@test "F21: no external root but pending retros in the home's niagara-research/retros: a typed DEGRADED line, --strict exits 1" {
  mkdir -p "$HOME/niagara-research/retros"
  printf '## Deltas\n| # | Delta | Target |\n|---|---|---|\n| D1 | the toolbelt lint misses a case | toolbelt/lint-x.sh |\n' \
    > "$HOME/niagara-research/retros/2026-03-01-somestem.md"
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: DEGRADED external-roots-unconfigured: niagara-research/retros has 1 retro(s) with 1 pending kit delta(s); not audited — pass --external-root <dir> or add \`root <dir>\` to fold-roots.conf"* ]]
  [[ "$output" != *"somestem"* ]]
  run "$SCRIPT" --strict "$INDEX" "$KITROOT"
  [ "$status" -eq 1 ]
}

@test "F22: no research retros directory: no DEGRADED line (the previous output)" {
  run "$SCRIPT" --strict "$INDEX" "$KITROOT"
  [ "$status" -eq 1 ]                        # the fixture has uncited rows
  [[ "$output" == *"5 folded, 2 cited, 3 uncited"* ]]
  [[ "$output" != *"DEGRADED"* ]]
}

@test "F23: --no-research-probe skips only the DEGRADED probe; a manual run keeps the line" {
  mkdir -p "$HOME/niagara-research/retros"
  printf '## Deltas\n| # | Delta | Target |\n|---|---|---|\n| D1 | the toolbelt lint misses a case | toolbelt/lint-x.sh |\n' \
    > "$HOME/niagara-research/retros/2026-03-01-somestem.md"
  run "$SCRIPT" --no-research-probe "$INDEX" "$KITROOT"
  [ "$status" -eq 0 ]
  [[ "$output" != *"DEGRADED"* ]]
  [[ "$output" == *"fold-audit: WARN"* ]]
  run "$SCRIPT" "$INDEX" "$KITROOT"
  [[ "$output" == *"DEGRADED external-roots-unconfigured"* ]]
  # the Go test TestNoResearchProbeSkipsOnlyTheDegradedProbe pins the --strict exit on a clean index
}

@test "F24: ci.yml's sweep-fold-audit step passes --no-research-probe, so the local twin gives CI's verdict" {
  local ci; ci="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/.github/workflows/ci.yml"
  run grep -c 'sweep-fold-audit.sh" --strict .*--no-research-probe' "$ci"
  [ "$status" -eq 0 ]
  [ "$output" -eq 1 ]
}

@test "F25: a retro whose header says folded but whose body Status says PENDING is a WARN at its line, counted, and fails --strict" {
  # Mutation: F25 -- dropping the body-Status check from the folded-row audit lets the drift pass (exit 0, no WARN).
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros" "$D/ledger.d"
  printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n| 2026-10-22-drifted-status.md | kit | 2026-10-22 | folded | 0 |\n' > "$D/retros/INDEX.md"
  printf '<!-- review-status: folded -->\n<!-- module: kit -->\n<!-- deltas: 0 -->\n# t\n\n---\n**Status**: PENDING — INDEX row appended: | x |\n' > "$D/retros/2026-10-22-drifted-status.md"
  printf '<!-- ledger: kit -->\nlog: [ev: retro drifted-status]\n' > "$D/ledger.d/a.md"
  run "$SCRIPT" "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [[ "$output" == *"fold-audit: WARN 2026-10-22-drifted-status.md:7 header says folded but body Status says PENDING: make it \`**Status**: FOLDED …\`"* ]]
  [[ "$output" == *"fold-audit: status drift: 1 retros (header folded, body Status PENDING)"* ]]
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 1 ]
}

@test "F26: a folded retro whose body Status says FOLDED, and a pending retro with a PENDING body, are not reported" {
  D="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$D/retros" "$D/ledger.d"
  printf '| Retro file | Module | Date | review-status | deltas |\n|---|---|---|---|---|\n| 2026-10-22-agrees-folded.md | kit | 2026-10-22 | folded | 0 |\n| 2026-10-22-still-pending.md | kit | 2026-10-22 | pending | 0 |\n' > "$D/retros/INDEX.md"
  printf '<!-- review-status: folded -->\n# t\n**Status**: FOLDED 2026-10-22 (branch x)\n' > "$D/retros/2026-10-22-agrees-folded.md"
  printf '<!-- review-status: pending -->\n# t\n**Status**: PENDING — proposed\n' > "$D/retros/2026-10-22-still-pending.md"
  printf '<!-- ledger: kit -->\nlog: [ev: retro agrees-folded]\n' > "$D/ledger.d/a.md"
  run "$SCRIPT" --strict "$D/retros/INDEX.md" "$D"
  [ "$status" -eq 0 ]
  [ "$output" = "fold-audit: 1 folded, 1 cited, 0 uncited" ]
}
