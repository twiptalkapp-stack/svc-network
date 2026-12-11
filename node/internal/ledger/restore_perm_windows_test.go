//go:build windows

package ledger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

func assertRestoredFileSecure(t *testing.T, path string) {
	t.Helper()
	if err := securefile.VerifyRestricted(path); err != nil {
		t.Fatalf("restored file is not owner-only: %v", err)
	}
}

func TestMigrateAndRestoreWindowsFilesUseOwnerOnlyACL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, v1StateJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := MigrateStateFile(path, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{res.Backup, res.Output} {
		assertRestoredFileSecure(t, p)
	}
	out := filepath.Join(dir, "restored.json")
	restored, err := RestoreStateFile(res.Backup, out)
	if err != nil {
		t.Fatal(err)
	}
	assertRestoredFileSecure(t, restored.Output)
}
