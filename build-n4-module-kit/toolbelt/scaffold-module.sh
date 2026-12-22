#!/usr/bin/env bash
# scaffold-module.sh — emit a buildable N4 module skeleton from a bundled fixture.
# Fixture-driven (D1): copies the bundled fixtures/<Type> tree and substitutes
# the fixture type name → <ModuleName> in paths and content (B790/B793 proven tree).
#
# Usage: scaffold-module.sh <ModuleName> <out-dir> --vendor <v> [--target-version <x.y>] [--plugin-version <x.y.z>] [--type <logic|dashboard|driver|library|service|rpc-endpoint|servlet-data|bajascript-data|background-worker|history-chart|third-party|wb>] [--with-doc] [--with-offload] [--with-sample export]
#   ModuleName       Java identifier: uppercase-first, alphanumeric only (e.g. ModuleA)
#   out-dir          parent directory; emitted root is <out-dir>/<ModuleName>
#   --vendor <v>     REQUIRED: the vendor (copyright, vendor) and, lowercased, the Java package segment; no default,
#                    a run without it is exit 2 naming the option [ev: retro build-kit-bench-session Δ11]
#   --target-version <x.y>  baja target version, <major>.<minor> digits only; default 4.14
#   --plugin-version <x.y.z> Niagara Gradle plugin version baked into settings.gradle.kts, <major>.<minor>.<patch>
#                    digits only; default: the plugin the --target-version release ships in etc/m2 (4.13 7.3.40,
#                    4.14 7.6.17, 4.15 7.6.22; another release 7.6.17)
#   --with-doc       also emit a <ModuleName>-doc help part (templates/doc: gradle file, TOC, index and one Guide-on-Target
#                    page named doc/<ModuleName>-<TypeName>.html after the registered type, no B; types/structure.md
#                    § -doc help profile); exit 2 for library, history-chart and third-party (no registered component)
#   --with-offload   logic only: also emit the fixture's async-offload component (BPanOffload: an ASYNC action whose post()
#                    hands new Invocation(...) to a module-owned named executor, a not-running guard, shutdownNow() in
#                    stopped()), its two station tests (BxxxOffloadTest, BxxxPermissionsTest: userPermissionsScenario RBAC)
#                    and their moduleTest-include.xml entries, the MANAGE_EXECUTION request, and the palette, lexicon,
#                    module-include.xml and MODULE-MAP.md rows (types/actions.md § 2); without it none of these is emitted,
#                    and any other type is exit 2. The fixture marks them with whole-line `offload:begin`/`offload:end`
#                    comments and rows ending ` <!-- offload:line -->`; a malformed block is exit 3. The scaffold never
#                    emits a marker. Internal, not for modules: `scaffold-module.sh --strip-offload-markers <dir>` removes
#                    the markers in place (CI and tests/scaffold-module.bats compare a --with-offload run to a stripped copy)
#   --with-sample export  service only: emit the export-job sample instead of the minimal service (templates/service-job:
#                    a station service + a background export job (BSimpleJob) + the pure class and test, the kitCommon
#                    module and the dependency on it; types/logic-authoring.md § Job contract); any other type or sample
#                    name is exit 2 [ev: issue #1747]
#   --type <logic|dashboard|driver|library|service|rpc-endpoint|servlet-data|bajascript-data|background-worker|history-chart|third-party|wb>  scaffold type (default: logic)
#                    logic     — single-profile -rt skeleton (MinimalPan fixture) + station-test overlay
#                    dashboard — two-profile -rt facade + -ux servlet skeleton (MinimalDash fixture) + station-test overlay
#                                + the module's own login in -rt (templates/dashboard-login; types/dashboard.md § The module
#                                ships its own login)
#                                + the shared kitCommon module beside the module's root (<out-dir>/<ModuleName>/kitCommon,
#                                templates/kit-common) and api(project(":kitCommon-rt")) in the -rt gradle file
#                                JS tests: run them by file (`node --test <dir>` fails on Node 22); the scaffold's specs:
#                                `node --test <Module>-ux/srcTest/rc/spec/<Module>{Contract,Devices,Session}Spec.js`
#                                (<Module>Spec.js is a Jasmine placeholder). report-module.sh row `js-tests` runs only
#                                *.test.js|cjs, so name a new node test so (types/frontend-standard.md § 11)
#                    driver    — NDriver -rt (UDP comm config subclass, codec, discovery) + -wb point manager
#                                (MinimalDriver fixture; types/driver-authoring.md § 1.6-§ 1.11, § 5, § 12)
#                    service   — a minimal station service (getServiceTypes, lifecycle stubs) + one pure class and test, the
#                                library fixture's root with templates/service laid over its -rt part; no kitCommon
#                                (types/service.md); --with-sample export for the export-job sample
#                    rpc-endpoint — a component with a read-only and a write @NiagaraRpc method, their pure payload bounds,
#                                permission decisions and reply shape, and a BajaScript caller (baja.rpc); the library fixture's
#                                root with templates/rpc-endpoint laid over its -rt part (types/security.md § 2.7;
#                                types/data-access.md § 8) [ev: issue #1547]
#                    servlet-data — a BWebServlet JSON endpoint (GET /<name>/points?path=...): the caller from the WebOp, 401
#                                for a lost session, a bounded query, a capped JSON body, the permission read on the target;
#                                the library fixture's root with templates/servlet-data laid over its -rt part
#                                (types/dashboard.md § BWebServlet override contract) [ev: issue #1547]
#                    bajascript-data — a data panel (a points slot and a read-only @NiagaraRpc on BOX) in -rt and a bajaux watch
#                                widget in -ux: a server-side call, one BatchResolve, one Subscriber released on destroy
#                                (docDeveloper examples/bajaScript); the library fixture's root with templates/bajascript-data
#                                laid over it (types/dashboard.md § Reading the station directly with BajaScript) [ev: issue #1547]
#                    background-worker — a BWorker over a bounded queue (slots capacity, queued, dropped, processed, an ASYNC
#                                submit action whose work item carries its Context, a clean stop in stopped()), the Baja-free queue
#                                and its test: the library fixture's root with templates/background-worker laid over its -rt part
#                                (types/background-worker.md)
#                    library   — a -rt part with one pure class and its test (replace them), `<types/>`, no palette, `type: library`
#                                in its MODULE-MAP.md header (MinimalLibrary fixture + templates/library; types/utility-lib.md
#                                § 1 and § 6) [ev: retro doc-coverage-audit Δ10]
#   --type history-chart  a history chart: -rt reader + pure range/rollup/point-budget classes, -ux servlet + JS client
#                                (the library fixture's root with templates/history-chart laid over it; types/queries.md § 10)
#                    third-party — a library module that wraps one third-party library plus a consumer module: the library
#                                fixture's root with templates/library-module laid over it (a wrapper -rt part with an
#                                `uberjar(...)` line, its licence files under third-party/ copied into META-INF, a relocation
#                                note, and a consumer -rt part that declares api(project(":<Module>-rt"))); `type: library`
#                                in its MODULE-MAP.md; --with-doc is exit 2 (types/third-party-libraries.md) [ev: issue #1581]
#                    wb        — rung 1 of the wb ladder: an -rt part (the struct <Module>Range with low and high, the component
#                                <Module>Band that holds it, the Baja-free RangeRule and its pure test) and a -wb part
#                                (<Module>RangeFE, a BWbFieldEditor that is an agent on the struct); the library fixture's root with
#                                templates/wb-field-editor laid over it. No manager, view or PX is emitted, and a module the default
#                                property sheet already serves (rung 0) needs no -wb part (types/wb-widgets.md § How much wb is
#                                enough); --with-offload is exit 2 [ev: issue #1563]
#
# Every type also carries a .gitignore at the gradle root (.gradle/, build/, .build/, _backups/, .last-deploy-sha;
# from the fixture) [ev: retro build-kit-bench-session Δ8], and the client version ledger
# <out-dir>/<ModuleName>/odd/VERSION-LEDGER.md (templates/, its sample row dropped; check it with ledger-check.sh).
# The emitted tree is pre-slotomatic. Run build.sh to generate the AUTO region and build the jar.
# The root build.gradle.kts carries the signing block (templates/signing-root.gradle.kts, issue #266):
# set niagaraSigningAlias and niagaraSigningProfile as gradle properties before the first build. The signing line names
# templates/signing-profile.xml, a throwaway profile to copy (fully qualified profileType, store keys, keytool command).
# This script is VCS-free by design. version control is never invoked.
#
# Exit: 0 ok · 2 usage, invalid ModuleName, unknown --type, no --vendor, a refused option value or sample · 3 env (skeleton missing,
#        out-dir not creatable, or <out-dir>/<ModuleName> already exists) · 129, 130, 143 SIGHUP, SIGINT or SIGTERM
#        while the module is emitted (`interrupted (<signal>)`; the partial tree is removed as below)
# A run that fails after it created <out-dir>/<ModuleName> (a failed write, a missing template) removes that
# directory and says so in a second stderr line (`removed the partial <path>`, or `could not remove the partial
# <path> (<error>): its files stay`); the exit code stays the fault's (3). A destination that existed before the run
# is refused and never touched; the out-dir itself is never removed.
#
# Add a concern to an emitted (or any mapped) module:
#   scaffold-module.sh add-concern <Name> --root <module-root> [--part rt|ux|wb|se] [--adapter]
# execs toolbelt/module-map.sh add-concern with the same arguments (its header has the contract and exits).
# [ev: retro modularity-structure Δ1]
#
# Option values are literal text: every character of a value is written as typed (`&` is `&`, `\1` is `\1`, `|` is
# `|`), and inserted text is never rewritten by another substitution. The substituted options are --vendor,
# --target-version and --plugin-version. --vendor must be one Java package segment once lowercased (an ASCII letter
# or _ first, then ASCII letters, digits or _); a --target-version or --plugin-version of another shape than the one
# above is refused by name. Either refusal is exit 2 with nothing written; a failed write is exit 3.
#
# Implementation: go/internal/scaffoldmodule (command go/cmd/scaffold-module; go/README.md). This wrapper is the
# stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/scaffold-module when it is missing or older than a
# Go source, then this script execs it with SCAFFOLD_MODULE_TOOLBELT = the directory it was invoked from
# (unresolved, so ../fixtures, ../templates and module-map.sh are found beside the invoked path, never from $HOME:
# K8, TC-K8). Needs `go` on PATH to build (exit 3 otherwise).
set -u
# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'scaffold-module: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" scaffold-module)" || exit 3
SCAFFOLD_MODULE_TOOLBELT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export SCAFFOLD_MODULE_TOOLBELT
exec "$BIN" "$@"
