package writeops

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

// SetSchedule is n4_set_schedule: the days given of the weekly schedule and the default output in
// one batch.
// Each part is one set op that replaces a whole subtree, so its inverse is one set op with the
// subtree as loaded: the rollback restores the previous schedule exactly.
var SetSchedule = plan.Impl{ScopeOrds: ordArg, Plan: schedulePlan, PlanWith: schedulePlanWith, Readback: scheduleReadback}

// scheduleState is a schedule loaded for a write: its handle, nodes, kind and decoded model.
type scheduleState struct {
	h     any
	nodes *pyjson.Object
	kind  *schedule.Kind
	model *pyjson.Object
	def   schedule.Defaults
	c     plan.Client // for read-only checks of what a request names (a referenced calendar)
}

// loadSchedule loads and decodes the schedule at ord (the station's type registry fills the
// slots it leaves out).
func loadSchedule(c plan.Client, ord string) (*scheduleState, error) {
	h, nodes, err := plan.Handle(c, ord, schedule.LoadDepth)
	if err != nil {
		return nil, err
	}
	tl, ok := c.(plan.TypeLoader)
	if !ok {
		return nil, plan.ToolError("this client cannot read the station's type registry, which n4_set_schedule needs")
	}
	def := func(typeSpec, name string) (*pyjson.Object, error) { return plan.DeclaredDefault(tl, typeSpec, name) }
	model, err := schedule.Read(nodes, def)
	if err != nil {
		return nil, plan.ToolError(ord + ": " + err.Error())
	}
	t, _ := box.Node(nodes, "").Get("t")
	return &scheduleState{h, nodes, schedule.KindOf(pyjson.Str(t)), model, def, c}, nil
}

// schedulePart is one planned part: its op and inverse (each one op or a list), what the
// read-back expects under key, and a note.
type schedulePart struct {
	op, inverse any
	undoes      []int  // per inverse op, the op of this part it undoes; nil: the one at its own index
	target      string // the ORD of the component the op is sent to, below the schedule
	key         string
	want        any
	note        string
}

// scheduleParts are the planners of each argument, in plan order.
var scheduleParts = []func(s *scheduleState, args *pyjson.Object, f *schedule.Faults) []schedulePart{
	weeklyParts, defaultOutputPart, eventParts, datesPart, timesPart,
}

func schedulePlan(c plan.Client, args *pyjson.Object) (*plan.Planned, error) {
	ordText := str(args, "ord")
	s, err := loadSchedule(c, ordText)
	if err != nil {
		return nil, unreadSchedule(ordText, args, err) // schedule_precheck.go
	}
	var faults schedule.Faults
	var parts []schedulePart
	for _, planner := range scheduleParts {
		parts = append(parts, planner(s, args, &faults)...)
	}
	weekNotes := weekRange(s, args, &faults) // schedule_weeks.go: values 13 to 15 against the station's range
	if len(parts) == 0 && len(faults) == 0 {
		faults = append(faults, "nothing to set: give weekly, default_output, add_special_event, remove_special_event, "+
			"add_date, remove_date or times")
	}
	if err := faults.Err(); err != nil {
		return nil, plan.ToolError(err.Error())
	}
	p := &plan.Planned{Targets: pyjson.NewObject()}
	p.Targets.Set(ordText, s.h)
	want := pyjson.NewObject()
	for _, part := range parts {
		ops, inverse := opsOf(part.op), opsOf(part.inverse) // a part sends one op or several
		if len(ops) == 0 {
			continue
		}
		if h, _ := ops[0].(*pyjson.Object).Get("h"); part.target != "" {
			p.Targets.Set(ordText+"/"+part.target, h)
		}
		for i := range inverse {
			at := i
			if part.undoes != nil {
				at = part.undoes[i]
			}
			p.Undoes = append(p.Undoes, len(p.Ops)+at)
		}
		p.Ops, p.Inverse = append(p.Ops, ops...), append(p.Inverse, inverse...)
		if part.note != "" {
			p.Notes = append(p.Notes, part.note)
		}
		putWant(want, part.key, part.want)
	}
	p.Data = want
	addNotes(p, weekNotes...)
	if err := importedGuard(s, args, p); err != nil { // schedule_imported.go
		return nil, err
	}
	if err := staleGuard(s, args, p); err != nil { // schedule_stale.go
		return nil, err
	}
	if err := settleGuard(s, args, p); err != nil { // schedule_settle.go
		return nil, err
	}
	return p, nil
}

// weeklyParts replaces the day subtree of each day given (and only those).
func weeklyParts(s *scheduleState, args *pyjson.Object, f *schedule.Faults) []schedulePart {
	raw, given := args.Get("weekly")
	if !given {
		return nil
	}
	if !s.kind.Weekly {
		*f = append(*f, "weekly: a "+s.kind.Name+" schedule has no weekly schedule")
		return nil
	}
	arg, ok := raw.(*pyjson.Object)
	if !ok {
		*f = append(*f, "weekly: must be an object {day: [{start, end, value}]}")
		return nil
	}
	facets, _ := s.model.Get("facets")
	before := len(*f)
	days := schedule.Weekly(arg, s.kind, pyjson.Str(facets), f)
	if len(*f) > before { // nothing is encoded from a request with faults
		return nil
	}
	var parts []schedulePart
	for _, day := range schedule.Days {
		ranges, ok := days[day]
		if !ok {
			continue
		}
		daily := "schedule/week/" + day
		h, _ := box.Node(s.nodes, daily).Get("h")
		views := []any{}
		for _, r := range ranges {
			views = append(views, schedule.View(s.kind, r))
		}
		parts = append(parts, schedulePart{
			op:      setOp(h, "day", schedule.DayBody(s.kind, ranges)),
			inverse: setOp(h, "day", schedule.Strip(box.Node(s.nodes, daily+"/day"))),
			target:  daily, key: "weekly." + day, want: views,
			note: "replaces " + day + " (" + itoa(len(ranges)) + " range(s)); the days not given keep their ranges"})
	}
	return parts
}

func itoa(n int) string { return strconv.Itoa(n) }
