package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeConsensusKey(t *testing.T, dir string, priv ed25519.PrivateKey, mode os.FileMode) string {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	sum := sha256.Sum256(pub)
	doc := map[string]any{
		"address": strings.ToUpper(hex.EncodeToString(sum[:20])),
		"pub_key": map[string]string{
			"type":  "tendermint/PubKeyEd25519",
			"value": base64.StdEncoding.EncodeToString(pub),
		},
		"priv_key": map[string]string{
			"type":  "tendermint/PrivKeyEd25519",
			"value": base64.StdEncoding.EncodeToString(priv),
		},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "priv_validator_key.json")
	if err := os.WriteFile(path, b, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConsensusKey(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = pub
	dir := t.TempDir()
	path := writeConsensusKey(t, dir, priv, 0o600)
	got, err := LoadConsensus(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Public().(ed25519.PublicKey).Equal(priv.Public()) {
		t.Fatal("loaded key does not match")
	}
}

func TestLoadConsensusRejectsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not available to unprivileged Windows test users")
	}
	dir := t.TempDir()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	path := writeConsensusKey(t, dir, priv, 0o600)
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := LoadConsensus(link); err == nil {
		t.Fatal("symlinked consensus key was accepted")
	}
}

func TestLoadConsensusRejectsLoosePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not enforce POSIX file modes; use an ACL")
	}
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	path := writeConsensusKey(t, t.TempDir(), priv, 0o644)
	if _, err := LoadConsensus(path); err == nil {
		t.Fatal("group-readable consensus key was accepted")
	}
}

func TestLoadConsensusRejectsAddressMismatch(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	dir := t.TempDir()
	path := writeConsensusKey(t, dir, priv, 0o600)
	b, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	doc["address"] = strings.Repeat("0", 40)
	b, _ = json.Marshal(doc)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConsensus(path); err == nil {
		t.Fatal("mismatched consensus address was accepted")
	}
}

func TestLoadConsensusRejectsWrongType(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	dir := t.TempDir()
	path := writeConsensusKey(t, dir, priv, 0o600)
	b, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	doc["priv_key"] = map[string]string{"type": "tendermint/PrivKeySecp256k1", "value": base64.StdEncoding.EncodeToString(priv)}
	b, _ = json.Marshal(doc)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConsensus(path); err == nil {
		t.Fatal("non-ed25519 consensus key was accepted")
	}
}

func TestLoadConsensusRejectsInconsistentPrivateKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "priv_validator_key.json")
	doc := map[string]any{
		"priv_key": map[string]string{
			"type":  "tendermint/PrivKeyEd25519",
			"value": base64.StdEncoding.EncodeToString(make([]byte, ed25519.PrivateKeySize)),
		},
	}
	b, _ := json.Marshal(doc)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConsensus(path); err == nil {
		t.Fatal("inconsistent consensus private key was accepted")
	}
}
