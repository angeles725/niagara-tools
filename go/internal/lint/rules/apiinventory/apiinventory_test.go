package apiinventory

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1266), each with its own small deprecated lists under data/.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 6) }
