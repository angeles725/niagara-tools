package runtimelab

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// fakeState is the station the fake n4call talks to, shared by every session through $FAKE_DIR/state.json.
type fakeState struct {
	Tree     []string                  `json:"tree"`
	Slots    map[string]map[string]any `json:"slots"`
	HoldTill int64                     `json:"hold_till"` // unix ms until which the engine thread is busy
	Queue    []int                     `json:"queue"`
	Writes   []map[string]any          `json:"writes"`
	Batches  int                       `json:"batches"`
	BatchOf  map[string]string         `json:"batch_of"` // batch id -> created path
}

func fakeN4call(args []string) int {
	dir := os.Getenv("FAKE_DIR")
	var calls string
	os.Setenv("FAKE_USER", "MCP_N4")
	for i := 0; i < len(args); i++ {
		if args[i] == "--calls" {
			calls = args[i+1]
		}
		if args[i] == "--" {
			f, _ := os.OpenFile(filepath.Join(dir, "server.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			fmt.Fprintln(f, strings.Join(args, " "))
			f.Close()
			for j := i; j < len(args)-1; j++ {
				if args[j] == "--credential-env" {
					os.Setenv("FAKE_USER", args[j+1])
				}
			}
			break
		}
	}
	in, err := os.Open(calls)
	if err != nil {
		return 2
	}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		var c struct {
			Tool  string
			Args  map[string]any
			Write bool
		}
		json.Unmarshal(sc.Bytes(), &c)
		phases := []string{"read"}
		if c.Write {
			phases = []string{"dry_run", "execute"}
		}
		for _, ph := range phases {
			res, isErr := fakeCall(dir, c.Tool, c.Args, ph)
			out, _ := json.Marshal(map[string]any{"tool": c.Tool, "phase": ph, "error": isErr, "result": res})
			fmt.Println(string(out))
			if isErr {
				return 1
			}
		}
	}
	return 0
}

// withState loads the state under a file lock, runs f and stores the state back.
func withState(dir string, f func(*fakeState)) {
	lock, _ := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	defer lock.Close()
	syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	st := &fakeState{Slots: map[string]map[string]any{}, BatchOf: map[string]string{}}
	if data, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		json.Unmarshal(data, st)
	}
	f(st)
	data, _ := json.Marshal(st)
	os.WriteFile(filepath.Join(dir, "state.json"), data, 0o600)
}

func nowMs() int64 { return time.Now().UnixMilli() }
