package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// TestCommand: the launcher name go-tool.sh builds (./cmd/n4call, #1501) is the bench client: no arguments is its
// usage error, exit 2, naming --calls.
func TestCommand(t *testing.T) {
	var o, e bytes.Buffer
	code := command(nil, cli.Stdio{Out: &o, Err: &e})
	if code != 2 || !strings.Contains(e.String(), "--calls") || o.Len() != 0 {
		t.Errorf("exit %d out %q err %q; want 2, no stdout, usage naming --calls", code, o.String(), e.String())
	}
}
