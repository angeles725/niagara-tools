package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

// defaultOutputPart sets the default output (null: the type default with a null status).
func defaultOutputPart(s *scheduleState, args *pyjson.Object, f *schedule.Faults) []schedulePart {
	value, given := args.Get("default_output")
	if !given {
		return nil
	}
	if s.kind.ValueType == "" {
		*f = append(*f, "default_output: a "+s.kind.Name+" schedule has no default output")
		return nil
	}
	facets, _ := s.model.Get("facets")
	if msg := schedule.CheckValue(s.kind, pyjson.Str(facets), value, true); msg != "" {
		*f = append(*f, "default_output: "+msg)
		return nil
	}
	old, err := previousSlot(s, "defaultOutput")
	if err != nil {
		*f = append(*f, "default_output: "+err.Error())
		return nil
	}
	return []schedulePart{{op: setOp(s.h, "defaultOutput", schedule.StatusBody(s.kind, value)),
		inverse: setOp(s.h, "defaultOutput", old), key: "default_output", want: schedule.StatusView(s.kind, value)}}
}

// previousSlot is the body that restores slot of the schedule: as loaded, or its declared
// default when the station left it out (it held that default; loadSchedule's schedule.Read has
// already refused a left-out slot the type registry does not describe).
func previousSlot(s *scheduleState, slot string) (*pyjson.Object, error) {
	if n := box.Node(s.nodes, slot); n != nil {
		return schedule.Strip(n), nil
	}
	d, err := s.def(s.kind.Type, slot)
	if err != nil {
		return nil, err
	}
	return schedule.Strip(d), nil
}
