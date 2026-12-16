package widgetserial

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

func TestGolden(t *testing.T) { golden.RunMain(t, Main, 5) }
