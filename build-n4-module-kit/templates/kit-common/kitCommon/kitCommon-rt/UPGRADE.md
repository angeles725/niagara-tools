# kit-common upgrade notes

One section per release that asks a consumer to do something. A release that is not listed needs nothing: take the
new `kitCommon-rt` part, rebuild, redeploy.

## Upgrading the part

1. Compare `KitCommon.VERSION` in your copy with the kit's (`build-n4-module-kit/templates/kit-common`), and read the
   `CHANGELOG.md` sections between them.
2. Copy the kit's `kitCommon-rt/src/` and `srcTest/` over yours (the package is your vendor's: `com.<vendor>.kitCommon.model`).
3. Run `toolbelt/run-pure-test.sh --all <root>/kitCommon-rt`, then build. Bump `defaultModuleVersion` in the root
   `build.gradle.kts` for a MINOR or MAJOR release: it sets the floor in every consumer's `module.xml`.
4. One `kitCommon-rt` jar runs on a station: when two module roots each carry the part, deploy the higher version.
5. `toolbelt/template-drift.sh <root>` says which kit fixes a module's own copies of a template still lack.

## 1.0.0

First release: nothing to do. A module whose login or export code was copied from an older template keeps working;
replace the copied code with the adapters of the current templates (see `template-drift.sh`).
