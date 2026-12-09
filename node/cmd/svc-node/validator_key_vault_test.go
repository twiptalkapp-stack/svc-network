package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
)

func writeTestValidatorKey(t *testing.T, dir string) home.Paths {
	t.Helper()
	paths := home.New(dir)
	if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	doc := `{"address":"ABC123","pub_key":{"type":"tendermint/PubKeyEd25519","value":"cHVibGlj"},"priv_key":{"type":"tendermint/PrivKeyEd25519","value":"c2VjcmV0"}}`
	if err := os.WriteFile(paths.ValidatorKeyFile(), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return paths
}

func TestLoadValidatorKeyPublicPlaintext(t *testing.T) {
	paths := writeTestValidatorKey(t, t.TempDir())
	doc, encrypted, err := loadValidatorKeyPublic(paths)
	if err != nil {
		t.Fatal(err)
	}
	if encrypted || doc.PubKey.Value != "cHVibGlj" || doc.Address != "ABC123" {
		t.Fatal("unexpected public fields")
	}
}

func TestLoadValidatorKeyPublicFromVault(t *testing.T) {
	paths := writeTestValidatorKey(t, t.TempDir())
	t.Setenv(validatorKeyPassEnv, "correct horse battery staple")
	if err := keys.EncryptFile(paths.ValidatorKeyFile(), paths.ValidatorKeyVaultFile(), []byte(os.Getenv(validatorKeyPassEnv))); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(paths.ValidatorKeyFile()); err != nil {
		t.Fatal(err)
	}
	doc, encrypted, err := loadValidatorKeyPublic(paths)
	if err != nil {
		t.Fatal(err)
	}
	if !encrypted || doc.PubKey.Value != "cHVibGlj" || doc.Address != "ABC123" {
		t.Fatal("unexpected public fields from vault")
	}
}

func TestLoadValidatorKeyPublicVaultRequiresPassphrase(t *testing.T) {
	paths := writeTestValidatorKey(t, t.TempDir())
	if err := keys.EncryptFile(paths.ValidatorKeyFile(), paths.ValidatorKeyVaultFile(), []byte("correct horse battery staple")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(paths.ValidatorKeyFile()); err != nil {
		t.Fatal(err)
	}
	t.Setenv(validatorKeyPassEnv, "")
	if _, _, err := loadValidatorKeyPublic(paths); err == nil {
		t.Fatal("vault read without passphrase was accepted")
	}
}

func TestKeyAtRestStates(t *testing.T) {
	dir := t.TempDir()
	paths := home.New(dir)
	if got := keyAtRest(paths); got != "missing" {
		t.Fatalf("got %q", got)
	}
	if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.ValidatorKeyFile(), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := keyAtRest(paths); got != "plaintext-json" {
		t.Fatalf("got %q", got)
	}
	if err := os.WriteFile(paths.ValidatorKeyVaultFile(), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := keyAtRest(paths); got != "plaintext-and-vault" {
		t.Fatalf("got %q", got)
	}
	if err := os.Remove(paths.ValidatorKeyFile()); err != nil {
		t.Fatal(err)
	}
	if got := keyAtRest(paths); got != "encrypted-vault" {
		t.Fatalf("got %q", got)
	}
}

func TestValidatorKeyVaultFileUnderConfig(t *testing.T) {
	paths := home.New("/tmp/example")
	want := filepath.Join("/tmp/example", "config", "priv_validator_key.json.enc")
	if paths.ValidatorKeyVaultFile() != want {
		t.Fatalf("got %s", paths.ValidatorKeyVaultFile())
	}
}
