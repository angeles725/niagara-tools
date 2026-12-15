package main

import "testing"

// The command is only the entry point of internal/templatedrift (tested there); this pins that it builds.
func TestMainIsDefined(t *testing.T) {
	_ = main
}
