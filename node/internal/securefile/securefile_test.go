package securefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRestrictThenVerify(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("state"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Restrict(path); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRestricted(path); err != nil {
		t.Fatal(err)
	}
}
