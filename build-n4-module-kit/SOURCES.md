# Sources — where the knowledge lives (consult FIRST)

The 90% rule: before investigating anything, search the corpus. Most of module-building is already documented.

## Tools
- **corpus-nav** — our own blocks: `cnav find|grep|show|connections|by-marker "<topic>"` (Go command installed by niagara-research `tools/install.sh`).
- **dashboard-preview** — local preview before compiling: `~/.local/lib/niagara-go/bin/dashboard-preview --rc <mod>/src/rc --prefix /<mount>` (open `/hmi`; Go binary installed by niagara-research `tools/install.sh`).
- **niagara-help** — official Tridium docs: `python3 ~/niagara-research/niagara-help/tools/niagara_help.py find|class ...`.
- **module-navigator** — code queries over `organized/`.

## Distilled guides (niagara-research/docs)
`docs/` = `~/niagara-research/docs/` — narrative reference; the kit points, never copies.
- `docs/module-best-practices.md` — rt/ux/wb do & don't, §2 has the X-Requested-With rule + the CSRF-guard↔header pairing.
- `docs/module-dev-workflow.md` — toolchain, codegen round-trip, dev loop, testing.
- `docs/how-to-create-an-n4-module.md` — end-to-end module creation walk-through.

## Key corpus blocks (via corpus-nav show <N>)
- B636 module-anatomy (the reference skeleton + my-module deviations); B705–B715 best-practices + dev-workflow.
- B6/B8 alarm architecture (BAlarmSourceExt → AlarmClass → alarm DB); B166 my-module alarm read/ack.
- B179–B213 PX subsystem; B163–B177 my-module ux/servlet; B724 WEB-HMI10 panel.

## Exemplar source (READ, do not re-derive)
- Dashboard: `<client-path>/site-c/my-module/` (my-module-rt/ux/wb).
- Control: `<client-path>/site-b/ModuleA/` (WSL primary — holds ModuleA-rt + gradlew at the site-a level; the same tree under the `/mnt/c` Windows mount is a fallback only).
- Dashboard (this project's clean build): `<client-path>/site-b/Dashboard/`.
- Original Tridium javadoc: `organized/docSource/docSource-doc/extracted/`.
- N4 Developer Certification Course (Tridium, 4.15.6.20): `Labs/` (Lab1-Lab11, Bonus Labs, Lab Instructions.pdf), `Slide Code/` (`slides-rt`), `References/BQL Reference.pdf`, `Review Assignments/`; every file is headed "example code only, not intended for production"; apply corpus B1242 §1242.4 fixes only as named opt-in changes. Preserved copy: `~/niagara-research/sources/n4-dev-course/course/` (`MANIFEST.sha256`). Reference-first rule: `BUILD-LOOP.md` § 0. `[ev: retro n4-course-as-exemplar-source Δ1]`

## Memory
The engram build-log topic of this project (under `research/niagara/`) holds its build log + every hard lesson.

## Research-tooling caveats
- **S1 / Tool-zero is not absence:** a `corpus-nav` / `mem_search` returning zero results is NOT proof that something is undocumented — run a control query or fall back to `rg` / `mem_context` / the source before concluding "not found." [ev: retro research-sdd-rt-authoring-campaign-retro #4]
- **S2 / No `[CERT]` from a mangled decompile:** never mark a claim `[CERT]` when derived from an `ln`/`n`-corrupted decompiled body; prefer the vineflower/procyon tree, else mark `[INFER]` or decline. [ev: retro research-sdd-rt-authoring-campaign-retro #3]
