package runtimelab

import (
	"fmt"
	"os"
	"path"
	"strings"
	"time"
)

// Knobs of the fake station (environment): FAKE_COALESCE=first|last|both (what the engine keeps of two queued posts,
// default first), FAKE_DEADLOCK=1 (a write to a component whose monitor is held never answers), FAKE_FAIL_TOOL=<tool>
// (that write is a tool error), FAKE_NO_QUEUE=1 (the engine is never busy).
func fakeCall(dir, tool string, a map[string]any, phase string) (res any, isErr bool) {
	if phase == "dry_run" {
		return map[string]any{"dry_run": true, "confirmation_token": "tok"}, false
	}
	str := func(k string) string { s, _ := a[k].(string); return s }
	switch tool {
	case "n4_connect":
		return map[string]any{"station_name": str("station")}, false
	case "n4_navigate":
		var kids []string
		withState(dir, func(st *fakeState) {
			for _, t := range st.Tree {
				if path.Dir(t) == strings.TrimPrefix(str("ord"), "station:|slot:") {
					kids = append(kids, t)
				}
			}
		})
		return map[string]any{"children": kids}, false
	case "n4_read_slots":
		return fakeRead(dir, str("ord")), false
	case "n4_read_audit":
		return fakeAudit(dir, str("target")), false
	}
	if os.Getenv("FAKE_FAIL_TOOL") == tool {
		return "the station refused", true
	}
	switch tool {
	case "n4_create_component":
		return fakeCreate(dir, str("parent_ord"), str("name")), false
	case "n4_rollback":
		return fakeRollback(dir, str("batch_id"), a["chain"] == true)
	case "n4_set_slot":
		return fakeSet(dir, str("ord"), str("slot"), a["value"])
	}
	return "unknown tool", true
}

func fakeCreate(dir, parent, name string) any {
	var id string
	withState(dir, func(st *fakeState) {
		st.Batches++
		id = fmt.Sprintf("B%d", st.Batches)
		p := strings.TrimPrefix(parent, "station:|slot:") + "/" + name
		st.Tree, st.BatchOf[id] = append(st.Tree, p), p
	})
	return map[string]any{"batch_id": id, "verdict": "verified"}
}

func fakeRollback(dir, id string, chain bool) (any, bool) {
	var res any = map[string]any{"verdict": "verified"}
	bad := false
	withState(dir, func(st *fakeState) {
		p, ok := st.BatchOf[id]
		if !ok {
			res, bad = "unknown or already rolled back batch", true
			return
		}
		for _, w := range st.Writes {
			if !chain && strings.HasPrefix(fmt.Sprint(w["ord"]), "station:|slot:"+p) {
				res, bad = "refused: later work under the component (use chain)", true
				return
			}
		}
		var keep []string
		for _, t := range st.Tree {
			if t != p {
				keep = append(keep, t)
			}
		}
		st.Tree = keep
		delete(st.BatchOf, id)
	})
	return res, bad
}

// held is true while the fake engine thread is busy with a hold.
func held(st *fakeState) bool { return nowMs() < st.HoldTill && os.Getenv("FAKE_NO_QUEUE") != "1" }

func fakeRead(dir, ord string) any {
	var slots []map[string]any
	withState(dir, func(st *fakeState) {
		if !held(st) && len(st.Queue) > 0 { // the engine ran what was queued
			vals := map[string][]int{"first": st.Queue[:1], "last": st.Queue[len(st.Queue)-1:], "both": st.Queue}
			mode := os.Getenv("FAKE_COALESCE")
			if mode == "" {
				mode = "first"
			}
			var got []string
			for _, v := range vals[mode] {
				got = append(got, fmt.Sprint(v))
			}
			if st.Slots["/RuntimeLab/LabCoalesce"] == nil {
				st.Slots["/RuntimeLab/LabCoalesce"] = map[string]any{}
			}
			st.Slots["/RuntimeLab/LabCoalesce"]["received"], st.Queue = strings.Join(got, ","), nil
		}
		for name, v := range st.Slots[strings.TrimPrefix(ord, "station:|slot:")] {
			slots = append(slots, map[string]any{"name": name, "type": "baja:String", "value": v})
		}
		if strings.HasSuffix(ord, "LabMonitorHold") {
			state := "idle"
			if held(st) {
				state = "holding"
			} else if st.HoldTill > 0 {
				state = "done"
			}
			slots = append(slots, map[string]any{"name": "state", "type": "baja:String", "value": state})
		}
	})
	return map[string]any{"ord": ord, "slots": slots}
}

func fakeAudit(dir, target string) any {
	var rows []map[string]any
	withState(dir, func(st *fakeState) {
		for _, w := range st.Writes {
			if strings.HasPrefix(fmt.Sprint(w["ord"]), target) && w["slot"] == "probe" {
				rows = append(rows, map[string]any{"slot": "probe", "value": w["value"], "user": w["user"]})
			}
		}
	})
	return map[string]any{"rows": rows}
}

// fakeSet applies a write with the behaviour of the lab components, sleeping where the real component would.
func fakeSet(dir, ord, slot string, value any) (any, bool) {
	key := strings.TrimPrefix(ord, "station:|slot:")
	var wait time.Duration
	hang := false
	withState(dir, func(st *fakeState) {
		if st.Slots[key] == nil {
			st.Slots[key] = map[string]any{}
		}
		c := st.Slots[key]
		st.Writes = append(st.Writes, map[string]any{"ord": ord, "slot": slot, "value": value,
			"user": os.Getenv("FAKE_USER")})
		switch {
		case strings.HasSuffix(key, "LabMonitorHold") && held(st) && slot != "trigger":
			hang = os.Getenv("FAKE_DEADLOCK") == "1"
			wait = time.Until(time.UnixMilli(st.HoldTill))
		case strings.HasSuffix(key, "LabMonitorHold") && slot == "trigger":
			ms, _ := c["holdMs"].(float64)
			st.HoldTill = nowMs() + int64(ms)
		case strings.HasSuffix(key, "LabCoalesce") && slot == "request":
			v, _ := value.(float64)
			switch {
			case v < 0:
				c["received"] = ""
			case held(st):
				st.Queue = append(st.Queue, int(v))
			default:
				c["received"] = fmt.Sprint(c["received"], v)
			}
		case strings.HasSuffix(key, "LabSlowChanged") && slot == "trigger":
			ms, _ := c["sleepMs"].(float64)
			wait, c["threads"] = time.Duration(ms)*time.Millisecond, "changed=FakeWeb-1"
		case strings.HasSuffix(key, "LabThreadProbe") && slot == "trigger":
			c["threads"] = "changed=FakeWeb-1;timer=FakeClock-1"
		}
		c[slot] = value
	})
	if hang {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(os.Stderr, "n4call: n4_set_slot: timeout waiting for tools/call")
		os.Exit(1)
	}
	time.Sleep(wait)
	return map[string]any{"verdict": "verified"}, false
}
