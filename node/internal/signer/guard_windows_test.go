//go:build windows

package signer

import (
	"path/filepath"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

func TestGuardWindowsStateAndLockUseOwnerOnlyACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "signer-state.json")
	g, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, path + ".lock"} {
		if err := securefile.VerifyRestricted(p); err != nil {
			t.Fatalf("%s: %v", filepath.Base(p), err)
		}
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
}
