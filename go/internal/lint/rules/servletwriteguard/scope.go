package servletwriteguard

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// writeCalls are the calls that change a component: the one list both servlet rules use. The lint reads source
// text, not types, so a call is dropped only on evidence that it is not a BComponent write (retro
// kit-p1-security-guards Δ6); a call it cannot read stays a write.
var writeCalls = map[string]bool{"set": true, "setBoolean": true, "setDouble": true, "setFloat": true,
	"setInt": true, "setLong": true, "setRelTime": true, "setString": true, "add": true, "remove": true, "invoke": true,
	"rename": true, "setFlags": true, "reorder": true}

// minArgs: with fewer arguments it is another type's method (AtomicReference.set(v), List.add(v),
// Iterator.remove()). A generated property setter (setDouble(42.0)) takes one and stays a write.
var minArgs = map[string]int{"set": 2, "add": 2, "remove": 1, "rename": 2, "setFlags": 2, "reorder": 1}

// plainTypes are the types whose set, add and remove are not component writes.
var plainTypes = map[string]bool{
	"PreparedStatement": true, "CallableStatement": true, "List": true, "ArrayList": true, "LinkedList": true,
	"Vector": true, "Stack": true, "CopyOnWriteArrayList": true, "ListIterator": true, "Collection": true,
	"Set": true, "HashSet": true, "LinkedHashSet": true, "TreeSet": true, "SortedSet": true, "EnumSet": true,
	"CopyOnWriteArraySet": true, "Map": true, "HashMap": true, "LinkedHashMap": true, "TreeMap": true,
	"SortedMap": true, "ConcurrentMap": true, "ConcurrentHashMap": true, "WeakHashMap": true, "Hashtable": true,
	"EnumMap": true, "IdentityHashMap": true, "Queue": true, "Deque": true, "ArrayDeque": true,
	"PriorityQueue": true, "BlockingQueue": true, "LinkedBlockingQueue": true, "ConcurrentLinkedQueue": true,
	"AtomicReference": true, "AtomicInteger": true, "AtomicLong": true, "AtomicBoolean": true,
	"AtomicIntegerArray": true, "AtomicLongArray": true, "AtomicReferenceArray": true, "ThreadLocal": true,
	"Calendar": true, "GregorianCalendar": true, "BitSet": true, "AgentList": true,
}

var (
	// typeDecl: a declaration `Type name` followed by what ends a declarator (a local, a field, a parameter);
	// group 3 is the type, group 6 the name. A qualified type (java.util.List) counts by its last segment.
	typeDecl = regexp.MustCompile(`(^|[^A-Za-z0-9_$.])((?:[a-z][A-Za-z0-9_$]*\.)*)([A-Z][A-Za-z0-9_$]*)(<[^;=(){}]*>)?(\[\])*` +
		sp + `(` + ident + `)` + sp + `[=;,):]`)
	// numericArg: an integer literal, an index: never the slot of a slot write (JDBC setInt(1, v), List.set(0, x)).
	numericArg = regexp.MustCompile(`^-?[0-9][0-9_]*[LlFfDd]?$`)
)

// plainReceivers are the names this file declares only with a plainTypes type: a name also declared with any
// other type (in another method, say) is not one, since the lint does not tell the scopes apart.
func plainReceivers(lines []string) map[string]bool {
	plain, other := map[string]bool{"ArrayUtil": true}, map[string]bool{} // a utility class, not a component
	for _, ln := range lines {
		for _, g := range typeDecl.FindAllStringSubmatch(ln, -1) {
			if plainTypes[g[3]] {
				plain[g[6]] = true
			} else {
				other[g[6]] = true
			}
		}
	}
	for n := range other {
		delete(plain, n)
	}
	return plain
}

// write is one component write: the token of its name and the range of its receiver.
type write struct {
	at   int
	recv [2]int
}

// writesIn reads the writes of toks. An unqualified call writes this component: it counts only inside a method
// that takes the request, so that a generated slot setter is not a write of the servlet.
func writesIn(toks []javasrc.Token, plain map[string]bool, requests [][2]int) []write {
	var out []write
	for k := 2; k+1 < len(toks); k++ {
		name := toks[k].Text
		ref := toks[k-1].Text == ":" && toks[k-2].Text == ":" // t::remove
		if !writeCalls[name] || !ref && toks[k+1].Text != "(" {
			continue
		}
		recv := [2]int{k, k}
		switch {
		case ref:
			recv = [2]int{chainStart(toks, k-2), k - 2}
		case toks[k-1].Text == ".":
			recv = [2]int{chainStart(toks, k-1), k - 1}
		case !within(requests, k) || declaration(toks, k):
			continue
		}
		if !ref {
			args := linescan.ArgRanges(toks, k+1)
			if len(args) < minArgs[name] || name != "invoke" && len(args) >= 2 &&
				numericArg.MatchString(linescan.Render(toks[args[0][0]:args[0][1]])) {
				continue
			}
		}
		names := toks[recv[0]:recv[1]]
		if len(names) == 3 && names[0].Text == "this" {
			names = names[2:]
		}
		if len(names) == 1 && (plain[names[0].Text] || ref && plainTypes[names[0].Text]) {
			continue
		}
		out = append(out, write{at: k, recv: recv})
	}
	return out
}

func within(bodies [][2]int, k int) bool {
	for _, b := range bodies {
		if b[0] <= k && k < b[1] {
			return true
		}
	}
	return false
}

// declaration reports whether the name at k opens the declaration of a method, not a call.
func declaration(toks []javasrc.Token, k int) bool {
	end := linescan.CloseParen(toks, k+1) + 1
	return end < len(toks) && (toks[end].Text == "{" || toks[end].Text == "throws")
}

// chainStart is the first token of the expression that ends before end: names, dots and bracketed groups.
func chainStart(toks []javasrc.Token, end int) int {
	depth := 0
	for i := end; i > 0; i-- {
		switch t := toks[i-1]; {
		case t.Text == ")" || t.Text == "]":
			if depth == 0 && i < end && toks[i].Text != "." && toks[i].Text != "[" {
				return i // `if (x) y` or `(Type) y`: the expression starts at y
			}
			depth++
		case t.Text == "(" || t.Text == "[":
			if depth == 0 {
				return i
			}
			depth--
		case depth > 0 || t.Text == ".":
		case t.Kind == javasrc.TokPunct || i < end && toks[i].Kind != javasrc.TokPunct:
			return i // an operator, or a keyword before a name
		}
	}
	return 0
}
