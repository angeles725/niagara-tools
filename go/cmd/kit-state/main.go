// Command kit-state prints or writes the kit's generated state — build-n4-module-kit/BUILD-STATE.md
// (from BUILD-STATE.src.md + ledger.d/) and build-n4-module-kit/retros/INDEX.md (from the retro
// headers). Run it through toolbelt/kit-state.sh, which builds this binary on demand and passes the
// default kit root.
//
// # Preview or update a module field
//
//	kit-state.sh set-field ./Demo niagara_target 4.15.6.20
//	kit-state.sh set-field ./Demo plugin_version 7.6.22
//	kit-state.sh set-field ./Demo api_inventory 'imports=2 packages=1 tridium=0 deprecated=not checked reflection=0'
//
// This command uses only the named module's hand-kept BUILD-STATE.md. The file must contain one
// build-state.v1 envelope with a module name, retro_required and retro_pending. For versions supply
// two to four dotted numbers or unknown. For api_inventory use the summary after the field name
// from api-inventory.sh --state-line; handwritten notes must be edited manually. The preview
// shows the old value (or “(absent)”) and the proposed value.
// Use unknown to clear any declaration. To save the change, repeat with --apply before the root:
//
//	kit-state.sh set-field --apply ./Demo plugin_version 7.6.22
//
// --apply is silent on success. It preserves surrounding bytes and permission bits and uses an
// atomic replacement, not an in-place write. Use a trusted local checkout without concurrent edits:
// BUILD-STATE.md.lock excludes only other set-field writers. Never combine with --write.
//
// Exit codes: 0 preview, update or set-field --help; 1 invalid or generated ledger; 2 invalid
// arguments; 3 missing, non-regular, unreadable, busy or unwritable ledger, or output error.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/kitstate"
)

func main() { cli.Run(kitstate.Main) }
