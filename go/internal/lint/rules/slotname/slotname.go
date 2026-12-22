// Package slotname is lint-slot-name (issue #1557): a slot name used on a Niagara type that has no such slot, and a
// property default that says it mirrors a Tridium default and does not. A wrong slot name (a getSlot("x") of a slot
// that is not there, a set("x", ...) of an action, a BajaScript get('x') of a misspelt property) fails when the code
// runs, at best with a null; the install ships the slots of every type (the bajadoc <property>, <action> and <topic>
// of docDeveloper, the @NiagaraProperty annotations of docSource), indexed by toolbelt/type-index.sh
// (go/internal/typeindex). toolbelt/lint-slot-name.sh is the wrapper and its header is the user-facing contract; the
// guide is types/module-wiring.md § 4.8.
//
// A RootRule over *.java, *.js, *.bog and *.palette (srcTest/ and a part's own test/ and build/ not entered), run
// alone with --version and, to name another place than the cache, --index-dir. Receivers are read, never guessed:
//   - Java: a call getSlot, get, set, getProperty, getAction or getTopic with a string literal first argument on a
//     variable
//     declared in the file with a class the index knows (imports and wildcard imports resolve it), on this, or on no
//     receiver
//     inside the file's one class when that extends such a class (its own @NiagaraProperty, @NiagaraAction and
//     @NiagaraTopic
//     names count as slots);
//   - BajaScript: get, getSlot, set, invoke or fire on a variable assigned from baja.$("module:Type"), with the slot
//     as the
//     string argument or the slot: key of the object argument;
//   - .bog and .palette: the n= of a <p> with no t= and no h= (a frozen property is saved bare; a dynamic slot
//     carries its type)
//     and of an <a>, under the nearest element that has a t= type.
//
// A name that is on no class of the chain is a WARN (a dynamic slot is not in the index); a name that is a slot of
// another kind is a FAIL (a frozen slot holds the name, so no dynamic one can). BComponent, BComplex, BFolder and the
// other generic containers are not judged for a missing name, nor is a variable of an abstract or base class (bases). A property whose line above is `// tridium-default:
// module:Type.slot` says it mirrors that Tridium slot: its defaultValue must equal the docSource literal of the index
// (white space aside), else a WARN; an index built without docSource gives an ADVISORY row. `// slot-name-ok:
// <reason>` on the line above waives a Java or script row. No index is exit 4: the lint never passes without one.
//
// Limits: the receiver's class is the declared one (a cast, a generic or a field of another class is not followed); a
// name built at run time is not read; a topic saved in a .bog is not read.
package slotname

import (
	"errors"
	"path/filepath"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// ID is the lint name printed in every row.
const ID = "lint-slot-name"

const usage = "usage: lint-slot-name.sh [--strict] --version <version> [--index-dir <dir>] <root>"

const files = "*.java, *.js, *.bog or *.palette"

const guide = " (types/module-wiring.md § 4.8)"

var errNone = errors.New("no --version <version>: the type index is per Niagara version\n" + usage)

var selection = lint.Selection{
	Names:      []string{"*.java", "*.js", "*.bog", "*.palette"},
	Except:     []string{"*.min.js"},
	Prune:      []string{"srcTest", "node_modules", "build", "vendor", "dist"},
	PrunePaths: lint.PartOutputs(),
}

// Spec registers the rule: [--strict] --version <v> [--index-dir <d>] <root>, run by name (it takes a module root).
func Spec() lint.Spec {
	return lint.Spec{
		Root: rule{}, Options: indexed.Options, ModuleRoot: true, Usage: usage,
		EmptyError: lint.EmptyRow{Msg: "no " + files + " to scan (K20: wrong path or empty scaffold)"},
	}
}

// rule is the registered rule (no index), or the one Configure builds.
type rule struct{ x *typeindex.Index }

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

// Configure loads the index of --version; with no --version it returns the rule unconfigured (an empty root is still
// the K20 row, a root with files the usage error).
func (rule) Configure(a lint.Args) (lint.Configured, error) {
	if len(a.Values["--version"]) == 0 {
		return rule{}, nil
	}
	x, err := indexed.Load(ID, usage, a)
	if err != nil {
		return nil, err
	}
	return rule{x: x}, nil
}

// CheckRoot reads every selected file under root.
func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	if r.x == nil {
		if paths, err := lint.Walk(root, selection); err == nil && len(paths) > 0 {
			return nil, errNone
		}
	}
	return indexed.Scan(root, selection, r.check)
}

var marker = regexp.MustCompile(`slot-name-ok:[ \t]+\S`)

func (r rule) check(f *javasrc.File) ([]lint.Finding, error) {
	switch filepath.Ext(f.Path) {
	case ".java":
		return append(r.java(f), r.defaults(f)...), nil
	case ".js":
		return r.script(f), nil
	}
	return r.xml(f)
}

// expects maps a lookup method to the kind of slot it takes ("" is any kind).
var expects = map[string]string{
	"getSlot": "", "get": typeindex.Property, "set": typeindex.Property, "getProperty": typeindex.Property,
	"getAction": typeindex.Action, "invoke": typeindex.Action, "getTopic": typeindex.Topic, "fire": typeindex.Topic,
}

// generic are the classes whose dynamic slots are the point of using them: a missing name on one is not judged.
var generic = map[string]bool{
	"javax.baja.sys.BComponent": true, "javax.baja.sys.BComplex": true, "javax.baja.sys.BObject": true,
	"javax.baja.sys.BValue": true, "javax.baja.util.BFolder": true, "javax.baja.sys.BStation": true,
	"javax.baja.sys.BUnrestrictedFolder": true, "javax.baja.sys.BServiceContainer": true,
}

// bases are the abstract and base classes a variable is declared with while its value is a subclass, which declares
// slots the base has not: a missing name on such a variable is not judged. The index has no abstract flag, so the
// list is read from Tridium 4.15 sources (issue #1801). A class that extends one is still judged.
var bases = map[string]bool{
	"javax.baja.sys.BStruct": true, "javax.baja.alarm.ext.BOffnormalAlgorithm": true, "javax.baja.rdb.BRdbms": true,
	"javax.baja.schedule.BWeeklySchedule": true, "javax.baja.control.BControlPoint": true,
	"javax.baja.control.util.BOverride": true, "javax.baja.ui.BWidget": true,
}
