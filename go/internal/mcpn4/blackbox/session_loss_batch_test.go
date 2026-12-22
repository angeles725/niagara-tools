package blackbox

// A session lost in the middle of a write: the reply names the journaled batch, what was sent and
// its inverse, next to the reconnect note, and no operation is sent twice (#1783).

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// loseOp2 makes the station refuse the second sync op with the lost-session reply; it returns
// the sync ops that reached the station.
func loseOp2(r *Rig, then func(*boxstation.Station)) *int {
	ops := 0
	r.Station.SetFaults(boxstation.Faults{Refuse: func(st *boxstation.Station, key string, _ map[string]any) error {
		if key != "syncTo" {
			return nil
		}
		if ops++; ops != 2 {
			return nil
		}
		then(st)
		return errors.New(stationLost)
	}})
	return &ops
}

func TestASessionLostOnOperation2NamesTheBatchAndItsInverse(t *testing.T) {
	t.Parallel()
	for name, down := range map[string]bool{"reconnected": false, "reconnect_failed": true} {
		t.Run(name, func(t *testing.T) {
			r, a, _ := batchRig(t)
			args := Args{"writes": threeWrites()}
			plan := r.Srv.Dry("n4_set_slot", args)
			ops := loseOp2(r, func(st *boxstation.Station) {
				if down {
					st.Password = "changed" // the reconnect's login is refused
				}
			})
			text := r.Srv.Err("n4_set_slot", Execute(args, plan["confirmation_token"]))
			note := "reconnected with the last n4_connect; the execution is not retried"
			if down {
				note = "reconnecting with the last n4_connect failed"
			}
			journal := r.Srv.OK("n4_list_batches", Args{})
			batches := objects(journal["batches"])
			if len(batches) != 1 {
				t.Fatalf("batches = %v", journal)
			}
			id, _ := batches[0]["batch_id"].(string)
			for _, part := range []string{"Could not find Server Session", note, "batch " + id + " is in-doubt",
				"op 2 of 3 failed: op 1 was sent", "Inverse of the sent ops: [", a.Handle} {
				if id == "" || !strings.Contains(text, part) {
					t.Errorf("missing %q: %s", part, text)
				}
			}
			if *ops != 2 {
				t.Errorf("%d sync ops reached the station, want 2: none sent twice", *ops)
			}
		})
	}
}
