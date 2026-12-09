package keys

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSaveNewAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alice.json")
	kf, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveNew(path, kf); err != nil {
		t.Fatal(err)
	}
	if err := SaveNew(path, kf); err == nil {
		t.Fatal("SaveNew overwrote an existing key file")
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != kf.Address || got.PublicKey != kf.PublicKey || got.PrivateKey != kf.PrivateKey {
		t.Fatal("loaded key differs from the generated key")
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("key mode %04o", st.Mode().Perm())
		}
	}
}

func TestLoadRejectsPermissiveMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not available on Windows")
	}
	path := filepath.Join(t.TempDir(), "alice.json")
	kf, _ := Generate()
	if err := SaveNew(path, kf); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("group/other-readable key was accepted")
	}
}

func TestLoadRejectsAddressMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alice.json")
	kf, _ := Generate()
	kf.Address = "svc" + strings.Repeat("0", 40)
	if err := SaveNew(path, kf); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("key file with a mismatched address was accepted")
	}
}

func TestLoadRejectsTrailingData(t *testing.T) {
	kf, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "key.json")
	if err := SaveNew(path, kf); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, []byte(" trailing")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("trailing data was accepted")
	}
}
