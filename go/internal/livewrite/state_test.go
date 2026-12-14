package livewrite

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: the fixture run is good only when it executed at least one write and every executed write read back verified.
func TestFixtureVerdict(t *testing.T) {
	for _, c := range []struct {
		name, text string
		made       int
		ok         bool
	}{
		{"verified", `{"phase":"read"}` + "\n" + `{"phase":"execute","result":{"verdict":"verified"}}` + "\n", 1, true},
		{"mismatch", `{"phase":"execute","result":{"verdict":"mismatch"}}` + "\n", 1, false},
		{"none executed", `{"phase":"dry_run"}` + "\n", 0, false},
		{"empty", "", 0, false},
		{"not JSON", "oops\n", 0, false},
		{"one bad of two", `{"phase":"execute","result":{"verdict":"verified"}}` + "\n" + `{"phase":"execute","result":"x"}` + "\n", 2, false},
	} {
		if made, ok := fixtureVerdict(write(t, c.text)); made != c.made || ok != c.ok {
			t.Errorf("%s: got %d, %v; want %d, %v", c.name, made, ok, c.made, c.ok)
		}
	}
}

func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Rule: the batches to roll back are the executed ones that came back with a batch id, in the order they were made.
func TestExecutedBatches(t *testing.T) {
	text := `{"tool":"n4_connect","phase":"read","result":{}}` + "\n" +
		`{"tool":"n4_create_component","phase":"execute","result":{"batch_id":"B1"}}` + "\n" +
		`{"tool":"n4_set_slot","phase":"execute","result":{"batch_id":""}}` + "\n" +
		`{"tool":"n4_create_link","phase":"execute","result":{"batch_id":"B3"}}` + "\n" +
		`{"tool":"n4_create_link","phase":"dry_run","result":{"batch_id":"B9"}}` + "\n"
	got := executedBatches(write(t, text))
	if len(got) != 2 || got[0] != (batch{"n4_create_component", "B1"}) || got[1] != (batch{"n4_create_link", "B3"}) {
		t.Errorf("got %+v", got)
	}
}

// Rule: a rollback counts only when its execute phase answered with error false; the last such answer decides.
func TestRolledBack(t *testing.T) {
	for text, want := range map[string]bool{
		`{"tool":"n4_rollback","phase":"execute","error":false}` + "\n": true,
		`{"tool":"n4_rollback","phase":"execute","error":true}` + "\n":  false,
		`{"tool":"n4_rollback","phase":"dry_run","error":false}` + "\n": false,
		"": false,
		`{"tool":"n4_rollback","phase":"execute","error":false}` + "\n" + `{"tool":"n4_rollback","phase":"execute","error":true}` + "\n": false,
	} {
		if got := rolledBack(write(t, text)); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

// Rule: the state of a snapshot has its keys sorted, drops the ignored keys at every depth and keeps the numbers as written.
func TestDropRemovesTheIgnoredKeysAtEveryDepth(t *testing.T) {
	v, _ := decode([]byte(`{"links":[{"elapsed_ms":5,"a":1.50}],"elapsed_ms":9,"z":{"elapsed_ms":1,"k":"v"}}`))
	if got := line(drop(v, []string{"elapsed_ms"})); got != `{"links":[{"a":1.50}],"z":{"k":"v"}}` {
		t.Errorf("got %s", got)
	}
}
