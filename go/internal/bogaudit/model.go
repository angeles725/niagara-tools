package bogaudit

// slot is a value property written as <p n=... v=... f=.../>; hasV false is Python's None value.
type slot struct {
	typ, value, flags string
	hasV              bool
}

// comp is a component: a <p> start tag with an h= attribute (the python scanner skipped one written as
// an empty-element tag, so a link from it read as an orphan and a defaulted sibling as absent).
type comp struct {
	name, handle, typ, module, path string
	slots, nested                   omap[slot]   // nested: a value written inside a composite child, keyed "composite/name"
	actions                         omap[string] // <a n=... f=.../>: action -> bog flags
	hasFallback, writable           bool
}

// link is one b:Link: the handle of the component holding it (ok false: none) and its three children.
// "" is Python's None for the children (an empty value was never recorded).
type link struct {
	container            string
	hasContainer         bool
	nestedTarget         bool // a composite, not the component itself, contains this link
	srcH, srcSlot, tgtSl string
	conv                 string // a ConversionLink's converter, as its simple type ("StatusNumericToDouble")
}

// graph is what the scan of the bog builds: components by handle (dict order), the count of each handle
// and every link in document order.
type graph struct {
	comps        omap[*comp]
	counts       omap[int]
	links        []link
	savedActions map[actionTarget]bool // direct action flag overrides, for CHECK25 only
}

func (g *graph) comp(h string) *comp { c, _ := g.comps.get(h); return c }
