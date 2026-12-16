// Command kit-state prints or writes the kit's generated state — build-n4-module-kit/BUILD-STATE.md
// (from BUILD-STATE.src.md + ledger.d/) and build-n4-module-kit/retros/INDEX.md (from the retro
// headers). Run it through toolbelt/kit-state.sh, which builds this binary on demand and passes the
// default kit root.
//
// # Preview a module version
//
//	kit-state.sh set-field ./Demo niagara_target 4.15.6.20
//	kit-state.sh set-field ./Demo plugin_version 7.6.22
//
// This command uses only the named module's hand-kept BUILD-STATE.md. The file must contain one
// build-state.v1 envelope with a module name, retro_required and retro_pending. Supply two to four
// dotted numbers or unknown. The preview shows the old value (or “(absent)”) and the proposed value.
// Nothing is written. Neither --write nor --apply is accepted.
//
// Exit codes: 0 preview or set-field --help, 1 invalid or generated ledger, 2 invalid arguments,
// 3 missing, non-regular or unreadable file.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/kitstate"
)

func main() { cli.Run(kitstate.Main) }
