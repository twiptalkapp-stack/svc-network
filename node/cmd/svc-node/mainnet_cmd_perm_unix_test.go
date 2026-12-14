//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMainnetAuthorizationStatementFileIsOwnerOnly(t *testing.T) {
	out := filepath.Join(t.TempDir(), "statement.txt")
	if _, err := runStatement(t, "--manifest", filepath.Join("testdata", "authorization-manifest.json"), "--out", out); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("statement file mode = %o, want 600", perm)
	}
}
