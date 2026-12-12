package writeops_test

// The station of the n4_alarm_ext_enable tests: alarm extensions holding an alarmEnable mask, and
// the AlarmService's enableToOffnormal and disableToOffnormal invoked through invokeAction.

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const (
	extA   = "station:|slot:/Drivers/Net/DevA/Temp/AlarmExt"
	extB   = "station:|slot:/Drivers/Net/DevB/Temp/AlarmExt"
	extC   = "station:|slot:/Drivers/Net/DevC/Temp/AlarmExt"
	extOut = "station:|slot:/Services/Other/AlarmExt" // outside the write scope
	svcOrd = "station:|slot:/Services/AlarmService"
)

// extStation holds each extension's alarmEnable mask; calls keeps every invokeAction arg. The
// station applies a call after lag reads of an extension (its job runs on a thread), or never (noApply).
type extStation struct {
	bits    map[string]int
	types   map[string]string
	calls   []string
	lag     int
	noApply bool
	pending []func()
	reads   int
}

func newExtStation() *extStation {
	return &extStation{bits: map[string]int{extA: 0xf, extB: 0xe, extC: 0x4, extOut: 0xf},
		types: map[string]string{extA: "alarm:AlarmExt", extB: "alarm:AlarmExt", extC: "alarm:AlarmExt", extOut: "alarm:AlarmExt"}}
}

func (s *extStation) LoadTree(ord string, _ int, _ box.LoadOptions) (*pyjson.Object, error) {
	if ord == svcOrd {
		return obj("", obj("h", "svc", "t", "alarm:AlarmService")), nil
	}
	bits, ok := s.bits[ord]
	if !ok {
		return nil, &box.Error{Kind: box.KindBox, Msg: "no such component: " + ord}
	}
	s.reads++
	if s.reads > s.lag {
		for _, apply := range s.pending {
			apply()
		}
		s.pending = nil
	}
	nodes := obj("", obj("h", "h:"+ord, "t", s.types[ord]))
	if bits != 0xf { // a slot at its default is not sent
		nodes.Set("alarmEnable", obj("t", "alarm:AlarmTransitionBits", "v", strconv.FormatInt(int64(bits), 16)))
	}
	return nodes, nil
}

func (s *extStation) SSC(key string, arg any) (any, error) {
	s.calls = append(s.calls, key+" "+pyjson.Repr(arg))
	a := arg.(*pyjson.Object)
	action := get(a, "a")
	slots := get(get(a, "b").(*pyjson.Object), "s").([]any)
	if !s.noApply {
		s.pending = append(s.pending, func() {
			for _, slot := range slots {
				ord := get(slot.(*pyjson.Object), "v").(string)
				if action == "enableToOffnormal" {
					s.bits[ord] |= 1
				} else {
					s.bits[ord] &^= 1
				}
			}
		})
	}
	return "station:|slot:/Services/JobService/BAlarmExtStatusJob", nil
}

// extTyped is an extStation that also answers the registry channel.
type extTyped struct{ *extStation }

// LoadTypes: only alarm:AlarmExt descends from alarm:AlarmSourceExt.
func (extTyped) LoadTypes(specs []string) (any, error) {
	out := obj()
	for _, spec := range specs {
		switch spec {
		case "alarm:AlarmExt":
			out.Set(spec, obj("p", "alarm:AlarmSourceExt", "c", []any{}))
		default:
			out.Set(spec, obj("c", []any{}))
		}
	}
	return out, nil
}

func (s *extStation) Sync(any) (any, error) { panic("alarm_ext_enable sends no sync op") }
func (s *extStation) ClearHandles()         {}
func (s *extStation) Close()                {}
