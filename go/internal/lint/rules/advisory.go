package rules

import (
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/apiinventory"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/asyncargqueue"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/asyncaudit"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/auditortamper"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/backupexcluded"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/bajascriptcalls"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/changedselfwrite"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/codelinkcheck"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/crosspartclass"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/deprecatedapi"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/dynamicslotstore"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/failedreaddefault"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/historyidfromname"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/historyliteralname"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/historynullcontext"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/jobresultcap"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/jobsubmitcallback"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/logflood"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/migrationreadiness"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/noauditvisible"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/nonexistentapi"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/ordtargetcontext"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/outputimagedefault"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/platformcall"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/powersafewrite"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/readunsubscribed"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/schedulewrite"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/setteraction"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/slotname"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/spapollrate"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/spypage"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/statusvalidity"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/subscribeloop"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/tagrulecondition"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/tagshotpath"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/thirdpartyjar"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/typespec"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/unboundedthread"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/webstaticstate"
)

// advisory is the registry's second part, run after base by --all: the rules of issues #1205, #1207 and #1208 (a log
// call in a hot callback, a poll under the floor, subscribe( in an uncapped loop, an ASYNC action with no audit
// record, NO_AUDIT on a visible slot), #1209 (lint-auditor-tamper, a FAIL: a reference to the auditor setters) and
// #1255 (lint-deprecated-api, a FAIL: an API deprecated in the target version; it needs --version, so --all leaves it
// out), then #1253 (a link built in code without checkLink), #1268 (a job submitted from a high-frequency callback),
// #1265 (an -rt class loading a ux/wb class by name), #1269 (a changed() branch that writes back the property it
// tests), #1259 (a hand-written status validity test that leaves out down and stale, and isOk() used as a filter),
// #1261 (a BajaScript Complex.set call form that cannot work, and the deprecated callback forms), #1251 (an ASYNC
// action that carries its value in the argument on the default engine queue), #1257 (a permission test on an ORD
// target resolved with no Context), #1254 (dynamic slots used as a data store) and #1209 (request-serving code that
// edits, reads or acks past the user's permission), #1328 (a job that adds one child per result with no cap) and
// #1324 (a station file written in place, with no temp file, sync or atomic move) and #1302 (a literal historyName; a
// history id built from a name) and #1306 (a module file named or placed where the online backup leaves it out) and
// #1325 (a tag rule with no or a costly condition; a tag read in a hot callback) and #1260 (a zero returned for a failed read) and #1267 (a setter action; a boolean command property set back to false) and #1249 (an output
// image that starts at zero and is sent whole) and #1290 (a spy page that is never removed, uses the CSRF helpers or changes state) and #1574 (lint-migration-readiness: module code that breaks when the release leaves Java 8; a module root, left out of --all) and #1266 (api-inventory: the API surface of a module, rows that
// never change the exit; it is no lint, runs by name and is left out of --all).
// Issue #1558 adds lint-nonexistent-api (a FAIL: BJobs. and postAsync on a BWorker) and lint-read-unsubscribed.
// Issue #1549 adds lint-unbounded-thread (new Thread( and the unbounded Executors factories).
// Issue #1557 adds lint-type-spec (a module:Type that is not in the type index of the target version; it
// needs --version and an index, so --all leaves it out).
// Issue #1557 also adds lint-slot-name (a slot name the type does not have, a slot held as another kind, a
// property that mirrors a Tridium default and does not; same needs).
// Issue #1561 adds lint-web-static-state (a static field of a web class that every request shares).
// Issue #1554 adds lint-schedule-write (a time range with no effectiveValue; a special event written with no station
// save) and lint-platform-call (a host call or a daemon session with no permission check; a daemon connect in a
// callback).
// WARN-only rules go at the end.
// Adding a rule here keeps rules.go under the 200-line ratchet.
func advisory() []lint.Spec {
	return []lint.Spec{
		logflood.Spec(),
		spapollrate.Spec(),
		subscribeloop.Spec(),
		asyncaudit.Spec(),
		noauditvisible.Spec(),
		auditortamper.Spec(),
		deprecatedapi.Spec(),
		codelinkcheck.Spec(),
		jobsubmitcallback.Spec(),
		crosspartclass.Spec(),
		changedselfwrite.Spec(),
		statusvalidity.Spec(),
		bajascriptcalls.Spec(),
		asyncargqueue.Spec(),
		ordtargetcontext.Spec(),
		dynamicslotstore.Spec(),
		historynullcontext.Spec(),
		jobresultcap.Spec(),
		powersafewrite.Spec(),
		historyliteralname.Spec(),
		historyidfromname.Spec(),
		backupexcluded.Spec(),
		tagrulecondition.Spec(),
		tagshotpath.Spec(),
		failedreaddefault.Spec(),
		setteraction.Spec(),
		outputimagedefault.Spec(),
		spypage.Spec(),
		nonexistentapi.Spec(),
		readunsubscribed.Spec(),
		unboundedthread.Spec(),
		migrationreadiness.Spec(),
		webstaticstate.Spec(),
		schedulewrite.Spec(),
		platformcall.Spec(),
		apiinventory.Spec(),
		thirdpartyjar.Spec(),
		typespec.Spec(),
		slotname.Spec(),
	}
}
