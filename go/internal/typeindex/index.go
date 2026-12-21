// Package typeindex is the version-keyed index of an install's types and slots (issue #1557). It holds facts only:
// the module:Type -> class map of every module.xml, and per class its superclass and its property, action and topic
// slots with the value type, the flags and the @NiagaraProperty default where known. Tridium text (descriptions,
// source) never enters it, and the file lives in a cache directory outside any repository (store.go).
// cmd/type-index builds it from an install (build.go); lint-type-spec and lint-slot-name read it. The unit of slot truth is the
// bajadoc (<property>, <action>, <topic> of a class); the docSource annotations add the default literals and the
// slots of a class that has no bajadoc. The lexicon key names of every module sit beside them (lexicon.go).
package typeindex

import "sort"

// Slot kinds.
const (
	Property = "property"
	Action   = "action"
	Topic    = "topic"
)

// Slot is one frozen slot of a class: its kind, the class of its value (a property's type, an action's argument, a
// topic's event; a simple source name when only docSource knows it) and the @NiagaraProperty/@NiagaraAction default
// literal as written. Flags are the letters of javax.baja.sys.Flags: "-" when the source states the slot has
// none, "" when it states nothing (unknown, or an index built before flags were recorded).
type Slot struct {
	Kind    string `json:"kind"`
	Type    string `json:"type,omitempty"`
	Default string `json:"default,omitempty"`
	Flags   string `json:"flags,omitempty"`
}

// Class is one class: its superclass (empty at the root) and the slots it declares itself.
type Class struct {
	Super string          `json:"super,omitempty"`
	Slots map[string]Slot `json:"slots,omitempty"`
}

// Module is what module.xml says about a module: the vendor, the vendorVersion, the runtime profile and the
// dependencies with their minimum versions.
type Module struct {
	Vendor  string            `json:"vendor,omitempty"`
	Version string            `json:"version,omitempty"`
	Profile string            `json:"profile,omitempty"`
	Depends map[string]string `json:"depends,omitempty"`
}

// Index is one install's index.
type Index struct {
	Version string `json:"version"`
	// Flags says the builder of the index recorded slot flags.
	Flags   bool              `json:"flags,omitempty"`
	Modules map[string]Module `json:"modules"`
	Types   map[string]string `json:"types"`
	Classes map[string]Class  `json:"classes"`
	// Lexicon is each module's lexicon key names, sorted (the root lexicon of its jars; never a value).
	Lexicon map[string][]string `json:"lexicon,omitempty"`
}

// Class is the class a module:Type spec registers.
func (x *Index) Class(spec string) (string, bool) {
	c, ok := x.Types[spec]
	return c, ok
}

// HasModule says whether the install has a module of that name.
func (x *Index) HasModule(name string) bool {
	_, ok := x.Modules[name]
	return ok
}

// Result is what a slot lookup concluded.
type Result int

const (
	Found   Result = iota // the slot is declared on the class or a superclass
	Missing               // the whole superclass chain is indexed and none declares it
	Unknown               // the class, or a link of its chain, is not indexed: nothing can be said
)

// chain is the class and its superclasses, nearest first, and whether every link was indexed up to a root.
func (x *Index) chain(class string) (names []string, complete bool) {
	seen := map[string]bool{}
	for class != "" && class != "java.lang.Object" {
		c, ok := x.Classes[class]
		if !ok || seen[class] {
			return names, false
		}
		seen[class] = true
		names = append(names, class)
		class = c.Super
	}
	return names, len(names) > 0
}

// Slot finds the slot name on class or a superclass and says which class declares it. Missing is returned only when
// every class of the chain is indexed, so a class the index does not know is never reported as lacking a slot.
func (x *Index) Slot(class, name string) (Slot, string, Result) {
	names, complete := x.chain(class)
	for _, n := range names {
		if s, ok := x.Classes[n].Slots[name]; ok {
			return s, n, Found
		}
	}
	if !complete {
		return Slot{}, "", Unknown
	}
	return Slot{}, "", Missing
}

// Extends says whether class is ancestor or has it among its superclasses (every link of the chain indexed up to it).
func (x *Index) Extends(class, ancestor string) bool {
	names, _ := x.chain(class)
	for _, n := range names {
		if n == ancestor {
			return true
		}
	}
	return false
}

// Named is a slot with its name and the class that declares it.
type Named struct {
	Slot
	Name  string
	Class string
}

// SlotsOf lists the slots of class and its superclasses, nearest class first and by name inside a class; kind limits
// it to one kind ("" is every kind). A name a subclass redeclares is listed once, at the nearest class.
func (x *Index) SlotsOf(class, kind string) []Named {
	names, _ := x.chain(class)
	var out []Named
	seen := map[string]bool{}
	for _, n := range names {
		var own []string
		for name := range x.Classes[n].Slots {
			own = append(own, name)
		}
		sort.Strings(own)
		for _, name := range own {
			if s := x.Classes[n].Slots[name]; !seen[name] && (kind == "" || s.Kind == kind) {
				out = append(out, Named{Slot: s, Name: name, Class: n})
			}
			seen[name] = true
		}
	}
	return out
}
