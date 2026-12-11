//go:build !windows

package ledger

import (
	"os"
	"testing"
)

func assertRestoredFileSecure(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("restored file mode %04o, want 0600", info.Mode().Perm())
	}
}
