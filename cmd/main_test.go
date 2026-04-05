package main

import "testing"

func TestSetupLogger(t *testing.T) {
	logger := setupLogger(EnvLocal)
	if logger == nil {
		t.Fatalf("expected logger")
	}
}
