package writeops

import "time"

// SetStateReadWait sets the pause between the state read-back's reads and returns the restore.
func SetStateReadWait(d time.Duration) func() {
	old := stateReadWait
	stateReadWait = d
	return func() { stateReadWait = old }
}
