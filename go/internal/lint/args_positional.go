package lint

import (
	"errors"
	"os"
)

// operandCount is the fewest operands sp takes: its root, after its file when it has one.
func (sp Spec) operandCount() int {
	if sp.FileOperand != "" {
		return 2
	}
	return 1
}

// withOperands sets a.File and a.Roots from the operands, each of which must exist.
func (a Args) withOperands(sp Spec, name string, operands []string) (Args, error) {
	if sp.FileOperand != "" {
		if st, err := os.Stat(operands[0]); err != nil || !st.Mode().IsRegular() {
			return Args{}, errors.New(name + ": " + sp.FileOperand + " not found: " + operands[0] + "\n")
		}
		a.File, operands = operands[0], operands[1:]
	}
	a.Roots = operands
	if err := checkRoots(name, a.Roots, sp.FileRoot); err != nil {
		return Args{}, err
	}
	return a, nil
}
