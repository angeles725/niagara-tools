package writeops

import "time"

// SetStateReadWait sets the pause between the state read-back's reads and returns the restore.
func SetStateReadWait(d time.Duration) func() {
	old := stateReadWait
	stateReadWait = d
	return func() { stateReadWait = old }
}

// SetStateNow sets the clock the read-back compares overrideExpiration with and returns the restore.
func SetStateNow(f func() time.Time) func() {
	old := stateNow
	stateNow = f
	return func() { stateNow = old }
}

// SetStateReadBudget sets how long the state read-back keeps re-reading and returns the restore.
func SetStateReadBudget(d time.Duration) func() {
	old := stateReadBudget
	stateReadBudget = d
	return func() { stateReadBudget = old }
}

// StateReadBudget is how long the state read-back keeps re-reading.
func StateReadBudget() time.Duration { return stateReadBudget }
