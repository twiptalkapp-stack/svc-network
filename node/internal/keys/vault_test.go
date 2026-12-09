package keys

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const testPassphrase = "correct horse battery staple"

func writePlain(t *testing.T, dir string) string {
	t.Helper()
	p := filepath.Join(dir, "priv_validator_key.json")
	if err := os.WriteFile(p, []byte(`{"address":"ABC","priv_key":{"value":"secret"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestVaultRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	vault := filepath.Join(dir, "priv_validator_key.json.enc")
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.json")
	if err := DecryptFile(vault, out, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(plain)
	got, _ := os.ReadFile(out)
	if !bytes.Equal(got, want) {
		t.Fatal("round trip mismatch")
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{vault, out} {
			fi, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != 0o600 {
				t.Fatalf("%s mode %04o, want 0600", filepath.Base(p), fi.Mode().Perm())
			}
		}
	}
}

func TestVaultRejectsWrongPassphrase(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	vault := filepath.Join(dir, "v.enc")
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	if err := DecryptFile(vault, filepath.Join(dir, "out"), []byte("wrong passphrase 123")); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
}

func TestVaultRejectsTamperedMetadata(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	vault := filepath.Join(dir, "v.enc")
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(vault)
	if err != nil {
		t.Fatal(err)
	}
	var v Vault
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	v.N = 16384
	b, _ = json.Marshal(v)
	if err := os.WriteFile(vault, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DecryptFile(vault, filepath.Join(dir, "out"), []byte(testPassphrase)); err == nil {
		t.Fatal("downgraded KDF parameters accepted")
	}
}

func TestVaultNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	vault := filepath.Join(dir, "v.enc")
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err == nil {
		t.Fatal("existing vault overwritten")
	}
}

func TestVaultRejectsShortPassphrase(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	if err := EncryptFile(plain, filepath.Join(dir, "v.enc"), []byte("short")); err == nil {
		t.Fatal("short passphrase accepted")
	}
}

func TestRequirePlaintextIfVault(t *testing.T) {
	dir := t.TempDir()
	plain := writePlain(t, dir)
	vault := filepath.Join(dir, "v.enc")
	if err := RequirePlaintextIfVault(vault, plain); err != nil {
		t.Fatalf("no vault should pass: %v", err)
	}
	if err := EncryptFile(plain, vault, []byte(testPassphrase)); err != nil {
		t.Fatal(err)
	}
	if err := RequirePlaintextIfVault(vault, plain); err != nil {
		t.Fatalf("plaintext present should pass: %v", err)
	}
	if err := os.Remove(plain); err != nil {
		t.Fatal(err)
	}
	if err := RequirePlaintextIfVault(vault, plain); err == nil {
		t.Fatal("missing plaintext with vault present was accepted")
	}
}
