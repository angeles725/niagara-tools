package webstaticstate

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// unsafe are the declared types whose instances are not safe for two threads: the java.util collections and their
// interfaces (the concurrent ones are absent), the java.text formats, Calendar and the string builders.
var unsafe = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`Set Map List Collection Queue Deque SortedSet NavigableSet SortedMap NavigableMap
		HashSet LinkedHashSet TreeSet EnumSet HashMap LinkedHashMap TreeMap EnumMap IdentityHashMap WeakHashMap
		ArrayList LinkedList ArrayDeque PriorityQueue
		SimpleDateFormat DateFormat NumberFormat DecimalFormat MessageFormat Calendar GregorianCalendar
		StringBuilder StringBuffer`) {
		unsafe[n] = true
	}
}

// shared reports whether a static final field of the declared type typ, with the initializer init, is a mutable object
// that two requests can race on.
func shared(typ string, init []javasrc.Token) bool {
	if strings.HasSuffix(typ, "]") {
		return false
	}
	if i := strings.IndexByte(typ, '<'); i >= 0 {
		typ = typ[:i]
	}
	if !unsafe[typ[strings.LastIndexByte(typ, '.')+1:]] {
		return false
	}
	for _, t := range init {
		if t.Kind != javasrc.TokIdent {
			continue
		}
		s := t.Text
		if strings.HasPrefix(s, "Concurrent") || strings.HasPrefix(s, "CopyOnWrite") || strings.HasPrefix(s, "synchronized") ||
			strings.HasPrefix(s, "unmodifiable") || strings.HasPrefix(s, "empty") || strings.HasPrefix(s, "singleton") ||
			s == "of" || s == "copyOf" || s == "asList" {
			return false
		}
	}
	return true
}
