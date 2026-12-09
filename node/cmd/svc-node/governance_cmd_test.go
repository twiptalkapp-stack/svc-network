package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGovernanceValidateDisabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "governance.json")
	if err := os.WriteFile(path, []byte(`{"enabled":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdGovernance([]string{"validate", "--file", path}); err != nil {
		t.Fatalf("disabled template rejected: %v", err)
	}
}

func TestGovernanceValidateEnabledMissingParams(t *testing.T) {
	path := filepath.Join(t.TempDir(), "governance.json")
	if err := os.WriteFile(path, []byte(`{"enabled":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdGovernance([]string{"validate", "--file", path}); err == nil {
		t.Fatal("enabled config without parameters was accepted")
	}
}

func TestGovernanceRejectsUnknownSubcommand(t *testing.T) {
	if err := cmdGovernance([]string{"activate"}); err == nil {
		t.Fatal("unknown governance subcommand was accepted")
	}
}
