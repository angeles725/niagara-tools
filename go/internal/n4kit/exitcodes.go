package n4kit

// The ONE exit-code table of the kit entry command. Every tool keeps its own codes (nothing is renumbered);
// this file documents them and maps each to a shared meaning. `n4kit exit-codes` prints it,
// `n4kit exit-codes --markdown` generates build-n4-module-kit/EXIT-CODES.md from it, and `n4kit --shared-exit
// <verb>` returns the shared code of the tool's code. Change a code here, then regenerate the markdown.

// Class is one shared meaning: the name, the shared exit code and what it says.
type Class struct {
	Name    string
	Code    int
	Meaning string
}

// Classes are the shared meanings, in table order.
var Classes = []Class{
	{"ok", 0, "success"},
	{"failed", 1, "the tool ran and reported a failure (a FAIL row, a step that could not finish)"},
	{"usage", 2, "wrong arguments, an unknown verb or option"},
	{"prerequisite", 3, "missing prerequisite: a tool, toolchain, path, environment value or input"},
	{"incomplete", 4, "a check was skipped, so the verdict is not a pass"},
	{"refused", 5, "verification refused: gate, signer, version, drift, target or schema-risk"},
	{"build", 6, "the build failed (gradle, javac, a lock, Slot-o-Matic)"},
	{"deploy", 7, "the backup or the copy to the station failed"},
	{"unavailable", ExitUnavailable, "n4kit could not find a doctor command"},
	{"interrupted", 130, "stopped by a signal"},
}

// Row maps one exit code of one verb's tool to a shared class.
type Row struct {
	Verb    string
	Code    int
	Class   string
	Meaning string
}

// Rows are the per-tool codes, as the tools' own headers and --help describe them.
var Rows = []Row{
	{"new", 0, "ok", "module emitted"},
	{"new", 2, "usage", "usage, invalid ModuleName, unknown --type, no --vendor, a refused option value"},
	{"new", 3, "prerequisite", "skeleton missing, out-dir not creatable, or <out-dir>/<ModuleName> exists"},
	{"new", 129, "interrupted", "SIGHUP while the module is emitted (partial tree removed)"},
	{"new", 130, "interrupted", "SIGINT while the module is emitted (partial tree removed)"},
	{"new", 143, "interrupted", "SIGTERM while the module is emitted (partial tree removed)"},
	{"build", 0, "ok", "chain passed (or mirror restored)"},
	{"build", 1, "failed", "a copy the run needs failed (temporary dir, baseline, --restore-mirror)"},
	{"build", 2, "usage", "usage, and the --schema-baseline-ref refusals"},
	{"build", 10, "prerequisite", "environment: preflight FAIL, no JDK 8, not a niagara_home, no profile, mirror in use"},
	{"build", 30, "build", "gradle failed (under --compile-only: javac failed)"},
	{"build", 31, "build", ":clean locked"},
	{"build", 32, "build", "post-jar modules/ copy locked"},
	{"build", 33, "prerequisite", "mirror path or $HOME has whitespace"},
	{"build", 34, "build", "Slot-o-Matic skipped a file in a passing gradle run"},
	{"build", 35, "build", "gradle cache holds a lock or damaged checksum file a killed build left"},
	{"build", 50, "refused", "verify gate or report-module FAIL"},
	{"build", 51, "refused", "deployed-baseline drift"},
	{"build", 52, "refused", "drift gate cannot verify"},
	{"build", 53, "incomplete", "report-module INCOMPLETE (a floor check SKIPped)"},
	{"deploy", 0, "ok", "deployed (or --help, --version)"},
	{"deploy", 1, "deploy", "the backup directory (_backups) could not be made; nothing copied"},
	{"deploy", 10, "prerequisite", "missing env var, invalid path or option value, refused env file, lock held"},
	{"deploy", 12, "prerequisite", "schema-risk precheck impossible: no baseline and no --first-deploy"},
	{"deploy", 15, "refused", "Slot-o-Matic failed, or annotation changes in strict mode"},
	{"deploy", 20, "deploy", "backup failed; nothing copied"},
	{"deploy", 21, "deploy", "backup written, an older backup could not be purged; nothing copied"},
	{"deploy", 30, "build", "build (gradlew) returned non-zero"},
	{"deploy", 40, "deploy", "copy of the jars to STATION_MODULES_DIR failed (all-or-nothing, undone)"},
	{"deploy", 41, "deploy", "jars copied, the deployed commit or .deploy-targets could not be recorded"},
	{"deploy", 50, "refused", "verify failed: type count, module.xml, BUILD_ID or the verify-module gate"},
	{"deploy", 51, "refused", "version-bump precheck: content changed, vendorVersion did not"},
	{"deploy", 52, "refused", "version-bump precheck cannot verify"},
	{"deploy", 53, "refused", "schema-risk precheck: OUTAGE, LOSSY without --accept-lossy, or an env fault"},
	{"deploy", 54, "refused", "version-bump precheck: the built vendorVersion is lower (a downgrade)"},
	{"deploy", 55, "refused", "target-version precheck: another major.minor than the installation"},
	{"deploy", 56, "failed", "the deploy went through, but the opt-in --verify-live step did not pass"},
	{"deploy", 129, "interrupted", "SIGHUP during the copy (undone) or between the lock and the copy"},
	{"deploy", 130, "interrupted", "SIGINT during the copy (undone) or between the lock and the copy"},
	{"deploy", 143, "interrupted", "SIGTERM during the copy (undone) or between the lock and the copy"},
	{"lint", 0, "ok", "clean (zero FAIL)"},
	{"lint", 1, "failed", "any FAIL"},
	{"lint", 2, "usage", "usage"},
	{"lint", 3, "prerequisite", "environment: a member has an environment fault"},
	{"lint", 4, "incomplete", "INCOMPLETE: a floor check (verify-module, schema-risk) was SKIPped"},
	{"state", 0, "ok", "state printed or written"},
	{"state", 1, "failed", "a ledger fragment, BUILD-STATE.src.md, retro or lint header violation"},
	{"state", 2, "usage", "usage: no or an unknown view, an unknown option, no kit root"},
	{"state", 3, "prerequisite", "environment, including a missing kit directory, no Go toolchain or a failed build"},
	{"doctor", ExitUnavailable, "unavailable", "n4kit only: doctor.sh absent from both scripts and the optional toolbelt location (#1552)"},
	{"verify", 0, "ok", "every check passed (a SKIP, an unreadable log for one, is not a failure); receipt written"},
	{"verify", 1, "failed", "a check failed (module not loaded or another version, a type or component or slot missing, a severe log record)"},
	{"verify", 2, "usage", "usage, or a spec, module.xml or jar that cannot be read"},
	{"verify", 3, "prerequisite", "no station (--station), no credentials in the environment, or n4call / mcp-n4 not available"},
	{"verify", 4, "incomplete", "the station could not be reached or refused the session: no check ran, no receipt"},
}
