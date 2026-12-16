package widgetchecks

import (
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
	"testing"
)

func TestGolden(t *testing.T) { golden.RunMain(t, Main, 6) }
