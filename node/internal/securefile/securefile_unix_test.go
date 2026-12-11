//go:build !windows

package securefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyRestrictedRejectsGroupAccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("state"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRestricted(path); err == nil {
		t.Fatal("group-readable file was accepted")
	}
}
