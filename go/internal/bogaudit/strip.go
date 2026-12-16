package bogaudit

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// The status-strip checks CHECK25 and CHECK26 (issue #1271, corpus B1468 §1468.2, §1468.3): a link from a status value to a plain number or
// boolean runs a converter that tests only for null, so a source that is down, stale, disabled or in fault delivers its last value as if it were
// good and its status bits do not reach the target; a math, logic or switch object with the default propagateFlags then outputs an ok status
// computed from the remaining inputs. Both read the file only and never fail the run.

const stripAdvice = "status bits are dropped here: set propagateFlags or keep the status type end to end"

var (
	// stripConverter is a converter that unwraps a status value into a plain one: Status<X>To<plain>, not Status<X>ToStatus<Y>.
	stripConverter = regexp.MustCompile(`^Status(Numeric|Boolean|Enum)To([A-Z]\w*)$`)
	// kitLogic are the kitControl math, logic and switch objects whose propagateFlags decides the status of their output.
	kitLogic = regexp.MustCompile(`^(Add|Subtract|Multiply|Divide|Average|Maximum|Minimum|Negative|Power|SquareRoot|AbsValue|Modulus|` +
		`And|Or|Xor|Not|Equal|NotEqual|GreaterThan|GreaterThanEqual|LessThan|LessThanEqual|NumericSwitch|BooleanSwitch|EnumSwitch)$`)
	pointType = regexp.MustCompile(`(Point|Writable)$`)
)

// stripsStatus reports whether converter conv drops the status of its source.
func stripsStatus(conv string) bool {
	m := stripConverter.FindStringSubmatch(conv)
	return m != nil && !strings.HasPrefix(m[2], "Status")
}

// srcName writes a link source as "<path>.<slot>", or "h:<handle>.<slot>" when no component has the handle.
func (a *audit) srcName(l link) string {
	if c := a.g.comp(l.srcH); c != nil {
		return c.path + "." + none(l.srcSlot)
	}
	return "h:" + l.srcH + "." + none(l.srcSlot)
}

type actionTarget struct{ handle, name string }

// A saved flag override is positive evidence, not an inventory of the class's actions.
// CHECK2 uses the scanner's nearest component, which also sees nested markers. Here
// the XML parent itself must be the component named by the link.
func (g *graph) recordAction(parent, e xmlsrc.Element) {
	h, name := attr(parent, "h"), attr(e, "n")
	_, flags := e.Attr("f")
	if parent.Name != "p" || h == "" || name == "" || !e.Empty || !flags || attr(e, "t") != "" {
		return
	}
	if g.savedActions == nil {
		g.savedActions = make(map[actionTarget]bool)
	}
	g.savedActions[actionTarget{h, name}] = true
}

// CHECK10 already reports duplicate handles. Do not attribute an action path
// to whichever component happened to be the last one saved under that handle.
func (g *graph) actionEdge(l link) bool {
	sources, _ := g.counts.get(l.srcH)
	targets, _ := g.counts.get(l.container)
	return !l.nestedTarget && sources == 1 && targets == 1
}

// statusStrip is CHECK25: a stripping link into a writable input or saved action,
// or one hop upstream. Multiple destinations still yield only one warning per link.
func (a *audit) statusStrip() {
	feeds := map[string]bool{}
	feedsAction := map[string]bool{}
	for _, l := range a.g.links {
		if c := a.g.comp(l.container); c != nil && c.writable && l.srcH != "" {
			feeds[l.srcH] = true
		}
		if a.g.savedActions[actionTarget{l.container, l.tgtSl}] && a.g.actionEdge(l) {
			feedsAction[l.srcH] = true
		}
	}
	for _, l := range a.g.links {
		c := a.g.comp(l.container)
		if c == nil || !stripsStatus(l.conv) || l.srcH == "" {
			continue
		}
		action := a.g.savedActions[actionTarget{l.container, l.tgtSl}] || feedsAction[c.handle]
		if c.writable && strings.HasPrefix(l.tgtSl, "in") || feeds[c.handle] || (action && a.g.actionEdge(l)) {
			a.emit("CHECK25", "WARN", c.path, "link "+a.srcName(l)+" -> "+none(l.tgtSl)+" through "+l.conv+": "+stripAdvice)
		}
	}
}

// propagateDefault is CHECK26: a link from a point or a proxy point into a kitControl math, logic or switch object that does not save
// propagateFlags (a slot absent from the file is at its default).
func (a *audit) propagateDefault() {
	for _, l := range a.g.links {
		c, src := a.g.comp(l.container), a.g.comp(l.srcH)
		if c == nil || src == nil || c.module != "kitControl" || !kitLogic.MatchString(c.simpleType()) || !pointType.MatchString(src.simpleType()) {
			continue
		}
		if _, saved := c.value("propagateFlags"); !saved {
			a.emit("CHECK26", "WARN", c.path, "link "+a.srcName(l)+" -> "+none(l.tgtSl)+" into kitControl "+c.simpleType()+
				" with propagateFlags at its default: "+stripAdvice)
		}
	}
}
