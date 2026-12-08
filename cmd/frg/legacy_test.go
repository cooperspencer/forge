package main

import (
	"os"
	"testing"
)

func TestLegacyEnv(t *testing.T) {
	t.Setenv("FORGE_NAME", "old")
	t.Setenv("FORGE_DATA_DIR", "/old")
	t.Setenv("FRG_DATA_DIR", "/new")
	t.Setenv("FRG_NAME", "")
	legacyVars = nil
	legacyEnv()
	if got := os.Getenv("FRG_NAME"); got != "old" {
		t.Errorf("FRG_NAME = %q, want the FORGE_NAME value", got)
	}
	if got := os.Getenv("FRG_DATA_DIR"); got != "/new" {
		t.Errorf("FRG_DATA_DIR = %q, want FRG_* to win", got)
	}
	if len(legacyVars) != 2 {
		t.Errorf("legacyVars = %v", legacyVars)
	}
}
