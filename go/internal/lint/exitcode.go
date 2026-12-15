package lint

import "errors"

// ExitError is a Configure error that exits with its own code instead of 3: the rule needs data it cannot find and says
// so
// distinctly (lint-type-spec and lint-slot-name exit 4 for a missing type index, so a caller never reads it as an
// environment
// fault in the source, and never as a pass). Msg is printed verbatim on stderr, as any Configure error is.
type ExitError struct {
	Code int
	Msg  string
}

func (e *ExitError) Error() string { return e.Msg }

// ExitCode is the exit status of a Configure error: its ExitError code, else def.
func ExitCode(err error, def int) int {
	var ee *ExitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	return def
}
